package curadoria

import (
	"errors"
	"fmt"

	"github.com/ynfialho/memsift/internal/ambiente"
	"github.com/ynfialho/memsift/internal/contrato"
	"github.com/ynfialho/memsift/internal/estado"
	"github.com/ynfialho/memsift/internal/memoria"
)

func Pendentes(amb ambiente.Ambiente) (contrato.Pendentes, error) {
	dir, raiz, err := memoria.LocalizarDiretorio(amb, amb.Cwd, "")
	res := contrato.Pendentes{
		Repo:             memoria.ChaveRepo(dir),
		DiretorioMemoria: dir,
		Raiz:             raiz,
		Memorias:         []contrato.Memoria{},
		Avisos:           []string{},
	}
	if errors.Is(err, memoria.ErrSemMemoria) {
		res.Avisos = append(res.Avisos, "nenhum diretório de auto memory encontrado em "+dir)
		return res, nil
	}
	if err != nil {
		return res, err
	}
	res.UltimaCuradoria, err = estado.UltimaCuradoria(amb, res.Repo)
	if err != nil {
		return res, err
	}
	todas, err := memoria.Listar(dir)
	if err != nil {
		return res, err
	}
	for _, m := range todas {
		if res.UltimaCuradoria == nil || m.Modificado.After(*res.UltimaCuradoria) {
			res.Memorias = append(res.Memorias, m)
		}
	}
	res.Indice, err = memoria.InfoIndice(dir)
	return res, err
}

func Memorias(amb ambiente.Ambiente, todos bool) (contrato.ListaMemorias, error) {
	if todos {
		repos, err := memoria.ListarRepos(amb)
		return contrato.ListaMemorias{Repos: repos}, err
	}
	dir, _, err := memoria.LocalizarDiretorio(amb, amb.Cwd, "")
	if errors.Is(err, memoria.ErrSemMemoria) {
		return contrato.ListaMemorias{Repos: []contrato.RepoResumo{}}, nil
	}
	if err != nil {
		return contrato.ListaMemorias{}, err
	}
	lista, err := memoria.Listar(dir)
	if err != nil {
		return contrato.ListaMemorias{}, err
	}
	resumo := contrato.RepoResumo{Repo: memoria.ChaveRepo(dir), DiretorioMemoria: dir, Memorias: []contrato.MemoriaResumo{}}
	for _, m := range lista {
		resumo.Memorias = append(resumo.Memorias, contrato.MemoriaResumo{
			Arquivo: m.Arquivo, Titulo: m.Titulo, Descricao: m.Descricao, Tipo: m.Tipo,
		})
	}
	return contrato.ListaMemorias{Repos: []contrato.RepoResumo{resumo}}, nil
}

func MarcarCurado(amb ambiente.Ambiente) (contrato.ResultadoMarcarCurado, error) {
	dir, raiz, err := memoria.LocalizarDiretorio(amb, amb.Cwd, "")
	if errors.Is(err, memoria.ErrSemMemoria) {
		return contrato.ResultadoMarcarCurado{}, entrada("nenhum auto memory encontrado para %s", amb.Cwd)
	}
	if err != nil {
		return contrato.ResultadoMarcarCurado{}, err
	}
	destravar, err := estado.Travar(amb, esperaTrava)
	if err != nil {
		return contrato.ResultadoMarcarCurado{}, err
	}
	defer destravar()
	repo := memoria.ChaveRepo(dir)
	agora := amb.Agora().UTC()
	if err := estado.MarcarCuradoSemTrava(amb, repo, dir, raiz, agora); err != nil {
		return contrato.ResultadoMarcarCurado{}, fmt.Errorf("marcando %s como curado: %w", repo, err)
	}
	if err := estado.DesenfileirarSemTrava(amb, repo); err != nil {
		return contrato.ResultadoMarcarCurado{}, fmt.Errorf("tirando %s da fila: %w", repo, err)
	}
	return contrato.ResultadoMarcarCurado{Repo: repo, UltimaCuradoria: agora}, nil
}
