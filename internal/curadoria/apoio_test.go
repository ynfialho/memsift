package curadoria

import (
	"flag"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ynfialho/memsift/internal/ambiente"
	"github.com/ynfialho/memsift/internal/ambiente/ambienteteste"
	"github.com/ynfialho/memsift/internal/contrato"
	"github.com/ynfialho/memsift/internal/memoria"
)

var atualizarGolden = flag.Bool("atualizar", false, "regrava os arquivos golden")

type cenario struct {
	t    *testing.T
	amb  ambiente.Ambiente
	raiz string
	dir  string
	repo string
}

func novoCenario(t *testing.T) *cenario {
	t.Helper()
	amb := ambienteteste.Novo(t)
	raiz := t.TempDir()
	executarGit(t, raiz, "init", "-q")
	amb.Cwd = raiz
	amb.NomeProjeto = "-" + filepath.Base(raiz)
	dir := filepath.Join(amb.ConfigDir, "projects", amb.NomeProjeto, "memory")
	topo, err := filepath.EvalSymlinks(raiz)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.CopyFS(dir, os.DirFS(filepath.Join("..", "..", "testdata", "autoMemory", "formatoA", "memory"))); err != nil {
		t.Fatal(err)
	}
	return &cenario{t: t, amb: amb, raiz: topo, dir: dir, repo: memoria.ChaveRepo(dir)}
}

func executarGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	saida, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, saida)
	}
	return string(saida)
}

func (c *cenario) mem(nome string) string { return filepath.Join(c.dir, nome) }

func (c *cenario) plano(ds ...contrato.Decisao) contrato.Plano {
	return contrato.Plano{
		Versao: contrato.VersaoFormato, Repo: c.repo, DiretorioMemoria: c.dir, Raiz: c.raiz, Decisoes: ds,
	}
}

func (c *cenario) outroRepo(nome string) string {
	c.t.Helper()
	dir := filepath.Join(c.amb.ConfigDir, "projects", "-outro-projeto", "memory")
	escrever(c.t, filepath.Join(dir, nome), "---\nname: x\n---\ncorpo\n")
	return filepath.Join(dir, nome)
}

func (c *cenario) evidencia(nome string) []contrato.Evidencia {
	return []contrato.Evidencia{
		{Repo: c.repo, Memoria: c.mem(nome)},
		{Repo: "-outro-projeto", Memoria: c.outroRepo("nulos.md")},
	}
}

func (c *cenario) decisaoBase(nivel string) contrato.Decisao {
	d := contrato.Decisao{Memoria: c.mem("perfil-usuario.md"), Nivel: nivel, Motivo: "teste"}
	switch nivel {
	case contrato.NivelParteRepositorio:
		d.Slug, d.Conteudo, d.Paths = "sqlc-regenerar", "Rode sqlc generate depois de mudar queries.", []string{"queries/**/*.sql"}
	case contrato.NivelSituacaoParecida:
		d.Slug, d.Conteudo, d.Paths = "go-sqlc-regenerar", "Rode sqlc generate: depois de mudar queries #1.", []string{"**/*.go", "**/sqlc.yaml"}
		d.Condicao, d.Evidencia, d.Confirmado = "em projetos Go com sqlc", c.evidencia("perfil-usuario.md"), true
	case contrato.NivelSkill:
		d.Slug, d.Conteudo, d.Descricao = "regenerar-sqlc", "1. Rode sqlc generate.\n2. Inclua os gerados no commit.", "Use quando editar queries sqlc: regenera o código"
		d.Evidencia, d.Confirmado = c.evidencia("perfil-usuario.md"), true
	case contrato.NivelGlobal:
		d.Slug, d.Conteudo, d.Confirmado = "respostas-curtas", "Prefira respostas curtas.", true
	case contrato.NivelRepositorio:
		d.Conteudo = ""
	}
	return d
}

func escrever(t testing.TB, caminho, conteudo string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(caminho), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(caminho, []byte(conteudo), 0o644); err != nil {
		t.Fatal(err)
	}
}

func lerTexto(t testing.TB, caminho string) string {
	t.Helper()
	dados, err := os.ReadFile(caminho)
	if err != nil {
		t.Fatal(err)
	}
	return string(dados)
}

func existe(caminho string) bool {
	_, err := os.Lstat(caminho)
	return err == nil
}

func (c *cenario) arvore() map[string]string {
	c.t.Helper()
	res := map[string]string{}
	for _, base := range []string{c.amb.ConfigDir, c.raiz} {
		err := filepath.WalkDir(base, func(p string, e fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if e.IsDir() && e.Name() == ".git" {
				return filepath.SkipDir
			}
			if !e.IsDir() {
				dados, errLer := os.ReadFile(p)
				if errLer != nil {
					return errLer
				}
				res[p] = string(dados)
			}
			return nil
		})
		if err != nil {
			c.t.Fatal(err)
		}
	}
	return res
}

func igual(t *testing.T, antes, depois map[string]string) {
	t.Helper()
	for k, v := range antes {
		if d, ok := depois[k]; !ok {
			t.Errorf("arquivo sumiu: %s", k)
		} else if d != v {
			t.Errorf("arquivo mudou: %s\nantes:\n%s\ndepois:\n%s", k, v, d)
		}
	}
	for k := range depois {
		if _, ok := antes[k]; !ok {
			t.Errorf("arquivo novo: %s", k)
		}
	}
}

func golden(t *testing.T, nome, obtido string) {
	t.Helper()
	caminho := filepath.Join("..", "..", "testdata", "curadoria", nome)
	if *atualizarGolden {
		escrever(t, caminho, obtido)
	}
	if quer := lerTexto(t, caminho); obtido != quer {
		t.Errorf("golden %s difere\n--- obtido ---\n%s\n--- esperado ---\n%s", nome, obtido, quer)
	}
}

func avancando(base time.Time) func() time.Time {
	atual := base
	return func() time.Time {
		atual = atual.Add(time.Second)
		return atual
	}
}

func semDadosDeTeste(s, id, repo, raiz string) string {
	return strings.NewReplacer(id, "ID", repo, "REPO", raiz, "RAIZ").Replace(s)
}
