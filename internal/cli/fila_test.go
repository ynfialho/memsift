package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/ynfialho/memsift/internal/ambiente"
	"github.com/ynfialho/memsift/internal/ambiente/ambienteteste"
	"github.com/ynfialho/memsift/internal/contrato"
	"github.com/ynfialho/memsift/internal/estado"
)

func TestFilaVazia(t *testing.T) {
	amb := ambienteteste.Novo(t)
	codigo, saida := rodar(t, amb, "fila")
	if codigo != contrato.SaidaOK {
		t.Fatalf("código = %d, saída = %q", codigo, saida)
	}
	if saida != "{\n  \"versao\": 1,\n  \"itens\": []\n}\n" {
		t.Errorf("saída = %q", saida)
	}
	if _, err := os.Stat(filepath.Join(amb.DataDir, estado.ArquivoFila)); !os.IsNotExist(err) {
		t.Errorf("fila não deveria criar fila.json: %v", err)
	}
}

func TestFilaDataDirInexistente(t *testing.T) {
	amb := ambienteteste.Novo(t)
	amb.DataDir = filepath.Join(amb.DataDir, "ainda", "nao", "existe")
	codigo, saida := rodar(t, amb, "fila")
	if codigo != contrato.SaidaOK || !strings.Contains(saida, `"itens": []`) {
		t.Errorf("código = %d, saída = %q", codigo, saida)
	}
}

func TestFilaComItens(t *testing.T) {
	amb := ambienteteste.Novo(t)
	exemplo, err := os.ReadFile(filepath.Join("..", "..", "testdata", "contrato", "fila.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fila contrato.Fila
	if err := json.Unmarshal(exemplo, &fila); err != nil {
		t.Fatal(err)
	}
	for _, it := range fila.Itens {
		if err := estado.Enfileirar(amb, it); err != nil {
			t.Fatal(err)
		}
	}

	codigo, saida := rodar(t, amb, "fila")
	if codigo != contrato.SaidaOK {
		t.Fatalf("código = %d, saída = %q", codigo, saida)
	}
	var got contrato.Fila
	dec := json.NewDecoder(strings.NewReader(saida))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&got); err != nil {
		t.Fatalf("saída inválida %q: %v", saida, err)
	}
	if !reflect.DeepEqual(got, fila) {
		t.Errorf("fila = %+v, quero %+v", got, fila)
	}
	if strings.TrimSpace(saida) != strings.TrimSpace(strings.ReplaceAll(string(exemplo), "\r\n", "\n")) {
		t.Errorf("saída difere do exemplo do contrato:\n%s", saida)
	}
}

func TestFilaErros(t *testing.T) {
	semData := ambienteteste.Novo(t)
	semData.DataDir = ""

	corrompida := ambienteteste.Novo(t)
	if err := os.WriteFile(filepath.Join(corrompida.DataDir, estado.ArquivoFila), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}

	casos := []struct {
		nome   string
		amb    ambiente.Ambiente
		args   []string
		codigo int
		erro   string
	}{
		{"sem --data", semData, []string{"fila"}, contrato.SaidaErroEstado, ambiente.ErrSemDataDir.Error()},
		{"fila corrompida", corrompida, []string{"fila"}, contrato.SaidaErroEstado, estado.ArquivoFila},
		{"argumento a mais", ambienteteste.Novo(t), []string{"fila", "x"}, contrato.SaidaInvalida, "fila não aceita argumentos: x"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			codigo, saida := rodar(t, c.amb, c.args...)
			if codigo != c.codigo {
				t.Errorf("código = %d, quero %d", codigo, c.codigo)
			}
			if msg := erroJSON(t, saida); !strings.Contains(msg, c.erro) {
				t.Errorf("erro = %q, quero conter %q", msg, c.erro)
			}
		})
	}
}
