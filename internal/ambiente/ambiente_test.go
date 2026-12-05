package ambiente

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func definirHome(t *testing.T, home string) {
	t.Helper()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("home", home) // plan9
}

func TestDoProcesso(t *testing.T) {
	home := t.TempDir()
	outro := t.TempDir()
	atual, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}

	casos := []struct {
		nome             string
		env              map[string]string
		dataFlag         string
		cwdFlag          string
		querConfig       string
		querData         string
		querCwd          string
		querNome         string
		querCuradorAtivo bool
	}{
		{
			nome:       "sem nada definido",
			querConfig: filepath.Join(home, ".claude"),
			querCwd:    atual,
		},
		{
			nome: "variáveis de ambiente",
			env: map[string]string{
				"CLAUDE_CONFIG_DIR":            filepath.Join(outro, "cfg"),
				"CLAUDE_PLUGIN_DATA":           filepath.Join(outro, "dados"),
				"CLAUDE_CODE_PROJECT_DIR_NAME": "-Users-ana-proj",
				"CURADOR_ATIVO":                "1",
			},
			querConfig:       filepath.Join(outro, "cfg"),
			querData:         filepath.Join(outro, "dados"),
			querCwd:          atual,
			querNome:         "-Users-ana-proj",
			querCuradorAtivo: true,
		},
		{
			nome:       "flags vencem as variáveis",
			env:        map[string]string{"CLAUDE_PLUGIN_DATA": filepath.Join(outro, "dados")},
			dataFlag:   filepath.Join(outro, "flag"),
			cwdFlag:    outro,
			querConfig: filepath.Join(home, ".claude"),
			querData:   filepath.Join(outro, "flag"),
			querCwd:    outro,
		},
		{
			nome:       "flags relativas viram absolutas",
			dataFlag:   "dados",
			cwdFlag:    "sub",
			querConfig: filepath.Join(home, ".claude"),
			querData:   filepath.Join(atual, "dados"),
			querCwd:    filepath.Join(atual, "sub"),
		},
		{
			nome:       "CLAUDE_CONFIG_DIR relativo vira absoluto",
			env:        map[string]string{"CLAUDE_CONFIG_DIR": "cfg"},
			querConfig: filepath.Join(atual, "cfg"),
			querCwd:    atual,
		},
		{
			nome:       "CURADOR_ATIVO diferente de 1",
			env:        map[string]string{"CURADOR_ATIVO": "true"},
			querConfig: filepath.Join(home, ".claude"),
			querCwd:    atual,
		},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			definirHome(t, home)
			for _, k := range []string{"CLAUDE_CONFIG_DIR", "CLAUDE_PLUGIN_DATA", "CLAUDE_CODE_PROJECT_DIR_NAME", "CURADOR_ATIVO"} {
				t.Setenv(k, c.env[k])
			}
			amb, err := DoProcesso(c.dataFlag, c.cwdFlag)
			if err != nil {
				t.Fatalf("DoProcesso: %v", err)
			}
			if amb.Home != home {
				t.Errorf("Home = %q, quero %q", amb.Home, home)
			}
			if amb.ConfigDir != c.querConfig {
				t.Errorf("ConfigDir = %q, quero %q", amb.ConfigDir, c.querConfig)
			}
			if amb.DataDir != c.querData {
				t.Errorf("DataDir = %q, quero %q", amb.DataDir, c.querData)
			}
			if amb.Cwd != c.querCwd {
				t.Errorf("Cwd = %q, quero %q", amb.Cwd, c.querCwd)
			}
			if amb.NomeProjeto != c.querNome {
				t.Errorf("NomeProjeto = %q, quero %q", amb.NomeProjeto, c.querNome)
			}
			if amb.CuradorAtivo != c.querCuradorAtivo {
				t.Errorf("CuradorAtivo = %v, quero %v", amb.CuradorAtivo, c.querCuradorAtivo)
			}
			agora := amb.Agora()
			if agora.Location() != time.UTC || time.Since(agora).Abs() > time.Minute {
				t.Errorf("Agora() = %v, quero o horário atual em UTC", agora)
			}
		})
	}
}

func TestDoProcessoSemHome(t *testing.T) {
	definirHome(t, "")
	if _, err := DoProcesso("", ""); err == nil {
		t.Fatal("esperava erro sem diretório home")
	}
}
