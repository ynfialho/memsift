package curadoria

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ynfialho/memsift/internal/avistamentos"
	"github.com/ynfialho/memsift/internal/contrato"
	"github.com/ynfialho/memsift/internal/estado"
)

func (c *cenario) conceito(id string, ocorrencias ...contrato.Evidencia) {
	c.t.Helper()
	for i, o := range ocorrencias {
		resumo := ""
		if i == 0 {
			resumo = "Rode sqlc generate depois de mudar queries"
		}
		if _, err := avistamentos.Registrar(c.amb, id, resumo, o.Repo, o.Memoria); err != nil {
			c.t.Fatal(err)
		}
	}
}

func (c *cenario) decisaoConceito(nivel, id string) contrato.Decisao {
	d := c.decisaoBase(nivel)
	d.Evidencia = nil
	d.Conceito = id
	d.ManterOriginal = true
	return d
}

func TestConceitoComDoisReposPromove(t *testing.T) {
	for _, nivel := range []string{contrato.NivelSituacaoParecida, contrato.NivelSkill, contrato.NivelGlobal} {
		t.Run(nivel, func(t *testing.T) {
			c := novoCenario(t)
			c.conceito("sqlc-regenerar", c.evidencia("perfil-usuario.md")...)
			d := c.decisaoConceito(nivel, "sqlc-regenerar")
			res, err := Aplicar(c.amb, c.plano(d))
			if err != nil || len(res.Erros) > 0 || len(res.Aplicadas) != 1 {
				t.Fatalf("Aplicar = %+v, %v", res, err)
			}
			conc, err := avistamentos.Buscar(c.amb, "sqlc-regenerar")
			if err != nil {
				t.Fatal(err)
			}
			quero := contrato.Promocao{Decisao: res.Aplicadas[0].ID, Nivel: nivel, Em: c.amb.Agora().UTC()}
			if conc.Promovido == nil || *conc.Promovido != quero {
				t.Errorf("promovido = %+v, quero %+v", conc.Promovido, quero)
			}
			if !existe(c.mem("perfil-usuario.md")) {
				t.Error("manter_original deveria deixar a memória")
			}
			registro, err := estado.LerRegistro(c.amb)
			if err != nil || len(registro) != 1 || registro[0].Conceito != "sqlc-regenerar" {
				t.Errorf("registro = %+v, %v", registro, err)
			}
			if pend, _ := avistamentos.Listar(c.amb, 2, true); len(pend) != 0 {
				t.Errorf("promovido não deveria ficar pendente: %+v", pend)
			}
			destravar, err := estado.Travar(c.amb, 0)
			if err != nil {
				t.Fatalf("trava deveria ficar livre: %v", err)
			}
			destravar()
		})
	}
}

func TestConceitoComEvidenciaRecusado(t *testing.T) {
	c := novoCenario(t)
	c.conceito("sqlc-regenerar", c.evidencia("perfil-usuario.md")...)
	d := c.decisaoConceito(contrato.NivelSituacaoParecida, "sqlc-regenerar")
	d.Evidencia = c.evidencia("perfil-usuario.md")
	res, err := Aplicar(c.amb, c.plano(d))
	if err != nil || len(res.Erros) != 1 || !strings.Contains(res.Erros[0].Erro, "evidencia deve ficar vazia") {
		t.Fatalf("Aplicar = %+v, %v", res, err)
	}
}

func TestConceitoRecusado(t *testing.T) {
	casos := []struct {
		nome     string
		preparar func(c *cenario) contrato.Decisao
		erro     string
	}{
		{"um repo só", func(c *cenario) contrato.Decisao {
			c.conceito("sqlc-regenerar",
				contrato.Evidencia{Repo: c.repo, Memoria: c.mem("perfil-usuario.md")},
				contrato.Evidencia{Repo: c.repo, Memoria: c.mem("sqlc-generate.md")})
			return c.decisaoConceito(contrato.NivelSituacaoParecida, "sqlc-regenerar")
		}, "2 ou mais repositórios"},
		{"skill com um repo", func(c *cenario) contrato.Decisao {
			c.conceito("sqlc-regenerar", contrato.Evidencia{Repo: c.repo, Memoria: c.mem("perfil-usuario.md")})
			return c.decisaoConceito(contrato.NivelSkill, "sqlc-regenerar")
		}, "2 ou mais repositórios"},
		{"global com um repo", func(c *cenario) contrato.Decisao {
			c.conceito("sqlc-regenerar", contrato.Evidencia{Repo: c.repo, Memoria: c.mem("perfil-usuario.md")})
			return c.decisaoConceito(contrato.NivelGlobal, "sqlc-regenerar")
		}, "2 ou mais repositórios"},
		{"global com ocorrência apagada", func(c *cenario) contrato.Decisao {
			ev := c.evidencia("perfil-usuario.md")
			c.conceito("sqlc-regenerar", ev...)
			if err := os.Remove(ev[1].Memoria); err != nil {
				c.t.Fatal(err)
			}
			return c.decisaoConceito(contrato.NivelGlobal, "sqlc-regenerar")
		}, "não existe"},
		{"desconhecido", func(c *cenario) contrato.Decisao {
			return c.decisaoConceito(contrato.NivelSituacaoParecida, "nao-existe")
		}, "conceito desconhecido"},
		{"id inválido", func(c *cenario) contrato.Decisao {
			return c.decisaoConceito(contrato.NivelGlobal, "Nao_Existe")
		}, "id de conceito inválido"},
		{"desconhecido em global", func(c *cenario) contrato.Decisao {
			return c.decisaoConceito(contrato.NivelGlobal, "nao-existe")
		}, "conceito desconhecido"},
		{"já promovido", func(c *cenario) contrato.Decisao {
			c.conceito("sqlc-regenerar", c.evidencia("perfil-usuario.md")...)
			if _, err := avistamentos.MarcarPromovido(c.amb, "sqlc-regenerar", "20261201T000000Z-0000", contrato.NivelGlobal); err != nil {
				c.t.Fatal(err)
			}
			return c.decisaoConceito(contrato.NivelSituacaoParecida, "sqlc-regenerar")
		}, "já foi promovido pela decisão 20261201T000000Z-0000"},
		{"ocorrência apagada", func(c *cenario) contrato.Decisao {
			ev := c.evidencia("perfil-usuario.md")
			c.conceito("sqlc-regenerar", ev...)
			d := c.decisaoConceito(contrato.NivelSituacaoParecida, "sqlc-regenerar")
			if err := os.Remove(ev[1].Memoria); err != nil {
				c.t.Fatal(err)
			}
			return d
		}, "não existe"},
		{"nivel repositorio", func(c *cenario) contrato.Decisao {
			c.conceito("sqlc-regenerar", c.evidencia("perfil-usuario.md")...)
			return c.decisaoConceito(contrato.NivelRepositorio, "sqlc-regenerar")
		}, "conceito só vale para"},
		{"nivel parte_repositorio", func(c *cenario) contrato.Decisao {
			c.conceito("sqlc-regenerar", c.evidencia("perfil-usuario.md")...)
			return c.decisaoConceito(contrato.NivelParteRepositorio, "sqlc-regenerar")
		}, "conceito só vale para"},
		{"nivel descartar", func(c *cenario) contrato.Decisao {
			c.conceito("sqlc-regenerar", c.evidencia("perfil-usuario.md")...)
			return c.decisaoConceito(contrato.NivelDescartar, "sqlc-regenerar")
		}, "conceito só vale para"},
	}
	for _, tc := range casos {
		t.Run(tc.nome, func(t *testing.T) {
			c := novoCenario(t)
			d := tc.preparar(c)
			antes := c.arvore()
			res, err := Aplicar(c.amb, c.plano(d))
			if err != nil || len(res.Aplicadas) != 0 || len(res.Erros) != 1 {
				t.Fatalf("Aplicar = %+v, %v", res, err)
			}
			if !strings.Contains(res.Erros[0].Erro, tc.erro) {
				t.Errorf("erro = %q, quero conter %q", res.Erros[0].Erro, tc.erro)
			}
			igual(t, antes, c.arvore())
		})
	}
}

func TestConceitoRepetidoNoPlano(t *testing.T) {
	c := novoCenario(t)
	c.conceito("sqlc-regenerar", c.evidencia("perfil-usuario.md")...)
	d1 := c.decisaoConceito(contrato.NivelGlobal, "sqlc-regenerar")
	d2 := c.decisaoConceito(contrato.NivelGlobal, "sqlc-regenerar")
	d2.Memoria, d2.Slug = c.mem("sqlc-generate.md"), "outro-slug"
	res, err := Aplicar(c.amb, c.plano(d1, d2))
	if err != nil || len(res.Erros) != 1 || res.Erros[0].Indice != 1 || !strings.Contains(res.Erros[0].Erro, "mais de uma vez") {
		t.Fatalf("Aplicar = %+v, %v", res, err)
	}
}

func TestConceitoSemArquivoDeAvistamentosLegivel(t *testing.T) {
	c := novoCenario(t)
	if err := os.WriteFile(filepath.Join(c.amb.DataDir, avistamentos.Arquivo), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	res, err := Aplicar(c.amb, c.plano(c.decisaoConceito(contrato.NivelGlobal, "sqlc-regenerar")))
	if err != nil || len(res.Erros) != 1 || !strings.Contains(res.Erros[0].Erro, `lendo conceito "sqlc-regenerar"`) {
		t.Fatalf("Aplicar = %+v, %v", res, err)
	}
}

func TestDecisaoSemConceitoNaoTocaAvistamentos(t *testing.T) {
	c := novoCenario(t)
	res, err := Aplicar(c.amb, c.plano(c.decisaoBase(contrato.NivelSituacaoParecida)))
	if err != nil || len(res.Aplicadas) != 1 {
		t.Fatalf("Aplicar = %+v, %v", res, err)
	}
	if existe(filepath.Join(c.amb.DataDir, avistamentos.Arquivo)) {
		t.Error("avistamentos.json não deveria ser criado")
	}
}

func TestFalhaAoMarcarPromovidoRegistraAplicacaoParcial(t *testing.T) {
	c := novoCenario(t)
	c.conceito("sqlc-regenerar", c.evidencia("perfil-usuario.md")...)
	d := c.decisaoConceito(contrato.NivelGlobal, "sqlc-regenerar")
	antes := c.arvore()
	escrever(t, filepath.Join(c.amb.DataDir, estado.ArquivoTrava), "")
	escrever(t, filepath.Join(c.amb.DataDir, estado.ArquivoRegistro), "")
	somenteLeitura(t, c.amb.DataDir)

	res, err := Aplicar(c.amb, c.plano(d))
	if err == nil {
		t.Fatalf("Aplicar deveria falhar: %+v", res)
	}
	if len(res.Aplicadas) != 0 || len(res.Erros) != 1 || !strings.Contains(res.Erros[0].Erro, "marcando conceito sqlc-regenerar") || !strings.Contains(res.Erros[0].Erro, "curador desfazer") {
		t.Fatalf("resultado = %+v", res)
	}
	registro, _ := estado.LerRegistro(c.amb)
	if len(registro) != 1 || len(registro[0].Criados) != 1 {
		t.Fatalf("registro = %+v", registro)
	}
	if conc, _ := avistamentos.Buscar(c.amb, "sqlc-regenerar"); conc.Promovido != nil {
		t.Errorf("não deveria marcar promovido: %+v", conc.Promovido)
	}
	if err := os.Chmod(c.amb.DataDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Desfazer(c.amb, registro[0].ID, false); err != nil {
		t.Fatalf("Desfazer: %v", err)
	}
	igual(t, antes, c.arvore())
}

func TestConceitoDesconhecidoMensagemUnica(t *testing.T) {
	c := novoCenario(t)
	res, _ := Aplicar(c.amb, c.plano(c.decisaoConceito(contrato.NivelGlobal, "foo")))
	if len(res.Erros) != 1 || res.Erros[0].Erro != "conceito desconhecido: foo" {
		t.Fatalf("erros = %+v", res.Erros)
	}
}

func TestPromoverDeNovoDepoisDeDesfazer(t *testing.T) {
	c := novoCenario(t)
	c.conceito("sqlc-regenerar", c.evidencia("perfil-usuario.md")...)
	res, err := Aplicar(c.amb, c.plano(c.decisaoConceito(contrato.NivelGlobal, "sqlc-regenerar")))
	if err != nil || len(res.Aplicadas) != 1 {
		t.Fatalf("Aplicar = %+v, %v", res, err)
	}
	if _, err := Desfazer(c.amb, res.Aplicadas[0].ID, false); err != nil {
		t.Fatal(err)
	}
	if pend, _ := avistamentos.Listar(c.amb, 2, true); len(pend) != 1 {
		t.Fatalf("conceito deveria voltar a ficar pendente: %+v", pend)
	}
	res, err = Aplicar(c.amb, c.plano(c.decisaoConceito(contrato.NivelSkill, "sqlc-regenerar")))
	if err != nil || len(res.Aplicadas) != 1 {
		t.Fatalf("segunda promoção = %+v, %v", res, err)
	}
	if conc, _ := avistamentos.Buscar(c.amb, "sqlc-regenerar"); conc.Promovido == nil || conc.Promovido.Decisao != res.Aplicadas[0].ID {
		t.Errorf("promovido = %+v", conc.Promovido)
	}
}

func TestFalhaNoRegistroNaoMarcaPromovido(t *testing.T) {
	c := novoCenario(t)
	c.conceito("sqlc-regenerar", c.evidencia("perfil-usuario.md")...)
	if err := os.Mkdir(filepath.Join(c.amb.DataDir, estado.ArquivoRegistro), 0o700); err != nil {
		t.Fatal(err)
	}
	res, err := Aplicar(c.amb, c.plano(c.decisaoConceito(contrato.NivelGlobal, "sqlc-regenerar")))
	if err == nil || len(res.Aplicadas) != 0 {
		t.Fatalf("Aplicar = %+v, %v", res, err)
	}
	if conc, _ := avistamentos.Buscar(c.amb, "sqlc-regenerar"); conc.Promovido != nil {
		t.Errorf("sem registro não deveria marcar promovido: %+v", conc.Promovido)
	}
}
