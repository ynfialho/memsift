// Package cli faz o parse das flags globais do curador e despacha cada
// subcomando (CONTRATOS §6) para a sua função cmdX, uma por arquivo.
package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/ynfialho/memsift/internal/ambiente"
	"github.com/ynfialho/memsift/internal/contrato"
)

type comando func(amb ambiente.Ambiente, args []string, stdin io.Reader, stdout io.Writer) int

// subcomandos registra todos os subcomandos da CONTRATOS §6.
var subcomandos = map[string]comando{
	"versao":        cmdVersao,
	"hook":          cmdHook,
	"pendentes":     cmdPendentes,
	"memorias":      cmdMemorias,
	"inventario":    cmdInventario,
	"segredos":      cmdSegredos,
	"aplicar":       cmdAplicar,
	"marcar-curado": cmdMarcarCurado,
	"fila":          cmdFila,
	"escopos":       cmdEscopos,
	"desfazer":      cmdDesfazer,
	"avistamentos":  cmdAvistamentos,
}

// Rodar é o ponto de entrada do binário: separa --data e --cwd, monta o
// Ambiente com montar (em produção, ambiente.DoProcesso) e chama Executar.
func Rodar(args []string, stdin io.Reader, stdout io.Writer, montar func(dataFlag, cwdFlag string) (ambiente.Ambiente, error)) int {
	data, cwd, resto, err := SepararGlobais(args)
	if err != nil {
		return falhaDeUso(args, stdout, err)
	}
	amb, err := montar(data, cwd)
	if err != nil {
		switch {
		case ehHook(resto):
			return contrato.SaidaOK // hooks sempre saem com 0 e nunca escrevem erro
		case len(resto) > 0 && resto[0] == "versao":
			return cmdVersao(ambiente.Ambiente{}, resto[1:], stdin, stdout) // não precisa do ambiente
		}
		return escreverErro(stdout, err.Error(), contrato.SaidaErroEstado)
	}
	return Executar(amb, resto, stdin, stdout)
}

// Executar roda o subcomando em args. --data e --cwd podem vir antes ou depois
// do subcomando e, se vierem, substituem amb.DataDir e amb.Cwd (caminhos
// relativos são resolvidos a partir de amb.Cwd).
func Executar(amb ambiente.Ambiente, args []string, stdin io.Reader, stdout io.Writer) int {
	data, cwd, resto, err := SepararGlobais(args)
	if err != nil {
		return falhaDeUso(args, stdout, err)
	}
	base := amb.Cwd
	if data != "" {
		amb.DataDir = absoluto(base, data)
	}
	if cwd != "" {
		amb.Cwd = absoluto(base, cwd)
	}

	if len(resto) == 0 {
		return escreverErro(stdout, "subcomando ausente", contrato.SaidaInvalida)
	}
	nome, argsCmd := resto[0], resto[1:]
	cmd, ok := subcomandos[nome]
	if !ok {
		return escreverErro(stdout, "subcomando desconhecido: "+nome, contrato.SaidaInvalida)
	}
	if nome == "hook" && amb.CuradorAtivo {
		return contrato.SaidaOK // anti-recursão: não lê nem grava nada
	}
	return cmd(amb, argsCmd, stdin, stdout)
}

// ehHook diz se o subcomando em args (sem flags globais) é "hook".
func ehHook(args []string) bool {
	return len(args) > 0 && args[0] == "hook"
}

// falhaDeUso responde a flags globais malformadas: código 2 com {"erro":...},
// exceto num hook, que sempre sai com 0 sem escrever nada (CONTRATOS §5).
func falhaDeUso(args []string, stdout io.Writer, err error) int {
	for _, a := range args {
		if a == "--" {
			break
		}
		if a == "hook" {
			return contrato.SaidaOK
		}
	}
	return escreverErro(stdout, err.Error(), contrato.SaidaInvalida)
}

// SepararGlobais tira --data e --cwd (nas formas "--data DIR" e "--data=DIR")
// de qualquer posição de args e devolve o resto na ordem original. Depois de
// "--" nada mais é tratado como flag global ("--" e o que vem depois ficam no
// resto, para o subcomando).
func SepararGlobais(args []string) (data, cwd string, resto []string, err error) {
	resto = make([]string, 0, len(args))
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			resto = append(resto, args[i:]...)
			break
		}
		nome, valor, temIgual := strings.Cut(arg, "=")
		if nome != "--data" && nome != "--cwd" {
			resto = append(resto, arg)
			continue
		}
		if !temIgual {
			if i+1 >= len(args) {
				return "", "", nil, fmt.Errorf("flag %s sem valor", nome)
			}
			i++
			valor = args[i]
		}
		if strings.HasPrefix(valor, "--") {
			return "", "", nil, fmt.Errorf("flag %s sem valor (veio %s)", nome, valor)
		}
		if valor == "" {
			return "", "", nil, fmt.Errorf("flag %s com valor vazio", nome)
		}
		if nome == "--data" {
			data = valor
		} else {
			cwd = valor
		}
	}
	return data, cwd, resto, nil
}

func absoluto(base, caminho string) string {
	if filepath.IsAbs(caminho) {
		return filepath.Clean(caminho)
	}
	return filepath.Join(base, caminho)
}

// escreverJSON grava v no w como JSON indentado com 2 espaços.
func escreverJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}

// escreverErro grava {"erro": msg} e devolve codigo.
func escreverErro(w io.Writer, msg string, codigo int) int {
	_ = escreverJSON(w, contrato.SaidaErro{Erro: msg})
	return codigo
}

// naoImplementado é o corpo dos stubs criados pelo T00.
func naoImplementado(w io.Writer) int {
	return escreverErro(w, "não implementado", contrato.SaidaNaoImplementado)
}
