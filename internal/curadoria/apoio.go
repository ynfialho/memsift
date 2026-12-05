package curadoria

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

const esperaTrava = 5 * time.Second

type ErroEntrada struct{ Msg string }

func (e *ErroEntrada) Error() string { return e.Msg }

func entrada(formato string, a ...any) error {
	return &ErroEntrada{Msg: fmt.Sprintf(formato, a...)}
}

func EhEntrada(err error) bool {
	var e *ErroEntrada
	return errors.As(err, &e)
}

func sha256Arquivo(caminho string) (string, error) {
	f, err := os.Open(caminho)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", fmt.Errorf("lendo %s: %w", caminho, err)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func sha256Bytes(dados []byte) string {
	soma := sha256.Sum256(dados)
	return hex.EncodeToString(soma[:])
}

func copiarArquivo(origem, destino string) (err error) {
	info, err := os.Stat(origem)
	if err != nil {
		return fmt.Errorf("lendo %s: %w", origem, err)
	}
	entrada, err := os.Open(origem)
	if err != nil {
		return fmt.Errorf("abrindo %s: %w", origem, err)
	}
	defer entrada.Close()
	saida, err := os.OpenFile(destino, os.O_WRONLY|os.O_CREATE|os.O_EXCL, info.Mode().Perm())
	if err != nil {
		return fmt.Errorf("criando %s: %w", destino, err)
	}
	defer func() {
		if err != nil {
			_ = os.Remove(destino)
		}
	}()
	if _, err = io.Copy(saida, entrada); err != nil {
		_ = saida.Close()
		return fmt.Errorf("copiando para %s: %w", destino, err)
	}
	if err = saida.Sync(); err != nil {
		_ = saida.Close()
		return fmt.Errorf("gravando %s: %w", destino, err)
	}
	if err = saida.Close(); err != nil {
		return fmt.Errorf("gravando %s: %w", destino, err)
	}
	return nil
}

func restaurarAtomico(backup, destino string) (err error) {
	info, err := os.Stat(backup)
	if err != nil {
		return fmt.Errorf("lendo backup %s: %w", backup, err)
	}
	dados, err := os.ReadFile(backup)
	if err != nil {
		return fmt.Errorf("lendo backup %s: %w", backup, err)
	}
	if err = os.MkdirAll(filepath.Dir(destino), 0o755); err != nil {
		return fmt.Errorf("criando %s: %w", filepath.Dir(destino), err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(destino), "."+filepath.Base(destino)+".tmp-*")
	if err != nil {
		return fmt.Errorf("restaurando %s: %w", destino, err)
	}
	defer func() {
		if err != nil {
			_ = os.Remove(tmp.Name())
		}
	}()
	if _, err = tmp.Write(dados); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("restaurando %s: %w", destino, err)
	}
	if err = tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("restaurando %s: %w", destino, err)
	}
	if err = tmp.Close(); err != nil {
		return fmt.Errorf("restaurando %s: %w", destino, err)
	}
	if err = os.Chmod(tmp.Name(), info.Mode().Perm()); err != nil {
		return fmt.Errorf("restaurando %s: %w", destino, err)
	}
	if err = os.Rename(tmp.Name(), destino); err != nil {
		return fmt.Errorf("restaurando %s: %w", destino, err)
	}
	return nil
}

func dividirFrontmatter(dados []byte) (frontmatter, corpo []byte, ok bool) {
	linhas := bytes.SplitAfter(dados, []byte("\n"))
	if len(linhas) == 0 || string(bytes.TrimRight(linhas[0], "\r\n")) != "---" {
		return nil, dados, false
	}
	pos := len(linhas[0])
	for _, l := range linhas[1:] {
		if string(bytes.TrimRight(l, "\r\n")) == "---" {
			return dados[len(linhas[0]):pos], dados[pos+len(l):], true
		}
		pos += len(l)
	}
	return nil, dados, false
}
