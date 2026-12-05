package hooks

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/ynfialho/memsift/internal/ambiente/ambienteteste"
	"github.com/ynfialho/memsift/internal/contrato"
	"github.com/ynfialho/memsift/internal/estado"
	"github.com/ynfialho/memsift/internal/memoria"
)

func compilar(t *testing.T) string {
	t.Helper()
	nome := "curador"
	if runtime.GOOS == "windows" {
		nome += ".exe"
	}
	binario := filepath.Join(t.TempDir(), nome)
	cmd := exec.Command("go", "build", "-o", binario, "github.com/ynfialho/memsift/cmd/curador")
	if saida, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, saida)
	}
	return binario
}

func TestLatenciaSessionEnd(t *testing.T) {
	if testing.Short() {
		t.Skip("compila o binário")
	}
	binario := compilar(t)
	amb := ambienteteste.Novo(t)
	dir := diretorioMemoria(t, amb)
	for i := range 200 {
		criarMemoria(t, dir, fmt.Sprintf("memoria-%03d", i), depois)
	}
	repo := memoria.ChaveRepo(dir)
	if err := estado.MarcarCurado(amb, repo, dir, amb.Cwd, marco); err != nil {
		t.Fatal(err)
	}
	if err := estado.Enfileirar(amb, contrato.ItemFila{Repo: "-outro-repo", Pendentes: 1}); err != nil {
		t.Fatal(err)
	}

	env := make([]string, 0, len(os.Environ())+4)
	for _, v := range os.Environ() {
		if !strings.HasPrefix(v, "CLAUDE_") && !strings.HasPrefix(v, "CURADOR_ATIVO=") {
			env = append(env, v)
		}
	}
	env = append(env, "CLAUDE_CONFIG_DIR="+amb.ConfigDir, "CLAUDE_PLUGIN_DATA="+amb.DataDir)
	entrada := entradaJSON(t, contrato.EntradaHook{Cwd: amb.Cwd, HookEventName: "SessionEnd", Reason: "exit"})

	rodar := func(stdin string, args ...string) (time.Duration, string, string) {
		cmd := exec.Command(binario, args...)
		cmd.Env = env
		cmd.Dir = amb.Cwd
		cmd.Stdin = strings.NewReader(stdin)
		var stdout, stderr strings.Builder
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		inicio := time.Now()
		if err := cmd.Run(); err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		return time.Since(inicio), stdout.String(), stderr.String()
	}

	hook := make([]time.Duration, 0, 10)
	base := make([]time.Duration, 0, 10)
	for range 10 {
		d, _, _ := rodar("", "versao")
		base = append(base, d)
		d, stdout, stderr := rodar(entrada, "hook", "session-end")
		if stdout != "" || stderr != "" {
			t.Fatalf("stdout = %q, stderr = %q", stdout, stderr)
		}
		hook = append(hook, d)
	}
	mediana := medianaDe(hook)
	partida := medianaDe(base)
	custo := mediana - partida
	t.Logf("hook: mediana %v %v; só partir o processo (versao): mediana %v; custo do hook %v", mediana, hook, partida, custo)
	if mediana > time.Second {
		t.Fatalf("mediana %v acima de 1 s", mediana)
	}
	if custo > 200*time.Millisecond {
		t.Errorf("custo do hook %v acima da meta de 200 ms", custo)
	}

	fila, err := estado.LerFila(amb)
	if err != nil {
		t.Fatal(err)
	}
	if len(fila.Itens) != 2 || fila.Itens[1].Repo != repo || fila.Itens[1].Pendentes != 200 {
		t.Errorf("fila = %+v", fila)
	}
	if erros, err := os.ReadFile(filepath.Join(amb.DataDir, estado.ArquivoErros)); err == nil {
		t.Errorf("erros.log = %q", erros)
	}
}

func medianaDe(d []time.Duration) time.Duration {
	ordenadas := slices.Clone(d)
	slices.Sort(ordenadas)
	meio := len(ordenadas) / 2
	return (ordenadas[meio-1] + ordenadas[meio]) / 2
}
