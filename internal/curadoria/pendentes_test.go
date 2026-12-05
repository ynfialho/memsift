package curadoria

import (
	"os"
	"testing"
	"time"

	"github.com/ynfialho/memsift/internal/ambiente/ambienteteste"
	"github.com/ynfialho/memsift/internal/estado"
)

func removerArquivo(caminho string) error { return os.Remove(caminho) }

func TestPendentesSemMemoria(t *testing.T) {
	amb := ambienteteste.Novo(t)
	res, err := Pendentes(amb)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Memorias) != 0 || res.Memorias == nil || len(res.Avisos) != 1 || res.UltimaCuradoria != nil {
		t.Errorf("res = %+v", res)
	}
}

func TestPendentesFiltraPorUltimaCuradoria(t *testing.T) {
	c := novoCenario(t)
	res, err := Pendentes(c.amb)
	if err != nil || len(res.Memorias) != 3 || res.UltimaCuradoria != nil || res.Repo != c.repo || res.Raiz != c.raiz {
		t.Fatalf("nunca curou: %+v, %v", res, err)
	}
	if res.Indice.Linhas != 3 || res.Memorias[0].Corpo == "" {
		t.Errorf("indice/corpo: %+v", res.Indice)
	}

	casos := []struct {
		quando string
		quer   int
	}{
		{"2026-11-01T00:00:00Z", 3},
		{"2026-11-25T00:00:00Z", 2},
		{"2026-12-03T02:00:00Z", 1},
		{"2026-12-04T00:00:00Z", 0},
	}
	for _, tc := range casos {
		quando, _ := time.Parse(time.RFC3339, tc.quando)
		if err := estado.MarcarCurado(c.amb, c.repo, c.dir, c.raiz, quando); err != nil {
			t.Fatal(err)
		}
		res, err := Pendentes(c.amb)
		if err != nil || len(res.Memorias) != tc.quer || res.UltimaCuradoria == nil || !res.UltimaCuradoria.Equal(quando) {
			t.Errorf("curado em %s: %d memórias (quero %d), %v", tc.quando, len(res.Memorias), tc.quer, err)
		}
	}
}

func TestMemorias(t *testing.T) {
	c := novoCenario(t)
	c.outroRepo("nulos.md")
	lista, err := Memorias(c.amb, false)
	if err != nil || len(lista.Repos) != 1 || len(lista.Repos[0].Memorias) != 3 || lista.Repos[0].Repo != c.repo {
		t.Fatalf("sem --todos: %+v, %v", lista, err)
	}
	lista, err = Memorias(c.amb, true)
	if err != nil || len(lista.Repos) != 2 {
		t.Fatalf("--todos: %+v, %v", lista, err)
	}
	sem := ambienteteste.Novo(t)
	lista, err = Memorias(sem, false)
	if err != nil || lista.Repos == nil || len(lista.Repos) != 0 {
		t.Errorf("sem memória: %+v, %v", lista, err)
	}
}
