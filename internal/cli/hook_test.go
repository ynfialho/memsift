package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ynfialho/memsift/internal/ambiente/ambienteteste"
	"github.com/ynfialho/memsift/internal/contrato"
	"github.com/ynfialho/memsift/internal/estado"
	"github.com/ynfialho/memsift/internal/hooks"
)

func TestHookPreCompact(t *testing.T) {
	codigo, saida := rodar(t, ambienteteste.Novo(t), "hook", "pre-compact")
	if codigo != contrato.SaidaOK || saida != hooks.TextoPreCompact+"\n" {
		t.Errorf("código = %d, saída = %q", codigo, saida)
	}
}

func TestHookSempreSaiComZero(t *testing.T) {
	casos := [][]string{
		{"hook"},
		{"hook", "desconhecido"},
		{"hook", "session-end", "extra"},
	}
	for _, args := range casos {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			amb := ambienteteste.Novo(t)
			var saida bytes.Buffer
			codigo := Executar(amb, args, strings.NewReader("{"), &saida)
			if codigo != contrato.SaidaOK || saida.Len() > 0 {
				t.Errorf("código = %d, saída = %q", codigo, saida.String())
			}
			if _, err := os.Stat(filepath.Join(amb.DataDir, estado.ArquivoErros)); err != nil {
				t.Errorf("erros.log deveria existir: %v", err)
			}
		})
	}
}

func TestHookComDataPelaFlag(t *testing.T) {
	amb := ambienteteste.Novo(t)
	outro := filepath.Join(amb.DataDir, "outro")
	codigo, saida := rodar(t, amb, "--data", outro, "hook", "stop")
	if codigo != contrato.SaidaOK || saida != "" {
		t.Errorf("código = %d, saída = %q", codigo, saida)
	}
	if _, err := os.Stat(filepath.Join(outro, estado.ArquivoErros)); err != nil {
		t.Errorf("erros.log deveria ir para --data: %v", err)
	}
}
