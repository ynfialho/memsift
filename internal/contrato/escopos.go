package contrato

import "time"

// Escopos é a saída de `curador escopos [--todos]` (§4.12).
type Escopos struct {
	Repositorio      RepositorioEscopo `json:"repositorio"`
	ParteRepositorio []ItemEscopo      `json:"parte_repositorio"`
	SituacaoParecida []ItemEscopo      `json:"situacao_parecida"`
	Skill            []SkillEscopo     `json:"skill"`
	Global           []ItemGlobal      `json:"global"`
	DecisoesRecentes []LinhaRegistro   `json:"decisoes_recentes"` // até 20 decisões não desfeitas, mais recente primeiro
}

// RepositorioEscopo resume o auto memory do repositório atual.
type RepositorioEscopo struct {
	Repo             string     `json:"repo"`
	DiretorioMemoria string     `json:"diretorio_memoria"`
	Memorias         int        `json:"memorias"`
	Indice           InfoIndice `json:"indice"`
}

// ItemEscopo é uma regra criada pelo memsift nos níveis parte_repositorio e situacao_parecida.
type ItemEscopo struct {
	ID      string   `json:"id"`
	Arquivo string   `json:"arquivo"`
	Paths   []string `json:"paths"`
	Resumo  string   `json:"resumo"`
}

// ItemGlobal é uma regra global criada pelo memsift (sem paths).
type ItemGlobal struct {
	ID      string `json:"id"`
	Arquivo string `json:"arquivo"`
	Resumo  string `json:"resumo"`
}

// SkillEscopo é uma skill criada pelo memsift.
type SkillEscopo struct {
	ID        string `json:"id"`
	Arquivo   string `json:"arquivo"`
	Nome      string `json:"nome"`
	Descricao string `json:"descricao"`
}

// Avistamentos é o conteúdo de avistamentos.json (§4.13).
type Avistamentos struct {
	Versao    int        `json:"versao"`
	Conceitos []Conceito `json:"conceitos"`
}

// ListaConceitos é a saída de `curador avistamentos listar` (§6).
type ListaConceitos struct {
	Conceitos []Conceito `json:"conceitos"`
}

// Conceito é uma ideia vista em um ou mais repositórios.
type Conceito struct {
	ID          string       `json:"id"`
	Resumo      string       `json:"resumo"`
	Ocorrencias []Ocorrencia `json:"ocorrencias"`
	Promovido   *Promocao    `json:"promovido"`   // null até `aplicar` executar uma decisão com este conceito
	RecusadoEm  *time.Time   `json:"recusado_em"` // null até `avistamentos recusar`
}

// Ocorrencia é uma memória em que o conceito apareceu.
type Ocorrencia struct {
	Repo    string    `json:"repo"`
	Memoria string    `json:"memoria"`
	Em      time.Time `json:"em"`
}

// Promocao registra a decisão que promoveu o conceito.
type Promocao struct {
	Decisao string    `json:"decisao"`
	Nivel   string    `json:"nivel"`
	Em      time.Time `json:"em"`
}
