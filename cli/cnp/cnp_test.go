package main

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestCompareVersion(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want int
	}{
		{"0.4.1", "0.4.0", 1}, {"0.10.0", "0.9.9", 1}, {"1.0", "1.0.0", 0},
		{"0.1.0", "0.1.0-spike", 1}, {"0.1.0-rc1", "0.1.0-rc2", -1},
		{"0.2.0-rc1", "0.1.0", 1}, {"1.0.0+a", "1.0.0", 0},
	} {
		if got := compareVersion(c.a, c.b); got != c.want {
			t.Errorf("compareVersion(%s, %s) = %d, esperado %d", c.a, c.b, got, c.want)
		}
	}
}

func TestParseStart(t *testing.T) {
	o, err := parseStart([]string{"lab01", "--port=4590", "--version", "0.4.1", "--keep-code"})
	if err != nil || o.lab != "lab01" || o.port != 4590 || o.version != "0.4.1" || !o.keepCode {
		t.Fatalf("opções lidas errado: %+v, %v", o, err)
	}
	for _, bad := range [][]string{{}, {"a", "b"}, {"a", "--port", "80"}, {"a", "--port"}, {"a", "--privileged"}} {
		if _, err := parseStart(bad); err == nil {
			t.Errorf("%v deveria ser recusado", bad)
		}
	}
}

func TestValidEntry(t *testing.T) {
	ok := Entry{Name: "lab01", Version: "0.4.1", Image: "ludsilva/dva-lab01:0.4.1", URL: "labs/lab01/lab.yaml"}
	if err := validEntry(ok); err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(*Entry){
		"nome":           func(e *Entry) { e.Name = "Evil;rm" },
		"versão":         func(e *Entry) { e.Version = "latest" },
		"namespace":      func(e *Entry) { e.Image = "evil/x:1" },
		"opção":          func(e *Entry) { e.Image = "--privileged/x:1" },
		"imagem sem tag": func(e *Entry) { e.Image = "ludsilva/x" },
		"caminho":        func(e *Entry) { e.URL = "labs/../../x.yaml" },
	} {
		e := ok
		change(&e)
		if validEntry(e) == nil {
			t.Errorf("%s: entrada inválida aceita: %+v", name, e)
		}
	}
}

func TestRunArgsPadroesSeguros(t *testing.T) {
	var l Lab
	l.Spec.Environment.Port = 4580
	l.Spec.Environment.Resources.Memory = "2Gi; --privileged"
	got := strings.Join(runArgs("lab01", Entry{Image: "ludsilva/x:1"}, &l, startOpts{port: 4590}), " ")
	want := "run -d --rm --name cnp-lab01 --label cnp.lab=lab01 -p 127.0.0.1:4590:4580 --cap-drop ALL " +
		"--security-opt no-new-privileges --memory 2g ludsilva/x:1"
	if got != want {
		t.Errorf("docker run:\n%s\nesperado:\n%s", got, want)
	}
}

func TestResolveUsaAMaisRecente(t *testing.T) {
	e := func(v string) Entry {
		return Entry{Name: "lab01", Version: v, Image: "ludsilva/x:" + v, URL: "l.yaml"}
	}
	idx := &Index{Entries: map[string][]Entry{"lab01": {e("0.9.0"), e("0.10.0")}, "outro": {e("1.0.0")}}}
	if got, err := resolve(idx, "lab01", ""); err != nil || got.Version != "0.10.0" {
		t.Errorf("mais recente: %v, %v", got.Version, err)
	}
	if got, err := resolve(idx, "lab01", "0.9.0"); err != nil || got.Version != "0.9.0" {
		t.Errorf("versão pedida: %v, %v", got.Version, err)
	}
	if _, err := resolve(idx, "outro", ""); err == nil {
		t.Error("chave e nome diferentes deveriam ser recusados")
	}
}

func TestRefreshIndexNaoEstragaACopia(t *testing.T) {
	body, status := "apiVersion: v1\nentries: {}\n", 200
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		fmt.Fprint(w, body)
	}))
	defer srv.Close()
	t.Setenv("CNP_CATALOG", srv.URL)
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("LOCALAPPDATA", t.TempDir())
	if _, err := refreshIndex(); err != nil {
		t.Fatal(err)
	}
	body = "apiVersion: v9\n"
	if _, err := refreshIndex(); err == nil {
		t.Error("apiVersion v9 deveria ser recusada")
	}
	status = 500
	if _, err := refreshIndex(); err == nil {
		t.Error("HTTP 500 deveria dar erro, sem usar a cópia")
	}
	if idx, err := loadIndex(); err != nil || idx.APIVersion != "v1" {
		t.Errorf("a cópia guardada deveria continuar válida: %v", err)
	}
}

func TestOutdatedLabs(t *testing.T) {
	labs := []Entry{{Name: "lab01", Version: "0.4.1", Image: "ludsilva/dva-lab01:0.4.1"}}
	for _, c := range []struct {
		local []string
		want  int
	}{
		{nil, 0},
		{[]string{"ludsilva/dva-lab01:0.4.0"}, 1},
		{[]string{"ludsilva/dva-lab01:0.4.0", "ludsilva/dva-lab01:0.4.1"}, 0},
		{[]string{"ludsilva/dva-lab011:0.4.0"}, 0},
	} {
		if got := outdatedLabs(labs, c.local); len(got) != c.want {
			t.Errorf("%v: %v", c.local, got)
		}
	}
}

// fakeReleases imita as releases do GitHub: /latest redireciona para a tag e /download serve os arquivos.
func fakeReleases(t *testing.T, location string, files map[string]string) {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", "http://"+r.Host+location)
		w.WriteHeader(http.StatusFound)
	})
	mux.HandleFunc("/releases/download/v9.0.0/", func(w http.ResponseWriter, r *http.Request) {
		c, ok := files[filepath.Base(r.URL.Path)]
		if !ok {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, c)
	})
	srv := httptest.NewServer(mux)
	old := releasesURL
	releasesURL = srv.URL + "/releases"
	t.Cleanup(func() { srv.Close(); releasesURL = old })
}

func TestLatestRelease(t *testing.T) {
	fakeReleases(t, "/releases/tag/v9.0.0", nil)
	if v, err := latestRelease(); err != nil || v != "9.0.0" {
		t.Errorf("%q, %v", v, err)
	}
	fakeReleases(t, "/releases", nil)
	if _, err := latestRelease(); err != errNoRelease {
		t.Errorf("sem release: %v", err)
	}
	fakeReleases(t, "/releases/tag/v..%2Fx", nil)
	if v, err := latestRelease(); err == nil {
		t.Errorf("tag inválida aceita: %q", v)
	}
}

func TestDownloadVerified(t *testing.T) {
	sum := func(s string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
	for _, c := range []struct {
		name  string
		files map[string]string
		ok    bool
	}{
		{"confere", map[string]string{"cnp": "novo", sumsFile: sum("x") + "  outro\n" + sum("novo") + "  cnp\r\n"}, true},
		{"adulterado", map[string]string{"cnp": "outro", sumsFile: sum("novo") + "  cnp\n"}, false},
		{"sem linha no SHA256SUMS", map[string]string{"cnp": "novo", sumsFile: sum("novo") + "  cnp.exe\n"}, false},
		{"sem SHA256SUMS", map[string]string{"cnp": "novo"}, false},
		{"sem binário", map[string]string{sumsFile: sum("novo") + "  cnp\n"}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			fakeReleases(t, "", c.files)
			dir := t.TempDir()
			p, err := downloadVerified("9.0.0", "cnp", dir)
			if (err == nil) != c.ok {
				t.Fatalf("erro: %v", err)
			}
			left, _ := os.ReadDir(dir)
			if c.ok {
				if b, _ := os.ReadFile(p); string(b) != "novo" {
					t.Errorf("conteúdo: %q", b)
				}
			} else if len(left) != 0 {
				t.Errorf("sobrou arquivo temporário: %v", left)
			}
		})
	}
}

func TestReplaceExe(t *testing.T) {
	dir := t.TempDir()
	exe, next := filepath.Join(dir, "cnp"), filepath.Join(dir, "next")
	os.WriteFile(exe, []byte("velho"), 0o755)
	os.WriteFile(next, []byte("novo"), 0o755)
	if err := replaceExe(exe, next); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(exe); string(b) != "novo" {
		t.Errorf("conteúdo: %q", b)
	}
}

func TestWrapContaLetrasENaoBytes(t *testing.T) {
	got := strings.Split(wrap("ação ação ação", 9, ""), "\n")
	if !slices.Equal(got, []string{"ação ação", "ação"}) {
		t.Errorf("%q", got)
	}
}
