package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/ynfialho/memsift/internal/ambiente/ambienteteste"
	"github.com/ynfialho/memsift/internal/contrato"
)

func resultadoSegredos(t *testing.T, saida string) contrato.ResultadoSegredos {
	t.Helper()
	var r contrato.ResultadoSegredos
	dec := json.NewDecoder(strings.NewReader(saida))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&r); err != nil {
		t.Fatalf("saída inválida %q: %v", saida, err)
	}
	return r
}

type leitorQuebrado struct{}

func (leitorQuebrado) Read([]byte) (int, error) { return 0, errors.New("quebrado") }

func TestCmdSegredos(t *testing.T) {
	segredo := "AKIA" + strings.Repeat("A", 16)
	amb := ambienteteste.Novo(t)
	if err := os.WriteFile(filepath.Join(amb.Cwd, "com.md"), []byte("x\n"+segredo+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(amb.Cwd, "sem.md"), []byte("nada\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	absoluto := filepath.Join(amb.Cwd, "com.md")

	casos := []struct {
		nome    string
		args    []string
		stdin   string
		codigo  int
		achados int
	}{
		{"arquivo com achado", []string{"segredos", "com.md"}, "", 1, 1},
		{"arquivo absoluto", []string{"segredos", absoluto}, "", 1, 1},
		{"arquivo sem achado", []string{"segredos", "sem.md"}, "", 0, 0},
		{"depois de --", []string{"segredos", "--", "com.md"}, "", 1, 1},
		{"stdin com hífen", []string{"segredos", "-"}, segredo, 1, 1},
		{"stdin sem argumento", []string{"segredos"}, "texto " + segredo + " " + segredo, 1, 2},
		{"stdin vazio", []string{"segredos"}, "", 0, 0},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			var saida bytes.Buffer
			codigo := Executar(amb, c.args, strings.NewReader(c.stdin), &saida)
			if codigo != c.codigo {
				t.Errorf("código = %d, quero %d (%s)", codigo, c.codigo, saida.String())
			}
			if strings.Contains(saida.String(), segredo) {
				t.Errorf("saída vaza o segredo: %s", saida.String())
			}
			if !strings.Contains(saida.String(), `"achados": [`) {
				t.Errorf("achados deveria ser lista: %s", saida.String())
			}
			r := resultadoSegredos(t, saida.String())
			if len(r.Achados) != c.achados {
				t.Errorf("achados = %+v, quero %d", r.Achados, c.achados)
			}
		})
	}
}

func TestCmdSegredosSaidaDoContrato(t *testing.T) {
	var saida bytes.Buffer
	codigo := Executar(ambienteteste.Novo(t), []string{"segredos"}, strings.NewReader("a\nb\nAKIA"+strings.Repeat("A", 16)), &saida)
	quer := "{\n  \"achados\": [\n    {\n      \"regra\": \"aws-access-key\",\n      \"linha\": 3,\n      \"trecho\": \"AKIA" + strings.Repeat("*", 16) + "\"\n    }\n  ]\n}\n"
	if codigo != contrato.SaidaNegativa || saida.String() != quer {
		t.Errorf("código %d, saída %q", codigo, saida.String())
	}
}

func TestCmdSegredosErros(t *testing.T) {
	amb := ambienteteste.Novo(t)
	casos := []struct {
		nome   string
		args   []string
		codigo int
		erro   string
	}{
		{"arquivo inexistente", []string{"segredos", "nao-existe.md"}, contrato.SaidaInvalida, "arquivo não encontrado"},
		{"diretório", []string{"segredos", "."}, contrato.SaidaInvalida, "não é um arquivo"},
		{"dois argumentos", []string{"segredos", "a", "b"}, contrato.SaidaInvalida, "uso:"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			codigo, saida := rodar(t, amb, c.args...)
			if codigo != c.codigo {
				t.Errorf("código = %d, quero %d", codigo, c.codigo)
			}
			if msg := erroJSON(t, saida); !strings.HasPrefix(msg, c.erro) {
				t.Errorf("erro = %q, quero prefixo %q", msg, c.erro)
			}
		})
	}

	var saida bytes.Buffer
	if codigo := Executar(amb, []string{"segredos", "-"}, leitorQuebrado{}, &saida); codigo != contrato.SaidaErroEstado {
		t.Errorf("stdin quebrado: código %d", codigo)
	}
	if msg := erroJSON(t, saida.String()); !strings.Contains(msg, "lendo stdin") {
		t.Errorf("erro = %q", msg)
	}
}

func TestCmdSegredosSemPermissao(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("permissão de arquivo não se aplica")
	}
	amb := ambienteteste.Novo(t)
	caminho := filepath.Join(amb.Cwd, "fechado.md")
	if err := os.WriteFile(caminho, []byte("x"), 0o000); err != nil {
		t.Fatal(err)
	}
	codigo, saida := rodar(t, amb, "segredos", caminho)
	if codigo != contrato.SaidaErroEstado {
		t.Errorf("código = %d, quero 4", codigo)
	}
	if msg := erroJSON(t, saida); !strings.HasPrefix(msg, "lendo ") {
		t.Errorf("erro = %q", msg)
	}
}
