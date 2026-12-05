package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/ynfialho/memsift/internal/ambiente"
	"github.com/ynfialho/memsift/internal/ambiente/ambienteteste"
	"github.com/ynfialho/memsift/internal/contrato"
)

func rodar(t *testing.T, amb ambiente.Ambiente, args ...string) (int, string) {
	t.Helper()
	var saida bytes.Buffer
	codigo := Executar(amb, args, strings.NewReader(""), &saida)
	return codigo, saida.String()
}

func erroJSON(t *testing.T, saida string) string {
	t.Helper()
	var e contrato.SaidaErro
	dec := json.NewDecoder(strings.NewReader(saida))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&e); err != nil {
		t.Fatalf("saída não é {\"erro\":...}: %q (%v)", saida, err)
	}
	return e.Erro
}

func TestVersao(t *testing.T) {
	codigo, saida := rodar(t, ambienteteste.Novo(t), "versao")
	if codigo != contrato.SaidaOK {
		t.Fatalf("código = %d", codigo)
	}
	if saida != "{\n  \"versao\": \"dev\"\n}\n" {
		t.Errorf("saída = %q", saida)
	}

	antes := Versao
	t.Cleanup(func() { Versao = antes })
	Versao = "v1.2.3"
	if _, saida := rodar(t, ambienteteste.Novo(t), "--data", "x", "versao"); !strings.Contains(saida, `"versao": "v1.2.3"`) {
		t.Errorf("saída com -ldflags = %q", saida)
	}
}

func TestSubcomandosRegistrados(t *testing.T) {
	quer := []string{"aplicar", "avistamentos", "desfazer", "escopos", "fila", "hook", "inventario",
		"marcar-curado", "memorias", "pendentes", "segredos", "versao"}
	var got []string
	for nome := range subcomandos {
		got = append(got, nome)
	}
	sort.Strings(got)
	if !reflect.DeepEqual(got, quer) {
		t.Errorf("subcomandos = %v, quero %v", got, quer)
	}
}

var implementados = map[string]bool{"versao": true, "segredos": true, "inventario": true, "fila": true, "hook": true, "pendentes": true, "memorias": true, "aplicar": true, "marcar-curado": true, "escopos": true, "desfazer": true, "avistamentos": true}

func TestStubs(t *testing.T) {
	for nome := range subcomandos {
		if implementados[nome] {
			continue
		}
		t.Run(nome, func(t *testing.T) {
			codigo, saida := rodar(t, ambienteteste.Novo(t), nome, "arg")
			if codigo != contrato.SaidaNaoImplementado {
				t.Errorf("código = %d, quero 3", codigo)
			}
			if msg := erroJSON(t, saida); msg != "não implementado" {
				t.Errorf("erro = %q", msg)
			}
		})
	}
}

func TestErrosDeUso(t *testing.T) {
	casos := []struct {
		nome string
		args []string
		erro string
	}{
		{"desconhecido", []string{"xyz"}, "subcomando desconhecido: xyz"},
		{"desconhecido depois de flags", []string{"--data", "d", "xyz", "--cwd=c"}, "subcomando desconhecido: xyz"},
		{"ausente", nil, "subcomando ausente"},
		{"só flags", []string{"--data", "d"}, "subcomando ausente"},
		{"--data sem valor", []string{"versao", "--data"}, "flag --data sem valor"},
		{"--cwd sem valor", []string{"--cwd"}, "flag --cwd sem valor"},
		{"--data= vazio", []string{"--data=", "versao"}, "flag --data com valor vazio"},
		{"--cwd= vazio", []string{"versao", "--cwd="}, "flag --cwd com valor vazio"},
		{"valor é outra flag", []string{"--data", "--cwd", "/x", "fila"}, "flag --data sem valor (veio --cwd)"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			codigo, saida := rodar(t, ambienteteste.Novo(t), c.args...)
			if codigo != contrato.SaidaInvalida {
				t.Errorf("código = %d, quero 2", codigo)
			}
			if msg := erroJSON(t, saida); msg != c.erro {
				t.Errorf("erro = %q, quero %q", msg, c.erro)
			}
		})
	}
}

func TestSepararGlobais(t *testing.T) {
	casos := []struct {
		nome      string
		args      []string
		data, cwd string
		resto     []string
	}{
		{"nada", nil, "", "", []string{}},
		{"antes", []string{"--data", "/d", "--cwd", "/c", "pendentes"}, "/d", "/c", []string{"pendentes"}},
		{"depois", []string{"desfazer", "ID", "--data", "/d", "--forcar", "--cwd", "/c"}, "/d", "/c", []string{"desfazer", "ID", "--forcar"}},
		{"com igual", []string{"--data=/d", "segredos", "-", "--cwd=/c=x"}, "/d", "/c=x", []string{"segredos", "-"}},
		{"repetida vale a última", []string{"--data", "/a", "--data", "/b", "fila"}, "/b", "", []string{"fila"}},
		{"para em --", []string{"avistamentos", "--data", "/d", "--", "--cwd", "/c"}, "/d", "", []string{"avistamentos", "--", "--cwd", "/c"}},
		{"-- no início", []string{"--", "--data", "/d"}, "", "", []string{"--", "--data", "/d"}},
		{"parecida não é flag", []string{"--database", "--cwdx=1", "-data", "x"}, "", "", []string{"--database", "--cwdx=1", "-data", "x"}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			data, cwd, resto, err := SepararGlobais(c.args)
			if err != nil {
				t.Fatal(err)
			}
			if data != c.data || cwd != c.cwd || !reflect.DeepEqual(resto, c.resto) {
				t.Errorf("obtido (%q, %q, %q), quero (%q, %q, %q)", data, cwd, resto, c.data, c.cwd, c.resto)
			}
		})
	}
}

// capturar substitui temporariamente um subcomando para observar o Ambiente que ele recebe.
func capturar(t *testing.T, nome string) (*ambiente.Ambiente, *[]string) {
	t.Helper()
	var amb ambiente.Ambiente
	var args []string
	original := subcomandos[nome]
	t.Cleanup(func() { subcomandos[nome] = original })
	subcomandos[nome] = func(a ambiente.Ambiente, as []string, _ io.Reader, _ io.Writer) int {
		amb, args = a, as
		return 42
	}
	return &amb, &args
}

func TestFlagsSubstituemAmbiente(t *testing.T) {
	base := ambienteteste.Novo(t)
	outro := t.TempDir()
	casos := []struct {
		nome      string
		args      []string
		data, cwd string
		resto     []string
	}{
		{"sem flags mantém", []string{"fila"}, base.DataDir, base.Cwd, []string{}},
		{"absolutas", []string{"fila", "--data", outro, "--cwd=" + outro, "x"}, outro, outro, []string{"x"}},
		{"relativas a partir do Cwd original", []string{"--cwd", "sub", "--data", "dados", "fila"},
			filepath.Join(base.Cwd, "dados"), filepath.Join(base.Cwd, "sub"), []string{}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			amb, args := capturar(t, "fila")
			codigo, _ := rodar(t, base, c.args...)
			if codigo != 42 {
				t.Fatalf("código = %d; o subcomando não foi chamado", codigo)
			}
			if amb.DataDir != c.data || amb.Cwd != c.cwd {
				t.Errorf("DataDir=%q Cwd=%q, quero %q %q", amb.DataDir, amb.Cwd, c.data, c.cwd)
			}
			if amb.Home != base.Home || amb.ConfigDir != base.ConfigDir {
				t.Errorf("Home/ConfigDir mudaram: %+v", amb)
			}
			if !reflect.DeepEqual(*args, c.resto) {
				t.Errorf("args = %q, quero %q", *args, c.resto)
			}
		})
	}
}

func TestHookComFlagInvalidaEmExecutar(t *testing.T) {
	codigo, saida := rodar(t, ambienteteste.Novo(t), "hook", "pre-compact", "--cwd=")
	if codigo != contrato.SaidaOK || saida != "" {
		t.Errorf("código=%d saída=%q, quero 0 e nada", codigo, saida)
	}
}

func TestHookComCuradorAtivo(t *testing.T) {
	amb := ambienteteste.Novo(t)
	amb.CuradorAtivo = true
	chamado, _ := capturar(t, "hook")
	codigo, saida := rodar(t, amb, "hook", "session-end")
	if codigo != contrato.SaidaOK || saida != "" {
		t.Errorf("código=%d saída=%q, quero 0 e nada", codigo, saida)
	}
	if chamado.Home != "" {
		t.Error("cmdHook não deveria ser chamado com CURADOR_ATIVO=1")
	}
	// Só o hook é afetado.
	if codigo, _ := rodar(t, amb, "versao"); codigo != contrato.SaidaOK {
		t.Errorf("versao com CuradorAtivo: código %d", codigo)
	}
	if codigo, _ := rodar(t, amb, "fila"); codigo != contrato.SaidaOK {
		t.Errorf("fila com CuradorAtivo: código %d", codigo)
	}
}

func TestRodar(t *testing.T) {
	falha := func(string, string) (ambiente.Ambiente, error) { return ambiente.Ambiente{}, errors.New("sem home") }
	casos := []struct {
		nome   string
		args   []string
		montar func(*testing.T) func(string, string) (ambiente.Ambiente, error)
		codigo int
		saida  string
	}{
		{
			nome: "passa as flags para montar e executa sem elas",
			args: []string{"versao", "--data", "/d", "--cwd=/c"},
			montar: func(t *testing.T) func(string, string) (ambiente.Ambiente, error) {
				return func(d, c string) (ambiente.Ambiente, error) {
					if d != "/d" || c != "/c" {
						t.Errorf("montar(%q, %q)", d, c)
					}
					return ambienteteste.Novo(t), nil
				}
			},
			codigo: 0,
			saida:  "{\n  \"versao\": \"dev\"\n}\n",
		},
		{
			nome:   "falha ao montar",
			args:   []string{"pendentes"},
			montar: func(*testing.T) func(string, string) (ambiente.Ambiente, error) { return falha },
			codigo: 4,
			saida:  "{\n  \"erro\": \"sem home\"\n}\n",
		},
		{
			nome:   "falha ao montar num hook sai com 0 e calado",
			args:   []string{"hook", "session-end"},
			montar: func(*testing.T) func(string, string) (ambiente.Ambiente, error) { return falha },
			codigo: 0,
			saida:  "",
		},
		{
			nome:   "falha ao montar não impede versao",
			args:   []string{"versao"},
			montar: func(*testing.T) func(string, string) (ambiente.Ambiente, error) { return falha },
			codigo: 0,
			saida:  "{\n  \"versao\": \"dev\"\n}\n",
		},
		{
			nome:   "flag inválida num hook sai com 0 e calado",
			args:   []string{"hook", "session-end", "--data"},
			montar: func(*testing.T) func(string, string) (ambiente.Ambiente, error) { return falha },
			codigo: 0,
			saida:  "",
		},
		{
			nome:   "hook depois de -- não é o subcomando",
			args:   []string{"--data", "--", "hook"},
			montar: func(*testing.T) func(string, string) (ambiente.Ambiente, error) { return falha },
			codigo: 2,
			saida:  "{\n  \"erro\": \"flag --data sem valor (veio --)\"\n}\n",
		},
		{
			nome: "flag inválida não monta",
			args: []string{"versao", "--data"},
			montar: func(t *testing.T) func(string, string) (ambiente.Ambiente, error) {
				return func(string, string) (ambiente.Ambiente, error) {
					t.Error("montar não deveria ser chamado")
					return ambiente.Ambiente{}, nil
				}
			},
			codigo: 2,
			saida:  "{\n  \"erro\": \"flag --data sem valor\"\n}\n",
		},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			var saida bytes.Buffer
			codigo := Rodar(c.args, strings.NewReader(""), &saida, c.montar(t))
			if codigo != c.codigo || saida.String() != c.saida {
				t.Errorf("código=%d saída=%q, quero %d %q", codigo, saida.String(), c.codigo, c.saida)
			}
		})
	}
}

func TestEscreverJSONNaoEscapaHTML(t *testing.T) {
	var b bytes.Buffer
	if err := escreverJSON(&b, map[string]string{"a": "<x> & y"}); err != nil {
		t.Fatal(err)
	}
	if b.String() != "{\n  \"a\": \"<x> & y\"\n}\n" {
		t.Errorf("saída = %q", b.String())
	}
}
