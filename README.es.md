<p align="center"><img src="assets/demo.gif" alt="ARA 1364 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1364 logo" width="120"></p>

# ARA 1364 — Atelier de Cocina Regional

**Una bancada de cocina antigua que convierte un tema regional en un proyecto cocinable.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1364/actions/workflows/ci.yml/badge.svg)

## Qué hace

ARA 1364 crea proyectos inspirados en la cocina regional: elige tema, región, porciones, presupuesto, nivel y días, y el atelier dispone tres platos en la bancada, escala la lista de compras, estima el costo frente a tu presupuesto, reparte el trabajo en un cronograma día a día y señala dónde el plan supera tu nivel actual — sin conexión, en tu máquina.

- Bancada de olla de cobre con tres tarjetas de platos por región (6 regiones en el catálogo)
- Lista de compras escalada por porciones, agregada entre platos
- Estimación de costo vs presupuesto con alerta honesta de exceso
- Cronograma día a día y recomendaciones por diferencia de nivel
- Interfaz trilingüe EN (por defecto) / PT / ES con preferencia guardada
- CLI + API JSON local, demo determinista sin conexión, gráfico SVG del propio código

## Interfaz

![ARA 1364](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Cómo ejecutar

Sin dependencias externas. Solo biblioteca estándar. (Go, solo biblioteca estándar)

```bash
./bin/ara1364 demo
./bin/ara1364 plan exemplo/projeto.json
./bin/ara1364 grafico assets/grafico.svg
./bin/ara1364 serve   # http://127.0.0.1:13640
make check
```

## Demo determinista

```text
ARA 1364 — Regional Cuisine Atelier (demo, 2026-12-17)
project "Harvest table" · Minas Gerais · 24 servings
- Pão de queijo      R$   57.60  (45 min, difficulty 2/5)
- Frango com quiabo  R$  187.20  (75 min, difficulty 3/5)
- Feijão tropeiro    R$  134.40  (60 min, difficulty 3/5)
total R$ 379.20 of R$ 900.00 budget (42%) · over budget: false
shopping: 11 items · schedule: 5 days · recommendations: [surplus]
```

## Ejemplo de entrada

Consulta [`exemplo/`](exemplo/) — datos ficticios y fijos (fecha de referencia 2026-12-17), totalmente sin conexión. `{"theme":"Mesa de la cosecha","region":"Minas Gerais","servings":24,"budget":900,"skill":3,"days":5}`.

## API local

| Método | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1364","porta":13640}` |
| GET | `/api/demo` | demo determinista |
| POST | `/api/plan` | planificar `{"theme":...,"region":...,"servings":...,"budget":...,"skill":...,"days":...}` |

## Pruebas

```bash
make test
make check   # pruebas + diff del gráfico byte a byte + demo + ejemplo
```

## Privacidad

Funciona solo en `127.0.0.1`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN por defecto, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Costos, cantidades y tiempos son estimaciones de planificación de un pequeño catálogo integrado, no precios de mercado ni recetas probadas. Verifica precios reales, cantidades y seguridad alimentaria antes de cocinar para mucha gente; la alerta solo compara tu número con la estimación.

## Licencia

MIT © 2026 allyxzs. Consulta [LICENSE](LICENSE).
