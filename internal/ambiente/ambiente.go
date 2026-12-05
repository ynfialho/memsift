// Package ambiente concentra tudo que o curador lê do processo: variáveis de
// ambiente, diretório home, diretório atual e relógio. Nenhum outro pacote de
// internal/ lê essas coisas diretamente; todos recebem um Ambiente.
package ambiente

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Ambiente é o contexto injetado em todos os comandos (CONTRATOS §2).
//
// Cwd nos hooks: Ambiente não guarda se Cwd veio de --cwd. Regra decidida pelo
// coordenador: no hook, o campo "cwd" do stdin, se vier preenchido, sempre
// substitui Cwd (os hooks de hooks.json nunca passam --cwd).
type Ambiente struct {
	Home         string           // os.UserHomeDir()
	ConfigDir    string           // $CLAUDE_CONFIG_DIR, senão Home/.claude
	DataDir      string           // flag --data, senão $CLAUDE_PLUGIN_DATA; vazio = indisponível
	Cwd          string           // flag --cwd, senão campo "cwd" do stdin do hook, senão os.Getwd()
	NomeProjeto  string           // $CLAUDE_CODE_PROJECT_DIR_NAME (pode ser vazio)
	CuradorAtivo bool             // $CURADOR_ATIVO == "1"
	Agora        func() time.Time // time.Now em produção; fixo nos testes
}

// ErrSemDataDir é devolvido por qualquer operação que precisa de estado quando DataDir == "".
var ErrSemDataDir = errors.New("diretório de estado indisponível: passe --data ou defina CLAUDE_PLUGIN_DATA")

// DoProcesso monta o Ambiente a partir do processo atual. É a única função do
// projeto que lê variáveis de ambiente, home, diretório atual e relógio.
// dataFlag e cwdFlag são os valores de --data e --cwd ("" quando ausentes);
// caminhos relativos são resolvidos a partir do diretório atual do processo.
func DoProcesso(dataFlag, cwdFlag string) (Ambiente, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return Ambiente{}, fmt.Errorf("descobrindo o diretório home: %w", err)
	}

	configDir := os.Getenv("CLAUDE_CONFIG_DIR")
	if configDir == "" {
		configDir = filepath.Join(home, ".claude")
	}
	if configDir, err = filepath.Abs(configDir); err != nil {
		return Ambiente{}, fmt.Errorf("resolvendo CLAUDE_CONFIG_DIR: %w", err)
	}

	dataDir := dataFlag
	if dataDir == "" {
		dataDir = os.Getenv("CLAUDE_PLUGIN_DATA")
	}
	if dataDir != "" {
		if dataDir, err = filepath.Abs(dataDir); err != nil {
			return Ambiente{}, fmt.Errorf("resolvendo --data: %w", err)
		}
	}

	cwd := cwdFlag
	if cwd == "" {
		if cwd, err = os.Getwd(); err != nil {
			return Ambiente{}, fmt.Errorf("descobrindo o diretório atual: %w", err)
		}
	}
	if cwd, err = filepath.Abs(cwd); err != nil {
		return Ambiente{}, fmt.Errorf("resolvendo --cwd: %w", err)
	}

	return Ambiente{
		Home:         home,
		ConfigDir:    configDir,
		DataDir:      dataDir,
		Cwd:          cwd,
		NomeProjeto:  os.Getenv("CLAUDE_CODE_PROJECT_DIR_NAME"),
		CuradorAtivo: os.Getenv("CURADOR_ATIVO") == "1",
		Agora:        func() time.Time { return time.Now().UTC() },
	}, nil
}
