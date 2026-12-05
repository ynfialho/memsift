package memoria

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/ynfialho/memsift/internal/contrato"
)

func InfoIndice(dirMemoria string) (contrato.InfoIndice, error) {
	caminho := filepath.Join(dirMemoria, nomeIndice)
	dados, err := os.ReadFile(caminho)
	if os.IsNotExist(err) {
		return contrato.InfoIndice{}, nil
	}
	if err != nil {
		return contrato.InfoIndice{}, erroCom("lendo", caminho, err)
	}
	info := contrato.InfoIndice{Linhas: contarLinhas(string(dados)), Bytes: len(dados)}
	info.AcimaDoLimite = info.Linhas > contrato.LimiteIndiceLinhas || info.Bytes > contrato.LimiteIndiceBytes
	return info, nil
}

func contarLinhas(s string) int {
	n := strings.Count(s, "\n")
	if s != "" && !strings.HasSuffix(s, "\n") {
		n++
	}
	return n
}

func RemoverDoIndice(dirMemoria, nomeArquivo string) (linhaRemovida string, err error) {
	caminho := filepath.Join(dirMemoria, nomeIndice)
	dados, perm, err := lerComPermissao(caminho)
	if os.IsNotExist(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	alvo := "](" + nomeArquivo + ")"
	var mantidas strings.Builder
	removeu := false
	for _, linha := range strings.SplitAfter(string(dados), "\n") {
		if strings.Contains(linha, alvo) {
			if !removeu {
				linhaRemovida = strings.TrimRight(linha, "\r\n")
				removeu = true
			}
			continue
		}
		mantidas.WriteString(linha)
	}
	if !removeu {
		return "", nil
	}
	if err := gravarAtomico(caminho, []byte(mantidas.String()), perm); err != nil {
		return "", err
	}
	return linhaRemovida, nil
}

func AcrescentarAoIndice(dirMemoria, linha string) error {
	linha = strings.TrimRight(linha, "\r\n")
	if strings.TrimSpace(linha) == "" {
		return errors.New("linha do índice vazia")
	}
	caminho := filepath.Join(dirMemoria, nomeIndice)
	dados, perm, err := lerComPermissao(caminho)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	atual := string(dados)
	for _, existente := range strings.Split(atual, "\n") {
		if strings.TrimSuffix(existente, "\r") == linha {
			return nil
		}
	}
	fimDeLinha := fimDeLinhaDe(dados)
	if atual != "" && !strings.HasSuffix(atual, "\n") {
		atual += fimDeLinha
	}
	return gravarAtomico(caminho, []byte(atual+linha+fimDeLinha), perm)
}

func ReescreverCorpo(arquivo, novoCorpo string) error {
	dados, perm, err := lerComPermissao(arquivo)
	if err != nil {
		return err
	}
	_, fim, ok := separarFrontmatter(dados)
	if !ok {
		return gravarAtomico(arquivo, []byte(novoCorpo), perm)
	}
	novo := append([]byte{}, dados[:fim]...)
	if !bytes.HasSuffix(novo, []byte("\n")) {
		novo = append(novo, fimDeLinhaDe(dados)...)
	}
	novo = append(novo, separador(dados[fim:])...)
	novo = append(novo, strings.TrimLeft(novoCorpo, "\r\n")...)
	return gravarAtomico(arquivo, novo, perm)
}

func fimDeLinhaDe(dados []byte) string {
	if bytes.Contains(dados, []byte("\r\n")) {
		return "\r\n"
	}
	return "\n"
}

func lerComPermissao(caminho string) ([]byte, fs.FileMode, error) {
	info, err := os.Stat(caminho)
	if os.IsNotExist(err) {
		return nil, 0o644, err
	}
	if err != nil {
		return nil, 0, erroCom("lendo", caminho, err)
	}
	dados, err := os.ReadFile(caminho)
	if err != nil {
		return nil, 0, erroCom("lendo", caminho, err)
	}
	return dados, info.Mode().Perm(), nil
}

func gravarAtomico(caminho string, dados []byte, perm fs.FileMode) (err error) {
	if real, errLink := filepath.EvalSymlinks(caminho); errLink == nil {
		caminho = real
	}
	dir := filepath.Dir(caminho)
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(caminho)+".tmp-*")
	if err != nil {
		return erroCom("gravando", caminho, err)
	}
	defer func() {
		if err != nil {
			_ = os.Remove(tmp.Name())
		}
	}()
	if _, err = tmp.Write(dados); err != nil {
		_ = tmp.Close()
		return erroCom("gravando", caminho, err)
	}
	if err = tmp.Sync(); err != nil {
		_ = tmp.Close()
		return erroCom("gravando", caminho, err)
	}
	if err = tmp.Close(); err != nil {
		return erroCom("gravando", caminho, err)
	}
	if err = os.Chmod(tmp.Name(), perm); err != nil {
		return erroCom("gravando", caminho, err)
	}
	if err = os.Rename(tmp.Name(), caminho); err != nil {
		return erroCom("gravando", caminho, err)
	}
	return nil
}
