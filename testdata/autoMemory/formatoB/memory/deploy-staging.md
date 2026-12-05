---
name: deploy-staging
description: "Deploy de staging só pelo pipeline, nunca kubectl apply manual"
type: project
modified: 2026-12-01T18:30:00Z
---

O ambiente de staging é sincronizado pelo Argo CD a partir da branch `main`. Um `kubectl apply` manual é desfeito em minutos.
