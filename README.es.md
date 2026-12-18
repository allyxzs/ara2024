<p align="center"><img src="assets/demo.gif" alt="ARA 2024 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 2024 logo" width="120"></p>

# ARA 2024 — Cuaderno del Robot de Tuberías

**Pasadas de inspección dentro de tuberías con severidad de fuga, obstrucción y tiempo del robot — registradas localmente.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara2024/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 2024 registra pasadas de robots de inspección dentro de tuberías: a partir de diámetro del tubo, distancia recorrida, caudal de fuga, obstrucción y presión, calcula un índice de condición, el volumen fugado por hora y el tiempo del robot para una pasada completa, clasificando las peores pasadas primero.

- Panel oscuro premium con metáfora visual propia, números grandes y filtro/orden por índice
- Interfaz trilingüe EN (por defecto) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG del propio código

## Interfaz

![ARA 2024](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. Solo biblioteca estándar. (Go)

```bash
./bin/ara2024 demo
./bin/ara2024 scan exemplo/runs.json
./bin/ara2024 grafico assets/grafico.svg
./bin/ara2024 serve   # http://127.0.0.1:20240
make check
```

## Demo determinista

```text
ARA 2024 — Pipeline Robot Notebook (demo, 2026-12-18)
- Water Main A       score   76.6  watch    leak (l/h)   150.0  travel (min)    68.9  monitor
- Gas Feeder 7       score   78.4  watch    leak (l/h)    48.0  travel (min)    71.7  check pressure rating
- Sewer Trunk 3      score   37.4  critical leak (l/h)   360.0  travel (min)   116.7  repair leak first
- Oil Lateral 2      score   38.2  critical leak (l/h)   252.0  travel (min)    45.0  repair leak first
- Cooling Loop       score   93.3  good     leak (l/h)    18.0  travel (min)    54.4  monitor
5 items · avg score 64.8 · 2 alerts · worst Sewer Trunk 3
```

## Entrada de ejemplo

[`exemplo/runs.json`](exemplo/runs.json) — Datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente sin conexión. Formato de entrada: `{"items": [{{"name": "...", ...}}]}` — vea el archivo para los campos exactos.

## API local

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | verificación de salud: `{"ok":true,"agente":"ara2024","porta":20240}` |
| GET | `/api/demo` | resumen de la demo determinista |
| POST | `/api/scan` | evalúa sus propios elementos `{"items":[...]}` |

## Pruebas

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidad

Se ejecuta solo en `127.0.0.1`, sin conexión, sin telemetría, sin CDN y sin nube. Sus datos nunca salen de su máquina. La interfaz es trilingüe (EN por defecto, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Esto es un cuaderno local para lecturas que usted aporta. No sustituye las normas de inspección de equipos a presión, la certificación de detección de fugas ni los procedimientos de seguridad del operador. Aísle y despresurice las líneas antes de cualquier intervención física.

## Licencia

MIT © 2026 allyxzs. See [LICENSE](LICENSE).
