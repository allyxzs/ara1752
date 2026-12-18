[English](README.md) · [Português](README.pt-BR.md) · [Español](README.es.md)

![demo](assets/demo.gif)

# ARA 1752 — Planejador de BMX e Dirt Jump

![logo](assets/logo.svg)

**Conheça sua margem antes de descer.** Física de velocidade, lábio e vão para linhas de terra — local e privado.

## O que faz

- Distância de voo, tempo no ar e altura máxima a partir de velocidade e lábio
- Margem de folga sobre o vão e a velocidade que o vão realmente pede
- Uma visão da linha escalando a mesma física em cada obstáculo

## Demonstração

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

![Captura de tela](assets/print.png)

## Gráfico

![Gráfico](assets/grafico.svg)

## Como rodar

Zero dependências (só biblioteca padrão de Go). O servidor escuta só em `127.0.0.1:17520`.

```console
./bin/ara1752 demo
./bin/ara1752 plan exemplo/line.json
./bin/ara1752 grafico assets/grafico.svg
./bin/ara1752 serve   # http://127.0.0.1:17520
make check
```

## API

`GET /api/health` → `{"ok":true,"agente":"ara1752","porta":17520}` · `GET /api/demo` · `POST /api/plan` com o formato JSON do exemplo.

## Testes

`make check` roda a suíte de testes (núcleo, API, dicionários trilíngues da interface e READMEs), regenera o gráfico e compara byte a byte, e executa a demo e o arquivo de exemplo.

## Privacidade

Local e privado: sem chamadas de rede, sem CDN, sem telemetria. Suas entradas nunca saem desta máquina; a preferência de idioma fica no `localStorage`.

## Limites honestos

Física simplificada (sem arrasto, lábio fixo de 32°) — não é garantia de segurança. Inspecione a linha, aumente a velocidade aos poucos e use proteção.

## Licença

MIT © 2026 allyxzs. Parte da família ARA (17xx Esporte).
