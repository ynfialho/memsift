package contrato

import (
	"bufio"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

const pastaExemplos = "../../testdata/contrato"

// exemplos liga cada arquivo de testdata/contrato à struct que o representa.
var exemplos = map[string]func() any{
	"fila.json":                  func() any { return new(Fila) },
	"curadoria.json":             func() any { return new(Curadoria) },
	"memoria.json":               func() any { return new(Memoria) },
	"pendentes.json":             func() any { return new(Pendentes) },
	"pendentes_nunca_curou.json": func() any { return new(Pendentes) },
	"memorias.json":              func() any { return new(ListaMemorias) },
	"inventario.json":            func() any { return new(Inventario) },
	"segredos.json":              func() any { return new(ResultadoSegredos) },
	"plano.json":                 func() any { return new(Plano) },
	"aplicar.json":               func() any { return new(ResultadoAplicar) },
	"registro.jsonl":             func() any { return new(LinhaRegistro) },
	"escopos.json":               func() any { return new(Escopos) },
	"avistamentos.json":          func() any { return new(Avistamentos) },
	"avistamentos_listar.json":   func() any { return new(ListaConceitos) },
	"versao.json":                func() any { return new(SaidaVersao) },
	"erro.json":                  func() any { return new(SaidaErro) },
	"marcar_curado.json":         func() any { return new(ResultadoMarcarCurado) },
	"desfazer.json":              func() any { return new(ResultadoDesfazer) },
	"hook_entrada.json":          func() any { return new(EntradaHook) },
	"hook_session_start.json":    func() any { return new(SaidaHook) },
}

// TestExemplosDoContrato decodifica cada exemplo com DisallowUnknownFields e
// confere que codificar de volta dá o mesmo JSON (mesmos campos, mesmos valores).
func TestExemplosDoContrato(t *testing.T) {
	for nome, nova := range exemplos {
		t.Run(nome, func(t *testing.T) {
			dados, err := os.ReadFile(filepath.Join(pastaExemplos, nome))
			if err != nil {
				t.Fatalf("lendo exemplo: %v", err)
			}
			var documentos [][]byte
			if strings.HasSuffix(nome, ".jsonl") {
				sc := bufio.NewScanner(bytes.NewReader(dados))
				for sc.Scan() {
					if linha := bytes.TrimSpace(sc.Bytes()); len(linha) > 0 {
						documentos = append(documentos, append([]byte(nil), linha...))
					}
				}
			} else {
				documentos = [][]byte{dados}
			}
			if len(documentos) == 0 {
				t.Fatal("exemplo vazio")
			}
			for i, doc := range documentos {
				conferirIdaEVolta(t, i, doc, nova())
			}
		})
	}
}

func conferirIdaEVolta(t *testing.T, i int, doc []byte, alvo any) {
	t.Helper()
	dec := json.NewDecoder(bytes.NewReader(doc))
	dec.DisallowUnknownFields()
	if err := dec.Decode(alvo); err != nil {
		t.Fatalf("documento %d: decodificando: %v", i, err)
	}
	if dec.More() {
		t.Fatalf("documento %d: sobrou conteúdo depois do JSON", i)
	}
	codificado, err := json.Marshal(alvo)
	if err != nil {
		t.Fatalf("documento %d: codificando: %v", i, err)
	}
	var original, devolta any
	if err := json.Unmarshal(doc, &original); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(codificado, &devolta); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(original, devolta) {
		t.Errorf("documento %d: ida e volta mudou o JSON\noriginal: %s\nde volta: %s", i, doc, codificado)
	}
}

// TestTodoExemploTemStruct garante que nenhum exemplo novo fica sem teste.
func TestTodoExemploTemStruct(t *testing.T) {
	entradas, err := os.ReadDir(pastaExemplos)
	if err != nil {
		t.Fatal(err)
	}
	vistos := map[string]bool{}
	for _, e := range entradas {
		ext := filepath.Ext(e.Name())
		if ext != ".json" && ext != ".jsonl" {
			continue
		}
		vistos[e.Name()] = true
		if _, ok := exemplos[e.Name()]; !ok {
			t.Errorf("%s não está mapeado em exemplos", e.Name())
		}
	}
	for nome := range exemplos {
		if !vistos[nome] {
			t.Errorf("%s está mapeado mas não existe em %s", nome, pastaExemplos)
		}
	}
}

func TestLinhaRegistroMarshal(t *testing.T) {
	em := time.Date(2026, 12, 4, 20, 15, 0, 0, time.UTC)
	casos := []struct {
		nome  string
		linha LinhaRegistro
		quer  string
	}{
		{
			nome:  "desfazer leva só tipo, id, em e alvo",
			linha: LinhaRegistro{Tipo: RegistroDesfazer, ID: "b", Em: em, Alvo: "a", Repo: "ignorado"},
			quer:  `{"tipo":"desfazer","id":"b","em":"2026-12-04T20:15:00Z","alvo":"a"}`,
		},
		{
			nome:  "decisão sem listas grava [] e campos vazios",
			linha: LinhaRegistro{Tipo: RegistroDecisao, ID: "a", Em: em, Nivel: NivelRepositorio, Alvo: "ignorado"},
			quer:  `{"tipo":"decisao","id":"a","em":"2026-12-04T20:15:00Z","repo":"","memoria":"","nivel":"repositorio","motivo":"","destino":"","criados":[],"alterados":[],"removidos":[],"linha_indice_removida":"","conceito":""}`,
		},
		{
			nome: "decisão com listas e conceito",
			linha: LinhaRegistro{
				Tipo: RegistroDecisao, ID: "a", Em: em, Repo: "r", Memoria: "m", Nivel: NivelSkill,
				Motivo: "mot", Destino: "d", Criados: []ArquivoCriado{{Arquivo: "c", Sha256: "h"}},
				Alterados: []ArquivoBackup{{Arquivo: "x", Backup: "bx"}}, Removidos: []ArquivoBackup{{Arquivo: "y", Backup: "by"}},
				LinhaIndiceRemovida: "- [t](m.md) — g", Conceito: "k",
			},
			quer: `{"tipo":"decisao","id":"a","em":"2026-12-04T20:15:00Z","repo":"r","memoria":"m","nivel":"skill","motivo":"mot","destino":"d","criados":[{"arquivo":"c","sha256":"h"}],"alterados":[{"arquivo":"x","backup":"bx"}],"removidos":[{"arquivo":"y","backup":"by"}],"linha_indice_removida":"- [t](m.md) — g","conceito":"k"}`,
		},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			got, err := json.Marshal(c.linha)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != c.quer {
				t.Errorf("\nobtido: %s\nquero:  %s", got, c.quer)
			}
			// Também como ponteiro e dentro de uma lista (como em Escopos).
			got2, _ := json.Marshal([]*LinhaRegistro{&c.linha})
			if string(got2) != "["+c.quer+"]" {
				t.Errorf("como ponteiro: %s", got2)
			}
		})
	}
}

func TestNiveis(t *testing.T) {
	quer := []string{"descartar", "repositorio", "parte_repositorio", "situacao_parecida", "skill", "global"}
	if !reflect.DeepEqual(Niveis, quer) {
		t.Errorf("Niveis = %v, quero %v", Niveis, quer)
	}
}

func TestCodigosDeSaida(t *testing.T) {
	got := []int{SaidaOK, SaidaNegativa, SaidaInvalida, SaidaNaoImplementado, SaidaErroEstado}
	if !reflect.DeepEqual(got, []int{0, 1, 2, 3, 4}) {
		t.Errorf("códigos de saída = %v", got)
	}
}
