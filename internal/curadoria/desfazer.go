package curadoria

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/ynfialho/memsift/internal/ambiente"
	"github.com/ynfialho/memsift/internal/contrato"
	"github.com/ynfialho/memsift/internal/estado"
	"github.com/ynfialho/memsift/internal/memoria"
)

func Desfazer(amb ambiente.Ambiente, id string, forcar bool) (contrato.ResultadoDesfazer, error) {
	res := contrato.ResultadoDesfazer{Desfeito: id, Restaurados: []string{}, Apagados: []string{}}
	destravar, err := estado.Travar(amb, esperaTrava)
	if err != nil {
		return res, err
	}
	defer destravar()

	registro, err := estado.LerRegistro(amb)
	if err != nil {
		return res, err
	}
	var alvo *contrato.LinhaRegistro
	for i := range registro {
		l := registro[i]
		switch {
		case l.Tipo == contrato.RegistroDesfazer && l.Alvo == id:
			return res, entrada("decisão %s já foi desfeita", id)
		case l.Tipo == contrato.RegistroDecisao && l.ID == id:
			alvo = &registro[i]
		}
	}
	if alvo == nil {
		return res, entrada("decisão %s não encontrada no registro", id)
	}

	presentes, err := conferirAntes(*alvo, forcar)
	if err != nil {
		return res, err
	}

	for _, c := range alvo.Criados {
		if !presentes[c.Arquivo] {
			continue
		}
		if err := os.Remove(c.Arquivo); err != nil {
			return res, fmt.Errorf("apagando %s: %w", c.Arquivo, err)
		}
		res.Apagados = append(res.Apagados, c.Arquivo)
		limparPastaSkill(amb, c.Arquivo)
	}
	for _, b := range append(append([]contrato.ArquivoBackup{}, alvo.Alterados...), alvo.Removidos...) {
		if err := restaurarAtomico(b.Backup, b.Arquivo); err != nil {
			return res, err
		}
		res.Restaurados = append(res.Restaurados, b.Arquivo)
	}
	if alvo.LinhaIndiceRemovida != "" && len(alvo.Removidos) > 0 {
		dir := filepath.Dir(alvo.Removidos[0].Arquivo)
		if err := memoria.AcrescentarAoIndice(dir, alvo.LinhaIndiceRemovida); err != nil {
			return res, err
		}
	}
	linha := contrato.LinhaRegistro{
		Tipo: contrato.RegistroDesfazer, ID: estado.NovoID(amb), Em: amb.Agora().UTC(), Alvo: id,
	}
	if err := estado.AcrescentarRegistroSemTrava(amb, linha); err != nil {
		return res, err
	}
	return res, nil
}

func conferirAntes(alvo contrato.LinhaRegistro, forcar bool) (map[string]bool, error) {
	presentes := map[string]bool{}
	for _, c := range alvo.Criados {
		soma, err := sha256Arquivo(c.Arquivo)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("lendo %s: %w", c.Arquivo, err)
		}
		if soma != c.Sha256 && !forcar {
			return nil, entrada("%s foi alterado depois de criado; use --forcar para apagar mesmo assim", c.Arquivo)
		}
		presentes[c.Arquivo] = true
	}
	for _, r := range alvo.Removidos {
		if _, err := os.Lstat(r.Arquivo); err == nil && !forcar {
			return nil, entrada("%s foi recriado depois de removido; use --forcar para sobrescrever", r.Arquivo)
		}
	}
	for _, b := range append(append([]contrato.ArquivoBackup{}, alvo.Alterados...), alvo.Removidos...) {
		if _, err := os.Stat(b.Backup); err != nil {
			return nil, fmt.Errorf("backup de %s indisponível: %w", b.Arquivo, err)
		}
	}
	return presentes, nil
}

func limparPastaSkill(amb ambiente.Ambiente, arquivo string) {
	if filepath.Base(arquivo) != "SKILL.md" {
		return
	}
	pasta := filepath.Dir(arquivo)
	if filepath.Clean(filepath.Dir(pasta)) == filepath.Join(amb.ConfigDir, "skills") {
		_ = os.Remove(pasta)
	}
}
