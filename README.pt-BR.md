<p align="center"><img src="assets/demo.gif" alt="ARA 2024 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 2024 logo" width="120"></p>

# ARA 2024 — Caderno do Robô de Tubulações

**Passagens de inspeção dentro de tubos com severidade de vazamento, obstrução e tempo do robô — registradas localmente.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara2024/actions/workflows/ci.yml/badge.svg)

## O que faz

ARA 2024 registra passagens de robôs de inspeção dentro de tubulações: a partir de diâmetro do tubo, distância percorrida, vazão do vazamento, obstrução e pressão, calcula um índice de condição, o volume vazado por hora e o tempo do robô para uma passagem completa, ranqueando as piores passagens primeiro.

- Dashboard escuro premium com metáfora visual própria, números grandes e filtro/ordenação por índice
- Interface trilíngue EN (padrão) / PT / ES com preferência salva
- CLI + API JSON local, demo determinística offline, gráfico SVG do próprio código

## Interface

![ARA 2024](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Rodar localmente

Sem dependências externas. Só biblioteca padrão. (Go)

```bash
./bin/ara2024 demo
./bin/ara2024 scan exemplo/runs.json
./bin/ara2024 grafico assets/grafico.svg
./bin/ara2024 serve   # http://127.0.0.1:20240
make check
```

## Demo determinística

```text
ARA 2024 — Pipeline Robot Notebook (demo, 2026-12-18)
- Water Main A       score   76.6  watch    leak (l/h)   150.0  travel (min)    68.9  monitor
- Gas Feeder 7       score   78.4  watch    leak (l/h)    48.0  travel (min)    71.7  check pressure rating
- Sewer Trunk 3      score   37.4  critical leak (l/h)   360.0  travel (min)   116.7  repair leak first
- Oil Lateral 2      score   38.2  critical leak (l/h)   252.0  travel (min)    45.0  repair leak first
- Cooling Loop       score   93.3  good     leak (l/h)    18.0  travel (min)    54.4  monitor
5 items · avg score 64.8 · 2 alerts · worst Sewer Trunk 3
```

## Entrada de exemplo

[`exemplo/runs.json`](exemplo/runs.json) — Dados fictícios e fixos (data de referência 2026-12-18), totalmente offline. Formato de entrada: `{"items": [{{"name": "...", ...}}]}` — veja o arquivo para os campos exatos.

## API local

| Método | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | verificação de saúde: `{"ok":true,"agente":"ara2024","porta":20240}` |
| GET | `/api/demo` | resumo da demo determinística |
| POST | `/api/scan` | avalia seus próprios itens `{"items":[...]}` |

## Testes

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidade

Roda só em `127.0.0.1`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

Isto é um caderno local para leituras que você fornece. Não substitui normas de inspeção de equipamentos sob pressão, certificação de detecção de vazamentos nem os procedimentos de segurança do operador. Isole e despressurize as linhas antes de qualquer intervenção física.

## Licença

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
