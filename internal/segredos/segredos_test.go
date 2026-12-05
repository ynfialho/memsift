package segredos

import (
	"reflect"
	"strings"
	"testing"

	"github.com/ynfialho/memsift/internal/contrato"
)

func rep(s string, n int) string { return strings.Repeat(s, n) }

func regrasDe(achados []contrato.Achado) []string {
	var r []string
	for _, a := range achados {
		r = append(r, a.Regra)
	}
	return r
}

func TestRegras(t *testing.T) {
	jwtParte := rep("a", 10)
	casos := []struct {
		nome  string
		texto string
		quer  []string
	}{
		{"aws positivo", "chave " + "AKIA" + rep("A", 16) + " fim", []string{"aws-access-key"}},
		{"aws curto", "AKIA" + rep("A", 15), nil},
		{"aws minúsculas", "AKIA" + rep("a", 16), nil},
		{"github ghp", "ghp" + "_" + rep("a", 36), []string{"github-token"}},
		{"github ghs", "ghs" + "_" + rep("Z", 40), []string{"github-token"}},
		{"github pat", "github" + "_pat_" + rep("a", 22), []string{"github-token"}},
		{"github curto", "ghp" + "_" + rep("a", 35), nil},
		{"github prefixo inválido", "ghx" + "_" + rep("a", 36), nil},
		{"github pat curto", "github" + "_pat_" + rep("a", 21), nil},
		{"anthropic", "sk-" + "ant-api03-" + rep("a", 20), []string{"anthropic-key"}},
		{"anthropic curto", "sk-" + "ant-" + rep("a", 19), nil},
		{"anthropic com sk- dentro", "sk-" + "ant-" + rep("a", 20) + "-sk-" + rep("b", 20), []string{"anthropic-key"}},
		{"openai", "sk-" + rep("a", 20), []string{"openai-key"}},
		{"openai proj", "sk-" + "proj-" + rep("a", 20), []string{"openai-key"}},
		{"openai curto", "sk-" + rep("a", 19), nil},
		{"openai depois de anthropic", "sk-" + "ant-" + rep("a", 20) + " sk-" + rep("b", 20), []string{"anthropic-key", "openai-key"}},
		{"slack", "xoxb" + "-" + rep("1", 10), []string{"slack-token"}},
		{"slack curto", "xoxb" + "-" + rep("1", 9), nil},
		{"slack tipo inválido", "xoxz" + "-" + rep("1", 10), nil},
		{"google", "AIza" + rep("B", 35), []string{"google-api-key"}},
		{"google curto", "AIza" + rep("B", 34), nil},
		{"chave privada", "-----" + "BEGIN RSA PRIVATE KEY" + "-----", []string{"chave-privada"}},
		{"chave privada openssh", "-----" + "BEGIN PRIVATE KEY" + "-----", []string{"chave-privada"}},
		{"chave pública", "-----" + "BEGIN PUBLIC KEY" + "-----", nil},
		{"jwt", "ey" + "J" + jwtParte + ".ey" + "J" + jwtParte + "." + jwtParte, []string{"jwt"}},
		{"jwt curto", "ey" + "J" + jwtParte + ".ey" + "J" + jwtParte + "." + rep("a", 9), nil},
		{"url com senha", "postgres://user" + ":" + "hunter2@db:5432/x", []string{"url-com-senha"}},
		{"url github", "https://github.com/x/y", nil},
		{"url com senha vazia", "https://user" + ":@host/x", nil},
		{"url com porta", "http://localhost:8080/x", nil},
		{"url com usuário sem senha", "ssh://git@github.com/x", nil},
		{"atribuição senha", "senha = " + rep("x", 8), []string{"atribuicao-generica"}},
		{"atribuição maiúscula aspas", `PASSWORD: "` + rep("x", 8) + `"`, []string{"atribuicao-generica"}},
		{"atribuição api_key", "api_key=" + rep("x", 8), []string{"atribuicao-generica"}},
		{"atribuição apikey", "apikey=" + rep("x", 8), []string{"atribuicao-generica"}},
		{"atribuição curta", "token=" + rep("x", 7), nil},
		{"senha em prosa", "a senha fica no cofre", nil},
		{"texto comum", "use sql.NullString para colunas anuláveis", nil},
		{"vazio", "", nil},
	}
	for _, c := range casos {
		t.Run(c.nome, func(t *testing.T) {
			if got := regrasDe(Varrer(c.texto)); !reflect.DeepEqual(got, c.quer) {
				t.Errorf("regras = %v, quero %v", got, c.quer)
			}
		})
	}
}

func TestDuasRegrasNoMesmoTrecho(t *testing.T) {
	got := regrasDe(Varrer("token=" + "ghp" + "_" + rep("a", 36)))
	quer := []string{"atribuicao-generica", "github-token"}
	if !reflect.DeepEqual(got, quer) {
		t.Errorf("regras = %v, quero %v", got, quer)
	}
}

func TestOrdemLinhaEDepoisRegra(t *testing.T) {
	aws := "AKIA" + rep("A", 16)
	slack := "xoxb" + "-" + rep("1", 10)
	texto := "nada\n" + slack + " " + aws + "\r\n\n" + aws + " " + aws
	got := Varrer(texto)
	quer := []contrato.Achado{
		{Regra: "aws-access-key", Linha: 2, Trecho: "AKIA" + rep("*", 16)},
		{Regra: "slack-token", Linha: 2, Trecho: "xoxb" + rep("*", 11)},
		{Regra: "aws-access-key", Linha: 4, Trecho: "AKIA" + rep("*", 16)},
		{Regra: "aws-access-key", Linha: 4, Trecho: "AKIA" + rep("*", 16)},
	}
	if !reflect.DeepEqual(got, quer) {
		t.Errorf("achados = %+v\nquero %+v", got, quer)
	}
}

func TestOrdemDentroDaRegraPelaPosicao(t *testing.T) {
	a := "token=" + rep("a", 8)
	b := "secret=" + rep("b", 8)
	got := Varrer(b + " " + a)
	if len(got) != 2 || got[0].Trecho != "secr"+rep("*", 11) || got[1].Trecho != "toke"+rep("*", 10) {
		t.Errorf("achados = %+v", got)
	}
}

func TestTrechoNuncaTemSegredoInteiro(t *testing.T) {
	segredos := []string{
		"AKIA" + rep("Q", 16),
		"ghp" + "_" + rep("q", 36),
		"sk-" + "ant-" + rep("q", 20),
		"sk-" + rep("q", 20),
		"xoxp" + "-" + rep("q", 10),
		"AIza" + rep("q", 35),
		"senha: " + rep("ç", 8),
	}
	for _, s := range segredos {
		achados := Varrer(s)
		if len(achados) == 0 {
			t.Fatalf("%q sem achados", s)
		}
		for _, a := range achados {
			if strings.Contains(a.Trecho, s) || len([]rune(a.Trecho)) < 5 {
				t.Errorf("trecho %q de %q", a.Trecho, s)
			}
			visivel := strings.TrimRight(a.Trecho, "*")
			if len([]rune(visivel)) > 4 {
				t.Errorf("trecho %q mostra mais de 4 caracteres", a.Trecho)
			}
		}
	}
}

func TestVarrerSemAchadosNaoEhNil(t *testing.T) {
	if got := Varrer("nada aqui"); got == nil || len(got) != 0 {
		t.Errorf("Varrer = %#v", got)
	}
}

func TestMascarar(t *testing.T) {
	casos := map[string]string{
		"":       "",
		"abc":    "***",
		"abcd":   "****",
		"abcde":  "abcd*",
		"çãõéüx": "çãõé**",
	}
	for entrada, quer := range casos {
		if got := mascarar(entrada); got != quer {
			t.Errorf("mascarar(%q) = %q, quero %q", entrada, got, quer)
		}
	}
}

func TestDentroDeAlgum(t *testing.T) {
	intervalos := [][]int{{5, 10}}
	casos := []struct {
		pos  []int
		quer bool
	}{
		{[]int{5, 10}, true},
		{[]int{6, 9}, true},
		{[]int{4, 10}, false},
		{[]int{5, 11}, false},
		{[]int{0, 3}, false},
	}
	for _, c := range casos {
		if got := dentroDeAlgum(c.pos, intervalos); got != c.quer {
			t.Errorf("dentroDeAlgum(%v) = %v, quero %v", c.pos, got, c.quer)
		}
	}
}

func TestOpenAIDentroDeAnthropicIndependeDaOrdem(t *testing.T) {
	antes := regras
	t.Cleanup(func() { regras = antes })
	invertidas := append([]regra(nil), antes...)
	for i, j := 0, len(invertidas)-1; i < j; i, j = i+1, j-1 {
		invertidas[i], invertidas[j] = invertidas[j], invertidas[i]
	}
	regras = invertidas
	got := regrasDe(Varrer("sk-" + "ant-" + rep("a", 20) + "-sk-" + rep("b", 20)))
	if !reflect.DeepEqual(got, []string{"anthropic-key"}) {
		t.Errorf("regras = %v", got)
	}
}
