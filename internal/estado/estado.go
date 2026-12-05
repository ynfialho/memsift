package estado

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/ynfialho/memsift/internal/ambiente"
	"github.com/ynfialho/memsift/internal/contrato"
)

const (
	ArquivoFila      = "fila.json"
	ArquivoCuradoria = "curadoria.json"
	ArquivoRegistro  = "registro.jsonl"
	ArquivoErros     = "erros.log"
	ArquivoTrava     = ".lock"
)

func caminhoEstado(amb ambiente.Ambiente, nome string) (string, error) {
	if amb.DataDir == "" {
		return "", ambiente.ErrSemDataDir
	}
	return filepath.Join(amb.DataDir, nome), nil
}

func prepararEstado(amb ambiente.Ambiente, nome string) (string, error) {
	caminho, err := caminhoEstado(amb, nome)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(amb.DataDir, 0o700); err != nil {
		return "", fmt.Errorf("criando %s: %w", amb.DataDir, err)
	}
	return caminho, nil
}

func conferirVersao(caminho string, versao int) error {
	if versao != 0 && versao != contrato.VersaoFormato {
		return fmt.Errorf("lendo %s: versao %d desconhecida", caminho, versao)
	}
	return nil
}

func GravarJSONAtomico(caminho string, v any) (err error) {
	dados, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("codificando %s: %w", caminho, err)
	}
	dados = append(dados, '\n')

	dir := filepath.Dir(caminho)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("criando %s: %w", dir, err)
	}
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(caminho)+".*.tmp")
	if err != nil {
		return fmt.Errorf("criando temporário para %s: %w", caminho, err)
	}
	defer func() {
		if err != nil {
			_ = tmp.Close()
			_ = os.Remove(tmp.Name())
		}
	}()

	if _, err = tmp.Write(dados); err != nil {
		return fmt.Errorf("gravando %s: %w", tmp.Name(), err)
	}
	if err = tmp.Sync(); err != nil {
		return fmt.Errorf("sincronizando %s: %w", tmp.Name(), err)
	}
	if err = tmp.Close(); err != nil {
		return fmt.Errorf("fechando %s: %w", tmp.Name(), err)
	}
	if err = os.Rename(tmp.Name(), caminho); err != nil {
		return fmt.Errorf("substituindo %s: %w", caminho, err)
	}
	return nil
}

func LerJSON(caminho string, v any) (existia bool, err error) {
	dados, err := os.ReadFile(caminho)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("lendo %s: %w", caminho, err)
	}
	if err := json.Unmarshal(dados, v); err != nil {
		return true, fmt.Errorf("lendo %s: %w", caminho, err)
	}
	return true, nil
}
