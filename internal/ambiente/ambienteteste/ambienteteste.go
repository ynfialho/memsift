// Package ambienteteste monta Ambientes isolados para testes. Fica num
// subpacote para que o binário não importe "testing".
package ambienteteste

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ynfialho/memsift/internal/ambiente"
)

// Agora é o horário fixo devolvido por Ambiente.Agora nos testes.
var Agora = time.Date(2026, 12, 4, 20, 0, 0, 0, time.UTC)

// Novo devolve um Ambiente com Home, ConfigDir (Home/.claude), DataDir e Cwd
// em diretórios temporários do teste e o relógio parado em Agora. Nada nele
// aponta para o ~/.claude real.
func Novo(t testing.TB) ambiente.Ambiente {
	t.Helper()
	home := t.TempDir()
	configDir := filepath.Join(home, ".claude")
	if err := os.MkdirAll(configDir, 0o755); err != nil {
		t.Fatalf("criando %s: %v", configDir, err)
	}
	return ambiente.Ambiente{
		Home:      home,
		ConfigDir: configDir,
		DataDir:   t.TempDir(),
		Cwd:       t.TempDir(),
		Agora:     func() time.Time { return Agora },
	}
}
