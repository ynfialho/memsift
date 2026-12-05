package curadoria

import (
	"errors"
	"os"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/ynfialho/memsift/internal/ambiente"
	"github.com/ynfialho/memsift/internal/contrato"
	"github.com/ynfialho/memsift/internal/estado"
	"github.com/ynfialho/memsift/internal/memoria"
)

const limiteDecisoesRecentes = 20

type frontmatterLido struct {
	Paths       []string `yaml:"paths"`
	Name        string   `yaml:"name"`
	Description string   `yaml:"description"`
}

func Escopos(amb ambiente.Ambiente, todos bool) (contrato.Escopos, error) {
	res := contrato.Escopos{
		ParteRepositorio: []contrato.ItemEscopo{},
		SituacaoParecida: []contrato.ItemEscopo{},
		Skill:            []contrato.SkillEscopo{},
		Global:           []contrato.ItemGlobal{},
		DecisoesRecentes: []contrato.LinhaRegistro{},
	}
	dir, _, err := memoria.LocalizarDiretorio(amb, amb.Cwd, "")
	res.Repositorio = contrato.RepositorioEscopo{Repo: memoria.ChaveRepo(dir), DiretorioMemoria: dir}
	switch {
	case errors.Is(err, memoria.ErrSemMemoria):
	case err != nil:
		return res, err
	default:
		lista, err := memoria.Listar(dir)
		if err != nil {
			return res, err
		}
		res.Repositorio.Memorias = len(lista)
		if res.Repositorio.Indice, err = memoria.InfoIndice(dir); err != nil {
			return res, err
		}
	}

	registro, err := estado.LerRegistro(amb)
	if err != nil {
		return res, err
	}
	desfeitas := map[string]bool{}
	for _, l := range registro {
		if l.Tipo == contrato.RegistroDesfazer {
			desfeitas[l.Alvo] = true
		}
	}
	var vivas []contrato.LinhaRegistro
	for _, l := range registro {
		if l.Tipo != contrato.RegistroDecisao || desfeitas[l.ID] {
			continue
		}
		if todos || l.Repo == res.Repositorio.Repo {
			vivas = append(vivas, l)
		}
		if l.Destino == "" || l.Destino == l.Memoria {
			continue
		}
		fm, resumo, ok := lerDestino(l.Destino)
		if !ok {
			continue
		}
		switch l.Nivel {
		case contrato.NivelParteRepositorio:
			if todos || l.Repo == res.Repositorio.Repo {
				res.ParteRepositorio = append(res.ParteRepositorio, contrato.ItemEscopo{ID: l.ID, Arquivo: l.Destino, Paths: semNil(fm.Paths), Resumo: resumo})
			}
		case contrato.NivelSituacaoParecida:
			res.SituacaoParecida = append(res.SituacaoParecida, contrato.ItemEscopo{ID: l.ID, Arquivo: l.Destino, Paths: semNil(fm.Paths), Resumo: resumo})
		case contrato.NivelSkill:
			res.Skill = append(res.Skill, contrato.SkillEscopo{ID: l.ID, Arquivo: l.Destino, Nome: fm.Name, Descricao: fm.Description})
		case contrato.NivelGlobal:
			res.Global = append(res.Global, contrato.ItemGlobal{ID: l.ID, Arquivo: l.Destino, Resumo: resumo})
		}
	}
	for i := len(vivas) - 1; i >= 0 && len(res.DecisoesRecentes) < limiteDecisoesRecentes; i-- {
		res.DecisoesRecentes = append(res.DecisoesRecentes, vivas[i])
	}
	return res, nil
}

func semNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func lerDestino(caminho string) (frontmatterLido, string, bool) {
	dados, err := os.ReadFile(caminho)
	if err != nil {
		return frontmatterLido{}, "", false
	}
	var fm frontmatterLido
	bruto, corpo, ok := dividirFrontmatter(dados)
	if ok {
		_ = yaml.Unmarshal(bruto, &fm)
	}
	for _, linha := range strings.Split(string(corpo), "\n") {
		if t := strings.TrimSpace(linha); t != "" {
			return fm, t, true
		}
	}
	return fm, "", true
}
