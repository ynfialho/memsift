---
name: sqlc-generate
description: "Sempre rodar sqlc generate depois de mudar arquivos em queries/"
metadata:
  node_type: memory
  type: feedback
  originSessionId: 650270dd-1c2b-4f6e-9a7d-3b8e2f1a0c11
  modified: 2026-12-03T02:37:03.554Z
---

Depois de alterar qualquer arquivo em `queries/*.sql`, rode `sqlc generate` antes de compilar.

**Why:** a usuária corrigiu um build quebrado porque o código gerado estava desatualizado.

**How to apply:** sempre que editar uma query, regenere e inclua os arquivos gerados no mesmo commit.
