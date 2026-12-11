# TEO — Spezifikationsentwurf v2

Dieses Paket enthält den deutschen Draft für **TEO — Trice Event Observer** mit vier englisch beschrifteten SVG-Abbildungen.

<!-- mdtoc -->

- [1. Öffnen](#öffnen)
- [2. Wesentliche Änderungen](#wesentliche-änderungen)
- [3. Stand der Ausarbeitung](#stand-der-ausarbeitung)
- [4. Inhaltsverzeichnis](#inhaltsverzeichnis)
- [5. Dokumentprüfung](#dokumentprüfung)

<!-- numbering=true min=2 max=4 slug=github anchor=true link=true toc=true bullets=auto -->
<!-- /mdtoc -->

## 1. <a id="öffnen"></a>Öffnen

Das ZIP vollständig entpacken und [handsoff_TEO_v2.md](handsoff_TEO_v2.md) in einem Markdown-Viewer öffnen, der SVG-Bilder unterstützt. Die Bilder liegen unter `assets/`; relative Pfade müssen zusammenbleiben.

Der Entwurf gliedert sich in Benutzerhandbuch (UM), Referenzhandbuch (RM), innere Umsetzung, aufeinander aufbauende Implementierungsstufen und **75 konkrete zu realisierende Testfälle**.

## 2. <a id="wesentliche-änderungen"></a>Wesentliche Änderungen

- `teo …` für die Browseransicht; `tlog -web …` beziehungsweise `trice log -web …` für Browser und Terminal parallel.
- Echte Zeilenumbrüche innerhalb einer `msg`-Zelle; alle zugehörigen Zellen wachsen gemeinsam.
- Explizit markierter Vorschlag für die Gruppierung mehrzeiliger Ereignisse und zusammengesetzter Teil-Logs.
- Spalten mit der Maus umordnen, bis null verkleinern und mit gültiger erinnerter Breite oder aktuellem Standard wiederherstellen.
- Optionale Farben, kompakte einstellbare Abstände und Linien, überlagerte ausblendbare Einstellungen.
- Werkzeugdiagnosen getrennt von Target-Logs; begrenzter Verlauf und unabhängige Browseransichten.
- DS-Kollisionen ausschließlich als Inventar mit unverbindlichen Ansätzen; keine vorweggenommene DS-Policy.

## 3. <a id="stand-der-ausarbeitung"></a>Stand der Ausarbeitung

Der Draft beschreibt Sollverhalten vor der Implementierung. Die Produkttests sind spezifiziert, noch nicht implementiert oder ausgeführt. Neue Optionsnamen und ergänzende Standardwerte sind als Vorschläge gekennzeichnet.

Besonders zu prüfen sind vor dem jeweiligen Implementierungsschritt die Anzeigeblockregel, strukturelle LF ausgeblendeter Beiträge, Metadaten gemischter Blöcke und die allgemeine CLI-Dekoration einmal pro Block.

## 4. <a id="inhaltsverzeichnis"></a>Inhaltsverzeichnis

Das Inhaltsverzeichnis und die Anker wurden mit dem originalen [rokath/mdtoc](https://github.com/rokath/mdtoc) erzeugt. Verwendet wurde **mdtoc 1.0.3**, Programm-Commit `7be30c1476d026ed6f3911d647e8027adcd589d0`.

~~~sh
mdtoc generate --numbering off --min-level 2 --max-level 4 --anchor on --slug github --link on --toc on --bullets - handsoff_TEO_v2.md
mdtoc check handsoff_TEO_v2.md
~~~

Die Überschriften und das Inhaltsverzeichnis bleiben unnummeriert. Testkennungen verwenden sprechende Namen.

## 5. <a id="dokumentprüfung"></a>Dokumentprüfung

Für dieses Paket wurden Inhaltsverzeichnis/Anker, eindeutige Testkennungen, relative Bildverweise und SVG-Struktur geprüft. Die vier SVGs wurden gerendert und visuell kontrolliert. Das ZIP enthält nur die folgenden sechs Dateien; interne Werkzeuge und Prüfbilder sind nicht enthalten.

| Datei | Inhalt |
| --- | --- |
| `handsoff_TEO_v2.md` | Vollständiger Entwurf. |
| `README.md` | Hinweise zu Verwendung und Dokumentprüfung. |
| `assets/teo_view_modes.svg` | Grundansicht und Einstellungen. |
| `assets/teo_data_flow.svg` | Datenwege und Programmeinstiege. |
| `assets/teo_multiline_fragments.svg` | Mehrzeilige Ereignisse und Teil-Logs. |
| `assets/teo_column_interactions.svg` | Umordnen, Skalieren und Wiederherstellen. |

**Stand:** 23. November 2026.  
**Ausgangscode:** Trice `wip`, Commit `473e13c91220add6e2b27caff69c6038fa348a8f`. Die konkreten Quellen stehen im Hauptdokument.

