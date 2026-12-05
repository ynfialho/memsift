package memoria

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/ynfialho/memsift/internal/ambiente"
)

var ErrSemMemoria = errors.New("diretório de auto memory não encontrado")

const timeoutGit = 300 * time.Millisecond

func LocalizarDiretorio(amb ambiente.Ambiente, cwd, transcriptPath string) (dir string, raiz string, err error) {
	if cwd == "" {
		cwd = amb.Cwd
	}
	raiz = raizGit(cwd)
	porRaiz := filepath.Join(amb.ConfigDir, "projects", sanitizar(raiz), "memory")

	var candidatos []string
	if configurado, ok := dirConfigurado(amb); ok {
		candidatos = append(candidatos, configurado)
	}
	if amb.NomeProjeto != "" {
		candidatos = append(candidatos, filepath.Join(amb.ConfigDir, "projects", amb.NomeProjeto, "memory"))
	}
	candidatos = append(candidatos, porRaiz)
	if transcriptPath != "" {
		candidatos = append(candidatos, filepath.Join(filepath.Dir(transcriptPath), "memory"))
	}

	for _, c := range candidatos {
		if ehDiretorio(c) {
			return c, raiz, nil
		}
	}
	return porRaiz, raiz, ErrSemMemoria
}

func ChaveRepo(dirMemoria string) string {
	return filepath.Base(filepath.Dir(filepath.Clean(dirMemoria)))
}

func sanitizar(raiz string) string {
	var b strings.Builder
	b.Grow(len(raiz))
	for _, r := range raiz {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		} else {
			b.WriteByte('-')
		}
	}
	return b.String()
}

func raizGit(cwd string) string {
	ctx, cancelar := context.WithTimeout(context.Background(), timeoutGit)
	defer cancelar()
	saida, err := exec.CommandContext(ctx, "git", "-C", cwd, "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return cwd
	}
	raiz := filepath.FromSlash(strings.TrimSpace(string(saida)))
	if raiz == "" {
		return cwd
	}
	return raiz
}

func dirConfigurado(amb ambiente.Ambiente) (string, bool) {
	dados, err := os.ReadFile(filepath.Join(amb.ConfigDir, "settings.json"))
	if err != nil {
		return "", false
	}
	var cfg struct {
		AutoMemoryDirectory *string `json:"autoMemoryDirectory"`
	}
	if err := json.Unmarshal(dados, &cfg); err != nil || cfg.AutoMemoryDirectory == nil || *cfg.AutoMemoryDirectory == "" {
		return "", false
	}
	return expandirHome(*cfg.AutoMemoryDirectory, amb.Home), true
}

func expandirHome(caminho, home string) string {
	if caminho == "~" {
		return home
	}
	if strings.HasPrefix(caminho, "~/") || strings.HasPrefix(caminho, `~\`) {
		return filepath.Join(home, filepath.FromSlash(caminho[2:]))
	}
	return filepath.FromSlash(caminho)
}

func ehDiretorio(caminho string) bool {
	info, err := os.Stat(caminho)
	return err == nil && info.IsDir()
}

func erroCom(acao, caminho string, err error) error {
	return fmt.Errorf("%s %s: %w", acao, caminho, err)
}
