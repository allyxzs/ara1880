<p align="center"><img src="assets/demo.gif" alt="ARA 1880 demo" width="720"></p>

<p align="center"><img src="assets/logo.svg" alt="ARA 1880 logo" width="120"></p>

# ARA 1880 — Public Transit Accessibility Audit

**Meça o vão antes que alguém caia nele — notas de acessibilidade parada a parada, localmente.**

[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![CI](https://github.com/allyxzs/ara1880/actions/workflows/ci.yml/badge.svg)

## O que faz

Audita paradas de transporte público que você descreve (vão e degrau da plataforma em cm, rampa, piso tátil, avisos sonoros, elevador, iluminação) e dá nota 0–100 a cada parada com descontos explícitos, contagem de barreiras, totais acessíveis/críticos e lista de prioridade de reparo do pior para o melhor.

- Dark premium interface: platform edge rail + gap ruler (accent `#2dd4bf`)
- Trilingual interface EN (default) / PT / ES with saved preference
- CLI + local JSON API, deterministic offline demo, chart SVG from the code itself
- Go, standard library only, zero dependencies

## Interface

![ARA 1880](assets/print.png)

## Gráfico gerado pelo próprio código

![chart](assets/grafico.svg)

## Rodar localmente

Sem dependências externas. Só biblioteca padrão.

```bash
./bin/ara1880 demo
./bin/ara1880 audit exemplo/stops.json
./bin/ara1880 grafico assets/grafico.svg
./bin/ara1880 serve   # http://127.0.0.1:18800
make check
```

## Demonstração determinística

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

## Entrada de exemplo

See [`exemplo/`](exemplo/) — Dados fictícios e fixos (data de referência 2026-12-18), totalmente offline.

## API local

| Method | Rota | Descrição |
|---|---|---|
| GET | `/api/health` | `{"ok":true,"agente":"ara1880","porta":18800}` |
| GET | `/api/demo` | resumo determinístico da demonstração |
| POST | `/api/audit` | analisa o JSON mostrado no exemplo |

## Testes

```bash
make test
make check   # tests + chart byte-for-byte diff + demo + example
```

## Privacidade

Roda só em `127.0.0.1`, offline, sem telemetria, sem CDN e sem nuvem. Seus dados nunca saem da sua máquina. A interface é trilíngue (EN padrão, PT, ES) com a preferência salva em `localStorage`.

## Limites honestos

As notas usam a tabela ilustrativa de descontos desta ferramenta, não uma norma oficial de acessibilidade nem uma inspeção. Confira as medições no local e siga a regulamentação de acessibilidade aplicável e as orientações da operadora.

## Licença

MIT © 2026 allyxzs. Veja [LICENSE](LICENSE).
