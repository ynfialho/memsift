package contrato

// SaidaVersao é a saída de `curador versao`.
type SaidaVersao struct {
	Versao string `json:"versao"`
}

// SaidaErro é a saída de qualquer comando que falha.
type SaidaErro struct {
	Erro string `json:"erro"`
}

// EntradaHook é o JSON que o Claude Code manda no stdin dos hooks (§5). Ao
// decodificar, não use DisallowUnknownFields: o Claude Code manda outros campos.
// Cwd, se vier preenchido, sempre substitui ambiente.Ambiente.Cwd no hook.
type EntradaHook struct {
	SessionID      string `json:"session_id,omitempty"`
	TranscriptPath string `json:"transcript_path,omitempty"`
	Cwd            string `json:"cwd,omitempty"`
	HookEventName  string `json:"hook_event_name,omitempty"`
	Source         string `json:"source,omitempty"`  // SessionStart
	Trigger        string `json:"trigger,omitempty"` // PreCompact
	Reason         string `json:"reason,omitempty"`  // SessionEnd
}

// SaidaHook é a saída JSON do hook session-start quando há pendentes (§5).
type SaidaHook struct {
	HookSpecificOutput SaidaHookEspecifica `json:"hookSpecificOutput"`
}

// SaidaHookEspecifica é o conteúdo de hookSpecificOutput.
type SaidaHookEspecifica struct {
	HookEventName     string `json:"hookEventName"`
	AdditionalContext string `json:"additionalContext"`
}
