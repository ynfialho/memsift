---
name: memoria-escopos
description: Mostra os aprendizados curados pelo memsift em cada nível de escopo e permite desfazer, mover ou apagar. Use quando o usuário quiser ver, revisar ou desfazer o que foi curado.
disable-model-invocation: true
allowed-tools: Bash(curador *) Read
---

# Escopos da memória

## Papel e limites

Você mostra o que o memsift curou e executa o que o usuário pedir, sempre pelo `curador`. Nunca use Write, Edit ou comandos de shell para criar, mudar ou apagar memórias, regras, skills, `MEMORY.md` ou `CLAUDE.md`. Toda chamada ao `curador` leva `--data "${CLAUDE_PLUGIN_DATA}"`, sem exceção.

## Passo 1 — Coletar

```bash
curador --data "${CLAUDE_PLUGIN_DATA}" escopos
```

Use `escopos --todos` se o usuário pedir tudo, de todos os repositórios.

- Se o shell disser que `curador` não existe: diga que o executável `curador` precisa estar instalado e no `PATH` (instruções no README do memsift) e pare.
- Se sair com código diferente de 0: mostre o `erro` do JSON e pare.

## Passo 2 — Mostrar

Uma seção por nível, nesta ordem, pulando os vazios:

- **Repositório:** só a contagem (`repositorio.memorias`) e o tamanho do índice (`indice.linhas` linhas, `indice.bytes` bytes). Se `acima_do_limite`, avise que o `MEMORY.md` passou do que o Claude Code carrega e sugira `/memsift:curar-memoria`.
- **Parte do repositório**, **Situação parecida**, **Global:** tabela com id curto (os 4 caracteres depois do `-`), `resumo` e onde carrega (os `paths`, ou "sempre" no global).
- **Skill:** tabela com id curto, `nome` e `descricao`.

Depois, **Decisões recentes** (`decisoes_recentes`, mais recente primeiro): id curto, memória (`memoria`, só o nome do arquivo), nível e destino.

Se tudo estiver vazio, diga que o memsift ainda não curou nada e sugira `/memsift:curar-memoria`. Termine perguntando se o usuário quer desfazer, mover ou apagar algo.

## Passo 3 — Ações

Antes de executar qualquer ação, diga exatamente o que vai acontecer e espere o sim do usuário. Aceite o id curto, mas use o id completo nos comandos; se o id curto casar com mais de uma decisão, pergunte qual.

### Desfazer

```bash
curador --data "${CLAUDE_PLUGIN_DATA}" desfazer <id>
```

- Código 0: mostre `restaurados` e `apagados`.
- Código 2 porque um arquivo criado pela decisão foi editado depois: mostre qual arquivo e avise que forçar apaga essas edições. Só com novo sim do usuário rode `desfazer <id> --forcar`.
- Código 2 porque a decisão já foi desfeita: diga isso e não faça mais nada.
- Outro código: mostre o `erro` e pare.

### Mover para outro nível

Só para decisões do repositório atual (`repo` da decisão igual a `repositorio.repo`). Para outra, peça ao usuário para rodar a skill dentro daquele repositório.

1. Desfaça a decisão como acima. A memória volta ao auto memory no caminho `memoria` da decisão.
2. Rode `curador --data "${CLAUDE_PLUGIN_DATA}" pendentes` e guarde `repo`, `diretorio_memoria` e `raiz`.
3. Decida os campos do novo nível com as mesmas regras da curadoria: leia com Read `${CLAUDE_PLUGIN_ROOT}/skills/curar-memoria/SKILL.md` (passos 2 a 4) e siga-as. Promoção para `situacao_parecida` ou `skill` exige evidência de 2+ repositórios lidos nesta conversa; `situacao_parecida`, `skill` e `global` exigem o sim do usuário nesta conversa para `"confirmado": true`. O `curador` recusa a decisão sem isso.
4. Envie um plano com uma única decisão e `"finalizar": false`:

```bash
curador --data "${CLAUDE_PLUGIN_DATA}" aplicar <<'PLANO'
{
  "versao": 1,
  "repo": "...",
  "diretorio_memoria": "...",
  "raiz": "...",
  "decisoes": [ { "memoria": "<caminho restaurado>", "nivel": "...", "motivo": "...", ... } ],
  "finalizar": false
}
PLANO
```

- Código 0: mostre o novo `destino`.
- Código 2: nada foi escrito. Corrija o que `erros` aponta e reenvie; se a correção mudar o que o usuário aprovou, pergunte de novo. Se não der para corrigir, diga que a memória ficou restaurada no repositório.
- Código 4: mostre `aplicadas` e o erro, e não tente de novo sozinho.

### Apagar de vez

Só para decisões do repositório atual. Desfaça a decisão, rode `pendentes` para pegar `repo`, `diretorio_memoria` e `raiz`, e envie um plano como em **Mover**, com uma decisão `"nivel": "descartar"` para a memória restaurada e `"finalizar": false`. A memória sai do auto memory e fica no backup do memsift.

## Regras fixas

- Pergunte antes de cada ação; nunca execute em lote sem o sim do usuário.
- Nunca edite ou apague arquivos diretamente: tudo passa pelo `curador`.
- Nunca ponha `"confirmado": true` sem o sim do usuário nesta conversa.
- Não contorne uma recusa do `curador`: corrija a decisão ou deixe a memória no repositório.
