package cli

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/ynfialho/memsift/internal/ambiente/ambienteteste"
	"github.com/ynfialho/memsift/internal/contrato"
)

func inventarioDe(t *testing.T, saida string) contrato.Inventario {
	t.Helper()
	var inv contrato.Inventario
	dec := json.NewDecoder(strings.NewReader(saida))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&inv); err != nil {
		t.Fatalf("saída inválida %q: %v", saida, err)
	}
	return inv
}

func TestCmdInventarioUsaRaizDoGit(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git não encontrado")
	}
	amb := ambienteteste.Novo(t)
	raiz, err := filepath.EvalSymlinks(amb.Cwd)
	if err != nil {
		t.Fatal(err)
	}
	if saida, err := exec.Command("git", "-C", raiz, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, saida)
	}
	claude := filepath.Join(raiz, "CLAUDE.md")
	if err := os.WriteFile(claude, []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(raiz, "a", "b")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}

	codigo, saida := rodar(t, amb, "inventario", "--cwd", sub)
	if codigo != contrato.SaidaOK {
		t.Fatalf("código = %d, saída %s", codigo, saida)
	}
	inv := inventarioDe(t, saida)
	if !reflect.DeepEqual(inv.ClaudeMD, []string{claude}) {
		t.Errorf("claude_md = %v, quero [%s]", inv.ClaudeMD, claude)
	}
}

func TestCmdInventarioSemGitUsaCwd(t *testing.T) {
	amb := ambienteteste.Novo(t)
	regra := filepath.Join(amb.Cwd, ".claude", "rules", "r.md")
	if err := os.MkdirAll(filepath.Dir(regra), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(regra, []byte("---\npaths: \"*.go\"\n---\nregra\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	codigo, saida := rodar(t, amb, "inventario")
	if codigo != contrato.SaidaOK {
		t.Fatalf("código = %d, saída %s", codigo, saida)
	}
	inv := inventarioDe(t, saida)
	quero := []contrato.RegraInventario{{Arquivo: regra, Escopo: contrato.EscopoProjeto, Paths: []string{"*.go"}, PrimeiraLinha: "regra"}}
	if !reflect.DeepEqual(inv.Regras, quero) {
		t.Errorf("regras = %#v", inv.Regras)
	}
}

func TestCmdInventarioListasVazias(t *testing.T) {
	codigo, saida := rodar(t, ambienteteste.Novo(t), "inventario")
	if codigo != contrato.SaidaOK {
		t.Fatalf("código = %d, saída %s", codigo, saida)
	}
	for _, campo := range []string{`"claude_md": []`, `"regras": []`, `"skills": []`} {
		if !strings.Contains(saida, campo) {
			t.Errorf("saída sem %s: %s", campo, saida)
		}
	}
}

func TestCmdInventarioArgumentoExtra(t *testing.T) {
	codigo, saida := rodar(t, ambienteteste.Novo(t), "inventario", "x")
	if codigo != contrato.SaidaInvalida {
		t.Errorf("código = %d, quero 2", codigo)
	}
	if msg := erroJSON(t, saida); msg != "uso: curador inventario" {
		t.Errorf("erro = %q", msg)
	}
}

func TestCmdInventarioErroDeLeitura(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("chmod não tira a leitura aqui")
	}
	amb := ambienteteste.Novo(t)
	regra := filepath.Join(amb.ConfigDir, "rules", "r.md")
	if err := os.MkdirAll(filepath.Dir(regra), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(regra, []byte("x\n"), 0o000); err != nil {
		t.Fatal(err)
	}
	codigo, saida := rodar(t, amb, "inventario")
	if codigo != contrato.SaidaErroEstado {
		t.Errorf("código = %d, quero 4", codigo)
	}
	if msg := erroJSON(t, saida); !strings.Contains(msg, regra) {
		t.Errorf("erro = %q", msg)
	}
}
