package contrato

import "time"

// Memoria é uma memória do auto memory como os comandos a devolvem (§4.3).
type Memoria struct {
	Arquivo         string    `json:"arquivo"`
	NomeArquivo     string    `json:"nome_arquivo"`
	Titulo          string    `json:"titulo"`
	Descricao       string    `json:"descricao"`
	Tipo            string    `json:"tipo"`
	Modificado      time.Time `json:"modificado"`
	FonteModificado string    `json:"fonte_modificado"` // FonteMetadataModified, FonteModified ou FonteMtime
	Corpo           string    `json:"corpo"`
	Avisos          []string  `json:"avisos"`
}

// InfoIndice descreve o MEMORY.md de um diretório de memória.
// AcimaDoLimite = Linhas > LimiteIndiceLinhas ou Bytes > LimiteIndiceBytes.
type InfoIndice struct {
	Linhas        int  `json:"linhas"`
	Bytes         int  `json:"bytes"`
	AcimaDoLimite bool `json:"acima_do_limite"`
}

// Pendentes é a saída de `curador pendentes` (§4.4).
type Pendentes struct {
	Repo             string     `json:"repo"`
	DiretorioMemoria string     `json:"diretorio_memoria"`
	Raiz             string     `json:"raiz"`
	UltimaCuradoria  *time.Time `json:"ultima_curadoria"` // nil (null) se nunca curou
	Indice           InfoIndice `json:"indice"`
	Memorias         []Memoria  `json:"memorias"`
	Avisos           []string   `json:"avisos"`
}

// ListaMemorias é a saída de `curador memorias [--todos]` (§4.5).
type ListaMemorias struct {
	Repos []RepoResumo `json:"repos"`
}

// RepoResumo resume as memórias de um repositório, sem o corpo.
type RepoResumo struct {
	Repo             string          `json:"repo"`
	DiretorioMemoria string          `json:"diretorio_memoria"`
	Memorias         []MemoriaResumo `json:"memorias"`
}

// MemoriaResumo é uma memória sem corpo, para economizar tokens.
type MemoriaResumo struct {
	Arquivo   string `json:"arquivo"`
	Titulo    string `json:"titulo"`
	Descricao string `json:"descricao"`
	Tipo      string `json:"tipo"`
}
