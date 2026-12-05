package memoria

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/ynfialho/memsift/internal/ambiente/ambienteteste"
	"github.com/ynfialho/memsift/internal/contrato"
)

func TestLerFixtures(t *testing.T) {
	casos := []struct {
		fixture, arquivo  string
		titulo, descricao string
		tipo              string
		modificado        string
		fonte             string
		corpoComeca       string
		avisos            int
	}{
		{"formatoA", "sqlc-generate.md", "sqlc-generate", "Sempre rodar sqlc generate depois de mudar arquivos em queries/", "feedback", "2026-12-03T02:37:03.554Z", contrato.FonteMetadataModified, "Depois de alterar", 0},
		{"formatoA", "perfil-usuario.md", "perfil-usuario", "Engenheira backend sênior; prefere respostas curtas e em português", "user", "2026-11-20T09:12:45.120Z", contrato.FonteMetadataModified, "Engenheira backend com", 0},
		{"formatoB", "deploy-staging.md", "deploy-staging", "Deploy de staging só pelo pipeline, nunca kubectl apply manual", "project", "2026-12-01T18:30:00Z", contrato.FonteModified, "O ambiente de staging", 0},
		{"formatoB", "revisao-pr.md", "revisao-pr", "PRs pequenos, um assunto por PR", "feedback", "2026-11-15T11:00:00Z", contrato.FonteModified, "Abra PRs pequenos", 0},
		{"quebrado", "sem-frontmatter.md", "sem-frontmatter", "", "", "", contrato.FonteMtime, "Migrações ficam em", 1},
		{"quebrado", "yaml-invalido.md", "yaml-invalido", "", "", "", contrato.FonteMtime, "---\nname: yaml-invalido", 1},
	}
	for _, c := range casos {
		t.Run(c.fixture+"/"+c.arquivo, func(t *testing.T) {
			caminho := filepath.Join(fixture(c.fixture), c.arquivo)
			m, err := Ler(caminho)
			if err != nil {
				t.Fatal(err)
			}
			if m.Arquivo != caminho || m.NomeArquivo != c.arquivo {
				t.Errorf("arquivo = %q, nome = %q", m.Arquivo, m.NomeArquivo)
			}
			if m.Titulo != c.titulo || m.Descricao != c.descricao || m.Tipo != c.tipo {
				t.Errorf("titulo/descricao/tipo = %q / %q / %q", m.Titulo, m.Descricao, m.Tipo)
			}
			if m.FonteModificado != c.fonte {
				t.Errorf("fonte = %q, quero %q", m.FonteModificado, c.fonte)
			}
			quero := c.modificado
			if c.fonte == contrato.FonteMtime {
				info, _ := os.Stat(caminho)
				quero = info.ModTime().UTC().Format(time.RFC3339Nano)
			}
			if !m.Modificado.Equal(data3339(t, quero)) || m.Modificado.Location() != time.UTC {
				t.Errorf("modificado = %v, quero %s em UTC", m.Modificado, quero)
			}
			if !strings.HasPrefix(m.Corpo, c.corpoComeca) {
				t.Errorf("corpo começa com %q, quero %q", primeiros(m.Corpo), c.corpoComeca)
			}
			if len(m.Avisos) != c.avisos || m.Avisos == nil {
				t.Errorf("avisos = %#v, quero %d", m.Avisos, c.avisos)
			}
		})
	}
}

func primeiros(s string) string {
	if len(s) > 30 {
		return s[:30]
	}
	return s
}

func TestLerCasosEspeciais(t *testing.T) {
	mtime := time.Date(2026, 10, 1, 12, 0, 0, 0, time.UTC)
	casos := []struct {
		nome, conteudo string
		titulo, tipo   string
		descricao      string
		modificado     string
		fonte          string
		corpo          string
		avisos         int
	}{
		{"crlf formato A", "---\r\nname: x\r\ndescription: d\r\nmetadata:\r\n  type: user\r\n  modified: 2026-12-02T10:00:00Z\r\n---\r\n\r\ncorpo\r\n", "x", "user", "d", "2026-12-02T10:00:00Z", contrato.FonteMetadataModified, "corpo\r\n", 0},
		{"modified como string", "---\nname: x\nmodified: \"2026-12-02T10:00:00+03:00\"\n---\ncorpo\n", "x", "", "", "2026-12-02T07:00:00Z", contrato.FonteModified, "corpo\n", 0},
		{"metadata.modified vence modified", "---\nmodified: 2026-01-01T00:00:00Z\nmetadata:\n  modified: 2026-02-02T00:00:00Z\n---\n", "caso", "", "", "2026-02-02T00:00:00Z", contrato.FonteMetadataModified, "", 0},
		{"metadata.type vence type", "---\ntype: project\nmetadata:\n  type: feedback\n---\n", "caso", "feedback", "", "2026-10-01T12:00:00Z", contrato.FonteMtime, "", 0},
		{"metadata sem type usa type", "---\ntype: project\nmetadata:\n  node_type: memory\n---\n", "caso", "project", "", "2026-10-01T12:00:00Z", contrato.FonteMtime, "", 0},
		{"metadata.modified ilegível cai para modified", "---\nmodified: 2026-03-03T00:00:00Z\nmetadata:\n  modified: ontem\n---\n", "caso", "", "", "2026-03-03T00:00:00Z", contrato.FonteModified, "", 1},
		{"modified ilegível cai para mtime", "---\nmodified: [1, 2]\n---\n", "caso", "", "", "2026-10-01T12:00:00Z", contrato.FonteMtime, "", 1},
		{"modified só com data", "---\nmodified: \"2026-04-05\"\n---\n", "caso", "", "", "2026-04-05T00:00:00Z", contrato.FonteModified, "", 0},
		{"frontmatter vazio", "---\n---\ncorpo", "caso", "", "", "2026-10-01T12:00:00Z", contrato.FonteMtime, "corpo", 0},
		{"frontmatter sem fechar", "---\nname: x\ncorpo", "caso", "", "", "2026-10-01T12:00:00Z", contrato.FonteMtime, "---\nname: x\ncorpo", 1},
		{"delimitador com espaço não vale", "--- \nname: x\n---\n", "caso", "", "", "2026-10-01T12:00:00Z", contrato.FonteMtime, "--- \nname: x\n---\n", 1},
		{"fechamento no fim sem quebra", "---\nname: x\n---", "x", "", "", "2026-10-01T12:00:00Z", contrato.FonteMtime, "", 0},
		{"--- dentro do corpo", "---\nname: x\n---\ntexto\n---\nmais\n", "x", "", "", "2026-10-01T12:00:00Z", contrato.FonteMtime, "texto\n---\nmais\n", 0},
		{"name numérico e metadata escalar", "---\nname: 42\ndescription: [a]\nmetadata: oi\ntype: true\n---\n", "42", "true", "", "2026-10-01T12:00:00Z", contrato.FonteMtime, "", 0},
		{"linha em branco dentro do frontmatter", "---\nname: x\n\ndescription: d\n---\ncorpo", "x", "", "d", "2026-10-01T12:00:00Z", contrato.FonteMtime, "corpo", 0},
		{"name lista e type mapa", "---\nname: [a]\ntype: {a: 1}\n---\n", "caso", "", "", "2026-10-01T12:00:00Z", contrato.FonteMtime, "", 0},
		{"arquivo vazio", "", "caso", "", "", "2026-10-01T12:00:00Z", contrato.FonteMtime, "", 1},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			caminho := filepath.Join(t.TempDir(), "caso.md")
			escrever(t, caminho, c.conteudo)
			if err := os.Chtimes(caminho, mtime, mtime); err != nil {
				t.Fatal(err)
			}
			m, err := Ler(caminho)
			if err != nil {
				t.Fatal(err)
			}
			if m.Titulo != c.titulo || m.Tipo != c.tipo || m.Descricao != c.descricao {
				t.Errorf("titulo/tipo/descricao = %q / %q / %q", m.Titulo, m.Tipo, m.Descricao)
			}
			if !m.Modificado.Equal(data3339(t, c.modificado)) || m.FonteModificado != c.fonte {
				t.Errorf("modificado = %v (%s), quero %s (%s)", m.Modificado, m.FonteModificado, c.modificado, c.fonte)
			}
			if m.Corpo != c.corpo {
				t.Errorf("corpo = %q, quero %q", m.Corpo, c.corpo)
			}
			if len(m.Avisos) != c.avisos {
				t.Errorf("avisos = %#v, quero %d", m.Avisos, c.avisos)
			}
		})
	}
}

func TestLerArquivoInexistente(t *testing.T) {
	caminho := filepath.Join(t.TempDir(), "nao.md")
	if _, err := Ler(caminho); err == nil || !strings.Contains(err.Error(), caminho) {
		t.Errorf("err = %v, quero erro citando %s", err, caminho)
	}
}

func nomes(ms []contrato.Memoria) []string {
	r := []string{}
	for _, m := range ms {
		r = append(r, m.NomeArquivo)
	}
	return r
}

func TestListar(t *testing.T) {
	casos := []struct {
		fixture string
		quero   []string
	}{
		{"formatoA", []string{"perfil-usuario.md", "sqlc-generate.md", "testes-integracao.md"}},
		{"formatoB", []string{"deploy-staging.md", "revisao-pr.md"}},
		{"quebrado", []string{"sem-frontmatter.md", "yaml-invalido.md"}},
		{"indiceGrande", []string{}},
	}
	for _, c := range casos {
		t.Run(c.fixture, func(t *testing.T) {
			ms, err := Listar(fixture(c.fixture))
			if err != nil {
				t.Fatal(err)
			}
			if got := nomes(ms); !reflect.DeepEqual(got, c.quero) {
				t.Errorf("Listar = %v, quero %v", got, c.quero)
			}
		})
	}
}

func TestListarIgnoraPastasEOrdena(t *testing.T) {
	dir := t.TempDir()
	escrever(t, filepath.Join(dir, "b.md"), "b")
	escrever(t, filepath.Join(dir, "a.md"), "a")
	escrever(t, filepath.Join(dir, "MEMORY.md"), "- [a](a.md)")
	escrever(t, filepath.Join(dir, ".oculto.md"), "x")
	escrever(t, filepath.Join(dir, "c.md.bak"), "x")
	criarDir(t, dir, "pasta.md")
	ms, err := Listar(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := nomes(ms); !reflect.DeepEqual(got, []string{"a.md", "b.md"}) {
		t.Errorf("Listar = %v", got)
	}
}

func TestListarArquivoIlegivelViraAviso(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("permissões não se aplicam")
	}
	dir := t.TempDir()
	escrever(t, filepath.Join(dir, "a.md"), "---\nname: a\n---\n")
	trancado := filepath.Join(dir, "b.md")
	escrever(t, trancado, "x")
	if err := os.Chmod(trancado, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(trancado, 0o644) })
	ms, err := Listar(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(ms) != 2 {
		t.Fatalf("Listar = %v", nomes(ms))
	}
	b := ms[1]
	if b.NomeArquivo != "b.md" || b.Titulo != "b" || b.Arquivo != trancado || len(b.Avisos) != 1 || b.FonteModificado != contrato.FonteMtime {
		t.Errorf("memória ilegível = %+v", b)
	}
	if len(ms[0].Avisos) != 0 {
		t.Errorf("a.md não deveria ter avisos: %v", ms[0].Avisos)
	}
}

func TestListarDiretorioInexistente(t *testing.T) {
	if _, err := Listar(filepath.Join(t.TempDir(), "nada")); err == nil {
		t.Error("esperava erro")
	}
	if _, err := ContarModificadasDesde(filepath.Join(t.TempDir(), "nada"), nil); err == nil {
		t.Error("esperava erro")
	}
}

func TestContarModificadasDesde(t *testing.T) {
	antigo := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	recente := time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)
	ptr := func(s string) *time.Time { d := data3339(t, s); return &d }
	casos := []struct {
		nome  string
		desde *time.Time
		mtime time.Time
		quero int
	}{
		{"nil conta todas", nil, antigo, 3},
		{"mtime antigo nem lê o arquivo", ptr("2026-11-01T00:00:00Z"), antigo, 0},
		{"mtime recente confirma pelo frontmatter", ptr("2026-11-25T00:00:00Z"), recente, 2},
		{"frontmatter mais velho que desde", ptr("2026-12-03T03:00:00Z"), recente, 0},
		{"igual a desde não conta", ptr("2026-12-03T02:37:03.554Z"), recente, 0},
		{"logo antes conta", ptr("2026-12-03T02:37:03.553Z"), recente, 1},
		{"mtime igual a desde não conta", ptr("2026-12-04T00:00:00Z"), recente, 0},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			dir := copiarFixture(t, "formatoA")
			escrever(t, filepath.Join(dir, ".oculto.md"), "---\nmodified: 2030-01-01T00:00:00Z\n---\n")
			escrever(t, filepath.Join(dir, "notas.txt"), "x")
			entradas, _ := os.ReadDir(dir)
			for _, e := range entradas {
				if err := os.Chtimes(filepath.Join(dir, e.Name()), c.mtime, c.mtime); err != nil {
					t.Fatal(err)
				}
			}
			got, err := ContarModificadasDesde(dir, c.desde)
			if err != nil {
				t.Fatal(err)
			}
			if got != c.quero {
				t.Errorf("ContarModificadasDesde = %d, quero %d", got, c.quero)
			}
		})
	}
}

func TestContarModificadasDesdeSemFrontmatterUsaMtime(t *testing.T) {
	dir := copiarFixture(t, "quebrado")
	desde := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	depois := desde.Add(time.Hour)
	for _, n := range []string{"sem-frontmatter.md", "yaml-invalido.md"} {
		if err := os.Chtimes(filepath.Join(dir, n), depois, depois); err != nil {
			t.Fatal(err)
		}
	}
	got, err := ContarModificadasDesde(dir, &desde)
	if err != nil || got != 2 {
		t.Errorf("ContarModificadasDesde = %d, %v; quero 2", got, err)
	}
}

func TestListarRepos(t *testing.T) {
	amb := ambienteteste.Novo(t)
	repos, err := ListarRepos(amb)
	if err != nil || repos == nil || len(repos) != 0 {
		t.Fatalf("sem projects: %v, %v", repos, err)
	}
	projetos := filepath.Join(amb.ConfigDir, "projects")
	for nome, fx := range map[string]string{"-repo-a": "formatoA", "-repo-b": "formatoB"} {
		if err := os.CopyFS(filepath.Join(projetos, nome, "memory"), os.DirFS(fixture(fx))); err != nil {
			t.Fatal(err)
		}
	}
	criarDir(t, projetos, "-sem-memoria")
	criarDir(t, projetos, "-vazio", "memory")
	escrever(t, filepath.Join(projetos, "-arquivo", "memory"), "não é pasta")

	if runtime.GOOS != "windows" && os.Geteuid() != 0 {
		trancado := criarDir(t, projetos, "-trancado", "memory")
		if err := os.Chmod(trancado, 0); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(trancado, 0o755) })
	}

	repos, err = ListarRepos(amb)
	if err != nil {
		t.Fatal(err)
	}
	var chaves []string
	for _, r := range repos {
		chaves = append(chaves, r.Repo)
		if r.DiretorioMemoria != filepath.Join(projetos, r.Repo, "memory") || r.Memorias == nil {
			t.Errorf("repo %+v", r)
		}
	}
	if !reflect.DeepEqual(chaves, []string{"-repo-a", "-repo-b", "-vazio"}) {
		t.Fatalf("repos = %v", chaves)
	}
	quero := contrato.MemoriaResumo{
		Arquivo:   filepath.Join(projetos, "-repo-b", "memory", "deploy-staging.md"),
		Titulo:    "deploy-staging",
		Descricao: "Deploy de staging só pelo pipeline, nunca kubectl apply manual",
		Tipo:      "project",
	}
	if len(repos[1].Memorias) != 2 || repos[1].Memorias[0] != quero {
		t.Errorf("memórias de -repo-b = %+v", repos[1].Memorias)
	}
	if len(repos[0].Memorias) != 3 || len(repos[2].Memorias) != 0 {
		t.Errorf("contagens = %d, %d", len(repos[0].Memorias), len(repos[2].Memorias))
	}
}

func BenchmarkContarModificadasDesde(b *testing.B) {
	dir := b.TempDir()
	for i := range 200 {
		escrever(b, filepath.Join(dir, fmt.Sprintf("memoria-%03d.md", i)), fmt.Sprintf(
			"---\nname: memoria-%03d\ndescription: \"descrição\"\nmetadata:\n  node_type: memory\n  type: feedback\n  modified: 2026-12-03T02:37:03.554Z\n---\n\n%s\n",
			i, strings.Repeat("Texto da memória. ", 40)))
	}
	desde := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	b.ResetTimer()
	for range b.N {
		n, err := ContarModificadasDesde(dir, &desde)
		if err != nil || n != 200 {
			b.Fatalf("n = %d, err = %v", n, err)
		}
	}
}
