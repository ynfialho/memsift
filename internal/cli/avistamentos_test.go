package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ynfialho/memsift/internal/ambiente"
	"github.com/ynfialho/memsift/internal/ambiente/ambienteteste"
	"github.com/ynfialho/memsift/internal/avistamentos"
	"github.com/ynfialho/memsift/internal/contrato"
	"github.com/ynfialho/memsift/internal/memoria"
)

func memoriaEm(t *testing.T, amb ambiente.Ambiente, repo, nome string) string {
	t.Helper()
	dir := filepath.Join(amb.ConfigDir, "projects", repo, "memory")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	arq := filepath.Join(dir, nome)
	if err := os.WriteFile(arq, []byte("---\nname: x\n---\ncorpo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	real, err := filepath.EvalSymlinks(arq)
	if err != nil {
		t.Fatal(err)
	}
	return real
}

func conceitoDe(t *testing.T, amb ambiente.Ambiente, args ...string) contrato.Conceito {
	t.Helper()
	codigo, saida := rodar(t, amb, append([]string{"avistamentos"}, args...)...)
	var c contrato.Conceito
	dec := json.NewDecoder(strings.NewReader(saida))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); codigo != contrato.SaidaOK || err != nil {
		t.Fatalf("código %d, %v\n%s", codigo, err, saida)
	}
	return c
}

func listaDe(t *testing.T, amb ambiente.Ambiente, args ...string) []string {
	t.Helper()
	codigo, saida := rodar(t, amb, append([]string{"avistamentos", "listar"}, args...)...)
	var l contrato.ListaConceitos
	if err := json.Unmarshal([]byte(saida), &l); codigo != contrato.SaidaOK || err != nil || l.Conceitos == nil {
		t.Fatalf("listar %v: código %d, %v\n%s", args, codigo, err, saida)
	}
	ids := []string{}
	for _, c := range l.Conceitos {
		ids = append(ids, c.ID)
	}
	return ids
}

func TestCmdAvistamentos(t *testing.T) {
	amb := ambienteteste.Novo(t)
	memA := memoriaEm(t, amb, "-proj-a", "sqlc.md")
	memB := memoriaEm(t, amb, "-proj-b", "nulos.md")

	if ids := listaDe(t, amb); len(ids) != 0 {
		t.Fatalf("lista inicial = %v", ids)
	}

	c := conceitoDe(t, amb, "registrar", "--conceito", "go-sqlc-nullable", "--memoria", memA, "--resumo", "Colunas anuláveis pedem sql.Null*")
	if c.ID != "go-sqlc-nullable" || c.Resumo != "Colunas anuláveis pedem sql.Null*" || len(c.Ocorrencias) != 1 {
		t.Fatalf("c = %+v", c)
	}
	if o := c.Ocorrencias[0]; o.Repo != "-proj-a" || o.Memoria != memA || !o.Em.Equal(ambienteteste.Agora) {
		t.Errorf("ocorrência = %+v", o)
	}

	amb.Cwd = filepath.Dir(memB)
	c = conceitoDe(t, amb, "registrar", "--conceito=go-sqlc-nullable", "--memoria=nulos.md")
	if len(c.Ocorrencias) != 2 || c.Ocorrencias[1].Repo != memoria.ChaveRepo(filepath.Dir(memB)) || c.Ocorrencias[1].Memoria != memB {
		t.Fatalf("c = %+v", c)
	}

	conceitoDe(t, amb, "registrar", "--conceito", "so-um", "--memoria", memA, "--resumo", "r")
	conceitoDe(t, amb, "registrar", "--conceito", "recusado", "--memoria", memA, "--resumo", "r")
	conceitoDe(t, amb, "registrar", "--conceito", "recusado", "--memoria", memB)

	casos := []struct {
		args  []string
		quero []string
	}{
		{nil, []string{"go-sqlc-nullable", "so-um", "recusado"}},
		{[]string{"--min-repos", "2"}, []string{"go-sqlc-nullable", "recusado"}},
		{[]string{"--min-repos=3"}, []string{}},
		{[]string{"--min-repos", "0"}, []string{"go-sqlc-nullable", "so-um", "recusado"}},
		{[]string{"--pendentes"}, []string{"go-sqlc-nullable", "so-um", "recusado"}},
	}
	for _, cs := range casos {
		if got := listaDe(t, amb, cs.args...); !mesmos(got, cs.quero) {
			t.Errorf("listar %v = %v, quero %v", cs.args, got, cs.quero)
		}
	}

	r := conceitoDe(t, amb, "recusar", "recusado")
	if r.RecusadoEm == nil || !r.RecusadoEm.Equal(ambienteteste.Agora) {
		t.Errorf("recusado_em = %v", r.RecusadoEm)
	}
	if got := listaDe(t, amb, "--min-repos", "2", "--pendentes"); !mesmos(got, []string{"go-sqlc-nullable"}) {
		t.Errorf("pendentes = %v", got)
	}
	if _, err := avistamentos.MarcarPromovido(amb, "go-sqlc-nullable", "d", contrato.NivelGlobal); err != nil {
		t.Fatal(err)
	}
	if got := listaDe(t, amb, "--pendentes", "--min-repos", "2"); len(got) != 0 {
		t.Errorf("pendentes depois de promover = %v", got)
	}
}

func mesmos(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestCmdAvistamentosErros(t *testing.T) {
	amb := ambienteteste.Novo(t)
	mem := memoriaEm(t, amb, "-proj-a", "sqlc.md")
	indice := memoriaEm(t, amb, "-proj-a", "MEMORY.md")
	txt := memoriaEm(t, amb, "-proj-a", "nota.txt")
	fora := filepath.Join(amb.Cwd, "notas.md")
	if err := os.WriteFile(fora, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	fundo := memoriaEm(t, amb, filepath.Join("-proj-a", "memory", "sub"), "x.md")
	casos := []struct {
		nome   string
		args   []string
		codigo int
		erro   string
	}{
		{"sem ação", []string{}, 2, usoAvistamentos},
		{"ação desconhecida", []string{"apagar"}, 2, usoAvistamentos},
		{"listar com solto", []string{"listar", "x"}, 2, usoListar},
		{"listar flag desconhecida", []string{"listar", "--todos"}, 2, usoListar},
		{"listar min sem valor", []string{"listar", "--min-repos"}, 2, usoListar},
		{"listar min inválido", []string{"listar", "--min-repos", "dois"}, 2, ""},
		{"listar min negativo", []string{"listar", "--min-repos=-1"}, 2, ""},
		{"listar pendentes com valor", []string{"listar", "--pendentes=sim"}, 2, usoListar},
		{"listar flag repetida", []string{"listar", "--pendentes", "--pendentes"}, 2, usoListar},
		{"registrar sem conceito", []string{"registrar", "--memoria", mem, "--resumo", "r"}, 2, usoRegistrar},
		{"registrar sem memoria", []string{"registrar", "--conceito", "a", "--resumo", "r"}, 2, usoRegistrar},
		{"registrar conceito vazio", []string{"registrar", "--conceito=", "--memoria", mem, "--resumo", "r"}, 2, usoRegistrar},
		{"registrar com solto", []string{"registrar", "--conceito", "a", "--memoria", mem, "x"}, 2, usoRegistrar},
		{"registrar memória inexistente", []string{"registrar", "--conceito", "a", "--memoria", mem + "x", "--resumo", "r"}, 2, ""},
		{"registrar pasta", []string{"registrar", "--conceito", "a", "--memoria", filepath.Dir(mem), "--resumo", "r"}, 2, ""},
		{"registrar índice", []string{"registrar", "--conceito", "a", "--memoria", indice, "--resumo", "r"}, 2, ""},
		{"registrar não md", []string{"registrar", "--conceito", "a", "--memoria", txt, "--resumo", "r"}, 2, ""},
		{"registrar fora do auto memory", []string{"registrar", "--conceito", "a", "--memoria", fora, "--resumo", "r"}, 2, ""},
		{"registrar em subpasta", []string{"registrar", "--conceito", "a", "--memoria", fundo, "--resumo", "r"}, 2, ""},
		{"registrar id inválido", []string{"registrar", "--conceito", "A_B", "--memoria", mem, "--resumo", "r"}, 2, ""},
		{"registrar novo sem resumo", []string{"registrar", "--conceito", "a", "--memoria", mem}, 2, ""},
		{"recusar sem id", []string{"recusar"}, 2, usoRecusar},
		{"recusar dois ids", []string{"recusar", "a", "b"}, 2, usoRecusar},
		{"recusar flag", []string{"recusar", "--a"}, 2, usoRecusar},
		{"recusar desconhecido", []string{"recusar", "nao-existe"}, 2, ""},
		{"recusar id inválido", []string{"recusar", "Nao"}, 2, ""},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			codigo, saida := rodar(t, amb, append([]string{"avistamentos"}, c.args...)...)
			if codigo != c.codigo {
				t.Errorf("código = %d, quero %d\n%s", codigo, c.codigo, saida)
			}
			msg := erroJSON(t, saida)
			if msg == "" || (c.erro != "" && msg != c.erro) {
				t.Errorf("erro = %q, quero %q", msg, c.erro)
			}
		})
	}
	if _, err := os.Stat(filepath.Join(amb.DataDir, avistamentos.Arquivo)); !os.IsNotExist(err) {
		t.Errorf("nada deveria ser gravado: %v", err)
	}
}

func TestCmdAvistamentosErroDeEstado(t *testing.T) {
	amb := ambienteteste.Novo(t)
	mem := memoriaEm(t, amb, "-proj-a", "sqlc.md")
	if err := os.WriteFile(filepath.Join(amb.DataDir, avistamentos.Arquivo), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"listar"},
		{"registrar", "--conceito", "a", "--memoria", mem, "--resumo", "r"},
		{"recusar", "a"},
	} {
		codigo, saida := rodar(t, amb, append([]string{"avistamentos"}, args...)...)
		if codigo != contrato.SaidaErroEstado || erroJSON(t, saida) == "" {
			t.Errorf("%v: código %d\n%s", args, codigo, saida)
		}
	}
}

func TestCmdAvistamentosDiretorioConfigurado(t *testing.T) {
	amb := ambienteteste.Novo(t)
	custom := filepath.Join(amb.Home, "memorias-custom")
	if err := os.MkdirAll(custom, 0o755); err != nil {
		t.Fatal(err)
	}
	arq := filepath.Join(custom, "ideia.md")
	if err := os.WriteFile(arq, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	outra := filepath.Join(amb.Home, "outra-pasta")
	if err := os.MkdirAll(outra, 0o755); err != nil {
		t.Fatal(err)
	}
	foraDoConfigurado := filepath.Join(outra, "ideia.md")
	if err := os.WriteFile(foraDoConfigurado, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	if codigo, saida := rodar(t, amb, "avistamentos", "registrar", "--conceito", "a", "--memoria", arq, "--resumo", "r"); codigo != contrato.SaidaInvalida {
		t.Fatalf("sem configuração deveria recusar: %d\n%s", codigo, saida)
	}

	cfg, _ := json.Marshal(map[string]string{"autoMemoryDirectory": custom})
	if err := os.WriteFile(filepath.Join(amb.ConfigDir, "settings.json"), cfg, 0o644); err != nil {
		t.Fatal(err)
	}
	c := conceitoDe(t, amb, "registrar", "--conceito", "a", "--memoria", arq, "--resumo", "r")
	real, _ := filepath.EvalSymlinks(arq)
	if len(c.Ocorrencias) != 1 || c.Ocorrencias[0].Memoria != real || c.Ocorrencias[0].Repo != memoria.ChaveRepo(custom) {
		t.Errorf("ocorrência = %+v", c.Ocorrencias)
	}
	if codigo, saida := rodar(t, amb, "avistamentos", "registrar", "--conceito", "a", "--memoria", foraDoConfigurado); codigo != contrato.SaidaInvalida {
		t.Errorf("pasta não configurada deveria recusar: %d\n%s", codigo, saida)
	}
}
