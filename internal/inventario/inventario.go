package inventario

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"

	"go.yaml.in/yaml/v3"

	"github.com/ynfialho/memsift/internal/ambiente"
	"github.com/ynfialho/memsift/internal/contrato"
)

func Montar(amb ambiente.Ambiente, raiz string) (contrato.Inventario, error) {
	inv := contrato.Inventario{
		ClaudeMD: []string{},
		Regras:   []contrato.RegraInventario{},
		Skills:   []contrato.SkillInventario{},
	}
	vistos := map[string]bool{}
	novo := func(caminho string) bool {
		chave := caminhoReal(caminho)
		if vistos[chave] {
			return false
		}
		vistos[chave] = true
		return true
	}
	dirProjeto := filepath.Join(raiz, ".claude")
	projetoEhUsuario := caminhoReal(dirProjeto) == caminhoReal(amb.ConfigDir)

	for _, c := range []string{
		filepath.Join(amb.ConfigDir, "CLAUDE.md"),
		filepath.Join(raiz, "CLAUDE.md"),
		filepath.Join(raiz, ".claude", "CLAUDE.md"),
		filepath.Join(raiz, "CLAUDE.local.md"),
	} {
		ok, err := ehArquivo(c)
		if err != nil {
			return inv, err
		}
		if ok && novo(c) {
			inv.ClaudeMD = append(inv.ClaudeMD, c)
		}
	}

	regrasUsuario, err := entradas(filepath.Join(amb.ConfigDir, "rules"), func(nome string) string {
		if !strings.HasSuffix(nome, ".md") {
			return ""
		}
		return nome
	})
	if err != nil {
		return inv, err
	}
	var regrasProjeto []string
	if !projetoEhUsuario {
		regrasProjeto, err = arquivosMDRecursivos(filepath.Join(dirProjeto, "rules"))
		if err != nil {
			return inv, err
		}
	}
	for _, grupo := range []struct {
		escopo   string
		arquivos []string
	}{{contrato.EscopoUsuario, regrasUsuario}, {contrato.EscopoProjeto, regrasProjeto}} {
		for _, arq := range grupo.arquivos {
			ok, err := ehArquivo(arq)
			if err != nil {
				return inv, err
			}
			if !ok || !novo(arq) {
				continue
			}
			r, err := lerRegra(arq, grupo.escopo)
			if err != nil {
				return inv, err
			}
			inv.Regras = append(inv.Regras, r)
		}
	}

	for _, grupo := range []struct {
		escopo string
		base   string
	}{{contrato.EscopoUsuario, amb.ConfigDir}, {contrato.EscopoProjeto, dirProjeto}} {
		arquivos, err := entradas(filepath.Join(grupo.base, "skills"), func(nome string) string {
			return filepath.Join(nome, "SKILL.md")
		})
		if err != nil {
			return inv, err
		}
		for _, arq := range arquivos {
			ok, err := ehArquivo(arq)
			if err != nil {
				return inv, err
			}
			if !ok || !novo(arq) {
				continue
			}
			s, err := lerSkill(arq, grupo.escopo)
			if err != nil {
				return inv, err
			}
			inv.Skills = append(inv.Skills, s)
		}
	}

	sort.Slice(inv.Regras, func(i, j int) bool { return inv.Regras[i].Arquivo < inv.Regras[j].Arquivo })
	sort.Slice(inv.Skills, func(i, j int) bool { return inv.Skills[i].Arquivo < inv.Skills[j].Arquivo })
	return inv, nil
}

func ausente(err error) bool {
	return errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) || errors.Is(err, syscall.ELOOP)
}

func caminhoReal(caminho string) string {
	if real, err := filepath.EvalSymlinks(caminho); err == nil {
		return real
	}
	return filepath.Clean(caminho)
}

func ehArquivo(caminho string) (bool, error) {
	info, err := os.Stat(caminho)
	if ausente(err) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("verificando %s: %w", caminho, err)
	}
	return info.Mode().IsRegular(), nil
}

func entradas(dir string, escolher func(nome string) string) ([]string, error) {
	lista, err := os.ReadDir(dir)
	if ausente(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("listando %s: %w", dir, err)
	}
	var arquivos []string
	for _, e := range lista {
		if rel := escolher(e.Name()); rel != "" {
			arquivos = append(arquivos, filepath.Join(dir, rel))
		}
	}
	return arquivos, nil
}

func ehDiretorio(dir string, e fs.DirEntry) bool {
	if e.IsDir() {
		return true
	}
	if e.Type()&fs.ModeSymlink == 0 {
		return false
	}
	info, err := os.Stat(filepath.Join(dir, e.Name()))
	return err == nil && info.IsDir()
}

func arquivosMDRecursivos(dir string) ([]string, error) {
	var arquivos []string
	visitados := map[string]bool{}
	var andar func(atual string) error
	andar = func(atual string) error {
		real, err := filepath.EvalSymlinks(atual)
		if ausente(err) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("resolvendo %s: %w", atual, err)
		}
		if visitados[real] {
			return nil
		}
		visitados[real] = true
		lista, err := os.ReadDir(atual)
		if ausente(err) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("listando %s: %w", atual, err)
		}
		for _, e := range lista {
			caminho := filepath.Join(atual, e.Name())
			if ehDiretorio(atual, e) {
				if err := andar(caminho); err != nil {
					return err
				}
				continue
			}
			if strings.HasSuffix(e.Name(), ".md") {
				arquivos = append(arquivos, caminho)
			}
		}
		return nil
	}
	if err := andar(dir); err != nil {
		return nil, err
	}
	return arquivos, nil
}

func lerRegra(arquivo, escopo string) (contrato.RegraInventario, error) {
	meta, corpo, err := lerFrontmatter(arquivo)
	if err != nil {
		return contrato.RegraInventario{}, err
	}
	_, temMemsift := meta["memsift"]
	return contrato.RegraInventario{
		Arquivo:       arquivo,
		Escopo:        escopo,
		Paths:         paths(meta["paths"]),
		Memsift:       temMemsift,
		PrimeiraLinha: primeiraLinha(corpo),
	}, nil
}

func lerSkill(arquivo, escopo string) (contrato.SkillInventario, error) {
	meta, _, err := lerFrontmatter(arquivo)
	if err != nil {
		return contrato.SkillInventario{}, err
	}
	nome := texto(meta["name"])
	if nome == "" {
		nome = filepath.Base(filepath.Dir(arquivo))
	}
	return contrato.SkillInventario{
		Arquivo:   arquivo,
		Escopo:    escopo,
		Nome:      nome,
		Descricao: texto(meta["description"]),
	}, nil
}

func lerFrontmatter(arquivo string) (map[string]any, string, error) {
	dados, err := os.ReadFile(arquivo)
	if err != nil {
		return nil, "", fmt.Errorf("lendo %s: %w", arquivo, err)
	}
	meta, corpo := separarFrontmatter(string(dados))
	return meta, corpo, nil
}

func separarFrontmatter(conteudo string) (map[string]any, string) {
	conteudo = strings.TrimPrefix(conteudo, "\xef\xbb\xbf")
	linhas := strings.SplitAfter(conteudo, "\n")
	if len(linhas) == 0 || strings.TrimRight(linhas[0], " \t\r\n") != "---" {
		return map[string]any{}, conteudo
	}
	for i := 1; i < len(linhas); i++ {
		if strings.TrimRight(linhas[i], " \t\r\n") != "---" {
			continue
		}
		yamlTexto := strings.Join(linhas[1:i], "")
		corpo := strings.Join(linhas[i+1:], "")
		var meta map[string]any
		if err := yaml.Unmarshal([]byte(yamlTexto), &meta); err != nil || meta == nil {
			meta = map[string]any{}
		}
		return meta, corpo
	}
	return map[string]any{}, conteudo
}

func paths(v any) []string {
	saida := []string{}
	adicionar := func(s string) {
		if s = strings.TrimSpace(s); s != "" {
			saida = append(saida, s)
		}
	}
	switch p := v.(type) {
	case string:
		for _, parte := range separarVirgulas(p) {
			adicionar(parte)
		}
	case []any:
		for _, item := range p {
			if s, ok := item.(string); ok {
				adicionar(s)
			}
		}
	}
	return saida
}

func separarVirgulas(s string) []string {
	var partes []string
	profundidade, inicio := 0, 0
	for i, r := range s {
		switch {
		case r == '{':
			profundidade++
		case r == '}' && profundidade > 0:
			profundidade--
		case r == ',' && profundidade == 0:
			partes = append(partes, s[inicio:i])
			inicio = i + 1
		}
	}
	return append(partes, s[inicio:])
}

func texto(v any) string {
	s, _ := v.(string)
	return strings.TrimSpace(s)
}

func primeiraLinha(corpo string) string {
	for _, l := range strings.Split(corpo, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			return l
		}
	}
	return ""
}
