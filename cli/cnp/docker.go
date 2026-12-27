package main

import (
	"bytes"
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

// run executa um comando sem shell e devolve a saída (stdout e stderr juntos).
func run(timeout time.Duration, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	var buf bytes.Buffer
	cmd.Stdout, cmd.Stderr = &buf, &buf
	err := cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		err = fmt.Errorf("tempo esgotado depois de %s", timeout)
	}
	return strings.TrimSpace(buf.String()), err
}

func firstLine(s string) string {
	l, _, _ := strings.Cut(strings.TrimSpace(s), "\n")
	return l
}

// dockerReady confere que o Docker está instalado e respondendo.
func dockerReady() error {
	if _, err := exec.LookPath("docker"); err != nil {
		return fmt.Errorf("o Docker não foi encontrado. Instale o Docker Desktop (Windows) ou o Docker Engine (Linux) e abra um novo terminal")
	}
	if out, err := run(12*time.Second, "docker", "version", "--format", "{{.Server.Version}}"); err != nil {
		detail := firstLine(out)
		if detail == "" {
			detail = err.Error()
		}
		return fmt.Errorf("o Docker está instalado, mas não responde. Abra o Docker Desktop e espere ele ficar pronto (%s)", detail)
	}
	return nil
}

func containerName(lab string) string { return "cnp-" + lab }
func volumeName(lab string) string    { return "cnp-" + lab + "-src" }

// containerState devolve "running", "exited"... ou "" se o container não existe.
func containerState(name string) string {
	out, err := run(15*time.Second, "docker", "inspect", "--format", "{{.State.Status}}", name)
	if err != nil {
		return ""
	}
	return out
}

func containerImage(name string) string {
	out, err := run(15*time.Second, "docker", "inspect", "--format", "{{.Config.Image}}", name)
	if err != nil {
		return ""
	}
	return out
}

// localImages lista as imagens já baixadas ("repo:tag"); nil se o Docker não responde.
func localImages() []string {
	out, err := run(15*time.Second, "docker", "image", "ls", "--format", "{{.Repository}}:{{.Tag}}")
	if err != nil {
		return nil
	}
	return strings.Fields(out)
}

func imagePresent(image string) bool {
	_, err := run(15*time.Second, "docker", "image", "inspect", image)
	return err == nil
}

func pull(image string) error {
	cmd := exec.Command("docker", "pull", image)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}

// portFree: ninguém pode estar escutando na porta. Tentar conectar é o teste que vale nos dois casos: no
// Windows, um bind em 127.0.0.1 funciona mesmo com outro programa em 0.0.0.0 (e vice-versa), então só o
// bind não detecta o conflito. O bind fica como segunda checagem.
func portFree(port int) bool {
	if c, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 700*time.Millisecond); err == nil {
		c.Close()
		return false
	}
	for _, host := range []string{"127.0.0.1", "0.0.0.0"} {
		l, err := net.Listen("tcp", fmt.Sprintf("%s:%d", host, port))
		if err != nil {
			return false
		}
		l.Close()
	}
	return true
}

// memoryFlag converte "2Gi" em "2g" e "512Mi" em "512m"; padrão 2g.
func memoryFlag(k8s string) string {
	m := regexp.MustCompile(`^([0-9]{1,4})(Gi|Mi)$`).FindStringSubmatch(k8s)
	if m == nil {
		return "2g"
	}
	if m[2] == "Gi" {
		return m[1] + "g"
	}
	return m[1] + "m"
}

// runArgs monta o "docker run" com os padrões seguros. Nada aqui vem do catálogo além de imagem e porta,
// já validadas: um catálogo adulterado não consegue acrescentar opções como --privileged ou montagens.
func runArgs(lab string, e Entry, l *Lab, o startOpts) []string {
	args := []string{
		"run", "-d", "--rm",
		"--name", containerName(lab),
		"--label", "cnp.lab=" + lab,
		"-p", fmt.Sprintf("127.0.0.1:%d:%d", o.port, l.Spec.Environment.Port),
		"--cap-drop", "ALL",
		"--security-opt", "no-new-privileges",
		"--memory", memoryFlag(l.Spec.Environment.Resources.Memory),
	}
	if o.keepCode {
		args = append(args, "-v", volumeName(lab)+":/lab/src")
	}
	return append(args, e.Image)
}

func waitHealthy(name string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		out, err := run(10*time.Second, "docker", "inspect", "--format",
			"{{.State.Status}}|{{if .State.Health}}{{.State.Health.Status}}{{end}}", name)
		if err != nil {
			return fmt.Errorf("o container parou antes de ficar pronto")
		}
		status, health, _ := strings.Cut(out, "|")
		if status != "running" {
			return fmt.Errorf("o container terminou (estado: %s)", status)
		}
		if health == "healthy" {
			return nil
		}
		time.Sleep(time.Second)
	}
	return fmt.Errorf("o lab não ficou pronto em %s", timeout)
}

var tokenRe = regexp.MustCompile(`\?token=([A-Za-z0-9_-]+)`)

func tokenFromLogs(name string) string {
	out, _ := run(15*time.Second, "docker", "logs", name)
	m := tokenRe.FindAllStringSubmatch(out, -1)
	if len(m) == 0 {
		return ""
	}
	return m[len(m)-1][1]
}

// hostPort lê a porta do computador publicada para a porta do container.
func hostPort(name string, containerPort int) string {
	out, err := run(15*time.Second, "docker", "port", name, fmt.Sprintf("%d/tcp", containerPort))
	if err != nil {
		return ""
	}
	line := firstLine(out)
	if i := strings.LastIndex(line, ":"); i >= 0 {
		return line[i+1:]
	}
	return ""
}

func runningLabs() map[string]bool {
	out, err := run(15*time.Second, "docker", "ps", "--filter", "label=cnp.lab", "--format", `{{.Label "cnp.lab"}}`)
	set := map[string]bool{}
	if err != nil {
		return nil
	}
	for _, l := range strings.Fields(out) {
		set[l] = true
	}
	return set
}
