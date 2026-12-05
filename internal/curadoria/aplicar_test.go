package curadoria

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ynfialho/memsift/internal/contrato"
	"github.com/ynfialho/memsift/internal/estado"
	"github.com/ynfialho/memsift/internal/memoria"
)

func TestNiveis(t *testing.T) {
	casos := []struct {
		nome       string
		nivel      string
		ajustar    func(*contrato.Decisao)
		golden     string
		origemFica bool
		alterada   bool
	}{
		{nome: "descartar", nivel: contrato.NivelDescartar},
		{nome: "repositorio sem conteudo", nivel: contrato.NivelRepositorio, origemFica: true},
		{nome: "repositorio com conteudo", nivel: contrato.NivelRepositorio, origemFica: true, alterada: true,
			ajustar: func(d *contrato.Decisao) { d.Conteudo = "Corpo novo.\n" }},
		{nome: "parte_repositorio", nivel: contrato.NivelParteRepositorio, golden: "parte_repositorio.md"},
		{nome: "situacao_parecida", nivel: contrato.NivelSituacaoParecida, golden: "situacao_parecida.md"},
		{nome: "skill", nivel: contrato.NivelSkill, golden: "skill.md"},
		{nome: "global", nivel: contrato.NivelGlobal, golden: "global.md"},
		{nome: "global mantendo original", nivel: contrato.NivelGlobal, golden: "global.md", origemFica: true,
			ajustar: func(d *contrato.Decisao) { d.ManterOriginal = true }},
	}
	for _, tc := range casos {
		t.Run(tc.nome, func(t *testing.T) {
			c := novoCenario(t)
			d := c.decisaoBase(tc.nivel)
			if tc.ajustar != nil {
				tc.ajustar(&d)
			}
			antes := c.arvore()
			res, err := Aplicar(c.amb, c.plano(d))
			if err != nil || len(res.Erros) > 0 || len(res.Aplicadas) != 1 {
				t.Fatalf("Aplicar = %+v, %v", res, err)
			}
			ap := res.Aplicadas[0]
			if ap.Nivel != tc.nivel || ap.Memoria != d.Memoria {
				t.Errorf("aplicada = %+v", ap)
			}

			indice := lerTexto(t, c.mem("MEMORY.md"))
			if got := existe(c.mem("perfil-usuario.md")); got != tc.origemFica {
				t.Errorf("origem existe = %v, quero %v", got, tc.origemFica)
			}
			if got := strings.Contains(indice, "](perfil-usuario.md)"); got != tc.origemFica {
				t.Errorf("origem no índice = %v, quero %v\n%s", got, tc.origemFica, indice)
			}

			registro, err := estado.LerRegistro(c.amb)
			if err != nil || len(registro) != 1 {
				t.Fatalf("registro = %+v, %v", registro, err)
			}
			l := registro[0]
			if l.Tipo != contrato.RegistroDecisao || l.ID != ap.ID || l.Nivel != tc.nivel || l.Repo != c.repo || l.Motivo != "teste" {
				t.Errorf("linha = %+v", l)
			}
			if !l.Em.Equal(c.amb.Agora()) {
				t.Errorf("em = %v", l.Em)
			}

			if tc.golden != "" {
				if ap.Destino == "" || l.Destino != ap.Destino || len(l.Criados) != 1 || l.Criados[0].Arquivo != ap.Destino {
					t.Fatalf("destino/criados = %+v / %+v", ap, l)
				}
				obtido := lerTexto(t, ap.Destino)
				golden(t, tc.golden, semDadosDeTeste(obtido, ap.ID, c.repo, c.raiz))
				if soma, _ := sha256Arquivo(ap.Destino); soma != l.Criados[0].Sha256 {
					t.Errorf("sha256 = %s, quero %s", l.Criados[0].Sha256, soma)
				}
			} else if len(l.Criados) != 0 {
				t.Errorf("criados = %+v", l.Criados)
			}

			backup := filepath.Join(c.amb.DataDir, "backups", ap.ID, "perfil-usuario.md")
			original := antes[c.mem("perfil-usuario.md")]
			switch {
			case tc.alterada:
				if len(l.Alterados) != 1 || l.Alterados[0].Backup != backup || len(l.Removidos) != 0 {
					t.Errorf("alterados/removidos = %+v / %+v", l.Alterados, l.Removidos)
				}
				if got := lerTexto(t, backup); got != original {
					t.Errorf("backup difere do original")
				}
				if got := lerTexto(t, c.mem("perfil-usuario.md")); !strings.HasSuffix(got, "Corpo novo.\n") || !strings.HasPrefix(got, original[:strings.Index(original, "\n---\n")+5]) {
					t.Errorf("arquivo reescrito = %q", got)
				}
			case !tc.origemFica:
				if len(l.Removidos) != 1 || l.Removidos[0].Backup != backup || l.LinhaIndiceRemovida == "" {
					t.Errorf("removidos = %+v, linha = %q", l.Removidos, l.LinhaIndiceRemovida)
				}
				if got := lerTexto(t, backup); got != original {
					t.Errorf("backup difere do original")
				}
			default:
				if len(l.Removidos)+len(l.Alterados) != 0 || existe(filepath.Join(c.amb.DataDir, "backups", ap.ID)) {
					t.Errorf("não deveria haver backup: %+v", l)
				}
			}

			if res.Indice.Linhas != strings.Count(lerTexto(t, c.mem("MEMORY.md")), "\n") {
				t.Errorf("indice = %+v", res.Indice)
			}

			if _, err := Desfazer(c.amb, ap.ID, false); err != nil {
				t.Fatalf("Desfazer: %v", err)
			}
			igual(t, antes, c.arvore())
		})
	}
}

func TestDesfazerSkillApagaPasta(t *testing.T) {
	c := novoCenario(t)
	res, err := Aplicar(c.amb, c.plano(c.decisaoBase(contrato.NivelSkill)))
	if err != nil || len(res.Erros) > 0 {
		t.Fatalf("Aplicar = %+v, %v", res, err)
	}
	pasta := filepath.Join(c.amb.ConfigDir, "skills", "regenerar-sqlc")
	if !existe(pasta) {
		t.Fatal("pasta da skill não criada")
	}
	if _, err := Desfazer(c.amb, res.Aplicadas[0].ID, false); err != nil {
		t.Fatal(err)
	}
	if existe(pasta) {
		t.Error("pasta vazia da skill deveria ter sido apagada")
	}
}

func TestParteRepositorioExclude(t *testing.T) {
	c := novoCenario(t)
	res, err := Aplicar(c.amb, c.plano(c.decisaoBase(contrato.NivelParteRepositorio)))
	if err != nil || len(res.Erros) > 0 {
		t.Fatalf("Aplicar = %+v, %v", res, err)
	}
	destino := filepath.Join(c.raiz, ".claude", "rules", "pessoal", "sqlc-regenerar.md")
	if !existe(destino) {
		t.Fatalf("regra não criada em %s", destino)
	}
	exclude := lerTexto(t, filepath.Join(c.raiz, ".git", "info", "exclude"))
	if !strings.Contains(exclude, "\n/.claude/rules/pessoal/\n") && !strings.HasPrefix(exclude, "/.claude/rules/pessoal/\n") {
		t.Errorf("exclude = %q", exclude)
	}
	if status := executarGit(t, c.raiz, "status", "--porcelain"); strings.Contains(status, "pessoal") || strings.Contains(status, ".claude") {
		t.Errorf("git status lista a regra:\n%s", status)
	}
	if _, err := Desfazer(c.amb, res.Aplicadas[0].ID, false); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(lerTexto(t, filepath.Join(c.raiz, ".git", "info", "exclude")), "/.claude/rules/pessoal/") {
		t.Error("desfazer não deve remover a linha do exclude")
	}
}

func TestValidacaoRecusa(t *testing.T) {
	segredo := "chave AKIAABCDEFGHIJKLMNOP"
	casos := []struct {
		nome    string
		nivel   string
		ajustar func(c *cenario, d *contrato.Decisao)
		plano   func(c *cenario, p *contrato.Plano)
		quer    string
		indice  int
	}{
		{nome: "versao", nivel: contrato.NivelDescartar, plano: func(c *cenario, p *contrato.Plano) { p.Versao = 2 }, quer: "versao", indice: -1},
		{nome: "repo", nivel: contrato.NivelDescartar, plano: func(c *cenario, p *contrato.Plano) { p.Repo = "-outro" }, quer: "repo", indice: -1},
		{nome: "diretorio inexistente", nivel: contrato.NivelDescartar, plano: func(c *cenario, p *contrato.Plano) { p.DiretorioMemoria = filepath.Join(c.raiz, "nada", "memory") }, quer: "diretorio_memoria", indice: -1},
		{nome: "nivel desconhecido", nivel: "mágico", quer: "nivel"},
		{nome: "memoria inexistente", nivel: contrato.NivelDescartar, ajustar: func(c *cenario, d *contrato.Decisao) { d.Memoria = c.mem("nao-existe.md") }, quer: "não existe"},
		{nome: "memoria relativa", nivel: contrato.NivelDescartar, ajustar: func(c *cenario, d *contrato.Decisao) { d.Memoria = "perfil-usuario.md" }, quer: "absoluto"},
		{nome: "memoria fora com ..", nivel: contrato.NivelDescartar, ajustar: func(c *cenario, d *contrato.Decisao) {
			escrever(t, filepath.Join(filepath.Dir(c.dir), "fora.md"), "x")
			d.Memoria = c.dir + string(filepath.Separator) + ".." + string(filepath.Separator) + "fora.md"
		}, quer: "fora do diretorio_memoria"},
		{nome: "memoria link para fora", nivel: contrato.NivelDescartar, ajustar: func(c *cenario, d *contrato.Decisao) {
			alvo := filepath.Join(c.raiz, "externo.md")
			escrever(t, alvo, "x")
			if err := os.Symlink(alvo, c.mem("link.md")); err != nil {
				t.Skip("sem suporte a link simbólico")
			}
			d.Memoria = c.mem("link.md")
		}, quer: "fora do diretorio_memoria"},
		{nome: "memoria é o índice", nivel: contrato.NivelDescartar, ajustar: func(c *cenario, d *contrato.Decisao) { d.Memoria = c.mem("MEMORY.md") }, quer: "índice"},
		{nome: "slug", nivel: contrato.NivelGlobal, ajustar: func(c *cenario, d *contrato.Decisao) { d.Slug = "Slug Ruim" }, quer: "slug"},
		{nome: "slug vazio", nivel: contrato.NivelSkill, ajustar: func(c *cenario, d *contrato.Decisao) { d.Slug = "" }, quer: "slug"},
		{nome: "conteudo parte", nivel: contrato.NivelParteRepositorio, ajustar: func(c *cenario, d *contrato.Decisao) { d.Conteudo = " \n" }, quer: "conteudo"},
		{nome: "conteudo situacao", nivel: contrato.NivelSituacaoParecida, ajustar: func(c *cenario, d *contrato.Decisao) { d.Conteudo = "" }, quer: "conteudo"},
		{nome: "conteudo skill", nivel: contrato.NivelSkill, ajustar: func(c *cenario, d *contrato.Decisao) { d.Conteudo = "" }, quer: "conteudo"},
		{nome: "conteudo global", nivel: contrato.NivelGlobal, ajustar: func(c *cenario, d *contrato.Decisao) { d.Conteudo = "" }, quer: "conteudo"},
		{nome: "paths parte", nivel: contrato.NivelParteRepositorio, ajustar: func(c *cenario, d *contrato.Decisao) { d.Paths = nil }, quer: "paths"},
		{nome: "paths situacao", nivel: contrato.NivelSituacaoParecida, ajustar: func(c *cenario, d *contrato.Decisao) { d.Paths = nil }, quer: "paths"},
		{nome: "paths item vazio", nivel: contrato.NivelSituacaoParecida, ajustar: func(c *cenario, d *contrato.Decisao) { d.Paths = []string{"**/*.go", " "} }, quer: "paths"},
		{nome: "paths global", nivel: contrato.NivelGlobal, ajustar: func(c *cenario, d *contrato.Decisao) { d.Paths = []string{"**"} }, quer: "paths"},
		{nome: "paths skill", nivel: contrato.NivelSkill, ajustar: func(c *cenario, d *contrato.Decisao) { d.Paths = []string{"**"} }, quer: "paths"},
		{nome: "condicao", nivel: contrato.NivelSituacaoParecida, ajustar: func(c *cenario, d *contrato.Decisao) { d.Condicao = "" }, quer: "condicao"},
		{nome: "descricao", nivel: contrato.NivelSkill, ajustar: func(c *cenario, d *contrato.Decisao) { d.Descricao = "" }, quer: "descricao"},
		{nome: "evidencia de um repo só situacao", nivel: contrato.NivelSituacaoParecida, ajustar: func(c *cenario, d *contrato.Decisao) { d.Evidencia = d.Evidencia[:1] }, quer: "2 ou mais"},
		{nome: "evidencia de um repo só skill", nivel: contrato.NivelSkill, ajustar: func(c *cenario, d *contrato.Decisao) {
			d.Evidencia[1] = contrato.Evidencia{Repo: c.repo, Memoria: c.mem("testes-integracao.md")}
		}, quer: "2 ou mais"},
		{nome: "evidencia fora de projects", nivel: contrato.NivelSituacaoParecida, ajustar: func(c *cenario, d *contrato.Decisao) {
			falso := filepath.Join(c.raiz, "falso.md")
			escrever(t, falso, "x")
			d.Evidencia[1] = contrato.Evidencia{Repo: "-outro-projeto", Memoria: falso}
		}, quer: "não é uma memória do repo"},
		{nome: "evidencia de repo trocado", nivel: contrato.NivelSituacaoParecida, ajustar: func(c *cenario, d *contrato.Decisao) {
			d.Evidencia[1].Repo = "-nome-falso"
		}, quer: "não é uma memória do repo"},
		{nome: "evidencia relativa", nivel: contrato.NivelSituacaoParecida, ajustar: func(c *cenario, d *contrato.Decisao) {
			d.Evidencia[1].Memoria = "nulos.md"
		}, quer: "absoluto"},
		{nome: "diretorio fora de projects", nivel: contrato.NivelDescartar, plano: func(c *cenario, p *contrato.Plano) {
			fora := filepath.Join(t.TempDir(), "notas", "memory")
			escrever(t, filepath.Join(fora, "tese.md"), "x")
			p.DiretorioMemoria, p.Repo = fora, "notas"
			p.Decisoes[0].Memoria = filepath.Join(fora, "tese.md")
		}, quer: "não é um auto memory", indice: -1},
		{nome: "evidencia arquivo inexistente", nivel: contrato.NivelSituacaoParecida, ajustar: func(c *cenario, d *contrato.Decisao) { d.Evidencia[1].Memoria = c.mem("fantasma.md") }, quer: "não existe"},
		{nome: "confirmado situacao", nivel: contrato.NivelSituacaoParecida, ajustar: func(c *cenario, d *contrato.Decisao) { d.Confirmado = false }, quer: "confirmado"},
		{nome: "confirmado skill", nivel: contrato.NivelSkill, ajustar: func(c *cenario, d *contrato.Decisao) { d.Confirmado = false }, quer: "confirmado"},
		{nome: "confirmado global", nivel: contrato.NivelGlobal, ajustar: func(c *cenario, d *contrato.Decisao) { d.Confirmado = false }, quer: "confirmado"},
		{nome: "segredo no conteudo", nivel: contrato.NivelGlobal, ajustar: func(c *cenario, d *contrato.Decisao) { d.Conteudo = segredo }, quer: "segredo"},
		{nome: "segredo na descricao", nivel: contrato.NivelSkill, ajustar: func(c *cenario, d *contrato.Decisao) { d.Descricao = segredo }, quer: "segredo"},
		{nome: "segredo na condicao", nivel: contrato.NivelSituacaoParecida, ajustar: func(c *cenario, d *contrato.Decisao) { d.Condicao = segredo }, quer: "segredo"},
		{nome: "segredo em parte_repositorio", nivel: contrato.NivelParteRepositorio, ajustar: func(c *cenario, d *contrato.Decisao) { d.Conteudo = segredo }, quer: "segredo"},
		{nome: "destino existe parte", nivel: contrato.NivelParteRepositorio, ajustar: func(c *cenario, d *contrato.Decisao) {
			escrever(t, filepath.Join(c.raiz, ".claude", "rules", "pessoal", d.Slug+".md"), "x")
		}, quer: "já existe"},
		{nome: "destino existe situacao", nivel: contrato.NivelSituacaoParecida, ajustar: func(c *cenario, d *contrato.Decisao) {
			escrever(t, filepath.Join(c.amb.ConfigDir, "rules", "memsift-"+d.Slug+".md"), "x")
		}, quer: "já existe"},
		{nome: "destino existe global", nivel: contrato.NivelGlobal, ajustar: func(c *cenario, d *contrato.Decisao) {
			escrever(t, filepath.Join(c.amb.ConfigDir, "rules", "memsift-global-"+d.Slug+".md"), "x")
		}, quer: "já existe"},
		{nome: "destino existe skill", nivel: contrato.NivelSkill, ajustar: func(c *cenario, d *contrato.Decisao) {
			escrever(t, filepath.Join(c.amb.ConfigDir, "skills", d.Slug, "SKILL.md"), "x")
		}, quer: "já existe"},
		{nome: "raiz não é git", nivel: contrato.NivelParteRepositorio, plano: func(c *cenario, p *contrato.Plano) { p.Raiz = t.TempDir() }, quer: "git"},
		{nome: "raiz é subpasta do git", nivel: contrato.NivelParteRepositorio, plano: func(c *cenario, p *contrato.Plano) {
			p.Raiz = filepath.Join(c.raiz, "sub")
			if err := os.MkdirAll(p.Raiz, 0o755); err != nil {
				t.Fatal(err)
			}
		}, quer: "raiz do repositório"},
	}
	for _, tc := range casos {
		t.Run(tc.nome, func(t *testing.T) {
			c := novoCenario(t)
			d := c.decisaoBase(tc.nivel)
			if tc.nivel == "mágico" {
				d.Nivel = tc.nivel
			}
			if tc.ajustar != nil {
				tc.ajustar(c, &d)
			}
			p := c.plano(d)
			if tc.plano != nil {
				tc.plano(c, &p)
			}
			antes := c.arvore()
			res, err := Aplicar(c.amb, p)
			if err != nil {
				t.Fatalf("erro: %v", err)
			}
			if len(res.Erros) != 1 || len(res.Aplicadas) != 0 {
				t.Fatalf("resultado = %+v", res)
			}
			if e := res.Erros[0]; e.Indice != tc.indice || !strings.Contains(e.Erro, tc.quer) {
				t.Errorf("erro = %+v, quero indice %d contendo %q", e, tc.indice, tc.quer)
			}
			if strings.Contains(res.Erros[0].Erro, "AKIAABCDEFGHIJKLMNOP") {
				t.Error("a mensagem não pode repetir o segredo")
			}
			igual(t, antes, c.arvore())
			if existe(filepath.Join(c.amb.DataDir, "registro.jsonl")) || existe(filepath.Join(c.amb.DataDir, "backups")) {
				t.Error("nada deveria ser gravado no estado")
			}
		})
	}
}

func TestValidacaoRepeticoes(t *testing.T) {
	c := novoCenario(t)
	a := c.decisaoBase(contrato.NivelDescartar)
	b := c.decisaoBase(contrato.NivelDescartar)
	res, err := Aplicar(c.amb, c.plano(a, b))
	if err != nil || len(res.Erros) != 1 || res.Erros[0].Indice != 1 || !strings.Contains(res.Erros[0].Erro, "mais de uma vez") {
		t.Errorf("memória repetida: %+v, %v", res, err)
	}

	g1 := c.decisaoBase(contrato.NivelGlobal)
	g2 := c.decisaoBase(contrato.NivelGlobal)
	g2.Memoria = c.mem("sqlc-generate.md")
	res, err = Aplicar(c.amb, c.plano(g1, g2))
	if err != nil || len(res.Erros) != 1 || res.Erros[0].Indice != 1 || !strings.Contains(res.Erros[0].Erro, "repetido") {
		t.Errorf("destino repetido: %+v, %v", res, err)
	}
}

func TestPlanoComDecisaoInvalidaNaoEscreveNada(t *testing.T) {
	c := novoCenario(t)
	boa1 := c.decisaoBase(contrato.NivelGlobal)
	boa2 := c.decisaoBase(contrato.NivelDescartar)
	boa2.Memoria = c.mem("sqlc-generate.md")
	ruim := c.decisaoBase(contrato.NivelGlobal)
	ruim.Memoria = c.mem("testes-integracao.md")
	ruim.Slug = "RUIM"
	p := c.plano(boa1, boa2, ruim)
	p.Finalizar = true
	antes := c.arvore()
	res, err := Aplicar(c.amb, p)
	if err != nil || len(res.Erros) != 1 || res.Erros[0].Indice != 2 || len(res.Aplicadas) != 0 {
		t.Fatalf("resultado = %+v, %v", res, err)
	}
	igual(t, antes, c.arvore())
	if existe(filepath.Join(c.amb.DataDir, "registro.jsonl")) || existe(filepath.Join(c.amb.DataDir, "curadoria.json")) {
		t.Error("estado não deveria ser tocado")
	}
}

func TestVariasDecisoesEFinalizar(t *testing.T) {
	c := novoCenario(t)
	c.amb.Agora = avancando(time.Date(2100, 1, 1, 0, 0, 0, 0, time.UTC))
	escrever(t, c.mem("sem-modified.md"), "---\nname: sem-modified\n---\ncorpo\n")
	if err := memoria.AcrescentarAoIndice(c.dir, "- [sem](sem-modified.md) — x"); err != nil {
		t.Fatal(err)
	}
	if err := estado.Enfileirar(c.amb, contrato.ItemFila{Repo: c.repo, DiretorioMemoria: c.dir, Raiz: c.raiz, Pendentes: 4}); err != nil {
		t.Fatal(err)
	}

	pend, err := Pendentes(c.amb)
	if err != nil || len(pend.Memorias) != 4 || pend.UltimaCuradoria != nil {
		t.Fatalf("Pendentes antes = %+v, %v", pend, err)
	}

	reescrita := contrato.Decisao{Memoria: c.mem("sem-modified.md"), Nivel: contrato.NivelRepositorio, Conteudo: "reescrito\n"}
	global := c.decisaoBase(contrato.NivelGlobal)
	descarte := contrato.Decisao{Memoria: c.mem("sqlc-generate.md"), Nivel: contrato.NivelDescartar}
	manter := contrato.Decisao{Memoria: c.mem("testes-integracao.md"), Nivel: contrato.NivelRepositorio}
	p := c.plano(reescrita, global, descarte, manter)
	p.Finalizar = true
	res, err := Aplicar(c.amb, p)
	if err != nil || len(res.Erros) != 0 || len(res.Aplicadas) != 4 {
		t.Fatalf("Aplicar = %+v, %v", res, err)
	}

	ultima, err := estado.UltimaCuradoria(c.amb, c.repo)
	if err != nil || ultima == nil {
		t.Fatalf("UltimaCuradoria = %v, %v", ultima, err)
	}
	fila, err := estado.LerFila(c.amb)
	if err != nil || len(fila.Itens) != 0 {
		t.Errorf("fila = %+v, %v", fila, err)
	}
	pend, err = Pendentes(c.amb)
	if err != nil || len(pend.Memorias) != 0 {
		t.Errorf("Pendentes depois = %d memórias, %v", len(pend.Memorias), err)
	}
	if pend.UltimaCuradoria == nil || !pend.UltimaCuradoria.Equal(*ultima) {
		t.Errorf("ultima_curadoria = %v", pend.UltimaCuradoria)
	}
	registro, _ := estado.LerRegistro(c.amb)
	if len(registro) != 4 {
		t.Errorf("registro = %d linhas", len(registro))
	}
	ids := map[string]bool{}
	for _, l := range registro {
		ids[l.ID] = true
	}
	if len(ids) != 4 {
		t.Errorf("ids repetidos: %v", ids)
	}
}

func somenteLeitura(t *testing.T, dir string) {
	t.Helper()
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Skip("sem chmod")
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
	if f, err := os.Create(filepath.Join(dir, ".teste")); err == nil {
		f.Close()
		_ = os.Remove(filepath.Join(dir, ".teste"))
		t.Skip("permissões não são aplicadas neste ambiente")
	}
}

func TestErroDeDiscoAntesDeEscrever(t *testing.T) {
	c := novoCenario(t)
	primeira := c.decisaoBase(contrato.NivelGlobal)
	p := c.plano(primeira)
	p.Finalizar = true
	regras := filepath.Join(c.amb.ConfigDir, "rules")
	if err := os.MkdirAll(regras, 0o755); err != nil {
		t.Fatal(err)
	}
	somenteLeitura(t, regras)
	antes := c.arvore()

	res, err := Aplicar(c.amb, p)
	if err == nil {
		t.Fatal("esperava erro de disco")
	}
	if len(res.Aplicadas) != 0 || len(res.Erros) != 1 || res.Erros[0].Indice != 0 || strings.Contains(res.Erros[0].Erro, "parcial") {
		t.Errorf("resultado = %+v", res)
	}
	igual(t, antes, c.arvore())
	if existe(filepath.Join(c.amb.DataDir, "curadoria.json")) {
		t.Error("não deve finalizar após erro")
	}
	if registro, _ := estado.LerRegistro(c.amb); len(registro) != 0 {
		t.Errorf("registro = %+v", registro)
	}
}

func TestErroDeDiscoDepoisDeEscreverRegistraAplicacaoParcial(t *testing.T) {
	c := novoCenario(t)
	d := c.decisaoBase(contrato.NivelGlobal)
	p := c.plano(d)
	p.Finalizar = true
	antes := c.arvore()
	somenteLeitura(t, c.dir)

	res, err := Aplicar(c.amb, p)
	if err == nil {
		t.Fatal("esperava erro ao remover a origem")
	}
	if len(res.Aplicadas) != 0 || len(res.Erros) != 1 || !strings.Contains(res.Erros[0].Erro, "curador desfazer") {
		t.Fatalf("resultado = %+v", res)
	}
	registro, _ := estado.LerRegistro(c.amb)
	if len(registro) != 1 || len(registro[0].Criados) != 1 || len(registro[0].Removidos) != 0 {
		t.Fatalf("registro = %+v", registro)
	}
	if !strings.Contains(res.Erros[0].Erro, registro[0].ID) {
		t.Errorf("erro não cita o id %s: %s", registro[0].ID, res.Erros[0].Erro)
	}
	if existe(filepath.Join(c.amb.DataDir, "curadoria.json")) {
		t.Error("não deve finalizar após erro")
	}

	if err := os.Chmod(c.dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Desfazer(c.amb, registro[0].ID, false); err != nil {
		t.Fatalf("Desfazer: %v", err)
	}
	igual(t, antes, c.arvore())
}

func TestFalhaAoFinalizarApareceNosErros(t *testing.T) {
	c := novoCenario(t)
	p := c.plano(c.decisaoBase(contrato.NivelGlobal))
	p.Finalizar = true
	if err := os.WriteFile(filepath.Join(c.amb.DataDir, "curadoria.json"), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	res, err := Aplicar(c.amb, p)
	if err == nil || len(res.Aplicadas) != 1 || len(res.Erros) != 1 || res.Erros[0].Indice != -1 || res.Erros[0].Erro == "" {
		t.Errorf("resultado = %+v, %v", res, err)
	}
}

func TestIdsDistintosSemBackup(t *testing.T) {
	c := novoCenario(t)
	var ds []contrato.Decisao
	for _, nome := range []string{"perfil-usuario.md", "sqlc-generate.md", "testes-integracao.md"} {
		ds = append(ds, contrato.Decisao{Memoria: c.mem(nome), Nivel: contrato.NivelRepositorio})
	}
	for i := 0; i < 30; i++ {
		res, err := Aplicar(c.amb, c.plano(ds...))
		if err != nil || len(res.Aplicadas) != 3 {
			t.Fatalf("Aplicar = %+v, %v", res, err)
		}
		ids := map[string]bool{}
		for _, a := range res.Aplicadas {
			ids[a.ID] = true
		}
		if len(ids) != 3 {
			t.Fatalf("ids repetidos: %+v", res.Aplicadas)
		}
	}
}

func TestMarcarCurado(t *testing.T) {
	c := novoCenario(t)
	if err := estado.Enfileirar(c.amb, contrato.ItemFila{Repo: c.repo, DiretorioMemoria: c.dir, Raiz: c.raiz, Pendentes: 3}); err != nil {
		t.Fatal(err)
	}
	res, err := MarcarCurado(c.amb)
	if err != nil || res.Repo != c.repo || !res.UltimaCuradoria.Equal(c.amb.Agora()) {
		t.Fatalf("MarcarCurado = %+v, %v", res, err)
	}
	fila, _ := estado.LerFila(c.amb)
	if len(fila.Itens) != 0 {
		t.Errorf("fila = %+v", fila)
	}

	semMemoria := novoCenario(t)
	semMemoria.amb.Cwd = t.TempDir()
	semMemoria.amb.NomeProjeto = ""
	if _, err := MarcarCurado(semMemoria.amb); !EhEntrada(err) {
		t.Errorf("sem memória: %v", err)
	}
}
