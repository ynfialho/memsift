package avistamentos

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/ynfialho/memsift/internal/ambiente"
	"github.com/ynfialho/memsift/internal/contrato"
	"github.com/ynfialho/memsift/internal/estado"
)

const Arquivo = "avistamentos.json"

var reID = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

var (
	ErrIDInvalido    = errors.New("id de conceito inválido; use minúsculas, números e hifens (ex.: go-sqlc-nullable)")
	ErrDesconhecido  = errors.New("conceito desconhecido")
	ErrSemResumo     = errors.New("conceito novo exige --resumo")
	ErrJaPromovido   = errors.New("conceito já promovido")
	ErrEntradaVazia  = errors.New("repo e memoria são obrigatórios")
	ErrNivelInvalido = errors.New("nivel vazio")
)

func EhEntrada(err error) bool {
	for _, alvo := range []error{ErrIDInvalido, ErrDesconhecido, ErrSemResumo, ErrJaPromovido, ErrEntradaVazia, ErrNivelInvalido} {
		if errors.Is(err, alvo) {
			return true
		}
	}
	return false
}

func caminho(amb ambiente.Ambiente) (string, error) {
	if amb.DataDir == "" {
		return "", ambiente.ErrSemDataDir
	}
	return filepath.Join(amb.DataDir, Arquivo), nil
}

func Ler(amb ambiente.Ambiente) (contrato.Avistamentos, error) {
	arq, err := caminho(amb)
	if err != nil {
		return contrato.Avistamentos{}, err
	}
	var av contrato.Avistamentos
	if _, err := estado.LerJSON(arq, &av); err != nil {
		return contrato.Avistamentos{}, err
	}
	if av.Versao != 0 && av.Versao != contrato.VersaoFormato {
		return contrato.Avistamentos{}, fmt.Errorf("lendo %s: versao %d desconhecida", arq, av.Versao)
	}
	av.Versao = contrato.VersaoFormato
	if av.Conceitos == nil {
		av.Conceitos = []contrato.Conceito{}
	}
	desfeitas, err := decisoesDesfeitas(amb, av)
	if err != nil {
		return contrato.Avistamentos{}, err
	}
	for i := range av.Conceitos {
		if av.Conceitos[i].Ocorrencias == nil {
			av.Conceitos[i].Ocorrencias = []contrato.Ocorrencia{}
		}
		if p := av.Conceitos[i].Promovido; p != nil && desfeitas[p.Decisao] {
			av.Conceitos[i].Promovido = nil
		}
	}
	return av, nil
}

func decisoesDesfeitas(amb ambiente.Ambiente, av contrato.Avistamentos) (map[string]bool, error) {
	desfeitas := map[string]bool{}
	algumPromovido := false
	for _, c := range av.Conceitos {
		algumPromovido = algumPromovido || c.Promovido != nil
	}
	if !algumPromovido {
		return desfeitas, nil
	}
	linhas, err := estado.LerRegistro(amb)
	if err != nil {
		return nil, err
	}
	for _, l := range linhas {
		if l.Tipo == contrato.RegistroDesfazer {
			desfeitas[l.Alvo] = true
		}
	}
	return desfeitas, nil
}

func Buscar(amb ambiente.Ambiente, id string) (contrato.Conceito, error) {
	if !reID.MatchString(id) {
		return contrato.Conceito{}, ErrIDInvalido
	}
	av, err := Ler(amb)
	if err != nil {
		return contrato.Conceito{}, err
	}
	i := indice(av, id)
	if i < 0 {
		return contrato.Conceito{}, fmt.Errorf("%w: %s", ErrDesconhecido, id)
	}
	return av.Conceitos[i], nil
}

func ReposDistintos(c contrato.Conceito) int {
	repos := map[string]bool{}
	for _, o := range c.Ocorrencias {
		repos[o.Repo] = true
	}
	return len(repos)
}

func Listar(amb ambiente.Ambiente, minRepos int, soPendentes bool) ([]contrato.Conceito, error) {
	av, err := Ler(amb)
	if err != nil {
		return nil, err
	}
	res := []contrato.Conceito{}
	for _, c := range av.Conceitos {
		if ReposDistintos(c) < minRepos {
			continue
		}
		if soPendentes && (c.Promovido != nil || c.RecusadoEm != nil) {
			continue
		}
		res = append(res, c)
	}
	return res, nil
}

func Registrar(amb ambiente.Ambiente, conceito, resumo, repo, memoria string) (contrato.Conceito, error) {
	return comTrava(amb, func() (contrato.Conceito, error) {
		return RegistrarSemTrava(amb, conceito, resumo, repo, memoria)
	})
}

func RegistrarSemTrava(amb ambiente.Ambiente, conceito, resumo, repo, memoria string) (contrato.Conceito, error) {
	if !reID.MatchString(conceito) {
		return contrato.Conceito{}, ErrIDInvalido
	}
	if strings.TrimSpace(repo) == "" || strings.TrimSpace(memoria) == "" {
		return contrato.Conceito{}, ErrEntradaVazia
	}
	resumo = strings.TrimSpace(resumo)
	return alterar(amb, conceito, true, func(c *contrato.Conceito, novo bool) error {
		if novo && resumo == "" {
			return ErrSemResumo
		}
		if novo {
			c.Resumo = resumo
		}
		agora := amb.Agora().UTC()
		for i, o := range c.Ocorrencias {
			if o.Repo == repo && o.Memoria == memoria {
				c.Ocorrencias[i].Em = agora
				return nil
			}
		}
		c.Ocorrencias = append(c.Ocorrencias, contrato.Ocorrencia{Repo: repo, Memoria: memoria, Em: agora})
		return nil
	})
}

func Recusar(amb ambiente.Ambiente, id string) (contrato.Conceito, error) {
	return comTrava(amb, func() (contrato.Conceito, error) { return RecusarSemTrava(amb, id) })
}

func RecusarSemTrava(amb ambiente.Ambiente, id string) (contrato.Conceito, error) {
	if !reID.MatchString(id) {
		return contrato.Conceito{}, ErrIDInvalido
	}
	return alterar(amb, id, false, func(c *contrato.Conceito, _ bool) error {
		if c.Promovido != nil {
			return fmt.Errorf("%w: %s (decisão %s)", ErrJaPromovido, id, c.Promovido.Decisao)
		}
		agora := amb.Agora().UTC()
		c.RecusadoEm = &agora
		return nil
	})
}

func MarcarPromovido(amb ambiente.Ambiente, id, decisaoID, nivel string) (contrato.Conceito, error) {
	return comTrava(amb, func() (contrato.Conceito, error) {
		return MarcarPromovidoSemTrava(amb, id, decisaoID, nivel)
	})
}

func MarcarPromovidoSemTrava(amb ambiente.Ambiente, id, decisaoID, nivel string) (contrato.Conceito, error) {
	if !reID.MatchString(id) {
		return contrato.Conceito{}, ErrIDInvalido
	}
	if strings.TrimSpace(nivel) == "" {
		return contrato.Conceito{}, ErrNivelInvalido
	}
	if strings.TrimSpace(decisaoID) == "" {
		return contrato.Conceito{}, ErrEntradaVazia
	}
	return alterar(amb, id, false, func(c *contrato.Conceito, _ bool) error {
		if c.Promovido != nil {
			return fmt.Errorf("%w: %s (decisão %s)", ErrJaPromovido, id, c.Promovido.Decisao)
		}
		c.Promovido = &contrato.Promocao{Decisao: decisaoID, Nivel: nivel, Em: amb.Agora().UTC()}
		return nil
	})
}

func alterar(amb ambiente.Ambiente, id string, criar bool, mudar func(c *contrato.Conceito, novo bool) error) (contrato.Conceito, error) {
	if amb.DataDir == "" {
		return contrato.Conceito{}, ambiente.ErrSemDataDir
	}
	av, err := Ler(amb)
	if err != nil {
		return contrato.Conceito{}, err
	}
	i := indice(av, id)
	novo := i < 0
	if novo {
		if !criar {
			return contrato.Conceito{}, fmt.Errorf("%w: %s", ErrDesconhecido, id)
		}
		av.Conceitos = append(av.Conceitos, contrato.Conceito{ID: id, Ocorrencias: []contrato.Ocorrencia{}})
		i = len(av.Conceitos) - 1
	}
	if err := mudar(&av.Conceitos[i], novo); err != nil {
		return contrato.Conceito{}, err
	}
	if err := os.MkdirAll(amb.DataDir, 0o700); err != nil {
		return contrato.Conceito{}, fmt.Errorf("criando %s: %w", amb.DataDir, err)
	}
	arq, _ := caminho(amb)
	if err := estado.GravarJSONAtomico(arq, av); err != nil {
		return contrato.Conceito{}, err
	}
	return av.Conceitos[i], nil
}

func indice(av contrato.Avistamentos, id string) int {
	for i, c := range av.Conceitos {
		if c.ID == id {
			return i
		}
	}
	return -1
}

func comTrava(amb ambiente.Ambiente, f func() (contrato.Conceito, error)) (contrato.Conceito, error) {
	destravar, err := estado.Travar(amb, estado.EsperaComando)
	if err != nil {
		return contrato.Conceito{}, err
	}
	defer destravar()
	return f()
}
