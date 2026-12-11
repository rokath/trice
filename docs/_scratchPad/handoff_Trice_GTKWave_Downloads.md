# Handoff: Trice, GTKWave und Downloadstatistiken

Stand: 11. Dezember 2026

## Ausgangspunkt

Diskutiert wurden die künftige GTKWave-Anbindung von [Trice](https://github.com/rokath/trice), der Wechsel von `.gtkw` auf `.gwprj` und die Frage, warum ältere GTKWave- und Trice-Versionen weiterhin Downloads erhalten. Der zuletzt vertiefte Punkt ist die Aussagekraft der GitHub-Release-Downloadzähler von Trice.

## GTKWave und Trice: technischer Kontext

- GTKWave liest unter anderem VCD und FST. VCD ist textbasiert und unkompliziert aus Trice zu erzeugen; FST ist kompakter und für große Datenmengen günstiger. `vcd2fst` ermöglicht eine spätere Umwandlung.
- `.gtkw` ist die GTKWave-3-Ansichtskonfiguration (Signalauswahl, Reihenfolge, Darstellung), **nicht** das Waveform-Datenformat.
- Trice `til.json` kann historisch gewachsene, heute obsolete IDs enthalten; neue IDs können hinzukommen. Deshalb sollte eine Benutzeransicht nicht bei jeder Änderung von `til.json` blind neu geschrieben werden.
- Vorgeschlagene Trennung: `trice generate` erzeugt optional eine überschreibbare Standardansicht, eine benutzerbearbeitete Ansicht bleibt unangetastet. Stabile Signalnamen sind wichtiger als stabile Trice-IDs.
- Bei VCD-Liveausgabe müssen Signale im Header deklariert werden, bevor ihre Werte eintreffen. Das ist bei erst später entdeckten Signalen ein eigenes Designproblem.
- GTKWave 4 plant `.gwprj` als JSON-basiertes Nachfolgeformat. Zum zuletzt geprüften Stand war GTKWave 4 noch `4.0.0-prealpha` und eine stabile, implementierte `.gwprj`-Spezifikation nicht nachgewiesen. Ein verbindlicher Release-Termin ist nicht bekannt. Wenn keine Eile besteht, kann Trice das endgültige Format abwarten; `.gtkw` erhält Kompatibilität mit GTKWave 3.
- Wichtige Referenz: https://github.com/gtkwave/gtkwave/issues/209 (RFC zum neuen Savefile-Format).

## Rolle von SourceForge bei GTKWave

- SourceForge dient GTKWave weiterhin als Distributionskanal, insbesondere für GTKWave 3; GitHub ist der zentrale Ort der laufenden Entwicklung.
- SourceForge-Downloads messen Abrufe, nicht einzigartige Anwender. Sie enthalten nicht alle anderen Paketquellen.
- Auch GitHub-Stars, Forks und Release-Downloads sind keine belastbaren direkten Nutzerzahlen.

## Beobachtungen zu Trice-Downloads

GitHub-API-Abfragen im vorigen Gespräch ergaben *kumulierte* Downloadzähler, beispielsweise:

| Release | Asset | Downloads bei Abfrage |
|---|---|---:|
| v1.3.0 | TriceUserManual.pdf | 344 |
| v1.3.0 | trice_tool_windows_amd64.zip | 257 |
| v1.3.0 | trice_tool_linux_amd64.tar.gz | 214 |
| v1.3.0 | trice_1.3.0_arm64.apk | 198 |
| v1.3.0 | trice_1.3.0_amd64.deb | 195 |
| v1.3.0 | trice_tool_windows_386.zip | 197 |
| v1.2.5 | trice_tool_linux_amd64.tar.gz | 54 |
| v1.1.0 | trice_linux_amd64.tar.gz | 60 |

**Achtung:** Diese Zahlen sind Momentaufnahmen und können inzwischen abweichen. Ihre Gleichförmigkeit über teils ungewöhnliche Plattformkombinationen ist ein **Indiz**, kein Beweis, für automatisierte Abrufe.

## Kernfrage der letzten Gesprächsrunde

**Warum sollte ein Mensch mehrfach alte Versionen herunterladen?**

Normalerweise gar nicht. Realistische Ausnahmen: Neuinstallation, mehrere Rechner, reproduzierbare Builds, gezieltes Debugging einer Regression oder Skripte mit fest gepinnter Version. Skript-Downloads können durch menschliche Nutzung ausgelöst sein, sind aber keine einmaligen menschlichen Downloadentscheidungen.

Weitere mögliche Ursachen für Downloads alter Releases:

1. Sicherheitsscanner, Indexer, Crawler und andere Bots.
2. CI-Workflows oder Installationsskripte mit festen Versions-URLs.
3. Paketbau, Mirrors oder Caches.
4. Nutzer bestehender Projekte, die bewusst alte Versionen einsetzen.
5. Abrufe von Handbüchern getrennt von den Binärpaketen.

GitHubs Release-API liefert kumulierte `download_count`-Werte pro Asset, aber keine frei verfügbare vollständige Zeitreihe und keine Zuordnung zu Personen, IPs oder User-Agents. Aus Downloadzählern allein lassen sich Menschen und Bots nicht eindeutig trennen.

## Vorschlag für die weitere Untersuchung

**Ziel:** Untersuchen, ob die anhaltenden Downloads alter Trice-Versionen überwiegend automatisiert wirken und welche Metriken für reale Verbreitung brauchbar sind.

1. Für alle Releases und ihre Assets regelmäßig GitHub-API-Snapshots speichern (`release_id`, `tag_name`, `asset_id`, `name`, `download_count`, `created_at`, `updated_at`, Erfassungszeitpunkt).
2. Pro Asset den Zuwachs seit dem vorherigen Snapshot berechnen; historische Zuwächse sind ohne alte Snapshots nicht rekonstruierbar.
3. Prüfen, ob mehrere unterschiedliche Plattformpakete in ähnlichen Intervallen ähnliche Zuwächse zeigen (möglicher automatischer Komplettabruf).
4. Nach Downloadmustern für Dokumentation, Quellarchive und Host-Tools unterscheiden; Plattform- und Versionsverteilung vergleichen.
5. Release-Asset-IDs verwenden, damit hochgeladene oder ersetzte Dateien nicht fälschlich als dieselben Zeitreihen behandelt werden.
6. Ergebnisse als Indizien formulieren, nicht als exakte Botquote oder eindeutige Nutzerzahl.

API-Beispiel:

```bash
curl -s 'https://api.github.com/repos/rokath/trice/releases?per_page=100'
```

Zu prüfen: Pagination bei mehr als 100 Releases, GitHub-Rate-Limits, automatisiertes tägliches Speichern in JSON/CSV sowie Visualisierung der Delta-Werte. Die Release-API enthält die Assets und deren `download_count`.

## Offene Entscheidungen

- Soll eine tägliche oder wöchentliche Erhebung eingerichtet werden? Für Mustererkennung ist täglich aussagekräftiger.
- Wo sollen Snapshots liegen (lokal, GitHub Actions/Repository oder andere Infrastruktur)?
- Steht die Analyse automatisierter Downloads im Vordergrund oder die breitere Abschätzung der tatsächlichen Trice-Nutzerbasis?

## Relevante Links

- Trice Releases: https://github.com/rokath/trice/releases
- Trice-Release-API: https://api.github.com/repos/rokath/trice/releases
- GTKWave: https://github.com/gtkwave/gtkwave
- GTKWave Savefile-RFC: https://github.com/gtkwave/gtkwave/issues/209
- GTKWave SourceForge: https://sourceforge.net/projects/gtkwave/
