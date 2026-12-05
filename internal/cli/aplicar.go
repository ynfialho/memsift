package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"

	"github.com/ynfialho/memsift/internal/ambiente"
	"github.com/ynfialho/memsift/internal/contrato"
	"github.com/ynfialho/memsift/internal/curadoria"
)

func cmdAplicar(amb ambiente.Ambiente, args []string, stdin io.Reader, stdout io.Writer) int {
	origem := "-"
	switch {
	case len(args) == 0:
	case len(args) == 2 && args[0] == "--plano":
		origem = args[1]
	case len(args) == 1 && len(args[0]) > len("--plano=") && args[0][:len("--plano=")] == "--plano=":
		origem = args[0][len("--plano="):]
	default:
		return escreverErro(stdout, "uso: curador aplicar [--plano ARQUIVO|-]", contrato.SaidaInvalida)
	}
	var leitor io.Reader = stdin
	if origem != "-" {
		f, err := os.Open(absoluto(amb.Cwd, origem))
		if err != nil {
			return escreverErro(stdout, fmt.Sprintf("abrindo plano: %v", err), contrato.SaidaInvalida)
		}
		defer f.Close()
		leitor = f
	}
	var plano contrato.Plano
	dec := json.NewDecoder(leitor)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&plano); err != nil {
		return escreverErro(stdout, fmt.Sprintf("plano inválido: %v", err), contrato.SaidaInvalida)
	}
	if _, err := dec.Token(); err != io.EOF {
		return escreverErro(stdout, "plano inválido: dados depois do objeto JSON", contrato.SaidaInvalida)
	}
	res, err := curadoria.Aplicar(amb, plano)
	if len(res.Aplicadas) == 0 && len(res.Erros) == 0 && err != nil {
		return falhaCuradoria(stdout, err)
	}
	codigo := contrato.SaidaOK
	switch {
	case err != nil:
		codigo = contrato.SaidaErroEstado
	case len(res.Erros) > 0:
		codigo = contrato.SaidaInvalida
	}
	if erroSaida := escreverJSON(stdout, res); erroSaida != nil {
		return contrato.SaidaErroEstado
	}
	return codigo
}
