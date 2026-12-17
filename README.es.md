![ARA 1232 demo](assets/demo.gif)

# ARA 1232 · Panel de Calidad de Fábrica

**English** · [Português](README.pt-BR.md) · [Español](README.es.md)

<img src="assets/logo.svg" width="84" alt="ARA 1232 logo">

> Visualiza números y metas de calidad de fábrica con SPC.

Parte de la familia ARA 12xx — Trabajo, Negocios y Producción. Local y privado por diseño. Paleta/diseño: cian neón sobre petróleo profundo, héroe gráfico de control SPC.

## Qué hace

Control estadístico de procesos desde una muestra de mediciones: media, desviación estándar muestral, mínimo/máximo, límites de control (media ± 3σ), límites de especificación, índices de capacidad Cp y Cpk, puntos fuera de control y fuera de especificación, y un veredicto en lenguaje simple, con gráfico de control generado.

## Características

- Límites de control (UCL/LCL) y de especificación (USL/LSL)
- Índices de capacidad Cp/Cpk y veredicto
- Puntos fuera de control señalados por índice
- Interfaz web trilingüe (EN/PT/ES) con preferencia de idioma guardada
- Local/private server on `127.0.0.1:12320`, Go (standard library only)
- CLI: `demo`, `spc`, `grafico`, `serve`, `--version` (accepts `--lang en|pt|es`)
- Deterministic offline demo with fictional data (reference date 2026-12-17)

## Demo sin conexión (determinista, datos ficticios)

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

## Captura de la interfaz

![ARA 1232 interface](assets/print.png)

## Gráfico generado

![ARA 1232 chart](assets/grafico.svg)

## Cómo ejecutarlo

```bash
./bin/ara1232 serve        # http://127.0.0.1:12320  (EN default; PT/ES selector, saved preference)
./bin/ara1232 --version
make check                # tests + deterministic chart diff + demo + example
```

## API

- `GET /api/health` → `{"ok":true,"agente":"ara1232","porta":12320}`
- `GET /api/demo` → demo input + result
- `POST /api/spc` → JSON body like `exemplo/medicoes.json`, returns the analysis with `metrics`

## Pruebas

```bash
make test
```

Tests cover the core calculations, the trilingual UI (EN/PT/ES key parity, selector, localStorage, English default), the three READMEs, the HTTP endpoints and the deterministic chart.

## Privacidad

Se ejecuta solo en `127.0.0.1:12320`. Sin nube, sin telemetría, sin peticiones externas, cero dependencias: los datos de tu fábrica nunca salen de esta máquina.

## Límites honestos

SPC descriptivo desde la muestra que aportes; las muestras pequeñas o no normales aumentan la incertidumbre y Cp/Cpk suponen un proceso aproximadamente normal y estable. No sustituye la metrología calibrada, el análisis del sistema de medición (MSA) ni tu sistema de calidad.

## Licencia

MIT © 2026 allyxzs — see [LICENSE](LICENSE).
