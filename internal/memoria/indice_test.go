package memoria

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/ynfialho/memsift/internal/contrato"
)

func TestInfoIndiceFixtures(t *testing.T) {
	casos := []struct {
		fixture string
		quero   contrato.InfoIndice
	}{
		{"indiceGrande", contrato.InfoIndice{Linhas: 210, Bytes: 17640, AcimaDoLimite: true}},
		{"quebrado", contrato.InfoIndice{}},
	}
	for _, c := range casos {
		t.Run(c.fixture, func(t *testing.T) {
			got, err := InfoIndice(fixture(c.fixture))
			if err != nil {
				t.Fatal(err)
			}
			if got != c.quero {
				t.Errorf("InfoIndice = %+v, quero %+v", got, c.quero)
			}
		})
	}
	got, err := InfoIndice(fixture("formatoA"))
	if err != nil || got.Linhas != 3 || got.AcimaDoLimite {
		t.Errorf("formatoA = %+v, %v", got, err)
	}
}

func TestInfoIndiceConteudo(t *testing.T) {
	casos := []struct {
		nome     string
		conteudo string
		quero    contrato.InfoIndice
	}{
		{"vazio", "", contrato.InfoIndice{}},
		{"uma linha sem quebra", "a", contrato.InfoIndice{Linhas: 1, Bytes: 1}},
		{"uma linha com quebra", "a\n", contrato.InfoIndice{Linhas: 1, Bytes: 2}},
		{"última sem quebra", "a\nb", contrato.InfoIndice{Linhas: 2, Bytes: 3}},
		{"crlf", "a\r\nb\r\n", contrato.InfoIndice{Linhas: 2, Bytes: 6}},
		{"200 linhas no limite", strings.Repeat("x\n", 200), contrato.InfoIndice{Linhas: 200, Bytes: 400}},
		{"201 linhas", strings.Repeat("x\n", 201), contrato.InfoIndice{Linhas: 201, Bytes: 402, AcimaDoLimite: true}},
		{"25600 bytes no limite", strings.Repeat("x", 25599) + "\n", contrato.InfoIndice{Linhas: 1, Bytes: 25600}},
		{"25601 bytes", strings.Repeat("x", 25600) + "\n", contrato.InfoIndice{Linhas: 1, Bytes: 25601, AcimaDoLimite: true}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			dir := t.TempDir()
			escrever(t, filepath.Join(dir, "MEMORY.md"), c.conteudo)
			got, err := InfoIndice(dir)
			if err != nil {
				t.Fatal(err)
			}
			if got != c.quero {
				t.Errorf("InfoIndice = %+v, quero %+v", got, c.quero)
			}
		})
	}
}

func TestRemoverDoIndice(t *testing.T) {
	casos := []struct {
		nome, conteudo, arquivo string
		removida, depois        string
	}{
		{"meio", "- [A](a.md) — x\n- [B](b.md) — y\n- [C](c.md) — z\n", "b.md", "- [B](b.md) — y", "- [A](a.md) — x\n- [C](c.md) — z\n"},
		{"crlf", "- [A](a.md)\r\n- [B](b.md)\r\n", "a.md", "- [A](a.md)", "- [B](b.md)\r\n"},
		{"última sem quebra", "- [A](a.md)\n- [B](b.md)", "b.md", "- [B](b.md)", "- [A](a.md)\n"},
		{"duplicada remove todas e devolve a primeira", "- [A1](a.md) um\n- [B](b.md)\n- [A2](a.md) dois\n", "a.md", "- [A1](a.md) um", "- [B](b.md)\n"},
		{"ausente não muda", "- [A](a.md)\n", "z.md", "", "- [A](a.md)\n"},
		{"prefixo de outro nome não casa", "- [AB](xa.md)\n- [A](a.md.bak)\n", "a.md", "", "- [AB](xa.md)\n- [A](a.md.bak)\n"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			dir := t.TempDir()
			indice := filepath.Join(dir, "MEMORY.md")
			escrever(t, indice, c.conteudo)
			got, err := RemoverDoIndice(dir, c.arquivo)
			if err != nil {
				t.Fatal(err)
			}
			if got != c.removida {
				t.Errorf("removida = %q, quero %q", got, c.removida)
			}
			if depois := lerTexto(t, indice); depois != c.depois {
				t.Errorf("índice = %q, quero %q", depois, c.depois)
			}
			semTemporarios(t, dir)
		})
	}
}

func TestRemoverDoIndiceSemIndice(t *testing.T) {
	dir := t.TempDir()
	got, err := RemoverDoIndice(dir, "a.md")
	if err != nil || got != "" {
		t.Errorf("RemoverDoIndice = %q, %v", got, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "MEMORY.md")); !os.IsNotExist(err) {
		t.Errorf("não deveria criar MEMORY.md: %v", err)
	}
}

func TestRemoverEReacrescentarNaFixture(t *testing.T) {
	dir := copiarFixture(t, "formatoA")
	indice := filepath.Join(dir, "MEMORY.md")
	original := lerTexto(t, indice)

	linha, err := RemoverDoIndice(dir, "testes-integracao.md")
	if err != nil {
		t.Fatal(err)
	}
	if linha != "- [Testes de integração](testes-integracao.md) — testes de integração usam banco real, nunca mock" {
		t.Fatalf("linha = %q", linha)
	}
	if strings.Contains(lerTexto(t, indice), "testes-integracao.md") {
		t.Fatal("linha não foi removida")
	}
	if err := AcrescentarAoIndice(dir, linha); err != nil {
		t.Fatal(err)
	}
	if err := AcrescentarAoIndice(dir, linha+"\n"); err != nil {
		t.Fatal(err)
	}
	depois := lerTexto(t, indice)
	if strings.Count(depois, linha) != 1 {
		t.Errorf("linha deveria aparecer uma vez:\n%s", depois)
	}
	if contarLinhas(depois) != contarLinhas(original) || len(depois) != len(original) {
		t.Errorf("índice mudou de tamanho: %q → %q", original, depois)
	}
	semTemporarios(t, dir)
}

func TestAcrescentarAoIndice(t *testing.T) {
	casos := []struct {
		nome   string
		existe bool
		antes  string
		linha  string
		depois string
	}{
		{"cria se faltar", false, "", "- [A](a.md)", "- [A](a.md)\n"},
		{"arquivo vazio", true, "", "- [A](a.md)", "- [A](a.md)\n"},
		{"acrescenta no fim", true, "- [A](a.md)\n", "- [B](b.md)", "- [A](a.md)\n- [B](b.md)\n"},
		{"sem quebra no fim", true, "- [A](a.md)", "- [B](b.md)", "- [A](a.md)\n- [B](b.md)\n"},
		{"crlf", true, "- [A](a.md)\r\n", "- [B](b.md)", "- [A](a.md)\r\n- [B](b.md)\r\n"},
		{"idêntica não duplica", true, "- [A](a.md)\n- [B](b.md)\n", "- [A](a.md)", "- [A](a.md)\n- [B](b.md)\n"},
		{"idêntica em crlf não duplica", true, "- [A](a.md)\r\n", "- [A](a.md)\r\n", "- [A](a.md)\r\n"},
		{"parecida acrescenta", true, "- [A](a.md) — x\n", "- [A](a.md)", "- [A](a.md) — x\n- [A](a.md)\n"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			dir := t.TempDir()
			indice := filepath.Join(dir, "MEMORY.md")
			if c.existe {
				escrever(t, indice, c.antes)
			}
			if err := AcrescentarAoIndice(dir, c.linha); err != nil {
				t.Fatal(err)
			}
			if got := lerTexto(t, indice); got != c.depois {
				t.Errorf("índice = %q, quero %q", got, c.depois)
			}
			semTemporarios(t, dir)
		})
	}
}

func TestAcrescentarAoIndiceLinhaVazia(t *testing.T) {
	dir := t.TempDir()
	for _, linha := range []string{"", "\n", "  \r\n"} {
		if err := AcrescentarAoIndice(dir, linha); err == nil {
			t.Errorf("AcrescentarAoIndice(%q) deveria falhar", linha)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "MEMORY.md")); !os.IsNotExist(err) {
		t.Errorf("não deveria criar MEMORY.md: %v", err)
	}
}

func TestEscritaSegueSymlink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks exigem privilégio no Windows")
	}
	dir := t.TempDir()
	alvos := t.TempDir()
	indiceReal := filepath.Join(alvos, "MEMORY.md")
	memoriaReal := filepath.Join(alvos, "m.md")
	escrever(t, indiceReal, "- [A](a.md)\n- [B](b.md)\n")
	escrever(t, memoriaReal, "---\nname: m\n---\nantigo\n")
	for real, link := range map[string]string{indiceReal: filepath.Join(dir, "MEMORY.md"), memoriaReal: filepath.Join(dir, "m.md")} {
		if err := os.Symlink(real, link); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := RemoverDoIndice(dir, "a.md"); err != nil {
		t.Fatal(err)
	}
	if err := AcrescentarAoIndice(dir, "- [C](c.md)"); err != nil {
		t.Fatal(err)
	}
	if err := ReescreverCorpo(filepath.Join(dir, "m.md"), "novo\n"); err != nil {
		t.Fatal(err)
	}
	for _, link := range []string{"MEMORY.md", "m.md"} {
		info, err := os.Lstat(filepath.Join(dir, link))
		if err != nil || info.Mode()&os.ModeSymlink == 0 {
			t.Errorf("%s deixou de ser symlink: %v", link, err)
		}
	}
	if got := lerTexto(t, indiceReal); got != "- [B](b.md)\n- [C](c.md)\n" {
		t.Errorf("índice real = %q", got)
	}
	if got := lerTexto(t, memoriaReal); got != "---\nname: m\n---\nnovo\n" {
		t.Errorf("memória real = %q", got)
	}
	semTemporarios(t, dir)
	semTemporarios(t, alvos)
}

func TestLerEReescreverIdaEVolta(t *testing.T) {
	casos := []string{
		"---\nname: x\n---\n\ncorpo\n",
		"---\nname: x\n---\ncorpo",
		"---\r\nname: x\r\n---\r\n\r\ncorpo\r\n",
		"---\nname: x\n---\n\n\n",
		"sem frontmatter\n",
	}
	for _, original := range casos {
		arquivo := filepath.Join(t.TempDir(), "m.md")
		escrever(t, arquivo, original)
		m, err := Ler(arquivo)
		if err != nil {
			t.Fatal(err)
		}
		if err := ReescreverCorpo(arquivo, m.Corpo); err != nil {
			t.Fatal(err)
		}
		if got := lerTexto(t, arquivo); got != original {
			t.Errorf("ida e volta mudou %q para %q", original, got)
		}
	}
}

func TestAcrescentarAoIndiceSemPasta(t *testing.T) {
	if err := AcrescentarAoIndice(filepath.Join(t.TempDir(), "nada"), "- x"); err == nil {
		t.Error("esperava erro com pasta inexistente")
	}
}

func TestReescreverCorpo(t *testing.T) {
	casos := []struct {
		nome, antes, corpo, depois string
	}{
		{"formato A", "---\nname: x\nmetadata:\n  type: user\n---\n\nantigo\n", "novo\n", "---\nname: x\nmetadata:\n  type: user\n---\n\nnovo\n"},
		{"mantém o separador e ignora quebras no início do novo corpo", "---\na: 1\n---\n\n\nantigo", "\n\nnovo", "---\na: 1\n---\n\n\nnovo"},
		{"fechamento crlf no fim sem quebra", "---\r\na: 1\r\n---", "novo", "---\r\na: 1\r\n---\r\nnovo"},
		{"sem frontmatter não mexe no novo corpo", "x", "\nnovo", "\nnovo"},
		{"crlf", "---\r\nname: x\r\n---\r\nantigo\r\n", "\r\nnovo", "---\r\nname: x\r\n---\r\nnovo"},
		{"fechamento no fim sem quebra", "---\nname: x\n---", "corpo\n", "---\nname: x\n---\ncorpo\n"},
		{"sem frontmatter troca tudo", "só texto\n", "novo\n", "novo\n"},
		{"frontmatter sem fechar troca tudo", "---\nname: x\n", "novo", "novo"},
		{"corpo vazio", "---\na: 1\n---\nantigo", "", "---\na: 1\n---\n"},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			dir := t.TempDir()
			arquivo := filepath.Join(dir, "m.md")
			escrever(t, arquivo, c.antes)
			if err := ReescreverCorpo(arquivo, c.corpo); err != nil {
				t.Fatal(err)
			}
			if got := lerTexto(t, arquivo); got != c.depois {
				t.Errorf("arquivo = %q, quero %q", got, c.depois)
			}
			semTemporarios(t, dir)
		})
	}
}

func TestReescreverCorpoPreservaFrontmatterDaFixture(t *testing.T) {
	for _, fx := range []struct{ fixture, arquivo string }{{"formatoA", "sqlc-generate.md"}, {"formatoB", "revisao-pr.md"}} {
		t.Run(fx.fixture, func(t *testing.T) {
			dir := copiarFixture(t, fx.fixture)
			arquivo := filepath.Join(dir, fx.arquivo)
			antes, err := os.ReadFile(arquivo)
			if err != nil {
				t.Fatal(err)
			}
			_, fim, ok := separarFrontmatter(antes)
			if !ok {
				t.Fatal("fixture sem frontmatter")
			}
			if err := ReescreverCorpo(arquivo, "\nCorpo reescrito.\n"); err != nil {
				t.Fatal(err)
			}
			depois := lerTexto(t, arquivo)
			if depois != string(antes[:fim])+"\nCorpo reescrito.\n" {
				t.Errorf("frontmatter não preservado:\n%s", depois)
			}
			m, err := Ler(arquivo)
			if err != nil || m.Corpo != "Corpo reescrito.\n" || len(m.Avisos) != 0 {
				t.Errorf("releitura = %+v, %v", m, err)
			}
		})
	}
}

func TestReescreverCorpoPreservaPermissao(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permissões não se aplicam")
	}
	arquivo := filepath.Join(t.TempDir(), "m.md")
	escrever(t, arquivo, "x")
	if err := os.Chmod(arquivo, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := ReescreverCorpo(arquivo, "y"); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(arquivo)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("permissão = %v, %v", info.Mode().Perm(), err)
	}
}

func TestReescreverCorpoArquivoInexistente(t *testing.T) {
	if err := ReescreverCorpo(filepath.Join(t.TempDir(), "nao.md"), "x"); err == nil {
		t.Error("esperava erro")
	}
}

func semTemporarios(t *testing.T, dir string) {
	t.Helper()
	entradas, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entradas {
		if strings.Contains(e.Name(), ".tmp-") {
			t.Errorf("temporário esquecido: %s", e.Name())
		}
	}
}
