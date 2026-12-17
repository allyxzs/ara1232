![ARA 1232 demo](assets/demo.gif)

# ARA 1232 · Factory Quality Panel

**English** · [Português](README.pt-BR.md) · [Español](README.es.md)

<img src="assets/logo.svg" width="84" alt="ARA 1232 logo">

> Visualize factory quality numbers and targets with SPC.

Part of the ARA 12xx family — Work, Business & Production. Local and private by design. Palette/layout: neon cyan on deep petrol, SPC control-chart hero.

## What it does

Statistical process control from a measurement sample: mean, sample standard deviation, min/max, control limits (mean ± 3σ), specification limits, Cp and Cpk capability indices, out-of-control and out-of-spec points, and a plain-language verdict — with a generated control chart.

## Features

- Control limits (UCL/LCL) and specification limits (USL/LSL)
- Cp/Cpk capability indices and verdict
- Out-of-control points flagged by index
- Trilingual web UI (EN/PT/ES) with saved language preference
- Local/private server on `127.0.0.1:12320`, Go (standard library only)
- CLI: `demo`, `spc`, `grafico`, `serve`, `--version` (accepts `--lang en|pt|es`)
- Deterministic offline demo with fictional data (reference date 2026-12-17)

## Offline demo (deterministic, fictional data)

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

## Screenshot

![ARA 1232 interface](assets/print.png)

## Generated chart

![ARA 1232 chart](assets/grafico.svg)

## Run it

```bash
./bin/ara1232 serve        # http://127.0.0.1:12320  (EN default; PT/ES selector, saved preference)
./bin/ara1232 --version
make check                # tests + deterministic chart diff + demo + example
```

## API

- `GET /api/health` → `{"ok":true,"agente":"ara1232","porta":12320}`
- `GET /api/demo` → demo input + result
- `POST /api/spc` → JSON body like `exemplo/medicoes.json`, returns the analysis with `metrics`

## Tests

```bash
make test
```

Tests cover the core calculations, the trilingual UI (EN/PT/ES key parity, selector, localStorage, English default), the three READMEs, the HTTP endpoints and the deterministic chart.

## Privacy

Runs only on `127.0.0.1:12320`. No cloud, no telemetry, no external requests, zero dependencies — your factory data never leaves this machine.

## Honest limits

Descriptive SPC from the sample you provide; small or non-normal samples widen uncertainty and Cp/Cpk assume an approximately normal, stable process. It does not replace calibrated metrology, measurement-system analysis (MSA) or your quality system.

## License

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
