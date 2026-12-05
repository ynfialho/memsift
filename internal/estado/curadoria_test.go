package estado

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/ynfialho/memsift/internal/ambiente/ambienteteste"
	"github.com/ynfialho/memsift/internal/contrato"
)

func TestCuradoria(t *testing.T) {
	amb := ambienteteste.Novo(t)

	quando, err := UltimaCuradoria(amb, "r")
	if err != nil || quando != nil {
		t.Fatalf("sem curadoria: quando=%v err=%v", quando, err)
	}

	local := ambienteteste.Agora.In(time.FixedZone("BRT", -3*3600))
	if err := MarcarCurado(amb, "r", "/m/r", "/r/r", local); err != nil {
		t.Fatal(err)
	}
	if err := MarcarCurado(amb, "s", "/m/s", "/r/s", ambienteteste.Agora.Add(-time.Hour)); err != nil {
		t.Fatal(err)
	}

	quando, err = UltimaCuradoria(amb, "r")
	if err != nil || quando == nil || !quando.Equal(ambienteteste.Agora) {
		t.Fatalf("r: quando=%v err=%v", quando, err)
	}
	if quando, _ := UltimaCuradoria(amb, "outro"); quando != nil {
		t.Errorf("outro: quando=%v, quero nil", quando)
	}

	var cur contrato.Curadoria
	if _, err := LerJSON(filepath.Join(amb.DataDir, ArquivoCuradoria), &cur); err != nil {
		t.Fatal(err)
	}
	quer := contrato.Curadoria{Versao: 1, Repos: map[string]contrato.CuradoriaRepo{
		"r": {DiretorioMemoria: "/m/r", Raiz: "/r/r", UltimaCuradoria: ambienteteste.Agora},
		"s": {DiretorioMemoria: "/m/s", Raiz: "/r/s", UltimaCuradoria: ambienteteste.Agora.Add(-time.Hour)},
	}}
	if !reflect.DeepEqual(cur, quer) {
		t.Errorf("curadoria = %+v, quero %+v", cur, quer)
	}
	if cur.Repos["r"].UltimaCuradoria.Location() != time.UTC {
		t.Error("ultima_curadoria deveria ser gravada em UTC")
	}
}

func TestCuradoriaSemRepos(t *testing.T) {
	amb := ambienteteste.Novo(t)
	if err := os.WriteFile(filepath.Join(amb.DataDir, ArquivoCuradoria), []byte(`{"versao":1}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := MarcarCuradoSemTrava(amb, "r", "", "", ambienteteste.Agora); err != nil {
		t.Fatal(err)
	}
	if quando, err := UltimaCuradoria(amb, "r"); err != nil || quando == nil {
		t.Errorf("quando=%v err=%v", quando, err)
	}
}

func TestCuradoriaErros(t *testing.T) {
	amb := ambienteteste.Novo(t)
	if err := MarcarCurado(amb, "", "", "", ambienteteste.Agora); err == nil {
		t.Error("repo vazio deveria falhar")
	}
	if err := os.WriteFile(filepath.Join(amb.DataDir, ArquivoCuradoria), []byte("["), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := UltimaCuradoria(amb, "r"); err == nil {
		t.Error("curadoria corrompida deveria falhar na leitura")
	}
	if err := MarcarCurado(amb, "r", "", "", ambienteteste.Agora); err == nil {
		t.Error("curadoria corrompida deveria falhar na escrita")
	}
}
