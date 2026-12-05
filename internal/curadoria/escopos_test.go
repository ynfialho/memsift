package curadoria

import (
	"reflect"
	"testing"

	"github.com/ynfialho/memsift/internal/contrato"
)

func TestEscopos(t *testing.T) {
	c := novoCenario(t)
	resp := func(d contrato.Decisao) string { return aplicarUma(t, c, d) }

	idParte := resp(c.decisaoBase(contrato.NivelParteRepositorio))
	sit := c.decisaoBase(contrato.NivelSituacaoParecida)
	sit.Memoria = c.mem("sqlc-generate.md")
	sit.Evidencia = c.evidencia("testes-integracao.md")
	idSit := resp(sit)
	sk := c.decisaoBase(contrato.NivelSkill)
	sk.Memoria = c.mem("testes-integracao.md")
	sk.Evidencia = c.evidencia("testes-integracao.md")
	idSkill := resp(sk)

	esc, err := Escopos(c.amb, false)
	if err != nil {
		t.Fatal(err)
	}
	if esc.Repositorio.Repo != c.repo || esc.Repositorio.Memorias != 0 || esc.Repositorio.Indice.Linhas != 0 {
		t.Errorf("repositorio = %+v", esc.Repositorio)
	}
	if len(esc.ParteRepositorio) != 1 || esc.ParteRepositorio[0].ID != idParte ||
		!reflect.DeepEqual(esc.ParteRepositorio[0].Paths, []string{"queries/**/*.sql"}) ||
		esc.ParteRepositorio[0].Resumo != "Rode sqlc generate depois de mudar queries." {
		t.Errorf("parte_repositorio = %+v", esc.ParteRepositorio)
	}
	if len(esc.SituacaoParecida) != 1 || esc.SituacaoParecida[0].ID != idSit ||
		esc.SituacaoParecida[0].Resumo != "**Quando:** em projetos Go com sqlc" ||
		!reflect.DeepEqual(esc.SituacaoParecida[0].Paths, []string{"**/*.go", "**/sqlc.yaml"}) {
		t.Errorf("situacao_parecida = %+v", esc.SituacaoParecida)
	}
	if len(esc.Skill) != 1 || esc.Skill[0].ID != idSkill || esc.Skill[0].Nome != "regenerar-sqlc" ||
		esc.Skill[0].Descricao != "Use quando editar queries sqlc: regenera o código" {
		t.Errorf("skill = %+v", esc.Skill)
	}
	if len(esc.Global) != 0 || esc.Global == nil {
		t.Errorf("global = %+v", esc.Global)
	}
	if len(esc.DecisoesRecentes) != 3 || esc.DecisoesRecentes[0].ID != idSkill || esc.DecisoesRecentes[2].ID != idParte {
		t.Errorf("recentes = %+v", esc.DecisoesRecentes)
	}

	if _, err := Desfazer(c.amb, idSit, false); err != nil {
		t.Fatal(err)
	}
	esc, _ = Escopos(c.amb, false)
	if len(esc.SituacaoParecida) != 0 || len(esc.DecisoesRecentes) != 2 {
		t.Errorf("depois de desfazer: %+v", esc)
	}

	outro := novoCenario(t)
	outro.amb.DataDir = c.amb.DataDir
	outro.amb.ConfigDir = c.amb.ConfigDir
	esc, err = Escopos(outro.amb, false)
	if err != nil || len(esc.ParteRepositorio) != 0 || len(esc.Skill) != 1 {
		t.Errorf("outro repo sem --todos: %+v, %v", esc, err)
	}
	if len(esc.DecisoesRecentes) != 0 {
		t.Errorf("decisões de outro repo sem --todos: %+v", esc.DecisoesRecentes)
	}
	esc, err = Escopos(outro.amb, true)
	if err != nil || len(esc.ParteRepositorio) != 1 || len(esc.DecisoesRecentes) != 2 {
		t.Errorf("outro repo com --todos: %+v, %v", esc, err)
	}
}

func TestEscopoOmiteDestinoApagado(t *testing.T) {
	c := novoCenario(t)
	d := c.decisaoBase(contrato.NivelGlobal)
	aplicarUma(t, c, d)
	if err := removerArquivo(DestinoDe(c.amb, c.plano(d), d)); err != nil {
		t.Fatal(err)
	}
	esc, err := Escopos(c.amb, false)
	if err != nil || len(esc.Global) != 0 || len(esc.DecisoesRecentes) != 1 {
		t.Errorf("escopos = %+v, %v", esc, err)
	}
}

func TestEscoposLimiteDeRecentes(t *testing.T) {
	c := novoCenario(t)
	for i := 0; i < 25; i++ {
		nome := "m" + string(rune('a'+i)) + ".md"
		escrever(t, c.mem(nome), "---\nname: x\n---\ncorpo\n")
		aplicarUma(t, c, contrato.Decisao{Memoria: c.mem(nome), Nivel: contrato.NivelRepositorio})
	}
	esc, err := Escopos(c.amb, false)
	if err != nil || len(esc.DecisoesRecentes) != 20 {
		t.Errorf("recentes = %d, %v", len(esc.DecisoesRecentes), err)
	}
}
