package contrato

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"
)

const pastaAutoMemory = "../../testdata/autoMemory"

// frontmatter separa o YAML entre as linhas "---" do início do arquivo.
func frontmatter(t *testing.T, arquivo string) (string, bool) {
	t.Helper()
	dados, err := os.ReadFile(arquivo)
	if err != nil {
		t.Fatalf("lendo %s: %v", arquivo, err)
	}
	texto := strings.ReplaceAll(string(dados), "\r\n", "\n")
	resto, ok := strings.CutPrefix(texto, "---\n")
	if !ok {
		return "", false
	}
	yamlTexto, _, ok := strings.Cut(resto, "\n---\n")
	return yamlTexto, ok
}

// TestFixturesAutoMemory confere que as fixtures de testdata/autoMemory têm o
// formato que as tarefas esperam encontrar nelas.
func TestFixturesAutoMemory(t *testing.T) {
	type campos struct {
		Name     string `yaml:"name"`
		Type     string `yaml:"type"`
		Modified string `yaml:"modified"`
		Metadata struct {
			Type     string `yaml:"type"`
			Modified string `yaml:"modified"`
		} `yaml:"metadata"`
	}
	casos := []struct {
		arquivo   string
		formatoA  bool
		tipo      string
		semFM     bool
		yamlRuim  bool
		temIndice bool
	}{
		{arquivo: "formatoA/memory/sqlc-generate.md", formatoA: true, tipo: "feedback"},
		{arquivo: "formatoA/memory/testes-integracao.md", formatoA: true, tipo: "project"},
		{arquivo: "formatoA/memory/perfil-usuario.md", formatoA: true, tipo: "user"},
		{arquivo: "formatoB/memory/deploy-staging.md", tipo: "project"},
		{arquivo: "formatoB/memory/revisao-pr.md", tipo: "feedback"},
		{arquivo: "quebrado/memory/sem-frontmatter.md", semFM: true},
		{arquivo: "quebrado/memory/yaml-invalido.md", yamlRuim: true},
	}
	for _, c := range casos {
		t.Run(c.arquivo, func(t *testing.T) {
			fm, ok := frontmatter(t, filepath.Join(pastaAutoMemory, c.arquivo))
			if c.semFM {
				if ok {
					t.Fatal("esperava arquivo sem frontmatter")
				}
				return
			}
			if !ok {
				t.Fatal("frontmatter não encontrado")
			}
			var v campos
			err := yaml.Unmarshal([]byte(fm), &v)
			if c.yamlRuim {
				if err == nil {
					t.Fatal("esperava YAML inválido")
				}
				return
			}
			if err != nil {
				t.Fatalf("YAML: %v", err)
			}
			tipo, mod := v.Type, v.Modified
			outroTipo, outroMod := v.Metadata.Type, v.Metadata.Modified
			if c.formatoA {
				tipo, mod, outroTipo, outroMod = outroTipo, outroMod, tipo, mod
			}
			if tipo != c.tipo || mod == "" || outroTipo != "" || outroMod != "" || v.Name == "" {
				t.Errorf("campos inesperados para o formato: %+v", v)
			}
		})
	}

	t.Run("quebrado tem .txt e oculto", func(t *testing.T) {
		for _, nome := range []string{"notas.txt", ".rascunho.md"} {
			if _, err := os.Stat(filepath.Join(pastaAutoMemory, "quebrado/memory", nome)); err != nil {
				t.Error(err)
			}
		}
	})

	t.Run("índices", func(t *testing.T) {
		for arquivo, linhas := range map[string]int{
			"formatoA/memory/MEMORY.md":     3,
			"formatoB/memory/MEMORY.md":     2,
			"indiceGrande/memory/MEMORY.md": 210,
		} {
			dados, err := os.ReadFile(filepath.Join(pastaAutoMemory, arquivo))
			if err != nil {
				t.Fatal(err)
			}
			got := strings.Split(strings.TrimRight(strings.ReplaceAll(string(dados), "\r\n", "\n"), "\n"), "\n")
			if len(got) != linhas {
				t.Errorf("%s: %d linhas, quero %d", arquivo, len(got), linhas)
			}
			for _, l := range got {
				if !strings.HasPrefix(l, "- [") || !strings.Contains(l, ".md) — ") {
					t.Errorf("%s: linha fora do formato: %q", arquivo, l)
				}
			}
		}
	})
}
