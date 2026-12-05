package contrato

import "time"

// Fila é o conteúdo de fila.json (§4.1) e a saída de `curador fila`.
type Fila struct {
	Versao int        `json:"versao"`
	Itens  []ItemFila `json:"itens"`
}

// ItemFila é um repositório com memórias a curar. No máximo um por Repo.
type ItemFila struct {
	Repo             string    `json:"repo"`
	DiretorioMemoria string    `json:"diretorio_memoria"`
	Raiz             string    `json:"raiz"`
	EnfileiradoEm    time.Time `json:"enfileirado_em"`
	Pendentes        int       `json:"pendentes"`
}

// Curadoria é o conteúdo de curadoria.json (§4.2), indexado pela chave do repositório.
type Curadoria struct {
	Versao int                      `json:"versao"`
	Repos  map[string]CuradoriaRepo `json:"repos"`
}

// CuradoriaRepo é a última curadoria de um repositório.
type CuradoriaRepo struct {
	DiretorioMemoria string    `json:"diretorio_memoria"`
	Raiz             string    `json:"raiz"`
	UltimaCuradoria  time.Time `json:"ultima_curadoria"`
}

// ResultadoMarcarCurado é a saída de `curador marcar-curado` (§6).
type ResultadoMarcarCurado struct {
	Repo            string    `json:"repo"`
	UltimaCuradoria time.Time `json:"ultima_curadoria"`
}
