package memoria

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func fixture(nome string) string {
	return filepath.Join("..", "..", "testdata", "autoMemory", nome, "memory")
}

func copiarFixture(t testing.TB, nome string) string {
	t.Helper()
	destino := filepath.Join(t.TempDir(), nome, "memory")
	if err := os.CopyFS(destino, os.DirFS(fixture(nome))); err != nil {
		t.Fatalf("copiando fixture %s: %v", nome, err)
	}
	return destino
}

func escrever(t testing.TB, caminho, conteudo string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(caminho), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(caminho, []byte(conteudo), 0o644); err != nil {
		t.Fatal(err)
	}
}

func lerTexto(t testing.TB, caminho string) string {
	t.Helper()
	dados, err := os.ReadFile(caminho)
	if err != nil {
		t.Fatal(err)
	}
	return string(dados)
}

func data3339(t testing.TB, s string) time.Time {
	t.Helper()
	d, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		t.Fatal(err)
	}
	return d
}
