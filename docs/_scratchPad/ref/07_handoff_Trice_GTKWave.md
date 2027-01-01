# Handoff: Trice und GTKWave

Stand: 11. Dezember 2026

## Ausgangspunkt

Diskutiert wurden die künftige GTKWave-Anbindung von [Trice](https://github.com/rokath/trice) und der Wechsel von `.gtkw` auf `.gwprj`.

## GTKWave und Trice: technischer Kontext

- GTKWave liest unter anderem VCD und FST. VCD ist textbasiert und unkompliziert aus Trice zu erzeugen; FST ist kompakter und für große Datenmengen günstiger. `vcd2fst` ermöglicht eine spätere Umwandlung.
- `.gtkw` ist die GTKWave-3-Ansichtskonfiguration (Signalauswahl, Reihenfolge, Darstellung), **nicht** das Waveform-Datenformat.
- Trice `til.json` kann historisch gewachsene, heute obsolete IDs enthalten; neue IDs können hinzukommen. Deshalb sollte eine Benutzeransicht nicht bei jeder Änderung von `til.json` blind neu geschrieben werden.
- Vorgeschlagene Trennung: `trice generate` erzeugt optional eine überschreibbare Standardansicht, eine benutzerbearbeitete Ansicht bleibt unangetastet. Stabile Signalnamen sind wichtiger als stabile Trice-IDs.
- Bei VCD-Liveausgabe müssen Signale im Header deklariert werden, bevor ihre Werte eintreffen. Das ist bei erst später entdeckten Signalen ein eigenes Designproblem.
- GTKWave 4 plant `.gwprj` als JSON-basiertes Nachfolgeformat. Zum zuletzt geprüften Stand war GTKWave 4 noch `4.0.0-prealpha` und eine stabile, implementierte `.gwprj`-Spezifikation nicht nachgewiesen. Ein verbindlicher Release-Termin ist nicht bekannt. Wenn keine Eile besteht, kann Trice das endgültige Format abwarten; `.gtkw` erhält Kompatibilität mit GTKWave 3.
- Wichtige Referenz: https://github.com/gtkwave/gtkwave/issues/209 (RFC zum neuen Savefile-Format).

## Relevante Links

- GTKWave: https://github.com/gtkwave/gtkwave
- GTKWave Savefile-RFC: https://github.com/gtkwave/gtkwave/issues/209
