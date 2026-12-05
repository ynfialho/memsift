package segredos

import (
	"regexp"
	"sort"
	"strings"

	"github.com/ynfialho/memsift/internal/contrato"
)

type regra struct {
	nome       string
	expressoes []*regexp.Regexp
}

const (
	regraAnthropic = "anthropic-key"
	regraOpenAI    = "openai-key"
	visiveis       = 4
)

var reAnthropic = regexp.MustCompile(`sk-ant-[A-Za-z0-9_\-]{20,}`)

var regras = []regra{
	{"aws-access-key", compilar(`AKIA[0-9A-Z]{16}`)},
	{"github-token", compilar(`gh[pousr]_[A-Za-z0-9]{36,}`, `github_pat_[A-Za-z0-9_]{22,}`)},
	{regraAnthropic, []*regexp.Regexp{reAnthropic}},
	{regraOpenAI, compilar(`sk-(proj-)?[A-Za-z0-9]{20,}`)},
	{"slack-token", compilar(`xox[baprs]-[A-Za-z0-9-]{10,}`)},
	{"google-api-key", compilar(`AIza[0-9A-Za-z_\-]{35}`)},
	{"chave-privada", compilar(`-----BEGIN [A-Z ]*PRIVATE KEY-----`)},
	{"jwt", compilar(`eyJ[A-Za-z0-9_-]{10,}\.eyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}`)},
	{"url-com-senha", compilar(`[a-z][a-z0-9+.-]*://[^/\s:@]+:[^@\s]+@`)},
	{"atribuicao-generica", compilar(`(?i)(password|passwd|senha|secret|segredo|token|api[_-]?key)\s*[:=]\s*['"]?[^\s'"]{8,}`)},
}

func compilar(padroes ...string) []*regexp.Regexp {
	res := make([]*regexp.Regexp, len(padroes))
	for i, p := range padroes {
		res[i] = regexp.MustCompile(p)
	}
	return res
}

type casamento struct {
	achado contrato.Achado
	inicio int
}

func Varrer(texto string) []contrato.Achado {
	var todos []casamento
	for i, linha := range strings.Split(texto, "\n") {
		todos = append(todos, varrerLinha(linha, i+1)...)
	}
	sort.SliceStable(todos, func(a, b int) bool {
		x, y := todos[a], todos[b]
		if x.achado.Linha != y.achado.Linha {
			return x.achado.Linha < y.achado.Linha
		}
		if x.achado.Regra != y.achado.Regra {
			return x.achado.Regra < y.achado.Regra
		}
		return x.inicio < y.inicio
	})
	achados := make([]contrato.Achado, len(todos))
	for i, c := range todos {
		achados[i] = c.achado
	}
	return achados
}

func varrerLinha(linha string, numero int) []casamento {
	var res []casamento
	anthropic := reAnthropic.FindAllStringIndex(linha, -1)
	for _, r := range regras {
		for _, re := range r.expressoes {
			for _, pos := range re.FindAllStringIndex(linha, -1) {
				if r.nome == regraOpenAI && dentroDeAlgum(pos, anthropic) {
					continue
				}
				res = append(res, casamento{
					achado: contrato.Achado{Regra: r.nome, Linha: numero, Trecho: mascarar(linha[pos[0]:pos[1]])},
					inicio: pos[0],
				})
			}
		}
	}
	return res
}

func dentroDeAlgum(pos []int, intervalos [][]int) bool {
	for _, iv := range intervalos {
		if pos[0] >= iv[0] && pos[1] <= iv[1] {
			return true
		}
	}
	return false
}

func mascarar(s string) string {
	runas := []rune(s)
	if len(runas) <= visiveis {
		return strings.Repeat("*", len(runas))
	}
	return string(runas[:visiveis]) + strings.Repeat("*", len(runas)-visiveis)
}
