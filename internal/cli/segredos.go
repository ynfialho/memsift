package cli

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"

	"github.com/ynfialho/memsift/internal/ambiente"
	"github.com/ynfialho/memsift/internal/contrato"
	"github.com/ynfialho/memsift/internal/segredos"
)

func cmdSegredos(amb ambiente.Ambiente, args []string, stdin io.Reader, stdout io.Writer) int {
	if len(args) > 0 && args[0] == "--" {
		args = args[1:]
	}
	if len(args) > 1 {
		return escreverErro(stdout, "uso: curador segredos [ARQUIVO|-]", contrato.SaidaInvalida)
	}
	var (
		dados []byte
		err   error
	)
	if len(args) == 0 || args[0] == "-" {
		dados, err = io.ReadAll(stdin)
		if err != nil {
			return escreverErro(stdout, fmt.Sprintf("lendo stdin: %v", err), contrato.SaidaErroEstado)
		}
	} else {
		caminho := absoluto(amb.Cwd, args[0])
		info, err := os.Stat(caminho)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			return escreverErro(stdout, fmt.Sprintf("arquivo não encontrado: %s", caminho), contrato.SaidaInvalida)
		case err == nil && info.IsDir():
			return escreverErro(stdout, fmt.Sprintf("não é um arquivo: %s", caminho), contrato.SaidaInvalida)
		}
		dados, err = os.ReadFile(caminho)
		if err != nil {
			return escreverErro(stdout, fmt.Sprintf("lendo %s: %v", caminho, err), contrato.SaidaErroEstado)
		}
	}
	res := contrato.ResultadoSegredos{Achados: segredos.Varrer(string(dados))}
	if err := escreverJSON(stdout, res); err != nil {
		return contrato.SaidaErroEstado
	}
	if len(res.Achados) > 0 {
		return contrato.SaidaNegativa
	}
	return contrato.SaidaOK
}
