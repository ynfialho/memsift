package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/ynfialho/memsift/internal/ambiente"
	"github.com/ynfialho/memsift/internal/avistamentos"
	"github.com/ynfialho/memsift/internal/contrato"
	"github.com/ynfialho/memsift/internal/memoria"
)

const (
	usoAvistamentos = "uso: curador avistamentos listar|registrar|recusar"
	usoListar       = "uso: curador avistamentos listar [--min-repos N] [--pendentes]"
	usoRegistrar    = "uso: curador avistamentos registrar --conceito ID --memoria ARQ [--resumo TEXTO]"
	usoRecusar      = "uso: curador avistamentos recusar ID"
)

func cmdAvistamentos(amb ambiente.Ambiente, args []string, stdin io.Reader, stdout io.Writer) int {
	if len(args) == 0 {
		return escreverErro(stdout, usoAvistamentos, contrato.SaidaInvalida)
	}
	switch args[0] {
	case "listar":
		return avistamentosListar(amb, args[1:], stdout)
	case "registrar":
		return avistamentosRegistrar(amb, args[1:], stdout)
	case "recusar":
		return avistamentosRecusar(amb, args[1:], stdout)
	}
	return escreverErro(stdout, usoAvistamentos, contrato.SaidaInvalida)
}

func lerOpcoes(args []string, comValor map[string]bool, semValor map[string]bool) (map[string]string, bool) {
	opcoes := map[string]string{}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if !strings.HasPrefix(a, "--") {
			return nil, false
		}
		nome, valor, temIgual := strings.Cut(a, "=")
		if _, repetida := opcoes[nome]; repetida {
			return nil, false
		}
		switch {
		case semValor[nome] && !temIgual:
			opcoes[nome] = ""
		case comValor[nome] && temIgual:
			opcoes[nome] = valor
		case comValor[nome] && i+1 < len(args):
			i++
			opcoes[nome] = args[i]
		default:
			return nil, false
		}
	}
	return opcoes, true
}

func avistamentosListar(amb ambiente.Ambiente, args []string, stdout io.Writer) int {
	opcoes, ok := lerOpcoes(args, map[string]bool{"--min-repos": true}, map[string]bool{"--pendentes": true})
	if !ok {
		return escreverErro(stdout, usoListar, contrato.SaidaInvalida)
	}
	minRepos := 0
	if v, tem := opcoes["--min-repos"]; tem {
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return escreverErro(stdout, "--min-repos deve ser um inteiro não negativo", contrato.SaidaInvalida)
		}
		minRepos = n
	}
	_, pendentes := opcoes["--pendentes"]
	conceitos, err := avistamentos.Listar(amb, minRepos, pendentes)
	if err != nil {
		return falhaAvistamentos(stdout, err)
	}
	return imprimir(stdout, contrato.ListaConceitos{Conceitos: conceitos})
}

func avistamentosRegistrar(amb ambiente.Ambiente, args []string, stdout io.Writer) int {
	opcoes, ok := lerOpcoes(args, map[string]bool{"--conceito": true, "--memoria": true, "--resumo": true}, nil)
	if !ok || opcoes["--conceito"] == "" || opcoes["--memoria"] == "" {
		return escreverErro(stdout, usoRegistrar, contrato.SaidaInvalida)
	}
	arq, repo, msg := conferirMemoria(amb, filepath.Clean(absoluto(amb.Cwd, opcoes["--memoria"])))
	if msg != "" {
		return escreverErro(stdout, msg, contrato.SaidaInvalida)
	}
	c, err := avistamentos.Registrar(amb, opcoes["--conceito"], opcoes["--resumo"], repo, arq)
	if err != nil {
		return falhaAvistamentos(stdout, err)
	}
	return imprimir(stdout, c)
}

func conferirMemoria(amb ambiente.Ambiente, arq string) (string, string, string) {
	info, err := os.Stat(arq)
	if err != nil || !info.Mode().IsRegular() {
		return "", "", fmt.Sprintf("memoria %s não existe ou não é um arquivo", arq)
	}
	real, err := filepath.EvalSymlinks(arq)
	if err != nil {
		return "", "", fmt.Sprintf("memoria %s ilegível: %v", arq, err)
	}
	if nome := filepath.Base(real); nome == "MEMORY.md" || !strings.HasSuffix(nome, ".md") {
		return "", "", "memoria deve ser um arquivo .md de memória, não o índice"
	}
	dir := filepath.Dir(real)
	if projetos, err := filepath.EvalSymlinks(filepath.Join(amb.ConfigDir, "projects")); err == nil {
		if rel, err := filepath.Rel(projetos, dir); err == nil {
			partes := strings.Split(rel, string(filepath.Separator))
			if len(partes) == 2 && partes[1] == "memory" && partes[0] != ".." && partes[0] != "." {
				return real, partes[0], ""
			}
		}
	}
	if local, _, err := memoria.LocalizarDiretorio(amb, amb.Cwd, ""); err == nil {
		if localReal, err := filepath.EvalSymlinks(local); err == nil && localReal == dir {
			return real, memoria.ChaveRepo(local), ""
		}
	}
	return "", "", "memoria deve estar num diretório de auto memory (ConfigDir/projects/<repo>/memory)"
}

func avistamentosRecusar(amb ambiente.Ambiente, args []string, stdout io.Writer) int {
	if len(args) != 1 || strings.HasPrefix(args[0], "--") {
		return escreverErro(stdout, usoRecusar, contrato.SaidaInvalida)
	}
	c, err := avistamentos.Recusar(amb, args[0])
	if err != nil {
		return falhaAvistamentos(stdout, err)
	}
	return imprimir(stdout, c)
}

func falhaAvistamentos(stdout io.Writer, err error) int {
	if avistamentos.EhEntrada(err) {
		return escreverErro(stdout, err.Error(), contrato.SaidaInvalida)
	}
	return escreverErro(stdout, err.Error(), contrato.SaidaErroEstado)
}
