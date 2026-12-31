# Handoff – Host Breakpoints, TEE and TEM

**Status:** Design Draft V2  
**Stand:** 2. Dezember 2026  
**Zweck:** Beschreibung zukünftiger Erweiterungsoptionen für Trice

## Motivation

Für die zukünftige Weiterentwicklung des Trice-Ökosystems ergeben sich drei Erweiterungsoptionen:

- (Conditional) Host Breakpoints für TEO
- TEE – Trice Event Encoder
- TEM – Trice Event Merger

Die Komponenten sind unabhängig voneinander verwendbar und bauen auf dem bestehenden binären Trice-Protokoll auf.

## Design Principles

**Simplicity over universality.**

- Möglichst großer praktischer Nutzen bei geringer zusätzlicher Komplexität.
- Klar abgegrenzte Aufgaben der einzelnen Komponenten.
- Unabhängige Entwicklung, Testbarkeit und Verwendung.
- Wiederverwendung bestehender Funktionalität.
- Erweiterung bei konkretem praktischem Bedarf.
- Unveränderte Trice Target Library.
- Kompatibilität mit dem bestehenden binären Trice-Protokoll.
- Unabhängigkeit der Target-Programmausführung von der hostseitigen Verarbeitung.

## Terminology

| Term | Definition |
|---|---|
| Trice Target Library | Targetseitige Trice-Implementierung |
| Trice Call | Trice-Makroaufruf im Anwendungsquellcode |
| Trice Event | Binäre, ungeframte Repräsentation eines einzelnen Trice-Ereignisses |
| Trice Frame | Transportframe, der ein oder mehrere Trice Events enthält |
| Trice Event Stream | Sequenz binärer Trice Events, gegebenenfalls für den Transport geframed |
| Decoded Trice Event | Dekodierte Repräsentation eines Trice Events einschließlich verfügbarer Metadaten und Message |
| Trice Message | Formatierter Nachrichteninhalt eines einzelnen Trice Events |
| Log Line | Vollständige formatierte Ausgabezeile, gegebenenfalls zusammengesetzt aus mehreren Trice Events |
| TEE | Trice Event Encoder |
| TEM | Trice Event Merger |
| TEO | Trice Event Observer |
| DS | Display Server |

Beispiel:

```c
trice("inf:Temperature = %d °C\n", temperature);
```

Ein daraus resultierendes Decoded Trice Event könnte folgende Informationen enthalten:

```text
ID:       1234
File:     motor.c
Line:     217
Stamp:    12345678
Tag:      INFO
Message:  Temperature = 25 °C\n
```

Die Trice Message ist ein Bestandteil des Decoded Trice Event.

Eine daraus erzeugte Log Line könnte folgendermaßen aussehen:

```text
Motor A | 12345678 | Temperature = 25 °C
```

## Architecture Overview

### Existing – Single Target

```text
Target A ── tlog
```

### Existing – Multiple Targets with Display Server

```text
Target A ── tlog -ds ──┐
                       ├── DS
Target B ── tlog -ds ──┘
```

Jede tlog-Instanz besitzt ihre eigene Decoder-Konfiguration, TIL, Filterung und Formatierung.

Der Display Server führt die vollständig formatierten Logzeilen zusammen.

### Future – Single Target with TEO

```text
Target A ── TEO
```

### Future – TEE without TEM

```text
Binary Data ── TEE ── tlog
```

Oder:

```text
Binary Data ── TEE ── TEO
```

TEE ermöglicht die Nutzung der vorhandenen Trice-Infrastruktur zur Darstellung und Untersuchung beliebiger entsprechend codierter Binärdaten.

### Future – TEM without TEE

```text
Target A ──┐
           ├── TEM ── tlog / TEO
Target B ──┘
```

### Future – Combined Targets and External Data Sources

```text
Target A ───────────────────┐
Target B ───────────────────┤
                            │
PCAP Data ──────── TEE ─────┤
                            ├── TEM ── tlog / TEO
CAN Data ───────── TEE ─────┤
                            │
Other Binary Data ─ TEE ───┘
```

Die dargestellten Datenwege beschreiben die logische Architektur.

## Host Breakpoints

### Basic Concept

Host Breakpoints ermöglichen das Anhalten der automatischen Event-Navigation innerhalb einer TEO-View beim Erreichen bestimmter Trice Events.

Der Empfang weiterer Events läuft im Rahmen der verfügbaren Puffer- und Speicherkapazitäten weiter.

Das Embedded Target arbeitet ungestört weiter.

### Basic Host Breakpoints

Host Breakpoints können anhand der Trice ID gesetzt werden.

Mögliche TEO-Operationen:

- Set Host Breakpoint
- Remove Host Breakpoint
- Enable / Disable Host Breakpoints
- Continue
- Jump to next Host Breakpoint
- Jump to previous Host Breakpoint

Die konkrete Bedienung wird in der TEO-Spezifikation beschrieben.

### Conditional Host Breakpoints

Conditional Host Breakpoints sind eine spätere Erweiterungsoption.

Beispiele für mögliche Bedingungen:

```text
id == 1234

tag == "ERROR"

message contains "timeout"

id == 1234 && fields.temperature > 80
```

Die konkrete Syntax und Funktionalität werden bei Bedarf spezifiziert.

### Independent TEO Views

Host Breakpoints gelten jeweils für die betreffende TEO-View.

Unterschiedliche Views können unabhängig voneinander:

- individuelle Eventfilter verwenden,
- individuelle Host Breakpoints besitzen,
- alle verfügbaren oder nur neu eintreffende Events anzeigen,
- historische Events untersuchen,
- neu eintreffenden Events folgen.

## TEE – Trice Event Encoder

### Purpose

Ein Trice Event Encoder codiert ausgewählte binäre Eingangsdaten in Trice Events.

Das Eingabeformat und die Abbildung der Eingangsdaten auf Trice Events werden spezifisch beschrieben.

```text
           Input Format Description
                      │
                      ▼
Binary Input ─────── TEE ─────── Trice Event Stream
```

### Functionality

TEE übernimmt folgende Aufgaben:

- Empfang binärer Daten über einen Inputport.
- Erkennung der Dateneinheiten entsprechend der Eingabeformatbeschreibung.
- Extraktion ausgewählter Daten.
- Codierung dieser Daten in Trice Events.
- Ausgabe eines geframten oder ungeframten Trice Event Streams über einen Outputport.

Ein Eingangspaket kann vollständig oder teilweise in einem Trice Event codiert werden. Ebenso können aus einem Eingangspaket mehrere Trice Events entstehen.

Mögliche Eingangsdaten sind beispielsweise PCAP-Pakete, CAN-Nachrichten, binäre Messdaten oder proprietäre binäre Protokolle.

### Configuration

TEE soll ähnlich wie Trice über eine CLI konfigurierbar sein.

Die Konfiguration umfasst insbesondere:

| Parameter | Purpose |
|---|---|
| Input Port | Empfang der Binärdaten |
| Input Format | Beschreibung der Eingabedaten |
| Event Mapping | Abbildung ausgewählter Eingangsdaten auf Trice Events |
| Trice IDs | ID-Zuordnung |
| Output Port | Ausgabe des Trice Event Streams |
| Output Framing | Transportframing |
| Output Byte Order | Byte Order der erzeugten Trice Events |

Die Eingabeformatbeschreibung und das Event Mapping können über eine Konfigurationsdatei bereitgestellt werden.

Die konkrete CLI-Syntax und das Format der Konfigurationsdatei werden später spezifiziert.

### Trice Dictionary

Die von TEE verwendeten Trice IDs benötigen entsprechende Einträge im Trice Dictionary.

Bei gemeinsamer Verarbeitung mit anderen Trice-Quellen müssen die ID-Zuordnungen kompatibel sein.

Die konkrete Erstellung und Verwaltung der TIL-Einträge wird später spezifiziert.

### Message Boundaries

Jedes von TEE erzeugte Trice Event sollte eine eigenständig darstellbare Message repräsentieren.

Eine Trice Message kann mehrere Zeilen enthalten.

### Future Extensions

Bei entsprechendem Bedarf können zusätzliche Metadaten durch spezielle Trice Events oder erweitertes Transportframing übertragen werden.

## TEM – Trice Event Merger

### Purpose

Ein Trice Event Merger führt mehrere binäre Trice Event Streams zu einem gemeinsamen Trice Event Stream zusammen.

```text
Trice Stream A ──┐
Trice Stream B ──┤
                 ├── TEM ── Trice Event Stream
Trice Stream C ──┤
Trice Stream D ──┘
```

Die Eingangsströme können sowohl von Embedded Targets als auch von TEEs stammen.

### Functionality

TEM übernimmt folgende Aufgaben:

- Empfang binärer Trice Event Streams über mehrere unabhängige Inputports.
- Extraktion vollständiger Trice Events aus den Eingangsströmen.
- Zusammenführung der Trice Events.
- Erhaltung der Event-Reihenfolge innerhalb des jeweiligen Eingabestroms.
- Erhaltung der Anwendungsinformationen, insbesondere Trice IDs, Stamps und Payloads.
- Ausgabe des zusammengeführten Trice Event Streams über einen Outputport.

Die quellübergreifende Ausgabereihenfolge ergibt sich aus der Reihenfolge, in der vollständige Events zur Weiterleitung verfügbar werden.

### Input and Output Configuration

In einer ersten Version gelten gemeinsame Protokolleinstellungen für sämtliche Inputports.

Die spätere portspezifische Konfiguration soll möglich sein.

| Parameter | Initial Configuration | Future Option |
|---|---|---|
| Input Framing | Common | Per port |
| Input Encryption | Common | Per port |
| Input Byte Order | Common | Per port |
| Output Framing | Common output configuration | Configurable |
| Output Encryption | Common output configuration | Configurable |
| Output Byte Order | Common output configuration | Configurable |

Die grundlegende Architektur ermöglicht eine individuelle Aufbereitung der Eingangsströme.

```text
Port A ── Input Processing A ──┐
                               │
Port B ── Input Processing B ──┼── Event Merger
                               │        │
Port C ── Input Processing C ──┘        ▼
                                  Output Processing
                                        │
                                        ▼
                                Trice Event Stream
```

### Cycle Counter

Die unterschiedlichen Eingangsströme können unabhängige Cycle Counter besitzen.

TEM soll die Cycle Counter portspezifisch überprüfen und für den zusammengeführten Ausgabestrom einen eigenen einheitlichen Cycle Counter erzeugen.

```text
Port A:     C0 C1 C2 C3 ...
Port B:     C0 C1 C2 C3 ...
Port C:     C0 C1 C2 C3 ...

TEM Output: C0 C1 C2 C3 C4 C5 C6 C7 ...
```

Dadurch können sowohl Verluste innerhalb der jeweiligen Eingangsströme als auch Verluste innerhalb des Ausgabestroms erkannt werden, soweit das jeweilige Eventformat eine Cycle-Counter-Auswertung ermöglicht.

Die konkrete Behandlung der Cycle Counter wird später spezifiziert.

### Source Identification

Die TEM-Inputports sind im zusammengeführten Ausgabestrom zunächst nicht mehr unmittelbar sichtbar.

Die optionale Quellenidentifikation erfolgt anhand der Trice IDs.

```text
Trice ID → Device Name
```

Beispiel einer logischen Zuordnung:

| ID Range | Device Name |
|---|---|
| 1000–1999 | Motor Controller |
| 2000–2999 | Sensor Controller |
| 3000–3999 | Network |
| 4000–4999 | CAN Bus |

TEO kann den Device Name beispielsweise als Prefix anzeigen und für Eventfilter verwenden.

Die Quellenzuordnung verursacht keinen zusätzlichen binären Übertragungsaufwand.

Bei späterem Bedarf können zusätzliche Quelleninformationen durch spezielle Trice Events oder erweitertes Transportframing übertragen werden.

### Backpressure

TEM verwendet begrenzte Puffer.

Bei Überlastung werden vollständige Frames beziehungsweise Events verworfen.

Die Programmausführung der angeschlossenen Embedded Targets bleibt unabhängig von der Verarbeitungsgeschwindigkeit der Host-Komponenten, soweit der jeweilige Transport dies ermöglicht.

Die konkrete Puffer-, Overflow- und Diagnose-Policy wird später spezifiziert.

## TEM and Display Server

TEM und DS ergänzen sich auf unterschiedlichen Verarbeitungsebenen.

| Property | TEM | DS |
|---|---|---|
| Processing Level | Binary | Text |
| Processing Unit | Trice Event | Complete Log Line |
| Input | Binary Trice Streams | Formatted Log Lines |
| Output | Binary Trice Stream | Combined Log Display |
| Source Identification | Trice ID based | Logger specific |
| Decoder Configuration | Common initially | Individual per tlog |
| Dictionary | Common compatible Dictionary | Individual per tlog |

### Multiple Targets with Identical Firmware

Wenn mehrere Targets mit identischer Firmware und identischen Trice IDs betrieben werden und eine Quellenunterscheidung erforderlich ist, bietet sich der bestehende Display Server an.

```text
Target A ── tlog -ds ──┐
                       ├── DS
Target B ── tlog -ds ──┘
```

Die jeweiligen tlog-Instanzen können ihre Logzeilen mit individuellen Prefixes versehen.

### Multi-Event Log Lines

Wenn mehrere Trice Events gemeinsam eine Log Line bilden, erfolgt die Zeilenzusammensetzung bei Verwendung des Display Servers innerhalb der jeweiligen tlog-Instanz.

Bei Verwendung von TEM mit nachfolgender zeilenorientierter Textausgabe sollen die Trice Events eigenständig darstellbare, vollständige Logzeilen erzeugen.

TEO arbeitet eventorientiert. Jedes Trice Event entspricht einem Eintrag in der Event-Tabelle. Mehrzeilige Trice Messages werden innerhalb des jeweiligen Eintrags dargestellt.

## Implementation Strategy

| Extension | Planning |
|---|---|
| Basic Host Breakpoints | Bestandteil der TEO-Planung |
| Conditional Host Breakpoints | Spätere Erweiterungsoption |
| TEE | Eigenständige Erweiterungsoption |
| TEM | Eigenständige Erweiterungsoption |

TEE und TEM werden bei konkretem praktischem Bedarf detailliert spezifiziert und implementiert.

## Summary

| Component | Responsibility |
|---|---|
| Trice Target Library | Generate Trice Events on the Target |
| TEE | Encode Binary Data |
| TEM | Merge Trice Event Streams |
| tlog | Decode and Format Trice Events |
| TEO | Observe and Investigate Trice Events |
| DS | Combine Log Lines |

**Keep the target lightweight. Keep the host components independent. Prefer simplicity over universality.**
