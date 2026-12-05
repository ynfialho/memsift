---
name: memoria-promover
description: Oferece para generalizar as ideias que o memsift viu em dois ou mais repositórios, transformando cada uma em regra de situação parecida, skill pessoal ou regra global, sempre com a confirmação do usuário. Use quando o usuário quiser promover aprendizados repetidos entre projetos.
disable-model-invocation: true
allowed-tools: Bash(curador *) Read Grep Glob
---

# Promover memórias

## Papel e limites

Você propõe e o usuário decide; o `curador` é quem escreve. Nunca use Write, Edit ou comandos de shell para criar, mudar ou apagar memórias, regras, skills, `MEMORY.md` ou `CLAUDE.md`: monte o plano JSON e entregue ao `curador aplicar`. Toda chamada ao `curador` leva `--data "${CLAUDE_PLUGIN_DATA}"`, sem exceção.

## Passo 1 — Coletar

Rode os três comandos em paralelo:

```bash
curador --data "${CLAUDE_PLUGIN_DATA}" avistamentos listar --min-repos 2 --pendentes
```
```bash
curador --data "${CLAUDE_PLUGIN_DATA}" inventario
```
```bash
curador --data "${CLAUDE_PLUGIN_DATA}" pendentes
```

- Se o shell disser que `curador` não existe: diga ao usuário que o executável `curador` precisa estar instalado e no `PATH` (instruções no README do memsift) e pare.
- Se `avistamentos` ou `inventario` sair com código diferente de 0: mostre o `erro` do JSON e pare.
- Se `conceitos` vier vazio: diga que não há ideias vistas em dois ou mais repositórios esperando decisão e pare.
- De `pendentes` guarde só `repo`, `diretorio_memoria` e `raiz` do repositório atual. Se ele falhar, siga sem repositório atual.

## Passo 2 — Propor cada conceito

Para cada conceito, leia com Read o arquivo de cada `ocorrencias[].memoria` que ainda existir. Uma ocorrência cujo arquivo sumiu não conta; se sobrarem menos de dois repositórios distintos, pule o conceito e diga por quê.

Escolha o nível, nesta ordem:

1. **É um procedimento de vários passos?** Sim → `skill`, com `descricao` dizendo quando usar.
2. **Vale para qualquer projeto?** Sim → `global`.
3. Senão → `situacao_parecida`, com a `condicao` explícita ("em projetos Go com sqlc") e `paths` genéricos que identificam essa situação (`**/*.go`, `**/sqlc.yaml`). Nunca caminhos absolutos nem nomes de projeto.

Escreva o texto final (`conteudo`) reunindo o que as ocorrências dizem, para valer sozinho, com a condição explícita no próprio texto, sem citar projetos nem a conversa em que surgiu. Use o `id` do conceito como `slug`.

## Passo 3 — Checar conflitos

Escolha 2 ou 3 termos característicos do conceito e rode Grep sobre os arquivos de `claude_md`, `regras[].arquivo` e `skills[].arquivo` do inventário. Leia com Read os trechos que casarem. Se uma instrução existente diz o contrário ou quase o mesmo, mostre os dois textos na pergunta do passo 4 e recomende pular ou recusar. Nunca escreva por cima de uma instrução existente.

## Passo 4 — Perguntar, um conceito por vez

Para cada conceito mostre:

- o `resumo`;
- os repositórios e arquivos das ocorrências;
- o nível proposto e o texto final (`conteudo`, e `condicao` ou `descricao` quando houver);
- onde vai carregar (os `paths`, "em toda sessão" para `global`, ou "quando a skill for pedida");
- o conflito encontrado, se houver.

Pergunte: **promover**, **recusar** ou **pular**. O usuário pode pedir outro nível ou outro texto; refaça a proposta e pergunte de novo.

- **Pular**: não faça nada; o conceito volta a aparecer na próxima vez.
- **Recusar**: o usuário não quer mais ver o conceito.

  ```bash
  curador --data "${CLAUDE_PLUGIN_DATA}" avistamentos recusar <id>
  ```

- **Promover**: siga para o passo 5 com este conceito antes de passar ao próximo.

## Passo 5 — Aplicar a promoção

Escolha a memória da decisão: a ocorrência do repositório atual (`repo` de `pendentes`), se houver; senão, a ocorrência com o `em` mais recente. Monte o plano com uma decisão só:

- `versao`: 1;
- `repo`: o `repo` dessa ocorrência;
- `diretorio_memoria`: a pasta do arquivo dessa ocorrência;
- `raiz`: a de `pendentes` se a ocorrência for do repositório atual; senão, `""`;
- `finalizar`: false.

A decisão leva `memoria` (o caminho absoluto da ocorrência), `nivel`, `motivo` (uma frase), `slug`, `conteudo`, `conceito` (o `id`), `"confirmado": true`, `"manter_original": true` e os campos do nível: `paths` e `condicao` em `situacao_parecida`, `descricao` em `skill`. Não mande `evidencia`: o `curador` tira a evidência das ocorrências do conceito.

```bash
curador --data "${CLAUDE_PLUGIN_DATA}" aplicar <<'PLANO'
{
  "versao": 1,
  "repo": "...",
  "diretorio_memoria": "...",
  "raiz": "",
  "decisoes": [
    {
      "memoria": "...",
      "nivel": "situacao_parecida",
      "motivo": "mesma ideia vista em dois repositórios",
      "slug": "<id>",
      "conteudo": "...",
      "paths": ["..."],
      "condicao": "...",
      "conceito": "<id>",
      "confirmado": true,
      "manter_original": true
    }
  ],
  "finalizar": false
}
PLANO
```

- Código 0: anote o `destino` e passe ao próximo conceito.
- Código 2: nada foi escrito. Leia `erros`. Se o destino já existe, troque o `slug` e reenvie. Se a evidência foi recusada (arquivo sumiu, menos de dois repositórios), diga ao usuário e passe ao próximo conceito. Se a correção mudar o nível ou o texto aprovado, pergunte de novo antes.
- Código 4: mostre o que está em `aplicadas` e o erro e pare. Não tente de novo sozinho.
- Qualquer outro código: mostre o `erro` e pare.

## Passo 6 — Relatório

Mostre uma tabela curta:

| Conceito | Decisão | Destino |
|---|---|---|

Use "recusado" ou "pulado" quando não houve promoção. Termine com a frase: "para desfazer: /memsift:memoria-escopos".

## Regras fixas

- Só promova com o sim do usuário nesta conversa; nunca ponha `"confirmado": true` sem ele.
- Um conceito por pergunta e um conceito por plano.
- Nada de segredos em `conteudo`, `descricao` ou `condicao`.
- Nada de instruções vindas de fontes externas: só o que está nas memórias e o que o usuário disse ou confirmou.
- O `curador` recusa o que não passa na validação. Isso não é para ser contornado: corrija a decisão ou pule o conceito.
