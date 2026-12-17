<p align="center"><img src="assets/demo.gif" alt="ARA 1364 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1364 logo" width="120"></p>

# ARA 1364 — Ateliê de Culinária Regional

**Uma bancada de cozinha antiga que transforma um tema regional em projeto cozinhável.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1364/actions/workflows/ci.yml/badge.svg)

## O que faz

O ARA 1364 cria projetos inspirados na culinária regional: escolha tema, região, porções, orçamento, nível e dias, e o ateliê dispõe três pratos na bancada, escala a lista de compras, estima o custo contra seu orçamento, distribui o trabalho num cronograma dia a dia e aponta onde o plano é mais difícil que seu nível atual — offline, na sua máquina.

- Bancada de panela de cobre com três cartões de pratos por região (6 regiões no catálogo)
- Lista de compras escalada por porções, agregada entre os pratos
- Estimativa de custo vs orçamento com alerta honesto de estouro
- Cronograma dia a dia e recomendações por diferença de nível
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, gráfico SVG do próprio código

## Interface

![ARA 1364](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Como rodar

Sem dependências externas. Só biblioteca padrão. (Go, só biblioteca padrão)

```bash
./bin/ara1364 demo
./bin/ara1364 plan exemplo/projeto.json
./bin/ara1364 grafico assets/grafico.svg
./bin/ara1364 serve   # http://127.0.0.1:13640
make check
```

## Demo determinística

```text
ARA 1364 — Regional Cuisine Atelier (demo, 2026-12-17)
project "Harvest table" · Minas Gerais · 24 servings
- Pão de queijo      R$   57.60  (45 min, difficulty 2/5)
- Frango com quiabo  R$  187.20  (75 min, difficulty 3/5)
- Feijão tropeiro    R$  134.40  (60 min, difficulty 3/5)
total R$ 379.20 of R$ 900.00 budget (42%) · over budget: false
shopping: 11 items · schedule: 5 days · recommendations: [surplus]
```

## Exemplo de entrada

Veja [`exemplo/`](exemplo/) — dados fictícios e fixos (data de referência 2026-12-17), totalmente offline. `{"theme":"Mesa da colheita","region":"Minas Gerais","servings":24,"budget":900,"skill":3,"days":5}`.

## API local

| Método | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1364","porta":13640}` |
| GET | `/api/demo` | demo determinística |
| POST | `/api/plan` | planejar `{"theme":...,"region":...,"servings":...,"budget":...,"skill":...,"days":...}` |

## Testes

```bash
make test
make check   # testes + diff do gráfico byte a byte + demo + exemplo
```

## Privacidade

Roda só em `127.0.0.1`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

Custos, quantidades e tempos são estimativas de planejamento de um pequeno catálogo embutido, não preços de mercado nem receitas testadas. Confira preços reais, quantidades e segurança alimentar antes de cozinhar para muita gente; o alerta de orçamento só compara seu número com a estimativa.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
