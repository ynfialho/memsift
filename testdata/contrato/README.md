# Exemplos de contrato

Exemplos JSON de `docs/CONTRATOS.md` (§4, e as saídas das §5 e §6), sem os
comentários `/* */`. `internal/contrato/contrato_test.go` decodifica cada um com
`DisallowUnknownFields` na struct correspondente e confere que a codificação de
volta não perde nem acrescenta campos. Todo `.json`/`.jsonl` desta pasta
precisa estar mapeado no teste.
