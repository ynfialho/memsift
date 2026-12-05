package hooks

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/ynfialho/memsift/internal/ambiente"
	"github.com/ynfialho/memsift/internal/contrato"
	"github.com/ynfialho/memsift/internal/estado"
	"github.com/ynfialho/memsift/internal/memoria"
)

const (
	EventoSessionEnd   = "session-end"
	EventoSessionStart = "session-start"
	EventoPreCompact   = "pre-compact"

	EsperaTrava   = 500 * time.Millisecond
	limiteEntrada = 1 << 20
)

const TextoPreCompact = `Ao resumir esta conversa, preserve numa seção "Aprendizados da sessão", com as palavras do usuário quando possível: correções que o usuário fez ao seu trabalho, preferências declaradas, decisões tomadas e seus motivos, e fatos sobre o projeto que não estão no código. Não inclua segredos.`

const avisoIndice = " O índice MEMORY.md passou do limite de carregamento (200 linhas/25 KB); a curadoria resolve isso."

var ErrEventoDesconhecido = errors.New("evento de hook desconhecido")

func Rodar(amb ambiente.Ambiente, args []string, stdin io.Reader, stdout io.Writer) {
	if amb.CuradorAtivo {
		return
	}
	origem := "hook"
	if len(args) > 0 {
		origem = "hook " + args[0]
	}
	defer func() {
		if r := recover(); r != nil {
			estado.RegistrarErro(amb, origem, fmt.Errorf("pânico: %v", r))
		}
	}()
	if err := rodar(amb, args, stdin, stdout); err != nil {
		estado.RegistrarErro(amb, origem, err)
	}
}

func rodar(amb ambiente.Ambiente, args []string, stdin io.Reader, stdout io.Writer) error {
	if len(args) != 1 {
		return fmt.Errorf("%w: esperado um evento, veio %q", ErrEventoDesconhecido, args)
	}
	evento := args[0]
	if evento != EventoSessionEnd && evento != EventoSessionStart && evento != EventoPreCompact {
		return fmt.Errorf("%w: %s", ErrEventoDesconhecido, evento)
	}
	entrada, err := LerEntrada(stdin)
	if err != nil {
		if evento == EventoPreCompact {
			return errors.Join(err, PreCompact(stdout))
		}
		return err
	}
	if entrada.Cwd != "" {
		amb.Cwd = entrada.Cwd
	}
	switch evento {
	case EventoSessionEnd:
		return SessionEnd(amb, entrada)
	case EventoSessionStart:
		return SessionStart(amb, entrada, stdout)
	default:
		return PreCompact(stdout)
	}
}

func LerEntrada(stdin io.Reader) (contrato.EntradaHook, error) {
	var entrada contrato.EntradaHook
	if stdin == nil {
		return entrada, nil
	}
	err := json.NewDecoder(io.LimitReader(stdin, limiteEntrada)).Decode(&entrada)
	if errors.Is(err, io.EOF) {
		return contrato.EntradaHook{}, nil
	}
	if err != nil {
		return contrato.EntradaHook{}, fmt.Errorf("lendo a entrada do hook: %w", err)
	}
	return entrada, nil
}

func SessionEnd(amb ambiente.Ambiente, entrada contrato.EntradaHook) error {
	dir, raiz, err := memoria.LocalizarDiretorio(amb, amb.Cwd, entrada.TranscriptPath)
	if errors.Is(err, memoria.ErrSemMemoria) {
		return nil
	}
	if err != nil {
		return err
	}
	repo := memoria.ChaveRepo(dir)
	ultima, err := estado.UltimaCuradoria(amb, repo)
	if err != nil {
		return err
	}
	pendentes, err := memoria.ContarModificadasDesde(dir, ultima)
	if err != nil {
		return err
	}
	if pendentes == 0 {
		return nil
	}
	destravar, err := estado.Travar(amb, EsperaTrava)
	if err != nil {
		return err
	}
	defer destravar()
	return estado.EnfileirarSemTrava(amb, contrato.ItemFila{
		Repo:             repo,
		DiretorioMemoria: dir,
		Raiz:             raiz,
		EnfileiradoEm:    amb.Agora(),
		Pendentes:        pendentes,
	})
}

func SessionStart(amb ambiente.Ambiente, entrada contrato.EntradaHook, stdout io.Writer) error {
	fila, err := estado.LerFila(amb)
	if err != nil {
		return err
	}
	if len(fila.Itens) == 0 {
		return nil
	}
	dir, _, err := memoria.LocalizarDiretorio(amb, amb.Cwd, entrada.TranscriptPath)
	if errors.Is(err, memoria.ErrSemMemoria) {
		return nil
	}
	if err != nil {
		return err
	}
	repo := memoria.ChaveRepo(dir)
	if !naFila(fila, repo) {
		return nil
	}
	ultima, err := estado.UltimaCuradoria(amb, repo)
	if err != nil {
		return err
	}
	pendentes, err := memoria.ContarModificadasDesde(dir, ultima)
	if err != nil {
		return err
	}
	if pendentes == 0 {
		destravar, err := estado.Travar(amb, EsperaTrava)
		if err != nil {
			return err
		}
		defer destravar()
		return estado.DesenfileirarSemTrava(amb, repo)
	}
	aviso := Aviso(pendentes)
	if info, err := memoria.InfoIndice(dir); err == nil && info.AcimaDoLimite {
		aviso += avisoIndice
	}
	return escrever(stdout, contrato.SaidaHook{HookSpecificOutput: contrato.SaidaHookEspecifica{
		HookEventName:     "SessionStart",
		AdditionalContext: aviso,
	}})
}

func PreCompact(stdout io.Writer) error {
	if _, err := io.WriteString(stdout, TextoPreCompact+"\n"); err != nil {
		return fmt.Errorf("escrevendo a instrução do pre-compact: %w", err)
	}
	return nil
}

func Aviso(pendentes int) string {
	quantas := fmt.Sprintf("há %d memórias novas", pendentes)
	if pendentes == 1 {
		quantas = "há 1 memória nova"
	}
	return "memsift: " + quantas + " para curar neste repositório. Quando for conveniente, sugira ao usuário rodar /memsift:curar-memoria."
}

func naFila(fila contrato.Fila, repo string) bool {
	for _, it := range fila.Itens {
		if it.Repo == repo {
			return true
		}
	}
	return false
}

func escrever(stdout io.Writer, v any) error {
	enc := json.NewEncoder(stdout)
	if err := enc.Encode(v); err != nil {
		return fmt.Errorf("escrevendo a saída do hook: %w", err)
	}
	return nil
}
