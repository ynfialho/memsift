package estado

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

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
		{"linha corrompida é pulada", "{\"id\":\"a\"}\n{\"id\":\"b\"}\n{\"id\":\n{\"id\":\"d\"}\n", []string{"a", "b", "d"}, ""},
		{"última linha truncada", "\n\n{\"id\":\"a\"}\n{\"id\":\"b", []string{"a"}, ""},
		{"só lixo", "lixo\n{\"id\"\n", []string{}, ""},
		{"JSON válido com tipo errado falha", "{\"id\":\"a\"}\n{\"id\":3}\n", nil, "linha 2"},
		{"JSON válido que não é objeto falha", "[1,2]\n", nil, "linha 1"},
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
	if len(vistos) != 50 {
		t.Errorf("só %d ids distintos em 50", len(vistos))
	}
}

func TestNovoIDNuncaRepeteNoMesmoSegundo(t *testing.T) {
	amb := ambienteteste.Novo(t)
	formato := regexp.MustCompile(`^20261204T200000Z-[0-9a-f]{4}$`)
	vistos := map[string]bool{}
	for i := 0; i < 1000; i++ {
		id := NovoID(amb)
		if !formato.MatchString(id) || vistos[id] {
			t.Fatalf("id %d = %q (repetido: %v)", i, id, vistos[id])
		}
		vistos[id] = true
	}
	depois := amb
	depois.Agora = func() time.Time { return ambienteteste.Agora.Add(time.Second) }
	if id := NovoID(depois); !strings.HasPrefix(id, "20261204T200001Z-") {
		t.Errorf("id no segundo seguinte = %q", id)
	}
}

func TestNovoIDComRelogioVoltando(t *testing.T) {
	amb := ambienteteste.Novo(t)
	amb.Agora = func() time.Time { return ambienteteste.Agora.Add(2 * time.Hour) }
	vistos := map[string]bool{}
	for volta := 0; volta < 3; volta++ {
		for _, desvio := range []time.Duration{0, time.Second, 0} {
			base := ambienteteste.Agora.Add(2*time.Hour + desvio)
			amb.Agora = func() time.Time { return base }
			for i := 0; i < 300; i++ {
				id := NovoID(amb)
				if vistos[id] {
					t.Fatalf("id repetido depois de o relógio voltar: %q", id)
				}
				vistos[id] = true
			}
		}
	}
}

func TestNovoIDSegundoEsgotado(t *testing.T) {
	amb := ambienteteste.Novo(t)
	amb.Agora = func() time.Time { return ambienteteste.Agora.Add(3 * time.Hour) }
	vistos := map[string]bool{}
	for i := 0; i < 1<<16+10; i++ {
		id := NovoID(amb)
		if vistos[id] {
			t.Fatalf("id repetido: %q", id)
		}
		vistos[id] = true
	}
	if id := NovoID(amb); !strings.HasPrefix(id, "20261204T230001Z-") {
		t.Errorf("com o segundo esgotado o id deveria ir para o seguinte, veio %q", id)
	}
}

func TestLerRegistroAnotaLinhasIgnoradas(t *testing.T) {
	amb := ambienteteste.Novo(t)
	texto := "{\"id\":\"a\"}\n{\"id\":\"trunc\n{\"id\":\"b\"}\nlixo"
	if err := os.WriteFile(filepath.Join(amb.DataDir, ArquivoRegistro), []byte(texto), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := LerRegistro(amb); err != nil {
		t.Fatal(err)
	}
	erros, err := os.ReadFile(filepath.Join(amb.DataDir, ArquivoErros))
	if err != nil {
		t.Fatal(err)
	}
	for _, quero := range []string{"lendo registro.jsonl: linha 2 não é JSON", "lendo registro.jsonl: linha 4 não é JSON"} {
		if !strings.Contains(string(erros), quero) {
			t.Errorf("erros.log sem %q: %q", quero, erros)
		}
	}
	if strings.Count(string(erros), "\n") != 2 {
		t.Errorf("esperava 2 linhas em erros.log: %q", erros)
	}
}

func TestNovoIDLembraPoucosSegundos(t *testing.T) {
	amb := ambienteteste.Novo(t)
	for i := 0; i < 3*segundosLembrados; i++ {
		base := ambienteteste.Agora.Add(5*time.Hour + time.Duration(i)*time.Second)
		amb.Agora = func() time.Time { return base }
		NovoID(amb)
	}
	ids.Lock()
	n := len(ids.usados)
	ids.Unlock()
	if n > segundosLembrados {
		t.Errorf("NovoID guarda %d segundos, limite %d", n, segundosLembrados)
	}
}

func TestNovoIDConcorrente(t *testing.T) {
	amb := ambienteteste.Novo(t)
	amb.Agora = func() time.Time { return ambienteteste.Agora.Add(time.Hour) }
	const n = 500
	ids := make(chan string, n)
	var espera sync.WaitGroup
	for i := 0; i < n; i++ {
		espera.Add(1)
		go func() {
			defer espera.Done()
			ids <- NovoID(amb)
		}()
	}
	espera.Wait()
	close(ids)
	vistos := map[string]bool{}
	for id := range ids {
		if vistos[id] {
			t.Fatalf("id repetido: %q", id)
		}
		vistos[id] = true
	}
}

func TestAcrescentarDepoisDeLinhaTruncada(t *testing.T) {
	amb := ambienteteste.Novo(t)
	caminho := filepath.Join(amb.DataDir, ArquivoRegistro)
	if err := os.WriteFile(caminho, []byte("{\"id\":\"a\"}\n{\"id\":\"trunc"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := AcrescentarRegistro(amb, linhaTeste("b")); err != nil {
		t.Fatal(err)
	}
	if err := AcrescentarRegistro(amb, linhaTeste("c")); err != nil {
		t.Fatal(err)
	}
	linhas, err := LerRegistro(amb)
	if err != nil {
		t.Fatal(err)
	}
	ids := []string{}
	for _, l := range linhas {
		ids = append(ids, l.ID)
	}
	if !reflect.DeepEqual(ids, []string{"a", "b", "c"}) {
		t.Errorf("ids = %v", ids)
	}
	dados, err := os.ReadFile(caminho)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(dados), "{\"id\":\"a\"}\n{\"id\":\"trunc\n{") || strings.Count(string(dados), "\n") != 4 {
		t.Errorf("registro = %q", dados)
	}
}
