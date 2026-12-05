package memoria

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/ynfialho/memsift/internal/ambiente"
	"github.com/ynfialho/memsift/internal/ambiente/ambienteteste"
)

func TestSanitizar(t *testing.T) {
	casos := []struct{ entrada, quero string }{
		{"/Users/ana/proj/memsift", "-Users-ana-proj-memsift"},
		{`C:\Users\ana\x.y`, "C--Users-ana-x-y"},
		{"abcXYZ019", "abcXYZ019"},
		{"azAZ09", "azAZ09"},
		{"`{@[/:", "------"},
		{"a_b c", "a-b-c"},
		{"projeto-ção", "projeto---o"},
		{"a😀b", "a-b"},
		{"", ""},
	}
	for _, c := range casos {
		if got := sanitizar(c.entrada); got != c.quero {
			t.Errorf("sanitizar(%q) = %q, quero %q", c.entrada, got, c.quero)
		}
	}
}

func TestChaveRepo(t *testing.T) {
	casos := []struct{ dir, quero string }{
		{filepath.Join("/x", "projects", "-Users-ana-proj", "memory"), "-Users-ana-proj"},
		{filepath.Join("/x", "projects", "-Users-ana-proj", "memory") + string(filepath.Separator), "-Users-ana-proj"},
		{filepath.Join("/outro", "lugar", "memory"), "lugar"},
	}
	for _, c := range casos {
		if got := ChaveRepo(c.dir); got != c.quero {
			t.Errorf("ChaveRepo(%q) = %q, quero %q", c.dir, got, c.quero)
		}
	}
}

func TestExpandirHome(t *testing.T) {
	home := filepath.Join("/home", "ana")
	casos := []struct{ entrada, quero string }{
		{"~", home},
		{"~/mem", filepath.Join(home, "mem")},
		{"~/a/b", filepath.Join(home, "a", "b")},
		{"/abs/mem", filepath.FromSlash("/abs/mem")},
		{"~outro/mem", filepath.FromSlash("~outro/mem")},
	}
	for _, c := range casos {
		if got := expandirHome(c.entrada, home); got != c.quero {
			t.Errorf("expandirHome(%q) = %q, quero %q", c.entrada, got, c.quero)
		}
	}
}

func criarDir(t *testing.T, partes ...string) string {
	t.Helper()
	dir := filepath.Join(partes...)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestLocalizarDiretorio(t *testing.T) {
	type preparo struct {
		settings    string
		configurado bool
		nomeProj    bool
		porRaiz     bool
		transcript  bool
	}
	casos := []struct {
		nome  string
		p     preparo
		quero string
		erro  bool
	}{
		{"settings vence tudo", preparo{settings: `{"autoMemoryDirectory":"~/minha-memoria"}`, configurado: true, nomeProj: true, porRaiz: true, transcript: true}, "configurado", false},
		{"settings aponta para pasta inexistente", preparo{settings: `{"autoMemoryDirectory":"~/minha-memoria"}`, nomeProj: true, porRaiz: true}, "nomeProj", false},
		{"settings sem a chave", preparo{settings: `{"outra":1}`, configurado: true, porRaiz: true}, "porRaiz", false},
		{"settings com chave vazia", preparo{settings: `{"autoMemoryDirectory":""}`, configurado: true, porRaiz: true}, "porRaiz", false},
		{"settings inválido", preparo{settings: `{nao e json`, configurado: true, porRaiz: true}, "porRaiz", false},
		{"nome do projeto", preparo{nomeProj: true, porRaiz: true, transcript: true}, "nomeProj", false},
		{"raiz sanitizada", preparo{porRaiz: true, transcript: true}, "porRaiz", false},
		{"pasta do transcript", preparo{transcript: true}, "transcript", false},
		{"nenhum existe", preparo{}, "porRaiz", true},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			amb := ambienteteste.Novo(t)
			amb.NomeProjeto = "projeto-x"
			caminhos := map[string]string{
				"configurado": filepath.Join(amb.Home, "minha-memoria"),
				"nomeProj":    filepath.Join(amb.ConfigDir, "projects", "projeto-x", "memory"),
				"porRaiz":     filepath.Join(amb.ConfigDir, "projects", sanitizar(amb.Cwd), "memory"),
				"transcript":  filepath.Join(amb.Home, "transcripts", "memory"),
			}
			if c.p.settings != "" {
				escrever(t, filepath.Join(amb.ConfigDir, "settings.json"), c.p.settings)
			}
			for chave, criar := range map[string]bool{"configurado": c.p.configurado, "nomeProj": c.p.nomeProj, "porRaiz": c.p.porRaiz, "transcript": c.p.transcript} {
				if criar {
					criarDir(t, caminhos[chave])
				}
			}
			transcript := filepath.Join(amb.Home, "transcripts", "sessao.jsonl")

			dir, raiz, err := LocalizarDiretorio(amb, amb.Cwd, transcript)
			if c.erro != errors.Is(err, ErrSemMemoria) {
				t.Fatalf("err = %v, quero ErrSemMemoria=%v", err, c.erro)
			}
			if !c.erro && err != nil {
				t.Fatalf("erro inesperado: %v", err)
			}
			if dir != caminhos[c.quero] {
				t.Errorf("dir = %q, quero %q (%s)", dir, caminhos[c.quero], c.quero)
			}
			if raiz != amb.Cwd {
				t.Errorf("raiz = %q, quero %q", raiz, amb.Cwd)
			}
		})
	}
}

func TestLocalizarDiretorioSemTranscriptNemNomeProjeto(t *testing.T) {
	amb := ambienteteste.Novo(t)
	dir, _, err := LocalizarDiretorio(amb, amb.Cwd, "")
	if !errors.Is(err, ErrSemMemoria) {
		t.Fatalf("err = %v, quero ErrSemMemoria", err)
	}
	quero := filepath.Join(amb.ConfigDir, "projects", sanitizar(amb.Cwd), "memory")
	if dir != quero {
		t.Errorf("dir = %q, quero %q", dir, quero)
	}
	criarDir(t, amb.ConfigDir, "projects", "memory")
	if dir, _, _ = LocalizarDiretorio(amb, amb.Cwd, ""); dir != quero {
		t.Errorf("com NomeProjeto vazio não deveria usar projects/memory: %q", dir)
	}
}

func TestLocalizarDiretorioCwdVazioUsaAmbiente(t *testing.T) {
	amb := ambienteteste.Novo(t)
	_, raiz, _ := LocalizarDiretorio(amb, "", "")
	if raiz != amb.Cwd {
		t.Errorf("raiz = %q, quero %q", raiz, amb.Cwd)
	}
}

func repoGit(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git não encontrado")
	}
	repo := t.TempDir()
	if saida, err := exec.Command("git", "init", "-q", repo).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v: %s", err, saida)
	}
	real, err := filepath.EvalSymlinks(repo)
	if err != nil {
		t.Fatal(err)
	}
	return real
}

func TestLocalizarDiretorioPelaRaizGit(t *testing.T) {
	repo := repoGit(t)
	sub := criarDir(t, repo, "pkg", "interno")
	amb := ambienteteste.Novo(t)
	esperado := criarDir(t, amb.ConfigDir, "projects", sanitizar(repo), "memory")
	criarDir(t, amb.ConfigDir, "projects", sanitizar(sub), "memory")

	dir, raiz, err := LocalizarDiretorio(amb, sub, "")
	if err != nil {
		t.Fatal(err)
	}
	if raiz != repo {
		t.Errorf("raiz = %q, quero %q", raiz, repo)
	}
	if dir != esperado {
		t.Errorf("dir = %q, quero %q", dir, esperado)
	}
	if ChaveRepo(dir) != sanitizar(repo) {
		t.Errorf("ChaveRepo = %q", ChaveRepo(dir))
	}
}

func TestRaizGitForaDeRepositorio(t *testing.T) {
	cwd := t.TempDir()
	if got := raizGit(cwd); got != cwd {
		t.Errorf("raizGit = %q, quero o próprio cwd %q", got, cwd)
	}
	inexistente := filepath.Join(cwd, "nao-existe")
	if got := raizGit(inexistente); got != inexistente {
		t.Errorf("raizGit = %q, quero %q", got, inexistente)
	}
}

func TestDirConfigurado(t *testing.T) {
	casos := []struct {
		nome, settings, quero string
		ok                    bool
	}{
		{"sem settings", "", "", false},
		{"json inválido", "{", "", false},
		{"sem a chave", `{"x":1}`, "", false},
		{"chave nula", `{"autoMemoryDirectory":null}`, "", false},
		{"chave vazia", `{"autoMemoryDirectory":""}`, "", false},
		{"com til", `{"autoMemoryDirectory":"~/m"}`, "HOME/m", true},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			amb := ambiente.Ambiente{Home: t.TempDir(), ConfigDir: t.TempDir()}
			if c.settings != "" {
				escrever(t, filepath.Join(amb.ConfigDir, "settings.json"), c.settings)
			}
			quero := c.quero
			if quero != "" {
				quero = filepath.Join(amb.Home, "m")
			}
			got, ok := dirConfigurado(amb)
			if got != quero || ok != c.ok {
				t.Errorf("dirConfigurado = %q, %v; quero %q, %v", got, ok, quero, c.ok)
			}
		})
	}
}

func TestDirConfiguradoAbsoluto(t *testing.T) {
	amb := ambiente.Ambiente{Home: t.TempDir(), ConfigDir: t.TempDir()}
	alvo := filepath.Join(t.TempDir(), "mem")
	escrever(t, filepath.Join(amb.ConfigDir, "settings.json"), `{"autoMemoryDirectory":`+quote(filepath.ToSlash(alvo))+`}`)
	got, ok := dirConfigurado(amb)
	if !ok || got != alvo {
		t.Errorf("dirConfigurado = %q, %v; quero %q", got, ok, alvo)
	}
}

func quote(s string) string { return `"` + s + `"` }
