package estado

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/ynfialho/memsift/internal/ambiente"
	"github.com/ynfialho/memsift/internal/ambiente/ambienteteste"
	"github.com/ynfialho/memsift/internal/contrato"
)

const (
	envModo = "MEMSIFT_TESTE_MODO"
	envData = "MEMSIFT_TESTE_DATA"
	envRepo = "MEMSIFT_TESTE_REPO"
)

func itemTeste(repo string, pendentes int) contrato.ItemFila {
	return contrato.ItemFila{
		Repo:             repo,
		DiretorioMemoria: "/m/" + repo,
		Raiz:             "/r/" + repo,
		EnfileiradoEm:    ambienteteste.Agora,
		Pendentes:        pendentes,
	}
}

func reposDaFila(t *testing.T, amb ambiente.Ambiente) []string {
	t.Helper()
	fila, err := LerFila(amb)
	if err != nil {
		t.Fatal(err)
	}
	repos := []string{}
	for _, it := range fila.Itens {
		repos = append(repos, it.Repo)
	}
	return repos
}

func TestLerFilaVazia(t *testing.T) {
	fila, err := LerFila(ambienteteste.Novo(t))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(fila, contrato.Fila{Versao: 1, Itens: []contrato.ItemFila{}}) {
		t.Errorf("fila = %#v", fila)
	}
}

func TestLerFilaSemItens(t *testing.T) {
	amb := ambienteteste.Novo(t)
	if err := os.WriteFile(filepath.Join(amb.DataDir, ArquivoFila), []byte(`{"versao":1}`), 0o600); err != nil {
		t.Fatal(err)
	}
	fila, err := LerFila(amb)
	if err != nil {
		t.Fatal(err)
	}
	if fila.Itens == nil {
		t.Error("Itens deveria ser [], não nil")
	}
}

func TestEnfileirar(t *testing.T) {
	amb := ambienteteste.Novo(t)
	for _, it := range []contrato.ItemFila{itemTeste("a", 1), itemTeste("b", 2)} {
		if err := Enfileirar(amb, it); err != nil {
			t.Fatal(err)
		}
	}
	novo := itemTeste("a", 7)
	novo.EnfileiradoEm = ambienteteste.Agora.Add(time.Hour).In(time.FixedZone("BRT", -3*3600))
	if err := Enfileirar(amb, novo); err != nil {
		t.Fatal(err)
	}

	fila, err := LerFila(amb)
	if err != nil {
		t.Fatal(err)
	}
	quer := []contrato.ItemFila{itemTeste("a", 7), itemTeste("b", 2)}
	quer[0].EnfileiradoEm = ambienteteste.Agora.Add(time.Hour)
	if !reflect.DeepEqual(fila.Itens, quer) {
		t.Errorf("itens = %+v, quero %+v", fila.Itens, quer)
	}

	dados, _ := os.ReadFile(filepath.Join(amb.DataDir, ArquivoFila))
	var bruto map[string]any
	if err := json.Unmarshal(dados, &bruto); err != nil {
		t.Fatal(err)
	}
	if bruto["versao"] != float64(1) {
		t.Errorf("versao = %v", bruto["versao"])
	}
	if em := bruto["itens"].([]any)[0].(map[string]any)["enfileirado_em"]; em != "2026-12-04T21:00:00Z" {
		t.Errorf("enfileirado_em = %v, quero UTC", em)
	}
	if _, err := os.Stat(filepath.Join(amb.DataDir, ArquivoTrava)); !os.IsNotExist(err) {
		t.Error("Enfileirar deixou o .lock para trás")
	}
}

func TestEnfileirarRepoVazio(t *testing.T) {
	amb := ambienteteste.Novo(t)
	if err := Enfileirar(amb, itemTeste("", 1)); err == nil {
		t.Error("repo vazio deveria falhar")
	}
}

func TestDesenfileirar(t *testing.T) {
	amb := ambienteteste.Novo(t)
	if err := Desenfileirar(amb, "nada"); err != nil {
		t.Fatalf("fila inexistente: %v", err)
	}
	if _, err := os.Stat(filepath.Join(amb.DataDir, ArquivoFila)); !os.IsNotExist(err) {
		t.Error("desenfileirar de fila vazia não deveria criar fila.json")
	}
	for _, r := range []string{"a", "b", "c"} {
		if err := Enfileirar(amb, itemTeste(r, 1)); err != nil {
			t.Fatal(err)
		}
	}
	if err := Desenfileirar(amb, "b"); err != nil {
		t.Fatal(err)
	}
	if err := Desenfileirar(amb, "ausente"); err != nil {
		t.Fatalf("repo ausente: %v", err)
	}
	if got := reposDaFila(t, amb); !reflect.DeepEqual(got, []string{"a", "c"}) {
		t.Errorf("repos = %v", got)
	}
}

func TestFilaComTravaOcupada(t *testing.T) {
	amb := ambienteteste.Novo(t)
	destravar, err := Travar(amb, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer destravar()
	if err := EnfileirarSemTrava(amb, itemTeste("a", 1)); err != nil {
		t.Fatalf("SemTrava com a trava na mão: %v", err)
	}
	if err := DesenfileirarSemTrava(amb, "a"); err != nil {
		t.Fatalf("SemTrava com a trava na mão: %v", err)
	}
	if got := reposDaFila(t, amb); len(got) != 0 {
		t.Errorf("repos = %v", got)
	}
}

func TestFilaCorrompida(t *testing.T) {
	amb := ambienteteste.Novo(t)
	if err := os.WriteFile(filepath.Join(amb.DataDir, ArquivoFila), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Enfileirar(amb, itemTeste("a", 1)); err == nil {
		t.Error("Enfileirar sobre fila corrompida deveria falhar")
	}
	if err := Desenfileirar(amb, "a"); err == nil {
		t.Error("Desenfileirar sobre fila corrompida deveria falhar")
	}
}

func TestProcessoAuxiliar(t *testing.T) {
	if os.Getenv(envModo) != "enfileirar" {
		t.Skip("só roda como processo filho")
	}
	amb := ambiente.Ambiente{DataDir: os.Getenv(envData), Agora: time.Now}
	prefixo := os.Getenv(envRepo)
	for i := 0; i < 4; i++ {
		if err := Enfileirar(amb, itemTeste(prefixo+"-"+strconv.Itoa(i), i)); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	os.Exit(0)
}

func TestEnfileirarConcorrente(t *testing.T) {
	amb := ambienteteste.Novo(t)
	amb.Agora = time.Now

	const goroutines, processos = 20, 5
	var quer []string
	var filhos []*exec.Cmd
	for p := 0; p < processos; p++ {
		cmd := exec.Command(os.Args[0], "-test.run=^TestProcessoAuxiliar$")
		cmd.Env = append(os.Environ(),
			envModo+"=enfileirar",
			envData+"="+amb.DataDir,
			envRepo+"=proc"+strconv.Itoa(p),
		)
		filhos = append(filhos, cmd)
		for i := 0; i < 4; i++ {
			quer = append(quer, fmt.Sprintf("proc%d-%d", p, i))
		}
	}
	for g := 0; g < goroutines; g++ {
		quer = append(quer, "gor"+strconv.Itoa(g))
	}

	var saidas []*[]byte
	var esperaFilhos sync.WaitGroup
	for _, cmd := range filhos {
		saida := new([]byte)
		saidas = append(saidas, saida)
		esperaFilhos.Add(1)
		go func(cmd *exec.Cmd) {
			defer esperaFilhos.Done()
			*saida, _ = cmd.CombinedOutput()
		}(cmd)
	}

	erros := make(chan error, goroutines)
	var espera sync.WaitGroup
	for g := 0; g < goroutines; g++ {
		espera.Add(1)
		go func(g int) {
			defer espera.Done()
			erros <- Enfileirar(amb, itemTeste("gor"+strconv.Itoa(g), g))
		}(g)
	}
	espera.Wait()
	esperaFilhos.Wait()
	close(erros)
	for err := range erros {
		if err != nil {
			t.Errorf("goroutine: %v", err)
		}
	}
	for i, cmd := range filhos {
		if !cmd.ProcessState.Success() {
			t.Errorf("processo %d falhou: %s", i, *saidas[i])
		}
	}

	dados, err := os.ReadFile(filepath.Join(amb.DataDir, ArquivoFila))
	if err != nil {
		t.Fatal(err)
	}
	if !json.Valid(dados) {
		t.Fatalf("fila.json inválido: %s", dados)
	}
	got := reposDaFila(t, amb)
	sort.Strings(got)
	sort.Strings(quer)
	if !reflect.DeepEqual(got, quer) {
		t.Errorf("repos (%d) = %v\nquero (%d) = %v", len(got), got, len(quer), quer)
	}
	if _, err := os.Stat(filepath.Join(amb.DataDir, ArquivoTrava)); !os.IsNotExist(err) {
		t.Error(".lock ficou para trás")
	}
}
