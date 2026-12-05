package curadoria

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/ynfialho/memsift/internal/ambiente"
	"github.com/ynfialho/memsift/internal/avistamentos"
	"github.com/ynfialho/memsift/internal/contrato"
	"github.com/ynfialho/memsift/internal/gitutil"
	"github.com/ynfialho/memsift/internal/memoria"
	"github.com/ynfialho/memsift/internal/segredos"
)

var reSlug = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

const indicePlano = -1

func Validar(amb ambiente.Ambiente, plano contrato.Plano) []contrato.ErroDecisao {
	if msg := validarPlano(amb, plano); msg != "" {
		return []contrato.ErroDecisao{{Indice: indicePlano, Erro: msg}}
	}
	dirReal, err := filepath.EvalSymlinks(plano.DiretorioMemoria)
	if err != nil {
		return []contrato.ErroDecisao{{Indice: indicePlano, Erro: fmt.Sprintf("diretorio_memoria ilegível: %v", err)}}
	}
	erros := []contrato.ErroDecisao{}
	vistas := map[string]bool{}
	destinos := map[string]bool{}
	conceitos := map[string]bool{}
	for i, d := range plano.Decisoes {
		if msg := validarDecisao(amb, plano, dirReal, d, vistas, destinos, conceitos); msg != "" {
			erros = append(erros, contrato.ErroDecisao{Indice: i, Memoria: d.Memoria, Erro: msg})
		}
	}
	return erros
}

func validarPlano(amb ambiente.Ambiente, plano contrato.Plano) string {
	if plano.Versao != contrato.VersaoFormato {
		return fmt.Sprintf("versao deve ser %d (veio %d)", contrato.VersaoFormato, plano.Versao)
	}
	if info, err := os.Stat(plano.DiretorioMemoria); plano.DiretorioMemoria == "" || err != nil || !info.IsDir() {
		return "diretorio_memoria não é uma pasta existente"
	}
	if chave := memoria.ChaveRepo(plano.DiretorioMemoria); plano.Repo != chave {
		return fmt.Sprintf("repo %q não corresponde ao diretorio_memoria (esperado %q)", plano.Repo, chave)
	}
	if !ehDiretorioDeMemoria(amb, plano.DiretorioMemoria) {
		return "diretorio_memoria não é um auto memory deste usuário (esperado ConfigDir/projects/<repo>/memory)"
	}
	return ""
}

func resolvido(caminho string) string {
	if r, err := filepath.EvalSymlinks(caminho); err == nil {
		return r
	}
	return filepath.Clean(caminho)
}

func dentroDeProjetos(amb ambiente.Ambiente, caminho string) (repo string, ok bool) {
	rel, err := filepath.Rel(resolvido(filepath.Join(amb.ConfigDir, "projects")), resolvido(caminho))
	if err != nil {
		return "", false
	}
	partes := strings.Split(rel, string(filepath.Separator))
	if len(partes) < 2 || partes[0] == ".." || partes[0] == "." || partes[1] != "memory" {
		return "", false
	}
	return partes[0], true
}

func ehDiretorioDeMemoria(amb ambiente.Ambiente, dir string) bool {
	if repo, ok := dentroDeProjetos(amb, dir); ok && repo != "" {
		rel, _ := filepath.Rel(resolvido(filepath.Join(amb.ConfigDir, "projects", repo, "memory")), resolvido(dir))
		if rel == "." {
			return true
		}
	}
	localizado, _, err := memoria.LocalizarDiretorio(amb, amb.Cwd, "")
	return err == nil && resolvido(localizado) == resolvido(dir)
}

func validarDecisao(amb ambiente.Ambiente, plano contrato.Plano, dirReal string, d contrato.Decisao, vistas, destinos, conceitos map[string]bool) string {
	if !nivelValido(d.Nivel) {
		return fmt.Sprintf("nivel desconhecido %q; use um de %s", d.Nivel, strings.Join(contrato.Niveis, ", "))
	}
	chave, msg := validarMemoria(dirReal, d.Memoria)
	if msg != "" {
		return msg
	}
	if vistas[chave] {
		return "memoria aparece mais de uma vez no plano; deixe só uma decisão por memória"
	}
	vistas[chave] = true

	escreveFora := d.Nivel != contrato.NivelDescartar && d.Nivel != contrato.NivelRepositorio
	if escreveFora {
		if !reSlug.MatchString(d.Slug) {
			return fmt.Sprintf("slug %q inválido; use minúsculas, números e hifens (ex.: go-sqlc-nullable)", d.Slug)
		}
		if strings.TrimSpace(d.Conteudo) == "" {
			return "conteudo vazio; escreva o texto da regra"
		}
	}
	switch d.Nivel {
	case contrato.NivelParteRepositorio, contrato.NivelSituacaoParecida:
		if len(d.Paths) == 0 {
			return "paths vazio; informe ao menos um glob"
		}
		for _, p := range d.Paths {
			if strings.TrimSpace(p) == "" {
				return "paths tem um item vazio; remova-o"
			}
		}
	case contrato.NivelGlobal, contrato.NivelSkill:
		if len(d.Paths) > 0 {
			return "paths deve ficar vazio neste nivel; remova-o"
		}
	}
	if d.Nivel == contrato.NivelSituacaoParecida && strings.TrimSpace(d.Condicao) == "" {
		return "condicao vazia; diga em que situação a regra vale"
	}
	if d.Nivel == contrato.NivelSkill && strings.TrimSpace(d.Descricao) == "" {
		return "descricao vazia; diga quando a skill deve ser usada"
	}
	ev, msg := evidenciaDe(amb, d, conceitos)
	if msg != "" {
		return msg
	}
	if d.Conceito != "" || d.Nivel == contrato.NivelSituacaoParecida || d.Nivel == contrato.NivelSkill {
		if msg := validarEvidencia(amb, plano, ev); msg != "" {
			return msg
		}
	}
	switch d.Nivel {
	case contrato.NivelSituacaoParecida, contrato.NivelSkill, contrato.NivelGlobal:
		if !d.Confirmado {
			return "confirmado deve ser true; peça a confirmação do usuário antes"
		}
	}
	if escreveFora {
		for _, campo := range []struct{ nome, texto string }{{"conteudo", d.Conteudo}, {"descricao", d.Descricao}, {"condicao", d.Condicao}} {
			if achados := segredos.Varrer(campo.texto); len(achados) > 0 {
				return fmt.Sprintf("possível segredo em %s (regra %s, linha %d); remova-o do texto", campo.nome, achados[0].Regra, achados[0].Linha)
			}
		}
	}
	if d.Nivel == contrato.NivelParteRepositorio {
		if msg := validarRaizGit(plano.Raiz); msg != "" {
			return msg
		}
	}
	if destino := DestinoDe(amb, plano, d); destino != "" {
		if _, err := os.Lstat(destino); err == nil {
			return fmt.Sprintf("destino %s já existe; escolha outro slug", destino)
		}
		if destinos[destino] {
			return fmt.Sprintf("destino %s repetido no plano; use slugs diferentes", destino)
		}
		destinos[destino] = true
	}
	return ""
}

func nivelValido(nivel string) bool {
	for _, n := range contrato.Niveis {
		if n == nivel {
			return true
		}
	}
	return false
}

func validarMemoria(dirReal, memoriaArq string) (string, string) {
	if memoriaArq == "" || !filepath.IsAbs(memoriaArq) {
		return "", "memoria deve ser um caminho absoluto"
	}
	real, err := filepath.EvalSymlinks(memoriaArq)
	if err != nil {
		return "", fmt.Sprintf("memoria %s não existe", memoriaArq)
	}
	if info, err := os.Stat(real); err != nil || !info.Mode().IsRegular() {
		return "", "memoria não é um arquivo"
	}
	rel, err := filepath.Rel(dirReal, real)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", "memoria fora do diretorio_memoria"
	}
	nome := filepath.Base(filepath.Clean(memoriaArq))
	if rel != nome || filepath.Base(real) != nome {
		return "", "memoria deve ser um arquivo direto de diretorio_memoria, sem links"
	}
	if nome == "MEMORY.md" || !strings.HasSuffix(nome, ".md") {
		return "", "memoria deve ser um arquivo .md de memória, não o índice"
	}
	return real, ""
}

func evidenciaDe(amb ambiente.Ambiente, d contrato.Decisao, conceitos map[string]bool) ([]contrato.Evidencia, string) {
	if d.Conceito == "" {
		return d.Evidencia, ""
	}
	switch d.Nivel {
	case contrato.NivelSituacaoParecida, contrato.NivelSkill, contrato.NivelGlobal:
	default:
		return nil, fmt.Sprintf("conceito só vale para %s, %s ou %s; deixe-o vazio", contrato.NivelSituacaoParecida, contrato.NivelSkill, contrato.NivelGlobal)
	}
	if len(d.Evidencia) > 0 {
		return nil, "evidencia deve ficar vazia quando conceito vem preenchido; a evidência vem das ocorrências do conceito"
	}
	if conceitos[d.Conceito] {
		return nil, "conceito aparece mais de uma vez no plano; promova cada conceito numa decisão só"
	}
	conceitos[d.Conceito] = true
	c, err := avistamentos.Buscar(amb, d.Conceito)
	if avistamentos.EhEntrada(err) {
		return nil, err.Error()
	}
	if err != nil {
		return nil, fmt.Sprintf("lendo conceito %q: %v", d.Conceito, err)
	}
	if c.Promovido != nil {
		return nil, fmt.Sprintf("conceito %q já foi promovido pela decisão %s", d.Conceito, c.Promovido.Decisao)
	}
	ev := make([]contrato.Evidencia, 0, len(c.Ocorrencias))
	for _, o := range c.Ocorrencias {
		ev = append(ev, contrato.Evidencia{Repo: o.Repo, Memoria: o.Memoria})
	}
	return ev, ""
}

func validarEvidencia(amb ambiente.Ambiente, plano contrato.Plano, ev []contrato.Evidencia) string {
	repos := map[string]bool{}
	for _, e := range ev {
		if strings.TrimSpace(e.Repo) == "" {
			return "evidencia com repo vazio"
		}
		if !filepath.IsAbs(e.Memoria) {
			return "evidencia: memoria deve ser um caminho absoluto"
		}
		if info, err := os.Stat(e.Memoria); err != nil || !info.Mode().IsRegular() {
			return fmt.Sprintf("evidencia: arquivo %s não existe", e.Memoria)
		}
		if !evidenciaDoRepo(amb, plano, e) {
			return fmt.Sprintf("evidencia: %s não é uma memória do repo %s", e.Memoria, e.Repo)
		}
		repos[e.Repo] = true
	}
	if len(repos) < 2 {
		return "evidencia precisa de memórias de 2 ou mais repositórios distintos"
	}
	return ""
}

func evidenciaDoRepo(amb ambiente.Ambiente, plano contrato.Plano, e contrato.Evidencia) bool {
	arquivo := resolvido(e.Memoria)
	if !strings.HasSuffix(arquivo, ".md") {
		return false
	}
	if e.Repo == plano.Repo {
		if rel, err := filepath.Rel(resolvido(plano.DiretorioMemoria), arquivo); err == nil && rel == filepath.Base(arquivo) {
			return true
		}
	}
	repo, ok := dentroDeProjetos(amb, arquivo)
	if !ok || repo != e.Repo {
		return false
	}
	return filepath.Dir(arquivo) == resolvido(filepath.Join(amb.ConfigDir, "projects", repo, "memory"))
}

func validarRaizGit(raiz string) string {
	if raiz == "" {
		return "raiz vazia; parte_repositorio exige a raiz do repositório git"
	}
	topo, ok := gitutil.Raiz(raiz)
	if !ok {
		return "raiz não é um repositório git"
	}
	a, errA := filepath.EvalSymlinks(raiz)
	b, errB := filepath.EvalSymlinks(topo)
	if errA != nil || errB != nil || a != b {
		return "raiz deve ser a raiz do repositório git (" + topo + ")"
	}
	return ""
}

func DestinoDe(amb ambiente.Ambiente, plano contrato.Plano, d contrato.Decisao) string {
	switch d.Nivel {
	case contrato.NivelParteRepositorio:
		return filepath.Join(plano.Raiz, ".claude", "rules", "pessoal", d.Slug+".md")
	case contrato.NivelSituacaoParecida:
		return filepath.Join(amb.ConfigDir, "rules", "memsift-"+d.Slug+".md")
	case contrato.NivelGlobal:
		return filepath.Join(amb.ConfigDir, "rules", "memsift-global-"+d.Slug+".md")
	case contrato.NivelSkill:
		return filepath.Join(amb.ConfigDir, "skills", d.Slug, "SKILL.md")
	}
	return ""
}
