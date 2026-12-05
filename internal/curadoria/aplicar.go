package curadoria

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/ynfialho/memsift/internal/ambiente"
	"github.com/ynfialho/memsift/internal/avistamentos"
	"github.com/ynfialho/memsift/internal/contrato"
	"github.com/ynfialho/memsift/internal/estado"
	"github.com/ynfialho/memsift/internal/memoria"
)

func Aplicar(amb ambiente.Ambiente, plano contrato.Plano) (contrato.ResultadoAplicar, error) {
	res := contrato.ResultadoAplicar{Aplicadas: []contrato.Aplicada{}, Erros: []contrato.ErroDecisao{}}
	res.Erros = append(res.Erros, Validar(amb, plano)...)
	if len(res.Erros) > 0 {
		res.Indice, _ = memoria.InfoIndice(plano.DiretorioMemoria)
		return res, nil
	}
	destravar, err := estado.Travar(amb, esperaTrava)
	if err != nil {
		return res, err
	}
	defer destravar()

	usados := map[string]bool{}
	for i, d := range plano.Decisoes {
		id, err := novoIDLivre(amb, usados)
		if err != nil {
			return res, err
		}
		if d.Conceito != "" {
			if c, err := avistamentos.Buscar(amb, d.Conceito); err != nil || c.Promovido != nil {
				if err == nil {
					err = fmt.Errorf("%w: %s (decisão %s)", avistamentos.ErrJaPromovido, d.Conceito, c.Promovido.Decisao)
				}
				res.Erros = append(res.Erros, contrato.ErroDecisao{Indice: i, Memoria: d.Memoria, Erro: err.Error()})
				res.Indice, _ = memoria.InfoIndice(plano.DiretorioMemoria)
				return res, err
			}
		}
		linha, errExec := executar(amb, plano, d, id)
		mudou := len(linha.Criados)+len(linha.Alterados)+len(linha.Removidos) > 0
		registrada := false
		if errExec == nil || mudou {
			if errReg := estado.AcrescentarRegistroSemTrava(amb, linha); errReg != nil {
				errExec = errors.Join(errExec, errReg)
			} else {
				registrada = true
			}
		}
		if errExec == nil && d.Conceito != "" {
			if _, err := avistamentos.MarcarPromovidoSemTrava(amb, d.Conceito, id, d.Nivel); err != nil {
				errExec = fmt.Errorf("marcando conceito %s como promovido: %w", d.Conceito, err)
			}
		}
		if errExec != nil {
			msg := errExec.Error()
			if mudou && registrada {
				msg += fmt.Sprintf(" (aplicação parcial registrada; desfaça com: curador desfazer %s)", id)
			}
			res.Erros = append(res.Erros, contrato.ErroDecisao{Indice: i, Memoria: d.Memoria, Erro: msg})
			res.Indice, _ = memoria.InfoIndice(plano.DiretorioMemoria)
			return res, errExec
		}
		res.Aplicadas = append(res.Aplicadas, contrato.Aplicada{ID: id, Memoria: d.Memoria, Nivel: d.Nivel, Destino: linha.Destino})
	}

	falhar := func(err error) (contrato.ResultadoAplicar, error) {
		res.Erros = append(res.Erros, contrato.ErroDecisao{Indice: indicePlano, Erro: err.Error()})
		return res, err
	}
	if plano.Finalizar {
		if err := estado.MarcarCuradoSemTrava(amb, plano.Repo, plano.DiretorioMemoria, plano.Raiz, amb.Agora().UTC()); err != nil {
			return falhar(fmt.Errorf("marcando curado: %w", err))
		}
		if err := estado.DesenfileirarSemTrava(amb, plano.Repo); err != nil {
			return falhar(fmt.Errorf("tirando da fila: %w", err))
		}
	}
	res.Indice, err = memoria.InfoIndice(plano.DiretorioMemoria)
	if err != nil {
		return falhar(err)
	}
	return res, nil
}

func novoIDLivre(amb ambiente.Ambiente, usados map[string]bool) (string, error) {
	for tentativa := 0; tentativa < 50; tentativa++ {
		id := estado.NovoID(amb)
		if usados[id] {
			continue
		}
		if _, err := os.Lstat(filepath.Join(amb.DataDir, "backups", id)); errors.Is(err, os.ErrNotExist) {
			usados[id] = true
			return id, nil
		}
	}
	return "", errors.New("não foi possível gerar um id de decisão único")
}
