<p align="center"><img src="assets/demo.gif" alt="ARA 1880 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1880 logo" width="120"></p>

# ARA 1880 — Public Transit Accessibility Audit

**Mide el hueco antes de que alguien caiga en él — notas de accesibilidad parada a parada, localmente.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1880/actions/workflows/ci.yml/badge.svg)

## Qué hace

Audita paradas de transporte público que describes (hueco y escalón del andén en cm, rampa, pavimento táctil, avisos sonoros, ascensor, iluminación) y puntúa cada parada 0–100 con descuentos explícitos, conteo de barreras, totales accesibles/críticos y lista de prioridad de reparación de peor a mejor.

- Dark premium interface: platform edge rail + gap ruler (accent `#2dd4bf`)
- Trilingual interface EN (default) / PT / ES with saved preference
- CLI + local JSON API, deterministic offline demo, chart SVG from the code itself
- Go, standard library only, zero dependencies

## Interfaz

![ARA 1880](assets/print.png)

## Gráfico generado por el propio código

![chart](assets/grafico.svg)

## Ejecutar localmente

Sin dependencias externas. Solo biblioteca estándar.

```bash
./bin/ara1880 demo
./bin/ara1880 audit exemplo/stops.json
./bin/ara1880 grafico assets/grafico.svg
./bin/ara1880 serve   # http://127.0.0.1:18800
make check
```

## Demostración determinista

```text
ARA 1880 — Public Transit Accessibility Audit (demo, 2026-12-18)
- Old Town           score     0  bad   gap 14 cm, step 12 cm — platform gap over 10 cm (-30); step over 8 cm (-25); no ramp (-15); no tactile paving (-10); no audio announcements (-8); no elevator (-7); poor lighting (-5)
- Riverside          score    35  bad   gap 9 cm, step 6 cm — platform gap over 6 cm (-18); step over 3 cm (-15); no ramp (-15); no audio announcements (-8); no elevator (-7); dim lighting (-2)
- Market Square      score    50  warn  gap 7 cm, step 4 cm — platform gap over 6 cm (-18); step over 3 cm (-15); no tactile paving (-10); no elevator (-7)
- University         score    86  good  gap 5 cm, step 2 cm — platform gap over 4 cm (-8); step over 1 cm (-6)
- Central Platform   score   100  good  gap 3 cm, step 1 cm — no barriers found
- Airport Link       score   100  good  gap 2 cm, step 0 cm — no barriers found
6 stops · average score 61.83 · 3 accessible (>=80) · 2 critical (<40) · 19 barriers · repair first: Old Town
```

## Entrada de ejemplo

See [`exemplo/`](exemplo/) — Datos ficticios y fijos (fecha de referencia 2026-12-18), totalmente sin conexión.

## API local

| Method | Ruta | Descripción |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1880","porta":18800}` |
| GET | `/api/demo` | resumen determinista de la demostración |
| POST | `/api/audit` | analiza el JSON mostrado en el ejemplo |

## Pruebas

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidad

Funciona solo en `127.0.0.1`, sin conexión, sin telemetría, sin CDN y sin nube. Tus datos nunca salen de tu máquina. La interfaz es trilingüe (EN por defecto, PT, ES) con la preferencia guardada en `localStorage`.

## Límites honestos

Las notas usan la tabla ilustrativa de descuentos de esta herramienta, no una norma oficial de accesibilidad ni una inspección. Verifica las mediciones en el sitio y sigue la normativa de accesibilidad aplicable y las indicaciones del operador.

## Licencia

MIT © 2026 allyxzs. Ver [LICENSE](LICENSE).
