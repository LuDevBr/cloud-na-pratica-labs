package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"text/tabwriter"
	"time"
	"unicode/utf8"
)

func cmdList() {
	idx, err := loadIndex()
	if err != nil {
		fatal(err.Error())
	}
	running := runningLabs() // nil se o Docker não responde: a coluna mostra "-"
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "LAB\tVERSÃO\tCERTIFICAÇÃO\tSITUAÇÃO")
	for _, e := range latest(idx) {
		state := "-"
		if running != nil {
			state = "parado"
			if running[e.Name] {
				state = "rodando"
			}
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", e.Name, e.Version, e.Certification, state)
	}
	w.Flush()
}

func cmdInfo(name string) {
	idx, err := loadIndex()
	if err != nil {
		fatal(err.Error())
	}
	e, err := resolve(idx, name, "")
	if err != nil {
		fatal(err.Error())
	}
	l, err := loadLab(e)
	if err != nil {
		fatal(err.Error())
	}
	fmt.Printf("%s (%s %s)\n", l.Metadata.Title, e.Name, e.Version)
	fmt.Println(wrap(strings.TrimSpace(l.Metadata.Description), 88, ""))
	fmt.Println()
	fmt.Printf("Certificação: %s\n", l.Spec.Certification)
	fmt.Printf("Nível: %s | Duração: %s\n", l.Spec.Level, l.Spec.Duration)
	fmt.Printf("Serviços: %s\n", strings.Join(l.Spec.Services, ", "))
	fmt.Printf("Emulador: %s\n", l.Spec.Emulator)
	fmt.Printf("Imagem: %s (%s)\n", e.Image, l.Spec.Environment.Platform)
	fmt.Println("\nEtapas:")
	for i, t := range l.Spec.Tasks {
		fmt.Printf("  %d. %s\n", i+1, t.Name)
		if len(t.Concepts) > 0 {
			fmt.Printf("     conceitos: %s\n", strings.Join(t.Concepts, "; "))
		}
	}
	fmt.Printf("\nPara rodar: cnp lab start %s\n", e.Name)
}

func wrap(s string, width int, indent string) string {
	var lines []string
	line := indent
	for _, w := range strings.Fields(s) {
		if utf8.RuneCountInString(line)+utf8.RuneCountInString(w)+1 > width && strings.TrimSpace(line) != "" {
			lines = append(lines, line)
			line = indent
		}
		if strings.TrimSpace(line) != "" {
			line += " "
		}
		line += w
	}
	return strings.Join(append(lines, line), "\n")
}

func cmdStart(args []string) {
	o, err := parseStart(args)
	if err != nil {
		badUsage(err)
	}
	idx, err := loadIndex()
	if err != nil {
		fatal(err.Error())
	}
	e, err := resolve(idx, o.lab, o.version)
	if err != nil {
		fatal(err.Error())
	}
	l, err := loadLab(e)
	if err != nil {
		fatal(err.Error())
	}
	name := containerName(e.Name)
	args2 := runArgs(e.Name, e, l, o)
	if o.dryRun {
		fmt.Println("docker " + strings.Join(args2, " "))
		return
	}
	if err := dockerReady(); err != nil {
		fatal(err.Error())
	}

	// Já está rodando: mostra o endereço de novo, sem subir outro.
	switch containerState(name) {
	case "running":
		hp := hostPort(name, l.Spec.Environment.Port)
		if tok := tokenFromLogs(name); tok != "" && hp != "" {
			showAddress(fmt.Sprintf("http://127.0.0.1:%s/?token=%s", hp, tok), o.noOpen)
			fmt.Printf("O lab %s já estava rodando. Para parar: cnp lab stop %s\n", e.Name, e.Name)
			if img := containerImage(name); img != "" && img != e.Image {
				fmt.Printf("Ele usa a imagem %s. Para trocar pela %s, pare o lab e inicie de novo.\n", img, e.Version)
			}
			return
		}
		fatal(fmt.Sprintf("o container %s já existe, mas não consegui ler o endereço", name),
			"Pare com: cnp lab stop "+e.Name)
	case "":
	default:
		_, _ = run(30*time.Second, "docker", "rm", "-f", name) // sobra de uma execução anterior
	}

	if !imagePresent(e.Image) {
		fmt.Printf("Baixando %s...\n", e.Image)
		if err := pull(e.Image); err != nil {
			fatal(fmt.Sprintf("não foi possível baixar %s", e.Image),
				"Confira a conexão com a internet. Se a imagem ainda não foi publicada, o download não é possível.")
		}
	}
	if !portFree(o.port) {
		fatal(fmt.Sprintf("a porta %d do seu computador já está em uso", o.port),
			fmt.Sprintf("Escolha outra: cnp lab start %s --port %d", e.Name, o.port+1))
	}

	fmt.Printf("Iniciando %s %s...\n", e.Name, e.Version)
	if out, err := run(120*time.Second, "docker", args2...); err != nil {
		low := strings.ToLower(out)
		if strings.Contains(low, "port is already allocated") || strings.Contains(low, "address already in use") {
			fatal(fmt.Sprintf("a porta %d já está em uso", o.port), fmt.Sprintf("Escolha outra: --port %d", o.port+1))
		}
		fatal("o Docker não conseguiu iniciar o lab: " + firstLine(out))
	}
	if err := waitHealthy(name, 90*time.Second); err != nil {
		logs, _ := run(15*time.Second, "docker", "logs", "--tail", "15", name)
		_, _ = run(30*time.Second, "docker", "rm", "-f", name)
		fatal(err.Error(), "Últimas linhas do log:", logs)
	}
	tok := tokenFromLogs(name)
	if tok == "" {
		fatal("o lab subiu, mas não encontrei o endereço com o token nos logs", "Veja: docker logs "+name)
	}
	showAddress(fmt.Sprintf("http://127.0.0.1:%d/?token=%s", o.port, tok), o.noOpen)
	fmt.Printf("Para parar: cnp lab stop %s (ou o botão \"Encerrar o laboratório\" no fim do lab)\n", e.Name)
	if o.keepCode {
		fmt.Printf("O seu código fica no volume %s.\n", volumeName(e.Name))
	}
}

func showAddress(url string, noOpen bool) {
	fmt.Println("\nAbra no navegador (o token muda a cada vez que o lab sobe):")
	fmt.Println("  " + url)
	fmt.Println()
	if noOpen {
		return
	}
	if err := openBrowser(url); err != nil {
		fmt.Println("Não consegui abrir o navegador sozinho: copie o endereço acima.")
	}
}

func cmdStop(name string) {
	if !nameRe.MatchString(name) {
		fatal("nome de lab inválido: " + name)
	}
	if err := dockerReady(); err != nil {
		fatal(err.Error())
	}
	c := containerName(name)
	if containerState(c) == "" {
		fmt.Printf("O lab %s não está rodando.\n", name)
		return
	}
	if out, err := run(90*time.Second, "docker", "stop", c); err != nil {
		fatal("não consegui parar o lab: " + firstLine(out))
	}
	fmt.Printf("Lab %s parado e removido.\n", name)
	if out, err := run(15*time.Second, "docker", "volume", "inspect", volumeName(name)); err == nil && out != "" {
		fmt.Printf("O seu código continua no volume %s. Para apagar: docker volume rm %s\n", volumeName(name), volumeName(name))
	}
}

func isWSL() bool {
	if os.Getenv("WSL_DISTRO_NAME") != "" {
		return true
	}
	b, err := os.ReadFile("/proc/version")
	return err == nil && strings.Contains(strings.ToLower(string(b)), "microsoft")
}

func openBrowser(url string) error {
	var cmd *exec.Cmd
	switch {
	case runtime.GOOS == "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	case runtime.GOOS == "darwin":
		cmd = exec.Command("open", url)
	case isWSL():
		if p, err := exec.LookPath("wslview"); err == nil {
			cmd = exec.Command(p, url)
		} else if p, err := exec.LookPath("explorer.exe"); err == nil {
			// o explorer.exe devolve código 1 mesmo abrindo a página: o erro é ignorado
			_ = exec.Command(p, url).Run()
			return nil
		}
	default:
		if p, err := exec.LookPath("xdg-open"); err == nil {
			cmd = exec.Command(p, url)
		}
	}
	if cmd == nil {
		return fmt.Errorf("sem programa para abrir o navegador")
	}
	return cmd.Start()
}
