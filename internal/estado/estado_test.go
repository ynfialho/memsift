package estado

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/ynfialho/memsift/internal/ambiente"
	"github.com/ynfialho/memsift/internal/ambiente/ambienteteste"
)

type exemplo struct {
	Nome  string   `json:"nome"`
	Lista []string `json:"lista"`
}

func TestGravarJSONAtomico(t *testing.T) {
	dir := t.TempDir()
	caminho := filepath.Join(dir, "sub", "x.json")

	if err := GravarJSONAtomico(caminho, exemplo{Nome: "a", Lista: []string{"1"}}); err != nil {
		t.Fatal(err)
	}
	if err := GravarJSONAtomico(caminho, exemplo{Nome: "b", Lista: []string{}}); err != nil {
		t.Fatalf("sobrescrevendo: %v", err)
	}

	dados, err := os.ReadFile(caminho)
	if err != nil {
		t.Fatal(err)
	}
	if quer := "{\n  \"nome\": \"b\",\n  \"lista\": []\n}\n"; string(dados) != quer {
		t.Errorf("conteúdo = %q, quero %q", dados, quer)
	}

	entradas, err := os.ReadDir(filepath.Dir(caminho))
	if err != nil {
		t.Fatal(err)
	}
	if len(entradas) != 1 {
		t.Errorf("sobraram temporários: %v", entradas)
	}
	if runtime.GOOS != "windows" {
		info, _ := os.Stat(caminho)
		if info.Mode().Perm() != 0o600 {
			t.Errorf("permissão = %v, quero 0600", info.Mode().Perm())
		}
	}
}

func TestGravarJSONAtomicoFalhas(t *testing.T) {
	dir := t.TempDir()
	caminho := filepath.Join(dir, "x.json")

	if err := GravarJSONAtomico(caminho, func() {}); err == nil {
		t.Error("valor não codificável deveria falhar")
	}
	pasta := filepath.Join(dir, "pasta")
	if err := os.Mkdir(pasta, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := GravarJSONAtomico(pasta, exemplo{}); err == nil {
		t.Error("gravar por cima de uma pasta deveria falhar")
	}
	arquivo := filepath.Join(dir, "arquivo")
	if err := os.WriteFile(arquivo, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := GravarJSONAtomico(filepath.Join(arquivo, "x.json"), exemplo{}); err == nil {
		t.Error("pasta que é arquivo deveria falhar")
	}

	entradas, _ := os.ReadDir(dir)
	if len(entradas) != 2 {
		t.Errorf("sobraram temporários: %v", entradas)
	}
}

func TestLerJSON(t *testing.T) {
	dir := t.TempDir()
	valido := filepath.Join(dir, "valido.json")
	invalido := filepath.Join(dir, "invalido.json")
	if err := os.WriteFile(valido, []byte(`{"nome":"x","lista":["a"]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(invalido, []byte(`{"nome":`), 0o600); err != nil {
		t.Fatal(err)
	}

	casos := []struct {
		nome    string
		caminho string
		existia bool
		erro    bool
		quer    exemplo
	}{
		{"ausente deixa v intocado", filepath.Join(dir, "nada.json"), false, false, exemplo{Nome: "intocado"}},
		{"válido", valido, true, false, exemplo{Nome: "x", Lista: []string{"a"}}},
		{"inválido", invalido, true, true, exemplo{Nome: "intocado"}},
		{"pasta", dir, false, true, exemplo{Nome: "intocado"}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			v := exemplo{Nome: "intocado"}
			existia, err := LerJSON(c.caminho, &v)
			if existia != c.existia {
				t.Errorf("existia = %v, quero %v", existia, c.existia)
			}
			if (err != nil) != c.erro {
				t.Errorf("err = %v, quero erro=%v", err, c.erro)
			}
			if err != nil && !strings.Contains(err.Error(), c.caminho) {
				t.Errorf("erro sem o caminho: %v", err)
			}
			if !c.erro && !reflect.DeepEqual(v, c.quer) {
				t.Errorf("v = %+v, quero %+v", v, c.quer)
			}
		})
	}
}

func TestSemDataDir(t *testing.T) {
	amb := ambienteteste.Novo(t)
	amb.DataDir = ""
	chamadas := map[string]func() error{
		"Travar":                      func() error { _, err := Travar(amb, 0); return err },
		"LerFila":                     func() error { _, err := LerFila(amb); return err },
		"Enfileirar":                  func() error { return Enfileirar(amb, itemTeste("r", 1)) },
		"EnfileirarSemTrava":          func() error { return EnfileirarSemTrava(amb, itemTeste("r", 1)) },
		"Desenfileirar":               func() error { return Desenfileirar(amb, "r") },
		"DesenfileirarSemTrava":       func() error { return DesenfileirarSemTrava(amb, "r") },
		"UltimaCuradoria":             func() error { _, err := UltimaCuradoria(amb, "r"); return err },
		"MarcarCurado":                func() error { return MarcarCurado(amb, "r", "", "", ambienteteste.Agora) },
		"MarcarCuradoSemTrava":        func() error { return MarcarCuradoSemTrava(amb, "r", "", "", ambienteteste.Agora) },
		"AcrescentarRegistro":         func() error { return AcrescentarRegistro(amb, linhaTeste("a")) },
		"AcrescentarRegistroSemTrava": func() error { return AcrescentarRegistroSemTrava(amb, linhaTeste("a")) },
		"LerRegistro":                 func() error { _, err := LerRegistro(amb); return err },
	}
	for nome, f := range chamadas {
		t.Run(nome, func(t *testing.T) {
			if err := f(); !errors.Is(err, ambiente.ErrSemDataDir) {
				t.Errorf("err = %v, quero ErrSemDataDir", err)
			}
		})
	}
}

func TestCriaDataDir(t *testing.T) {
	escritas := map[string]func(ambiente.Ambiente) error{
		"Travar": func(amb ambiente.Ambiente) error {
			destravar, err := Travar(amb, 0)
			if err == nil {
				destravar()
			}
			return err
		},
		"EnfileirarSemTrava":          func(amb ambiente.Ambiente) error { return EnfileirarSemTrava(amb, itemTeste("r", 1)) },
		"MarcarCuradoSemTrava":        func(amb ambiente.Ambiente) error { return MarcarCuradoSemTrava(amb, "r", "", "", ambienteteste.Agora) },
		"AcrescentarRegistroSemTrava": func(amb ambiente.Ambiente) error { return AcrescentarRegistroSemTrava(amb, linhaTeste("a")) },
	}
	for nome, f := range escritas {
		t.Run(nome, func(t *testing.T) {
			amb := ambienteteste.Novo(t)
			amb.DataDir = filepath.Join(amb.DataDir, "novo", "dados")
			if err := f(amb); err != nil {
				t.Fatal(err)
			}
			info, err := os.Stat(amb.DataDir)
			if err != nil {
				t.Fatal(err)
			}
			if runtime.GOOS != "windows" && info.Mode().Perm() != 0o700 {
				t.Errorf("permissão = %v, quero 0700", info.Mode().Perm())
			}
		})
	}
}

func TestTravarSemPermissao(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("permissão de pasta não se aplica")
	}
	amb := ambienteteste.Novo(t)
	if err := os.Chmod(amb.DataDir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(amb.DataDir, 0o700) })
	_, err := Travar(amb, 50*time.Millisecond)
	if !errors.Is(err, fs.ErrPermission) || errors.Is(err, ErrTravado) {
		t.Errorf("err = %v, quero erro de permissão", err)
	}
}

func TestDataDirQueEhArquivo(t *testing.T) {
	amb := ambienteteste.Novo(t)
	arquivo := filepath.Join(amb.DataDir, "arquivo")
	if err := os.WriteFile(arquivo, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	amb.DataDir = filepath.Join(arquivo, "dados")
	if _, err := Travar(amb, 0); err == nil || !strings.Contains(err.Error(), amb.DataDir) {
		t.Errorf("err = %v, quero erro citando %s", err, amb.DataDir)
	}
}

func TestVersaoDesconhecida(t *testing.T) {
	casos := []struct {
		arquivo string
		ler     func(ambiente.Ambiente) error
		gravar  func(ambiente.Ambiente) error
	}{
		{ArquivoFila,
			func(amb ambiente.Ambiente) error { _, err := LerFila(amb); return err },
			func(amb ambiente.Ambiente) error { return Enfileirar(amb, itemTeste("r", 1)) }},
		{ArquivoCuradoria,
			func(amb ambiente.Ambiente) error { _, err := UltimaCuradoria(amb, "r"); return err },
			func(amb ambiente.Ambiente) error { return MarcarCurado(amb, "r", "", "", ambienteteste.Agora) }},
	}
	for _, c := range casos {
		t.Run(c.arquivo, func(t *testing.T) {
			amb := ambienteteste.Novo(t)
			caminho := filepath.Join(amb.DataDir, c.arquivo)
			original := []byte(`{"versao":2,"novo":true}`)
			if err := os.WriteFile(caminho, original, 0o600); err != nil {
				t.Fatal(err)
			}
			if err := c.ler(amb); err == nil || !strings.Contains(err.Error(), "versao 2") {
				t.Errorf("ler: err = %v", err)
			}
			if err := c.gravar(amb); err == nil {
				t.Error("gravar sobre versão desconhecida deveria falhar")
			}
			if dados, _ := os.ReadFile(caminho); string(dados) != string(original) {
				t.Errorf("arquivo reescrito: %s", dados)
			}
		})
	}
}
