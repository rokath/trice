# Handoff: Trice, ChatGPT-Projekte und verlustarme Weiterarbeit

**Stand:** 11. Dezember 2026  
**Zweck:** Einen neuen Chat ohne erneute Grundsatzdiskussion fortsetzen können.  
**Status:** Gesprächszusammenfassung und Arbeitsregeln; **kein Implementierungsauftrag**.

## About / Ausgangspunkt

Der Nutzer entwickelt und pflegt das Open-Source-Projekt [rokath/trice](https://github.com/rokath/trice). Ausgangspunkt war die Frage, wie die Netzwerk- und Steuerungsoptionen von `tlog` langfristig verständlicher und erweiterbar werden können. Eine geplante interaktive Bifurkationsdemo lieferte dafür den Anlass, ist aber **nur ein möglicher späterer Anwendungsfall**.

Im Verlauf wurden außerdem die Wiederverwendung vorhandener Dateien und Diagramme, ein misslungener ZIP-Artefaktauftrag und die organisatorischen Möglichkeiten von **ChatGPT-Projekten** (vergleichbar mit projektspezifischen `AGENTS.md`-Regeln bei Codex) diskutiert.

**Priorität bei einer Fortsetzung:** Erst den ausdrücklich neu erteilten Auftrag ausführen. Die folgenden Punkte sind Kontext und keine Aufforderung, an CLI, Demo, Repository oder Dateien zu arbeiten.

## A. Architekturüberlegungen zu `tlog` (noch nicht beschlossen)

### Zielbild

1. Ein klares, zukunftsoffenes `tlog`-CLI mit wenigen, semantisch stabilen Optionen definieren.
2. Die bestehende Option `-tcp` möglichst **nicht** in eine neue API-Architektur übernehmen; vor einem Wegfall Kompatibilität, Migrationsweg und gegebenenfalls Deprecation prüfen.
3. Weitere ältere Optionen nur nach bewusster Abwägung als *deprecated* kennzeichnen und später ablösen; keine vorschnelle Umbenennung.
4. Zunächst Kommunikationsmodell, Mehrclientverhalten, Richtungen und Protokolle festlegen. Erst danach konkrete Funktionen und beispielsweise die Bifurkationsdemo umsetzen.

### Bestehende Funktionen, soweit im Chat anhand des GitHub-Codes geprüft

| Option / Kommando | Funktion / Richtung | Wesentliche Besonderheit |
|---|---|---|
| `-port` / `-p` | Trice-Eingang vom Target bzw. einer Quelle | Bei UART und `TCP4` grundsätzlich auch beschreibbare Target-Verbindung; `UDP4` derzeit empfangsseitig, nicht als Target-Kommandokanal. |
| `-port TCP4 -args ...` | Binäre Trice-Daten per TCP empfangen | `tlog` verbindet sich als **TCP-Client** zu einer vorhandenen Quelle. |
| `-port UDP4 -args ...` | Binäre Trice-Daten per UDP empfangen | `tlog` lauscht als UDP-Empfänger. |
| `-tcp host:port` | Decodierte Ausgabe an TCP-Client weiterreichen | `tlog` ist **Server**; aktuelle Implementierung akzeptiert **einen** Client und wartet auf ein anfängliches `Read()`. Dokumentierter Einsatz: PuTTY. |
| `trice ds` plus `tlog -ds` | Zentrale Loganzeige via Go-RPC | Mehrere `tlog`-Instanzen können an denselben Displayserver senden. Die bei `-ds` mögliche Tastatur-Kommandoshell ist **keine** allgemeine externe Trice-ABC-API. |
| `-vis` | Spezialisierte Ausgabe z. B. als CSV oder UDP an LabPlot | Mehrfach verwendbare Visualisierungsregeln; UDP ist hier **Ausgabe**, unabhängig vom Target-Eingang. |

Referenzen: [CLI-Dokumentation (`wip`)](https://github.com/rokath/trice/blob/wip/docs/rm/cli.md), [TCP-Ausgabe (`internal/do/do.go`)](https://github.com/rokath/trice/blob/wip/internal/do/do.go), [Displayserver](https://github.com/rokath/trice/blob/wip/internal/emitter/server.go), [Receiver](https://github.com/rokath/trice/blob/wip/internal/receiver/receiver.go), [Visualisierung](https://github.com/rokath/trice/blob/wip/docs/rm/visualization.md).

### Diskutierte zukünftige Schnittstelle

- Anfangs stand im [Scratchpad auf `wip`](https://github.com/rokath/trice/blob/wip/docs/_scratchPad/scratchPad.md) der Vorschlag `-tcpListen` für NDJSON-Trice-Nachrichten.
- Danach wurden `-inject` und `-control` gegeneinander abgewogen; wichtig ist die Trennung von **Operation** (z. B. Injection) und **Transport** (TCP/UDP).
- Varianten (alle **unentschieden**):

  ```text
  tlog -p COM7 -inject tcp://127.0.0.1:9002
  tlog -p COM7 -control inject:tcp://127.0.0.1:9002
  tlog -p COM7 -control tcp://127.0.0.1:9002
  tlog -p COM7 -api tcp://127.0.0.1:9002
  ```

- Bei einer allgemeinen API könnten Operationen **im Protokoll** stehen, etwa `{"op":"inject", ...}`, `{"op":"subscribe", ...}` oder später `status` und `config`. Das macht eine gemeinsame bidirektionale Schnittstelle möglich, muss aber nicht so umgesetzt werden.
- Ein TCP-Listener kann **mehrere Apps über denselben Endpunkt** bedienen; er braucht dafür eine mehrclientfähige Implementierung. UDP erlaubt ebenfalls mehrere sendende Apps an eine Zieladresse. Verschiedene Transportprotokolle erfordern typischerweise separate Listener.
- Ein gemeinsamer Control-/API-Kanal könnte später `-tcp`-Ausgabe durch `subscribe` ablösen. Einfache PuTTY-Clients müssten dann migriert oder gesondert unterstützt werden.
- `-port` besser **nicht** durch einen zweiten unabhängigen Netzwerkeingang semantisch überladen. Der externe Anwendungskanal läuft parallel zur Target-Verbindung.
- Für `inject`: Trice-Encoder unabhängig vom Transport; TIL-ID-Auflösung, Validierung, Framing, Synchronisierung des Target-Schreibzugriffs und sichere Bind-Adresse berücksichtigen.
- Hostseitiges erfolgreiches Schreiben heißt **nicht**, dass das Target den Befehl ausgeführt hat. Eventuelle Antworten/Quittierungen bedürfen einer eigenen Semantik.

**Noch offene Kernfragen:** `-control` vs. `-api`; getrennte Endpunkte pro Funktion vs. ein Endpunkt mit Operationsfeld; TCP/UDP-Support und Nachrichtenframing; Kompatibilitätsstrategie für `-tcp`; Rolle von `-ds` und `-vis` in einer langfristigen API; API-Versionierung, Mehrclientkonkurrenz und Rechte.

### Bifurkationsdemo lediglich als Beispiel

Die bisherige Idee: STM32G0B1 (16 MHz) erzeugt Daten der logistischen Abbildung; `tlog` empfängt über eine einzige bidirektionale UART; `-vis` liefert Daten an LabPlot; eine externe App würde Zoom- und Reset-Kommandos über die künftige API einspeisen. Details dazu waren im Scratchpad ausführlich enthalten. **Die Demo soll nicht vorgezogen werden, solange das CLI-Kommunikationsmodell ungeklärt ist.**

## B. Bedeutung des vorhandenen Architektur-Handoffs

Der Nutzer hatte ausdrücklich ein **integriertes Markdown-Handoff** auf Basis des `wip`-Scratchpads und des Chats verlangt. Das Scratchpad sollte danach inhaltlich **obsolet** sein und vom Nutzer geleert werden können.

Ein Dokument und ein ZIP mit dem Namen `Trice_tlog_CLI_Architektur_Handoff` wurden im früheren Gespräch angeboten. Dabei wurden die Bilddateien **nicht** wie verlangt ins ZIP aufgenommen. Der anschließende Versuch, den Fehler zu beheben, driftete in GitHub-Bildrecherche und unnötige Transferexperimente ab. Der Nutzer stoppte die Arbeiten. **Nicht annehmen, dass das frühere ZIP die Bilder enthält.** Eine erneute Bearbeitung ist nicht beauftragt.

### Was mit dem einen bereits gezeichneten Diagramm gemeint war

Das relevante Diagramm war die **Control-API-Architekturgrafik aus einer früheren Chat-Antwort**. Sie war als **direkter SVG-Code** erzeugt worden, nicht in draw.io. Textuelle ASCII-Skizzen im Handoff sollten erhalten bleiben; das SVG sollte zusätzlich lokal verlinkt werden. Der Nutzer wollte **keine Neuzeichnung**, keine externen Bilder und keine weiteren Änderungen.

Bei einem solchen Auftrag: vorhandenen SVG-Quellcode exakt übernehmen, als `images/control-api.svg` sichern, *nur* den passenden relativen Bildlink ins vorhandene Markdown ergänzen und **beide Dateien verifiziert in ein einziges ZIP** packen. Falls die ursprüngliche SVG-Quelle nicht verfügbar ist, ausdrücklich melden, statt Ersatzgrafiken zu suchen.

## C. ChatGPT-Projekte und Regeln (zuletzt besprochen)

### Begriff und Zuordnung

- Ein **ChatGPT-Projekt** ist ein dauerhafter Arbeitsbereich für thematisch zusammengehörige Chats, gemeinsame Dateien und **Projektanweisungen**.
- Der Nutzer sah in seiner Seitenleiste bereits **„Trice“ mit blauem Globussymbol** und **„Ergotherapie“ mit Ordnersymbol**. Diese Symbole können individuell gewählte Projektsymbole sein; sie belegen keinen besonderen Projekttyp.
- Ein über den allgemeinen Befehl **„Neuer Chat“** gestarteter Chat wird normalerweise **nicht automatisch anhand seines Themas einem Projekt zugeordnet**.
- Wer einen Chat innerhalb des Projekts „Trice“ startet, legt ihn dort an. Ein bestehender Chat lässt sich gegebenenfalls über **„In Projekt verschieben“** zuordnen.
- Projektspezifische Regeln gelten für Chats im Projekt; **Memory** ist von der Projektzugehörigkeit zu unterscheiden.
- GitHub-Code wird durch ein ChatGPT-Projekt **nicht automatisch lokal importiert oder synchronisiert**. Für aktuelle Codefragen weiterhin GitHub gezielt prüfen.

### Vergleich zu `AGENTS.md`

| Instrument | Einsatz |
|---|---|
| Codex `AGENTS.md` | Im Repository hinterlegte, beim Coding herangezogene Arbeitsregeln |
| ChatGPT-Projektanweisungen | Regeln für Gespräche innerhalb eines ChatGPT-Projekts |
| Globale benutzerdefinierte Anweisungen | Nutzerweite Verhaltensvorgaben |
| ChatGPT-Skills | Wiederverwendbare Arbeitsabläufe, ggf. mit überprüfbaren Skripten |
| Memory | Kontext, kein deterministischer Ersatz für Regeldateien |

**Empfohlene Organisation:** Projekt „Trice“ für Trice-Chats; dort technische und arbeitsmethodische Regeln hinterlegen. Globale Anweisungen nur für allgemeine Minimaländerungsprinzipien nutzen. Für wiederkehrende Artefaktaufgaben kann ein spezialisierter, technisch prüfender Skill helfen.

### Vorgeschlagene Projektregeln

```markdown
# Trice: Arbeitsregeln

- Ausschließlich den ausdrücklich beauftragten Umfang bearbeiten.
- Vorhandene Artefakte nicht ohne Auftrag neu erstellen oder ersetzen.
- Bei Bearbeitungen nur angeforderte Änderungen vornehmen; übrigen Inhalt erhalten.
- Bestehende Diagramme, SVG-Codes und Dateien möglichst direkt wiederverwenden.
- Bei einem reinen Dateiauftrag weder externe Recherche noch neue Architekturarbeit beginnen.
- Falls eine Quelle nicht zugänglich ist: konkreten Blocker benennen, keine ungefragte Ersatzsuche.
- Erstellte Dateien und Archive vor der Übergabe technisch prüfen (Dateiliste, Links, ggf. Diff).
- Fakten, Vorschläge und offene Entscheidungen deutlich unterscheiden.
- GitHub-Inhalte nicht ohne ausdrücklichen Auftrag verändern.
- Bei „Stopp“ sofort alle weiteren Arbeiten einstellen.
```

### UI-Verbesserungswunsch des Nutzers

Die Seitenleiste sollte die Bedeutung von **Neuer Chat**, **Projektname**, **Projektsymbol** und **Projektzugehörigkeit eines Chats** über Hover-Tooltips erklären. Eine sichtbare Kennzeichnung im Chatkopf wie `Projekt: Trice` wäre hilfreich. Das ist ein **Wunsch an ChatGPT**, keine bereits vorhandene Funktion oder beauftragte Entwicklung.

## D. Erkenntnisse aus dem Fehlversuch / Prävention von Scope-Drift

1. **Kleinsten möglichen Auftrag identifizieren:** Eine Dateioperation ist keine Rechercheaufgabe.
2. **Quellen fixieren:** Nur benannte, bereits vorhandene Artefakte verwenden.
3. **Änderungsscope fixieren:** Bei „nur Link einfügen“ weder Text neu schreiben noch Diagramme verändern.
4. **Blocker melden:** Ist die Quelle technisch unzugänglich, keine eigenmächtigen Umwege.
5. **Ergebnis prüfen:** ZIP-Inhalt, Pfade, Linkziele und ggf. unveränderte Textbereiche verifizieren.
6. **Ein Ergebnis:** Nur den verlangten Download bereitstellen, nicht mehrere nahezu identische Alternativen.
7. **Stopp respektieren:** Nach „stop“ keine Werkzeuge oder Änderungen mehr starten.

Der ursprüngliche Auftrag war im Wesentlichen ausreichend klar. Die Verantwortung für unnötige Umwege lag beim Assistenten. Präzisere Nutzerformulierungen können Risiken reduzieren, ersetzen aber keine sorgfältige Auftragsbegrenzung.

## E. Aktueller Arbeitsstatus und Übergabehinweise

- **Keine** offene Berechtigung, das GitHub-Repository, den Scratchpad-Inhalt oder vorhandene Handoff-Artefakte zu verändern.
- **Keine** Anforderung, die Bifurkationsdemo, den Encoder oder die Control-API jetzt zu implementieren.
- **Keine** Anforderung, die zuvor gescheiterte Bilder-ZIP-Aufgabe wieder aufzunehmen.
- Ein neues Gespräch kann wahlweise die ChatGPT-Projektorganisation, verlässliche Artefaktbearbeitung oder die Zukunftsarchitektur von `tlog` gezielt fortsetzen. Die jeweilige neue Nutzerfrage bestimmt den Umfang.

### Primäre Referenzen

- [GitHub: Trice](https://github.com/rokath/trice)
- [Scratchpad auf `wip` (historischer Ausgangspunkt)](https://github.com/rokath/trice/blob/wip/docs/_scratchPad/scratchPad.md)
- [CLI-Referenz auf `wip`](https://github.com/rokath/trice/blob/wip/docs/rm/cli.md)
- [Visualisierung / LabPlot auf `wip`](https://github.com/rokath/trice/blob/wip/docs/rm/visualization.md)
- [OpenAI-Hilfe zu ChatGPT-Projekten](https://help.openai.com/de-de/articles/10169521-projects-in-chatgpt)

---

**Handoff-Prinzip:** Kontext bewahren, Entscheidungen nicht vorspiegeln, keine Folgeschritte ohne neuen Auftrag.
