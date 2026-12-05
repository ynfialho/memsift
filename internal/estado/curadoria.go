package estado

import (
	"errors"
	"time"

	"github.com/ynfialho/memsift/internal/ambiente"
	"github.com/ynfialho/memsift/internal/contrato"
)

func lerCuradoria(amb ambiente.Ambiente) (string, contrato.Curadoria, error) {
	caminho, err := caminhoEstado(amb, ArquivoCuradoria)
	if err != nil {
		return "", contrato.Curadoria{}, err
	}
	var cur contrato.Curadoria
	if _, err := LerJSON(caminho, &cur); err != nil {
		return "", contrato.Curadoria{}, err
	}
	if err := conferirVersao(caminho, cur.Versao); err != nil {
		return "", contrato.Curadoria{}, err
	}
	cur.Versao = contrato.VersaoFormato
	if cur.Repos == nil {
		cur.Repos = map[string]contrato.CuradoriaRepo{}
	}
	return caminho, cur, nil
}

func UltimaCuradoria(amb ambiente.Ambiente, repo string) (*time.Time, error) {
	_, cur, err := lerCuradoria(amb)
	if err != nil {
		return nil, err
	}
	r, ok := cur.Repos[repo]
	if !ok {
		return nil, nil
	}
	quando := r.UltimaCuradoria
	return &quando, nil
}

func MarcarCurado(amb ambiente.Ambiente, repo, dirMemoria, raiz string, quando time.Time) error {
	return comTrava(amb, func() error { return MarcarCuradoSemTrava(amb, repo, dirMemoria, raiz, quando) })
}

func MarcarCuradoSemTrava(amb ambiente.Ambiente, repo, dirMemoria, raiz string, quando time.Time) error {
	if repo == "" {
		return errors.New("marcando curado: repo vazio")
	}
	if _, err := prepararEstado(amb, ArquivoCuradoria); err != nil {
		return err
	}
	caminho, cur, err := lerCuradoria(amb)
	if err != nil {
		return err
	}
	cur.Repos[repo] = contrato.CuradoriaRepo{
		DiretorioMemoria: dirMemoria,
		Raiz:             raiz,
		UltimaCuradoria:  quando.UTC(),
	}
	return GravarJSONAtomico(caminho, cur)
}
