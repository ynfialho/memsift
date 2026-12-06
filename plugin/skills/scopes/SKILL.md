---
name: scopes
description: Shows the learnings memsift has curated at each scope level and lets the user undo, move or delete them. Use when the user wants to see, review or undo what was curated.
disable-model-invocation: true
allowed-tools: Bash(curador *) Read Grep Glob
---

# Memory scopes

## Role and limits

You show what memsift has curated and carry out what the user asks, always through `curador`. Never use Write, Edit or shell commands to create, change or delete memories, rules, skills, `MEMORY.md` or `CLAUDE.md`. Every `curador` call takes `--data "${CLAUDE_PLUGIN_DATA}"`, no exceptions, including with `--todos` and `--forcar`.

Talk to the user in English throughout this skill. `curador` writes its `erro` messages in Portuguese: the cases below quote them literally so you can match them; translate them when you show them to the user. The `curador` commands, JSON field names and level values are fixed identifiers: use them as they are in commands and plans. When you show a level to the user, use its English label: `descartar` → discard, `repositorio` → repository, `parte_repositorio` → part of the repository, `situacao_parecida` → similar situation, `skill` → skill, `global` → global.

## Step 1 — Collect

```bash
curador --data "${CLAUDE_PLUGIN_DATA}" escopos
```

If the user asks for everything, from all repositories: `curador --data "${CLAUDE_PLUGIN_DATA}" escopos --todos`.

- If the shell says `curador` does not exist: say the `curador` executable must be installed and on the `PATH` (instructions in the memsift README) and stop.
- If it exits with a code other than 0: show the JSON `erro`, in English, and stop.

## Step 2 — Show

One section per level, in this order, skipping empty ones:

- **Repository:** only the count (`repositorio.memorias`) and the index size (`repositorio.indice.linhas` lines, `repositorio.indice.bytes` bytes). If `repositorio.indice.acima_do_limite` is true, warn that `MEMORY.md` has grown past what Claude Code loads and suggest `/memsift:curate`.
- **Part of the repository**, **Similar situation**, **Global:** a table with the short id (the 4 characters after the `-`), `resumo` and where it loads (the `paths`, or "always" for global).
- **Skill:** a table with the short id, `nome` and `descricao`.

Then **Recent decisions** (`decisoes_recentes`, newest first): short id, memory (only the file name from `memoria`), level and `destino`.

If everything is empty, say memsift has not curated anything yet and suggest `/memsift:curate`. End by asking whether the user wants to undo, move or delete something.

## Step 3 — Find the decision

- Compare the id the user gave with **all** the ids shown (tables and recent decisions). If the short id matches more than one full id, ask which one.
- To move or delete, find the decision's line in `decisoes_recentes` (fields `repo`, `memoria`, `nivel`, `destino`, `removidos`). If it is not there, run `curador --data "${CLAUDE_PLUGIN_DATA}" escopos --todos` and look again; if it is still missing, say the decision is too old to move from here and offer only to undo it.
- Move and delete work only for decisions whose `repo` equals `repositorio.repo`. For another one, ask the user to run the skill inside that repository.
- Before any action, show the full id, the level, the destination and what will happen, and wait for the user's yes. Never run several actions at once without asking.

## Undo

```bash
curador --data "${CLAUDE_PLUGIN_DATA}" desfazer <full id>
```

- Exit code 0: show `restaurados` and `apagados`.
- Exit code 2 with an `erro` containing "foi alterado depois de criado" (the file was changed after it was created): a file created by the decision was edited afterwards. Show which one and warn that forcing discards those edits.
- Exit code 2 with an `erro` containing "foi recriado depois de removido" (the file was recreated after it was removed): a file with the same name came back to the auto memory after the decision. Show which one and warn that forcing **overwrites that new file** with the old version from the backup.
- In both cases above, run `curador --data "${CLAUDE_PLUGIN_DATA}" desfazer <full id> --forcar` only after a new yes from the user.
- Exit code 2 with an `erro` containing "já foi desfeita" (already undone) or "não encontrada no registro" (not in the log): show the `erro` and do nothing else.
- Any other code: show the `erro` and stop.

## Move to another level

Decide and confirm **before** undoing, so that a refusal does not leave the user without the rule they had.

1. Run in parallel and keep `repo`, `diretorio_memoria` and `raiz` from `pendentes`:
   - `curador --data "${CLAUDE_PLUGIN_DATA}" pendentes`
   - `curador --data "${CLAUDE_PLUGIN_DATA}" memorias --todos`
   - `curador --data "${CLAUDE_PLUGIN_DATA}" inventario`
2. Read with Read the current text of the learning: the decision's `destino` when it differs from `memoria`; otherwise, the file in `removidos[].backup` (a `descartar` decision) or `memoria` itself.
3. Read with Read `${CLAUDE_PLUGIN_ROOT}/skills/curate/SKILL.md` and apply its steps 2 to 4 to that text and the requested level: the level's fields, evidence from 2+ repositories read in this conversation for `situacao_parecida` and `skill`, the conflict check with Grep over the inventory, and the user's yes for `"confirmado": true` in `situacao_parecida`, `skill` and `global`. `curador` rejects the decision without these. If the user refuses or evidence is missing, stop here: nothing was changed.
4. Undo the decision as in **Undo**. If it does not return exit code 0, stop.
5. Confirm with Read that the memory is back at the `memoria` path and send a plan with a single decision and `"finalizar": false`:

```bash
curador --data "${CLAUDE_PLUGIN_DATA}" aplicar <<'PLANO'
{
  "versao": 1,
  "repo": "...",
  "diretorio_memoria": "...",
  "raiz": "...",
  "decisoes": [ { "memoria": "<path in memoria>", "nivel": "...", "motivo": "...", ... } ],
  "finalizar": false
}
PLANO
```

`aplicar` responses (they also apply to **Delete**):

- Exit code 0: show the new `destino`.
- Exit code 2: nothing was written in this step. Fix only what `erros` points to and resend; if the fix changes what the user approved, ask again. If it cannot be fixed, say clearly that the old decision was undone and the memory is back in the repository.
- Exit code 4: show `aplicadas` and the error, say what state the memory was left in and do not retry on your own.
- Any other code: show the `erro` and stop.

## Delete for good

Do step 1 of **Move** with `pendentes` only, confirm with the user, undo the decision and send a plan as in step 5 of **Move**, with one `"nivel": "descartar"` decision for the restored memory and `"finalizar": false`. The memory leaves the auto memory and stays in memsift's backup.

## Fixed rules

- Ask before each action.
- Never edit or delete files directly: everything goes through `curador`.
- Never set `"confirmado": true` without the user's yes in this conversation.
- Do not work around a `curador` rejection: fix the decision or leave the memory in the repository.
