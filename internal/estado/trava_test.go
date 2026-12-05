package estado

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ynfialho/memsift/internal/ambiente"
	"github.com/ynfialho/memsift/internal/ambiente/ambienteteste"
)

const modoSegurarTrava = "memsift-segurar-trava"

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
	if c.Pid != os.Getpid() || c.Em != "2026-12-04T20:00:00Z" {
		t.Errorf(".lock = %+v", c)
	}

	destravar()
	destravar()
	segunda, err := Travar(amb, 0)
	if err != nil {
		t.Fatalf("depois de destravar a trava deveria estar livre: %v", err)
	}
	segunda()
}

func TestTravaSobrescreveConteudoAntigo(t *testing.T) {
	amb := ambienteteste.Novo(t)
	caminho := filepath.Join(amb.DataDir, ArquivoTrava)
	antigo := []byte(`{"pid":1,"em":"2020-01-01T00:00:00Z","token":"de-uma-versao-antiga-com-conteudo-longo"}`)
	if err := os.WriteFile(caminho, antigo, 0o600); err != nil {
		t.Fatal(err)
	}
	destravar, err := Travar(amb, 0)
	if err != nil {
		t.Fatalf(".lock deixado por processo morto não pode bloquear: %v", err)
	}
	defer destravar()
	dados, err := os.ReadFile(caminho)
	if err != nil {
		t.Fatal(err)
	}
	var c conteudoTrava
	dec := json.NewDecoder(bytes.NewReader(dados))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&c); err != nil || c.Pid != os.Getpid() {
		t.Errorf(".lock = %q (%v)", dados, err)
	}
}

func TestTravaOcupada(t *testing.T) {
	amb := ambienteteste.Novo(t)
	dono, err := Travar(amb, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer dono()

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
}

func TestTravaLiberadaDuranteEspera(t *testing.T) {
	amb := ambienteteste.Novo(t)
	dono, err := Travar(amb, 0)
	if err != nil {
		t.Fatal(err)
	}
	go func() {
		time.Sleep(60 * time.Millisecond)
		dono()
	}()
	destravar, err := Travar(amb, 2*time.Second)
	if err != nil {
		t.Fatalf("deveria pegar a trava depois de liberada: %v", err)
	}
	destravar()
}

func TestTravaExclusivaEntreGoroutines(t *testing.T) {
	amb := ambienteteste.Novo(t)
	const n = 30
	var dentro, maximo, total atomic.Int32
	var espera sync.WaitGroup
	for i := 0; i < n; i++ {
		espera.Add(1)
		go func() {
			defer espera.Done()
			destravar, err := Travar(amb, 10*time.Second)
			if err != nil {
				t.Errorf("err = %v", err)
				return
			}
			agora := dentro.Add(1)
			for {
				m := maximo.Load()
				if agora <= m || maximo.CompareAndSwap(m, agora) {
					break
				}
			}
			time.Sleep(time.Millisecond)
			dentro.Add(-1)
			total.Add(1)
			destravar()
		}()
	}
	espera.Wait()
	if maximo.Load() != 1 || total.Load() != n {
		t.Errorf("máximo de donos simultâneos = %d, total = %d; quero 1 e %d", maximo.Load(), total.Load(), n)
	}
}

func TestProcessoSegurandoTrava(t *testing.T) {
	args := flag.Args()
	if len(args) != 2 || args[0] != modoSegurarTrava {
		t.Skip("só roda como processo filho")
	}
	amb := ambiente.Ambiente{DataDir: args[1], Agora: func() time.Time { return ambienteteste.Agora }}
	if _, err := Travar(amb, 5*time.Second); err != nil {
		fmt.Println("erro:", err)
		os.Exit(1)
	}
	fmt.Println("pegou")
	_, _ = io.Copy(io.Discard, os.Stdin)
	os.Exit(0)
}

func TestTravaDeProcessoMortoSeSolta(t *testing.T) {
	amb := ambienteteste.Novo(t)
	cmd := exec.Command(os.Args[0], "-test.run=^TestProcessoSegurandoTrava$", "--", modoSegurarTrava, amb.DataDir)
	entrada, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	defer entrada.Close()
	saida, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	linha, err := bufio.NewReader(saida).ReadString('\n')
	if err != nil || linha != "pegou\n" {
		_ = cmd.Process.Kill()
		t.Fatalf("filho não pegou a trava: %q %v", linha, err)
	}

	if _, err := Travar(amb, 100*time.Millisecond); !errors.Is(err, ErrTravado) {
		_ = cmd.Process.Kill()
		t.Fatalf("trava de outro processo: err = %v, quero ErrTravado", err)
	}

	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait()
	destravar, err := Travar(amb, 5*time.Second)
	if err != nil {
		t.Fatalf("trava de processo morto deveria ficar livre: %v", err)
	}
	destravar()
}
