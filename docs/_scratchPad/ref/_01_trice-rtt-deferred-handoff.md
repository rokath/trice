# Trice – Handoff: Direct RTT und Deferred UART ohne J-Link

**Datum:** 2026-12-11  
**Projekt:** https://github.com/rokath/trice  
**Status:** Codeanalyse an Commit `7a9f9b13` erledigt, siehe [Ergebnis der Codeprüfung](#ergebnis-der-codeprüfung). Fix und Doku umgesetzt. Hardwaretest und automatisierter Regressionstest stehen aus.

## 1. Ausgangssituation

Trice unterstützt die parallele Nutzung von Direct Mode und Deferred Mode. Im betrachteten Szenario:

- Direct Output über SEGGER RTT (insbesondere schneller 32-Bit-Schreibpfad).
- Deferred Output über UART.
- Das Target muss auch ohne angeschlossenen J-Link bzw. ohne aktiven RTT-Reader uneingeschränkt weiterlaufen.
- `TRICE_PROTECT` kann auf `0` oder `1` gesetzt sein.

Ziel ist, dass ein nicht bedienter RTT-Ausgang den Deferred-UART-Ausgang nicht beeinträchtigt. Das Target darf nicht auf einen Host warten.

## 2. Ursprüngliche Fragestellung

Ohne RTT-Reader läuft der SEGGER-RTT-Up-Buffer voll, weil dessen Read-Offset nicht mehr fortgeschrieben wird.

Vermutung des Maintainers:

- Bei `TRICE_PROTECT=0` könnte Deferred UART weiterlaufen, obwohl der RTT-Puffer voll ist.
- Bei `TRICE_PROTECT=1` könnte ein voller RTT-Puffer dazu führen, dass auch keine Trices mehr über UART ausgegeben werden.

Kernfrage: Sind die Puffer und Überlaufprüfungen im kombinierten Modus ausreichend voneinander getrennt?

## 3. Bisheriges Ergebnis

Nach der bisherigen Analyse sind zwei physisch getrennte Puffer beteiligt:

1. Der interne Trice-Deferred-Puffer (`TRICE_RING_BUFFER` oder `TRICE_DOUBLE_BUFFER`).
2. Der SEGGER-RTT-Up-Buffer im Target-RAM.

Im kombinierten Modus wird die Trice-Nachricht nicht zweimal erzeugt. Das Makro erzeugt sie zunächst im internen Trice-Puffer. Der Direct-Pfad erhält anschließend dieselbe Nachricht und schreibt sie zusätzlich nach RTT. Die Deferred-Verarbeitung verwendet die ursprünglich erzeugten Daten später für den UART-Output.

Vereinfachtes logisches Modell (kein exakter Callgraph):

```text
Trice macro
    |
    v
TriceEnoughSpace() / interne Pufferpruefung
    |
    v
Trice Ring-/Double-Buffer
    |
    +----> TRICE_LEAVE -> TriceNonBlockingDirectWrite(...)
    |                         |
    |                         v
    |                  SEGGER RTT Up-Buffer
    |                         |
    |                         v
    |                    RTT-Reader
    |
    +----> TriceTransfer() -> Deferred Encoding
                              |
                              v
                         UART Output
```

Die vorherige Analyse ergab, dass ein fehlgeschlagener RTT-Write bei `TRICE_PROTECT=1` nur den Direct-Ausgang betrifft. Der bereits erzeugte Eintrag im Deferred-Puffer sollte erhalten bleiben. Umgekehrt kann eine fehlgeschlagene interne Pufferprüfung die Erzeugung des gesamten Trice-Eintrags verhindern, sodass beide Ausgänge betroffen sind.

## 4. Erwartete Verhaltensmatrix

Voraussetzungen: ausreichend dimensionierter und regelmäßig entleerter Deferred-Puffer, nicht blockierender RTT-Schreibpfad, funktionierende UART-Übertragung.

| TRICE_PROTECT | RTT-Reader | Direct RTT | Deferred UART |
|---|---|---|---|
| 0 | aktiv, ausreichend schnell | Ausgabe ohne zusätzlichen Schutz im NoCheck-Pfad | läuft |
| 0 | nicht aktiv | NoCheck32 kann ungelesene Daten überschreiben und Ringbuffer-Semantik verletzen | sollte weiterlaufen, sofern keine anderen Pufferfehler auftreten |
| 1 | aktiv, ausreichend schnell | geschützte Ausgabe | läuft |
| 1 | nicht aktiv | Puffer füllt sich, weitere nicht passende Nachrichten werden verworfen | sollte weiterlaufen |

Die Matrix ist eine aus der vorherigen Codeanalyse abgeleitete Erwartung, kein gemessenes Testergebnis. Andere RTT-Schreibpfade (z. B. 8 Bit) sind gesondert zu prüfen.

## 5. Relevante Codepfade

- `TRICE_LEAVE` in `src/trice.h`: Übergabe der gerade erzeugten Trice-Nachricht an `TriceNonBlockingDirectWrite(...)`.
- `TriceBufferWritePosition` und `triceSingleBufferStartWritePosition`: Bestimmung der Nachrichtenlänge.
- `TriceNonBlockingDirectWrite(...)` in `src/trice.c`: Verteilung an Direct-Ausgänge.
- `SEGGER_RTT_GetAvailWriteSpace(0)`: Prüfung des freien Platzes im RTT-Up-Buffer für den betrachteten 32-Bit-Pfad.
- `SEGGER_Write_RTT0_NoCheck32`: schneller RTT-Schreibpfad ohne eigene Fullness-Prüfung.
- `TriceDirectOverflowCount`: gegebenenfalls Zählung verworfener Direct-Nachrichten.
- `TriceEnoughSpace()` in den Ring-/Double-Buffer-Implementierungen: Prüfung des internen Deferred-Speichers.
- `TriceDeferredOverflowCount`: gegebenenfalls Zählung von Deferred-Überläufen.
- `TriceTransfer()` und `TriceOutDepth()`: prüfen, welche Ausgänge den Deferred-Transfer tatsächlich verzögern können. Nach der vorherigen Analyse wird RTT in `TriceOutDepth()` nicht als bremsende Tiefe berücksichtigt.
- `TriceNonBlockingDeferredWrite8(...)`: Weitergabe der Deferred-Daten an UARTA/UARTB.

Zusätzlich ist die Behandlung des temporären Encode-Puffers bei kombiniertem Direct+Deferred zu prüfen: Direct-Encoding darf die für Deferred benötigten Originaldaten nicht verändern.

## 6. Offene Punkte und empfohlene Verifikation

1. Konkreten Branch und Commit-SHA festhalten (`git rev-parse HEAD`). Die vorherigen Antworten bezogen sich auf bewegliche `main`-/`master`-Links, nicht auf einen festgeschriebenen Commit.
2. Präprozessierten Code für die tatsächliche kombinierte Konfiguration untersuchen. Insbesondere sicherstellen, dass `TRICE_PROTECT=1` nicht schon vor dem Schreiben in den Deferred-Puffer eine RTT-Platzprüfung ausführt, die das ganze Makro überspringt.
3. Prüfen, ob ein fehlgeschlagener RTT-Write irgendwelche Seiteneffekte auf Write-Position, Nachrichtengröße oder interne Pufferverwaltung hat.
4. Prüfen, ob alle tatsächlich benutzten RTT-Pfade nicht blockierend sind und ob ein voller RTT-Puffer indirekt `TriceTransfer()` hemmt.
5. Ring- und Double-Buffer jeweils mit `TRICE_PROTECT=0/1` testen, soweit die jeweilige Kombination unterstützt wird. 8- und 32-Bit-RTT-Pfade unterscheiden.

### Vorgeschlagener Hardwaretest

- Firmware mit kombinierter Direct-RTT-/Deferred-UART-Konfiguration aufspielen.
- Fortlaufend nummerierte Trice-Nachrichten in einem Tempo erzeugen, das die UART ohne Überlast übertragen kann. `TriceTransfer()` regelmäßig aufrufen.
- Mit angeschlossenem und aktiv lesendem RTT-Host beginnen; UART-Ausgabe parallel erfassen.
- RTT-Reader stoppen bzw. J-Link trennen, ohne das Target zurückzusetzen oder dessen Versorgung zu unterbrechen.
- Genügend Nachrichten erzeugen, um die RTT-Pufferkapazität deutlich zu überschreiten.
- Prüfen, ob UART weiterhin lückenlose Sequenznummern liefert, das Target weiterläuft und (bei aktivierter Statistik) der Direct-Overflow-Zähler steigt, während der Deferred-Overflow-Zähler unverändert bleibt.
- RTT-Reader ohne Reset wieder starten und prüfen, wie der Direct-Pfad wieder in einen gültigen Zustand gelangt. Alte gepufferte Nachrichten und verlorene Nachrichten unterscheiden.
- Test mit `TRICE_PROTECT=0` und `1` wiederholen. Optional zusätzlich gezielt den Deferred-Puffer überlasten, um den umgekehrten Kopplungsfall zu prüfen.

**Akzeptanzkriterium:** Ein nicht bedienter Direct-RTT-Ausgang verursacht bei ansonsten ausreichender UART-Kapazität keine Verluste oder Blockierung des Deferred-UART-Ausgangs. Mit Schutz sollen RTT-Verluste lokal bleiben und, soweit konfiguriert, gezählt werden.

## 7. Referenzen für die Weiterarbeit

- https://kb.segger.com/RTT
- https://github.com/rokath/trice/blob/main/src/trice.h
- https://github.com/rokath/trice/blob/main/src/trice.c
- https://github.com/rokath/trice/blob/main/src/triceRingBuffer.c
- https://github.com/rokath/trice/blob/main/src/triceDoubleBuffer.c

SEGGER-Standardmodi: `SEGGER_RTT_MODE_NO_BLOCK_SKIP` verwirft nicht passende Schreibvorgänge vollständig; `SEGGER_RTT_MODE_NO_BLOCK_TRIM` kann teilweise schreiben; `SEGGER_RTT_MODE_BLOCK_IF_FIFO_FULL` kann auf freien Platz warten. Der Trice-spezifische NoCheck32-Pfad muss unabhängig davon betrachtet werden.

## 8. Arbeitsauftrag für die nächste Sitzung

Die bisherige Schlussfolgerung anhand des aktuellen Trice-Quellcodes und der konkreten Konfiguration verifizieren: Beeinflusst ein voller SEGGER-RTT-Up-Buffer bei `TRICE_PROTECT=1` den Deferred-UART-Output? Den vollständigen Makro- und Transferpfad nachvollziehen, relevante `#if`-Zweige und mögliche frühe Abbrüche identifizieren und gegebenenfalls einen Regressionstest oder einen minimalen Fix vorschlagen.

Sollverhalten: unabhängige Backpressure der Ausgänge, kein Warten auf einen RTT-Host, möglichst keine unnötigen Kosten auf dem schnellen Direct-Pfad.

**Vorläufiges Fazit:** Der volle RTT-Puffer sollte bei `TRICE_PROTECT=1` nur Direct RTT beeinträchtigen, nicht Deferred UART. Diese Aussage ist noch nicht durch einen konkreten Build oder einen Hardwaretest bestätigt.

## Ergebnis der Codeprüfung

Geprüft am 2026-12-31 an Commit `7a9f9b13` (`src/` unverändert seit `06eed6a7`). Nur Quellcode gelesen; kein Build, kein Test, keine Hardware.

**Ergebnis:** Die Vermutung ist bestätigt. Ein voller oder nicht gelesener RTT-Up-Buffer bremst und blockiert den Deferred-UART-Ausgang weder bei `TRICE_PROTECT=0` noch bei `1`. Bei `1` geht nur die RTT-Kopie verloren; bei `0` überschreibt der 32-Bit-Pfad ungelesene RTT-Daten. In beiden Fällen läuft das Target weiter.

Schritt               | Stelle                                                                  | Befund
--------------------- | ----------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------
Makrobeginn           | `TRICE_ENTER`, `src/trice.h:567-668`                                    | Ring/Double + `TRICE_PROTECT=1` prüft nur `TriceEnoughSpace()` des Deferred-Puffers; kein RTT-Test vor dem Schreiben. Bei `0` gibt es gar keine Prüfung.
Platzprüfung Deferred | `TriceEnoughSpace()`, `triceRingBuffer.c:144`, `triceDoubleBuffer.c:58` | Liest nur Deferred-Positionen; Fehlschlag zählt `TriceDeferredOverflowCount` und verwirft den ganzen Trice (beide Ausgänge).
Makroende             | `TRICE_LEAVE`, `src/trice.h:677-685`                                    | Ruft `TriceNonBlockingDirectWrite()` erst, nachdem der Trice im Deferred-Puffer steht. Kein Rückgabewert, keine Änderung der Schreibposition.
Kopie für Direct      | `TriceNonBlockingDirectWrite()`, `src/trice.c:859-909`                  | `TRICE_DIRECT32_ALSO`/`TRICE_DIRECT8_ALSO`: XTEA und COBS/TCOBS arbeiten in einem eigenen statischen Puffer; die Deferred-Daten bleiben unverändert.
RTT 32 Bit            | `TriceDirectWrite32()`, `src/trice.c:655-701`                           | `PROTECT=1`: zu wenig Platz → nichts schreiben, `TriceDirectOverflowCount++`. `PROTECT=0`: `SEGGER_Write_RTT0_NoCheck32` schreibt ohne Prüfung und überschreibt ungelesene Daten.
RTT 8 Bit             | `TriceWriteDeviceRtt0()`, `src/trice.c:737-767`                         | `PROTECT=1`: wie 32 Bit. `PROTECT=0`: `SEGGER_RTT_WriteNoLock`; mit dem SEGGER-Standard `SEGGER_RTT_MODE_NO_BLOCK_SKIP` wird verworfen, nicht blockiert.
Deferred-Transfer     | `TriceOutDepth()`, `src/trice.c:1018-1048`                              | Der RTT-Zweig trägt immer `0` bei (Kommentar: RTT läuft ohne Host voll). Nur UARTA/UARTB/CGO können `TriceTransfer()` bremsen.

**Grenzen und Risiken:**

1. **Blockierung nur bei eigener RTT-Konfiguration:** Setzt die Anwendung RTT-Kanal 0 auf `SEGGER_RTT_MODE_BLOCK_IF_FIFO_FULL`, blockiert der 8-Bit-Pfad bei `TRICE_PROTECT=0` ohne Host. Trice selbst konfiguriert den Kanal nicht.
2. **Endlosschleife in `SEGGER_Write_RTT0_NoCheck32` (`src/trice.c:587-593`):** Bei `TRICE_PROTECT=1` prüft die Funktion den Platz ein zweites Mal und hält mit `for (;;)` an, wenn er fehlt. Über `TriceDirectWrite32()` ist das nicht erreichbar, weil dort schon geprüft wurde und der Host Platz nur freigeben kann. Erreichbar wäre es nur, wenn zwischen beiden Prüfungen ein anderer Schreiber Kanal 0 füllt, etwa ein Interrupt-Trice bei leerem Standard-`TRICE_ENTER_CRITICAL_SECTION`. Diese Konfiguration ist ohnehin nicht reentrant. Die zweite Prüfung ist dann ein versteckter Halt auf dem schnellen Pfad.
3. **Keine Testabdeckung:** Die CGO-Tests decken die Kombinationen `*_di_*_rtt*__de_*_ua` ab, nehmen für RTT aber immer genug Platz an (`src/trice.c:661-662`, `TriceWriteDeviceCgo` statt `SEGGER_RTT_GetAvailWriteSpace`). Ein voller RTT-Puffer wird nirgends simuliert.
4. **Nach Wiederverbinden:** Mit `PROTECT=1` enthält der RTT-Puffer die Trices bis zum Überlauf, danach fehlen alle verworfenen; neue Trices folgen, sobald der Host liest. Mit `PROTECT=0` und 32 Bit sind die Positionen im RTT-Puffer inkonsistent; der Host muss neu synchronisieren (bei unframed Ausgabe nicht zuverlässig möglich).

**Folgeschritte:**

- **Minimaler Fix — umgesetzt:** Die zweite Platzprüfung mit `for (;;)` in `SEGGER_Write_RTT0_NoCheck32` (`src/trice.c`) ist entfernt, weil der einzige Aufrufer schon prüft. Syntaxprüfung mit `arm-none-eabi-gcc -fsyntax-only` für eine Ring-Buffer-Konfiguration mit Direct RTT32 und Deferred UART bei `TRICE_PROTECT=0` und `1`: PASS. Kein Build, kein Test, keine Hardware.
- **Doku — umgesetzt:** Abschnitt „Direct RTT plus deferred UART without an RTT host“ in [rtt.md](../../rm/rtt.md).
- **Regressionstest — zurückgestellt:** Im CGO-Build einen Testschalter für den freien RTT-Platz einführen (nur unter `TRICE_CGO == 1`), dann für Ring- und Double-Buffer mit `PROTECT=1` prüfen: Deferred-Ausgabe vollständig, Direct-Ausgabe leer, `TriceDirectOverflowCount` steigt, `TriceDeferredOverflowCount` bleibt 0.
