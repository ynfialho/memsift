package estado

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/ynfialho/memsift/internal/ambiente/ambienteteste"
)

func criarTravaAlheia(t *testing.T, dataDir string, mtime time.Time) string {
	t.Helper()
	caminho := filepath.Join(dataDir, ArquivoTrava)
	if err := os.WriteFile(caminho, []byte(`{"pid":1,"em":"x"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(caminho, mtime, mtime); err != nil {
		t.Fatal(err)
	}
	return caminho
}

func TestTravarEDestravar(t *testing.T) {
	amb := ambienteteste.Novo(t)
	caminho := filepath.Join(amb.DataDir, ArquivoTrava)

	destravar, err := Travar(amb, 0)
	if err != nil {
		t.Fatal(err)
	}
	dados, err := os.ReadFile(caminho)
	if err != nil {
		t.Fatalf(".lock não foi criado: %v", err)
	}
	var c conteudoTrava
	if err := json.Unmarshal(dados, &c); err != nil {
		t.Fatalf(".lock inválido %q: %v", dados, err)
	}
	if c.Pid != os.Getpid() || c.Em != "2026-12-04T20:00:00Z" || len(c.Token) != 16 {
		t.Errorf(".lock = %+v", c)
	}

	destravar()
	if _, err := os.Stat(caminho); !os.IsNotExist(err) {
		t.Errorf(".lock deveria ter sido apagado: %v", err)
	}

	alheia := criarTravaAlheia(t, amb.DataDir, ambienteteste.Agora)
	destravar()
	if _, err := os.Stat(alheia); err != nil {
		t.Errorf("destravar de novo apagou a trava de outro: %v", err)
	}
}

func TestTravaOcupada(t *testing.T) {
	amb := ambienteteste.Novo(t)
	caminho := criarTravaAlheia(t, amb.DataDir, ambienteteste.Agora.Add(-29*time.Second))

	espera := 120 * time.Millisecond
	inicio := time.Now()
	destravar, err := Travar(amb, espera)
	decorrido := time.Since(inicio)

	if !errors.Is(err, ErrTravado) {
		t.Fatalf("err = %v, quero ErrTravado", err)
	}
	if destravar != nil {
		t.Error("destravar deveria ser nil quando falha")
	}
	if decorrido < espera || decorrido > espera+2*time.Second {
		t.Errorf("esperou %v, quero ~%v", decorrido, espera)
	}
	if _, err := os.Stat(caminho); err != nil {
		t.Errorf("trava ocupada não pode ser apagada: %v", err)
	}
}

func TestTravaLiberadaDuranteEspera(t *testing.T) {
	amb := ambienteteste.Novo(t)
	caminho := criarTravaAlheia(t, amb.DataDir, ambienteteste.Agora)
	go func() {
		time.Sleep(60 * time.Millisecond)
		_ = os.Remove(caminho)
	}()
	destravar, err := Travar(amb, 2*time.Second)
	if err != nil {
		t.Fatalf("deveria pegar a trava depois de liberada: %v", err)
	}
	destravar()
}

func TestTravaExpirada(t *testing.T) {
	amb := ambienteteste.Novo(t)
	criarTravaAlheia(t, amb.DataDir, ambienteteste.Agora.Add(-31*time.Second))

	destravar, err := Travar(amb, 0)
	if err != nil {
		t.Fatalf("trava expirada deveria ser retomada: %v", err)
	}
	defer destravar()
	dados, _ := os.ReadFile(filepath.Join(amb.DataDir, ArquivoTrava))
	var c conteudoTrava
	if err := json.Unmarshal(dados, &c); err != nil || c.Pid != os.Getpid() {
		t.Errorf(".lock não é desta trava: %q", dados)
	}
}

func TestTravaExclusiva(t *testing.T) {
	amb := ambienteteste.Novo(t)
	destravar, err := Travar(amb, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Travar(amb, 50*time.Millisecond); !errors.Is(err, ErrTravado) {
		t.Errorf("segunda trava: err = %v, quero ErrTravado", err)
	}
	destravar()
	segunda, err := Travar(amb, 0)
	if err != nil {
		t.Fatalf("depois de destravar: %v", err)
	}
	segunda()
}

func TestDestravarNaoApagaTravaAlheia(t *testing.T) {
	amb := ambienteteste.Novo(t)
	destravar, err := Travar(amb, 0)
	if err != nil {
		t.Fatal(err)
	}
	caminho := filepath.Join(amb.DataDir, ArquivoTrava)
	alheia := []byte(`{"pid":1,"em":"x","token":"outro"}`)
	if err := os.WriteFile(caminho, alheia, 0o600); err != nil {
		t.Fatal(err)
	}
	destravar()
	if dados, err := os.ReadFile(caminho); err != nil || string(dados) != string(alheia) {
		t.Errorf("trava alheia foi mexida: %q %v", dados, err)
	}
}

func TestTokensDiferentes(t *testing.T) {
	amb := ambienteteste.Novo(t)
	caminho := filepath.Join(amb.DataDir, ArquivoTrava)
	vistos := map[string]bool{}
	for i := 0; i < 5; i++ {
		destravar, err := Travar(amb, 0)
		if err != nil {
			t.Fatal(err)
		}
		dados, _ := os.ReadFile(caminho)
		vistos[string(dados)] = true
		destravar()
	}
	if len(vistos) != 5 {
		t.Errorf("conteúdos repetidos entre travas: %d distintos", len(vistos))
	}
}

func TestAfastarSeExpirada(t *testing.T) {
	casos := []struct {
		nome  string
		idade time.Duration
		sobra bool
		tenta bool
	}{
		{"velha é apagada", 31 * time.Second, false, true},
		{"nova é devolvida", 29 * time.Second, true, true},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			amb := ambienteteste.Novo(t)
			caminho := criarTravaAlheia(t, amb.DataDir, ambienteteste.Agora.Add(-c.idade))
			if got := afastarSeExpirada(amb, caminho); got != c.tenta {
				t.Errorf("nova tentativa = %v, quero %v", got, c.tenta)
			}
			if _, err := os.Stat(caminho); (err == nil) != c.sobra {
				t.Errorf("trava existe = %v, quero %v", err == nil, c.sobra)
			}
			if c.sobra {
				if dados, _ := os.ReadFile(caminho); string(dados) != `{"pid":1,"em":"x"}` {
					t.Errorf("trava devolvida com outro conteúdo: %q", dados)
				}
				if info, _ := os.Stat(caminho); !info.ModTime().Equal(ambienteteste.Agora.Add(-c.idade)) {
					t.Errorf("mtime mudou: %v", info.ModTime())
				}
			}
			if entradas, _ := os.ReadDir(amb.DataDir); len(entradas) != map[bool]int{true: 1, false: 0}[c.sobra] {
				t.Errorf("sobraram arquivos: %v", entradas)
			}
		})
	}
	amb := ambienteteste.Novo(t)
	if !afastarSeExpirada(amb, filepath.Join(amb.DataDir, ArquivoTrava)) {
		t.Error("trava que sumiu deveria pedir nova tentativa")
	}
}

func TestGuardaDeRetomada(t *testing.T) {
	casos := []struct {
		nome     string
		idade    time.Duration
		consegue bool
	}{
		{"guarda ocupada impede retomada", 0, false},
		{"guarda velha é descartada", time.Minute, true},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			amb := ambienteteste.Novo(t)
			trava := criarTravaAlheia(t, amb.DataDir, ambienteteste.Agora.Add(-time.Minute))
			guarda := trava + ".retomada"
			if err := os.WriteFile(guarda, nil, 0o600); err != nil {
				t.Fatal(err)
			}
			quando := ambienteteste.Agora.Add(-c.idade)
			if err := os.Chtimes(guarda, quando, quando); err != nil {
				t.Fatal(err)
			}
			destravar, err := Travar(amb, 100*time.Millisecond)
			if (err == nil) != c.consegue {
				t.Fatalf("err = %v, quero conseguir=%v", err, c.consegue)
			}
			if err == nil {
				destravar()
				if _, err := os.Stat(guarda); !os.IsNotExist(err) {
					t.Error("guarda ficou para trás")
				}
			}
		})
	}
}

func TestRetomadaConcorrente(t *testing.T) {
	amb := ambienteteste.Novo(t)
	amb.Agora = time.Now
	criarTravaAlheia(t, amb.DataDir, time.Now().Add(-time.Minute))

	const n = 30
	resultados := make(chan func(), n)
	var largada, fim sync.WaitGroup
	largada.Add(1)
	for i := 0; i < n; i++ {
		fim.Add(1)
		go func() {
			defer fim.Done()
			largada.Wait()
			destravar, err := Travar(amb, 0)
			if err == nil {
				resultados <- destravar
			} else if !errors.Is(err, ErrTravado) {
				t.Errorf("err = %v", err)
			}
		}()
	}
	largada.Done()
	fim.Wait()
	close(resultados)
	donos := 0
	for destravar := range resultados {
		donos++
		destravar()
	}
	if donos != 1 {
		t.Errorf("%d donos da trava ao mesmo tempo, quero 1", donos)
	}
}
