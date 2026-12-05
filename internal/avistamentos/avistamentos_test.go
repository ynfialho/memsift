package avistamentos

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ynfialho/memsift/internal/ambiente"
	"github.com/ynfialho/memsift/internal/ambiente/ambienteteste"
	"github.com/ynfialho/memsift/internal/contrato"
	"github.com/ynfialho/memsift/internal/estado"
)

func registrar(t *testing.T, amb ambiente.Ambiente, conceito, resumo, repo, mem string) contrato.Conceito {
	t.Helper()
	c, err := Registrar(amb, conceito, resumo, repo, mem)
	if err != nil {
		t.Fatalf("Registrar(%s, %s, %s): %v", conceito, repo, mem, err)
	}
	return c
}

func TestLerSemArquivo(t *testing.T) {
	av, err := Ler(ambienteteste.Novo(t))
	if err != nil {
		t.Fatal(err)
	}
	if av.Versao != contrato.VersaoFormato || av.Conceitos == nil || len(av.Conceitos) != 0 {
		t.Errorf("av = %+v", av)
	}
}

func TestLerVersaoDesconhecida(t *testing.T) {
	amb := ambienteteste.Novo(t)
	if err := os.WriteFile(filepath.Join(amb.DataDir, Arquivo), []byte(`{"versao":99,"conceitos":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Ler(amb); err == nil {
		t.Error("versão 99 deveria falhar")
	}
	if _, err := Registrar(amb, "a", "r", "x", "/m.md"); err == nil {
		t.Error("Registrar sobre versão 99 deveria falhar")
	}
}

func TestLerJSONQuebrado(t *testing.T) {
	amb := ambienteteste.Novo(t)
	if err := os.WriteFile(filepath.Join(amb.DataDir, Arquivo), []byte(`{`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Listar(amb, 0, false); err == nil {
		t.Error("JSON quebrado deveria falhar em Listar")
	}
	if _, err := Buscar(amb, "a"); err == nil {
		t.Error("JSON quebrado deveria falhar em Buscar")
	}
}

func TestLerPreencheOcorrenciasNulas(t *testing.T) {
	amb := ambienteteste.Novo(t)
	if err := os.WriteFile(filepath.Join(amb.DataDir, Arquivo), []byte(`{"versao":1,"conceitos":[{"id":"a","resumo":"r","ocorrencias":null}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	av, err := Ler(amb)
	if err != nil {
		t.Fatal(err)
	}
	if av.Conceitos[0].Ocorrencias == nil {
		t.Error("ocorrencias deveria virar lista vazia")
	}
}

func TestSemDataDir(t *testing.T) {
	amb := ambienteteste.Novo(t)
	amb.DataDir = ""
	chamadas := map[string]func() error{
		"Ler":                     func() error { _, err := Ler(amb); return err },
		"RegistrarSemTrava":       func() error { _, err := RegistrarSemTrava(amb, "a", "r", "x", "/m.md"); return err },
		"RecusarSemTrava":         func() error { _, err := RecusarSemTrava(amb, "a"); return err },
		"MarcarPromovidoSemTrava": func() error { _, err := MarcarPromovidoSemTrava(amb, "a", "d", "global"); return err },
		"Registrar":               func() error { _, err := Registrar(amb, "a", "r", "x", "/m.md"); return err },
	}
	for nome, f := range chamadas {
		if err := f(); !errors.Is(err, ambiente.ErrSemDataDir) {
			t.Errorf("%s: err = %v, quero ErrSemDataDir", nome, err)
		}
	}
}

func TestRegistrar(t *testing.T) {
	amb := ambienteteste.Novo(t)
	c := registrar(t, amb, "go-sqlc-nullable", "  Colunas anuláveis pedem sql.Null*  ", "repo-a", "/a/m.md")
	if c.ID != "go-sqlc-nullable" || c.Resumo != "Colunas anuláveis pedem sql.Null*" {
		t.Errorf("c = %+v", c)
	}
	if len(c.Ocorrencias) != 1 || c.Ocorrencias[0] != (contrato.Ocorrencia{Repo: "repo-a", Memoria: "/a/m.md", Em: ambienteteste.Agora}) {
		t.Errorf("ocorrencias = %+v", c.Ocorrencias)
	}
	if c.Promovido != nil || c.RecusadoEm != nil {
		t.Errorf("novo conceito não deveria vir promovido/recusado: %+v", c)
	}

	depois := ambienteteste.Agora.Add(time.Hour)
	amb.Agora = func() time.Time { return depois }
	c = registrar(t, amb, "go-sqlc-nullable", "", "repo-a", "/a/m.md")
	if len(c.Ocorrencias) != 1 || !c.Ocorrencias[0].Em.Equal(depois) {
		t.Errorf("ocorrência repetida deveria só atualizar em: %+v", c.Ocorrencias)
	}
	if c.Resumo != "Colunas anuláveis pedem sql.Null*" {
		t.Errorf("resumo vazio não deveria apagar o existente: %q", c.Resumo)
	}

	c = registrar(t, amb, "go-sqlc-nullable", "Novo resumo", "repo-a", "/a/outra.md")
	c = registrar(t, amb, "go-sqlc-nullable", "", "repo-b", "/b/m.md")
	if len(c.Ocorrencias) != 3 || c.Resumo != "Colunas anuláveis pedem sql.Null*" {
		t.Errorf("c = %+v", c)
	}
	if ReposDistintos(c) != 2 {
		t.Errorf("ReposDistintos = %d, quero 2", ReposDistintos(c))
	}

	av, err := Ler(amb)
	if err != nil {
		t.Fatal(err)
	}
	if len(av.Conceitos) != 1 || len(av.Conceitos[0].Ocorrencias) != 3 {
		t.Errorf("gravado = %+v", av)
	}
}

func TestRegistrarErros(t *testing.T) {
	casos := []struct {
		nome                          string
		conceito, resumo, repo, memor string
		quero                         error
	}{
		{"id inválido", "Go_SQLC", "r", "x", "/m.md", ErrIDInvalido},
		{"id vazio", "", "r", "x", "/m.md", ErrIDInvalido},
		{"novo sem resumo", "novo", "  ", "x", "/m.md", ErrSemResumo},
		{"repo vazio", "a", "r", " ", "/m.md", ErrEntradaVazia},
		{"memoria vazia", "a", "r", "x", "", ErrEntradaVazia},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			amb := ambienteteste.Novo(t)
			_, err := Registrar(amb, c.conceito, c.resumo, c.repo, c.memor)
			if !errors.Is(err, c.quero) {
				t.Fatalf("err = %v, quero %v", err, c.quero)
			}
			if !EhEntrada(err) {
				t.Errorf("EhEntrada(%v) = false", err)
			}
			if _, errStat := os.Stat(filepath.Join(amb.DataDir, Arquivo)); !errors.Is(errStat, os.ErrNotExist) {
				t.Errorf("nada deveria ser gravado: %v", errStat)
			}
		})
	}
}

func TestRecusar(t *testing.T) {
	amb := ambienteteste.Novo(t)
	registrar(t, amb, "a", "r", "x", "/m.md")
	c, err := Recusar(amb, "a")
	if err != nil {
		t.Fatal(err)
	}
	if c.RecusadoEm == nil || !c.RecusadoEm.Equal(ambienteteste.Agora) {
		t.Errorf("recusado_em = %v", c.RecusadoEm)
	}
	if b, err := Buscar(amb, "a"); err != nil || b.RecusadoEm == nil {
		t.Errorf("Buscar = %+v, %v", b, err)
	}
	registrar(t, amb, "promovido", "r", "x", "/m.md")
	if _, err := MarcarPromovido(amb, "promovido", "d", "global"); err != nil {
		t.Fatal(err)
	}
	if _, err := Recusar(amb, "promovido"); !errors.Is(err, ErrJaPromovido) {
		t.Errorf("recusar promovido: err = %v, quero ErrJaPromovido", err)
	}
	if b, _ := Buscar(amb, "promovido"); b.RecusadoEm != nil {
		t.Errorf("promovido não deveria ficar recusado: %+v", b)
	}
	if _, err := Recusar(amb, "nao-existe"); !errors.Is(err, ErrDesconhecido) {
		t.Errorf("err = %v, quero ErrDesconhecido", err)
	}
	if _, err := Recusar(amb, "Inválido"); !errors.Is(err, ErrIDInvalido) {
		t.Errorf("err = %v, quero ErrIDInvalido", err)
	}
}

func TestMarcarPromovido(t *testing.T) {
	amb := ambienteteste.Novo(t)
	registrar(t, amb, "a", "r", "x", "/m.md")
	c, err := MarcarPromovido(amb, "a", "20261204T200000Z-a1b2", contrato.NivelSituacaoParecida)
	if err != nil {
		t.Fatal(err)
	}
	quero := contrato.Promocao{Decisao: "20261204T200000Z-a1b2", Nivel: contrato.NivelSituacaoParecida, Em: ambienteteste.Agora}
	if c.Promovido == nil || *c.Promovido != quero {
		t.Errorf("promovido = %+v", c.Promovido)
	}
	if _, err := MarcarPromovido(amb, "a", "outra", contrato.NivelGlobal); !errors.Is(err, ErrJaPromovido) {
		t.Errorf("segunda promoção: err = %v, quero ErrJaPromovido", err)
	}
	if b, _ := Buscar(amb, "a"); b.Promovido == nil || b.Promovido.Decisao != "20261204T200000Z-a1b2" {
		t.Errorf("promoção original deveria ficar: %+v", b.Promovido)
	}
	casos := []struct {
		nome, id, decisao, nivel string
		quero                    error
	}{
		{"desconhecido", "b", "d", "global", ErrDesconhecido},
		{"id inválido", "B", "d", "global", ErrIDInvalido},
		{"nivel vazio", "a", "d", " ", ErrNivelInvalido},
		{"decisao vazia", "a", "", "global", ErrEntradaVazia},
	}
	for _, cs := range casos {
		if _, err := MarcarPromovido(amb, cs.id, cs.decisao, cs.nivel); !errors.Is(err, cs.quero) {
			t.Errorf("%s: err = %v, quero %v", cs.nome, err, cs.quero)
		}
	}
}

func TestBuscar(t *testing.T) {
	amb := ambienteteste.Novo(t)
	registrar(t, amb, "a", "r", "x", "/m.md")
	registrar(t, amb, "b", "r2", "y", "/n.md")
	c, err := Buscar(amb, "b")
	if err != nil || c.ID != "b" || c.Resumo != "r2" {
		t.Errorf("Buscar(b) = %+v, %v", c, err)
	}
	if _, err := Buscar(amb, "c"); !errors.Is(err, ErrDesconhecido) {
		t.Errorf("err = %v", err)
	}
	if _, err := Buscar(amb, "-c"); !errors.Is(err, ErrIDInvalido) {
		t.Errorf("err = %v", err)
	}
}

func TestListar(t *testing.T) {
	amb := ambienteteste.Novo(t)
	registrar(t, amb, "um-repo", "r", "x", "/x/a.md")
	registrar(t, amb, "um-repo", "", "x", "/x/b.md")
	for _, id := range []string{"dois-repos", "recusado", "promovido"} {
		registrar(t, amb, id, "r", "x", "/x/"+id+".md")
		registrar(t, amb, id, "", "y", "/y/"+id+".md")
	}
	registrar(t, amb, "tres-repos", "r", "x", "/x/t.md")
	registrar(t, amb, "tres-repos", "", "y", "/y/t.md")
	registrar(t, amb, "tres-repos", "", "z", "/z/t.md")
	if _, err := Recusar(amb, "recusado"); err != nil {
		t.Fatal(err)
	}
	if _, err := MarcarPromovido(amb, "promovido", "d", "global"); err != nil {
		t.Fatal(err)
	}
	casos := []struct {
		min      int
		pend     bool
		esperado []string
	}{
		{0, false, []string{"um-repo", "dois-repos", "recusado", "promovido", "tres-repos"}},
		{1, false, []string{"um-repo", "dois-repos", "recusado", "promovido", "tres-repos"}},
		{2, false, []string{"dois-repos", "recusado", "promovido", "tres-repos"}},
		{3, false, []string{"tres-repos"}},
		{4, false, []string{}},
		{0, true, []string{"um-repo", "dois-repos", "tres-repos"}},
		{2, true, []string{"dois-repos", "tres-repos"}},
	}
	for _, c := range casos {
		got, err := Listar(amb, c.min, c.pend)
		if err != nil {
			t.Fatal(err)
		}
		if got == nil {
			t.Errorf("min=%d pend=%v: lista nil", c.min, c.pend)
		}
		ids := []string{}
		for _, g := range got {
			ids = append(ids, g.ID)
		}
		if len(ids) != len(c.esperado) {
			t.Errorf("min=%d pend=%v: %v, quero %v", c.min, c.pend, ids, c.esperado)
			continue
		}
		for i := range ids {
			if ids[i] != c.esperado[i] {
				t.Errorf("min=%d pend=%v: %v, quero %v", c.min, c.pend, ids, c.esperado)
				break
			}
		}
	}
}

func TestTravaOcupada(t *testing.T) {
	amb := ambienteteste.Novo(t)
	destravar, err := estado.Travar(amb, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer destravar()
	if _, err := RegistrarSemTrava(amb, "a", "r", "x", "/m.md"); err != nil {
		t.Fatalf("SemTrava deveria funcionar com a trava pega: %v", err)
	}
	if _, err := RecusarSemTrava(amb, "a"); err != nil {
		t.Fatal(err)
	}
	if _, err := MarcarPromovidoSemTrava(amb, "a", "d", "global"); err != nil {
		t.Fatal(err)
	}
}

func TestTravaLiberada(t *testing.T) {
	amb := ambienteteste.Novo(t)
	registrar(t, amb, "a", "r", "x", "/m.md")
	if _, err := Recusar(amb, "a"); err != nil {
		t.Fatal(err)
	}
	if _, err := MarcarPromovido(amb, "a", "d", "global"); err != nil {
		t.Fatal(err)
	}
	destravar, err := estado.Travar(amb, 0)
	if err != nil {
		t.Fatalf("trava deveria estar livre: %v", err)
	}
	destravar()
}

func TestEhEntrada(t *testing.T) {
	if EhEntrada(errors.New("disco")) || EhEntrada(nil) || EhEntrada(ambiente.ErrSemDataDir) {
		t.Error("erros comuns não são de entrada")
	}
}

func TestCriaDataDir(t *testing.T) {
	amb := ambienteteste.Novo(t)
	amb.DataDir = filepath.Join(amb.DataDir, "sub", "dir")
	if _, err := RegistrarSemTrava(amb, "a", "r", "x", "/m.md"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(amb.DataDir, Arquivo)); err != nil {
		t.Error(err)
	}
}

func TestPromocaoDesfeitaNaoConta(t *testing.T) {
	amb := ambienteteste.Novo(t)
	registrar(t, amb, "a", "r", "x", "/x/m.md")
	registrar(t, amb, "a", "", "y", "/y/m.md")
	registrar(t, amb, "b", "r", "x", "/x/n.md")
	registrar(t, amb, "b", "", "y", "/y/n.md")
	for _, id := range []string{"a", "b"} {
		if _, err := MarcarPromovido(amb, id, "dec-"+id, contrato.NivelGlobal); err != nil {
			t.Fatal(err)
		}
	}
	if err := estado.AcrescentarRegistro(amb, contrato.LinhaRegistro{Tipo: contrato.RegistroDesfazer, ID: "x1", Em: ambienteteste.Agora, Alvo: "dec-a"}); err != nil {
		t.Fatal(err)
	}
	if got, err := Listar(amb, 2, true); err != nil || len(got) != 1 || got[0].ID != "a" || got[0].Promovido != nil {
		t.Fatalf("pendentes = %+v, %v", got, err)
	}
	c, err := MarcarPromovido(amb, "a", "dec-a2", contrato.NivelSkill)
	if err != nil || c.Promovido == nil || c.Promovido.Decisao != "dec-a2" {
		t.Fatalf("nova promoção = %+v, %v", c, err)
	}
	if b, _ := Buscar(amb, "b"); b.Promovido == nil || b.Promovido.Decisao != "dec-b" {
		t.Errorf("b deveria seguir promovido: %+v", b.Promovido)
	}
}

func TestRegistroIlegivelComPromovido(t *testing.T) {
	amb := ambienteteste.Novo(t)
	registrar(t, amb, "a", "r", "x", "/m.md")
	if _, err := MarcarPromovido(amb, "a", "d", "global"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(amb.DataDir, estado.ArquivoRegistro), 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := Ler(amb); err == nil {
		t.Error("registro ilegível deveria falhar quando há conceito promovido")
	}
}

func TestRegistroIlegivelSemPromovido(t *testing.T) {
	amb := ambienteteste.Novo(t)
	registrar(t, amb, "a", "r", "x", "/m.md")
	if err := os.Mkdir(filepath.Join(amb.DataDir, estado.ArquivoRegistro), 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := Ler(amb); err != nil {
		t.Errorf("sem promovido o registro não deveria ser lido: %v", err)
	}
}
