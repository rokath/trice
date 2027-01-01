# Ideenpool

**Stand:** 2027-01-01

Optionale Erweiterungen und Vorhaben für Trice. Keines ist beauftragt. Jedes Dokument beginnt mit Idee, Nutzen, Abhängigkeiten, Ist-Zustand, offenen Entscheidungen und nächsten Schritten; die ursprünglichen Entwürfe stehen unverändert im Anhang.

## Übersicht

Dokument                                                                 | Idee                                                      | Status                    | Braucht
------------------------------------------------------------------------ | --------------------------------------------------------- | ------------------------- | ------------------------------------------
[optional-CLI-interfaces.md](optional-CLI-interfaces.md)                 | neue Ein- und Ausgänge von `tlog`                         | zurückgestellt            | einen ersten konkreten Anwendungsfall
[optional-TEE-TEM-implementation.md](optional-TEE-TEM-implementation.md) | fremde Binärdaten als Trice-Events, Ströme zusammenführen | Umsetzungsgrundlage       | nichts
[optional-TEO.md](optional-TEO.md)                                       | Browser-Ansicht für Logs, Host Breakpoints                | Spezifikationsentwurf     | nichts; optional TEE/TEM
[optional-VCD-GTKWave.md](optional-VCD-GTKWave.md)                       | Structured-Logging-Werte als Kurven in GTKWave            | Implementierungsentwurf   | Entscheidung Konverter oder `tlog`-Ausgang
[optional-Bifurcation-demo.md](optional-Bifurcation-demo.md)             | interaktive G0B1-Demo mit LabPlot                         | Konzept                   | Kommando-Eingang aus CLI-Schnittstellen
[optional-trace-analysis.md](optional-trace-analysis.md)                 | Trace-Vergleich, Profiling, Aufrufpfade                   | Ideensammlung             | TEO, TEE/TEM
[optional-MCU-simulation.md](optional-MCU-simulation.md)                 | Trice-Firmware im Simulator LabWired                      | Machbarkeitsidee          | nichts
[optional-OpenSpec.md](optional-OpenSpec.md)                             | Spec-Driven Development für größere Änderungen            | Vorschlag                 | nichts
[optional-publications.md](optional-publications.md)                     | Artikel und Video über Trice                              | Konzept                   | logger-benchmarks, Bifurkationsdemo
[optional-test-runtime.md](optional-test-runtime.md)                     | kürzere Testläufe, stabilere CI                           | Plan, Optimierungen offen | nichts

Der Benchmark-Vergleich mit anderen Loggern läuft separat im Repo [logger-benchmarks](https://github.com/rokath/logger-benchmarks).

## Abhängigkeiten

Ein Pfeil `A --> B` heißt: B braucht A. Gestrichelt: optional oder nur für eine Variante.

```mermaid
flowchart LR
  CLI[CLI-Schnittstellen]
  TEETEM[TEE/TEM]
  TEO[TEO]
  VCD[VCD/GTKWave]
  BIF[Bifurkationsdemo]
  TRA[Trace-Analyse]
  SIM[MCU-Simulation]
  OSP[OpenSpec]
  PUB[Publikationen]
  LB[logger-benchmarks]
  TST[Testlaufzeit]

  CLI -->|Kommando-Eingang| BIF
  CLI -.->|nur als tlog-Ausgang| VCD
  TEETEM -.->|Fremddaten anzeigen| TEO
  TEO -->|Host Breakpoints| TRA
  TEETEM -->|Messdaten| TRA
  SIM -.->|ohne Board| BIF
  CLI -.->|Pilot| OSP
  BIF -->|Video| PUB
  LB -->|Messwerte| PUB
```

Unabhängig startbar: TEE/TEM, TEO, MCU-Simulation, OpenSpec, Testlaufzeit. VCD ebenfalls, wenn es als Konverter über NDJSON umgesetzt wird.

## Material in `ref/`

Nur noch Bilder und Daten, die von den Dokumenten oben eingebunden werden: SVGs zu CLI-Schnittstellen, TEO und Trace-Analyse sowie archivierte Testlogs.
