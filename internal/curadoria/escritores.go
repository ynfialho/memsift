package curadoria

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/ynfialho/memsift/internal/ambiente"
	"github.com/ynfialho/memsift/internal/contrato"
	"github.com/ynfialho/memsift/internal/gitutil"
	"github.com/ynfialho/memsift/internal/memoria"
)

const linhaExcludePessoal = "/.claude/rules/pessoal/"

type aspas string

func (a aspas) MarshalYAML() (any, error) {
	return &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: string(a), Style: yaml.DoubleQuotedStyle}, nil
}

type blocoMemsift struct {
	ID     aspas   `yaml:"id"`
	Nivel  string  `yaml:"nivel"`
	Origem []aspas `yaml:"origem"`
	Criado aspas   `yaml:"criado"`
}

type frontmatterRegra struct {
	Paths   []aspas      `yaml:"paths,omitempty"`
	Memsift blocoMemsift `yaml:"memsift"`
}

type metadataSkill struct {
	MemsiftID aspas `yaml:"memsift-id"`
}

type frontmatterSkill struct {
	Name        string        `yaml:"name"`
	Description string        `yaml:"description"`
	Metadata    metadataSkill `yaml:"metadata"`
}

func serializarYAML(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(v); err != nil {
		return nil, fmt.Errorf("gerando frontmatter: %w", err)
	}
	if err := enc.Close(); err != nil {
		return nil, fmt.Errorf("gerando frontmatter: %w", err)
	}
	return buf.Bytes(), nil
}

func montarDocumento(amb ambiente.Ambiente, plano contrato.Plano, d contrato.Decisao, id, nome string) ([]byte, error) {
	conteudo := strings.TrimSpace(d.Conteudo) + "\n"
	var (
		fm    []byte
		corpo string
		err   error
	)
	if d.Nivel == contrato.NivelSkill {
		fm, err = serializarYAML(frontmatterSkill{
			Name:        d.Slug,
			Description: strings.TrimSpace(d.Descricao),
			Metadata:    metadataSkill{MemsiftID: aspas(id)},
		})
		corpo = conteudo
	} else {
		regra := frontmatterRegra{Memsift: blocoMemsift{
			ID:     aspas(id),
			Nivel:  d.Nivel,
			Origem: []aspas{aspas(plano.Repo + "/" + nome)},
			Criado: aspas(amb.Agora().UTC().Format("2006-01-02T15:04:05Z")),
		}}
		for _, p := range d.Paths {
			regra.Paths = append(regra.Paths, aspas(p))
		}
		fm, err = serializarYAML(regra)
		corpo = conteudo
		if d.Nivel == contrato.NivelSituacaoParecida {
			corpo = "**Quando:** " + strings.TrimSpace(d.Condicao) + "\n\n" + conteudo
		}
	}
	if err != nil {
		return nil, err
	}
	return []byte("---\n" + string(fm) + "---\n" + corpo), nil
}

type execucao struct {
	amb      ambiente.Ambiente
	plano    contrato.Plano
	d        contrato.Decisao
	nome     string
	arquivo  string
	backups  string
	linha    contrato.LinhaRegistro
	backupEm string
}

func executar(amb ambiente.Ambiente, plano contrato.Plano, d contrato.Decisao, id string) (contrato.LinhaRegistro, error) {
	nome := filepath.Base(filepath.Clean(d.Memoria))
	e := &execucao{
		amb: amb, plano: plano, d: d, nome: nome,
		arquivo: filepath.Join(plano.DiretorioMemoria, nome),
		backups: filepath.Join(amb.DataDir, "backups", id),
		linha: contrato.LinhaRegistro{
			Tipo: contrato.RegistroDecisao, ID: id, Em: amb.Agora().UTC(),
			Repo: plano.Repo, Memoria: d.Memoria, Nivel: d.Nivel, Motivo: d.Motivo, Conceito: d.Conceito,
			Criados: []contrato.ArquivoCriado{}, Alterados: []contrato.ArquivoBackup{}, Removidos: []contrato.ArquivoBackup{},
		},
	}
	var err error
	switch d.Nivel {
	case contrato.NivelDescartar:
		err = e.removerOrigem()
	case contrato.NivelRepositorio:
		err = e.manterNoRepositorio()
	default:
		err = e.escreverRegra(id)
	}
	return e.linha, err
}

func (e *execucao) manterNoRepositorio() error {
	e.linha.Destino = e.arquivo
	if strings.TrimSpace(e.d.Conteudo) == "" {
		return nil
	}
	backup, err := e.fazerBackup()
	if err != nil {
		return err
	}
	if err := memoria.ReescreverCorpo(e.arquivo, e.d.Conteudo); err != nil {
		return err
	}
	e.linha.Alterados = append(e.linha.Alterados, contrato.ArquivoBackup{Arquivo: e.arquivo, Backup: backup})
	return nil
}

func (e *execucao) escreverRegra(id string) error {
	destino := DestinoDe(e.amb, e.plano, e.d)
	e.linha.Destino = destino
	documento, err := montarDocumento(e.amb, e.plano, e.d, id, e.nome)
	if err != nil {
		return err
	}
	remover := !e.d.ManterOriginal
	if remover {
		if e.backupEm, err = e.fazerBackup(); err != nil {
			return err
		}
	}
	if e.d.Nivel == contrato.NivelParteRepositorio {
		if err := gitutil.GarantirExclude(e.plano.Raiz, linhaExcludePessoal); err != nil {
			return err
		}
	}
	if err := criarExclusivo(destino, documento); err != nil {
		return err
	}
	e.linha.Criados = append(e.linha.Criados, contrato.ArquivoCriado{Arquivo: destino, Sha256: sha256Bytes(documento)})
	if remover {
		return e.removerComBackup(e.backupEm)
	}
	return nil
}

func (e *execucao) removerOrigem() error {
	backup, err := e.fazerBackup()
	if err != nil {
		return err
	}
	return e.removerComBackup(backup)
}

func (e *execucao) removerComBackup(backup string) error {
	if err := os.Remove(e.arquivo); err != nil {
		return fmt.Errorf("removendo %s: %w", e.arquivo, err)
	}
	e.linha.Removidos = append(e.linha.Removidos, contrato.ArquivoBackup{Arquivo: e.arquivo, Backup: backup})
	linha, err := memoria.RemoverDoIndice(e.plano.DiretorioMemoria, e.nome)
	if err != nil {
		return err
	}
	e.linha.LinhaIndiceRemovida = linha
	return nil
}

func (e *execucao) fazerBackup() (string, error) {
	if err := os.MkdirAll(e.backups, 0o700); err != nil {
		return "", fmt.Errorf("criando %s: %w", e.backups, err)
	}
	destino := filepath.Join(e.backups, e.nome)
	if err := copiarArquivo(e.arquivo, destino); err != nil {
		return "", err
	}
	return destino, nil
}

func criarExclusivo(destino string, dados []byte) (err error) {
	if err = os.MkdirAll(filepath.Dir(destino), 0o755); err != nil {
		return fmt.Errorf("criando %s: %w", filepath.Dir(destino), err)
	}
	f, err := os.OpenFile(destino, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return fmt.Errorf("criando %s: %w", destino, err)
	}
	defer func() {
		if err != nil {
			_ = os.Remove(destino)
		}
	}()
	if _, err = f.Write(dados); err != nil {
		_ = f.Close()
		return fmt.Errorf("gravando %s: %w", destino, err)
	}
	if err = f.Sync(); err != nil {
		_ = f.Close()
		return fmt.Errorf("gravando %s: %w", destino, err)
	}
	if err = f.Close(); err != nil {
		return fmt.Errorf("gravando %s: %w", destino, err)
	}
	return nil
}
