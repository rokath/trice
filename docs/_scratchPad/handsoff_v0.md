# handsoff_v0 — Scratchpad-Übersicht und Arbeitsplan

**Stand:** 2026-12-31 · **Branch:** `wip` · **HEAD:** `06eed6a7` (Merge PR #828)
**Zweck:** Einstiegspunkt nach längerer Pause. Bewertet alle Dateien in `docs/_scratchPad`, verweist auf die Detail-Handoffs und enthält die priorisierte Todo-Liste.

## Arbeitsbaum

Die folgenden Änderungen (Punkt A1–A4 der Todo-Liste) sind in `100ba1eb`, `614065c8` und `7a9f9b13` committet:

Änderung                     | Dateien
---------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------
Gelöscht (Duplikat/fremd)    | `RTK-ADAPT.v3(1).md`, `RTK-ADAPT.v3(2).md` (Codex-Rechnerkonfiguration), `handoff_publications.md` (identisch mit `handsoff_publications.md`)
Gelöscht (nicht öffentlich)  | `Trice_ChatGPT_Projekt_und_CLI_Handoff.md` (ChatGPT-Organisation; CLI-Inhalt steckt in interfaces_v1)
Gelöscht (ersetzt)           | `Trice_tlog_CLI_Architektur_Handoff.zip` (= altes CLI-Handoff ohne Bildlink)
Gelöscht (erledigt)          | `handsoff_cijobs.md` (CI-Schedules sind entfernt), `handsoff_membrowse.md` (MemBrowse-Workflows und `docs/rm/memory_usage.md` vorhanden)
Gelöscht: Ordner `obsolete/` | `_handsoff_tlog_CLI_Architektur.md`, `handsoff_tlog_out.md`, `handsoff_tlog_schnittstellendesign.md`, `handsoff_interfaces_v0.md` (laut interfaces_v1 dort übernommen)
Bereinigt                    | `scratchPad.md`: entfallenen Punkt N04 und hinfälligen MVP-Punkt entfernt
Bereinigt in `ref/`          | `14_Test_Optimization_Plan.md`: Anhang E (alte Übergabe) und #786-Status entfernt, ToC per `mdtoc` erneuert; `05_handsoff_interfaces_v1.md`: §11 (Löschkandidaten) und Verweise auf gelöschte Vorgänger entfernt; `06_handsoff_vcd-gtkw_v3.md`, `09_teo_spec_draft_v2/handsoff_TEO_v2.md`: Vorgänger-Zeile entfernt; `11_handsoff_bb/handsoff_bb.md`, interfaces_v1 §12: Scratchpad-Links relativ
Umbenannt und gekürzt        | `handoff_Trice_GTKWave_Downloads.md` → `ref/07_handoff_Trice_GTKWave.md`; Download-Teil entfernt (durch `statistics.yml` erledigt)
Nach `ref/` verschoben       | alle im Verzeichnis unten verlinkten Detaildateien, mit Nummernpräfix etwa in Abarbeitungsreihenfolge; Links angepasst
Neu                          | `handsoff_v0.md` (diese Datei)

Bewusst **nicht** geändert:

- `ref/14_test_logs/*.zip` bleiben, weil [14_Test_Optimization_Plan.md](ref/14_Test_Optimization_Plan.md) sie verlinkt.
- MVP-Punkt: Die genannte Datei `docs/TriceBind/Trice_bind_90_MVP_User_Manual.md` existiert nicht mehr. `docs/rm/bind.md` nennt „MVP“ nur im Testdateinamen `bindMVP2_test.go`; eine Umbenennung wäre Code-Refactoring und ist nicht beauftragt.
- Gelöschte Dateien bleiben in der Git-Historie erhalten.

## Bewertung

Es gibt deutlich mehr Spezifikation als Umsetzung. Die Entwürfe sind sorgfältig, aber TEO, TEE/TEM, VCD und die Bifurkationsdemo hängen fast alle am noch fehlenden `-out`-Kern. Empfehlung: **einen** großen Strang (`-out`) verfolgen und parallel den Benchmark als Außenwirkungsprojekt.

## Verzeichnis der Scratchpad-Dateien

Datei                                                                                                                  | Thema                                                        | Stand                                        | Priorität
---------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------ | -------------------------------------------- | ---------
[_01_trice-rtt-deferred-handoff.md](ref/_01_trice-rtt-deferred-handoff.md)                                             | Voller RTT-Puffer vs. Deferred UART bei `TRICE_PROTECT`      | Erledigt: Analyse, Fix, Doku                 | B5
[_02_scratchPad.md](ref/_02_scratchPad.md)                                                                             | Kleine Wünsche: TriceAbc-Skripte, Feature-Liste, -sl/-ce     | Erledigt                                     | B6, B7
[03_handsoff_benchmark.md](ref/03_handsoff_benchmark.md)                                                               | Reproduzierbarer Trice-vs-printf-Benchmark                   | Konzept                                      | C8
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

8. Benchmark `TriceVsPrintf`: zuerst nativ auf dem PC, dann G0B1. Details: [03_handsoff_benchmark.md](ref/03_handsoff_benchmark.md).
9. Erster Artikel nach [04_handsoff_publications.md](ref/04_handsoff_publications.md), sobald der Benchmark steht.

**D. Groß, Architektur**

10. interfaces_v1 §13 Schritte 0–5: CLI-Snapshot-Tests, `-out`-Parser, Raw-Tap, Sink-Dispatcher mit begrenzter Queue, raw- und Text-Sinks. Vorher §13.2 Punkte 1–3 entscheiden.
11. VCD/GTKWave: Schritte 14a–c, Details in [06_handsoff_vcd-gtkw_v3.md](ref/06_handsoff_vcd-gtkw_v3.md).
12. `-ctrl` (Schritte 11–12), danach die Bifurkationsdemo.

**E. Später oder optional**

13. TEO, dann TEE/TEM und Host Breakpoints, erst nach `-out`.
14. LabWired-Machbarkeitstest, am ehesten zusammen mit einem AVR-Benchmark.
15. OpenSpec höchstens als Pilot für Punkt 10.
16. macOS-Job-Retry nur bei erneuten Abbrüchen; Download-Statistik ist durch `statistics.yml` abgedeckt.

Außerhalb des Scratchpads: Issue #805 (Windows Smart App Control blockiert `trice.exe`) ist offen und für Windows-Nutzer vermutlich relevanter als viele Punkte oben.

## Nächster Schritt

Änderungen aus A reviewen und committen. Danach B5 beginnen.
