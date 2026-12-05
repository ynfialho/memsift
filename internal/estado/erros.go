package estado

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ynfialho/memsift/internal/ambiente"
)

const (
	limiteErros  = 1 << 20
	manterErros  = 256 << 10
	permArquivos = 0o600
)

func RegistrarErro(amb ambiente.Ambiente, origem string, err error) {
	defer func() { _ = recover() }()
	if err == nil {
		return
	}
	caminho, errCaminho := prepararEstado(amb, ArquivoErros)
	if errCaminho != nil {
		return
	}
	podarErros(caminho)

	msg := strings.Join(strings.Fields(err.Error()), " ")
	linha := amb.Agora().UTC().Format(time.RFC3339) + " " + origem + ": " + msg + "\n"
	f, errAbrir := os.OpenFile(caminho, os.O_APPEND|os.O_CREATE|os.O_WRONLY, permArquivos)
	if errAbrir != nil {
		return
	}
	_, _ = io.WriteString(f, linha)
	_ = f.Close()
}

func podarErros(caminho string) {
	info, err := os.Stat(caminho)
	if err != nil || info.Size() <= limiteErros {
		return
	}
	dados, err := os.ReadFile(caminho)
	if err != nil {
		return
	}
	cauda, ok := caudaErros(dados)
	if !ok {
		return
	}
	tmp, err := os.CreateTemp(filepath.Dir(caminho), "."+ArquivoErros+".*.tmp")
	if err != nil {
		return
	}
	_, errEscrita := tmp.Write(cauda)
	errFechar := tmp.Close()
	if errEscrita != nil || errFechar != nil || os.Rename(tmp.Name(), caminho) != nil {
		_ = os.Remove(tmp.Name())
	}
}

func caudaErros(dados []byte) ([]byte, bool) {
	if len(dados) <= manterErros {
		return nil, false
	}
	cauda := dados[len(dados)-manterErros:]
	if i := bytes.IndexByte(cauda, '\n'); i >= 0 {
		cauda = cauda[i+1:]
	}
	return cauda, true
}
