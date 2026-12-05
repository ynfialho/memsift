package estado

import (
	"errors"

	"github.com/ynfialho/memsift/internal/ambiente"
	"github.com/ynfialho/memsift/internal/contrato"
)

func LerFila(amb ambiente.Ambiente) (contrato.Fila, error) {
	caminho, err := caminhoEstado(amb, ArquivoFila)
	if err != nil {
		return contrato.Fila{}, err
	}
	var fila contrato.Fila
	if _, err := LerJSON(caminho, &fila); err != nil {
		return contrato.Fila{}, err
	}
	if err := conferirVersao(caminho, fila.Versao); err != nil {
		return contrato.Fila{}, err
	}
	fila.Versao = contrato.VersaoFormato
	if fila.Itens == nil {
		fila.Itens = []contrato.ItemFila{}
	}
	return fila, nil
}

func Enfileirar(amb ambiente.Ambiente, item contrato.ItemFila) error {
	return comTrava(amb, func() error { return EnfileirarSemTrava(amb, item) })
}

func EnfileirarSemTrava(amb ambiente.Ambiente, item contrato.ItemFila) error {
	if item.Repo == "" {
		return errors.New("enfileirando: repo vazio")
	}
	caminho, err := prepararEstado(amb, ArquivoFila)
	if err != nil {
		return err
	}
	fila, err := LerFila(amb)
	if err != nil {
		return err
	}
	item.EnfileiradoEm = item.EnfileiradoEm.UTC()
	substituiu := false
	for i := range fila.Itens {
		if fila.Itens[i].Repo == item.Repo {
			fila.Itens[i] = item
			substituiu = true
			break
		}
	}
	if !substituiu {
		fila.Itens = append(fila.Itens, item)
	}
	return GravarJSONAtomico(caminho, fila)
}

func Desenfileirar(amb ambiente.Ambiente, repo string) error {
	return comTrava(amb, func() error { return DesenfileirarSemTrava(amb, repo) })
}

func DesenfileirarSemTrava(amb ambiente.Ambiente, repo string) error {
	caminho, err := caminhoEstado(amb, ArquivoFila)
	if err != nil {
		return err
	}
	fila, err := LerFila(amb)
	if err != nil {
		return err
	}
	restantes := make([]contrato.ItemFila, 0, len(fila.Itens))
	for _, it := range fila.Itens {
		if it.Repo != repo {
			restantes = append(restantes, it)
		}
	}
	if len(restantes) == len(fila.Itens) {
		return nil
	}
	fila.Itens = restantes
	return GravarJSONAtomico(caminho, fila)
}

func comTrava(amb ambiente.Ambiente, f func() error) error {
	destravar, err := Travar(amb, EsperaComando)
	if err != nil {
		return err
	}
	defer destravar()
	return f()
}
