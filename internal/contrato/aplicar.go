package contrato

import (
	"encoding/json"
	"time"
)

// Plano é a entrada de `curador aplicar` (§4.8).
type Plano struct {
	Versao           int       `json:"versao"`
	Repo             string    `json:"repo"`
	DiretorioMemoria string    `json:"diretorio_memoria"`
	Raiz             string    `json:"raiz"`
	Decisoes         []Decisao `json:"decisoes"`
	Finalizar        bool      `json:"finalizar"`
}

// Decisao diz para onde vai uma memória.
type Decisao struct {
	Memoria        string      `json:"memoria"`
	Nivel          string      `json:"nivel"`
	Motivo         string      `json:"motivo"`
	Slug           string      `json:"slug"`
	Conteudo       string      `json:"conteudo"`
	Descricao      string      `json:"descricao"`
	Paths          []string    `json:"paths"`
	Condicao       string      `json:"condicao"`
	Evidencia      []Evidencia `json:"evidencia"`
	Conceito       string      `json:"conceito"`
	Confirmado     bool        `json:"confirmado"`
	ManterOriginal bool        `json:"manter_original"`
}

// Evidencia é uma memória de outro (ou do mesmo) repositório que sustenta a decisão.
type Evidencia struct {
	Repo    string `json:"repo"`
	Memoria string `json:"memoria"`
}

// ResultadoAplicar é a saída de `curador aplicar` (§4.9).
type ResultadoAplicar struct {
	Aplicadas []Aplicada    `json:"aplicadas"`
	Erros     []ErroDecisao `json:"erros"`
	Indice    InfoIndice    `json:"indice"`
}

// Aplicada é uma decisão já escrita e registrada.
type Aplicada struct {
	ID      string `json:"id"`
	Memoria string `json:"memoria"`
	Nivel   string `json:"nivel"`
	Destino string `json:"destino"`
}

// ErroDecisao é uma decisão recusada na validação; Indice é a posição em Plano.Decisoes.
type ErroDecisao struct {
	Indice  int    `json:"indice"`
	Memoria string `json:"memoria"`
	Erro    string `json:"erro"`
}

// LinhaRegistro é uma linha de registro.jsonl (§4.10). Tipo é RegistroDecisao
// ou RegistroDesfazer; a linha "desfazer" usa só Tipo, ID, Em e Alvo, e a
// linha "decisao" usa todos os campos menos Alvo (ver MarshalJSON).
type LinhaRegistro struct {
	Tipo                string          `json:"tipo"`
	ID                  string          `json:"id"`
	Em                  time.Time       `json:"em"`
	Repo                string          `json:"repo,omitempty"`
	Memoria             string          `json:"memoria,omitempty"`
	Nivel               string          `json:"nivel,omitempty"`
	Motivo              string          `json:"motivo,omitempty"`
	Destino             string          `json:"destino,omitempty"`
	Criados             []ArquivoCriado `json:"criados,omitempty"`
	Alterados           []ArquivoBackup `json:"alterados,omitempty"`
	Removidos           []ArquivoBackup `json:"removidos,omitempty"`
	LinhaIndiceRemovida string          `json:"linha_indice_removida,omitempty"`
	Conceito            string          `json:"conceito,omitempty"`
	Alvo                string          `json:"alvo,omitempty"` // id da decisão desfeita
}

type linhaDecisao struct {
	Tipo                string          `json:"tipo"`
	ID                  string          `json:"id"`
	Em                  time.Time       `json:"em"`
	Repo                string          `json:"repo"`
	Memoria             string          `json:"memoria"`
	Nivel               string          `json:"nivel"`
	Motivo              string          `json:"motivo"`
	Destino             string          `json:"destino"`
	Criados             []ArquivoCriado `json:"criados"`
	Alterados           []ArquivoBackup `json:"alterados"`
	Removidos           []ArquivoBackup `json:"removidos"`
	LinhaIndiceRemovida string          `json:"linha_indice_removida"`
	Conceito            string          `json:"conceito"`
}

type linhaDesfazer struct {
	Tipo string    `json:"tipo"`
	ID   string    `json:"id"`
	Em   time.Time `json:"em"`
	Alvo string    `json:"alvo"`
}

// MarshalJSON grava cada tipo de linha com exatamente os campos do contrato:
// a linha "desfazer" leva tipo, id, em e alvo; as demais levam todos os campos
// de decisão (listas vazias como [], nunca null).
func (l LinhaRegistro) MarshalJSON() ([]byte, error) {
	if l.Tipo == RegistroDesfazer {
		return json.Marshal(linhaDesfazer{Tipo: l.Tipo, ID: l.ID, Em: l.Em, Alvo: l.Alvo})
	}
	d := linhaDecisao{
		Tipo: l.Tipo, ID: l.ID, Em: l.Em, Repo: l.Repo, Memoria: l.Memoria,
		Nivel: l.Nivel, Motivo: l.Motivo, Destino: l.Destino,
		Criados: l.Criados, Alterados: l.Alterados, Removidos: l.Removidos,
		LinhaIndiceRemovida: l.LinhaIndiceRemovida, Conceito: l.Conceito,
	}
	if d.Criados == nil {
		d.Criados = []ArquivoCriado{}
	}
	if d.Alterados == nil {
		d.Alterados = []ArquivoBackup{}
	}
	if d.Removidos == nil {
		d.Removidos = []ArquivoBackup{}
	}
	return json.Marshal(d)
}

// ArquivoCriado é um arquivo que a decisão criou, com o sha256 do conteúdo escrito.
type ArquivoCriado struct {
	Arquivo string `json:"arquivo"`
	Sha256  string `json:"sha256"`
}

// ArquivoBackup é um arquivo alterado ou removido e onde está a cópia anterior.
type ArquivoBackup struct {
	Arquivo string `json:"arquivo"`
	Backup  string `json:"backup"`
}

// ResultadoDesfazer é a saída de `curador desfazer` (§6).
type ResultadoDesfazer struct {
	Desfeito    string   `json:"desfeito"`
	Restaurados []string `json:"restaurados"`
	Apagados    []string `json:"apagados"`
}
