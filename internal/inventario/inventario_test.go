package inventario

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"strings"
	"testing"

	"github.com/ynfialho/memsift/internal/ambiente/ambienteteste"
	"github.com/ynfialho/memsift/internal/contrato"
)

func escrever(t *testing.T, caminho, conteudo string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(caminho), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(caminho, []byte(conteudo), 0o644); err != nil {
		t.Fatal(err)
	}
	return caminho
}

func TestMontar(t *testing.T) {
	amb := ambienteteste.Novo(t)
	raiz := amb.Cwd
	cfg := amb.ConfigDir

	claudeUsuario := escrever(t, filepath.Join(cfg, "CLAUDE.md"), "# usuário\n")
	claudeProjeto := escrever(t, filepath.Join(raiz, "CLAUDE.md"), "# projeto\n")
	claudeDotClaude := escrever(t, filepath.Join(raiz, ".claude", "CLAUDE.md"), "x\n")
	claudeLocal := escrever(t, filepath.Join(raiz, "CLAUDE.local.md"), "x\n")

	regraLista := escrever(t, filepath.Join(cfg, "rules", "go.md"),
		"---\npaths:\n  - \"**/*.go\"\n  - \" cmd/** \"\n  - \"\"\n---\n\n\n  Use sqlc.  \nsegunda\n")
	regraString := escrever(t, filepath.Join(raiz, ".claude", "rules", "ts.md"),
		"---\npaths: src/**/*.ts, , test/**/*.ts\n---\nTS primeiro\n")
	regraMemsift := escrever(t, filepath.Join(cfg, "rules", "memsift-sqlc.md"),
		"---\npaths:\n  - \"**/*.go\"\nmemsift:\n  id: \"x\"\n  nivel: situacao_parecida\n---\n**Quando:** em Go\n\ncorpo\n")
	regraSemFront := escrever(t, filepath.Join(raiz, ".claude", "rules", "pessoal", "fundo", "livre.md"), "\n\nlinha livre\n")
	regraCRLF := escrever(t, filepath.Join(cfg, "rules", "crlf.md"), "---\r\npaths: a/**\r\n---\r\ncorpo crlf\r\n")
	regraVazia := escrever(t, filepath.Join(cfg, "rules", "vazia.md"), "")
	escrever(t, filepath.Join(cfg, "rules", "notas.txt"), "ignorar\n")
	escrever(t, filepath.Join(raiz, ".claude", "rules", "notas.txt"), "ignorar\n")
	if err := os.MkdirAll(filepath.Join(raiz, ".claude", "rules", "pasta.md"), 0o755); err != nil {
		t.Fatal(err)
	}
	escrever(t, filepath.Join(cfg, "rules", "sub", "aninhada.md"), "fora do escopo do usuário\n")
	if err := os.MkdirAll(filepath.Join(cfg, "rules", "pasta.md"), 0o755); err != nil {
		t.Fatal(err)
	}

	skillCom := escrever(t, filepath.Join(cfg, "skills", "pasta-a", "SKILL.md"),
		"---\nname: \" revisar-go \"\ndescription: \" Revisa código Go \"\n---\ncorpo\n")
	skillSem := escrever(t, filepath.Join(raiz, ".claude", "skills", "deploy", "SKILL.md"),
		"---\ndescription: Faz deploy\n---\ncorpo\n")
	skillSemFront := escrever(t, filepath.Join(cfg, "skills", "livre", "SKILL.md"), "só corpo\n")
	escrever(t, filepath.Join(cfg, "skills", "solto.md"), "não é skill\n")
	if err := os.MkdirAll(filepath.Join(cfg, "skills", "vazia"), 0o755); err != nil {
		t.Fatal(err)
	}

	inv, err := Montar(amb, raiz)
	if err != nil {
		t.Fatal(err)
	}

	queroClaude := []string{claudeUsuario, claudeProjeto, claudeDotClaude, claudeLocal}
	if !reflect.DeepEqual(inv.ClaudeMD, queroClaude) {
		t.Errorf("claude_md = %v\nquero %v", inv.ClaudeMD, queroClaude)
	}

	queroRegras := []contrato.RegraInventario{
		{Arquivo: regraCRLF, Escopo: contrato.EscopoUsuario, Paths: []string{"a/**"}, PrimeiraLinha: "corpo crlf"},
		{Arquivo: regraLista, Escopo: contrato.EscopoUsuario, Paths: []string{"**/*.go", "cmd/**"}, PrimeiraLinha: "Use sqlc."},
		{Arquivo: regraMemsift, Escopo: contrato.EscopoUsuario, Paths: []string{"**/*.go"}, Memsift: true, PrimeiraLinha: "**Quando:** em Go"},
		{Arquivo: regraVazia, Escopo: contrato.EscopoUsuario, Paths: []string{}},
		{Arquivo: regraSemFront, Escopo: contrato.EscopoProjeto, Paths: []string{}, PrimeiraLinha: "linha livre"},
		{Arquivo: regraString, Escopo: contrato.EscopoProjeto, Paths: []string{"src/**/*.ts", "test/**/*.ts"}, PrimeiraLinha: "TS primeiro"},
	}
	sort.Slice(queroRegras, func(i, j int) bool { return queroRegras[i].Arquivo < queroRegras[j].Arquivo })
	if !reflect.DeepEqual(inv.Regras, queroRegras) {
		t.Errorf("regras =\n%#v\nquero\n%#v", inv.Regras, queroRegras)
	}

	queroSkills := []contrato.SkillInventario{
		{Arquivo: skillSemFront, Escopo: contrato.EscopoUsuario, Nome: "livre"},
		{Arquivo: skillCom, Escopo: contrato.EscopoUsuario, Nome: "revisar-go", Descricao: "Revisa código Go"},
		{Arquivo: skillSem, Escopo: contrato.EscopoProjeto, Nome: "deploy", Descricao: "Faz deploy"},
	}
	sort.Slice(queroSkills, func(i, j int) bool { return queroSkills[i].Arquivo < queroSkills[j].Arquivo })
	if !reflect.DeepEqual(inv.Skills, queroSkills) {
		t.Errorf("skills =\n%#v\nquero\n%#v", inv.Skills, queroSkills)
	}
}

func TestMontarVazio(t *testing.T) {
	amb := ambienteteste.Novo(t)
	amb.ConfigDir = filepath.Join(amb.Home, "nao-existe")
	inv, err := Montar(amb, filepath.Join(amb.Cwd, "tambem-nao"))
	if err != nil {
		t.Fatal(err)
	}
	if inv.ClaudeMD == nil || inv.Regras == nil || inv.Skills == nil {
		t.Errorf("listas nil: %#v", inv)
	}
	if len(inv.ClaudeMD)+len(inv.Regras)+len(inv.Skills) != 0 {
		t.Errorf("inventário não vazio: %#v", inv)
	}
}

func TestMontarSemDuplicar(t *testing.T) {
	amb := ambienteteste.Novo(t)
	amb.ConfigDir = filepath.Join(amb.Cwd, ".claude")
	claude := escrever(t, filepath.Join(amb.ConfigDir, "CLAUDE.md"), "x\n")
	regra := escrever(t, filepath.Join(amb.ConfigDir, "rules", "r.md"), "x\n")
	escrever(t, filepath.Join(amb.ConfigDir, "rules", "sub", "aninhada.md"), "x\n")
	skill := escrever(t, filepath.Join(amb.ConfigDir, "skills", "s", "SKILL.md"), "x\n")

	inv, err := Montar(amb, amb.Cwd)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(inv.ClaudeMD, []string{claude}) {
		t.Errorf("claude_md = %v", inv.ClaudeMD)
	}
	if len(inv.Regras) != 1 || inv.Regras[0].Arquivo != regra || inv.Regras[0].Escopo != contrato.EscopoUsuario {
		t.Errorf("regras = %#v", inv.Regras)
	}
	if len(inv.Skills) != 1 || inv.Skills[0].Arquivo != skill || inv.Skills[0].Escopo != contrato.EscopoUsuario {
		t.Errorf("skills = %#v", inv.Skills)
	}
}

func TestMontarSegueLinks(t *testing.T) {
	amb := ambienteteste.Novo(t)
	fora := t.TempDir()
	escrever(t, filepath.Join(fora, "skill-real", "SKILL.md"), "---\nname: ligada\n---\n")
	alvoRegra := escrever(t, filepath.Join(fora, "regra.md"), "ligada\n")
	if err := os.MkdirAll(filepath.Join(amb.ConfigDir, "skills"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(fora, "skill-real"), filepath.Join(amb.ConfigDir, "skills", "link")); err != nil {
		t.Skipf("sem symlink: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(amb.ConfigDir, "rules"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(alvoRegra, filepath.Join(amb.ConfigDir, "rules", "link.md")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(fora, "nada.md"), filepath.Join(amb.ConfigDir, "rules", "quebrado.md")); err != nil {
		t.Fatal(err)
	}

	inv, err := Montar(amb, amb.Cwd)
	if err != nil {
		t.Fatal(err)
	}
	if len(inv.Skills) != 1 || inv.Skills[0].Nome != "ligada" {
		t.Errorf("skills = %#v", inv.Skills)
	}
	if len(inv.Regras) != 1 || inv.Regras[0].PrimeiraLinha != "ligada" {
		t.Errorf("regras = %#v", inv.Regras)
	}
}

func TestMontarConfigDirPorLink(t *testing.T) {
	amb := ambienteteste.Novo(t)
	real := filepath.Join(amb.Cwd, ".claude")
	escrever(t, filepath.Join(real, "CLAUDE.md"), "x\n")
	escrever(t, filepath.Join(real, "rules", "r.md"), "x\n")
	escrever(t, filepath.Join(real, "rules", "sub", "aninhada.md"), "x\n")
	escrever(t, filepath.Join(real, "skills", "s", "SKILL.md"), "x\n")
	amb.ConfigDir = filepath.Join(amb.Home, "link-config")
	if err := os.Symlink(real, amb.ConfigDir); err != nil {
		t.Skipf("sem symlink: %v", err)
	}

	inv, err := Montar(amb, amb.Cwd)
	if err != nil {
		t.Fatal(err)
	}
	if len(inv.ClaudeMD) != 1 || len(inv.Regras) != 1 || len(inv.Skills) != 1 {
		t.Fatalf("duplicou ou tratou como projeto: %#v", inv)
	}
	if inv.Regras[0].Escopo != contrato.EscopoUsuario || inv.Skills[0].Escopo != contrato.EscopoUsuario {
		t.Errorf("escopos = %q, %q", inv.Regras[0].Escopo, inv.Skills[0].Escopo)
	}
}

func TestMontarRegrasDoProjetoPorLink(t *testing.T) {
	amb := ambienteteste.Novo(t)
	compartilhada := filepath.Join(amb.Home, "compartilhada")
	escrever(t, filepath.Join(compartilhada, "a.md"), "a\n")
	doTime := filepath.Join(amb.Home, "time")
	escrever(t, filepath.Join(doTime, "b.md"), "b\n")
	regras := filepath.Join(amb.Cwd, ".claude", "rules")
	if err := os.MkdirAll(filepath.Dir(regras), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(compartilhada, regras); err != nil {
		t.Skipf("sem symlink: %v", err)
	}
	links := map[string]string{
		filepath.Join(compartilhada, "time"):    doTime,
		filepath.Join(compartilhada, "volta"):   compartilhada,
		filepath.Join(doTime, "de-novo"):        doTime,
		filepath.Join(compartilhada, "laco.md"): filepath.Join(compartilhada, "laco.md"),
		filepath.Join(compartilhada, "outro"):   filepath.Join(amb.Home, "nao-existe"),
	}
	for de, para := range links {
		if err := os.Symlink(para, de); err != nil {
			t.Fatal(err)
		}
	}

	inv, err := Montar(amb, amb.Cwd)
	if err != nil {
		t.Fatal(err)
	}
	var arquivos []string
	for _, r := range inv.Regras {
		arquivos = append(arquivos, r.Arquivo)
	}
	quero := []string{filepath.Join(regras, "a.md"), filepath.Join(regras, "time", "b.md")}
	if !reflect.DeepEqual(arquivos, quero) {
		t.Errorf("regras = %v, quero %v", arquivos, quero)
	}
}

func TestMontarRegraDoProjetoQueApontaParaDoUsuario(t *testing.T) {
	amb := ambienteteste.Novo(t)
	doUsuario := escrever(t, filepath.Join(amb.ConfigDir, "rules", "r.md"), "x\n")
	link := filepath.Join(amb.Cwd, ".claude", "rules", "r.md")
	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(doUsuario, link); err != nil {
		t.Skipf("sem symlink: %v", err)
	}
	inv, err := Montar(amb, amb.Cwd)
	if err != nil {
		t.Fatal(err)
	}
	if len(inv.Regras) != 1 || inv.Regras[0].Arquivo != doUsuario {
		t.Errorf("regras = %#v, quero só %s", inv.Regras, doUsuario)
	}
}

func TestMontarCaminhoQueNaoEPasta(t *testing.T) {
	amb := ambienteteste.Novo(t)
	escrever(t, filepath.Join(amb.Cwd, ".claude"), "arquivo, não pasta\n")
	escrever(t, filepath.Join(amb.ConfigDir, "skills"), "arquivo\n")
	escrever(t, filepath.Join(amb.ConfigDir, "rules"), "arquivo\n")
	outro := filepath.Join(amb.Home, "outro")
	escrever(t, filepath.Join(outro, ".claude", "rules"), "arquivo\n")
	inv, err := Montar(amb, amb.Cwd)
	if err != nil {
		t.Fatal(err)
	}
	if len(inv.ClaudeMD)+len(inv.Regras)+len(inv.Skills) != 0 {
		t.Errorf("inventário não vazio: %#v", inv)
	}
	inv, err = Montar(amb, outro)
	if err != nil {
		t.Fatal(err)
	}
	if len(inv.ClaudeMD)+len(inv.Regras)+len(inv.Skills) != 0 {
		t.Errorf("inventário não vazio: %#v", inv)
	}
}

func TestSepararFrontmatter(t *testing.T) {
	casos := []struct {
		nome     string
		conteudo string
		meta     map[string]any
		corpo    string
	}{
		{"sem frontmatter", "a\nb\n", map[string]any{}, "a\nb\n"},
		{"vazio", "", map[string]any{}, ""},
		{"simples", "---\nname: x\n---\ncorpo\n", map[string]any{"name": "x"}, "corpo\n"},
		{"com BOM", "\xef\xbb\xbf---\nname: x\n---\ncorpo\n", map[string]any{"name": "x"}, "corpo\n"},
		{"fechamento com espaço", "---\nname: x\n---  \ncorpo", map[string]any{"name": "x"}, "corpo"},
		{"sem fechamento", "---\nname: x\ncorpo\n", map[string]any{}, "---\nname: x\ncorpo\n"},
		{"frontmatter vazio", "---\n---\ncorpo\n", map[string]any{}, "corpo\n"},
		{"yaml inválido", "---\nname: [x\n---\ncorpo\n", map[string]any{}, "corpo\n"},
		{"yaml não mapa", "---\n- a\n---\ncorpo\n", map[string]any{}, "corpo\n"},
		{"abertura não é a primeira linha", "\n---\nname: x\n---\n", map[string]any{}, "\n---\nname: x\n---\n"},
		{"abertura com espaço", "--- \nname: x\n---\n", map[string]any{"name": "x"}, ""},
		{"abertura recuada", " ---\nname: x\n---\n", map[string]any{}, " ---\nname: x\n---\n"},
		{"abertura com texto", "--- x\nname: y\n---\n", map[string]any{}, "--- x\nname: y\n---\n"},
		{"só abertura", "---", map[string]any{}, "---"},
		{"termina no fechamento", "---\nname: x\n---", map[string]any{"name": "x"}, ""},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			meta, corpo := separarFrontmatter(c.conteudo)
			if !reflect.DeepEqual(meta, c.meta) || corpo != c.corpo {
				t.Errorf("= (%#v, %q), quero (%#v, %q)", meta, corpo, c.meta, c.corpo)
			}
		})
	}
}

func TestPaths(t *testing.T) {
	casos := []struct {
		nome  string
		v     any
		quero []string
	}{
		{"nil", nil, []string{}},
		{"string única", "**/*.go", []string{"**/*.go"}},
		{"string com vírgulas", " a/** ,b/**,, ", []string{"a/**", "b/**"}},
		{"string vazia", "", []string{}},
		{"chaves na string", "src/**/*.{ts,tsx}, lib/*.{js,jsx}", []string{"src/**/*.{ts,tsx}", "lib/*.{js,jsx}"}},
		{"chaves aninhadas", "{a,{b,c}}/*.md,d", []string{"{a,{b,c}}/*.md", "d"}},
		{"chave fechada sem abrir", "a},b", []string{"a}", "b"}},
		{"chave sem fechar", "a{b,c", []string{"a{b,c"}},
		{"lista", []any{"a", " b ", "", 3, "c"}, []string{"a", "b", "c"}},
		{"lista vazia", []any{}, []string{}},
		{"número", 7, []string{}},
		{"mapa", map[string]any{"a": "b"}, []string{}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			if got := paths(c.v); !reflect.DeepEqual(got, c.quero) {
				t.Errorf("paths(%#v) = %#v, quero %#v", c.v, got, c.quero)
			}
		})
	}
}

func TestSkillNomeNaoTexto(t *testing.T) {
	dir := t.TempDir()
	arq := escrever(t, filepath.Join(dir, "minha", "SKILL.md"), "---\nname: 42\ndescription: [a]\n---\n")
	s, err := lerSkill(arq, contrato.EscopoProjeto)
	if err != nil {
		t.Fatal(err)
	}
	if s.Nome != "minha" || s.Descricao != "" {
		t.Errorf("skill = %#v", s)
	}
}

func TestMontarRaizSemPermissao(t *testing.T) {
	pularSemPermissoes(t)
	amb := ambienteteste.Novo(t)
	raiz := filepath.Join(amb.Cwd, "repo")
	escrever(t, filepath.Join(raiz, "CLAUDE.md"), "x\n")
	if err := os.Chmod(raiz, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(raiz, 0o755) })
	_, err := Montar(amb, raiz)
	if quero := "verificando " + filepath.Join(raiz, "CLAUDE.md"); err == nil || !strings.Contains(err.Error(), quero) {
		t.Errorf("erro = %v, quero %q", err, quero)
	}
}

func TestMontarOrdenaPorArquivo(t *testing.T) {
	amb := ambienteteste.Novo(t)
	amb.ConfigDir = filepath.Join(amb.Home, "z-config")
	raiz := filepath.Join(amb.Home, "a-proj")
	escrever(t, filepath.Join(amb.ConfigDir, "rules", "r.md"), "x\n")
	escrever(t, filepath.Join(raiz, ".claude", "rules", "r.md"), "x\n")
	escrever(t, filepath.Join(amb.ConfigDir, "skills", "s", "SKILL.md"), "x\n")
	escrever(t, filepath.Join(raiz, ".claude", "skills", "s", "SKILL.md"), "x\n")

	inv, err := Montar(amb, raiz)
	if err != nil {
		t.Fatal(err)
	}
	if len(inv.Regras) != 2 || inv.Regras[0].Escopo != contrato.EscopoProjeto || inv.Regras[1].Escopo != contrato.EscopoUsuario {
		t.Errorf("regras fora de ordem: %#v", inv.Regras)
	}
	if len(inv.Skills) != 2 || inv.Skills[0].Escopo != contrato.EscopoProjeto || inv.Skills[1].Escopo != contrato.EscopoUsuario {
		t.Errorf("skills fora de ordem: %#v", inv.Skills)
	}
}

func TestMontarErros(t *testing.T) {
	pularSemPermissoes(t)
	casos := []struct {
		nome     string
		preparar func(t *testing.T, cfg, raiz string) string
	}{
		{"regra ilegível", func(t *testing.T, cfg, raiz string) string {
			return escrever(t, filepath.Join(cfg, "rules", "r.md"), "x\n")
		}},
		{"skill ilegível", func(t *testing.T, cfg, raiz string) string {
			return escrever(t, filepath.Join(raiz, ".claude", "skills", "s", "SKILL.md"), "x\n")
		}},
		{"subpasta de regras ilegível", func(t *testing.T, cfg, raiz string) string {
			escrever(t, filepath.Join(raiz, ".claude", "rules", "sub", "r.md"), "x\n")
			return filepath.Join(raiz, ".claude", "rules", "sub")
		}},
		{"pasta de skills ilegível", func(t *testing.T, cfg, raiz string) string {
			escrever(t, filepath.Join(cfg, "skills", "s", "SKILL.md"), "x\n")
			return filepath.Join(cfg, "skills")
		}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			amb := ambienteteste.Novo(t)
			raiz := filepath.Join(amb.Cwd, "repo")
			alvo := c.preparar(t, amb.ConfigDir, raiz)
			if err := os.Chmod(alvo, 0o000); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { os.Chmod(alvo, 0o755) })
			_, err := Montar(amb, raiz)
			if err == nil || !strings.Contains(err.Error(), alvo) {
				t.Errorf("erro = %v, quero erro citando %s", err, alvo)
			}
		})
	}
}

func pularSemPermissoes(t *testing.T) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("chmod não tira a leitura no Windows")
	}
	if os.Geteuid() == 0 {
		t.Skip("root lê qualquer arquivo")
	}
}
