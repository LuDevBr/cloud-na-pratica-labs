// cnp: CLI do Cloud na Prática Labs (ADR-005).
// Lê o catálogo público e monta o "docker run" correto, com os padrões seguros do projeto.
package main

import (
	_ "embed"
	"fmt"
	"os"
	"strconv"
	"strings"
)

//go:embed VERSION
var versionFile string

var version = strings.TrimSpace(versionFile)

const usageText = `cnp - Cloud na Prática Labs

Uso:
  cnp lab list                      lista os labs do catálogo
  cnp lab info <lab>                mostra os detalhes de um lab
  cnp lab start <lab> [opções]      sobe o lab e abre o guia no navegador
  cnp lab stop <lab>                para o lab
  cnp update [--check]              atualiza o catálogo e a própria cnp (--check só avisa)
  cnp version

Opções do start:
  --version <v>   versão do lab (padrão: a mais recente do catálogo)
  --port <n>      porta no seu computador (padrão: 4580)
  --keep-code     guarda o seu código num volume do Docker entre execuções
  --no-open       não abre o navegador
  --dry-run       só mostra o comando docker que seria executado

Variáveis de ambiente:
  CNP_CATALOG     endereço do catálogo (https://... ou uma pasta local)
`

func exit(code int) {
	restoreConsole()
	os.Exit(code)
}

func fatal(msg string, hints ...string) {
	fmt.Fprintln(os.Stderr, "erro:", msg)
	for _, h := range hints {
		fmt.Fprintln(os.Stderr, "  "+h)
	}
	exit(1)
}

func badUsage(err error) {
	fmt.Fprintln(os.Stderr, "erro:", err)
	fmt.Fprintln(os.Stderr)
	usage(2)
}

func usage(code int) {
	if code == 0 {
		fmt.Print(usageText)
	} else {
		fmt.Fprint(os.Stderr, usageText)
	}
	exit(code)
}

func main() {
	initConsole()
	cleanupOld()
	args := os.Args[1:]
	if len(args) == 0 {
		usage(2)
	}
	for _, a := range args {
		if a == "-h" || a == "--help" {
			usage(0)
		}
	}
	switch args[0] {
	case "help":
		usage(0)
	case "version", "--version":
		fmt.Println("cnp", version)
		exit(0)
	case "update":
		cmdUpdate(args[1:])
	case "lab":
		if len(args) < 2 {
			usage(2)
		}
		rest := args[2:]
		switch args[1] {
		case "list":
			cmdList()
		case "info":
			cmdInfo(oneLab(rest))
		case "start":
			cmdStart(rest)
		case "stop":
			cmdStop(oneLab(rest))
		default:
			usage(2)
		}
	default:
		usage(2)
	}
	exit(0)
}

func oneLab(args []string) string {
	if len(args) != 1 || strings.HasPrefix(args[0], "-") {
		usage(2)
	}
	return args[0]
}

type startOpts struct {
	lab                      string
	version                  string
	port                     int
	keepCode, noOpen, dryRun bool
}

func parseStart(args []string) (startOpts, error) {
	o := startOpts{port: 4580}
	for i := 0; i < len(args); i++ {
		a := args[i]
		val := ""
		if k, v, ok := strings.Cut(a, "="); ok && strings.HasPrefix(a, "--") {
			a, val = k, v
		}
		needVal := func() (string, error) {
			if val != "" {
				return val, nil
			}
			if i+1 >= len(args) {
				return "", fmt.Errorf("%s precisa de um valor", a)
			}
			i++
			return args[i], nil
		}
		switch {
		case a == "--version":
			v, err := needVal()
			if err != nil {
				return o, err
			}
			o.version = v
		case a == "--port":
			v, err := needVal()
			if err != nil {
				return o, err
			}
			p, e := strconv.Atoi(v)
			if e != nil || p < 1024 || p > 65535 {
				return o, fmt.Errorf("--port deve ser um número entre 1024 e 65535")
			}
			o.port = p
		case a == "--keep-code":
			o.keepCode = true
		case a == "--no-open":
			o.noOpen = true
		case a == "--dry-run":
			o.dryRun = true
		case strings.HasPrefix(a, "-"):
			return o, fmt.Errorf("opção desconhecida: %s", a)
		default:
			if o.lab != "" {
				return o, fmt.Errorf("informe só um lab")
			}
			o.lab = a
		}
	}
	if o.lab == "" {
		return o, fmt.Errorf("informe o lab (veja: cnp lab list)")
	}
	return o, nil
}
