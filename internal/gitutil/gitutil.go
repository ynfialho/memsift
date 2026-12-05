package gitutil

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	timeoutRaiz    = 300 * time.Millisecond
	timeoutExclude = 2 * time.Second
)

func git(timeout time.Duration, dir string, args ...string) (string, error) {
	ctx, cancelar := context.WithTimeout(context.Background(), timeout)
	defer cancelar()
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", dir}, args...)...)
	var saida, erros bytes.Buffer
	cmd.Stdout = &saida
	cmd.Stderr = &erros
	if err := cmd.Run(); err != nil {
		if msg := strings.TrimSpace(erros.String()); msg != "" {
			return "", fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, msg)
		}
		return "", fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
	}
	return strings.TrimRight(saida.String(), "\r\n"), nil
}

func Raiz(cwd string) (string, bool) {
	saida, err := git(timeoutRaiz, cwd, "rev-parse", "--show-toplevel")
	if err != nil {
		return cwd, false
	}
	return filepath.Clean(filepath.FromSlash(saida)), true
}

func GarantirExclude(raiz, linha string) error {
	alvo := strings.TrimSpace(linha)
	if alvo == "" || strings.ContainsAny(alvo, "\r\n") {
		return fmt.Errorf("linha de exclude inválida: %q", linha)
	}
	saida, err := git(timeoutExclude, raiz, "rev-parse", "--git-path", "info/exclude")
	if err != nil {
		return fmt.Errorf("localizando info/exclude em %s: %w", raiz, err)
	}
	caminho := filepath.FromSlash(saida)
	if !filepath.IsAbs(caminho) {
		caminho = filepath.Join(raiz, caminho)
	}
	caminho = filepath.Clean(caminho)
	if err := os.MkdirAll(filepath.Dir(caminho), 0o755); err != nil {
		return fmt.Errorf("criando %s: %w", filepath.Dir(caminho), err)
	}
	atual, err := os.ReadFile(caminho)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("lendo %s: %w", caminho, err)
	}
	for _, l := range strings.Split(string(atual), "\n") {
		if strings.TrimSpace(l) == alvo {
			return nil
		}
	}
	acrescimo := alvo + "\n"
	if len(atual) > 0 && atual[len(atual)-1] != '\n' {
		acrescimo = "\n" + acrescimo
	}
	f, err := os.OpenFile(caminho, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return fmt.Errorf("abrindo %s: %w", caminho, err)
	}
	if _, err := f.WriteString(acrescimo); err != nil {
		f.Close()
		return fmt.Errorf("gravando %s: %w", caminho, err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("fechando %s: %w", caminho, err)
	}
	return nil
}
