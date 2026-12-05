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

	duracoes := make([]time.Duration, 0, 10)
	for range 10 {
		cmd := exec.Command(binario, "hook", "session-end")
		cmd.Env = env
		cmd.Dir = amb.Cwd
		cmd.Stdin = strings.NewReader(entrada)
		var stdout, stderr strings.Builder
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		inicio := time.Now()
		if err := cmd.Run(); err != nil {
			t.Fatalf("hook session-end: %v", err)
		}
		duracoes = append(duracoes, time.Since(inicio))
		if stdout.Len() > 0 || stderr.Len() > 0 {
			t.Fatalf("stdout = %q, stderr = %q", stdout.String(), stderr.String())
		}
	}
	slices.Sort(duracoes)
	mediana := (duracoes[4] + duracoes[5]) / 2
	t.Logf("mediana = %v, durações = %v", mediana, duracoes)
	if mediana > time.Second {
		t.Fatalf("mediana %v acima de 1 s", mediana)
	}
	if mediana > 200*time.Millisecond {
		t.Errorf("mediana %v acima da meta de 200 ms", mediana)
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
