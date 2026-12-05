package curadoria

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ynfialho/memsift/internal/contrato"
	"github.com/ynfialho/memsift/internal/memoria"
)

func TestDiretorioDeMemoriaConfigurado(t *testing.T) {
	c := novoCenario(t)
	custom := filepath.Join(t.TempDir(), "meu-repo", "memory")
	if err := os.CopyFS(custom, os.DirFS(c.dir)); err != nil {
		t.Fatal(err)
	}
	cfg, _ := json.Marshal(map[string]string{"autoMemoryDirectory": custom})
	escrever(t, filepath.Join(c.amb.ConfigDir, "settings.json"), string(cfg))

	d := contrato.Decisao{Memoria: filepath.Join(custom, "perfil-usuario.md"), Nivel: contrato.NivelDescartar}
	p := contrato.Plano{Versao: 1, Repo: memoria.ChaveRepo(custom), DiretorioMemoria: custom, Raiz: c.raiz, Decisoes: []contrato.Decisao{d}}
	if erros := Validar(c.amb, p); len(erros) != 0 {
		t.Fatalf("diretório configurado deveria valer: %+v", erros)
	}

	sit := c.decisaoBase(contrato.NivelSituacaoParecida)
	sit.Memoria = filepath.Join(custom, "perfil-usuario.md")
	sit.Evidencia = []contrato.Evidencia{
		{Repo: p.Repo, Memoria: filepath.Join(custom, "testes-integracao.md")},
		{Repo: "-outro-projeto", Memoria: c.outroRepo("nulos.md")},
	}
	p.Decisoes = []contrato.Decisao{sit}
	if erros := Validar(c.amb, p); len(erros) != 0 {
		t.Fatalf("evidência do repo atual no diretório configurado deveria valer: %+v", erros)
	}

	sit.Evidencia[0].Memoria = filepath.Join(c.raiz, "solto.md")
	escrever(t, sit.Evidencia[0].Memoria, "x")
	p.Decisoes = []contrato.Decisao{sit}
	if erros := Validar(c.amb, p); len(erros) != 1 || !strings.Contains(erros[0].Erro, "não é uma memória do repo") {
		t.Errorf("evidência solta deveria ser recusada: %+v", erros)
	}
}

func TestDiretorioDeMemoriaRecusado(t *testing.T) {
	casos := []struct {
		nome string
		rel  []string
	}{
		{"subpasta de memory", []string{"projects", "-x", "memory", "sub"}},
		{"irmã de memory", []string{"projects", "-x", "outro"}},
		{"só a pasta do projeto", []string{"projects", "-x"}},
		{"a própria projects", []string{"projects"}},
		{"fora de projects", []string{"outra", "-x", "memory"}},
	}
	for _, tc := range casos {
		t.Run(tc.nome, func(t *testing.T) {
			c := novoCenario(t)
			dir := filepath.Join(append([]string{c.amb.ConfigDir}, tc.rel...)...)
			escrever(t, filepath.Join(dir, "m.md"), "x")
			p := contrato.Plano{
				Versao: 1, Repo: memoria.ChaveRepo(dir), DiretorioMemoria: dir, Raiz: c.raiz,
				Decisoes: []contrato.Decisao{{Memoria: filepath.Join(dir, "m.md"), Nivel: contrato.NivelDescartar}},
			}
			erros := Validar(c.amb, p)
			if len(erros) != 1 || erros[0].Indice != -1 || !strings.Contains(erros[0].Erro, "auto memory") {
				t.Errorf("erros = %+v", erros)
			}
		})
	}
}
