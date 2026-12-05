package estado

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"github.com/ynfialho/memsift/internal/ambiente/ambienteteste"
	"github.com/ynfialho/memsift/internal/contrato"
)

func linhaTeste(id string) contrato.LinhaRegistro {
	return contrato.LinhaRegistro{
		Tipo:      contrato.RegistroDecisao,
		ID:        id,
		Em:        ambienteteste.Agora,
		Repo:      "r",
		Memoria:   "m.md",
		Nivel:     contrato.NivelGlobal,
		Criados:   []contrato.ArquivoCriado{},
		Alterados: []contrato.ArquivoBackup{},
		Removidos: []contrato.ArquivoBackup{},
	}
}

func TestRegistro(t *testing.T) {
	amb := ambienteteste.Novo(t)

	linhas, err := LerRegistro(amb)
	if err != nil || linhas == nil || len(linhas) != 0 {
		t.Fatalf("registro ausente: linhas=%#v err=%v", linhas, err)
	}

	desfazer := contrato.LinhaRegistro{Tipo: contrato.RegistroDesfazer, ID: "c", Em: ambienteteste.Agora, Alvo: "a"}
	quer := []contrato.LinhaRegistro{linhaTeste("a"), linhaTeste("b"), desfazer}
	for _, l := range quer {
		if err := AcrescentarRegistro(amb, l); err != nil {
			t.Fatal(err)
		}
	}

	dados, err := os.ReadFile(filepath.Join(amb.DataDir, ArquivoRegistro))
	if err != nil {
		t.Fatal(err)
	}
	brutas := strings.Split(strings.TrimSuffix(string(dados), "\n"), "\n")
	if len(brutas) != 3 {
		t.Fatalf("registro com %d linhas: %q", len(brutas), dados)
	}
	if brutas[2] != `{"tipo":"desfazer","id":"c","em":"2026-12-04T20:00:00Z","alvo":"a"}` {
		t.Errorf("linha desfazer = %s", brutas[2])
	}

	linhas, err = LerRegistro(amb)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(linhas, quer) {
		t.Errorf("linhas = %+v\nquero %+v", linhas, quer)
	}
}

func TestLerRegistroArquivo(t *testing.T) {
	casos := []struct {
		nome   string
		texto  string
		ids    []string
		erroEm string
	}{
		{"três linhas", "{\"tipo\":\"decisao\",\"id\":\"a\"}\n{\"tipo\":\"decisao\",\"id\":\"b\"}\n{\"tipo\":\"desfazer\",\"id\":\"c\",\"alvo\":\"a\"}\n", []string{"a", "b", "c"}, ""},
		{"linhas vazias e sem \\n no fim", "\n{\"id\":\"a\"}\n  \n\r\n{\"id\":\"b\"}", []string{"a", "b"}, ""},
		{"linha corrompida", "{\"id\":\"a\"}\n{\"id\":\"b\"}\n{\"id\":\n{\"id\":\"d\"}\n", nil, "linha 3"},
		{"corrompida depois de vazia", "\n\n{\"id\":\"a\"}\nlixo", nil, "linha 4"},
		{"vazio", "", []string{}, ""},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			amb := ambienteteste.Novo(t)
			if err := os.WriteFile(filepath.Join(amb.DataDir, ArquivoRegistro), []byte(c.texto), 0o600); err != nil {
				t.Fatal(err)
			}
			linhas, err := LerRegistro(amb)
			if c.erroEm != "" {
				if err == nil || !strings.Contains(err.Error(), c.erroEm) || !strings.Contains(err.Error(), ArquivoRegistro) {
					t.Errorf("err = %v, quero erro com %q", err, c.erroEm)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			ids := []string{}
			for _, l := range linhas {
				ids = append(ids, l.ID)
			}
			if !reflect.DeepEqual(ids, c.ids) {
				t.Errorf("ids = %v, quero %v", ids, c.ids)
			}
		})
	}
}

func TestLerRegistroPasta(t *testing.T) {
	amb := ambienteteste.Novo(t)
	if err := os.Mkdir(filepath.Join(amb.DataDir, ArquivoRegistro), 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := LerRegistro(amb); err == nil {
		t.Error("registro que é pasta deveria falhar")
	}
	if err := AcrescentarRegistro(amb, linhaTeste("a")); err == nil {
		t.Error("acrescentar em registro que é pasta deveria falhar")
	}
}

func TestNovoID(t *testing.T) {
	amb := ambienteteste.Novo(t)
	formato := regexp.MustCompile(`^20261204T200000Z-[0-9a-f]{4}$`)
	vistos := map[string]bool{}
	for i := 0; i < 50; i++ {
		id := NovoID(amb)
		if !formato.MatchString(id) {
			t.Fatalf("id = %q", id)
		}
		vistos[id] = true
	}
	if len(vistos) < 40 {
		t.Errorf("só %d ids distintos em 50", len(vistos))
	}
}
