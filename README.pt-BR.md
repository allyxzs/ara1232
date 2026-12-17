![ARA 1232 demo](assets/demo.gif)

# ARA 1232 · Painel de Qualidade de Fábrica

**English** · [Português](README.pt-BR.md) · [Español](README.es.md)

<img src="assets/logo.svg" width="84" alt="ARA 1232 logo">

> Visualize números e metas de qualidade de fábrica com SPC.

Parte da família ARA 12xx — Trabalho, Negócios & Produção. Local e privado por desenho. Paleta/layout: ciano neon sobre petróleo profundo, herói carta de controle SPC.

## O que faz

Controle estatístico de processo a partir de uma amostra de medições: média, desvio-padrão amostral, mínimo/máximo, limites de controle (média ± 3σ), limites de especificação, índices de capacidade Cp e Cpk, pontos fora de controle e fora de especificação, e um veredito em linguagem simples — com carta de controle gerada.

## Recursos

- Limites de controle (UCL/LCL) e de especificação (USL/LSL)
- Índices de capacidade Cp/Cpk e veredito
- Pontos fora de controle apontados por índice
- Interface web trilíngue (EN/PT/ES) com preferência de idioma salva
- Local/private server on `127.0.0.1:12320`, Go (standard library only)
- CLI: `demo`, `spc`, `grafico`, `serve`, `--version` (accepts `--lang en|pt|es`)
- Deterministic offline demo with fictional data (reference date 2026-12-17)

## Demo offline (determinística, dados fictícios)

```bash
./bin/ara1232 demo
./bin/ara1232 spc exemplo/medicoes.json
```

```json
{
  "agent": "ara1232",
  "referenceDate": "2026-12-17",
  "count": 20,
  "mean": 10.0175,
  "stdDev": 0.0404,
  "min": 9.95,
  "max": 10.11,
  "ucl": 10.1386,
  "lcl": 9.8964,
  "usl": 10.15,
  "lsl": 9.85,
  "target": 10,
  "cp": 1.2383,
  "cpk": 1.0939,
  "outOfControl": [],
  "outOfSpec": 0,
  "verdict": "marginal (Cpk \u003c 1.33)",
  "metrics": [
    10.0175,
    0.0404,
    1.0939,
    0
  ]
}
```

## Print da interface

![ARA 1232 interface](assets/print.png)

## Gráfico gerado

![ARA 1232 chart](assets/grafico.svg)

## Como rodar

```bash
./bin/ara1232 serve        # http://127.0.0.1:12320  (EN default; PT/ES selector, saved preference)
./bin/ara1232 --version
make check                # tests + deterministic chart diff + demo + example
```

## API

- `GET /api/health` → `{"ok":true,"agente":"ara1232","porta":12320}`
- `GET /api/demo` → demo input + result
- `POST /api/spc` → JSON body like `exemplo/medicoes.json`, returns the analysis with `metrics`

## Testes

```bash
make test
```

Tests cover the core calculations, the trilingual UI (EN/PT/ES key parity, selector, localStorage, English default), the three READMEs, the HTTP endpoints and the deterministic chart.

## Privacidade

Roda só em `127.0.0.1:12320`. Sem nuvem, sem telemetria, sem requisições externas, zero dependências — os dados da sua fábrica nunca saem desta máquina.

## Limites honestos

SPC descritivo a partir da amostra informada; amostras pequenas ou não normais aumentam a incerteza e Cp/Cpk pressupõem processo aproximadamente normal e estável. Não substitui metrologia calibrada, análise do sistema de medição (MSA) nem seu sistema de qualidade.

## Licença

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
