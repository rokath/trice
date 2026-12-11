# Handoff: MemBrowse für Trice

Stand: 11.11.2026. Repository: https://github.com/rokath/trice

## Ziel und vereinbarter Umfang

Den Flash- und statischen RAM-Bedarf dieser drei Beispiele reproduzierbar vergleichen und mit MemBrowse über die Commit-Historie verfolgen:

| Beispiel | Bedeutung |
| --- | --- |
| `examples/F030_bare` | Grundbedarf ohne Trice |
| `examples/F030_inst_rtt` | Instrumentierung mit direkter RTT-Ausgabe und Stackpuffer |
| `examples/F030_inst_uart` | Instrumentierung mit gepufferter UART-Ausgabe und Ringpuffer |

Die Ergebnisse einschließlich Differenzen zu `F030_bare` in `docs/rm/memory_usage.md` dokumentieren. Keine Erweiterung auf die etwa 100 L432-Konfigurationen in diesem ersten Schritt. `TRICE_OFF` ist bereits getestet; kein zusätzlicher Test dafür erforderlich.

## Bereits geprüfter Ausgangszustand

- Die RTT- und UART-Beispiele enthalten dieselben drei kleinen Log-Aufrufe in `Core/Src/main.c`: zwei Initialisierungsmeldungen und einen Zahlenwert.
- UART ruft zusätzlich `TriceTransfer()` in der Hauptschleife auf.
- Die beiden Beispiele benötigen das große `_test/testdata/triceCheck.c` nicht. Es soll nicht eingebunden werden.
- Alle drei Makefiles verwenden derzeit `OPT = -Og` und Linker-Garbage-Collection (`--gc-sections`).
- Alle drei Beispiele erzeugen ELF- und Map-Dateien unter ihrem jeweiligen `out/`-Verzeichnis und besitzen `STM32F030R8Tx_FLASH.ld`.
- `build.sh` baut ohne Flashen. Die instrumentierten Beispiele führen davor `trice bind -src Core -genDir out/sidecars` aus; dafür muss ein zum Checkout passendes Trice-CLI verfügbar sein.
- Bisher wurden Quellen gelesen, aber keine Builds ausgeführt und keine Größen neu gemessen.

## Umsetzung im Repository

1. Zuerst die aktuellen `AGENTS.md` und vorhandenen CI-Builds lesen; bestehenden Ablauf und Toolchain-Einrichtung möglichst wiederverwenden.
2. Alle drei Beispiele aus demselben Commit mit derselben festgelegten ARM-GCC-Version und denselben Optimierungsoptionen frisch bauen. Für den ersten Vergleich das bestehende `-Og` beibehalten; weitere Optimierungen wären getrennte Messreihen.
3. Die resultierenden ELF-Dateien mit MemBrowse analysieren und unter drei stabilen Target-Namen hochladen. Jeweils das zugehörige Linker-Skript und die Map-Datei übergeben. Aktuelle MemBrowse-Action-Dokumentation vor Implementierung prüfen.
4. Einen GitHub-Actions-Workflow für die drei Builds und Berichte ergänzen. Vorhandene passende Jobs dürfen stattdessen erweitert werden. Commit-Verlauf und bei Bedarf PR-Berichte ermöglichen. Fehlendes Upload-Secret bei Fork-PRs sauber behandeln; keine Secrets an fremden PR-Code geben.
5. Messdaten für Dokumentation aus denselben Builds gewinnen und nach einem festgelegten Verfahren reproduzierbar aktualisieren. Keine automatischen Commits nach `main` voraussetzen; erzeugtes Tabellenfragment zunächst als CI-Artefakt bereitstellen oder in einen bestehenden Doku-Ablauf integrieren.
6. Den Vergleich in `docs/rm/memory_usage.md` aufnehmen und das öffentliche MemBrowse-Dashboard verlinken, sobald dessen URL bekannt ist.

### Build-Einstieg vom Repository-Root

Voraussetzungen: GNU Make, passende ARM-GCC-Toolchain, Trice-CLI und die von den Beispielen benötigten Treiber. Deren Bereitstellung anhand vorhandener Repository-Anleitung und CI prüfen.

```sh
make -C examples/F030_bare clean
sh examples/F030_bare/build.sh
make -C examples/F030_inst_rtt clean
sh examples/F030_inst_rtt/build.sh
make -C examples/F030_inst_uart clean
sh examples/F030_inst_uart/build.sh
```

Erwartete Ausgaben je Beispiel `<target>`:

```text
examples/<target>/out/<target>.elf
examples/<target>/out/<target>.map
examples/<target>/STM32F030R8Tx_FLASH.ld
```

Diese Befehle sind aus den gelesenen Skripten abgeleitet, bislang nicht ausgeführt.

## Inhalt der Dokumentation

| Beispiel | Flash [B] | Statisches RAM [B] | Δ Flash zu bare [B] | Δ RAM zu bare [B] |
| --- | ---: | ---: | ---: | ---: |
| F030_bare | zu messen | zu messen | 0 | 0 |
| F030_inst_rtt | zu messen | zu messen | zu messen | zu messen |
| F030_inst_uart | zu messen | zu messen | zu messen | zu messen |

Zusätzlich festhalten:

- Commit, Compiler-Version, Optimierung und Messverfahren.
- Wirksame Puffergrößen und aktivierte Ausgabekanäle, einschließlich RTT-Puffern und geerbter Defaults.
- Die Differenzen enthalten Log-Aufrufe, Transport und notwendige Anbindung. Sie beschreiben diese Beispielkonfigurationen, keinen universellen Trice-Grundbedarf.
- Der Vergleich umfasst direkte RTT-Ausgabe versus gepufferte UART-Ausgabe; damit unterscheiden sich auch die Pufferstrategien.
- Reservierter Heap/Stack aus dem Linker-Skript ist getrennt von statischen Variablen auszuweisen bzw. in der Definition der RAM-Spalte ausdrücklich zu erklären. Kein Heap-/Stack-Doppelzählen.
- Dynamischer Stack-Maximalbedarf wird durch ELF-Speicherbelegung nicht gemessen. Insbesondere den RTT-Stackpuffer nicht als kostenlosen RAM-Verbrauch darstellen.
- Bei herkömmlichem `size` ist Flash üblicherweise `text + data`, statische Variablen `data + bss`; die tatsächlichen Sections und Speicherregionen prüfen, bevor diese Formel übernommen wird.

## Einmalige Einrichtung durch Thomas

1. Auf https://membrowse.com/ anmelden und ein Projekt für Trice anlegen.
2. Den dabei erhaltenen API-Key in GitHub für `rokath/trice` unter **Settings → Secrets and variables → Actions → New repository secret** als `MEMBROWSE_API_KEY` hinterlegen. Den Schlüssel nicht in Dateien oder Chat-Nachrichten schreiben.
3. Dashboard-URL für den Doku-Link bereitstellen, sobald vorhanden.

Laut aktueller Anbieterinformation ist MemBrowse für öffentliche Open-Source-Repositories kostenlos. Der API-Key ist für den Upload erforderlich; lokale CLI-Analysen sind ohne Konto möglich.

## Abnahmekriterien

- Alle drei Beispiele bauen mit derselben Toolchain; kein `triceCheck.c` ist im Messbuild enthalten.
- Drei Targets sind eindeutig unterscheidbar und demselben Commit zugeordnet.
- Flash- und RAM-Differenzen sind nachvollziehbar; Puffer und reservierte Speicherbereiche sind erklärt.
- Dokumentation enthält reale Messwerte mit reproduzierbarem Build-Aufruf und Dashboard-Link, sobald verfügbar.
- Vorhandene Tests bleiben erhalten; kein neuer `TRICE_OFF`-Test und keine L432-Matrix in diesem Auftrag.
- Kein Hardwarezugriff oder Flashen erforderlich.

## Referenzen

- MemBrowse: https://membrowse.com/
- Dokumentation: https://docs.membrowse.com/
- CLI und GitHub Action: https://github.com/membrowse/membrowse-action
- Trice-Speicherdokumentation: https://github.com/rokath/trice/blob/main/docs/rm/memory_usage.md

Michael hat Thomas per Slack angeboten, MemBrowse an Trice auszuprobieren. Diese Datei ist die technische Übergabe zur Vorbereitung der Integration; es wurde noch kein MemBrowse-Konto eingerichtet und keine Nachricht versendet.
