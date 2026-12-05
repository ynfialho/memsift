package estado

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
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
	validadeTrava  = 30 * time.Second
)

type conteudoTrava struct {
	Pid   int    `json:"pid"`
	Em    string `json:"em"`
	Token string `json:"token"`
}

func Travar(amb ambiente.Ambiente, espera time.Duration) (destravar func(), err error) {
	caminho, err := prepararEstado(amb, ArquivoTrava)
	if err != nil {
		return nil, err
	}
	var token [8]byte
	_, _ = rand.Read(token[:])
	conteudo, err := json.Marshal(conteudoTrava{
		Pid:   os.Getpid(),
		Em:    amb.Agora().UTC().Format(time.RFC3339),
		Token: hex.EncodeToString(token[:]),
	})
	if err != nil {
		return nil, fmt.Errorf("codificando %s: %w", caminho, err)
	}

	prazo := time.NewTimer(espera)
	defer prazo.Stop()
	var ultimoErro error
	for {
		criou, err := criarTrava(caminho, conteudo)
		if criou {
			var uma sync.Once
			return func() {
				uma.Do(func() { removerSeIgual(caminho, conteudo) })
			}, nil
		}
		if err != nil && !errors.Is(err, fs.ErrPermission) {
			return nil, err
		}
		ultimoErro = err
		if err == nil && retomarExpirada(amb, caminho) {
			continue
		}
		select {
		case <-prazo.C:
			if ultimoErro != nil {
				return nil, ultimoErro
			}
			return nil, fmt.Errorf("%w: %s", ErrTravado, caminho)
		case <-time.After(intervaloTrava):
		}
	}
}

func criarTrava(caminho string, conteudo []byte) (bool, error) {
	f, err := os.OpenFile(caminho, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if errors.Is(err, fs.ErrExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("criando %s: %w", caminho, err)
	}
	_, errEscrita := f.Write(conteudo)
	errFechar := f.Close()
	if err := errors.Join(errEscrita, errFechar); err != nil {
		_ = os.Remove(caminho)
		return false, fmt.Errorf("gravando %s: %w", caminho, err)
	}
	return true, nil
}

func retomarExpirada(amb ambiente.Ambiente, caminho string) bool {
	if !expirada(amb, caminho) {
		return false
	}
	guarda := caminho + ".retomada"
	f, err := os.OpenFile(guarda, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		if expirada(amb, guarda) {
			_ = os.Remove(guarda)
		}
		return false
	}
	_ = f.Close()
	defer os.Remove(guarda)
	return afastarSeExpirada(amb, caminho)
}

func afastarSeExpirada(amb ambiente.Ambiente, caminho string) bool {
	var sufixo [8]byte
	_, _ = rand.Read(sufixo[:])
	afastada := caminho + "." + hex.EncodeToString(sufixo[:]) + ".velha"
	if err := os.Rename(caminho, afastada); err != nil {
		return errors.Is(err, fs.ErrNotExist)
	}
	if !expirada(amb, afastada) {
		_ = os.Link(afastada, caminho)
	}
	_ = os.Remove(afastada)
	return true
}

func expirada(amb ambiente.Ambiente, caminho string) bool {
	info, err := os.Stat(caminho)
	return err == nil && amb.Agora().Sub(info.ModTime()) > validadeTrava
}

func removerSeIgual(caminho string, conteudo []byte) {
	atual, err := os.ReadFile(caminho)
	if err != nil || !bytes.Equal(atual, conteudo) {
		return
	}
	_ = os.Remove(caminho)
}
