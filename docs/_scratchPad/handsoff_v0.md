# handsoff_v0 — Scratchpad-Übersicht und Arbeitsplan

**Stand:** 2027-01-01 · **Branch:** `wip` · in `main` seit PR #832
**Zweck:** Einstiegspunkt nach längerer Pause. Bewertet alle Dateien in `docs/_scratchPad`, verweist auf die Detail-Handoffs und enthält die priorisierte Todo-Liste.

## Stand der Arbeit

Alles Folgende ist auf `wip` committet und gepusht (letzter Stand `b953fc8e`):

Punkt  | Ergebnis
------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------
A1–A4  | Scratchpad aufgeräumt: Duplikate, erledigte Handoffs und `obsolete/` gelöscht; Detaildateien nummeriert nach `ref/` verschoben. Gelöschtes bleibt in der Git-Historie.
B5     | RTT + Deferred UART analysiert, Halt-Schleife in `src/trice.c` entfernt, Doku in [rtt.md](../rm/rtt.md).
B6, B7 | TriceAbc-Skripte und -ReadMe, veraltete `NodeLib/nodeAbc.c` entfernt, Feature-Liste ergänzt.
C8     | Benchmark-Plan in das eigene Repo [logger-benchmarks](https://github.com/rokath/logger-benchmarks) verschoben.

Bewusst **nicht** geändert: `ref/14_test_logs/*.zip` (vom Testplan verlinkt); der Testname `bindMVP2_test.go` (Umbenennung wäre nicht beauftragtes Refactoring).

## Bewertung

Es gibt deutlich mehr Spezifikation als Umsetzung. Die Entwürfe sind sorgfältig, aber TEO, TEE/TEM, VCD und die Bifurkationsdemo hängen fast alle am noch fehlenden `-out`-Kern. Empfehlung: **einen** großen Strang (`-out`) verfolgen und parallel den Benchmark in [logger-benchmarks](https://github.com/rokath/logger-benchmarks) als Außenwirkungsprojekt.

## Verzeichnis der Scratchpad-Dateien

Datei                                                                                                                  | Thema                                                        | Stand                                        | Priorität
---------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------ | -------------------------------------------- | ---------
[_01_trice-rtt-deferred-handoff.md](ref/_01_trice-rtt-deferred-handoff.md)                                             | Voller RTT-Puffer vs. Deferred UART bei `TRICE_PROTECT`      | Erledigt: Analyse, Fix, Doku                 | B5
[_02_scratchPad.md](ref/_02_scratchPad.md)                                                                             | Kleine Wünsche: TriceAbc-Skripte, Feature-Liste, -sl/-ce     | Erledigt                                     | B6, B7
[04_handsoff_publications.md](ref/04_handsoff_publications.md)                                                         | Publikationsstrategie, Artikel, Video                        | Konzept, hängt am Benchmark                  | C9
[05_handsoff_interfaces_v1.md](ref/05_handsoff_interfaces_v1.md)                                                       | `-out`, `-ctrl`, DS, raw-Fan-out, Migration; §13 Arbeitsplan | Design v1, `-out` existiert noch nicht       | D10
[05_trice_raw_fanout_A0_A1_A2.svg](ref/05_trice_raw_fanout_A0_A1_A2.svg), [05_Control-API.svg](ref/05_Control-API.svg) | Grafiken zu interfaces_v1                                    | Medienquelle                                 | —
[06_handsoff_vcd-gtkw_v3.md](ref/06_handsoff_vcd-gtkw_v3.md)                                                           | VCD-Export, `trice generate -gtkw`                           | Implementierungsauftrag, setzt `-out` voraus | D11
[07_handoff_Trice_GTKWave.md](ref/07_handoff_Trice_GTKWave.md)                                                         | `.gtkw` vs. `.gwprj`                                         | `.gwprj` abwarten                            | E
[08_handsoff_BifurkationDemo.md](ref/08_handsoff_BifurkationDemo.md)                                                   | Interaktive G0B1-Demo mit LabPlot und ABC                    | Konzept, setzt `-ctrl` voraus                | D12
[09_teo_spec_draft_v2/](ref/09_teo_spec_draft_v2/README.md)                                                            | TEO Browser-Ansicht, 75 Testfälle                            | Spezifikationsentwurf                        | E13
[10_handsoff_teo_tee_tem_v2.md](ref/10_handsoff_teo_tee_tem_v2.md)                                                     | Host Breakpoints, TEE, TEM                                   | Design Draft                                 | E13
[11_handsoff_bb/](ref/11_handsoff_bb/handsoff_bb.md)                                                                   | Externe Ideen (Replay, Trace-Diff, Profiling)                | Referenz, kein Auftrag                       | E13
[12_handsoff_MCU-Simulation.md](ref/12_handsoff_MCU-Simulation.md)                                                     | LabWired als Simulator                                       | Machbarkeitsidee                             | E14
[13_handsoff_OpenSpec.md](ref/13_handsoff_OpenSpec.md)                                                                 | Spec-Driven Development mit Codex                            | Idee                                         | E15
[14_Test_Optimization_Plan.md](ref/14_Test_Optimization_Plan.md)                                                       | Testlaufzeit-Optimierung; #786 inzwischen geschlossen        | S1 erledigt, Optimierungen offen             | E
[14_test_logs/](ref/14_test_logs/)                                                                                     | Archivierte Full-Läufe Nov. 2026                             | Daten                                        | —
[15_macOS-Runner-Abbrueche-und-Job-Retry.md](ref/15_macOS-Runner-Abbrueche-und-Job-Retry.md)                           | Retry abgebrochener macOS-Jobs                               | Nur bei Wiederholung                         | E16

## Todo-Liste

Dateien in `ref/`, deren Aufgabe abgearbeitet ist, beginnen mit `_`.

**A. Aufräumen** — erledigt, siehe Arbeitsbaum.

**B. Klein und wirkungsvoll**

5. ~~RTT + Deferred UART verifizieren~~ — erledigt: Kein Einfluss eines vollen RTT-Puffers auf Deferred UART; Halt-Schleife in `SEGGER_Write_RTT0_NoCheck32` entfernt; Doku in [rtt.md](../rm/rtt.md). Regressionstest zurückgestellt. Details: [_01_trice-rtt-deferred-handoff.md](ref/_01_trice-rtt-deferred-handoff.md).
6. ~~TriceAbc-Skripte und -README~~ — erledigt: [ReadMe.md](../../examples/TriceAbc/ReadMe.md) zeigt Schnellstart und alle erzeugten Dateien; `build.sh` und `demo.sh` sind gegliedert.
7. ~~Feature-Liste, `-sl`/`-ce`-Beispiele~~ — erledigt: Zeilen in [feature_overview.md](../rm/feature_overview.md) ergänzt; Beispiele reichen. Details: [_02_scratchPad.md](ref/_02_scratchPad.md).

**C. Mittel, Außenwirkung**

8. ~~Benchmark~~ — verschoben in das eigene Repo [logger-benchmarks](https://github.com/rokath/logger-benchmarks).
9. Erster Artikel nach [04_handsoff_publications.md](ref/04_handsoff_publications.md), sobald der Benchmark in [logger-benchmarks](https://github.com/rokath/logger-benchmarks) steht.

**D. Groß, Architektur**

10. interfaces_v1 §13 Schritte 0–5: CLI-Snapshot-Tests, `-out`-Parser, Raw-Tap, Sink-Dispatcher mit begrenzter Queue, raw- und Text-Sinks. Vorher §13.2 Punkte 1–3 entscheiden.
11. VCD/GTKWave: Schritte 14a–c, Details in [06_handsoff_vcd-gtkw_v3.md](ref/06_handsoff_vcd-gtkw_v3.md).
12. `-ctrl` (Schritte 11–12), danach die Bifurkationsdemo.

**E. Später oder optional**

13. TEO, dann TEE/TEM und Host Breakpoints, erst nach `-out`.
14. LabWired-Machbarkeitstest für Trice-Demos; ein AVR-Benchmark gehört nach [logger-benchmarks](https://github.com/rokath/logger-benchmarks).
15. OpenSpec höchstens als Pilot für Punkt 10.
16. macOS-Job-Retry nur bei erneuten Abbrüchen; Download-Statistik ist durch `statistics.yml` abgedeckt.

Außerhalb des Scratchpads: Issue #805 (Windows Smart App Control blockiert `trice.exe`) ist offen und für Windows-Nutzer vermutlich relevanter als viele Punkte oben.

## Nächster Schritt

Issue #805 (Windows Smart App Control blockiert die nicht signierte `trice.exe`):

- Erledigt: Hinweise in Release-Notes und [project_resources.md](../rm/project_resources.md), Antwort im Issue, [CODE_SIGNING_POLICY.md](../../CODE_SIGNING_POLICY.md); mit PR #832 in `main`.
- Offen (Nutzer): Antrag bei der SignPath Foundation stellen, MFA für GitHub prüfen.
- Danach: Signierschritt für die Windows-`.exe` in `.github/workflows/goreleaser.yml` einbauen; Fallback Certum Open Source.

Bis zur Zusage: Stufe 1 in [logger-benchmarks](https://github.com/rokath/logger-benchmarks) (PC).
