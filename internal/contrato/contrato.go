// Package contrato espelha em Go os formatos JSON de docs/CONTRATOS.md (§4, e
// as saídas das §5 e §6). As tags json são idênticas aos nomes do contrato.
//
// Listas que o contrato mostra como [] devem ser gravadas como slices vazios,
// não nil, para não virarem null no JSON.
package contrato

// VersaoFormato é o valor do campo "versao" de todo arquivo de estado e do plano.
const VersaoFormato = 1

// Níveis de escopo de uma decisão (campo "nivel").
const (
	NivelDescartar        = "descartar"
	NivelRepositorio      = "repositorio"
	NivelParteRepositorio = "parte_repositorio"
	NivelSituacaoParecida = "situacao_parecida"
	NivelSkill            = "skill"
	NivelGlobal           = "global"
)

// Niveis lista todos os níveis válidos, do mais restrito ao mais amplo.
var Niveis = []string{
	NivelDescartar,
	NivelRepositorio,
	NivelParteRepositorio,
	NivelSituacaoParecida,
	NivelSkill,
	NivelGlobal,
}

// Códigos de saída do curador (CONTRATOS §6).
const (
	SaidaOK              = 0 // ok
	SaidaNegativa        = 1 // resultado negativo esperado (ex.: segredos achou algo)
	SaidaInvalida        = 2 // entrada inválida ou validação recusada
	SaidaNaoImplementado = 3 // subcomando ainda não implementado
	SaidaErroEstado      = 4 // erro de disco, estado ou trava
)

// Origem do campo "modificado" de uma memória (campo "fonte_modificado").
const (
	FonteMetadataModified = "metadata.modified"
	FonteModified         = "modified"
	FonteMtime            = "mtime"
)

// Tipos de linha do registro.jsonl (campo "tipo").
const (
	RegistroDecisao  = "decisao"
	RegistroDesfazer = "desfazer"
)

// Escopos do inventário (campo "escopo").
const (
	EscopoUsuario = "usuario"
	EscopoProjeto = "projeto"
)

// Limites de carregamento do MEMORY.md pelo Claude Code.
const (
	LimiteIndiceLinhas = 200
	LimiteIndiceBytes  = 25600
)
