package hooks

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ynfialho/memsift/internal/ambiente"
	"github.com/ynfialho/memsift/internal/ambiente/ambienteteste"
	"github.com/ynfialho/memsift/internal/contrato"
	"github.com/ynfialho/memsift/internal/estado"
	"github.com/ynfialho/memsift/internal/memoria"
)

var (
	antes  = time.Date(2026, 11, 20, 9, 0, 0, 0, time.UTC)
	marco  = time.Date(2026, 11, 25, 9, 0, 0, 0, time.UTC)
	depois = time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
)

type execucao struct {
	saida  string
	stderr string
}

func executar(t *testing.T, amb ambiente.Ambiente, stdin string, args ...string) execucao {
	t.Helper()
	leitor, escritor, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	original := os.Stderr
	os.Stderr = escritor
	var saida bytes.Buffer
	func() {
		defer func() { os.Stderr = original }()
		Rodar(amb, args, strings.NewReader(stdin), &saida)
	}()
	if err := escritor.Close(); err != nil {
		t.Fatal(err)
	}
	capturado, err := io.ReadAll(leitor)
	if err != nil {
		t.Fatal(err)
	}
	_ = leitor.Close()
	if len(capturado) > 0 {
		t.Errorf("stderr deveria ficar vazio, veio %q", capturado)
	}
	return execucao{saida: saida.String(), stderr: string(capturado)}
}

func diretorioMemoria(t *testing.T, amb ambiente.Ambiente) string {
	t.Helper()
	dir, _, err := memoria.LocalizarDiretorio(amb, "", "")
	if !errors.Is(err, memoria.ErrSemMemoria) {
		t.Fatalf("LocalizarDiretorio antes de criar: %v", err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	return dir
}

func criarMemoria(t *testing.T, dir, nome string, modificado time.Time) {
	t.Helper()
	texto := fmt.Sprintf("---\nname: %s\ndescription: teste\nmetadata:\n  type: project\n  modified: %s\n---\n\ncorpo de %s\n",
		nome, modificado.Format(time.RFC3339), nome)
	if err := os.WriteFile(filepath.Join(dir, nome+".md"), []byte(texto), 0o644); err != nil {
		t.Fatal(err)
	}
}

func entradaJSON(t *testing.T, e contrato.EntradaHook) string {
	t.Helper()
	b, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func lerErros(t *testing.T, amb ambiente.Ambiente) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(amb.DataDir, estado.ArquivoErros))
	if errors.Is(err, os.ErrNotExist) {
		return ""
	}
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func lerFila(t *testing.T, amb ambiente.Ambiente) contrato.Fila {
	t.Helper()
	fila, err := estado.LerFila(amb)
	if err != nil {
		t.Fatal(err)
	}
	return fila
}

func entradasDataDir(t *testing.T, amb ambiente.Ambiente) []string {
	t.Helper()
	entradas, err := os.ReadDir(amb.DataDir)
	if err != nil {
		t.Fatal(err)
	}
	nomes := make([]string, 0, len(entradas))
	for _, e := range entradas {
		nomes = append(nomes, e.Name())
	}
	return nomes
}

type leitorVigiado struct{ lido bool }

func (l *leitorVigiado) Read(p []byte) (int, error) {
	l.lido = true
	return 0, io.EOF
}

func TestCuradorAtivoNaoLeNemGrava(t *testing.T) {
	for _, evento := range []string{EventoSessionEnd, EventoSessionStart, EventoPreCompact, "invalido"} {
		t.Run(evento, func(t *testing.T) {
			amb := ambienteteste.Novo(t)
			dir := diretorioMemoria(t, amb)
			criarMemoria(t, dir, "nova", depois)
			amb.CuradorAtivo = true
			vigiado := &leitorVigiado{}
			var saida bytes.Buffer
			Rodar(amb, []string{evento}, vigiado, &saida)
			if vigiado.lido {
				t.Error("stdin foi lido com CURADOR_ATIVO=1")
			}
			if saida.Len() > 0 {
				t.Errorf("saída = %q", saida.String())
			}
			if nomes := entradasDataDir(t, amb); len(nomes) > 0 {
				t.Errorf("DataDir deveria ficar vazio, tem %v", nomes)
			}
		})
	}
}

func TestEntradaInvalida(t *testing.T) {
	for _, evento := range []string{EventoSessionEnd, EventoSessionStart, EventoPreCompact} {
		t.Run(evento, func(t *testing.T) {
			amb := ambienteteste.Novo(t)
			r := executar(t, amb, "{não é json", evento)
			espera := ""
			if evento == EventoPreCompact {
				espera = TextoPreCompact + "\n"
			}
			if r.saida != espera {
				t.Errorf("saída = %q", r.saida)
			}
			erros := lerErros(t, amb)
			if !strings.Contains(erros, "hook "+evento+": lendo a entrada do hook") {
				t.Errorf("erros.log = %q", erros)
			}
			if strings.Count(erros, "\n") != 1 {
				t.Errorf("esperava uma linha em erros.log, veio %q", erros)
			}
		})
	}
}

func TestEventoInvalido(t *testing.T) {
	casos := []struct {
		nome   string
		args   []string
		origem string
	}{
		{"sem evento", nil, "hook: "},
		{"desconhecido", []string{"stop"}, "hook stop: "},
		{"dois eventos", []string{EventoSessionEnd, EventoPreCompact}, "hook session-end: "},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			amb := ambienteteste.Novo(t)
			r := executar(t, amb, "{}", c.args...)
			if r.saida != "" {
				t.Errorf("saída = %q", r.saida)
			}
			erros := lerErros(t, amb)
			if !strings.Contains(erros, c.origem) || !strings.Contains(erros, ErrEventoDesconhecido.Error()) {
				t.Errorf("erros.log = %q", erros)
			}
		})
	}
}

func TestLerEntrada(t *testing.T) {
	completo := `{"session_id":"s1","transcript_path":"/t/x.jsonl","cwd":"/r","hook_event_name":"SessionEnd","source":"startup","reason":"exit","trigger":"auto","outro":1}`
	casos := []struct {
		nome   string
		stdin  io.Reader
		espera contrato.EntradaHook
		erro   bool
	}{
		{"nil", nil, contrato.EntradaHook{}, false},
		{"vazio", strings.NewReader(""), contrato.EntradaHook{}, false},
		{"objeto vazio", strings.NewReader("{}"), contrato.EntradaHook{}, false},
		{"completo", strings.NewReader(completo), contrato.EntradaHook{
			SessionID: "s1", TranscriptPath: "/t/x.jsonl", Cwd: "/r", HookEventName: "SessionEnd",
			Source: "startup", Reason: "exit", Trigger: "auto",
		}, false},
		{"inválido", strings.NewReader("[1,2"), contrato.EntradaHook{}, true},
		{"tipo errado", strings.NewReader(`{"cwd":3}`), contrato.EntradaHook{}, true},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			got, err := LerEntrada(c.stdin)
			if (err != nil) != c.erro {
				t.Fatalf("erro = %v", err)
			}
			if got != c.espera {
				t.Errorf("entrada = %+v", got)
			}
		})
	}
}

func TestSessionEndEnfileira(t *testing.T) {
	amb := ambienteteste.Novo(t)
	dir := diretorioMemoria(t, amb)
	criarMemoria(t, dir, "a", depois)
	criarMemoria(t, dir, "b", depois)
	criarMemoria(t, dir, "c", antes)
	repo := memoria.ChaveRepo(dir)
	if err := estado.MarcarCurado(amb, repo, dir, amb.Cwd, marco); err != nil {
		t.Fatal(err)
	}

	r := executar(t, amb, entradaJSON(t, contrato.EntradaHook{HookEventName: "SessionEnd", Reason: "exit"}), EventoSessionEnd)
	if r.saida != "" {
		t.Errorf("session-end não imprime nada, veio %q", r.saida)
	}
	if erros := lerErros(t, amb); erros != "" {
		t.Errorf("erros.log = %q", erros)
	}
	fila := lerFila(t, amb)
	if len(fila.Itens) != 1 {
		t.Fatalf("fila = %+v", fila)
	}
	espera := contrato.ItemFila{Repo: repo, DiretorioMemoria: dir, Raiz: amb.Cwd, EnfileiradoEm: ambienteteste.Agora, Pendentes: 2}
	if fila.Itens[0] != espera {
		t.Errorf("item = %+v, esperava %+v", fila.Itens[0], espera)
	}
	if _, err := os.Stat(filepath.Join(amb.DataDir, ".lock")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("trava deveria ter sido liberada: %v", err)
	}
}

func TestSessionEndNuncaCurado(t *testing.T) {
	amb := ambienteteste.Novo(t)
	dir := diretorioMemoria(t, amb)
	criarMemoria(t, dir, "a", antes)
	executar(t, amb, "{}", EventoSessionEnd)
	fila := lerFila(t, amb)
	if len(fila.Itens) != 1 || fila.Itens[0].Pendentes != 1 {
		t.Errorf("fila = %+v", fila)
	}
}

func TestSessionEndUsaCwdDoStdin(t *testing.T) {
	amb := ambienteteste.Novo(t)
	outro := ambienteteste.Novo(t)
	outro.ConfigDir, outro.DataDir = amb.ConfigDir, amb.DataDir
	dir := diretorioMemoria(t, outro)
	criarMemoria(t, dir, "a", depois)

	executar(t, amb, entradaJSON(t, contrato.EntradaHook{Cwd: outro.Cwd}), EventoSessionEnd)
	fila := lerFila(t, amb)
	if len(fila.Itens) != 1 || fila.Itens[0].Repo != memoria.ChaveRepo(dir) || fila.Itens[0].Raiz != outro.Cwd {
		t.Errorf("fila = %+v", fila)
	}
}

func TestSessionEndUsaTranscript(t *testing.T) {
	amb := ambienteteste.Novo(t)
	projeto := filepath.Join(amb.ConfigDir, "projects", "outro-nome")
	dir := filepath.Join(projeto, "memory")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	criarMemoria(t, dir, "a", depois)
	executar(t, amb, entradaJSON(t, contrato.EntradaHook{TranscriptPath: filepath.Join(projeto, "sessao.jsonl")}), EventoSessionEnd)
	fila := lerFila(t, amb)
	if len(fila.Itens) != 1 || fila.Itens[0].Repo != "outro-nome" || fila.Itens[0].DiretorioMemoria != dir {
		t.Errorf("fila = %+v", fila)
	}
}

func TestSessionEndSemNada(t *testing.T) {
	casos := []struct {
		nome    string
		preparo func(t *testing.T, amb ambiente.Ambiente)
	}{
		{"sem memória", func(t *testing.T, amb ambiente.Ambiente) {}},
		{"memória vazia", func(t *testing.T, amb ambiente.Ambiente) { diretorioMemoria(t, amb) }},
		{"nada novo desde a curadoria", func(t *testing.T, amb ambiente.Ambiente) {
			dir := diretorioMemoria(t, amb)
			criarMemoria(t, dir, "a", antes)
			if err := estado.MarcarCurado(amb, memoria.ChaveRepo(dir), dir, amb.Cwd, marco); err != nil {
				t.Fatal(err)
			}
		}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			amb := ambienteteste.Novo(t)
			c.preparo(t, amb)
			r := executar(t, amb, "{}", EventoSessionEnd)
			if r.saida != "" {
				t.Errorf("saída = %q", r.saida)
			}
			if erros := lerErros(t, amb); erros != "" {
				t.Errorf("erros.log = %q", erros)
			}
			if _, err := os.Stat(filepath.Join(amb.DataDir, estado.ArquivoFila)); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("fila.json não deveria existir: %v", err)
			}
		})
	}
}

func TestSessionEndAtualizaItem(t *testing.T) {
	amb := ambienteteste.Novo(t)
	dir := diretorioMemoria(t, amb)
	criarMemoria(t, dir, "a", depois)
	executar(t, amb, "{}", EventoSessionEnd)
	criarMemoria(t, dir, "b", depois)
	amb.Agora = func() time.Time { return ambienteteste.Agora.Add(time.Hour) }
	executar(t, amb, "{}", EventoSessionEnd)
	fila := lerFila(t, amb)
	if len(fila.Itens) != 1 || fila.Itens[0].Pendentes != 2 || !fila.Itens[0].EnfileiradoEm.Equal(ambienteteste.Agora.Add(time.Hour)) {
		t.Errorf("fila = %+v", fila)
	}
}

func TestSessionEndTravaOcupada(t *testing.T) {
	amb := ambienteteste.Novo(t)
	dir := diretorioMemoria(t, amb)
	criarMemoria(t, dir, "a", depois)
	destravar, err := estado.Travar(amb, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer destravar()
	inicio := time.Now()
	r := executar(t, amb, "{}", EventoSessionEnd)
	if decorrido := time.Since(inicio); decorrido < EsperaTrava || decorrido > 3*time.Second {
		t.Errorf("esperou %v pela trava", decorrido)
	}
	if r.saida != "" {
		t.Errorf("saída = %q", r.saida)
	}
	if erros := lerErros(t, amb); !strings.Contains(erros, "hook session-end: ") {
		t.Errorf("erros.log = %q", erros)
	}
	if fila := lerFila(t, amb); len(fila.Itens) != 0 {
		t.Errorf("fila = %+v", fila)
	}
}

func TestSessionEndErros(t *testing.T) {
	casos := []struct {
		nome    string
		preparo func(t *testing.T, amb *ambiente.Ambiente)
		trecho  string
	}{
		{"curadoria corrompida", func(t *testing.T, amb *ambiente.Ambiente) {
			escreverEstado(t, *amb, estado.ArquivoCuradoria, "{")
		}, estado.ArquivoCuradoria},
		{"fila corrompida", func(t *testing.T, amb *ambiente.Ambiente) {
			escreverEstado(t, *amb, estado.ArquivoFila, "{")
		}, estado.ArquivoFila},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			amb := ambienteteste.Novo(t)
			dir := diretorioMemoria(t, amb)
			criarMemoria(t, dir, "a", depois)
			c.preparo(t, &amb)
			r := executar(t, amb, "{}", EventoSessionEnd)
			if r.saida != "" {
				t.Errorf("saída = %q", r.saida)
			}
			if erros := lerErros(t, amb); !strings.Contains(erros, "hook session-end: ") || !strings.Contains(erros, c.trecho) {
				t.Errorf("erros.log = %q", erros)
			}
		})
	}
}

func TestSessionEndSemDataDir(t *testing.T) {
	amb := ambienteteste.Novo(t)
	dir := diretorioMemoria(t, amb)
	criarMemoria(t, dir, "a", depois)
	amb.DataDir = ""
	r := executar(t, amb, "{}", EventoSessionEnd)
	if r.saida != "" {
		t.Errorf("saída = %q", r.saida)
	}
}

func escreverEstado(t *testing.T, amb ambiente.Ambiente, nome, conteudo string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(amb.DataDir, nome), []byte(conteudo), 0o600); err != nil {
		t.Fatal(err)
	}
}

func enfileirar(t *testing.T, amb ambiente.Ambiente, dir string) {
	t.Helper()
	item := contrato.ItemFila{Repo: memoria.ChaveRepo(dir), DiretorioMemoria: dir, Raiz: amb.Cwd, EnfileiradoEm: ambienteteste.Agora, Pendentes: 1}
	if err := estado.Enfileirar(amb, item); err != nil {
		t.Fatal(err)
	}
}

func decodificarSaida(t *testing.T, saida string) contrato.SaidaHook {
	t.Helper()
	if !strings.HasSuffix(saida, "}\n") || strings.Count(saida, "\n") != 1 {
		t.Errorf("esperava uma linha JSON, veio %q", saida)
	}
	dec := json.NewDecoder(strings.NewReader(saida))
	dec.DisallowUnknownFields()
	var s contrato.SaidaHook
	if err := dec.Decode(&s); err != nil {
		t.Fatalf("saída não é o JSON do SessionStart: %q (%v)", saida, err)
	}
	return s
}

func TestSessionStartAvisa(t *testing.T) {
	amb := ambienteteste.Novo(t)
	dir := diretorioMemoria(t, amb)
	criarMemoria(t, dir, "a", depois)
	criarMemoria(t, dir, "b", depois)
	criarMemoria(t, dir, "c", depois)
	enfileirar(t, amb, dir)

	r := executar(t, amb, entradaJSON(t, contrato.EntradaHook{HookEventName: "SessionStart", Source: "startup"}), EventoSessionStart)
	s := decodificarSaida(t, r.saida)
	espera := contrato.SaidaHook{HookSpecificOutput: contrato.SaidaHookEspecifica{
		HookEventName:     "SessionStart",
		AdditionalContext: "memsift: há 3 memórias novas para curar neste repositório. Quando for conveniente, sugira ao usuário rodar /memsift:curar-memoria.",
	}}
	if s != espera {
		t.Errorf("saída = %+v", s)
	}
	if erros := lerErros(t, amb); erros != "" {
		t.Errorf("erros.log = %q", erros)
	}
	if fila := lerFila(t, amb); len(fila.Itens) != 1 {
		t.Errorf("fila = %+v", fila)
	}
}

func TestSessionStartIgualAoExemploDoContrato(t *testing.T) {
	exemplo, err := os.ReadFile(filepath.Join("..", "..", "testdata", "contrato", "hook_session_start.json"))
	if err != nil {
		t.Fatal(err)
	}
	var s contrato.SaidaHook
	if err := json.Unmarshal(exemplo, &s); err != nil {
		t.Fatal(err)
	}
	if s.HookSpecificOutput.AdditionalContext != Aviso(3) {
		t.Errorf("Aviso(3) = %q, exemplo = %q", Aviso(3), s.HookSpecificOutput.AdditionalContext)
	}
}

func TestAvisoSingular(t *testing.T) {
	if got := Aviso(1); !strings.HasPrefix(got, "memsift: há 1 memória nova para curar neste repositório.") {
		t.Errorf("Aviso(1) = %q", got)
	}
	if got := Aviso(2); !strings.HasPrefix(got, "memsift: há 2 memórias novas para curar") {
		t.Errorf("Aviso(2) = %q", got)
	}
}

func TestSessionStartIndiceGrande(t *testing.T) {
	amb := ambienteteste.Novo(t)
	dir := diretorioMemoria(t, amb)
	criarMemoria(t, dir, "a", depois)
	indice, err := os.ReadFile(filepath.Join("..", "..", "testdata", "autoMemory", "indiceGrande", "memory", "MEMORY.md"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "MEMORY.md"), indice, 0o644); err != nil {
		t.Fatal(err)
	}
	enfileirar(t, amb, dir)

	r := executar(t, amb, "{}", EventoSessionStart)
	s := decodificarSaida(t, r.saida)
	if s.HookSpecificOutput.AdditionalContext != Aviso(1)+avisoIndice {
		t.Errorf("additionalContext = %q", s.HookSpecificOutput.AdditionalContext)
	}
	if !strings.HasSuffix(s.HookSpecificOutput.AdditionalContext, "curar-memoria. O índice MEMORY.md passou do limite de carregamento (200 linhas/25 KB); a curadoria resolve isso.") {
		t.Errorf("frase do índice = %q", s.HookSpecificOutput.AdditionalContext)
	}
}

func TestSessionStartIndicePequeno(t *testing.T) {
	amb := ambienteteste.Novo(t)
	dir := diretorioMemoria(t, amb)
	criarMemoria(t, dir, "a", depois)
	if err := os.WriteFile(filepath.Join(dir, "MEMORY.md"), []byte("- [a](a.md)\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	enfileirar(t, amb, dir)
	r := executar(t, amb, "{}", EventoSessionStart)
	if s := decodificarSaida(t, r.saida); s.HookSpecificOutput.AdditionalContext != Aviso(1) {
		t.Errorf("additionalContext = %q", s.HookSpecificOutput.AdditionalContext)
	}
}

func TestSessionStartSilencioso(t *testing.T) {
	casos := []struct {
		nome    string
		preparo func(t *testing.T, amb ambiente.Ambiente)
	}{
		{"sem fila", func(t *testing.T, amb ambiente.Ambiente) {
			criarMemoria(t, diretorioMemoria(t, amb), "a", depois)
		}},
		{"fila de outro repositório", func(t *testing.T, amb ambiente.Ambiente) {
			criarMemoria(t, diretorioMemoria(t, amb), "a", depois)
			if err := estado.Enfileirar(amb, contrato.ItemFila{Repo: "-outro-repo", Pendentes: 4}); err != nil {
				t.Fatal(err)
			}
		}},
		{"na fila mas sem memória", func(t *testing.T, amb ambiente.Ambiente) {
			dir, _, _ := memoria.LocalizarDiretorio(amb, "", "")
			enfileirar(t, amb, dir)
		}},
		{"sem DataDir", func(t *testing.T, amb ambiente.Ambiente) {}},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			amb := ambienteteste.Novo(t)
			c.preparo(t, amb)
			if c.nome == "sem DataDir" {
				amb.DataDir = ""
			}
			r := executar(t, amb, "{}", EventoSessionStart)
			if r.saida != "" {
				t.Errorf("saída = %q", r.saida)
			}
			if amb.DataDir != "" {
				if erros := lerErros(t, amb); erros != "" {
					t.Errorf("erros.log = %q", erros)
				}
			}
		})
	}
}

func TestSessionStartDesenfileiraSemPendentes(t *testing.T) {
	amb := ambienteteste.Novo(t)
	dir := diretorioMemoria(t, amb)
	criarMemoria(t, dir, "a", antes)
	repo := memoria.ChaveRepo(dir)
	enfileirar(t, amb, dir)
	if err := estado.Enfileirar(amb, contrato.ItemFila{Repo: "-outro-repo", Pendentes: 4}); err != nil {
		t.Fatal(err)
	}
	if err := estado.MarcarCurado(amb, repo, dir, amb.Cwd, marco); err != nil {
		t.Fatal(err)
	}

	r := executar(t, amb, "{}", EventoSessionStart)
	if r.saida != "" {
		t.Errorf("saída = %q", r.saida)
	}
	fila := lerFila(t, amb)
	if len(fila.Itens) != 1 || fila.Itens[0].Repo != "-outro-repo" {
		t.Errorf("fila = %+v", fila)
	}
	if _, err := os.Stat(filepath.Join(amb.DataDir, ".lock")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("trava deveria ter sido liberada: %v", err)
	}
}

func TestSessionStartTravaOcupadaAoDesenfileirar(t *testing.T) {
	amb := ambienteteste.Novo(t)
	dir := diretorioMemoria(t, amb)
	enfileirar(t, amb, dir)
	destravar, err := estado.Travar(amb, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer destravar()
	r := executar(t, amb, "{}", EventoSessionStart)
	if r.saida != "" {
		t.Errorf("saída = %q", r.saida)
	}
	if erros := lerErros(t, amb); !strings.Contains(erros, "hook session-start: ") {
		t.Errorf("erros.log = %q", erros)
	}
	if fila := lerFila(t, amb); len(fila.Itens) != 1 {
		t.Errorf("fila = %+v", fila)
	}
}

func TestSessionStartErros(t *testing.T) {
	casos := []struct {
		nome    string
		arquivo string
	}{
		{"fila corrompida", estado.ArquivoFila},
		{"curadoria corrompida", estado.ArquivoCuradoria},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			amb := ambienteteste.Novo(t)
			dir := diretorioMemoria(t, amb)
			criarMemoria(t, dir, "a", depois)
			enfileirar(t, amb, dir)
			escreverEstado(t, amb, c.arquivo, "{")
			r := executar(t, amb, "{}", EventoSessionStart)
			if r.saida != "" {
				t.Errorf("saída = %q", r.saida)
			}
			if erros := lerErros(t, amb); !strings.Contains(erros, "hook session-start: ") || !strings.Contains(erros, c.arquivo) {
				t.Errorf("erros.log = %q", erros)
			}
		})
	}
}

func TestPreCompact(t *testing.T) {
	amb := ambienteteste.Novo(t)
	r := executar(t, amb, entradaJSON(t, contrato.EntradaHook{HookEventName: "PreCompact", Trigger: "auto"}), EventoPreCompact)
	espera := "Ao resumir esta conversa, preserve numa seção \"Aprendizados da sessão\", com as palavras do usuário quando possível: correções que o usuário fez ao seu trabalho, preferências declaradas, decisões tomadas e seus motivos, e fatos sobre o projeto que não estão no código. Não inclua segredos.\n"
	if r.saida != espera {
		t.Errorf("saída = %q", r.saida)
	}
	if nomes := entradasDataDir(t, amb); len(nomes) > 0 {
		t.Errorf("pre-compact não grava estado, DataDir tem %v", nomes)
	}
}

type escritorQuebrado struct{}

func (escritorQuebrado) Write([]byte) (int, error) { return 0, errors.New("stdout fechado") }

func TestSaidaQuebrada(t *testing.T) {
	for _, evento := range []string{EventoSessionStart, EventoPreCompact} {
		t.Run(evento, func(t *testing.T) {
			amb := ambienteteste.Novo(t)
			dir := diretorioMemoria(t, amb)
			criarMemoria(t, dir, "a", depois)
			enfileirar(t, amb, dir)
			Rodar(amb, []string{evento}, strings.NewReader("{}"), escritorQuebrado{})
			if erros := lerErros(t, amb); !strings.Contains(erros, "hook "+evento+": ") || !strings.Contains(erros, "stdout fechado") {
				t.Errorf("erros.log = %q", erros)
			}
		})
	}
}

type escritorEmPanico struct{}

func (escritorEmPanico) Write([]byte) (int, error) { panic("explodiu") }

func TestPanicoViraErroLog(t *testing.T) {
	amb := ambienteteste.Novo(t)
	Rodar(amb, []string{EventoPreCompact}, strings.NewReader("{}"), escritorEmPanico{})
	if erros := lerErros(t, amb); !strings.Contains(erros, "hook pre-compact: pânico: explodiu") {
		t.Errorf("erros.log = %q", erros)
	}
}
