package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

// Endereço das releases da cnp. É variável só para os testes; não há como mudar em tempo de execução,
// porque daqui sai um binário que substitui a própria cnp.
var releasesURL = "https://github.com/LuDevBr/cloud-na-pratica-labs/releases"

const (
	sumsFile      = "SHA256SUMS"
	maxBinarySize = 64 << 20
)

var (
	errNoRelease = errors.New("ainda não há versões publicadas da cnp")
	tagRe        = regexp.MustCompile(`/releases/tag/v([^/?#]+)$`)
)

// assetName é o nome do binário na release, o mesmo que o build.sh gera em dist/.
func assetName(goos, goarch string) (string, error) {
	switch goos + "/" + goarch {
	case "windows/amd64":
		return "cnp.exe", nil
	case "linux/amd64":
		return "cnp-linux-amd64", nil
	}
	return "", fmt.Errorf("não há binário da cnp para %s/%s", goos, goarch)
}

func releaseClient(timeout time.Duration, follow bool) *http.Client {
	return &http.Client{Timeout: timeout, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if !follow {
			return http.ErrUseLastResponse
		}
		if len(via) >= 5 {
			return errors.New("redirecionamentos demais")
		}
		if strings.HasPrefix(releasesURL, "https://") && req.URL.Scheme != "https" {
			return errors.New("redirecionamento sem https recusado")
		}
		return nil
	}}
}

// latestRelease descobre a versão mais recente pelo redirecionamento de /releases/latest. Assim não usa
// a API do GitHub, que limita as consultas sem login.
func latestRelease() (string, error) {
	req, err := http.NewRequest(http.MethodHead, releasesURL+"/latest", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "cnp/"+version)
	resp, err := releaseClient(10*time.Second, false).Do(req)
	if err != nil {
		return "", err
	}
	resp.Body.Close()
	loc := resp.Header.Get("Location")
	if resp.StatusCode == http.StatusNotFound || strings.HasSuffix(loc, "/releases") {
		return "", errNoRelease
	}
	m := tagRe.FindStringSubmatch(loc)
	if m == nil {
		return "", fmt.Errorf("resposta inesperada do GitHub (HTTP %d)", resp.StatusCode)
	}
	if !verRe.MatchString(m[1]) {
		return "", fmt.Errorf("versão inválida na release: %q", m[1])
	}
	return m[1], nil
}

func openAsset(ver, name string) (io.ReadCloser, error) {
	req, err := http.NewRequest(http.MethodGet, releasesURL+"/download/v"+ver+"/"+name, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "cnp/"+version)
	resp, err := releaseClient(5*time.Minute, true).Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("%s: HTTP %d", name, resp.StatusCode)
	}
	return resp.Body, nil
}

// checksumFor lê o formato do sha256sum: "<hash>  <arquivo>" (ou " *<arquivo>").
func checksumFor(sums, name string) (string, error) {
	for _, line := range strings.Split(sums, "\n") {
		f := strings.Fields(line)
		if len(f) == 2 && strings.TrimPrefix(f[1], "*") == name {
			h := strings.ToLower(f[0])
			if b, err := hex.DecodeString(h); err != nil || len(b) != sha256.Size {
				return "", fmt.Errorf("checksum inválido para %s em %s", name, sumsFile)
			}
			return h, nil
		}
	}
	return "", fmt.Errorf("%s não tem o checksum de %s", sumsFile, name)
}

// downloadVerified grava o binário num arquivo temporário em dir e só o devolve se o SHA-256 conferir.
func downloadVerified(ver, name, dir string) (path string, err error) {
	body, err := openAsset(ver, sumsFile)
	if err != nil {
		return "", err
	}
	sums, err := io.ReadAll(io.LimitReader(body, 1<<16))
	body.Close()
	if err != nil {
		return "", err
	}
	want, err := checksumFor(string(sums), name)
	if err != nil {
		return "", err
	}

	pattern := ".cnp-update-*"
	if runtime.GOOS == "windows" {
		pattern += ".exe" // o Windows só executa com a extensão
	}
	f, err := os.CreateTemp(dir, pattern)
	if err != nil {
		return "", fmt.Errorf("sem permissão para gravar em %s: %w", dir, err)
	}
	defer func() {
		f.Close()
		if err != nil {
			os.Remove(f.Name())
		}
	}()
	if body, err = openAsset(ver, name); err != nil {
		return "", err
	}
	defer body.Close()
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(body, maxBinarySize+1))
	if err != nil {
		return "", err
	}
	if n > maxBinarySize {
		return "", fmt.Errorf("%s é maior que o esperado", name)
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != want {
		return "", fmt.Errorf("o checksum de %s não confere: o arquivo foi descartado", name)
	}
	if err = f.Chmod(0o755); err != nil && runtime.GOOS != "windows" {
		return "", err
	}
	if err = f.Close(); err != nil {
		return "", err
	}
	return f.Name(), nil
}

func oldPath(exe string) string { return exe + ".old" }

// replaceExe troca exe por next. O Windows não deixa sobrescrever um programa em execução, mas deixa
// renomear; a cópia antiga é apagada na próxima execução (cleanupOld).
func replaceExe(exe, next string) error {
	if runtime.GOOS != "windows" {
		return os.Rename(next, exe)
	}
	_ = os.Remove(oldPath(exe))
	if err := os.Rename(exe, oldPath(exe)); err != nil {
		return err
	}
	if err := os.Rename(next, exe); err != nil {
		if back := os.Rename(oldPath(exe), exe); back != nil {
			return fmt.Errorf("%w; a versão anterior ficou em %s", err, oldPath(exe))
		}
		return err
	}
	return nil
}

func exePath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(exe)
}

func cleanupOld() {
	if runtime.GOOS != "windows" {
		return
	}
	if exe, err := exePath(); err == nil {
		_ = os.Remove(oldPath(exe))
	}
}

func parseUpdate(args []string) (check bool, err error) {
	for _, a := range args {
		if a != "--check" {
			return false, fmt.Errorf("opção desconhecida: %s", a)
		}
		check = true
	}
	return check, nil
}

func cmdUpdate(args []string) {
	check, err := parseUpdate(args)
	if err != nil {
		badUsage(err)
	}
	catalogErr := updateCatalog()
	if catalogErr != nil {
		fmt.Fprintln(os.Stderr, "erro: catálogo:", catalogErr)
	}
	if err := updateSelf(check); err != nil {
		fatal("cnp: " + shortErr(err))
	}
	if catalogErr != nil {
		exit(1)
	}
}

func updateCatalog() error {
	idx, err := refreshIndex()
	if err != nil {
		return err
	}
	labs := latest(idx)
	fmt.Printf("Catálogo atualizado: %d lab(s).\n", len(labs))
	for _, m := range outdatedLabs(labs, localImages()) {
		fmt.Println("  " + m)
	}
	return nil
}

// outdatedLabs aponta os labs que já foram baixados, mas não na versão mais recente. A imagem nova só é
// baixada no próximo start, e nada é apagado.
func outdatedLabs(labs []Entry, local []string) []string {
	var out []string
	for _, e := range labs {
		repo := e.Image[:strings.LastIndex(e.Image, ":")+1]
		has, old := false, false
		for _, img := range local {
			has = has || img == e.Image
			old = old || strings.HasPrefix(img, repo)
		}
		if old && !has {
			out = append(out, fmt.Sprintf("%s: a versão %s será baixada no próximo cnp lab start", e.Name, e.Version))
		}
	}
	return out
}

func updateSelf(check bool) error {
	latestVer, err := latestRelease()
	if errors.Is(err, errNoRelease) {
		fmt.Printf("cnp %s: %s.\n", version, err)
		return nil
	}
	if err != nil {
		return err
	}
	if compareVersion(latestVer, version) <= 0 {
		fmt.Printf("cnp %s já é a versão mais recente.\n", version)
		return nil
	}
	if check {
		fmt.Printf("Há uma versão nova da cnp: %s (você usa a %s). Para instalar: cnp update\n", latestVer, version)
		return nil
	}
	name, err := assetName(runtime.GOOS, runtime.GOARCH)
	if err != nil {
		return err
	}
	exe, err := exePath()
	if err != nil {
		return err
	}
	fmt.Printf("Baixando a cnp %s...\n", latestVer)
	next, err := downloadVerified(latestVer, name, filepath.Dir(exe))
	if err != nil {
		return err
	}
	defer os.Remove(next) // não existe mais se a troca deu certo
	// O binário novo precisa rodar aqui e dizer a versão certa antes de substituir o atual.
	out, err := exec.Command(next, "version").CombinedOutput()
	if err != nil || strings.TrimSpace(string(out)) != "cnp "+latestVer {
		return errors.New("o binário baixado não funcionou neste computador; a versão atual foi mantida")
	}
	if err := replaceExe(exe, next); err != nil {
		return fmt.Errorf("não foi possível substituir %s: %w", exe, err)
	}
	fmt.Printf("cnp atualizada: %s -> %s\n", version, latestVer)
	return nil
}
