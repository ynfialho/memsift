package estado

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ynfialho/memsift/internal/ambiente/ambienteteste"
)

func TestRegistrarErro(t *testing.T) {
	amb := ambienteteste.Novo(t)
	amb.DataDir = filepath.Join(amb.DataDir, "novo")
	RegistrarErro(amb, "hook session-end", errors.New("falhou\nem duas linhas"))
	RegistrarErro(amb, "hook session-start", errors.New("outra"))

	dados, err := os.ReadFile(filepath.Join(amb.DataDir, ArquivoErros))
	if err != nil {
		t.Fatal(err)
	}
	quer := "2026-12-04T20:00:00Z hook session-end: falhou em duas linhas\n" +
		"2026-12-04T20:00:00Z hook session-start: outra\n"
	if string(dados) != quer {
		t.Errorf("erros.log = %q, quero %q", dados, quer)
	}
}

func TestRegistrarErroNil(t *testing.T) {
	amb := ambienteteste.Novo(t)
	amb.DataDir = filepath.Join(amb.DataDir, "novo")
	RegistrarErro(amb, "nada", nil)
	if _, err := os.Stat(amb.DataDir); !os.IsNotExist(err) {
		t.Errorf("erro nil não deveria tocar o disco: %v", err)
	}
}

func TestRegistrarErroNuncaFalha(t *testing.T) {
	semData := ambienteteste.Novo(t)
	semData.DataDir = ""
	RegistrarErro(semData, "x", errors.New("e"))

	semRelogio := ambienteteste.Novo(t)
	semRelogio.Agora = nil
	RegistrarErro(semRelogio, "x", errors.New("e"))

	pasta := ambienteteste.Novo(t)
	if err := os.Mkdir(filepath.Join(pasta.DataDir, ArquivoErros), 0o700); err != nil {
		t.Fatal(err)
	}
	RegistrarErro(pasta, "x", errors.New("e"))

	arquivo := ambienteteste.Novo(t)
	bloqueio := filepath.Join(arquivo.DataDir, "arquivo")
	if err := os.WriteFile(bloqueio, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	arquivo.DataDir = filepath.Join(bloqueio, "dados")
	RegistrarErro(arquivo, "x", errors.New("e"))
}

func TestRegistrarErroTrunca(t *testing.T) {
	const umMB, manter = 1 << 20, 256 << 10
	casos := []struct {
		nome    string
		tamanho int
		trunca  bool
	}{
		{"no limite não trunca", umMB, false},
		{"acima do limite trunca", umMB + 1, true},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			amb := ambienteteste.Novo(t)
			caminho := filepath.Join(amb.DataDir, ArquivoErros)
			linha := "2026-01-01T00:00:00Z velho: " + strings.Repeat("x", 70) + "\n"
			antigo := []byte("PRIMEIRA\n")
			for len(antigo) < c.tamanho {
				antigo = append(antigo, linha...)
			}
			antigo = antigo[:c.tamanho]
			if err := os.WriteFile(caminho, antigo, 0o600); err != nil {
				t.Fatal(err)
			}

			RegistrarErro(amb, "novo", errors.New("e"))

			dados, err := os.ReadFile(caminho)
			if err != nil {
				t.Fatal(err)
			}
			nova := "2026-12-04T20:00:00Z novo: e\n"
			if !strings.HasSuffix(string(dados), nova) {
				t.Errorf("não termina com a linha nova: %q", dados[len(dados)-80:])
			}
			if !c.trunca {
				if !bytes.Equal(dados, append(antigo, nova...)) {
					t.Error("não deveria truncar")
				}
				return
			}
			if len(dados) > manter+len(nova) {
				t.Errorf("tamanho = %d, quero <= %d", len(dados), manter+len(nova))
			}
			if len(dados) < manter-len(linha) {
				t.Errorf("tamanho = %d, cortou demais", len(dados))
			}
			if bytes.HasPrefix(dados, []byte("PRIMEIRA")) {
				t.Error("início antigo deveria ter saído")
			}
			if !bytes.HasPrefix(dados, []byte("2026-01-01T00:00:00Z velho: ")) {
				t.Errorf("deveria começar numa linha inteira: %q", dados[:40])
			}
		})
	}
}

func TestCaudaErros(t *testing.T) {
	linha := strings.Repeat("x", 99) + "\n"
	grande := []byte(strings.Repeat(linha, (manterErros/len(linha))+50))
	casos := []struct {
		nome  string
		dados []byte
		ok    bool
	}{
		{"vazio", nil, false},
		{"menor que o que se mantém", []byte("a\nb\n"), false},
		{"exatamente o que se mantém", []byte(strings.Repeat("y", manterErros)), false},
		{"maior", grande, true},
	}
	semQuebra := []byte(strings.Repeat("z", manterErros+10))
	if cauda, ok := caudaErros(semQuebra); !ok || len(cauda) != manterErros {
		t.Errorf("sem quebra de linha na cauda: ok=%v, %d bytes; quero os últimos %d bytes", ok, len(cauda), manterErros)
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			cauda, ok := caudaErros(c.dados)
			if ok != c.ok {
				t.Fatalf("ok = %v", ok)
			}
			if !ok {
				return
			}
			if len(cauda) > manterErros || len(cauda) == 0 || !strings.HasPrefix(string(cauda), "x") || !strings.HasSuffix(string(c.dados), string(cauda)) {
				t.Errorf("cauda com %d bytes começando em %q", len(cauda), cauda[:min(10, len(cauda))])
			}
			if len(cauda)%len(linha) != 0 {
				t.Errorf("cauda não começa numa linha inteira: %d bytes", len(cauda))
			}
		})
	}
}
