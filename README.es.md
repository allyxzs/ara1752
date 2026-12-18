[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

# ARA 1752 — Planificador de BMX y Dirt Jump

![logo](assets/logo.svg)

**Conoce tu margen antes de bajar.** Física de velocidad, labio y hueco para líneas de tierra — local y privado.

## Qué hace

- Distancia de vuelo, tiempo en el aire y altura máxima desde velocidad y labio
- Margen de holgura sobre el hueco y la velocidad que el hueco realmente pide
- Una vista de la línea escalando la misma física en cada obstáculo

## Demostración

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

![Captura de pantalla](assets/print.png)

## Gráfico

![Gráfico](assets/grafico.svg)

## Cómo ejecutar

Cero dependencias (solo biblioteca estándar de Go). El servidor escucha solo en `127.0.0.1:17520`.

```console
./bin/ara1752 demo
./bin/ara1752 plan exemplo/line.json
./bin/ara1752 grafico assets/grafico.svg
./bin/ara1752 serve   # http://127.0.0.1:17520
make check
```

## API

`GET /api/health` → `{"ok":true,"agente":"ara1752","porta":17520}` · `GET /api/demo` · `POST /api/plan` con el formato JSON del ejemplo.

## Pruebas

`make check` ejecuta la suite de pruebas (núcleo, API, diccionarios trilingües de la interfaz y READMEs), regenera el gráfico y lo compara byte a byte, y ejecuta la demo y el archivo de ejemplo.

## Privacidad

Local y privado: sin llamadas de red, sin CDN, sin telemetría. Tus entradas nunca salen de esta máquina; la preferencia de idioma queda en `localStorage`.

## Límites honestos

Física simplificada (sin arrastre, labio fijo de 32°) — no es garantía de seguridad. Inspecciona la línea, sube la velocidad poco a poco y usa protección.

## Licencia

MIT © 2026 allyxzs. Parte de la familia ARA (17xx Deporte).
