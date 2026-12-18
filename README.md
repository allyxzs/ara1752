[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

# ARA 1752 — BMX and Dirt Jump Planner

![logo](assets/logo.svg)

**Know your margin before you drop in.** Speed, lip and gap physics for dirt lines — local and private.

## What it does

- Projectile flight distance, airtime and peak from speed and lip height
- Clearance margin over the gap and the speed the gap actually needs
- A line view scaling the same physics across every feature

## Demo

```console
$ ./bin/ara1752 demo
tabletop   flight 5.34 m
double     flight 7.63 m
step_up    flight 6.49 m
step_down  flight 8.78 m
hip        flight 6.87 m
spine      flight 4.58 m
flight 7.63 m | margin +3.13 m | airtime 1.16 s | peak 2.67 m
speed needed 19.7 km/h | line air total 30.54 m | slope 30 deg | verdict: comfortable
```

![Screenshot](assets/print.png)

## Chart

![Chart](assets/grafico.svg)

## How to run

Zero dependencies (Go standard library only). The server binds only to `127.0.0.1:17520`.

```console
./bin/ara1752 demo
./bin/ara1752 plan exemplo/line.json
./bin/ara1752 grafico assets/grafico.svg
./bin/ara1752 serve   # http://127.0.0.1:17520
make check
```

## API

`GET /api/health` → `{"ok":true,"agente":"ara1752","porta":17520}` · `GET /api/demo` · `POST /api/plan` with the example JSON shape.

## Tests

`make check` runs the test suite (core math, API, trilingual UI dictionaries and READMEs), regenerates the chart and diffs it byte for byte, and runs the demo plus the example file.

## Privacy

Local and private: no network calls, no CDN, no telemetry. Your inputs never leave this machine; the language preference is kept in `localStorage`.

## Honest limits

Simplified physics (no drag, fixed 32° lip) — not a safety guarantee. Inspect the line, build speed gradually and wear protective gear.

## License

MIT © 2026 allyxzs. Part of the ARA family (17xx Sport).
