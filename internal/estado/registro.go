package estado

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"

	"github.com/ynfialho/memsift/internal/ambiente"
	"github.com/ynfialho/memsift/internal/contrato"
)

func AcrescentarRegistro(amb ambiente.Ambiente, linha contrato.LinhaRegistro) error {
	return comTrava(amb, func() error { return AcrescentarRegistroSemTrava(amb, linha) })
}

func AcrescentarRegistroSemTrava(amb ambiente.Ambiente, linha contrato.LinhaRegistro) error {
	caminho, err := prepararEstado(amb, ArquivoRegistro)
	if err != nil {
		return err
	}
	dados, err := json.Marshal(linha)
	if err != nil {
		return fmt.Errorf("codificando linha de %s: %w", caminho, err)
	}
	f, err := os.OpenFile(caminho, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("abrindo %s: %w", caminho, err)
	}
	_, errEscrita := f.Write(append(dados, '\n'))
	errFechar := f.Close()
	if err := errors.Join(errEscrita, errFechar); err != nil {
		return fmt.Errorf("gravando %s: %w", caminho, err)
	}
	return nil
}

func LerRegistro(amb ambiente.Ambiente) ([]contrato.LinhaRegistro, error) {
	caminho, err := caminhoEstado(amb, ArquivoRegistro)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(caminho)
	if errors.Is(err, fs.ErrNotExist) {
		return []contrato.LinhaRegistro{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("lendo %s: %w", caminho, err)
	}
	defer f.Close()

	linhas := []contrato.LinhaRegistro{}
	leitor := bufio.NewReader(f)
	for numero := 1; ; numero++ {
		bruta, errLeitura := leitor.ReadBytes('\n')
		if errLeitura != nil && !errors.Is(errLeitura, io.EOF) {
			return nil, fmt.Errorf("lendo %s: %w", caminho, errLeitura)
		}
		if texto := bytes.TrimSpace(bruta); len(texto) > 0 {
			var linha contrato.LinhaRegistro
			if err := json.Unmarshal(texto, &linha); err != nil {
				return nil, fmt.Errorf("lendo %s linha %d: %w", caminho, numero, err)
			}
			linhas = append(linhas, linha)
		}
		if errLeitura != nil {
			return linhas, nil
		}
	}
}

func NovoID(amb ambiente.Ambiente) string {
	var b [2]byte
	_, _ = rand.Read(b[:])
	return amb.Agora().UTC().Format("20060102T150405Z") + "-" + hex.EncodeToString(b[:])
}
