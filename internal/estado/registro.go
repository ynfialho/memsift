package estado

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"sync"
	"time"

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
	f, err := os.OpenFile(caminho, os.O_APPEND|os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return fmt.Errorf("abrindo %s: %w", caminho, err)
	}
	inicio, err := terminaSemQuebra(f)
	if err != nil {
		_ = f.Close()
		return fmt.Errorf("lendo %s: %w", caminho, err)
	}
	if inicio {
		dados = append([]byte{'\n'}, dados...)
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
		texto := bytes.TrimSpace(bruta)
		if len(texto) > 0 && !json.Valid(texto) {
			RegistrarErro(amb, "lendo "+ArquivoRegistro, fmt.Errorf("linha %d não é JSON e foi ignorada", numero))
		}
		if len(texto) > 0 && json.Valid(texto) {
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

var ids struct {
	sync.Mutex
	usados map[string]map[uint16]bool
}

func NovoID(amb ambiente.Ambiente) string {
	ids.Lock()
	defer ids.Unlock()
	if ids.usados == nil {
		ids.usados = map[string]map[uint16]bool{}
	}
	quando := amb.Agora().UTC().Truncate(time.Second)
	segundo := quando.Format(formatoID)
	for len(ids.usados[segundo]) == 1<<16 {
		quando = quando.Add(time.Second)
		segundo = quando.Format(formatoID)
	}
	usados := ids.usados[segundo]
	if usados == nil {
		esquecerSegundosAntigos()
		usados = map[uint16]bool{}
		ids.usados[segundo] = usados
	}
	var b [2]byte
	_, _ = rand.Read(b[:])
	n := binary.BigEndian.Uint16(b[:])
	for usados[n] {
		n++
	}
	usados[n] = true
	return fmt.Sprintf("%s-%04x", segundo, n)
}

const (
	formatoID         = "20060102T150405Z"
	segundosLembrados = 120
)

func esquecerSegundosAntigos() {
	for len(ids.usados) >= segundosLembrados {
		maisAntigo := ""
		for s := range ids.usados {
			if maisAntigo == "" || s < maisAntigo {
				maisAntigo = s
			}
		}
		delete(ids.usados, maisAntigo)
	}
}

func terminaSemQuebra(f *os.File) (bool, error) {
	info, err := f.Stat()
	if err != nil || info.Size() == 0 {
		return false, err
	}
	var ultimo [1]byte
	if _, err := f.ReadAt(ultimo[:], info.Size()-1); err != nil {
		return false, err
	}
	return ultimo[0] != '\n', nil
}
