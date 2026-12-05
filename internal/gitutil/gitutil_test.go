package gitutil

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func exigirGit(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git não encontrado")
	}
}

func rodarGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_SYSTEM="+os.DevNull)
	saida, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, saida)
	}
	return strings.TrimSpace(string(saida))
}

func novoRepo(t *testing.T) string {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	rodarGit(t, dir, "init", "-q")
	return dir
}

func caminhoExclude(t *testing.T, raiz string) string {
	t.Helper()
	p := filepath.FromSlash(rodarGit(t, raiz, "rev-parse", "--git-path", "info/exclude"))
	if !filepath.IsAbs(p) {
		p = filepath.Join(raiz, p)
	}
	return p
}

func folgarTimeoutRaiz(t *testing.T) {
	t.Helper()
	anterior := timeoutRaiz
	timeoutRaiz = 30 * time.Second
	t.Cleanup(func() { timeoutRaiz = anterior })
}

func TestRaizTimeoutPadrao(t *testing.T) {
	if timeoutRaiz != 300*time.Millisecond {
		t.Errorf("timeoutRaiz = %v, quero 300ms", timeoutRaiz)
	}
}

func TestRaiz(t *testing.T) {
	exigirGit(t)
	folgarTimeoutRaiz(t)
	repo := novoRepo(t)
	sub := filepath.Join(repo, "a", "b")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	fora, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	inexistente := filepath.Join(fora, "nao-existe")

	casos := []struct {
		nome   string
		cwd    string
		quero  string
		ehRepo bool
	}{
		{"na raiz", repo, repo, true},
		{"em subpasta", sub, repo, true},
		{"fora de repositório", fora, fora, false},
		{"pasta inexistente", inexistente, inexistente, false},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			got, ok := Raiz(c.cwd)
			if got != c.quero || ok != c.ehRepo {
				t.Errorf("Raiz(%q) = (%q, %v), quero (%q, %v)", c.cwd, got, ok, c.quero, c.ehRepo)
			}
		})
	}
}

func TestRaizSemGit(t *testing.T) {
	cwd := t.TempDir()
	t.Setenv("PATH", t.TempDir())
	got, ok := Raiz(cwd)
	if got != cwd || ok {
		t.Errorf("Raiz sem git = (%q, %v), quero (%q, false)", got, ok, cwd)
	}
}

func TestGarantirExclude(t *testing.T) {
	exigirGit(t)
	const linha = "/.claude/rules/pessoal/"
	casos := []struct {
		nome    string
		inicial *string
		semInfo bool
		quero   string
	}{
		{"arquivo ausente e sem pasta info", nil, true, linha + "\n"},
		{"arquivo vazio", ptr(""), false, linha + "\n"},
		{"termina com quebra", ptr("*.log\n"), false, "*.log\n" + linha + "\n"},
		{"sem quebra no fim", ptr("*.log"), false, "*.log\n" + linha + "\n"},
		{"já presente", ptr("*.log\n" + linha + "\n"), false, "*.log\n" + linha + "\n"},
		{"presente com espaços", ptr("  " + linha + " \t\n"), false, "  " + linha + " \t\n"},
		{"presente com CRLF", ptr("a\r\n" + linha + "\r\n"), false, "a\r\n" + linha + "\r\n"},
		{"presente sem quebra no fim", ptr("a\n" + linha), false, "a\n" + linha},
		{"parecida não conta", ptr("#" + linha + "\n"), false, "#" + linha + "\n" + linha + "\n"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			repo := novoRepo(t)
			arq := caminhoExclude(t, repo)
			if c.semInfo {
				if err := os.RemoveAll(filepath.Dir(arq)); err != nil {
					t.Fatal(err)
				}
			}
			if c.inicial != nil {
				if err := os.WriteFile(arq, []byte(*c.inicial), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			for i := 0; i < 2; i++ {
				if err := GarantirExclude(repo, linha); err != nil {
					t.Fatalf("chamada %d: %v", i+1, err)
				}
			}
			got, err := os.ReadFile(arq)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != c.quero {
				t.Errorf("exclude = %q, quero %q", got, c.quero)
			}
		})
	}
}

func TestGarantirExcludeAparaLinha(t *testing.T) {
	exigirGit(t)
	repo := novoRepo(t)
	if err := GarantirExclude(repo, "  /x/ \n"); err != nil {
		t.Fatal(err)
	}
	if err := GarantirExclude(repo, "/x/"); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(caminhoExclude(t, repo))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(got), "/x/") != 1 || !strings.HasSuffix(string(got), "/x/\n") {
		t.Errorf("exclude = %q", got)
	}
}

func TestGarantirExcludeEmSubpasta(t *testing.T) {
	exigirGit(t)
	repo := novoRepo(t)
	sub := filepath.Join(repo, "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := GarantirExclude(sub, "/y/"); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(repo, ".git", "info", "exclude"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(string(got), "/y/\n") {
		t.Errorf("exclude = %q", got)
	}
	if _, err := os.Stat(filepath.Join(sub, ".git")); err == nil {
		t.Error("criou .git na subpasta")
	}
}

func TestGarantirExcludeWorktree(t *testing.T) {
	exigirGit(t)
	repo := novoRepo(t)
	rodarGit(t, repo, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "-q", "--allow-empty", "-m", "inicial")
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	wt := filepath.Join(base, "wt")
	rodarGit(t, repo, "worktree", "add", "-q", wt)
	folgarTimeoutRaiz(t)

	raiz, ok := Raiz(wt)
	if !ok || raiz != wt {
		t.Fatalf("Raiz(worktree) = (%q, %v), quero (%q, true)", raiz, ok, wt)
	}
	const linha = "/.claude/rules/pessoal/"
	for i := 0; i < 2; i++ {
		if err := GarantirExclude(wt, linha); err != nil {
			t.Fatal(err)
		}
	}
	comum, err := os.ReadFile(filepath.Join(repo, ".git", "info", "exclude"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(comum), linha) != 1 {
		t.Errorf("exclude comum = %q, quero uma linha %q", comum, linha)
	}
	if _, err := os.Stat(filepath.Join(wt, ".git", "info")); err == nil {
		t.Error("gravou info/ dentro do arquivo .git do worktree")
	}
}

func TestGarantirExcludeErros(t *testing.T) {
	exigirGit(t)
	repo := novoRepo(t)
	fora := t.TempDir()
	casos := []struct {
		nome  string
		raiz  string
		linha string
	}{
		{"linha vazia", repo, ""},
		{"só espaços", repo, "   "},
		{"quebra no meio", repo, "a\nb"},
		{"retorno no meio", repo, "a\rb"},
		{"fora de repositório", fora, "/x/"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			if err := GarantirExclude(c.raiz, c.linha); err == nil {
				t.Error("quero erro")
			}
		})
	}
	if _, err := os.Stat(filepath.Join(fora, ".git")); err == nil {
		t.Error("criou .git fora de repositório")
	}
	var saida *exec.ExitError
	if err := GarantirExclude(fora, "/x/"); !errors.As(err, &saida) {
		t.Errorf("erro fora de repositório = %v, quero o erro do git", err)
	}
	t.Setenv("PATH", t.TempDir())
	if err := GarantirExclude(repo, "/x/"); !errors.Is(err, exec.ErrNotFound) {
		t.Errorf("erro sem git = %v, quero exec.ErrNotFound", err)
	}
}

func TestGarantirExcludeArquivoIlegivel(t *testing.T) {
	exigirGit(t)
	repo := novoRepo(t)
	arq := caminhoExclude(t, repo)
	if err := os.RemoveAll(arq); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(arq, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := GarantirExclude(repo, "/x/"); err == nil {
		t.Error("quero erro quando info/exclude é uma pasta")
	}
}

func ptr(s string) *string { return &s }
