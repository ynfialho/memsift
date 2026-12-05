package estado

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/ynfialho/memsift/internal/ambiente"
)

var ErrTravado = errors.New("estado travado por outro processo")

const (
	EsperaHook    = 500 * time.Millisecond
	EsperaComando = 5 * time.Second

	intervaloTrava = 20 * time.Millisecond
)

type conteudoTrava struct {
	Pid int    `json:"pid"`
	Em  string `json:"em"`
}

func Travar(amb ambiente.Ambiente, espera time.Duration) (destravar func(), err error) {
	caminho, err := prepararEstado(amb, ArquivoTrava)
	if err != nil {
		return nil, err
	}
	f, err := os.OpenFile(caminho, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("abrindo %s: %w", caminho, err)
	}

	prazo := time.NewTimer(espera)
	defer prazo.Stop()
	for {
		pegou, err := travarArquivo(f)
		if err != nil {
			_ = f.Close()
			return nil, fmt.Errorf("travando %s: %w", caminho, err)
		}
		if pegou {
			anotarDono(amb, f)
			var uma sync.Once
			return func() {
				uma.Do(func() {
					_ = soltarArquivo(f)
					_ = f.Close()
				})
			}, nil
		}
		select {
		case <-prazo.C:
			_ = f.Close()
			return nil, fmt.Errorf("%w: %s", ErrTravado, caminho)
		case <-time.After(intervaloTrava):
		}
	}
}

func anotarDono(amb ambiente.Ambiente, f *os.File) {
	conteudo, err := json.Marshal(conteudoTrava{
		Pid: os.Getpid(),
		Em:  amb.Agora().UTC().Format(time.RFC3339),
	})
	if err != nil {
		return
	}
	if f.Truncate(0) == nil {
		_, _ = f.WriteAt(conteudo, 0)
	}
}
