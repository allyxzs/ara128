# Changelog

## 1.0.0 — 2026-12-16

- Lançamento do ARA 128 Memorização Inteligente: técnicas de
  memória baseadas em evidência, de forma local e privada, em Go
  (só stdlib, zero dependências).
- Revisão espaçada pelo SM-2 (facilidade, intervalo, repetições,
  lapsos; graus esqueci/difícil/bom/fácil), curva de esquecimento
  exponencial calibrada para 90% de retenção no vencimento, fila
  de hoje ordenada pelo mais esquecido, agenda simulada de
  revisões no horizonte, índice de saúde do baralho 0–100 com
  fórmula aberta e recomendações práticas. Ressalva explícita:
  estimativa para planejar, não promessa de memória.
- Interface: escuro violeta, vidro fosco e neon roxo; herói são
  os cartões de memória que viram em 3D, com revisão espaçada
  simulada por graus e curva redesenhada ao vivo; adicionar
  cartões novos à fila. Servidor só em `127.0.0.1:1280`, API JSON
  (`/api/health`, `/api/demo`, `POST /api/planejar`).
- CLI com `demo` determinística offline (baralho fictício de
  vocabulário de viagem, data de referência fixa), `planejar`,
  `grafico`, `serve`, `--version` e `--help`. 11 testes.
