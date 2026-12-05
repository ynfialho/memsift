---
name: testes-integracao
description: "Testes de integração usam banco Postgres real via docker compose, nunca mock"
metadata:
  node_type: memory
  type: project
  originSessionId: 7f3a9c20-5d41-4b8a-8e62-0c9d1e2f3a44
  modified: 2026-11-28T14:05:10.000Z
---

Os testes em `internal/integracao/` sobem o Postgres com `docker compose up -d db` e rodam contra o banco real.

**Why:** um mock escondeu uma migração quebrada que só apareceu em produção.

**How to apply:** não proponha mocks de banco nesses testes; use a fixture `novoBanco(t)`.
