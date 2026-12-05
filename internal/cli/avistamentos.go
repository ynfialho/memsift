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
	arq := filepath.Clean(absoluto(amb.Cwd, opcoes["--memoria"]))
	if msg := conferirMemoria(arq); msg != "" {
		return escreverErro(stdout, msg, contrato.SaidaInvalida)
	}
	repo := memoria.ChaveRepo(filepath.Dir(arq))
	c, err := avistamentos.Registrar(amb, opcoes["--conceito"], opcoes["--resumo"], repo, arq)
	if err != nil {
		return falhaAvistamentos(stdout, err)
	}
	return imprimir(stdout, c)
}

func conferirMemoria(arq string) string {
	info, err := os.Stat(arq)
	if err != nil || !info.Mode().IsRegular() {
		return fmt.Sprintf("memoria %s não existe ou não é um arquivo", arq)
	}
	if nome := filepath.Base(arq); nome == "MEMORY.md" || !strings.HasSuffix(nome, ".md") {
		return "memoria deve ser um arquivo .md de memória, não o índice"
	}
	return ""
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
