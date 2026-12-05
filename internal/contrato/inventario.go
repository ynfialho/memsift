package contrato

// Inventario é a saída de `curador inventario` (§4.6).
type Inventario struct {
	ClaudeMD []string          `json:"claude_md"`
	Regras   []RegraInventario `json:"regras"`
	Skills   []SkillInventario `json:"skills"`
}

// RegraInventario é um arquivo de regra encontrado em ConfigDir/rules ou <raiz>/.claude/rules.
type RegraInventario struct {
	Arquivo       string   `json:"arquivo"`
	Escopo        string   `json:"escopo"` // EscopoUsuario ou EscopoProjeto
	Paths         []string `json:"paths"`
	Memsift       bool     `json:"memsift"`
	PrimeiraLinha string   `json:"primeira_linha"`
}

// SkillInventario é um SKILL.md encontrado em ConfigDir/skills ou <raiz>/.claude/skills.
type SkillInventario struct {
	Arquivo   string `json:"arquivo"`
	Escopo    string `json:"escopo"` // EscopoUsuario ou EscopoProjeto
	Nome      string `json:"nome"`
	Descricao string `json:"descricao"`
}

// ResultadoSegredos é a saída de `curador segredos` (§4.7).
type ResultadoSegredos struct {
	Achados []Achado `json:"achados"`
}

// Achado é um possível segredo. Trecho mostra no máximo 4 caracteres e o resto como *.
type Achado struct {
	Regra  string `json:"regra"`
	Linha  int    `json:"linha"`
	Trecho string `json:"trecho"`
}
