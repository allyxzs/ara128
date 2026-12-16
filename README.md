# ARA 128 · Memorização Inteligente

![Demonstração do ARA 128: o cartão de memória virando e a fila de revisão avançando](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="Logo do ARA 128: cartões de memória roxos com curva de esquecimento">

> **Revisar pouco, no dia certo, lembra muito.**

Técnicas de memória baseadas em evidência, sem sair da máquina.
O 128 organiza o seu baralho de cartões com **revisão espaçada
pelo algoritmo SM-2** (o clássico do SuperMemo), desenha a **curva
de esquecimento** do baralho, monta a **fila de hoje** ordenada
pelo que está mais esquecido e simula a **agenda de revisões** dos
próximos 30 dias — para você estudar minutos por dia em vez de
horas na véspera.

É Go puro, só biblioteca padrão, zero dependências. O modelo
(SM-2 + curva exponencial calibrada para 90% de retenção no
vencimento) é uma **estimativa para planejar, não promessa de
memória**. O baralho nunca sai do seu computador.

## O que ele faz

- **SM-2 de verdade**: cada cartão tem facilidade, intervalo,
  repetições e lapsos; o grau da revisão (esqueci/difícil/bom/
  fácil) recalcula o próximo intervalo — 1 dia, 6 dias, depois
  intervalo × facilidade, com facilidade mínima de 1,3.
- **Fila de hoje inteligente**: cartões vencendo hoje ordenados
  pela menor retenção estimada; cartões novos entram no fim.
- **Curva de esquecimento**: retenção média do baralho em 30 dias
  sem revisar × seguindo o plano, ponto a ponto.
- **Agenda simulada**: quantas revisões caem em cada dia do
  horizonte, assumindo grau “bom” — para enxergar picos antes que
  eles cheguem.
- **Índice de saúde do baralho 0–100 com fórmula aberta**: retenção
  média de hoje (50), fila sob controle (25), poucos lapsos (25).
- **Recomendações práticas**: cartão com 2+ lapsos pede reformulação
  menor; muitos cartões novos pedem limite diário; retenção baixa
  com vencimento longe pede antecipação.
- **Técnicas com evidência** lembradas no plano: recuperação ativa,
  espaçamento, intercalação, elaboração e sono.
- **Palco web de cartões que viram**: tente lembrar, clique para
  ver a resposta, dê o grau honesto e veja o próximo intervalo e
  a curva se redesenharem; adicione cartões novos à fila.

## A demonstração (offline, valores reais)

A demo planeja um baralho fictício de vocabulário de viagem
([`exemplo/baralho.json`](exemplo/baralho.json)) com referência em
2026-12-16:

```console
$ ./bin/ara128 demo
ARA 128 · Memorização Inteligente — demonstração (offline, baralho fictício)
Revisar pouco, no dia certo, lembra muito.
Data de referência fixa: 2026-12-16

“Vocabulário de viagem (baralho fictício de demonstração)”
Referência 2026-12-16 · horizonte de 30 dias · 8 cartões (2 novos)
Fila de hoje: 5 · retenção média dos aprendidos: 93% · índice de saúde 75/100
Revisões simuladas no horizonte (grau bom): 20

Fila de hoje (mais esquecido primeiro):
  [01] Como se diz “obrigado” em japonês? → Arigatō (ありがとう) (retenção 90%, se acertar volta em 39 dia(s))
  [02] Como se diz “onde fica a estação?” em japonês? → Eki wa doko desu ka? (駅はどこですか) (retenção 90%, se acertar volta em 14 dia(s))
  [05] Como se diz “desculpe” em francês? → Pardon / Excusez-moi (retenção 90%, se acertar volta em 6 dia(s))
  [06] Como se diz “quanto custa?” em espanhol? → ¿Cuánto cuesta? (novo, se acertar volta em 1 dia(s))
  [07] Como se diz “água” em coreano? → Mul (물) (novo, se acertar volta em 1 dia(s))

Curva de esquecimento (retenção média):
  dia  0: sem revisar 93% · seguindo o plano 95%
  dia  1: sem revisar 90% · seguindo o plano 92%
  dia  2: sem revisar 88% · seguindo o plano 89%
  dia  3: sem revisar 85% · seguindo o plano 87%
  dia  5: sem revisar 81% · seguindo o plano 82%
  dia  7: sem revisar 77% · seguindo o plano 78%
  dia 10: sem revisar 72% · seguindo o plano 74%
  dia 14: sem revisar 67% · seguindo o plano 75%
  dia 21: sem revisar 59% · seguindo o plano 74%
  dia 30: sem revisar 52% · seguindo o plano 75%

Agenda de revisões:
  2026-12-16 (+0 dia(s)): 5 revisão(ões)
  2026-12-17 (+1 dia(s)): 3 revisão(ões)
  2026-12-20 (+4 dia(s)): 1 revisão(ões)
  2026-12-22 (+6 dia(s)): 1 revisão(ões)
  2026-12-23 (+7 dia(s)): 3 revisão(ões)
  2026-12-28 (+12 dia(s)): 1 revisão(ões)
  2026-12-30 (+14 dia(s)): 1 revisão(ões)
  2027-01-02 (+17 dia(s)): 1 revisão(ões)
  2027-01-07 (+22 dia(s)): 3 revisão(ões)
  2027-01-08 (+23 dia(s)): 1 revisão(ões)

Recomendações:
  🧠 5 cartão(ões) na fila de hoje: comece pelo mais esquecido e pare quando a fila zerar.
  🧠 “Como se diz “desculpe” em francês?” já teve 2 lapsos: reformule a frente menor, com dica ou mnemônico.

Modelo SM-2 + curva exponencial: estimativa para planejar, não promessa de memória.
```

Cinco cartões na fila de hoje, retenção média de **93%**, saúde
**75/100** e **20 revisões** espalhadas em 30 dias. Sem revisar, a
retenção média cai para **52%** no dia 30; seguindo o plano, fica
em **75%** — é o espaçamento trabalhando.

![O palco violeta do ARA 128: cartão de memória de vidro, botões de grau e curva de esquecimento](assets/print.png)

![Curva de esquecimento da demonstração, gerada pelo próprio código](assets/grafico.svg)

O gráfico é gerado pelo próprio agente (`./bin/ara128 grafico`),
de forma determinística, byte a byte.

## Como rodar

Requer Go 1.22+ (só biblioteca padrão; nada para baixar).

```console
./bin/ara128 demo                          # demonstração offline
./bin/ara128 demo --json                   # a mesma demo em JSON
./bin/ara128 planejar exemplo/baralho.json # plano de revisão
./bin/ara128 planejar meu.json --json --dias 60
./bin/ara128 grafico                       # imprime o SVG da curva
./bin/ara128 serve                         # cartões em http://127.0.0.1:1280/
./bin/ara128 --version                     # ara128 1.0.0
./bin/ara128 help                          # ajuda completa
```

O formato do baralho:

```json
{"titulo": "Meu baralho", "data_referencia": "2026-12-16",
  "cartoes": [
    {"frente": "Pergunta?", "verso": "Resposta", "tema": "geral",
     "facilidade": 2.5, "intervalo_dias": 6, "repeticoes": 2,
     "lapsos": 0, "vence_em_dias": 0}
  ]}
```

Cartão novo é só frente e verso: os demais campos ganham os
padrões do SM-2. Na página (escura violeta, vidro fosco, neon
roxo), o herói são os cartões que viram em 3D, com os quatro
botões de grau mostrando em quantos dias cada cartão volta.

## API JSON (só 127.0.0.1:1280)

| Rota | O que devolve |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara128","porta":1280,...}` |
| `GET /api/demo` | plano do baralho de demonstração |
| `POST /api/planejar` | baralho JSON → fila, curva, agenda e saúde |

## Testes

```console
make check   # 11 testes + gráfico byte a byte + demo + exemplo
```

Os testes cobrem o SM-2 (intervalos, lapso, facilidade mínima), a
curva de esquecimento, demo/gráfico determinísticos, validação do
baralho e o servidor (health/demo/POST/página, erros 400/404/405).

## Privacidade

Local e privado por construção: servidor só em `127.0.0.1:1280`, sem
rede externa, sem CDN, sem telemetria, sem conta. O baralho fica na
memória do processo e some quando ele fecha.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
