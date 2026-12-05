package curadoria

import (
	"os"
	"strings"
	"testing"

	"github.com/ynfialho/memsift/internal/contrato"
	"github.com/ynfialho/memsift/internal/estado"
)

func aplicarUma(t *testing.T, c *cenario, d contrato.Decisao) string {
	t.Helper()
	res, err := Aplicar(c.amb, c.plano(d))
	if err != nil || len(res.Erros) > 0 || len(res.Aplicadas) != 1 {
		t.Fatalf("Aplicar = %+v, %v", res, err)
	}
	return res.Aplicadas[0].ID
}

func TestDesfazerDuasVezes(t *testing.T) {
	c := novoCenario(t)
	id := aplicarUma(t, c, c.decisaoBase(contrato.NivelGlobal))
	res, err := Desfazer(c.amb, id, false)
	if err != nil || res.Desfeito != id || len(res.Apagados) != 1 || len(res.Restaurados) != 1 {
		t.Fatalf("Desfazer = %+v, %v", res, err)
	}
	registro, _ := estado.LerRegistro(c.amb)
	if ultima := registro[len(registro)-1]; ultima.Tipo != contrato.RegistroDesfazer || ultima.Alvo != id {
		t.Errorf("última linha = %+v", ultima)
	}
	_, err = Desfazer(c.amb, id, false)
	if !EhEntrada(err) || !strings.Contains(err.Error(), "já foi desfeita") {
		t.Errorf("segunda vez: %v", err)
	}
	if _, err := Desfazer(c.amb, "nao-existe", false); !EhEntrada(err) {
		t.Errorf("id desconhecido: %v", err)
	}
}

func TestDesfazerArquivoEditado(t *testing.T) {
	c := novoCenario(t)
	d := c.decisaoBase(contrato.NivelGlobal)
	id := aplicarUma(t, c, d)
	destino := DestinoDe(c.amb, c.plano(d), d)
	antes := c.arvore()
	escrever(t, destino, lerTexto(t, destino)+"editado\n")
	editado := c.arvore()

	_, err := Desfazer(c.amb, id, false)
	if !EhEntrada(err) || !strings.Contains(err.Error(), destino) {
		t.Fatalf("esperava erro de entrada citando %s, veio %v", destino, err)
	}
	igual(t, editado, c.arvore())

	if _, err := Desfazer(c.amb, id, true); err != nil {
		t.Fatalf("com --forcar: %v", err)
	}
	if existe(destino) || !existe(c.mem("perfil-usuario.md")) {
		t.Error("forçar deveria apagar a regra e restaurar a memória")
	}
	_ = antes
}

func TestDesfazerOrigemRecriada(t *testing.T) {
	c := novoCenario(t)
	id := aplicarUma(t, c, c.decisaoBase(contrato.NivelGlobal))
	escrever(t, c.mem("perfil-usuario.md"), "outra coisa\n")
	antes := c.arvore()
	if _, err := Desfazer(c.amb, id, false); !EhEntrada(err) || !strings.Contains(err.Error(), "recriado") {
		t.Fatalf("esperava erro de recriado, veio %v", err)
	}
	igual(t, antes, c.arvore())
	if _, err := Desfazer(c.amb, id, true); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(lerTexto(t, c.mem("perfil-usuario.md")), "Engenheira") {
		t.Error("original não foi restaurado")
	}
}

func TestDesfazerDestinoJaApagado(t *testing.T) {
	c := novoCenario(t)
	d := c.decisaoBase(contrato.NivelGlobal)
	id := aplicarUma(t, c, d)
	if err := os.Remove(DestinoDe(c.amb, c.plano(d), d)); err != nil {
		t.Fatal(err)
	}
	res, err := Desfazer(c.amb, id, false)
	if err != nil || len(res.Apagados) != 0 || len(res.Restaurados) != 1 {
		t.Fatalf("Desfazer = %+v, %v", res, err)
	}
}

func TestDesfazerSemBackup(t *testing.T) {
	c := novoCenario(t)
	id := aplicarUma(t, c, c.decisaoBase(contrato.NivelGlobal))
	if err := os.RemoveAll(c.amb.DataDir + "/backups"); err != nil {
		t.Fatal(err)
	}
	antes := c.arvore()
	if _, err := Desfazer(c.amb, id, false); err == nil || EhEntrada(err) {
		t.Fatalf("esperava erro de estado, veio %v", err)
	}
	igual(t, antes, c.arvore())
}
