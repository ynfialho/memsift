---
name: memoria-escopos
description: Mostra os aprendizados curados pelo memsift em cada nível de escopo e permite desfazer, mover ou apagar. Use quando o usuário quiser ver, revisar ou desfazer o que foi curado.
disable-model-invocation: true
allowed-tools: Bash(curador *) Read Grep Glob
---

# Escopos da memória

## Papel e limites

Você mostra o que o memsift curou e executa o que o usuário pedir, sempre pelo `curador`. Nunca use Write, Edit ou comandos de shell para criar, mudar ou apagar memórias, regras, skills, `MEMORY.md` ou `CLAUDE.md`. Toda chamada ao `curador` leva `--data "${CLAUDE_PLUGIN_DATA}"`, sem exceção, inclusive com `--todos` e `--forcar`.

## Passo 1 — Coletar

```bash
curador --data "${CLAUDE_PLUGIN_DATA}" escopos
```

Se o usuário pedir tudo, de todos os repositórios: `curador --data "${CLAUDE_PLUGIN_DATA}" escopos --todos`.

- Se o shell disser que `curador` não existe: diga que o executável `curador` precisa estar instalado e no `PATH` (instruções no README do memsift) e pare.
- Se sair com código diferente de 0: mostre o `erro` do JSON e pare.

## Passo 2 — Mostrar

Uma seção por nível, nesta ordem, pulando os vazios:

- **Repositório:** só a contagem (`repositorio.memorias`) e o tamanho do índice (`repositorio.indice.linhas` linhas, `repositorio.indice.bytes` bytes). Se `repositorio.indice.acima_do_limite` for verdadeiro, avise que o `MEMORY.md` passou do que o Claude Code carrega e sugira `/memsift:curar-memoria`.
- **Parte do repositório**, **Situação parecida**, **Global:** tabela com id curto (os 4 caracteres depois do `-`), `resumo` e onde carrega (os `paths`, ou "sempre" no global).
- **Skill:** tabela com id curto, `nome` e `descricao`.

Depois, **Decisões recentes** (`decisoes_recentes`, mais recente primeiro): id curto, memória (só o nome do arquivo de `memoria`), `nivel` e `destino`.

Se tudo estiver vazio, diga que o memsift ainda não curou nada e sugira `/memsift:curar-memoria`. Termine perguntando se o usuário quer desfazer, mover ou apagar algo.

## Passo 3 — Achar a decisão

- Compare o id que o usuário deu com **todos** os ids mostrados (tabelas e decisões recentes). Se o id curto casar com mais de um id completo, pergunte qual.
- Para mover ou apagar, ache a linha da decisão em `decisoes_recentes` (campos `repo`, `memoria`, `nivel`, `destino`, `removidos`). Se ela não estiver lá, rode `curador --data "${CLAUDE_PLUGIN_DATA}" escopos --todos` e procure de novo; se ainda não achar, diga que a decisão é antiga demais para mover por aqui e ofereça só desfazer.
- Mover e apagar só valem para decisões com `repo` igual a `repositorio.repo`. Para outra, peça ao usuário para rodar a skill dentro daquele repositório.
- Antes de qualquer ação, mostre o id completo, o nível, o destino e o que vai acontecer, e espere o sim do usuário. Nunca execute várias ações de uma vez sem perguntar.

## Desfazer

```bash
curador --data "${CLAUDE_PLUGIN_DATA}" desfazer <id completo>
```

- Código 0: mostre `restaurados` e `apagados`.
- Código 2, "foi alterado depois de criado": um arquivo criado pela decisão foi editado depois. Mostre qual e avise que forçar apaga essas edições.
- Código 2, "foi recriado depois de removido": um arquivo com o mesmo nome voltou ao auto memory depois da decisão. Mostre qual e avise que forçar **sobrescreve esse arquivo novo** com a versão antiga do backup.
- Nos dois casos acima, só com um novo sim do usuário rode `curador --data "${CLAUDE_PLUGIN_DATA}" desfazer <id completo> --forcar`.
- Código 2, "já foi desfeita" ou "não encontrada no registro": mostre o `erro` e não faça mais nada.
- Outro código: mostre o `erro` e pare.

## Mover para outro nível

Decida e confirme **antes** de desfazer, para que uma recusa não deixe o usuário sem a regra que tinha.

1. Rode em paralelo e guarde `repo`, `diretorio_memoria` e `raiz` de `pendentes`:
   - `curador --data "${CLAUDE_PLUGIN_DATA}" pendentes`
   - `curador --data "${CLAUDE_PLUGIN_DATA}" memorias --todos`
   - `curador --data "${CLAUDE_PLUGIN_DATA}" inventario`
2. Leia com Read o texto atual do aprendizado: o `destino` da decisão quando for diferente de `memoria`; senão, o arquivo em `removidos[].backup` (decisão `descartar`) ou a própria `memoria`.
3. Leia com Read `${CLAUDE_PLUGIN_ROOT}/skills/curar-memoria/SKILL.md` e aplique os passos 2 a 4 dela a esse texto e ao nível pedido: campos do nível, evidência de 2+ repositórios lidos nesta conversa para `situacao_parecida` e `skill`, checagem de conflitos com Grep no inventário e o sim do usuário para `"confirmado": true` em `situacao_parecida`, `skill` e `global`. O `curador` recusa a decisão sem isso. Se o usuário recusar ou faltar evidência, pare aqui: nada foi mudado.
4. Desfaça a decisão como em **Desfazer**. Se não der código 0, pare.
5. Confirme com Read que a memória voltou ao caminho `memoria` e envie um plano com uma única decisão e `"finalizar": false`:

```bash
curador --data "${CLAUDE_PLUGIN_DATA}" aplicar <<'PLANO'
{
  "versao": 1,
  "repo": "...",
  "diretorio_memoria": "...",
  "raiz": "...",
  "decisoes": [ { "memoria": "<caminho em memoria>", "nivel": "...", "motivo": "...", ... } ],
  "finalizar": false
}
PLANO
```

Respostas do `aplicar` (valem também para **Apagar**):

- Código 0: mostre o novo `destino`.
- Código 2: nada foi escrito nesta etapa. Corrija só o que `erros` aponta e reenvie; se a correção mudar o que o usuário aprovou, pergunte de novo. Se não der para corrigir, diga claramente que a decisão antiga foi desfeita e que a memória está de volta no repositório.
- Código 4: mostre `aplicadas` e o erro, diga em que estado a memória ficou e não tente de novo sozinho.
- Outro código: mostre o `erro` e pare.

## Apagar de vez

Faça o passo 1 de **Mover** só com `pendentes`, confirme com o usuário, desfaça a decisão e envie um plano como no passo 5 de **Mover**, com uma decisão `"nivel": "descartar"` para a memória restaurada e `"finalizar": false`. A memória sai do auto memory e fica no backup do memsift.

## Regras fixas

- Pergunte antes de cada ação.
- Nunca edite ou apague arquivos diretamente: tudo passa pelo `curador`.
- Nunca ponha `"confirmado": true` sem o sim do usuário nesta conversa.
- Não contorne uma recusa do `curador`: corrija a decisão ou deixe a memória no repositório.
