package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

const defaultCatalog = "https://raw.githubusercontent.com/LuDevBr/cloud-na-pratica-labs/main"

// O catálogo é tratado como dado não confiável: nomes, versões, imagens e caminhos são validados antes
// de qualquer uso, e a CLI nunca executa texto vindo do catálogo (o "docker run" é montado aqui).
var (
	nameRe  = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)
	verRe   = regexp.MustCompile(`^[0-9]+(\.[0-9]+)*([-+][A-Za-z0-9.-]+)?$`)
	imageRe = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*(/[a-z0-9][a-z0-9._-]*)+:[A-Za-z0-9][A-Za-z0-9._-]{0,127}$`)
	relRe   = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._/-]*\.ya?ml$`)
)

// Só imagens do namespace do projeto, a menos que CNP_ALLOW_ANY_IMAGE=1 (testes).
const imageNamespace = "ludsilva/"

type Entry struct {
	Name          string `yaml:"name"`
	Version       string `yaml:"version"`
	Title         string `yaml:"title"`
	Description   string `yaml:"description"`
	Certification string `yaml:"certification"`
	Image         string `yaml:"image"`
	URL           string `yaml:"url"`
}

type Index struct {
	APIVersion string             `yaml:"apiVersion"`
	Entries    map[string][]Entry `yaml:"entries"`
}

type Lab struct {
	Metadata struct {
		Name        string `yaml:"name"`
		Version     string `yaml:"version"`
		Title       string `yaml:"title"`
		Description string `yaml:"description"`
	} `yaml:"metadata"`
	Spec struct {
		Certification string   `yaml:"certification"`
		Level         string   `yaml:"level"`
		Duration      string   `yaml:"duration"`
		Services      []string `yaml:"services"`
		Emulator      string   `yaml:"emulator"`
		Environment   struct {
			Image     string `yaml:"image"`
			Platform  string `yaml:"platform"`
			Port      int    `yaml:"port"`
			Resources struct {
				Memory string `yaml:"memory"`
			} `yaml:"resources"`
		} `yaml:"environment"`
		Tasks []struct {
			Name     string   `yaml:"name"`
			Concepts []string `yaml:"concepts"`
		} `yaml:"tasks"`
	} `yaml:"spec"`
}

func catalogBase() string {
	if v := os.Getenv("CNP_CATALOG"); v != "" {
		return strings.TrimRight(v, `/\`)
	}
	return defaultCatalog
}

func isHTTP(s string) bool {
	return strings.HasPrefix(s, "https://") || strings.HasPrefix(s, "http://")
}

func fetch(rel string) ([]byte, error) {
	base := catalogBase()
	if isHTTP(base) {
		client := &http.Client{Timeout: 8 * time.Second}
		req, err := http.NewRequest("GET", base+"/"+rel, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", "cnp/"+version)
		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("catálogo respondeu HTTP %d", resp.StatusCode)
		}
		return io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	}
	return os.ReadFile(filepath.Join(strings.TrimPrefix(base, "file://"), filepath.FromSlash(rel)))
}

func cachePath(rel string) string {
	dir, err := os.UserCacheDir()
	if err != nil {
		dir = os.TempDir()
	}
	h := strings.NewReplacer("/", "__", `\`, "__").Replace(catalogBase())
	h = regexp.MustCompile(`[^A-Za-z0-9._-]`).ReplaceAllString(h, "_")
	return filepath.Join(dir, "cnp", h, strings.ReplaceAll(rel, "/", "__"))
}

func saveCache(rel string, data []byte) {
	p := cachePath(rel)
	if os.MkdirAll(filepath.Dir(p), 0o755) == nil {
		_ = os.WriteFile(p, data, 0o644)
	}
}

// getFile busca um arquivo do catálogo. Sem conexão, usa a cópia guardada (e avisa).
func getFile(rel string) ([]byte, error) {
	data, err := fetch(rel)
	if err == nil {
		saveCache(rel, data)
		return data, nil
	}
	p := cachePath(rel)
	if st, e := os.Stat(p); e == nil {
		if d, e2 := os.ReadFile(p); e2 == nil {
			fmt.Fprintf(os.Stderr, "aviso: sem acesso ao catálogo (%s). Usando a cópia guardada de %s.\n",
				shortErr(err), st.ModTime().Format("02/01/2006 15:04"))
			return d, nil
		}
	}
	return nil, fmt.Errorf("não foi possível ler o catálogo (%s) e não há cópia guardada. Conecte-se à internet na primeira vez", shortErr(err))
}

func shortErr(err error) string {
	s := err.Error()
	low := strings.ToLower(s)
	switch {
	case strings.Contains(low, "timeout") || strings.Contains(low, "deadline"):
		return "a conexão demorou demais"
	case strings.Contains(low, "refused") || strings.Contains(low, "no such host") ||
		strings.Contains(low, "unreachable") || strings.Contains(low, "proxyconnect"):
		return "sem conexão com a internet"
	}
	if i := strings.LastIndex(s, ": "); i >= 0 && len(s) > 80 {
		s = s[i+2:]
	}
	return s
}

func loadIndex() (*Index, error) {
	data, err := getFile("index.yaml")
	if err != nil {
		return nil, err
	}
	return parseIndex(data)
}

// refreshIndex busca o index.yaml sem recorrer à cópia guardada e só a substitui se o novo for válido.
func refreshIndex() (*Index, error) {
	data, err := fetch("index.yaml")
	if err != nil {
		return nil, errors.New(shortErr(err))
	}
	idx, err := parseIndex(data)
	if err == nil {
		saveCache("index.yaml", data)
	}
	return idx, err
}

func parseIndex(data []byte) (*Index, error) {
	var idx Index
	if err := yaml.Unmarshal(data, &idx); err != nil {
		return nil, fmt.Errorf("index.yaml inválido: %w", err)
	}
	if idx.APIVersion != "v1" {
		return nil, fmt.Errorf("index.yaml com apiVersion %q: esta versão da cnp só entende v1. Atualize a cnp", idx.APIVersion)
	}
	return &idx, nil
}

func compareVersion(a, b string) int {
	pa, pb := nums(a), nums(b)
	for i := 0; i < len(pa) || i < len(pb); i++ {
		var x, y int
		if i < len(pa) {
			x = pa[i]
		}
		if i < len(pb) {
			y = pb[i]
		}
		if x != y {
			if x < y {
				return -1
			}
			return 1
		}
	}
	// Mesmo número: a versão de teste (0.2.0-rc1) vem antes da final (0.2.0).
	preA, preB := prerelease(a), prerelease(b)
	switch {
	case preA == preB:
		return 0
	case preA == "":
		return 1
	case preB == "":
		return -1
	}
	return strings.Compare(preA, preB)
}

func prerelease(v string) string {
	v, _, _ = strings.Cut(v, "+")
	_, pre, _ := strings.Cut(v, "-")
	return pre
}

func nums(v string) []int {
	core, _, _ := strings.Cut(v, "+")
	core, _, _ = strings.Cut(core, "-")
	var out []int
	for _, p := range strings.Split(core, ".") {
		n, _ := strconv.Atoi(p)
		out = append(out, n)
	}
	return out
}

func validEntry(e Entry) error {
	if !nameRe.MatchString(e.Name) {
		return fmt.Errorf("nome de lab inválido no catálogo: %q", e.Name)
	}
	if !verRe.MatchString(e.Version) {
		return fmt.Errorf("versão inválida no catálogo: %q", e.Version)
	}
	if !imageRe.MatchString(e.Image) {
		return fmt.Errorf("imagem inválida no catálogo: %q", e.Image)
	}
	if os.Getenv("CNP_ALLOW_ANY_IMAGE") != "1" && !strings.HasPrefix(e.Image, imageNamespace) {
		return fmt.Errorf("a imagem %q não é do namespace %s e foi recusada", e.Image, imageNamespace)
	}
	if !relRe.MatchString(e.URL) || strings.Contains(e.URL, "..") {
		return fmt.Errorf("caminho inválido no catálogo: %q", e.URL)
	}
	return nil
}

// latest devolve a versão mais recente de cada lab, ordenada por nome.
func latest(idx *Index) []Entry {
	var out []Entry
	for _, list := range idx.Entries {
		var best *Entry
		for i := range list {
			if validEntry(list[i]) != nil {
				continue
			}
			if best == nil || compareVersion(list[i].Version, best.Version) > 0 {
				best = &list[i]
			}
		}
		if best != nil {
			out = append(out, *best)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func resolve(idx *Index, name, ver string) (Entry, error) {
	if !nameRe.MatchString(name) {
		return Entry{}, fmt.Errorf("nome de lab inválido: %q", name)
	}
	list, ok := idx.Entries[name]
	if !ok {
		var names []string
		for _, e := range latest(idx) {
			names = append(names, e.Name)
		}
		return Entry{}, fmt.Errorf("o lab %q não existe no catálogo. Disponíveis: %s", name, strings.Join(names, ", "))
	}
	var best *Entry
	var versions []string
	for i := range list {
		versions = append(versions, list[i].Version)
		if ver != "" && list[i].Version != ver {
			continue
		}
		if err := validEntry(list[i]); err != nil {
			return Entry{}, err
		}
		if list[i].Name != name {
			return Entry{}, fmt.Errorf("o catálogo tem o lab %q registrado como %q", list[i].Name, name)
		}
		if best == nil || compareVersion(list[i].Version, best.Version) > 0 {
			best = &list[i]
		}
	}
	if best == nil {
		return Entry{}, fmt.Errorf("a versão %q do lab %s não existe. Versões: %s", ver, name, strings.Join(versions, ", "))
	}
	return *best, nil
}

func loadLab(e Entry) (*Lab, error) {
	data, err := getFile(e.URL)
	if err != nil {
		return nil, err
	}
	var l Lab
	if err := yaml.Unmarshal(data, &l); err != nil {
		return nil, fmt.Errorf("%s inválido: %w", e.URL, err)
	}
	if l.Metadata.Name != e.Name || l.Metadata.Version != e.Version {
		return nil, fmt.Errorf("o lab.yaml (%s %s) não confere com o catálogo (%s %s)",
			l.Metadata.Name, l.Metadata.Version, e.Name, e.Version)
	}
	if l.Spec.Environment.Image != e.Image {
		return nil, fmt.Errorf("a imagem do lab.yaml (%s) não confere com a do catálogo (%s)", l.Spec.Environment.Image, e.Image)
	}
	if p := l.Spec.Environment.Port; p < 1 || p > 65535 {
		return nil, fmt.Errorf("porta inválida no lab.yaml: %d", p)
	}
	return &l, nil
}
