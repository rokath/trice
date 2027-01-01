# Optionale Erweiterung: TEO – Trice Event Observer

**Stand:** 2027-01-01 · **Status:** Idee mit ausgearbeitetem Spezifikationsentwurf, nichts implementiert.

**Idee:** Eine Browser-Ansicht für Trice-Logs. `teo …` zeigt die Logs nur im Browser, `tlog -web …` zusätzlich im Terminal. Jedes Trice-Event ist eine Tabellenzeile, Spalten wie `ts`, `id`, `tag`, `msg` lassen sich ein- und ausblenden, verschieben und in der Breite ändern. Mehrzeilige Meldungen bleiben in einer Zelle. Später kommen **Host Breakpoints** dazu: Die Ansicht hält an einem bestimmten Event an, das Target läuft weiter.

**Nutzen:** Lange Logs mit vielen Tags bequem lesen, filtern und durchsuchen, ohne die Aufzeichnung zu verändern. Mehrere Browser können dieselben Daten unabhängig betrachten.

## Abhängigkeiten

Braucht                                                 | Warum
------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------
nichts Neues                                            | TEO läuft als eigener Zweig in `tlog` mit gemeinsamem Kern; der Entwurf schließt ein universelles `-out` ausdrücklich aus.
optional: [TEE/TEM](optional-TEE-TEM-implementation.md) | zusammengeführte Ströme aus mehreren Quellen oder fremden Daten anzeigen
Nutzt es                                                | [Trace-Analyse](optional-trace-analysis.md) (Breakpoints als Einstieg)

## Ist-Zustand im Code

- Es gibt weder `teo` noch `tlog -web`.
- Vorhanden und nutzbar: dekodierte, strukturierte Events (Structured Logging), Tags mit Farben, Filter `-pick`/`-ban`/`-logLevel`, NDJSON-Ausgabe.

## Offene Entscheidungen

1. Die Randfragen im Entwurf (mit `>` markiert), z. B. ob der Verlauf nur durch den RAM begrenzt sein soll und wie CHAR/DUMP-Eingaben behandelt werden.
2. Die im Entwurf markierten Vorschläge: Regel für Anzeigeblöcke, Umgang mit ausgeblendeten Zeilenumbrüchen, Metadaten gemischter Blöcke.
3. Wann Host Breakpoints kommen: mit der ersten Stufe oder danach. Bedingte Breakpoints sind eine spätere Option.
4. Späteres Zusammenspiel mit dem Display Server (mehrere Logger in einer Ansicht).

## Nächste Schritte

1. Offene Randfragen im Entwurf beantworten.
2. Stufe „Datenbasis und Programmeinstiege“ umsetzen (Entwurf §7): `teo` startet, `tlog -web` behält die Terminalausgabe.
3. Danach Stufe für Stufe, jeweils mit den zugeordneten Testgruppen aus §8 (75 Testfälle).

Anhänge: Host-Breakpoints-Handoff (Dezember 2026) und TEO-Spezifikationsentwurf v2 (November 2026).

---

## Anhang: Handoff – Host Breakpoints, TEE and TEM

**Status:** Design Draft V2  
**Stand:** 2. Dezember 2026  
**Zweck:** Beschreibung zukünftiger Erweiterungsoptionen für Trice

### Motivation

Für die zukünftige Weiterentwicklung des Trice-Ökosystems ergeben sich drei Erweiterungsoptionen:

- (Conditional) Host Breakpoints für TEO
- TEE – Trice Event Encoder
- TEM – Trice Event Merger

Die Komponenten sind unabhängig voneinander verwendbar und bauen auf dem bestehenden binären Trice-Protokoll auf.

### Design Principles

**Simplicity over universality.**

- Möglichst großer praktischer Nutzen bei geringer zusätzlicher Komplexität.
- Klar abgegrenzte Aufgaben der einzelnen Komponenten.
- Unabhängige Entwicklung, Testbarkeit und Verwendung.
- Wiederverwendung bestehender Funktionalität.
- Erweiterung bei konkretem praktischem Bedarf.
- Unveränderte Trice Target Library.
- Kompatibilität mit dem bestehenden binären Trice-Protokoll.
- Unabhängigkeit der Target-Programmausführung von der hostseitigen Verarbeitung.

### Terminology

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

### Architecture Overview

#### Existing – Single Target

```text
Target A ── tlog
```

#### Existing – Multiple Targets with Display Server

```text
Target A ── tlog -ds ──┐
                       ├── DS
Target B ── tlog -ds ──┘
```

Jede tlog-Instanz besitzt ihre eigene Decoder-Konfiguration, TIL, Filterung und Formatierung.

Der Display Server führt die vollständig formatierten Logzeilen zusammen.

#### Future – Single Target with TEO

```text
Target A ── TEO
```

#### Future – TEE without TEM

```text
Binary Data ── TEE ── tlog
```

Oder:

```text
Binary Data ── TEE ── TEO
```

TEE ermöglicht die Nutzung der vorhandenen Trice-Infrastruktur zur Darstellung und Untersuchung beliebiger entsprechend codierter Binärdaten.

#### Future – TEM without TEE

```text
Target A ──┐
           ├── TEM ── tlog / TEO
Target B ──┘
```

#### Future – Combined Targets and External Data Sources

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

### Host Breakpoints

#### Basic Concept

Host Breakpoints ermöglichen das Anhalten der automatischen Event-Navigation innerhalb einer TEO-View beim Erreichen bestimmter Trice Events.

Der Empfang weiterer Events läuft im Rahmen der verfügbaren Puffer- und Speicherkapazitäten weiter.

Das Embedded Target arbeitet ungestört weiter.

#### Basic Host Breakpoints

Host Breakpoints können anhand der Trice ID gesetzt werden.

Mögliche TEO-Operationen:

- Set Host Breakpoint
- Remove Host Breakpoint
- Enable / Disable Host Breakpoints
- Continue
- Jump to next Host Breakpoint
- Jump to previous Host Breakpoint

Die konkrete Bedienung wird in der TEO-Spezifikation beschrieben.

#### Conditional Host Breakpoints

Conditional Host Breakpoints sind eine spätere Erweiterungsoption.

Beispiele für mögliche Bedingungen:

```text
id == 1234

tag == "ERROR"

message contains "timeout"

id == 1234 && fields.temperature > 80
```

Die konkrete Syntax und Funktionalität werden bei Bedarf spezifiziert.

#### Independent TEO Views

Host Breakpoints gelten jeweils für die betreffende TEO-View.

Unterschiedliche Views können unabhängig voneinander:

- individuelle Eventfilter verwenden,
- individuelle Host Breakpoints besitzen,
- alle verfügbaren oder nur neu eintreffende Events anzeigen,
- historische Events untersuchen,
- neu eintreffenden Events folgen.

### TEE and TEM

The detailed TEE/TEM specification moved to [optional-TEE-TEM-implementation.md](optional-TEE-TEM-implementation.md): record format, configuration, dictionary, timestamps, merge order, implementation steps and open decisions.

### TEM and Display Server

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

#### Multiple Targets with Identical Firmware

Wenn mehrere Targets mit identischer Firmware und identischen Trice IDs betrieben werden und eine Quellenunterscheidung erforderlich ist, bietet sich der bestehende Display Server an.

```text
Target A ── tlog -ds ──┐
                       ├── DS
Target B ── tlog -ds ──┘
```

Die jeweiligen tlog-Instanzen können ihre Logzeilen mit individuellen Prefixes versehen.

#### Multi-Event Log Lines

Wenn mehrere Trice Events gemeinsam eine Log Line bilden, erfolgt die Zeilenzusammensetzung bei Verwendung des Display Servers innerhalb der jeweiligen tlog-Instanz.

Bei Verwendung von TEM mit nachfolgender zeilenorientierter Textausgabe sollen die Trice Events eigenständig darstellbare, vollständige Logzeilen erzeugen.

TEO arbeitet eventorientiert. Jedes Trice Event entspricht einem Eintrag in der Event-Tabelle. Mehrzeilige Trice Messages werden innerhalb des jeweiligen Eintrags dargestellt.

### Implementation Strategy

| Extension | Planning |
|---|---|
| Basic Host Breakpoints | Bestandteil der TEO-Planung |
| Conditional Host Breakpoints | Spätere Erweiterungsoption |
| TEE | Eigenständige Erweiterungsoption |
| TEM | Eigenständige Erweiterungsoption |

TEE und TEM werden bei konkretem praktischem Bedarf detailliert spezifiziert und implementiert.

### Summary

| Component | Responsibility |
|---|---|
| Trice Target Library | Generate Trice Events on the Target |
| TEE | Encode Binary Data |
| TEM | Merge Trice Event Streams |
| tlog | Decode and Format Trice Events |
| TEO | Observe and Investigate Trice Events |
| DS | Combine Log Lines |

**Keep the target lightweight. Keep the host components independent. Prefer simplicity over universality.**

---

## Anhang: TEO — Trice Event Observer

**Spezifikationsentwurf v2 · 23. November 2026**  
**Sprache:** Deutsch; SVG-Beschriftungen: Englisch  
**Status:** Entwurf vor der Implementierung. Neue Aufrufe, Datenmodelle und Standards sind Sollverhalten, keine Behauptung bereits vorhandener Funktionen.  
**Projekt:** [rokath/trice](https://github.com/rokath/trice)  
**Geprüfter Ausgangsstand:** `wip`, Commit [473e13c91220add6e2b27caff69c6038fa348a8f](https://github.com/rokath/trice/commit/473e13c91220add6e2b27caff69c6038fa348a8f)  


### 1. <a id="zweck-und-lesart"></a>Zweck und Lesart

TEO steht für **Trice Event Observer**. TEO stellt empfangene und dekodierte Trice-Ereignisse in einer schlanken, interaktiv anpassbaren Browseransicht dar. Die Ansicht wählt Meldungen und sichtbare Komponenten aus. Sie steuert in diesem Entwurf weder Target noch Empfang oder Decoder.

Die CLI legt weiterhin den Inhalt und die Formatierung der Komponenten fest. Im Browser stellt der Benutzer deren Sichtbarkeit, Reihenfolge, Breite, Farben und Lesbarkeit ein. Ein nativer Go-Prozess übernimmt Empfang, Dekodierung und Webbereitstellung.

Der Entwurf trennt **UM** (Benutzerhandbuch: Bedienung und erwartetes Verhalten), **RM** (Referenzhandbuch: präzise Regeln und Konfiguration), **innere Umsetzung** und **zu realisierende Tests**. Die Umsetzung erfolgt in benannten, aufeinander aufbauenden Ausbaustufen. Die Tests sind vor der Implementierung als Vertrag zu prüfen und anschließend zusammen mit der jeweiligen Stufe zu realisieren.

**Festgelegt** bezeichnet eine aus der Abstimmung übernommene Anforderung. **Entwurfsvorschlag** bezeichnet eine hier ergänzte, konkrete Lösung. Ein Vorschlag ist innerhalb dieses Drafts die Grundlage seiner Prüffälle, aber noch keine separat bestätigte Benutzerentscheidung. **Später/offen** bezeichnet bewusst nicht ausgearbeitete Themen, insbesondere DS-Konfliktregeln.

Überschriften, Inhaltsverzeichnis und Ablaufbeschreibungen enthalten keine fortlaufende Abschnittsnummerierung. Anforderungs- und Testkennungen sind sprechende Namen; sie bleiben bei Änderungen der Gliederung stabil.

Die Markdown-Datei und `assets/` sind gemeinsam zu entpacken. Die SVGs erläutern das Sollverhalten und sind keine implementierte Oberfläche.

### 2. <a id="änderungen-gegenüber-dem-vorherigen-draft"></a>Änderungen gegenüber dem vorherigen Draft

| Bereich | Festlegung in v2 |
| --- | --- |
| Name | TEO — Trice Event Observer ersetzt TLV. |
| Programmeinstieg | `teo …` bietet die Browseransicht; `tlog -web …` und `trice log -web …` bieten Browser und Terminal parallel. |
| Mehrzeilige Ereignisse | Echte Zeilenumbrüche erscheinen innerhalb der `msg`-Zelle. Die gesamte Tabellenzeile wächst gemeinsam in der Höhe. |
| Teil-Logs | Teil-Logs bleiben zusammensetzbar. Eine neue, ausdrücklich vorgeschlagene Anzeigeblockregel verbindet dies mit ungeteilten mehrzeiligen Ereignissen. |
| Spalten | Zusätzlich zu ON/OFF und Breite null ist Umordnen mit der Maus vorgesehen. |
| Farben | Abschaltbare, ereignisbezogene Farben; eine eigene TEO-Palette genügt. Terminalfarben müssen nicht identisch reproduziert werden. |
| Dichte | Schriftgröße, Zeilenhöhe, Zellabstände und Trennlinien sind einstellbar; kompakte Standards. |
| Diagnosen | Werkzeugdiagnosen bleiben unabhängig von Target-Logs sichtbar, einschließlich Startfehlern. |
| Umsetzung | Jede Ausbaustufe erhält ihren Umfang, innere Arbeiten und Abnahmetests. |
| DS | Nur Kollisionsinventar und unverbindliche Lösungsrichtungen; keine fertige Policy, keine neue DS-Protokollspezifikation. |

> teo ist quasi eine Kurzform von tlog ... -web ... nur dass kein Terminalfenster öffnet. Nicht alle CLI Switches von tlog gibt es auch bei teo. Etwa -showInputBytes, -stat machen in diesem Kontext wenig Sinn und könnten mit Warnungen ignoriert oder hart als Fehler behamdelt werden. Oder was meinst du?

### 3. <a id="anforderungen-und-geltungsbereich"></a>Anforderungen und Geltungsbereich

>Ist mit Kennung hier quasi eine Abkürzung für das weitere Dokument gemeint?
>Was zB sagt die Zeile `ENTRYPOINTS` hier aus an relevanter Information? 
>NO_SOFTWRAP: Durch Aufzoomen der Spatenbreite kann weiterer Inhalt nachträglich sichtbar werden, richtig?

| Kennung | Festgelegt |
| --- | --- |
| `VIEW-ONLY` | Browseraktionen verändern ausschließlich die jeweilige Ansicht. |
| `ENTRYPOINTS` | `teo` ohne normale Terminal-Logs; `tlog -web` und `trice log -web` mit paralleler Terminalausgabe. |
| `CLI-FORMATS` | Komponenteninhalt und Formatierung bleiben CLI-bestimmt. |
| `COMPONENTS` | `file`, `line`, `hs`, `ts`, `id`, `prefix`, `msg`, `tag`, `postfix` und weitere angebotene Komponenten einzeln ON/OFF. |
| `FULL-STREAM` | TEO erhält auch Ereignisse, die bisherige Hostfilter oder eine VIS-Ausgaberegel für andere Ausgänge ausblenden. |
| `TAG-INITIAL` | CLI-Tagfilter liefern die Anfangsauswahl. Gültige gespeicherte Viewpräferenzen haben Vorrang. |
| `TAG-CATALOG` | Alle CLI-bekannten benutzerdefinierten Tags werden vor ihrem ersten Ereignis angeboten. |
| `PARTIAL-FILTER` | Tag OFF entfernt nur die betreffenden Meldungsanteile; verbleibende Beiträge bleiben erhalten. |
| `MULTILINE` | Echte Zeilenumbrüche im Ereignis ergeben eine mehrzeilige `msg`-Zelle und entsprechend hohe Zellen der anderen Spalten. |
| `NO-SOFTWRAP` | Keine automatischen Umbrüche aufgrund schmaler Spalten. Lange Inhalte bleiben vollständig erreichbar. |
| `WIDTH-ZERO` | Spalten lassen sich mit der Maus bis auf null verkleinern und später wieder einblenden. |
| `WIDTH-RESTORE` | Letzte positive Breite nur verwenden, wenn sie im aktuellen inklusiven Bereich `[min,max]` liegt; sonst den aktuellen Standard. |
| `COLUMN-ORDER` | Spalten lassen sich mit der Maus neu anordnen. |
| `OPTIONAL-COLORS` | Farben sind optional; eine sinnvolle eigene Farbzuordnung ist ausreichend. |
| `DENSITY` | Zeichengröße, Zeilenabstand sowie platzverbrauchende Linien und Abstände sind justierbar. |
| `HIDE-SETTINGS` | Einstellmöglichkeiten sind ausblendbar und verkleinern das Log-Sichtfenster nicht dauerhaft. |
| `PERSIST-VIEW` | Die Ansichtseinstellungen werden lokal wiederhergestellt. |
| `ONE-SOURCE` | Zunächst eine native Loggerinstanz mit einer Datenquelle; mehrere Browser dürfen dieselben Daten betrachten. |
| `DS-DEFERRED` | Die spätere DS-Anbindung verwendet möglichst dieselbe Ansicht. Konflikte werden hier nur benannt und mit Vorschlägen versehen. |

Zum v2-Zielumfang gehören ein begrenzter Verlauf, Einfrieren der Ansicht, Rückkehr zum Live-Ende, einfache Textsuche im vorhandenen Verlauf und voneinander unabhängige Browseransichten. Diese Komfortfunktionen waren bereits Vorschläge des vorherigen Drafts und bleiben als solche enthalten.

>Warum begrenzter Verlauf? Sollte der nicht lediglich durch RAM begrenzt sein? Oder hat das signifikante Performancefragen?

Nicht Gegenstand dieser Implementierung sind Target-Kommandos, eine Websteuerung der Loggerkonfiguration, ein universeller `-out`-Mechanismus, VCD, Diagramme, WASM-Decoding, benannte Profilverwaltung oder DS-Aggregation. Die strukturierte TREX-Ereignisbasis ist der vorgeschlagene erste Datenumfang. CHAR/DUMP behalten vorerst ihre bisherigen Ausgabepfade; ihre Einbindung in TEO ist separat zu spezifizieren.

> CHAR/DUMP für TEO ist aktuell als Fehler zu behandeln.

### 4. <a id="um--benutzerhandbuch"></a>UM — Benutzerhandbuch

#### 4.1. <a id="starten-und-ansichten-wählen"></a>Starten und Ansichten wählen

Die folgenden Aufrufe sind das vereinbarte Zielbild. `…` steht für die jeweils benötigten bisherigen Eingabe- und Formatoptionen.

| Aufruf | Normale Anwendungslogs im Terminal | Browseransicht |
| --- | --- | --- |
| `trice log …` oder `tlog …` | An, wie bisher | Aus |
| `trice log -web …` | An, wie bisher | An |
| `tlog -web …` | An, wie bisher | An |
| `teo …` | Aus | An |

`teo` ist ein eigenes Binary mit gemeinsamem Loggerkern. Es aktiviert den Observer und keinen normalen Terminal-Logausgang. Es setzt dafür nicht implizit `-loglevel off`; Filter und sonstige ausdrücklich konfigurierte Ausgaben bleiben unabhängig.

>Wenn TEO lange läuft und ein Browserfenster ist dabei offen und dann, zB nach 2 Tagen wird ein weiteres Browserfenster geöffnet: Was passiert dann intern und Was sollte das weitere Browserfenster anzeigen? die Browserfenster wissen ja nichts voneinander.

**Entwurfsvorschlag:** Beim Webstart wird die erreichbare lokale URL knapp auf `stderr` ausgegeben und einmal versucht, sie im Standardbrowser des Serverrechners zu öffnen. Scheitert das Öffnen oder fehlt eine Desktopumgebung, bleiben Server und ausgegebene URL nutzbar. Ein Fehler des Browserstarters beendet nicht die Erfassung. Das Schließen eines Browserfensters beendet den nativen Prozess nicht.

Die Eingabe von Steuerkommandos über `stdin` bei `tlog -web` ist ein späteres, getrenntes Thema. Die erste TEO-Stufe benötigt dafür keine neue Eingabeverarbeitung. Bestehende anderweitige Eingabepfade werden durch TEO nicht umdefiniert.

#### 4.2. <a id="oberfläche-und-einstellungen"></a>Oberfläche und Einstellungen

![TEO focus view and settings overlay](ref/09_teo_spec_draft_v2/assets/teo_view_modes.svg)

*Dieselbe Logfläche mit geschlossenen und geöffneten Einstellungen. Die Abbildung zeigt das Konzept mit englischen Beschriftungen.*

Der größte Teil des Fensters ist für die Logtabelle verfügbar. Eine kompakte Bedienzeile enthält den Zugang zu Einstellungen, Einfrieren/Fortsetzen, Live-Ende und Verbindungsstatus. Es gibt keine dauerhaft breite Seitenleiste oder große Titelfläche.

Die Einstellungen öffnen als überlagernder Bereich. Die zugrunde liegende Viewportbreite und die Spaltenbreiten ändern sich dadurch nicht. Schließen ist über eine sichtbare Schaltfläche, `Esc` und einen Klick außerhalb möglich. Ein kleines Bedienelement zum Wiederöffnen bleibt erreichbar. Ein zeitgesteuertes Verschwinden ist nicht erforderlich.

| Einstellgruppe | Inhalt |
| --- | --- |
| Komponenten | ON/OFF je Spalte; Verfügbarkeit erklären; Standardanordnung wiederherstellen. |
| Nachrichtentags | ON/OFF je Tag einschließlich benutzerdefinierter Tags; „All on“ und „All off“ als Sammelaktionen. |
| Darstellung | Schriftgröße, Zeilenhöhe, Zellabstände, horizontale und vertikale Trennlinien, Farben ON/OFF. |
| Ansicht | Einfrieren/Fortsetzen, Live-Ende, einfache Suche, Ansicht zurücksetzen. |
| Status | Verbindung, begrenzter Verlauf und aufklappbare Werkzeugdiagnosen. |

Lange Einstelllisten scrollen innerhalb des Overlays. Die Anwendung bleibt über Maus und Tastatur bedienbar. Textmarkierung und Kopieren aus der Logansicht bleiben möglich.

#### 4.3. <a id="komponenten-und-tags-auswählen"></a>Komponenten und Tags auswählen

Eine ausgeblendete Spalte entfernt nur die Darstellung dieser Komponente. `tag` OFF blendet die Tagbeschriftung aus; es verändert nicht die Auswahl der Meldungen. `msg` OFF kann eine reine Metadatenansicht ergeben.

Ein ausgeschalteter Nachrichtentag blendet seine Beiträge im vorhandenen Verlauf und bei neuen Ereignissen aus. Die Daten bleiben bis zur regulären Verdrängung im begrenzten Verlauf erhalten und können wieder eingeblendet werden.

Alle bekannten Tags sind bereits beim Öffnen auswählbar, auch wenn noch keine Nachricht dieses Tags empfangen wurde. Aliasnamen desselben Tags sind ein gemeinsamer Auswahlzustand. Untaggierte Ereignisse erhalten einen eigenen Sammelschalter.

Eine per CLI zunächst ausgeschaltete Komponente kann eingeschaltet werden, sofern ihre Daten vorhanden sind. Tatsächlich fehlende Informationen bleiben leer beziehungsweise werden als nicht verfügbar erklärt. TEO erfindet keine Quellzeile und keinen Target-Zeitstempel.

>Es können mehrere Webbrowser sich mit TEO verbinden und zB unterschiedliche Einstellungen haben. Beim Neustart werden die Einstellungen des zuletzt geschlossenen Webbrowsers übernommen, oder?

#### 4.4. <a id="mehrzeilige-meldungen-und-teil-logs-lesen"></a>Mehrzeilige Meldungen und Teil-Logs lesen

![TEO multiline messages and partial-log filtering](ref/09_teo_spec_draft_v2/assets/teo_multiline_fragments.svg)

*Ein mehrzeiliges Ereignis bleibt zusammen. Alle Zellen seiner Tabellenzeile besitzen dieselbe Höhe; Metadaten stehen am oberen Rand.*

**Festgelegt:** Ein Ereignis mit dem Text `Started\nMode: auto\n` erscheint mit zwei sichtbaren Textzeilen innerhalb einer `msg`-Zelle. `file`, `line`, `hs`, `ts` und die übrigen Zellen dieser Tabellenzeile werden entsprechend hoch. Metadaten werden dabei nicht vertikal gestreckt; nur ihre Zellen wachsen.

**Entwurfsvorschlag:** Metadaten sind oben ausgerichtet und werden nicht für jede Textzeile wiederholt. Die genaue Gruppierung aufeinanderfolgender Teil-Logs ist im RM als Anzeigeblockregel beschrieben. Sie erhält ein einzelnes mehrzeiliges Ereignis als zusammenhängende Einheit und erlaubt zugleich zusammengesetzte Meldungen.

Echte Zeilenumbrüche sind unabhängig von der Spaltenbreite. Eine lange einzelne Textzeile bricht beim Schmalziehen nicht automatisch um. Im bereits nativ aufbereiteten Anzeigetext werden die literalen Zeichen Backslash und `n` vom Browser nicht erneut als Zeilenumbruch interpretiert.

>diese Sonderfälle müssen nicht primär implementiert werden, sollten aber beim Design und der Umsetzung berücksichtigt werden.

#### 4.5. <a id="spalten-anordnen-und-skalieren"></a>Spalten anordnen und skalieren

![TEO column movement, resizing and width restoration](ref/09_teo_spec_draft_v2/assets/teo_column_interactions.svg)

*Verschieben am Spaltenkopf und Skalieren an seiner Kante sind getrennte Gesten. Eine ungültige alte Breite wird durch den aktuellen Standard ersetzt.*

Ziehen am Spaltenkopf ändert die Reihenfolge. Ziehen an seiner seitlichen Kante verändert die Breite. Eine Einfügemarkierung zeigt das Ziel beim Umordnen. `Esc` bricht eine noch laufende Geste ab.

Die Breite darf bis null sinken. Dann verschwinden Inhalt, Innenabstand und Trennlinie dieser Spalte vollständig. Ihr ON/OFF-Schalter in den Einstellungen bleibt erreichbar.

Beim erneuten Einschalten wird die letzte bestätigte positive Breite verwendet, sofern sie noch gültig ist. Andernfalls gilt der aktuelle Standard. Andere Spalten werden beim Skalieren nicht automatisch proportional umverteilt.

Die Tabelle kann horizontal scrollen. Für innerhalb einer festen Zelle abgeschnittene Texte öffnet Klick beziehungsweise `Enter` eine temporäre Detailansicht. Diese zeigt den vollständigen Inhalt mit seinen echten Zeilenumbrüchen, ohne Soft-Wrap, horizontal scrollbar und kopierbar. Bei großen Inhalten darf auch diese Ansicht vertikal scrollen.

#### 4.6. <a id="farben-und-kompakte-darstellung"></a>Farben und kompakte Darstellung

Farben werden aus der Ereignis- beziehungsweise Tagzuordnung erzeugt. Verschiedene Beiträge innerhalb einer zusammengesetzten Meldung dürfen unterschiedliche Farben behalten. Eine TEO-eigene Palette ist ausreichend; Terminalfarben müssen nicht exakt übernommen werden.

„Colors off“ stellt die Texte neutral dar und verändert keine Tag-Auswahl. Benutzerdefinierte Tags erhalten ebenfalls eine stabile, lesbare Farbzuordnung. Die erste Umsetzung benötigt keinen Farbeditor und keine vollständige Terminalemulation.

Schriftgröße, Abstand zwischen Textzeilen, vertikaler und horizontaler Zellinnenabstand sowie Trennlinien sind getrennte Einstellungen. Der kompakte Standard verwendet keinen vertikalen Zellinnenabstand und keine sichtbaren Zeilen- oder Spaltentrenner. Unsichtbare Griffzonen an Spaltenkanten dürfen für die Maus gut erreichbar bleiben, ohne zusätzliche sichtbare Breite zu reservieren.

#### 4.7. <a id="verlauf-einfrieren-und-suche"></a>Verlauf, Einfrieren und Suche

TEO bewahrt einen endlichen Verlauf einschließlich ausgeblendeter Tags auf. Die Oberfläche weist zurückhaltend darauf hin, wenn ältere Daten verworfen wurden oder eine Übertragungslücke vorliegt.

>Die Größe des endlichen Verlaufs als CLI Switch? Oder besser zB 1 Million Zeilen festlegen? Wahrscheinlich 10000 Zeilen als Default und CLI Switch -history N einführen für TEO, oder

„Freeze“ hält einen begrenzten Ausschnitt zum Untersuchen fest; die native Erfassung läuft weiter. Tag- und Darstellungsänderungen dürfen diesen Ausschnitt neu darstellen. „Live“ beziehungsweise „Zum Ende“ wechselt zum aktuell noch vorhandenen Liveverlauf.

**Entwurfsvorschlag für die einfache Suche:** Eine literale, standardmäßig nicht zwischen Groß- und Kleinschreibung unterscheidende Suche markiert Treffer in den aktuell ausgewählten und sichtbaren Komponenten des noch vorhandenen Verlaufs. „Weiter“ und „Zurück“ navigieren zwischen Treffern. Sie verändert keine Tagfilter und durchsucht keine bereits verdrängten Daten. Reguläre Ausdrücke und ein zusätzlicher Such-Filtermodus sind nicht erforderlich.

#### 4.8. <a id="werkzeugfehler-erkennen"></a>Werkzeugfehler erkennen

Target-Fehlermeldungen sind normale Trice-Ereignisse und unterliegen der Tag-Auswahl. Werkzeugdiagnosen sind davon unabhängig.

- Startinformationen, Warnungen und Fehler des Werkzeugs gehen an `stderr`, auch bei `teo`.
- Wichtige laufende Werkzeugdiagnosen erscheinen zusätzlich in einem eigenen aufklappbaren Browserbereich. Sie sind keine künstlichen Target-Tags.
- Vor dem erfolgreichen HTTP-Start ist `stderr` der Diagnoseweg. Ein endgültiger Startabbruch liefert einen Fehler-Exitcode.
- Der Browser erkennt einen Verbindungsabbruch und kennzeichnet die angezeigten Daten als nicht mehr live. Die bisherigen Inhalte dürfen lesbar bleiben.
- Eine explizite Lückenmarkierung bleibt auch bei ausgeblendeten Nachrichtentags erkennbar.

Der Diagnosebereich benötigt keinen dauerhaft großen Platz. Wiederholte gleichartige Meldungen können zusammengezählt werden; auch seine Historie ist begrenzt.

#### 4.9. <a id="mehrere-browser"></a>Mehrere Browser

Mehrere Browser auf demselben oder auf erreichbaren anderen Rechnern können dieselbe Serverinstanz betrachten. Die Quelle wird weiterhin nur einmal geöffnet und dekodiert. Jeder View besitzt seine eigenen laufenden Filter, Spalten und Darstellungseinstellungen.

Für andere Rechner muss der Server an einer erreichbaren Netzwerkadresse bereitgestellt werden. Der erste Standard ist lokaler Zugriff. Der konkrete LAN-Adressparameter ist im RM als Vorschlag getrennt vom vereinbarten `-web`-Schalter beschrieben.

#### 4.10. <a id="gespeicherte-ansicht"></a>Gespeicherte Ansicht

**Entwurfsvorschlag:** TEO speichert reine Viewpräferenzen im `localStorage` des Browsers. Die Daten liegen im lokalen Browserprofil, nicht in einer von Trice geschriebenen Projektdatei und nicht auf dem entfernten Loggerrechner. Speicherung kann durch private Sitzungen, gelöschte Websitedaten oder verweigerten Speicherzugriff entfallen. [WEB-STORAGE]

Der Speicher ist an die Origin gebunden: Protokoll, Host und Port. Dieselbe Serveradresse mit anderem Port oder `localhost` statt `127.0.0.1` kann daher eine andere gespeicherte Ansicht ergeben. Es gibt keine automatische Synchronisation zwischen Geräten oder Browserprofilen. [WEB-ORIGIN]

Gespeichert werden Spaltenreihenfolge, Sichtbarkeit, Breiten, letzte positive Breiten, Tag-Auswahl, Farben ON/OFF, Schriftgröße, Abstände, Linien und Zustand des Einstellbereichs. Logs, Geheimnisse, Decoderkonfiguration und CLI-Formatstrings gehören nicht in dieses Objekt.

>Ist es sinnvoll und leicht möglich, die TEO CLI Werte in ein Bash-Skript zu schreiben welches TEO startet und gleichzeitig einen Browser startet? Ich denke ja. Ein zweiter Browser müsste dann anders gestartet werden. Wenn TEO schon läuft und mit dem gleichen Target ein zweiter TEO gestartet wird, gibt es für diesen zweiten TEO einen Werkzeugfehler, da der Port schon belegt ist. Das mnuss vermutlich gar nicht separat spezifiziert werden, da es dem Design inhärent ist. Wenn aber so ein TEO unsichtbar im Hintergrund werkelt, etwa wei er mit & gestartet wurde, dann sollte der User sich kümmern und wir bauen nichts extra, aber es sollte im UM Trouble-Shooting stehen.

### 5. <a id="rm--referenzhandbuch"></a>RM — Referenzhandbuch

#### 5.1. <a id="programmeinstiege-und-webadresse"></a>Programmeinstiege und Webadresse

`-web` ist in diesem Entwurf ein Aktivierungsschalter für `trice log` und `tlog`. `teo` aktiviert denselben Webzweig bereits durch seinen Programmeinstieg. Die Eingabeoptionen, Formatstrings und Tagdefinitionen werden aus demselben CLI-Kern ausgewertet.

**Entwurfsvorschlag für die Adressoption:** `-webAddr host:port`, Standard `127.0.0.1:8080`. Dieser Optionsname ist neu vorgeschlagen; er bezeichnet keinen bereits implementierten Schalter.

~~~sh
teo …                              # Browseransicht
tlog -web …                        # Terminal und Browser
trice log -web …                   # gleicher kombinierter Betrieb
teo -webAddr 0.0.0.0:8080 …         # vorgeschlagener LAN-Betrieb
~~~

>-webAddr ist etwas unhandlich, bitte schlage Alternativen vor, etwa -site oder so. Warum 0.0.0.0 angeben wenn es immer 0.0.0.0 ist? Das kann interne ergänzt werden. Die Portnummer darf nicht mit -port verwechselt werden für den User. Was ist mit den vorhandenen -ipa -ipp, sind die im teo Kontext verwendbar oder durch die DS Option belegt?

`0.0.0.0` ist hier eine Bindeadresse, keine an Benutzer auszugebende Browser-Zieladresse. Ein anderer Rechner verwendet eine tatsächlich erreichbare IP oder einen Namen des Serverrechners sowie den Port. Die URL-Ausgabe muss dazu passen. Ein belegter fester Port wird gemeldet; es erfolgt kein stiller Wechsel auf einen Zufallsport, der die Origin und damit die Präferenzablage verändern würde.

Die LAN-Stufe umfasst bewusst freigegebenen Zugriff im vorgesehenen Netz. Öffentliche Bereitstellung, Kontenverwaltung und eine Internet-Deploymentlösung gehören nicht zum ersten Umfang. Der Standardlistener bleibt lokal.

`-loglevel off` bleibt ein vorhandener Filterwert mit seiner bisherigen Bedeutung. TEO besitzt dafür keine neue Sonderregel. Bei ausdrücklicher Verwendung kann die Browser-Anfangsauswahl entsprechend leer sein; der vollständige Datenabzweig und gültige gespeicherte Ansichten bleiben davon unabhängig. Dieser Filterwert ist keine Voraussetzung für `teo`. [CODE-CLI]

#### 5.2. <a id="begriffe-und-identitäten"></a>Begriffe und Identitäten

| Begriff | Bedeutung |
| --- | --- |
| Ereignis | Ein erfolgreich dekodierter Trice-Aufruf mit seinen Daten, unabhängig von der Zahl enthaltener LF. |
| Ereignisschlüssel | Laufkennung, Quellenkennung und monotone Ereignissequenz; identifiziert ein konkretes Auftreten. |
| Trice-ID | Die im Ereignis enthaltene ID des Trice-Aufrufs; wiederholte Aufrufe können dieselbe ID haben. |
| Beitrag | Ein Ereignisanteil in einer Komponente eines Anzeigeblocks; behält seinen Ereignisschlüssel und Tag. |
| Anzeigeblock | Eine Tabellenzeile, die ein ganzes Ereignis oder mehrere zusammengehörige Teil-Logs enthält. |
| Textzeile | Ein durch echte LF getrennter Teil innerhalb einer Zelle; kein eigenständiger Tabellenrecord. |
| Ansicht | Die Projektion gespeicherter Blöcke nach Tag-, Komponenten- und Darstellungswahl eines Browsers. |

Die Trennung von Trice-ID und Ereignisidentität verhindert, dass wiederholte Meldungen einander überschreiben. Der vorhandene `ApplicationRecord` ist ein Ausgangspunkt, aber noch kein vollständiges TEO-Präsentationsmodell. [CODE-RECORD]

>Bitte erläutere die Begriffe genauer. Verwende in der nächsten deutschen Version die adäquaten englischen Begriffe. Wenn du in Deutsch schreiben sollst, ist damit nicht gemeint umständliche und unverständliche Wörter zu nehmen. Alle Fachbegriffe auf Englich aber den Text in Deutsch.
>
>Ereignisschlüssel: Ist das hs + ts + prefix + ID + Msg + suffix? 
>Laufkennung: Ist das Targetstamp?
>Quellenkennung: Ist damit die Location-Information gemeint?
>monotone Ereignissequenz: Ist damit der CYCLE_COUNTER gemeint?

#### 5.3. <a id="komponentenvertrag"></a>Komponentenvertrag

| Schlüssel | Inhalt | Regel |
| --- | --- | --- |
| `file` | Quelldatei | Aus einer verfügbaren Quellzuordnung; keine Textheuristik. |
| `line` | Quellzeile | Unabhängig von `file` schaltbar. |
| `hs` | Hostzeitstempel | Beim Erfassen festhalten; beim Neuzeichnen nicht neu erzeugen. |
| `ts` | Target-Zeitstempel | Nur bei vorhandenem Wert; native Formatsemantik erhalten. |
| `id` | Trice-ID | Auch bei anfänglich verborgener ID erhalten, sofern verfügbar. |
| `prefix` | CLI-Präfix | Vom nativen Präsentationsadapter formatierter Inhalt. |
| `msg` | Meldungsinhalt | Geordnete Beiträge einschließlich echter LF und ihrer Herkunft. |
| `tag` | Beschriftung der beteiligten sichtbaren Tags | Eigenständige Komponente; keine Filterfunktion. |
| `postfix` | CLI-Nachspann | UI-Bezeichnung; kein behaupteter Name eines vorhandenen CLI-Schalters. |
| weitere | Explizit angebotene Komponente | Gleicher Vertrag für Schlüssel, Verfügbarkeit, Format und Geometrie. |

>ts ist ein target stamp und nicht notwendigerweise ein timestamp
>WElcher begriff ist korrekt: postfix oder suffix?

Der Adapter liefert eine initiale vollständige Komponentenreihenfolge. Benutzeraktionen verändern danach die Ansichtsreihenfolge. Schlüssel sind von Anzeigenamen getrennt.

> In den Settings sollte ein Default-Button zum Rücksetzen aller Einstellungen existieren für den Fall etwas geht gar nicht mehr

Für das spätere Einblenden einer anfangs ausgeschalteten Komponente wird eine explizite gültige native Formatierung erhalten; fehlt sie wegen einer Anzeige-OFF-Einstellung, verwendet der Adapter den dokumentierten nativen Standard. Tatsächlich fehlende Daten werden dadurch nicht ergänzt.

Alle Anzeigezeichenfolgen werden nativ aus den aktuellen CLI-Formaten erzeugt. Der Browser zerlegt keine fertige Terminalzeile anhand von Doppelpunkten oder Leerzeichen und formatiert große Ganzzahlen nicht erneut über JavaScript-Zahlen. Eine konfigurierte Dezimalstelle, führende Null oder absichtliche Ausrichtung bleibt Bestandteil des Komponenteninhalts.

> Zeilennummern immer rechtsbündig, führende spaces, wie %8d dabei ignorieren, da jetzt spalten da sind.

**Entwurfsvorschlag für kombinierte Formate:** Reine Trennliterale, etwa der Doppelpunkt zwischen `file` und `line`, erhalten eine ausdrückliche Zuordnung. Sie erscheinen nur, wenn die betroffenen Komponenten sichtbar und in ihrer ursprünglichen Gruppenreihenfolge benachbart sind. Werden Spalten getrennt, vertauscht oder ausgeblendet, entfällt das reine Verbindungsliteral. Ein Doppelpunkt innerhalb des tatsächlichen Dateinamens bleibt immer erhalten. Das verhindert beim Umordnen verwaiste Trennzeichen.

Der Formatadapter muss benutzerdefinierte Präfixe/Nachspänne von Meldungsinhalt unterscheiden. Er darf weder einen bereits in `msg` enthaltenen Teil erneut als `prefix` duplizieren noch CLI-Literale unbemerkt entfernen. Die genaue Zerlegung ist mit vorhandenen Formatbeispielen zu testen.

#### 5.4. <a id="anzeigeblöcke-und-echte-zeilenumbrüche"></a>Anzeigeblöcke und echte Zeilenumbrüche

**Entwurfsvorschlag, neu in v2:** Ein Ereignis wird für die normale Darstellung nicht über mehrere Tabellenzeilen verteilt. Solange ein Anzeigeblock offen ist, werden folgende Ereignisse derselben Quelle und desselben Laufs angefügt. Ein Ereignis, dessen effektiver Meldungstext mit LF endet, schließt den Block. Interne LF bleiben innerhalb der `msg`-Zelle.

Die Gruppierung arbeitet auf dem nativen effektiven Meldungstext, einschließlich ausdrücklich gewählter nativer Nachrichtentransformationen wie zusätzlichem Abschluss-LF, vor der Viewfilterung. Präsentations-LF in anderen Komponenten dürfen deren Zellen erhöhen, begründen aber keine zusätzlichen Ereignisgrenzen. CRLF gilt als ein Zeilentrenner. Ein einzelnes CR wird nicht als Bildschirmsteuerbefehl interpretiert; die Behandlung nichtdruckbarer Zeichen muss im Adapter konsistent und testbar sein.

Die vorhandene native Escape-Aufbereitung, etwa `DecodeDisplayEscapes`, wird vor dieser Gruppierung genau einmal berücksichtigt. Der übertragene Anzeigetext enthält danach echte Steuerzeichen beziehungsweise ausdrücklich literalen Text. Der Browser führt keine zweite Escape-Auflösung aus. Beispiele mit einem literalen Backslash beziehen sich auf diesen bereits aufbereiteten Text und nicht auf eine noch auszuwertende C-Formatzeichenfolge oder JSON-Transportkodierung. [CODE-LINES]

>Die Farbsteuerungsinformation ist in den Tags wie zB "msg:". Da Teo eigene Farben verwenden darf spielen doch die Farbcodes in lineTransformerANSI.go keine Rolle, oder wie ist das gemeint? Etwa nur Backslash n oder so?

Diese Regel ist eine neue Browsergruppierung. Der heutige Line Composer schließt bei jedem LF eine Terminalzeile; sein unverändertes Verhalten wird für die TEO-Tabelle ausdrücklich nicht behauptet. Die Terminalausgabe behält ihre bisherige Zusammensetzung. [CODE-LINES]

**Abschluss-LF:** Genau der letzte LF eines abgeschlossenen Blocks dient als Blockabschluss und erzeugt keine zusätzliche leere Anzeigezeile. Weitere LF bleiben sichtbar. Ein leerer ausgewählter Inhalt hat mindestens eine Textzeile.

| Effektiver Ereignisstrom | Tabellenblöcke und `msg`-Textzeilen |
| --- | --- |
| `Started\nMode: auto\n` | Ein Block, zwei Textzeilen: `Started` und `Mode: auto`. |
| `A\nB` | Ein offener Block, zwei Textzeilen. |
| `A\nB`, danach `C\n` | Ein abgeschlossener Block mit `A` und `BC`. |
| `ready\n\n` | Ein Block mit `ready` und einer echten leeren Textzeile. |
| `\n` | Ein Block mit einer leeren Textzeile. |
| `A`, danach `B\n` | Ein Block mit `AB`. |
| `A\n`, danach `B\n` | Zwei Blöcke. |
| Die beiden Zeichen `\` und `n` im Nutztext | Kein zusätzlicher Zeilenumbruch. |

Die Anwendung muss letzte leere Textzeilen ausdrücklich erhalten; ein HTML-Element, das einen abschließenden LF optisch verschluckt, erfüllt diese Regel nicht. Der gespeicherte Ereignistext bleibt unverändert. Entfernt wird nur die zusätzliche Anzeigehöhe für den einen strukturellen Blockabschluss.

>Es gibt den CLI Switch -addNL, den manche User verwenden. Das darf nicht vergessen werden.

#### 5.5. <a id="tagprojektion-innerhalb-eines-blocks"></a>Tagprojektion innerhalb eines Blocks

Blockzuordnung und strukturelle LF werden aus dem ungefilterten Strom bestimmt. Erst anschließend werden Beiträge projiziert.

**Entwurfsvorschlag zur Erhaltung der Struktur:** Tag OFF entfernt die zugeordneten Textanteile, erhält aber die zuvor erkannten strukturellen LF innerhalb eines noch sichtbaren Blocks sowie dessen Abschlussgrenze. Dadurch werden Inhalte vor und nach einem ausgeblendeten Zeilentrenner nicht versehentlich verbunden. Ein Block ohne ausgewähltes Ereignis wird ganz ausgeblendet. In teilweise sichtbaren Blöcken können strukturelle Leerzeilen verbleiben.

| Ereignisse | Auswahl | Erwartete Ansicht |
| --- | --- | --- |
| INFO `A`, DEBUG `D`, INFO `B\n` | DEBUG OFF | Ein Block `AB`. |
| INFO `A`, DEBUG `D\n`, INFO `B\n` | DEBUG OFF | Zwei Blöcke `A` und `B`. |
| INFO `A`, DEBUG `D\nE`, INFO `B\n` | DEBUG OFF | Ein Block mit zwei Textzeilen `A` und `B`. |
| DEBUG `D1\nD2\n`, INFO `OK\n` | DEBUG OFF | Nur der separate Block `OK`. |
| INFO `count=`, DEBUG `42`, INFO `\n` | DEBUG OFF | Ein Block `count=`. |
| INFO `error: user text\n` | INFO ON, ERROR OFF | Unverändert sichtbar; keine Klassifizierung anhand des Textes. |

Ein reiner LF-Beitrag bleibt als Ereignis mit Tag bekannt. Seine Auswahl kann daher eine beabsichtigte Leerzeile erzeugen, auch wenn kein druckbares Zeichen übrig bleibt. Reine Struktur ohne irgendein ausgewähltes Ereignis erzeugt dagegen keinen leeren Geisterblock.

> Bitte mit Beispiel illustrieren.

Die Regel zu internen LF ist eine ausdrücklich überprüfbare Entwurfsentscheidung. Sie konkretisiert die bisherige Vorgabe, durch Filterung keine getrennten Inhalte zusammenzukleben; sie ist keine bereits vorhandene Implementierung.

#### 5.6. <a id="metadaten-gemischter-blöcke"></a>Metadaten gemischter Blöcke

**Entwurfsvorschlag:** Die kompakten Zellen `file`, `line`, `hs`, `ts` und `id` beziehen sich auf das erste aktuell ausgewählte Ereignis des Blocks. Beim Ausblenden dieses Ereignisses wechseln sie zum nächsten ausgewählten Ereignis. Seine bereits erfassten Texte bleiben unverändert.

`msg` erhält alle sichtbaren Beiträge in Reihenfolge. Die `tag`-Zelle zeigt die beteiligten ausgewählten Taganzeigen in der Reihenfolge ihres ersten Auftretens, ohne Duplikate; ein dezenter visueller Separator genügt. Alle Ereignisidentitäten und Metadaten bleiben intern erhalten. Bei gemischter Herkunft soll eine kleine Kennzeichnung beziehungsweise die Detailansicht diese Herkunft nachvollziehbar machen.

> Bitte am Beispiel illustrieren.

**Entwurfsvorschlag für Präfix und Nachspann:** Die vorhandenen allgemeinen CLI-Prefix-/Suffixwerte erscheinen in TEO einmal pro Anzeigeblock und verwenden den gewählten Metadatenbezug. Ihre bisherige Wiederholung je Terminalzeile wird für die mehrzeilige TEO-Zelle nicht übernommen. Alias-/Tagpräfixe innerhalb einer Nachricht bleiben ereignisbezogene Nachrichtenanteile, verschwinden mit deren Auswahl und werden nicht zusätzlich in diese Spalten kopiert. Der Adapter kennzeichnet diesen Geltungsbereich; er wird nicht anhand fertigen Textes geraten.

#### 5.7. <a id="gemeinsame-zellhöhe"></a>Gemeinsame Zellhöhe

Alle Zellen eines Blocks besitzen dieselbe Gesamthöhe. Die Höhe richtet sich nach dem höchsten sichtbaren Zellinhalt und den aktuellen Darstellungsparametern. `msg` ist gewöhnlich bestimmend; mehrzeilige Inhalte anderer Komponenten werden ebenfalls berücksichtigt.

Für eine einfache Monospace-Darstellung mit einheitlichen Parametern gilt sinngemäß:

~~~text
Zeilenhöhe = Schriftgröße × line-height-Faktor
Blockhöhe  = max(Textzeilen je sichtbarer Zelle, mindestens 1)
             × Zeilenhöhe
             + oberer und unterer Innenabstand
             + gegebenenfalls sichtbare horizontale Linie
~~~

Diese Formel ist eine Layoutvorgabe, kein Ersatz für Messung und Rundung im Browser. Inhalte dürfen nicht überlappen oder vertikal abgeschnitten werden. Text und Metadaten stehen oben; die Schrift wird durch eine größere Zelle nicht gedehnt.

Bei `msg` OFF richtet sich die Höhe nach den übrigen sichtbaren Komponenten. Werden alle Komponenten ausgeschaltet, bleibt ein Hinweis „Keine Komponente sichtbar“ mit Zugang zu den Einstellungen erreichbar; der Datenempfang läuft weiter.

>Wie soll mit strukturierten Daten umgegangen werden? Je Key eine Extra Spalte für die Values?

Kein Soft-Wrap bedeutet nicht feste Zeilenhöhe. Die Virtualisierung muss variable Blockhöhen, nachträglich ergänzte Teil-Logs und Darstellungsänderungen berücksichtigen.

#### 5.8. <a id="spaltenreihenfolge-und-breitenzustand"></a>Spaltenreihenfolge und Breitenzustand

Je Komponente werden `widthPx` und `lastPositiveWidthPx` gespeichert. Die vollständige `columnOrder` enthält auch verborgene Komponenten. Umordnen bewegt eine Komponenten-ID vor beziehungsweise hinter eine Ziel-ID; die relative Reihenfolge aller nicht bewegten IDs bleibt erhalten.

Eine verborgene Spalte bleibt Bestandteil dieser vollständigen Ordnung. Beispiel: `[file, line, msg, tag]` mit verborgenem `line`; `msg` vor `file` ziehen ergibt `[msg, file, line, tag]`. Beim Wiedereinblenden erscheint `line` wieder an dieser Stelle. Breiten und Sichtbarkeit folgen der ID, nicht einer numerischen Position.

**Entwurfsvorschlag:** Ein kleiner Bewegungsabstand unterscheidet Klick und Drag. Die Resize-Kante hat Vorrang vor Header-Drag. Während einer Geste ist Pointer-Capture zulässig; Abbruch oder `Esc` stellt den Zustand vor der Geste wieder her. Eine sichtbare Einfügemarkierung und horizontales Randscrollen erleichtern das Umordnen außerhalb des sichtbaren Ausschnitts. Eine alternative Verschiebemöglichkeit in der Komponentenliste unterstützt Tastaturbedienung.

`widthPx = 0` bedeutet verborgen, einschließlich Padding, Border und reserviertem Abstand. Bei positivem Loslasswert unter `min` wird die Spalte nach diesem Entwurf verborgen. Ein gültiger positiver Loslasswert wird übernommen.

`lastPositiveWidthPx` ist der letzte **abgeschlossene gültige Benutzerwert**. Zwischenstände beim Ziehen von 240 auf null überschreiben ihn nicht. Automatische Anpassungen bei Fensteränderung überschreiben ihn ebenfalls nicht.

#### 5.9. <a id="wiederherstellen-einer-breite"></a>Wiederherstellen einer Breite

Vor ON sowie beim Wiederherstellen einer gespeicherten sichtbaren Spalte werden die aktuellen Grenzen aus dem tatsächlich verfügbaren Log-Viewport bestimmt. Es gilt `0 < min <= default <= max`.

~~~text
restore(lastPositive, min, max, default):
    wenn lastPositive endlich ist und min <= lastPositive <= max:
        verwende lastPositive
    sonst:
        verwende default
~~~

Eine ungültige gespeicherte Breite wird **nicht** auf den nächstgelegenen Grenzwert geklemmt. Bei `min=60`, `max=300`, `default=160` ergibt sowohl 420 als auch 40 den Wert 160. Die Grenzwerte 60 und 300 selbst sind gültig.

**Entwurfsvorschlag für positive Viewportbreite W:**

~~~text
min(W)     = min(baseMin, W)
max(W)     = W
default(W) = clamp(baseDefault, min(W), max(W))
~~~

Nur der aktuelle Standard wird hier in sein gültiges Intervall gebracht. Die Summe aller Spaltenbreiten darf größer als W sein; dafür besteht horizontales Scrollen. Bei noch nicht messbarem W wird die Wiederherstellung aufgeschoben.

Gespeicherte sichtbare Breiten werden gegen dieselben Grenzen geprüft. Gespeicherte Breite null bleibt null; der Wiederherstellungswert wird erst bei ON geprüft. Ein kleineres Fenster kann sichtbare Breiten durch den aktuellen Standard ersetzen, ohne verborgene Spalten einzublenden oder den letzten bestätigten Benutzerwert zu verlieren.

Beim Laden einer sichtbaren Spalte wird `widthPx` validiert. Beim Wiedereinblenden einer verborgenen Spalte wird `lastPositiveWidthPx` validiert. Sind beispielsweise `widthPx=160` und `lastPositiveWidthPx=420` beide gültig, bleibt die bereits sichtbare Spalte beim Laden 160 breit; erst nach OFF/ON darf 420 wiederhergestellt werden.

#### 5.10. <a id="farben-abstände-und-präferenzen"></a>Farben, Abstände und Präferenzen

Farben werden über bekannte Tagidentitäten auf erlaubte TEO-Stile abgebildet. Der Standard färbt die zugehörigen Meldungsbeiträge; gemischte Blöcke erhalten keine pauschale Gesamtfarbe. CLI-Farbinformationen können die Zuordnung unterstützen, sind aber kein Auftrag zur identischen ANSI-Wiedergabe. ANSI-Steuerfolgen und Logtext werden nicht als HTML, Skript oder Terminalkommando ausgeführt.

Der folgende Satz ist ein **Vorschlag für erste Standards**, keine gemessene optimale Konfiguration:

| Parameter | Vorgeschlagener Standard |
| --- | --- |
| Schrift | Verfügbare Monospace-Schrift, 14 CSS-Pixel. |
| Schriftgrößenbereich | 8 bis 32 CSS-Pixel. |
| `line-height` | 1,15; Bereich etwa 1,0 bis 2,0, ohne vertikales Abschneiden. |
| Vertikaler Zellinnenabstand | 0 CSS-Pixel je Seite; einstellbar etwa 0 bis 8. |
| Horizontaler Zellinnenabstand | 2 CSS-Pixel je Seite; einstellbar etwa 0 bis 12. |
| Zeilen-/Spaltentrenner | Beide OFF; bei ON jeweils eine dezente Linie. |
| Farben | ON; abschaltbar. Keine Farben als einziges Mittel zur Identifikation. |
| Positive Grundmindestbreite | 16 CSS-Pixel, angepasst an den aktuellen Viewport. |
| Grundstandardbreiten | `file 240`, `line 64`, `hs 160`, `ts 128`, `id 80`, `prefix 96`, `msg 480`, `tag 112`, `postfix 96`. |
| Einstellungen beim ersten Öffnen | Geschlossen. |
| Soft-Wrap | Aus. Echte LF bleiben erhalten. |
| Suche / Freeze / Scrollposition | Flüchtiger Zustand; nach erneutem Öffnen beginnt die Ansicht live. |

Spaltenbreiten bezeichnen die gesamte äußere Spaltenbreite einschließlich eigener Innenabstände und Linien. Eine Änderung der Dichte darf nicht unbemerkt die gespeicherte äußere Breite vergrößern. Die Spaltengeometrie muss diese Größen konsistent berücksichtigen.

**Entwurfsvorschlag für schmale Spalten:** Eine feste äußere Box hält die vorgegebene Breite auch dann ein, wenn angeforderte Innenabstände und Linien rechnerisch mehr Platz benötigen. Die effektiven inneren Abstände werden innerhalb dieser Box begrenzt; Inhalt wird nötigenfalls abgeschnitten und bleibt über die Detailansicht zugänglich. Gespeicherte Wunschabstände und Breiten ändern sich dadurch nicht. Auch 16 Pixel Außenbreite bei zweimal 12 Pixel angefordertem Padding dürfen keine breitere Spalte erzeugen. Bei Breite null entfällt die gesamte Box.

**Entwurfsvorschlag für den Präferenzschlüssel:** `trice.teo.view.v1:default`. Die `v1` bezeichnet die erste TEO-Präferenzschema-Version und ist unabhängig von der Dokumentversion v2. Das frühere TLV-Schema war ein Entwurf; eine automatische Migration wird nicht als vorhandene Pflicht vorausgesetzt.

Ein Beispielobjekt, keine öffentliche Import-/Export-API:

~~~json
{
  "schemaVersion": 1,
  "columnOrder": ["file", "line", "hs", "ts", "id", "prefix", "msg", "tag", "postfix"],
  "columns": {
    "file": { "widthPx": 0, "lastPositiveWidthPx": 240 },
    "msg": { "widthPx": 480, "lastPositiveWidthPx": 480 }
  },
  "tags": { "INFO": true, "DEBUG": false, "MY_SENSOR": true },
  "colorsEnabled": true,
  "fontSizePx": 14,
  "lineHeightFactor": 1.15,
  "paddingBlockPx": 0,
  "paddingInlinePx": 2,
  "rowRules": false,
  "columnRules": false,
  "settingsOpen": false
}
~~~

Beim Öffnen bilden aktuelle Beschreibung, CLI-Anfangsauswahl und aktuelle Standards den Ausgangszustand. Darüber werden ausschließlich bekannte gültige Präferenzen gelegt. Neue Komponenten und Tags erhalten ihre aktuellen Anfangswerte. Fehlende Komponenten-IDs werden aus einer gespeicherten Ordnung entfernt, doppelte IDs verworfen und neue IDs in Adapterreihenfolge angehängt.

Danach werden Breiten und Darstellungswerte validiert. Ungültige Einzelwerte erhalten ihren jeweiligen Standard. Ein beschädigtes Objekt oder fehlender Speicherzugriff lässt die Ansicht mit flüchtigen Einstellungen weiterarbeiten; ein kleiner Hinweis genügt. Fremde Websitedaten werden nicht gelöscht.

Mehrere offene Tabs arbeiten unabhängig. Das zuletzt gespeicherte Profil ist der Startzustand eines später geöffneten Tabs; bereits geöffnete Ansichten werden durch Änderungen anderer Tabs nicht ungefragt umgestellt. „Ansicht zurücksetzen“ entfernt nur den TEO-Schlüssel und verwendet die aktuellen Anfangswerte. Logs und aktuelle CLI-Formate werden dabei nicht verändert. [WEB-STORAGE-USE]

### 6. <a id="innere-umsetzung"></a>Innere Umsetzung

#### 6.1. <a id="gemeinsamer-nativer-kern"></a>Gemeinsamer nativer Kern

![TEO data flow and separate diagnostics](ref/09_teo_spec_draft_v2/assets/teo_data_flow.svg)

*Ein nativer Datenstrom versorgt die bisherigen Ausgänge und den unabhängigen TEO-Zweig. Die Auswahl des Programmeinstiegs entscheidet über die normale Terminalausgabe.*

Die vorhandenen Programmeinstiege sind die Grundlage: `tlog` ruft den gemeinsamen `LogHandler` auf; `trice log` verwendet denselben Logpfad. Ein dünner Einstieg `cmd/teo` soll diesen Kern mit aktiviertem Webzweig und deaktiviertem Terminal-Logziel verwenden. Die internen Startparameter müssen deshalb Ausgabemodus und Logselektion voneinander trennen. [CODE-ENTRY] [CODE-HANDLER]

Die Quelle wird einmal geöffnet. Die native Dekodierung läuft einmal. Der TEO-Abzweig liegt nach erfolgreicher Ereignisdekodierung, aber vor `ApplicationEventAllowed(...)` und vor einer VIS-Regel, die normale Ausgabe unterdrückt. Das Umleiten einer bereits gefilterten stdout-Ausgabe genügt nicht. [CODE-TRANSLATOR]

Die bisherige CLI-/VIS-Verarbeitung behält ihre Filterentscheidungen. Das Aktivieren von TEO erzeugt keine zweite Targetverbindung und keine zusätzliche binäre Dekodierung. Browseraktionen verändern keine Loggeroptionen.

#### 6.2. <a id="präsentationsadapter-und-unveränderliche-daten"></a>Präsentationsadapter und unveränderliche Daten

Der Adapter ergänzt Quellzuordnung, erfasste Hostzeit, native Komponentenformatierung und den vollständigen Tagkatalog. Er liefert Daten, die unabhängig von aktueller Browserauswahl und anfänglicher CLI-Sichtbarkeit verwendbar sind.

Ein publiziertes Ereignis besitzt seine Texte und Metadaten als unveränderlichen Snapshot. Wiederverwendete Decoderpuffer dürfen bereits wartende oder gespeicherte Ereignisse nicht ändern. Die aktuell ausgegebene JSON-/KV-Präsentation darf nicht ungeprüft als Ersatz verwendet werden, weil dort bereits Ausgabeentscheidungen und optionale Metadaten wirksam sind. [CODE-RECORD] [CODE-STRUCTURED]

Für eine zunächst ausgeschaltete Komponente liefert der Adapter bei vorhandenen Daten weiterhin eine gültige native Darstellung: explizites konfiguriertes Format, andernfalls dokumentierter nativer Standard. Ein bloßes Anzeige-OFF darf die spätere Einblendbarkeit nicht zerstören. Eine ausdrücklich nicht geladene Quellzuordnung wird dagegen nicht stillschweigend nachgeladen.

Zustandsbehaftete Zeitformate erhalten einen eigenen TEO-Zustand je Quelle, Lauf und betroffenem Zeitfeld. Er wird aus dem ungefilterten empfangenen Ereignisstrom fortgeschrieben und beeinflusst den Zustand der bisherigen Ausgänge nicht. Viewfilter und Wiederzeichnen berechnen vergangene Deltas oder Unwrap-Ergebnisse nicht erneut. Eine TEO-Zeitdifferenz bezieht sich damit auf die definierte ungefilterte Referenz, nicht plötzlich auf das vorherige sichtbare Ereignis. [CODE-STAMPS]

#### 6.3. <a id="semantischer-vertrag"></a>Semantischer Vertrag

Die folgende Tabelle beschreibt notwendige Informationen. Sie ist keine fertige öffentliche JSON-Grammatik und insbesondere keine Festlegung eines späteren DS-Datenstroms.

| Information | Erforderlicher Inhalt |
| --- | --- |
| Beschreibung | Schema-Version, Quellenkennung, Laufkennung, Beschreibungsrevision, geordnete Komponenten und deren Verfügbarkeit/Anfangssichtbarkeit, native Formatzuordnung, Tagkatalog und CLI-Anfangsauswahl. |
| Ereignis | Stabiler Ereignisschlüssel, monotone Sequenz, Tagidentität, tatsächlich verfügbare Metadaten, effektiver Meldungstext, formatierte Komponententexte und Beitragszuordnung. |
| Blockzuordnung | Stabiler Blockschlüssel, Zugehörigkeit der Ereignisse, offen/abgeschlossen/unvollständig und strukturierte LF. |
| Status | Verbindung, Laufwechsel, Puffergrenzen und aufgetretene Lücken. |
| Diagnose | Eigenständige Werkzeugmeldung mit Schweregrad, Zeitpunkt und begrenztem Wiederholungszähler. |

Lauf-, Ereignis- und Sequenzkennungen sind für den Browser undurchsichtige, verlustfrei übertragene Schlüssel; sie dürfen nicht durch gerundete Zahlenkonvertierung verwechselt werden. Ein fehlender Wert besitzt einen ausdrücklichen Verfügbarkeitszustand.

Neue Metadaten nach einem bestehenden TIL-/LI-Reload erhalten eine neue Beschreibung beziehungsweise Revisionszuordnung. Neue Ereignisse müssen zur passenden Beschreibung gehören. Bereits formatierte Vergangenheit wird nicht anhand einer anderen TIL neu gedeutet. Alte Beschreibungen werden nur so lange gehalten, wie noch vorhandene Ereignisse sie benötigen.

**Entwurfsvorschlag:** Die native TEO-Pipeline bildet die Blockzuordnung vor der Auslieferung. Der Browser projiziert diese ungefilterten Blöcke für seinen View. Snapshot und anschließende Livepakete müssen an einer definierten Sequenzgrenze anschließen, damit beim Verbindungsaufbau weder Doppelungen noch unmarkierte Lücken entstehen.

#### 6.4. <a id="http-liveübertragung-und-oberfläche"></a>HTTP, Liveübertragung und Oberfläche

**Entwurfsvorschlag:** HTTP liefert eingebettete statische Dateien und die Anfangsbeschreibung; ein WebSocket liefert gebündelte Ereignisse, Blockaktualisierungen und Status. Es wird zunächst ein Liveprotokoll implementiert. Technische Empfangsbestätigungen dienen nur der Auslieferung an diesen Client und erlauben keine Targetsteuerung.

>Tool Messages, wie invalid cycle Counter etwa durch datenabriss sollte TEO auch geeignet anzeigen können. Im Normalen Datenstrom ist m.E. sinnvoll. Fehlende Komponenten, etwa ist dann keine ID vorhanden, lassen die Felder leer oder füllen sie mit einem Grauschleier.

>Die -stat statistik bräuchte nicht am Ende kommen, sondern könnte live mitgeführt werden, ggf in einer separaten Ansicht. Das sollte noch genauer spezifiziert werden.

Die Dateien sollen über `go:embed` im nativen Binary verfügbar sein. Die Oberfläche benötigt keine externen CDNs, Fonts oder Cloud-Dienste zur Laufzeit. Einfaches HTML, CSS und JavaScript beziehungsweise TypeScript sind ausreichend; ein großes Frontend-Framework ist keine Voraussetzung. [GO-EMBED]

>Was ist mit Go GUI Libs? Ist das ein völlig anderer Ansatz? Bitte kurz die Unterschiede skizzieren, besser als Appendix, denn es hat in dieser Spec wohl keine Relevanz, oder?

Die Darstellung erhält echte LF und Leerzeichen ohne Soft-Wrap, beispielsweise mit dem Verhalten von `white-space: pre`. Darauf allein darf die Behandlung letzter leerer Textzeilen nicht vertrauen; diese ist anhand des RM explizit abzubilden. [WEB-WHITESPACE]

Eine virtualisierte Liste rendert sichtbare Blöcke und einen begrenzten Vorlauf. Die Position eines Blocks darf nicht aus „Index mal feste Höhe“ berechnet werden. Höhen werden nach stabiler Block-ID verwaltet und nach Ergänzung, Filterung, Schrift-/Abstandsänderung oder Verfügbarkeitsänderung neu bestimmt.

Beim Nachmessen bleibt der Scrollanker aus Block-ID und Offset erhalten. Ist der Anker verdrängt worden, wird ein nachvollziehbarer nächster vorhandener Bezug mit Verlaufsstatus verwendet. Aktives Live-Follow folgt dem Ende; manuelles Zurückscrollen löst dieses Folgen bis zur ausdrücklichen Rückkehr zum Ende. Resize-Beobachtung kann tatsächliche Größenänderungen erfassen. [WEB-RESIZE]

Logtexte werden als Text gerendert. Nutzdaten wie `<script>`, CSS oder Escape-Sequenzen dürfen keine ausführbare Wirkung erhalten. Stile stammen aus kontrollierten Paletten. Kopieren liefert den angezeigten Inhalt einschließlich echter LF und eine nachvollziehbare Kennzeichnung bereits gekürzter Daten.

#### 6.5. <a id="werkzeugdiagnosen-und-lebenszyklus"></a>Werkzeugdiagnosen und Lebenszyklus

Der heutige innere Loop kennt getrennte Ausgabe- und Diagnosewriter; der Aufrufer koppelt sie im Textmodus teilweise wieder. Für TEO muss die Trennung vom Programmeinstieg bis zum Decoderpfad durchgängig sein. Ein globales `io.Discard` auf einem gemeinsamen Writer wäre dafür keine hinreichende Lösung. [CODE-TRANSLATOR] [CODE-HANDLER]

Werkzeugdiagnosen werden an `stderr` und, sobald verfügbar, zusätzlich an einen begrenzten Browser-Diagnosekanal geleitet. Sie durchlaufen weder Nachrichtentagfilter noch den Anzeigeblock-Assembler für Target-Logs. Startfehler dürfen auch dann nicht verloren gehen, wenn noch kein HTTP-Listener existiert.

Browser schließen, WebSocket trennen oder einen View einfrieren beendet die native Erfassung nicht. Der native Prozess wird über seinen regulären Prozess-Lebenszyklus beendet. Das erstmalige Schließen des letzten Browserfensters löst keinen automatischen Shutdown aus.

Ein nativer Neustart bekommt eine neue Laufkennung. Eine Wiederverbindung mit demselben noch laufenden Prozess darf nur tatsächlich vorhandenen Verlauf nachliefern. Ein bereits verdrängter Bereich wird als Lücke ausgewiesen; nach Neustart wird kein alter offener Block fortgesetzt.

#### 6.6. <a id="begrenzter-speicher-und-überlast"></a>Begrenzter Speicher und Überlast

**Festlegung des Entwurfs:** Ein Browser darf den neuen TEO-Zweig nicht zu einer blockierenden Rückwirkung auf die Erfassung machen. Das bedeutet keine Behauptung, dass sämtliche bisherigen Trice-Ausgänge schon entkoppelt sind; beispielsweise enthält der aktuelle VIS-Pfad synchrone Schreiboperationen. [CODE-VIS]

> Ist es für die einfache Testbarket ratsam einen Steuerkanal in TEO hinain zu haben, der die Mausbedienung emulieren kann? Dass so etwas später ein Userinterface werden könnte ist nicht ausgeschlossen. Wir wollen es jetzt aber einfach halten und nur verfolgen, wenn davon die Tests profitieren.

Der Capture-Schritt ist zeitlich und mengenmäßig begrenzt. Er darf nicht auf einen Browser, HTTP-Write oder eine volle Clientqueue warten. Native Erfassung, Ereignissnapshots, Formatierung und Auslieferung benötigen klar getrennte Verantwortlichkeiten.

Begrenzungen berücksichtigen Ereignisanzahl, Nutzdatenmenge, Blockgröße, Textzeilenanzahl, Clientqueues und Clientanzahl. Nur „maximal so viele Ereignisse“ reicht bei einem einzigen sehr großen Ereignis nicht aus.

**Erste Mess- und Implementierungswerte, ausdrücklich Vorschläge:**

| Bereich | Vorschlag |
| --- | --- |
| Liveverlauf | Höchstens 10.000 Ereignisse und 16 MiB gespeicherte Nutzdaten; zuerst erreichte Grenze gilt. |
| Einzelereignis | Höchstens 256 KiB über alle erfassten Komponententexte sowie höchstens 4.096 sichtbare Textzeilen. |
| Offener Block | Höchstens 1 MiB, 2.048 Ereignisse oder 4.096 Textzeilen; zuerst erreichte Grenze gilt. |
| Clientqueue | Höchstens 1 MiB oder 256 wartende Pakete, plus begrenzter Writer-Puffer. |
| Gleichzeitige Browserverbindungen | Zunächst höchstens 8; weitere Verbindungen erhalten einen verständlichen Status. |
| Freeze | Höchstens eine zusätzliche Momentaufnahme innerhalb derselben Verlaufsgrenzen je View. |
| Werkzeugdiagnosen | Höchstens 200 Einträge und 256 KiB; Wiederholungen zusammenfassen. |

>Bitte erläutere die Begriffe genauer und begründe die Zahlen. 

Diese Nutzdatengrenzen sind kein zugesichertes Gesamt-RAM-Limit. Indizes, Objektverwaltung, virtuelle Höhen und Transportpuffer sind zusätzlich zu begrenzen und zu messen. Die Werte dürfen vor der Implementierung angepasst werden; Tests verwenden außerdem kleine injizierbare Grenzen.

Bei regulärer Verdrängung werden möglichst ganze abgeschlossene Blöcke entfernt. Ein großer noch offener Block wird bei Erreichen seiner Grenze als unvollständig abgeschlossen; eine ausdrücklich markierte Fortsetzung beginnt einen neuen Block. Ein einzelnes übergroßes Ereignis wird für TEO an einer gültigen Textgrenze gekürzt und klar markiert, nicht als mehrere scheinbar vollständige Ereignisse ausgegeben. Die Originalverarbeitung anderer Ausgänge bleibt unberührt.

Bei Kürzung bleibt separat erhalten, ob der ursprüngliche effektive Ereignistext mit LF endet. Diese Information bestimmt weiterhin den Blockabschluss, auch wenn der ursprüngliche letzte LF nicht mehr im gekürzten Text enthalten ist. Ein nachfolgendes Ereignis darf dadurch nicht irrtümlich angehängt werden. Der letzte zufällig erhaltene LF eines gekürzten Textpräfixes wird nicht zum vermeintlichen ursprünglichen Abschluss-LF umgedeutet.

Bei Queueüberlauf wird die wartende Ausgabe des betroffenen Clients begrenzt verworfen und eine Lücke mit bekannten Sequenzgrenzen gemeldet. Ein stockender Client darf getrennt werden. Andere Views arbeiten weiter. Bereits im Browser oder Socket wartende Daten müssen ebenfalls berücksichtigt werden; die klassische WebSocket-API liefert dafür keine automatische Backpressure-Regel. [WEB-WEBSOCKET]

Nach jeder bekannten Lücke wird ein offener Block getrennt beziehungsweise als unvollständig markiert. Weder Daten vor und nach der Lücke noch Daten verschiedener Läufe oder Quellen dürfen zu einer scheinbar vollständigen Meldung verkettet werden.

#### 6.7. <a id="freeze-snapshot"></a>Freeze-Snapshot

Ein eingefrorener View betrachtet eine begrenzte unveränderliche Momentaufnahme. Weitere Liveereignisse verändern diese nicht, auch wenn der zuvor letzte Block noch offen war. Änderungen der Tagwahl oder Darstellung projizieren denselben Snapshot erneut.

Der Livepuffer läuft weiter. Fortsetzen verwendet den aktuellen verfügbaren Verlauf; zwischenzeitlich verdrängte Daten werden nicht als erhalten behauptet. Ein eingefrorener View erzeugt weder unbeschränkte Rückhaltung im Server noch eine wachsende Browserqueue.

### 7. <a id="umsetzung-in-ausbaustufen"></a>Umsetzung in Ausbaustufen

>Bitte illustriere mit Beispielen, damit die Verständlichkeit klarer wird.

Die Tabellenreihenfolge beschreibt die Abhängigkeiten. Jede Stufe soll mit einem kleinen prüfbaren Ergebnis abschließen. Die nächste Stufe beginnt erst nach Erfüllung der zugeordneten Kriterien. Vor Beginn des Codes werden die markierten Entwurfsvorschläge der betreffenden Stufe geprüft und als Arbeitsgrundlage festgehalten.

| Stufe | Nutzbares Ergebnis | Innere Arbeiten | Zugeordnete Testgruppen |
| --- | --- | --- | --- |
| **Datenbasis und Programmeinstiege** | `teo` startet den lokalen Webzweig; kombinierte Aufrufe behalten Terminal-Logs; Start- und Laufdiagnosen sind nachvollziehbar. | Gemeinsame Startparameter, getrennte Ausgaben, ungefilterter Adapter, Beschreibung, begrenzter Transport, minimale Statusseite. | Programmeinstiege, Datenvertrag, Diagnosen, Grundbegrenzung. |
| **Mehrzeilige Grundansicht** | Logs erscheinen mit CLI-formatierten Komponenten; echte LF erzeugen gemeinsam hohe Zellen; Teil-Logs sind lesbar. | Blockassembler, Komponentenmodell, variable Höhen, Scrollanker, horizontale Detailansicht, reine Textdarstellung. | Blockmodell, Metadaten, Formatierung, mehrzeiliges Layout. |
| **Auswahl und Spaltenbreiten** | Komponenten und Tags ON/OFF; volle bekannte Tagliste; Breiten bis null und korrektes Wiedereinblenden. | Viewprojektion, native Anfangsauswahl, Resize-Gesten, Breitenvalidierung, schließbares Overlay. | Tag-/Komponentenauswahl, Wiederherstellung, Sichtfenster. |
| **Anordnung und Lesbarkeit** | Spalten verschieben, Farben und Dichte einstellen; Ansicht lokal wiederfinden. | Stabile Reihenfolge, Drag-Abgrenzung, Farbzuordnung je Beitrag, Typografie, Präferenzschema und Merge. | Umordnen, Farben, Dichte, Persistenz, Tastaturbedienung. |
| **Verlauf und robuster Livebetrieb** | Einfrieren, Suche, Wiederverbindung, begrenzter Verlauf und mehrere unabhängige Browser; Zugriff im vorgesehenen LAN. | Snapshotgrenzen, Lückenbehandlung, per-Client-Entkopplung, LAN-Adresse, Begrenzung aller Warteschlangen, finale Profilierung. | Verlauf, Freeze, Suche, Mehrclient, LAN, Überlast und Gesamtregression. |

Grenzen und Entkopplung werden bereits in der ersten Stufe angelegt, nicht erst nachträglich ergänzt. Die letzte Stufe erweitert und prüft sie unter den vollständigen Bedienbedingungen.

Die Testgruppen enthalten sowohl Datenverträge als auch spätere Bedienabläufe. Frühe Stufen weisen den jeweils benötigten Vertrag auf Adapter-/Modellebene nach. Der vollständige Bedienfall wird erst mit der Stufe seiner UI-Funktion zum Abnahmekriterium: etwa Tagumschalten in „Auswahl und Spaltenbreiten“ oder Umordnen in „Anordnung und Lesbarkeit“. Ein früher Nachweis der ungefilterten Datenversorgung setzt deshalb noch keinen fertigen Tagschalter voraus. Zum Gesamtabschluss gelten sämtliche vollständigen Fälle.

Die vorherigen Teilstufen sind Entwicklungsmeilensteine. Der vollständige hier beschriebene Funktionsumfang ist erst nach der letzten Stufe erreicht. DS und Target-Steuerung sind separate spätere Vorhaben; sie sind keine versteckten Abnahmekriterien dieser Stufen.

### 8. <a id="zu-realisierende-tests"></a>Zu realisierende Tests

#### 8.1. <a id="testaufbau-und-nachweise"></a>Testaufbau und Nachweise

Die Tests entstehen gemeinsam mit der jeweiligen Stufe. Dieser Draft enthält noch keine Implementierung und meldet daher keinen dieser Produkttests als bestanden.

| Ebene | Zweck und geeignete Prüfung |
| --- | --- |
| Native Unit-Tests | Ereignissnapshots, Filterunabhängigkeit, Blockbildung, Formatzuordnung, Breiten-/Präferenzregeln soweit gemeinsam modelliert, Grenz- und Lückenbehandlung. |
| Native Integrationstests | Programmeinstiege, deterministische Testquelle, stdout/stderr, HTTP-Start, Snapshot/Live-Übergang, mehrere gebremste Clients, neue Läufe. |
| Browser-Komponententests | Viewprojektion, reale LF, Tagfarben, Reihenfolge, Speicherfehler und überlagerte Einstellungen. |
| Browser-End-to-End-Tests | Mausziehen, Breite null, Drag versus Resize, variable Höhe, Scrollanker, Freeze, Wiederverbindung und unabhängige Ansichten. |
| Gezielte Sichtprüfung | Lesbarkeit, Glyphen ohne Abschneiden, Griffzonen, Farbdarstellung und Platznutzung auf den unterstützten Desktopplattformen. |

Native Tests verwenden kontrollierbare Quelle und Uhr. Erwartete Texte, Ereignisschlüssel und Reihenfolgen werden ausdrücklich vorgegeben. Puffergrenzen sind injizierbar; Überlauf wird gezielt ausgelöst statt auf zufällige Lastsituationen zu warten.

Browserprüfungen decken die unterstützten aktuellen Desktopbrowser ab: Chromium, Firefox und WebKit beziehungsweise Safari. Version und Betriebssystem werden im Testnachweis festgehalten. Die Build-/Startprüfung umfasst die vorgesehenen nativen Plattformen Linux, macOS und Windows. Das ist eine Abnahmevorgabe, keine bereits überprüfte Kompatibilitätsbehauptung.

Die semantischen Testkennungen ersetzen eine fortlaufende Nummerierung. Wiederholte Testläufe sind nur nötig, wenn ein konkretes Risiko oder eine Änderung die betreffende Testgruppe betrifft.

#### 8.2. <a id="programmeinstiege-und-datenvertrag"></a>Programmeinstiege und Datenvertrag

| Kennung | Prüfszenario | Erwartetes Ergebnis |
| --- | --- | --- |
| `TEST-ENTRY-BROWSER` | Dieselbe deterministische Quelle mit `teo` starten. | Browserdaten vorhanden; kein normaler Target-Logstrom auf stdout; Werkzeugdiagnosen weiterhin sichtbar. |
| `TEST-ENTRY-PARALLEL` | Quelle mit `tlog -web` und mit `trice log -web` starten. | Beide Einstiege liefern denselben normalen Terminal-Logstrom und denselben ungefilterten Observerstrom. |
| `TEST-ENTRY-LEGACY` | TEO deaktiviert; bestehende Text-/JSON-/KV- und VIS-Fixtures ausführen. | Bisherige fachliche Ausgaben bleiben erhalten; bewusst getrennte Werkzeugdiagnosen werden separat geprüft. |
| `TEST-ENTRY-ONE-INPUT` | Mehrere Browser öffnen und schließen. | Genau eine native Quelle und eine Dekodierung; kein durch Browser-Schließen ausgelöster Logger-Shutdown. |
| `TEST-DATA-PREFILTER` | DEBUG per CLI ausblenden, DEBUG im Browser einschalten. | Ereignisse aus dem noch vorhandenen ungefilterten TEO-Verlauf sichtbar; Terminal bleibt gefiltert. |
| `TEST-DATA-VIS` | Ein Ereignis durch eine VIS-Regel aus der normalen Ausgabe nehmen. | Es bleibt im TEO-Datenstrom vorhanden; bisheriges VIS-Ergebnis unverändert. |
| `TEST-DATA-OWNERSHIP` | Nach Publikation den vom Testdecoder wiederverwendeten Puffer überschreiben. | Bereits publizierte TEO-Texte und Metadaten bleiben identisch. |
| `TEST-DATA-IDENTITY` | Dieselbe Trice-ID mehrfach, danach neuer Lauf mit erneut beginnender Sequenz. | Alle Auftreten unterscheidbar; kein Überschreiben oder Weiterführen eines alten Blocks. |
| `TEST-DATA-REVISION` | Lookup-/Formatbeschreibung während des Empfangs aktualisieren. | Neue Ereignisse referenzieren passende Metadaten; Vergangenheit wird nicht umgedeutet. |

#### 8.3. <a id="formatierung-und-metadaten"></a>Formatierung und Metadaten

| Kennung | Prüfszenario | Erwartetes Ergebnis |
| --- | --- | --- |
| `TEST-FORMAT-EXACT` | Führende Nullen, große Ganzzahl, festgelegte Nachkommastellen und absichtliche Leerzeichen. | Exakte native Komponententexte; keine Browser-Neuformatierung oder Präzisionsverluste. |
| `TEST-FORMAT-HIDDEN` | ID beziehungsweise Zeitkomponente per CLI anfangs aus; vorhandene Daten im Browser einblenden. | Explizites gültiges Format oder dokumentierter nativer Standard; fehlender echter Wert bleibt fehlend. |
| `TEST-FORMAT-LITERALS` | Datei `foo:bar.c`, kombiniertes `file:line`-Format; `line` ausblenden, dann umordnen. | Dateiname unverändert; nur das zugeordnete Verbindungsliteral entfällt bei Trennung/Vertauschung. |
| `TEST-FORMAT-DECORATION` | Mehrzeiliges Ereignis, allgemeiner CLI-Präfix/Nachspann und Ereignispräfix im Meldungstext. | Allgemeine Dekoration einmal pro Block; Ereignisinhalt einmal und mit korrekter Herkunft. |
| `TEST-FORMAT-STATE` | Delta-/Unwrap-Format mit herausgefilterten Zwischenereignissen; TEO an/aus und Tags wechseln. | Bisheriger CLI-Formatter unverändert; erfasste TEO-Werte stabil und gemäß ungefilterter Referenz. |
| `TEST-METADATA-FIRST` | Erstes Ereignis eines gemischten Blocks ausblenden. | Kompakte Metadaten wechseln zum ersten ausgewählten Ereignis; dessen erfasste Werte werden nicht neu berechnet. |

#### 8.4. <a id="mehrzeilige-ereignisse-und-teil-logs"></a>Mehrzeilige Ereignisse und Teil-Logs

Die folgenden Texte enthalten echte LF, außer wo ausdrücklich ein literaler Backslash beschrieben ist.

| Kennung | Prüfszenario | Erwartetes Ergebnis |
| --- | --- | --- |
| `TEST-BLOCK-MULTILINE` | `Started\nMode: auto\n`. | Ein Block mit genau zwei Textzeilen; alle Zellen gemeinsam hoch, Metadaten oben. |
| `TEST-BLOCK-TRAILING` | `ready\n\n` und zusätzlich `ready\n\n\n`. | Ein Block mit einer beziehungsweise zwei echten leeren Textzeilen nach `ready`. |
| `TEST-BLOCK-EMPTY` | Ereignis `\n`; separat ein Ereignis mit leerem Text ohne LF. | Eine leere Textzeile; erster Block abgeschlossen, zweiter offen und anhand vorhandener Metadaten darstellbar. |
| `TEST-BLOCK-APPEND` | `A\nB`, später `C\n`. | Derselbe zunächst offene Block wird zu `A` und `BC`; keine zusätzliche normale Tabellenzeile. |
| `TEST-BLOCK-TWO` | `A\n`, danach `B\n`. | Zwei getrennte Blöcke. |
| `TEST-BLOCK-PARTIAL` | INFO `A`, DEBUG `D`, INFO `B\n`; DEBUG OFF. | Ein Block `AB`; DEBUG ON stellt `ADB` wieder her. |
| `TEST-BLOCK-HIDDEN-END` | INFO `A`, DEBUG `D\n`, INFO `B\n`; DEBUG OFF. | Zwei Blöcke `A` und `B`, keine Verkettung zu `AB`. |
| `TEST-BLOCK-HIDDEN-LF` | INFO `A`, DEBUG `D\nE`, INFO `B\n`; DEBUG OFF. | Ein Block mit `A` und `B` auf zwei Textzeilen. |
| `TEST-BLOCK-ALL-HIDDEN` | DEBUG `D1\nD2\n` vor INFO `OK\n`; DEBUG OFF. | Kein leerer DEBUG-Block; `OK` bleibt eigener Block. |
| `TEST-BLOCK-LITERAL` | Native CLI-Escapefälle im Adapter; separat im Browser bereits aufbereiteten Text mit literalem Backslash und `n` sowie tatsächlichem CRLF einsetzen. | Native Escape-Semantik einmal angewendet; keine erneute Browserauflösung des literalen `\n`; CRLF genau ein Umbruch. |
| `TEST-BLOCK-NO-SOFTWRAP` | Sehr lange einzelne Textzeile plus echte LF; Spalte schmalziehen. | Keine zusätzlichen Textzeilen; alle Originalzeilen in der Detailansicht vollständig zugänglich. |

#### 8.5. <a id="tag--und-komponentenauswahl"></a>Tag- und Komponentenauswahl

| Kennung | Prüfszenario | Erwartetes Ergebnis |
| --- | --- | --- |
| `TEST-TAGS-CATALOG` | CLI kennt `MY_SENSOR`, bisher kein Ereignis; mehrere Aliasnamen vorhanden. | Tag sofort auswählbar; Aliase teilen einen Zustand. |
| `TEST-TAGS-COLUMN` | `tag` OFF, DEBUG-Nachrichtentag ON. | DEBUG-Ereignisse bleiben sichtbar, nur Tagbeschriftung fehlt. |
| `TEST-TAGS-TEXT` | INFO-Nutztext enthält `error:` oder einen benutzerdefinierten Tagnamen. | Keine Umklassifizierung anhand des Meldungstextes. |
| `TEST-TAGS-HISTORY` | Zunächst versteckte Ereignisse empfangen, später Tag ON. | Noch gespeicherte Beiträge erscheinen rückwirkend; verdrängte Daten werden nicht erfunden. |
| `TEST-COMPONENTS-MISSING` | Keine LI beziehungsweise kein Target-Zeitstempel vorhanden. | Passende Verfügbarkeitsanzeige/leere Zelle; kein erfundener Wert und kein eigenmächtiges Nachladen. |
| `TEST-COMPONENTS-EMPTY` | `msg` OFF, danach alle Komponenten OFF. | Metadatenansicht mit passender Höhe; danach erreichbarer Hinweis und Einstellungen, Erfassung weiter aktiv. |

#### 8.6. <a id="breiten-und-wiederherstellung"></a>Breiten und Wiederherstellung

| Kennung | Prüfszenario | Erwartetes Ergebnis |
| --- | --- | --- |
| `TEST-WIDTH-ZERO` | Spalte von 240 in einer Geste auf null ziehen. | Keine Restbreite, kein Padding/Border; letzter bestätigter positiver Wert bleibt 240. |
| `TEST-WIDTH-COMMIT` | Erst gültige 80 abschließen, später OFF/ON. | Bei aktuellen gültigen Grenzen genau 80 wiederhergestellt. |
| `TEST-WIDTH-BOUNDS` | Grenzen `[60,300]`, Standard 160; gespeicherte Werte 60, 300, 40, 420. | 60 und 300 bleiben; 40 und 420 ergeben jeweils 160. |
| `TEST-WIDTH-INVALID` | Negative, fehlende, nichtnumerische oder nichtendliche gespeicherte Werte. | Gültiger Standard; keine Ausnahme und kein kaputtes Layout. |
| `TEST-WIDTH-LOAD` | Gespeichert `widthPx=160`, `lastPositiveWidthPx=420`; beide aktuell gültig. | Laden sichtbarer Spalte mit 160; nach OFF/ON Wiederherstellung mit 420. |
| `TEST-WIDTH-VIEWPORT` | Fenster verkleinern, dann vergrößern; zusätzlich W anfangs null. | Aktuelle Grenzen korrekt; bei W null auf Layout warten; kein automatisches Einblenden; Benutzerwert bleibt erhalten. |
| `TEST-WIDTH-PADDING` | Außenbreite 16 bei zweimal 12 angefordertem Padding, Linien ON; danach Breite null. | Außenbreite bleibt 16; Insets intern begrenzt; bei null verschwindet alles. |

#### 8.7. <a id="umordnen-und-gesten"></a>Umordnen und Gesten

| Kennung | Prüfszenario | Erwartetes Ergebnis |
| --- | --- | --- |
| `TEST-ORDER-HIDDEN` | `[file,line,msg,tag]`, `line` verborgen; `msg` vor `file` bewegen, dann `line` ON. | Vollständige Ordnung `[msg,file,line,tag]`; Breiten/Sichtbarkeit bleiben den IDs zugeordnet. |
| `TEST-ORDER-RESIZE` | Am Kopf ziehen, anschließend an der Resize-Kante ziehen. | Erst nur Reihenfolge, dann nur Breite; keine versehentliche zweite Aktion. |
| `TEST-ORDER-CANCEL` | Umordnen und Skalieren beginnen, jeweils mit `Esc` abbrechen. | Zustand vor der Geste einschließlich Wiederherstellungsbreite bleibt erhalten. |
| `TEST-ORDER-OFFSCREEN` | Spalte über den sichtbaren horizontalen Ausschnitt verschieben. | Ziel über kontrolliertes Randscrollen erreichbar; kein Verlust einer Spalte. |
| `TEST-ORDER-KEYBOARD` | Einstellungen und alternative Anordnungsbedienung per Tastatur verwenden. | Erreichbare, erkennbare Fokuspositionen; dieselbe Endordnung wie mit der Maus. |

#### 8.8. <a id="farben-dichte-und-sichtfenster"></a>Farben, Dichte und Sichtfenster

| Kennung | Prüfszenario | Erwartetes Ergebnis |
| --- | --- | --- |
| `TEST-COLOR-FRAGMENTS` | INFO `count=`, DEBUG `42`, INFO `\n`; Farben ON/OFF und DEBUG OFF/ON. | Farben je sichtbarem Beitrag; Farben OFF ändert keine Daten- oder Tagauswahl. |
| `TEST-COLOR-CUSTOM` | CLI-registrierter Tag ohne vordefinierte TEO-Farbe; danach Neuverbinden. | Stabile lesbare Zuordnung; keine Abhängigkeit von identischer Terminalpalette. |
| `TEST-DENSITY-MULTILINE` | Einzeilige und zwanzigzeilige Blöcke; Schriftgröße, Zeilenhöhe, Padding und Linien ändern. | Gemeinsame korrekte Zellhöhen ohne Abschneiden; Daten und echte LF unverändert. |
| `TEST-DENSITY-ANCHOR` | In der Mitte des Verlaufs lesen, anschließend Typografie ändern oder einen offenen Block ergänzen. | Der betrachtete Block bleibt am nachvollziehbaren Scrollanker; kein ungewollter Sprung zum Ende. |
| `TEST-SETTINGS-OVERLAY` | Einstellungen mehrfach öffnen/schließen. | Log-Viewport und Spaltenbreiten bleiben gleich; nach Schließen kein Seitenleistenrest. |
| `TEST-TEXT-SAFE` | Nutztext mit `<script>`, HTML-Attributen, CSS und Steuersequenzen anzeigen/kopieren. | Keine Ausführung; erkennbare Textdarstellung und keine Veränderung der UI-Funktion. |

#### 8.9. <a id="persistenz"></a>Persistenz

| Kennung | Prüfszenario | Erwartetes Ergebnis |
| --- | --- | --- |
| `TEST-PREFS-REOPEN` | Reihenfolge, Breite null, Farben und Dichte ändern; dieselbe Origin im selben Profil neu öffnen. | Gültige Präferenzen wiederhergestellt; neuer View beginnt live. |
| `TEST-PREFS-MERGE` | Neue/entfallene Komponenten und Tags; doppelte oder unbekannte IDs im gespeicherten Objekt. | Bekannte Werte behalten; unbekannte entfernen, doppelte bereinigen, neue geordnet mit aktuellen Defaults ergänzen. |
| `TEST-PREFS-FORMATS` | CLI-Format ändern, gespeicherte Ansicht wieder öffnen. | Aktueller nativer Inhalt mit gespeicherter Viewgeometrie; kein Zurückschreiben alter Formatstrings. |
| `TEST-PREFS-FAILURE` | Ungültiges JSON, verweigerter Storagezugriff und Schreibfehler simulieren. | Ansicht weiter bedienbar; gültige Defaults beziehungsweise flüchtige Werte, kleiner Hinweis. |
| `TEST-PREFS-ORIGIN` | Port/Hostname ändern oder Websitedaten löschen. | Gültige Anfangsansicht bei fehlendem Profil; keine behauptete geräteübergreifende Übernahme. |
| `TEST-PREFS-TABS` | Zwei offene Tabs ändern ihre Auswahl; anschließend dritten Tab öffnen und Ansicht zurücksetzen. | Laufende Tabs unabhängig; neuer Tab verwendet zuletzt gespeicherten Zustand; Reset entfernt nur TEO-Präferenzen. |

#### 8.10. <a id="diagnosen"></a>Diagnosen

| Kennung | Prüfszenario | Erwartetes Ergebnis |
| --- | --- | --- |
| `TEST-DIAG-START` | HTTP-Port belegt oder ungültige Startkonfiguration. | Verständliche stderr-Diagnose und Fehler-Exitcode; kein stiller Portwechsel, kein falscher Erfolgsstatus. |
| `TEST-DIAG-RUNTIME` | Laufende Quell-/Dekodierdiagnose bei allen Target-Tags OFF. | Werkzeugmeldung auf stderr und im Diagnosebereich sichtbar; kein Target-Block daraus erzeugt. |
| `TEST-DIAG-DISCONNECT` | Serververbindung im Browser verlieren, vorhandene Logs untersuchen. | Klarer Nicht-live-Status; Daten bleiben lesbar; Wiederverbindung gemäß Lauf-/Lückenregel. |
| `TEST-DIAG-BOUNDED` | Viele wiederholte Werkzeugmeldungen erzeugen. | Begrenzte Einträge/Bytes und nachvollziehbare Wiederholungszähler; keine unbeschränkte UI- oder Speichervergrößerung. |

#### 8.11. <a id="verlauf-freeze-und-suche"></a>Verlauf, Freeze und Suche

| Kennung | Prüfszenario | Erwartetes Ergebnis |
| --- | --- | --- |
| `TEST-HISTORY-EVICT` | Kleine Ereignis-/Bytegrenze überschreiten. | Älteste geeignete Blöcke entfernt; keine unsichtbaren Tagdaten bevorzugt gelöscht; Begrenzung sichtbar. |
| `TEST-HISTORY-OPEN` | Offenen Block über seine Größen-/Ereignis-/Zeilengrenze treiben. | Unvollständig markieren und kontrollierte Fortsetzung; keine behauptete ungeteilte Vollständigkeit. |
| `TEST-HISTORY-HUGE` | Übergroßes Ereignis mit ursprünglichem Abschluss-LF außerhalb des gekürzten Texts, danach normales Ereignis; zusätzlich Gegenfall ohne Abschluss-LF. | Begrenzte Repräsentation mit Kürzungsmarkierung; ursprünglicher Abschlussstatus bleibt erhalten, Folgeereignis nicht falsch angehängt; Originalausgänge unverändert. |
| `TEST-FREEZE-SNAPSHOT` | Offenen Block einfrieren, neue Beiträge empfangen, Tags im Snapshot wechseln. | Snapshotinhalt unverändert; nur Projektion ändert sich; begrenzter Speicher und weiterlaufende Erfassung. |
| `TEST-FREEZE-RESUME` | Während Freeze alte Liveblöcke verdrängen, dann fortsetzen. | Aktueller verfügbarer Verlauf; fehlende Bereiche nachvollziehbar, keine angebliche lückenlose Aufzeichnung. |
| `TEST-SEARCH-SCOPE` | Treffer in sichtbaren, ausgeblendeten und verdrängten Beiträgen sowie mehreren Textzeilen. | Suche gemäß definiertem Sicht-/Verlaufsumfang; keine Änderung der Tagwahl und keine erfundenen Treffer. |
| `TEST-SCROLL-EVICTION` | Scrollankerblock wird regulär verdrängt. | Stabiler nächster vorhandener Bezug und Verlaufsstatus; kein Bezug auf recycelte falsche Daten. |

#### 8.12. <a id="mehrere-clients-und-überlast"></a>Mehrere Clients und Überlast

| Kennung | Prüfszenario | Erwartetes Ergebnis |
| --- | --- | --- |
| `TEST-CLIENT-INDEPENDENT` | Zwei Clients mit unterschiedlicher Auswahl/Anordnung; einer friert ein. | Gegenseitig unveränderte laufende Ansichten, gemeinsam nur Quelle und Ereignisdaten. |
| `TEST-CLIENT-SLOW` | Einen Client gezielt blockieren, anderen normal lesen lassen. | Volle Queue blockiert nicht den Decoder; betroffener Client erhält Lücke/Trennung, anderer arbeitet weiter. |
| `TEST-CLIENT-GAP` | Paketverlust/Queueverwerfung innerhalb eines offenen Blocks erzwingen. | Nach der Lücke keine Verkettung zum alten offenen Kontext. |
| `TEST-CLIENT-SNAPSHOT` | Während initialem Snapshot weitere Ereignisse empfangen. | Definierter Übergang zum Livefeed ohne Doppelung oder unmarkierte Auslassung. |
| `TEST-CLIENT-RECONNECT` | Wiederverbindung im selben Lauf und nach neuem Lauf. | Nur vorhandener Verlauf; fehlender Bereich gekennzeichnet; neue Laufkennung beginnt neue Blockzuordnung. |
| `TEST-CLIENT-LAN` | Lokalen Standard und ausdrücklich gewählten LAN-Listener mit zweitem Rechner prüfen. | Lokaler Standard bleibt lokal; erreichbarer LAN-Endpunkt liefert dieselbe Ansichtsfunktion mit eigener lokaler Präferenzablage. |
| `TEST-CLIENT-LIMIT` | Mehr als die konfigurierte Clientzahl verbinden, danach Clients schließen. | Verständliche Begrenzung; vorhandene Views weiter aktiv; freigegebene Plätze wieder verwendbar. |
| `TEST-CLIENT-NOCONTROL` | Alle Viewaktionen durchführen und native Konfiguration/Targetzugriffe beobachten. | Keine Änderung von Empfang, CLI-/VIS-Filtern, Formatstrings oder Targetzustand durch Viewaktionen. |

#### 8.13. <a id="lastprofile-und-abschlusskriterien"></a>Lastprofile und Abschlusskriterien

Die Lastprüfung beginnt mit einer deterministischen synthetischen Quelle. Vorgeschlagene Profile sind ein moderater kontinuierlicher Strom, kurze hohe Bursts sowie große mehrzeilige Ereignisse. Ereignisrate, Textmenge, Browserzahl, Hardware, CPU-Zeit, maximaler Speicher und sichtbare Verluste werden im Nachweis angegeben.

Vor einer Leistungszusage werden Zielraten für die vorgesehenen Rechner festgelegt. Der Draft erfindet keine Durchsatzgarantie. Unabhängig von der Zielrate müssen die konfigurierten Grenzen eingehalten, Verluste ausgewiesen und langsame Clients entkoppelt werden. Eine steigende Zahl unsichtbarer Tags, Reload-Revisionen oder wiederholter Verbindungen darf keine unbegrenzt wachsenden Indizes hinterlassen.

Ein Stufenabschluss verlangt bestandene zugeordnete Tests und eine kurze Dokumentation verbleibender Grenzen. Für die Gesamtfreigabe müssen die bisherigen Anwendungs-Ausgabepfade regressionsfrei bleiben und die neue Bedienung auf den vorgesehenen Plattformen nachvollziehbar funktionieren. Reine Screenshotvergleiche ersetzen die semantischen Text-, Identitäts- und Lückentests nicht.

### 9. <a id="ds-erweiterung--konfliktinventar-für-später"></a>DS-Erweiterung — Konfliktinventar für später

#### 9.1. <a id="ziel-und-ausdrücklich-offener-stand"></a>Ziel und ausdrücklich offener Stand

Die spätere DS-Funktion soll möglichst denselben TEO-View verwenden. Der aktuelle DS empfängt RPC-Aufrufe wie `WriteLine` und `WriteEventLine`. Das bisherige `EventLine` enthält `Fragments`, `Tags` und `Prefixes`, aber keine vollständigen benannten Komponenten, Ereignisgrenzen und Formatbeschreibungen je Producer. Daraus lässt sich die neue TEO-Semantik nicht zuverlässig durch Textzerlegung rekonstruieren. [CODE-DS] [CODE-EVENTLINE]

**In v2 werden weder eine Vorrangpolicy noch ein neues DS-Protokoll festgelegt.** Die folgende Tabelle ist ein Arbeitsinventar. Ihre rechte Spalte enthält mögliche Ansätze, keine verbindlichen Entscheidungen oder vorgezogenen Implementierungsaufträge.

#### 9.2. <a id="mögliche-kollisionen"></a>Mögliche Kollisionen

| Konfliktfeld | Konkrete mögliche Kollision | Unverbindlicher Ansatz für die spätere Diskussion |
| --- | --- | --- |
| Komponentenangebot | Quelle A liefert `file/line`, B nur `id/msg`, C weitere Felder. | Fähigkeiten und Komponentenschlüssel je Quelle beschreiben; fehlende Inhalte ausdrücklich lassen. |
| Reihenfolge und Anfangssichtbarkeit | Quellen liefern verschiedene Komponentenfolgen oder ON/OFF-Anfangswerte. | Quellenlayout und gemeinsame Viewordnung getrennt beschreiben; Vorrang später festlegen. |
| Zahlen- und Textformate | Derselbe Wert erscheint dezimal, hexadezimal, mit anderer Präzision, Breite oder Einheit. | Native formatierte Komponenten erhalten; optionale typisierte Werte und Formatmetadaten mitführen. |
| Formatliterale | `file:line`, `file(line)` und andere Gruppierungen kollidieren mit Umordnung. | Literale und ihre Zugehörigkeit explizit beschreiben; keine Zerlegung anhand beliebigen Ausgabetextes. |
| Prefix/Postfix und Quellenname | Ein Quellenname steht schon im Prefix und würde in einer Quellspalte erneut erscheinen. | Herkunft und Geltungsbereich der Dekoration mitliefern; gewünschte Wiederholung später entscheiden. |
| Ereignisgrenzen und LF | Ein älterer Producer sendet bereits zerlegte Zeilen; ein neuer Producer kennt ein ganzes mehrzeiliges Ereignis. | Ereignisidentität und originalen Meldungsaufbau transportieren; Legacy-Daten als eingeschränkt kenntlich machen. |
| Teil-Logs mehrerer Quellen | Zwei Quellen senden abwechselnd unvollständige Meldungen. | Quell-/laufbezogene Zusammensetzung vorbereiten; mögliche gemeinsame Darstellung separat definieren. |
| Zeitbedeutung | Ticks, µs, ms, lokale Hostzeit, UTC oder relative Laufzeit werden gemischt. | Einheit, Ursprung, Zeitzone und Gültigkeit je Quelle beschreiben; Normalisierung nicht voraussetzen. |
| Delta und Unwrap | Unterschiedliche Bitbreiten, Zählrichtungen, Moduli und Bezugsereignisse. | Zustands- und Laufbezug erhalten; Vereinheitlichung oder getrennte Darstellung später entscheiden. |
| Globale Zeitordnung | Unsynchrone Hostuhren und verschiedene Netzwerkverzögerungen. | Empfangsordnung von behaupteter Ereigniszeit unterscheiden; keine ungeprüfte globale Chronologie. |
| Trice-IDs und Sequenzen | Gleiche Trice-ID in zwei Targets; Sequenz beginnt nach Neustart erneut. | Quelle, Lauf, Ereignisschlüssel und Trice-ID getrennt übertragen. |
| Tagidentität und Aliase | Gleicher Tagname mit anderer Bedeutung; unterschiedliche Namen für ähnliche Ereignisse. | Quellenbezogene Tagbeschreibung; Zusammenführung nur nach später festgelegter Regel. |
| Taggewichte und Anfangsfilter | Ein Tag hat pro Quelle andere Priorität; Producer filtern unterschiedlich. | Native Selektionsmetadaten und Datenverfügbarkeit erhalten; gemeinsame Bediensemantik später klären. |
| Farben und Stile | Gleicher Tag hat unterschiedliche Farben; Producer besitzt nur ANSI-Text. | Erkennbare Stilinformation getrennt transportieren; Priorität von Quellenstil und TEO-Palette offenhalten. |
| Konfigurationswechsel | TIL/LI, Tagdefinition oder Format wechselt während eines Laufs. | Beschreibungsversionen mit Daten korrelieren; Vergangenheit nicht anhand neuer Zuordnungen umdeuten. |
| Gespeicherte Viewpräferenzen | Benutzerprofil kollidiert mit anderen Quellen, Tags oder Komponenten desselben Namens. | Profilidentität und Geltungsbereich später definieren; keine automatische globale Überschreibung voraussetzen. |
| Werkzeugdiagnosen und Verlust | Eine Quelle verliert Daten, eine andere läuft weiter; Diagnosen haben verschiedene Herkunft. | Herkunft und Lückenbereich mitliefern; Diagnoseanzeige vom Target-Tagfilter getrennt halten. |
| Versionen und unvollständige Metadaten | Ältere Producer kennen neue Beschreibungen nicht; Ereignisinformation ist bereits verloren. | Fähigkeiten/Version aushandeln oder kennzeichnen; keine fehlenden Ereignisgrenzen oder Zeitsemantik erfinden. |

#### 9.3. <a id="was-ein-veränderter-ds-datenstrom-tragen-könnte"></a>Was ein veränderter DS-Datenstrom tragen könnte

Die Übertragung zusätzlicher Metadaten ist eine plausible Richtung. Ein späterer Entwurf könnte je Quelle eine Beschreibung übertragen und in den Daten darauf verweisen:

- Quellen- und Laufidentität sowie Beschreibungsversion.
- Benannte Komponenten, Formatzuordnung und Verfügbarkeit.
- Originale Ereigniszugehörigkeit, LF-Struktur und Teil-Log-Kontext.
- Tagidentitäten, Aliase, Gewichte und optionale Stile.
- Zeitbedeutung, Einheit und Zustandsbezug.
- Bereits formatierte Komponententexte sowie gegebenenfalls optionale typisierte Werte.
- Kennzeichnungen für Lücken, Kürzungen und ältere eingeschränkte Daten.

Damit wären Konflikte erkennbar und spätere Entscheidungen begründbar. Die Festlegung, welche Quelle oder Viewpräferenz Vorrang hat und was zusammengeführt wird, bleibt eine gesonderte Policy-Aufgabe.

Es wird hier weder eine verpflichtende JSON-Grammatik noch ein neues RPC-Verfahren oder Migrationsverfahren beschlossen. Quellenkennungen im TEO-Modell bereiten eine spätere Anbindung vor, ohne jetzt einen DS-Aggregator zu implementieren.

#### 9.4. <a id="spätere-prüffamilien"></a>Spätere Prüffamilien

Für den späteren DS-Entwurf sind kollidierende Tagdefinitionen, identische Trice-IDs verschiedener Quellen, unterschiedliche Zeitbasen, verschachtelte offene Blöcke, Formatwechsel und gemischte Producer-Versionen vorzumerken. Die konkreten erwarteten Ergebnisse entstehen erst mit der jeweiligen Policy. Diese Fälle sind keine Abnahmevoraussetzung der in v2 beschriebenen TEO-Stufen.

### 10. <a id="vor-beginn-der-umsetzung-zu-prüfende-vorschläge"></a>Vor Beginn der Umsetzung zu prüfende Vorschläge

Die fachlichen Anforderungen stehen fest. Die folgenden ergänzenden Regeln sind bewusst als Vorschläge konkretisiert und sollten vor der jeweiligen Implementierungsstufe bewertet werden:

| Vorschlag | Warum er ausdrücklich geprüft werden sollte |
| --- | --- |
| Blockschluss nur bei LF am Ereignisende | Verbindet ganze mehrzeilige Ereignisse mit zusammengesetzten Teil-Logs; verändert die Tabellen-Gruppierung gegenüber dem alten Line Composer. |
| Interne LF ausgeblendeter Beiträge erhalten | Verhindert Zusammenkleben; kann in teilweise sichtbaren Blöcken strukturelle Leerzeilen belassen. |
| Metadaten des ersten ausgewählten Ereignisses | Kompakte Darstellung gemischter Herkunft; vollständige Herkunft muss erhalten bleiben. |
| Allgemeiner Prefix/Postfix einmal pro Block | Passt zur mehrzeiligen Tabellenzeile; unterscheidet sich von Wiederholung je Terminalzeile. |
| `-webAddr` und einmaliges Öffnen des Browsers | Macht lokale/LAN-Bereitstellung konkret; die genaue neue Optionssyntax ist noch ein Vorschlag. |
| Ein Viewprofil pro Origin | Einfach und lokal; unterschiedliche Projekte an derselben Adresse teilen zunächst den Standard. |
| Zahlenwerte für Dichte und Speichergrenzen | Startwerte für Implementierung und Messung, keine bereits ermittelten Optimalwerte. |
| Begrenzter Freeze-Snapshot und einfache Suche | Komfortumfang aus dem Vorgängerdraft; soll klein bleiben. |

Eine Änderung eines solchen Vorschlags muss die zugehörigen Beispiele und Tests gemeinsam anpassen. Die DS-Vorrangpolicy gehört ausdrücklich nicht in diese Prüfung der ersten TEO-Umsetzung.

### 11. <a id="quellen-und-ausgangscode"></a>Quellen und Ausgangscode

Die Anforderungen stammen aus der Abstimmung vom 23. November 2026. Die Quellen belegen den untersuchten Ausgangscode und die verwendeten Browsermechanismen. Die vorgeschlagenen TEO-Funktionen werden dadurch nicht als bereits implementiert dargestellt.

#### 11.1. <a id="trice"></a>Trice

Alle folgenden Codelinks beziehen sich auf den geprüften Commit `473e13c91220add6e2b27caff69c6038fa348a8f`.

- **[CODE-ENTRY]** — Dünner `tlog`-Programmeinstieg.
- **[CODE-HANDLER]** — Gemeinsamer Loghandler, Einrichtung und Diagnosen.
- **[CODE-CLI]** — Bestehende CLI-Optionen und Filterdefinitionen.
- **[CODE-RECORD]** — `ApplicationRecord` und Ereignisdaten.
- **[CODE-STRUCTURED]** — Strukturierte JSON-/KV-Präsentation.
- **[CODE-TRANSLATOR]** — Dekodierung, Hostfilter, VIS, Präsentation und getrennte Diagnosepfade.
- **[CODE-STAMPS]** — Zustandsbehaftete Zeitformatierung.
- **[CODE-LINES]** — Bisherige Zeilen- und Fragmentzusammensetzung.
- **[CODE-EVENTLINE]** — Tags, Farbzuordnung und bisheriges `EventLine`.
- **[CODE-DS]** — Bestehender Displayserver.
- **[CODE-VIS]** — VIS-Router und Ausgabeverhalten.

#### 11.2. <a id="browser-go-und-dokumentwerkzeug"></a>Browser, Go und Dokumentwerkzeug

- **[WEB-STORAGE]** — `localStorage`, Persistenz und Fehlerfälle.
- **[WEB-ORIGIN]** — Trennung nach Protokoll, Host und Port.
- **[WEB-STORAGE-USE]** — Speicherung und Verhalten mehrerer Dokumente.
- **[WEB-WHITESPACE]** — Erhaltung von Leerzeichen/LF und Steuerung automatischer Umbrüche.
- **[WEB-RESIZE]** — Beobachtung tatsächlicher Elementgrößen.
- **[WEB-WEBSOCKET]** — WebSocket und fehlende automatische Backpressure.
- **[GO-EMBED]** — Einbetten statischer Dateien im Go-Binary.
- **[MDTOC]** — Originalwerkzeug des Benutzers für Inhaltsverzeichnis und Überschriftenverwaltung.

### 12. <a id="dateien-und-inhaltsverzeichnis"></a>Dateien und Inhaltsverzeichnis

| Datei | Inhalt |
| --- | --- |
| `handsoff_TEO_v2.md` | Vollständiger deutscher Spezifikationsentwurf. |
| `README.md` | Verwendung des Pakets, Dokumentprüfung und `mdtoc`-Aufruf. |
| `assets/teo_view_modes.svg` | Grundansicht und überlagerte Einstellungen. |
| `assets/teo_data_flow.svg` | Programmeinstiege, unabhängiger Datenweg und Werkzeugdiagnosen. |
| `assets/teo_multiline_fragments.svg` | Mehrzeilige Ereignisse, Teil-Logs und Filterung. |
| `assets/teo_column_interactions.svg` | Umordnen, Breite null und Wiederherstellung. |

Alle SVGs sind eigenständig und englisch beschriftet. Beispielwerte und Farben erläutern das Konzept. Das Paket enthält keine produktive TEO-Implementierung und keine bereits ausgeführten Produkttests.

Das Inhaltsverzeichnis und die Anker wurden mit dem Originalwerkzeug `rokath/mdtoc` in Version 1.0.3 erzeugt und mit `mdtoc check` geprüft. Die verwendeten Optionen erhalten unnummerierte Überschriften und unnummerierte Listen:

~~~sh
mdtoc generate --numbering off --min-level 2 --max-level 4 --anchor on --slug github --link on --toc on --bullets - handsoff_TEO_v2.md
mdtoc check handsoff_TEO_v2.md
~~~

[CODE-ENTRY]: https://github.com/rokath/trice/blob/473e13c91220add6e2b27caff69c6038fa348a8f/cmd/tlog/main.go
[CODE-HANDLER]: https://github.com/rokath/trice/blob/473e13c91220add6e2b27caff69c6038fa348a8f/internal/args/handler.go
[CODE-CLI]: https://github.com/rokath/trice/blob/473e13c91220add6e2b27caff69c6038fa348a8f/internal/args/init.go
[CODE-RECORD]: https://github.com/rokath/trice/blob/473e13c91220add6e2b27caff69c6038fa348a8f/internal/decoder/record.go
[CODE-STRUCTURED]: https://github.com/rokath/trice/blob/473e13c91220add6e2b27caff69c6038fa348a8f/internal/translator/structured.go
[CODE-TRANSLATOR]: https://github.com/rokath/trice/blob/473e13c91220add6e2b27caff69c6038fa348a8f/internal/translator/translator.go
[CODE-STAMPS]: https://github.com/rokath/trice/blob/473e13c91220add6e2b27caff69c6038fa348a8f/internal/translator/stamp_expression.go
[CODE-LINES]: https://github.com/rokath/trice/blob/473e13c91220add6e2b27caff69c6038fa348a8f/internal/emitter/lineComposer.go
[CODE-EVENTLINE]: https://github.com/rokath/trice/blob/473e13c91220add6e2b27caff69c6038fa348a8f/internal/emitter/lineTransformerANSI.go
[CODE-DS]: https://github.com/rokath/trice/blob/473e13c91220add6e2b27caff69c6038fa348a8f/internal/emitter/server.go
[CODE-VIS]: https://github.com/rokath/trice/blob/473e13c91220add6e2b27caff69c6038fa348a8f/internal/vis/router.go
[WEB-STORAGE]: https://developer.mozilla.org/en-US/docs/Web/API/Window/localStorage
[WEB-ORIGIN]: https://developer.mozilla.org/en-US/docs/Web/Security/Defenses/Same-origin_policy
[WEB-STORAGE-USE]: https://developer.mozilla.org/en-US/docs/Web/API/Web_Storage_API/Using_the_Web_Storage_API
[WEB-WHITESPACE]: https://developer.mozilla.org/en-US/docs/Web/CSS/Reference/Properties/white-space
[WEB-RESIZE]: https://developer.mozilla.org/en-US/docs/Web/API/ResizeObserver
[WEB-WEBSOCKET]: https://developer.mozilla.org/en-US/docs/Web/API/WebSocket
[GO-EMBED]: https://pkg.go.dev/embed
[MDTOC]: https://github.com/rokath/mdtoc
