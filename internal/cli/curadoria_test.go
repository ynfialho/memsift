package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ynfialho/memsift/internal/ambiente"
	"github.com/ynfialho/memsift/internal/ambiente/ambienteteste"
	"github.com/ynfialho/memsift/internal/contrato"
	"github.com/ynfialho/memsift/internal/memoria"
)

func ambienteComMemoria(t *testing.T) (ambiente.Ambiente, string, string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git não encontrado")
	}
	amb := ambienteteste.Novo(t)
	raiz := t.TempDir()
	if saida, err := exec.Command("git", "-C", raiz, "init", "-q").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, saida)
	}
	amb.Cwd = raiz
	amb.NomeProjeto = "-" + filepath.Base(raiz)
	dir := filepath.Join(amb.ConfigDir, "projects", amb.NomeProjeto, "memory")
	topo := raiz
	if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
		t.Fatal(err)
	}
	fonte := filepath.Join("..", "..", "testdata", "autoMemory", "formatoA", "memory")
	if err := os.CopyFS(dir, os.DirFS(fonte)); err != nil {
		t.Fatal(err)
	}
	return amb, dir, topo
}

func rodarComEntrada(amb ambiente.Ambiente, entrada string, args ...string) (int, string) {
	var saida bytes.Buffer
	codigo := Executar(amb, args, strings.NewReader(entrada), &saida)
	return codigo, saida.String()
}

func TestCmdPendentesMemoriasEscopos(t *testing.T) {
	amb, dir, _ := ambienteComMemoria(t)

	codigo, saida := rodar(t, amb, "pendentes")
	var pend contrato.Pendentes
	if err := json.Unmarshal([]byte(saida), &pend); codigo != 0 || err != nil || len(pend.Memorias) != 3 || pend.DiretorioMemoria != dir {
		t.Fatalf("pendentes: código %d, %v\n%s", codigo, err, saida)
	}
	if codigo, _ := rodar(t, amb, "pendentes", "x"); codigo != 2 {
		t.Errorf("pendentes com argumento: %d", codigo)
	}

	codigo, saida = rodar(t, amb, "memorias", "--todos")
	var lista contrato.ListaMemorias
	if err := json.Unmarshal([]byte(saida), &lista); codigo != 0 || err != nil || len(lista.Repos) != 1 {
		t.Fatalf("memorias: código %d, %v\n%s", codigo, err, saida)
	}
	if strings.Contains(saida, `"corpo"`) {
		t.Error("memorias não deve trazer corpo")
	}
	if codigo, _ := rodar(t, amb, "memorias", "--nada"); codigo != 2 {
		t.Errorf("memorias com flag inválida: %d", codigo)
	}

	codigo, saida = rodar(t, amb, "escopos")
	var esc contrato.Escopos
	if err := json.Unmarshal([]byte(saida), &esc); codigo != 0 || err != nil || esc.Repositorio.Memorias != 3 {
		t.Fatalf("escopos: código %d, %v\n%s", codigo, err, saida)
	}
	if codigo, _ := rodar(t, amb, "escopos", "x"); codigo != 2 {
		t.Errorf("escopos com argumento: %d", codigo)
	}
}

func TestCmdAplicarDesfazerMarcarCurado(t *testing.T) {
	amb, dir, raiz := ambienteComMemoria(t)
	plano := contrato.Plano{
		Versao: 1, Repo: memoria.ChaveRepo(dir), DiretorioMemoria: dir, Raiz: raiz, Finalizar: true,
		Decisoes: []contrato.Decisao{{
			Memoria: filepath.Join(dir, "perfil-usuario.md"), Nivel: contrato.NivelGlobal,
			Slug: "respostas-curtas", Conteudo: "Prefira respostas curtas.", Confirmado: true,
		}},
	}
	corpo, _ := json.Marshal(plano)

	codigo, saida := rodarComEntrada(amb, string(corpo), "aplicar")
	var res contrato.ResultadoAplicar
	if err := json.Unmarshal([]byte(saida), &res); codigo != 0 || err != nil || len(res.Aplicadas) != 1 || len(res.Erros) != 0 {
		t.Fatalf("aplicar: código %d, %v\n%s", codigo, err, saida)
	}
	if res.Indice.Linhas != 2 {
		t.Errorf("indice = %+v", res.Indice)
	}

	codigo, saida = rodar(t, amb, "pendentes")
	var pend contrato.Pendentes
	if err := json.Unmarshal([]byte(saida), &pend); codigo != 0 || err != nil || len(pend.Memorias) != 0 {
		t.Errorf("pendentes depois de finalizar: código %d, %v\n%s", codigo, err, saida)
	}

	codigo, saida = rodar(t, amb, "marcar-curado")
	var marcado contrato.ResultadoMarcarCurado
	if err := json.Unmarshal([]byte(saida), &marcado); codigo != 0 || err != nil || marcado.Repo != plano.Repo {
		t.Errorf("marcar-curado: código %d, %v\n%s", codigo, err, saida)
	}

	arquivoPlano := filepath.Join(t.TempDir(), "plano.json")
	if err := os.WriteFile(arquivoPlano, corpo, 0o644); err != nil {
		t.Fatal(err)
	}
	codigo, saida = rodar(t, amb, "aplicar", "--plano", arquivoPlano)
	if codigo != 2 || !strings.Contains(saida, `"erros"`) || strings.Contains(saida, `"erros": []`) {
		t.Errorf("aplicar de memória que já saiu: código %d\n%s", codigo, saida)
	}

	codigo, saida = rodar(t, amb, "desfazer", res.Aplicadas[0].ID)
	var desf contrato.ResultadoDesfazer
	if err := json.Unmarshal([]byte(saida), &desf); codigo != 0 || err != nil || len(desf.Apagados) != 1 || len(desf.Restaurados) != 1 {
		t.Fatalf("desfazer: código %d, %v\n%s", codigo, err, saida)
	}
	if codigo, _ = rodar(t, amb, "desfazer", res.Aplicadas[0].ID, "--forcar"); codigo != 2 {
		t.Errorf("desfazer duas vezes: %d", codigo)
	}
	if codigo, _ = rodar(t, amb, "desfazer"); codigo != 2 {
		t.Errorf("desfazer sem id: %d", codigo)
	}
}

func TestCmdAplicarEntradasInvalidas(t *testing.T) {
	amb, _, _ := ambienteComMemoria(t)
	casos := []struct {
		nome    string
		entrada string
		args    []string
	}{
		{"json inválido", "{", nil},
		{"arquivo inexistente", "", []string{"--plano", filepath.Join(t.TempDir(), "nada.json")}},
		{"flag desconhecida", "{}", []string{"--outra"}},
		{"campo desconhecido", `{"versao":1,"manter_originais":true}`, nil},
		{"dados depois do objeto", `{"versao":1} {}`, nil},
		{"plano de versão errada", `{"versao":9}`, nil},
	}
	for _, tc := range casos {
		t.Run(tc.nome, func(t *testing.T) {
			codigo, saida := rodarComEntrada(amb, tc.entrada, append([]string{"aplicar"}, tc.args...)...)
			if codigo != 2 || saida == "" {
				t.Errorf("código %d, saída %q", codigo, saida)
			}
		})
	}
}

func TestCmdAplicarSemDataDir(t *testing.T) {
	amb, dir, raiz := ambienteComMemoria(t)
	amb.DataDir = ""
	plano := contrato.Plano{Versao: 1, Repo: memoria.ChaveRepo(dir), DiretorioMemoria: dir, Raiz: raiz}
	corpo, _ := json.Marshal(plano)
	if codigo, saida := rodarComEntrada(amb, string(corpo), "aplicar"); codigo != 4 || !strings.Contains(saida, "erro") {
		t.Errorf("código %d, saída %q", codigo, saida)
	}
}
