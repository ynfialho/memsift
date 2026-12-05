package memoria

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.yaml.in/yaml/v3"

	"github.com/ynfialho/memsift/internal/ambiente"
	"github.com/ynfialho/memsift/internal/contrato"
)

const nomeIndice = "MEMORY.md"

func Ler(arquivo string) (contrato.Memoria, error) {
	info, err := os.Stat(arquivo)
	if err != nil {
		return contrato.Memoria{}, erroCom("lendo", arquivo, err)
	}
	dados, err := os.ReadFile(arquivo)
	if err != nil {
		return contrato.Memoria{}, erroCom("lendo", arquivo, err)
	}
	return interpretar(arquivo, dados, info.ModTime()), nil
}

func interpretar(arquivo string, dados []byte, mtime time.Time) contrato.Memoria {
	nome := filepath.Base(arquivo)
	m := contrato.Memoria{
		Arquivo:         arquivo,
		NomeArquivo:     nome,
		Titulo:          strings.TrimSuffix(nome, ".md"),
		Modificado:      mtime.UTC(),
		FonteModificado: contrato.FonteMtime,
		Avisos:          []string{},
	}

	bruto, fim, ok := separarFrontmatter(dados)
	if !ok {
		m.Corpo = string(dados)
		m.Avisos = append(m.Avisos, "sem frontmatter; usando a data de modificação do arquivo")
		return m
	}

	var campos map[string]any
	if err := yaml.Unmarshal(bruto, &campos); err != nil {
		m.Corpo = string(dados)
		m.Avisos = append(m.Avisos, fmt.Sprintf("frontmatter YAML inválido (%v); usando a data de modificação do arquivo", err))
		return m
	}
	m.Corpo = string(dados[fim+len(separador(dados[fim:])):])

	meta, _ := campos["metadata"].(map[string]any)
	if s, ok := texto(campos["name"]); ok {
		m.Titulo = s
	}
	if s, ok := texto(campos["description"]); ok {
		m.Descricao = s
	}
	if s, ok := texto(meta["type"]); ok {
		m.Tipo = s
	} else if s, ok := texto(campos["type"]); ok {
		m.Tipo = s
	}

	fontes := []struct {
		valor any
		nome  string
	}{
		{meta["modified"], contrato.FonteMetadataModified},
		{campos["modified"], contrato.FonteModified},
	}
	for _, f := range fontes {
		if f.valor == nil {
			continue
		}
		quando, ok := data(f.valor)
		if !ok {
			m.Avisos = append(m.Avisos, fmt.Sprintf("%s ilegível (%v); ignorado", f.nome, f.valor))
			continue
		}
		m.Modificado = quando.UTC()
		m.FonteModificado = f.nome
		break
	}
	return m
}

func separarFrontmatter(dados []byte) (frontmatter []byte, fim int, ok bool) {
	linha, prox := proximaLinha(dados, 0)
	if !ehDelimitador(linha) {
		return nil, 0, false
	}
	inicio := prox
	for pos := prox; pos < len(dados); {
		linha, prox = proximaLinha(dados, pos)
		if ehDelimitador(linha) {
			return dados[inicio:pos], prox, true
		}
		pos = prox
	}
	return nil, 0, false
}

func separador(resto []byte) []byte {
	return resto[:len(resto)-len(bytes.TrimLeft(resto, "\r\n"))]
}

func proximaLinha(dados []byte, pos int) (linha []byte, prox int) {
	i := bytes.IndexByte(dados[pos:], '\n')
	if i < 0 {
		return dados[pos:], len(dados)
	}
	return dados[pos : pos+i], pos + i + 1
}

func ehDelimitador(linha []byte) bool {
	return string(bytes.TrimSuffix(linha, []byte("\r"))) == "---"
}

func texto(v any) (string, bool) {
	switch x := v.(type) {
	case nil:
		return "", false
	case string:
		return x, true
	case map[string]any, []any:
		return "", false
	default:
		return fmt.Sprint(x), true
	}
}

func data(v any) (time.Time, bool) {
	switch x := v.(type) {
	case time.Time:
		return x, true
	case string:
		for _, layout := range []string{time.RFC3339Nano, "2006-01-02T15:04:05.999999999", "2006-01-02 15:04:05.999999999Z07:00", "2006-01-02"} {
			if t, err := time.Parse(layout, strings.TrimSpace(x)); err == nil {
				return t, true
			}
		}
	}
	return time.Time{}, false
}

func ehArquivoDeMemoria(e os.DirEntry) bool {
	nome := e.Name()
	return !e.IsDir() && strings.HasSuffix(nome, ".md") && nome != nomeIndice && !strings.HasPrefix(nome, ".")
}

func Listar(dirMemoria string) ([]contrato.Memoria, error) {
	entradas, err := os.ReadDir(dirMemoria)
	if err != nil {
		return nil, erroCom("listando", dirMemoria, err)
	}
	memorias := []contrato.Memoria{}
	for _, e := range entradas {
		if !ehArquivoDeMemoria(e) {
			continue
		}
		caminho := filepath.Join(dirMemoria, e.Name())
		m, err := Ler(caminho)
		if err != nil {
			m = contrato.Memoria{
				Arquivo:         caminho,
				NomeArquivo:     e.Name(),
				Titulo:          strings.TrimSuffix(e.Name(), ".md"),
				FonteModificado: contrato.FonteMtime,
				Avisos:          []string{err.Error()},
			}
		}
		memorias = append(memorias, m)
	}
	return memorias, nil
}

func ContarModificadasDesde(dirMemoria string, desde *time.Time) (int, error) {
	entradas, err := os.ReadDir(dirMemoria)
	if err != nil {
		return 0, erroCom("listando", dirMemoria, err)
	}
	total := 0
	for _, e := range entradas {
		if !ehArquivoDeMemoria(e) {
			continue
		}
		if desde == nil {
			total++
			continue
		}
		info, err := e.Info()
		if err != nil || !info.ModTime().After(*desde) {
			continue
		}
		caminho := filepath.Join(dirMemoria, e.Name())
		dados, err := os.ReadFile(caminho)
		if err != nil {
			continue
		}
		if interpretar(caminho, dados, info.ModTime()).Modificado.After(*desde) {
			total++
		}
	}
	return total, nil
}

func ListarRepos(amb ambiente.Ambiente) ([]contrato.RepoResumo, error) {
	projetos := filepath.Join(amb.ConfigDir, "projects")
	entradas, err := os.ReadDir(projetos)
	if os.IsNotExist(err) {
		return []contrato.RepoResumo{}, nil
	}
	if err != nil {
		return nil, erroCom("listando", projetos, err)
	}
	repos := []contrato.RepoResumo{}
	for _, e := range entradas {
		dir := filepath.Join(projetos, e.Name(), "memory")
		if !ehDiretorio(dir) {
			continue
		}
		memorias, err := Listar(dir)
		if err != nil {
			continue
		}
		resumo := contrato.RepoResumo{Repo: ChaveRepo(dir), DiretorioMemoria: dir, Memorias: []contrato.MemoriaResumo{}}
		for _, m := range memorias {
			resumo.Memorias = append(resumo.Memorias, contrato.MemoriaResumo{
				Arquivo: m.Arquivo, Titulo: m.Titulo, Descricao: m.Descricao, Tipo: m.Tipo,
			})
		}
		repos = append(repos, resumo)
	}
	return repos, nil
}
