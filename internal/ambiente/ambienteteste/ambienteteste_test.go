package ambienteteste

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNovo(t *testing.T) {
	amb := Novo(t)
	if amb.ConfigDir != filepath.Join(amb.Home, ".claude") {
		t.Errorf("ConfigDir = %q, quero Home/.claude", amb.ConfigDir)
	}
	for nome, dir := range map[string]string{"Home": amb.Home, "ConfigDir": amb.ConfigDir, "DataDir": amb.DataDir, "Cwd": amb.Cwd} {
		info, err := os.Stat(dir)
		if err != nil || !info.IsDir() {
			t.Errorf("%s = %q não é um diretório: %v", nome, dir, err)
		}
	}
	if amb.DataDir == amb.Cwd || amb.DataDir == amb.Home || amb.Cwd == amb.Home {
		t.Errorf("diretórios deveriam ser distintos: %+v", amb)
	}
	if got := amb.Agora().Format("2006-01-02T15:04:05Z07:00"); got != "2026-12-04T20:00:00Z" {
		t.Errorf("Agora() = %s", got)
	}
	if amb.CuradorAtivo || amb.NomeProjeto != "" {
		t.Errorf("CuradorAtivo e NomeProjeto deveriam vir zerados: %+v", amb)
	}
}
