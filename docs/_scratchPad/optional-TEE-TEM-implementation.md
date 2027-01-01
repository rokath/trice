# Optionale Erweiterung: TEE und TEM

**Stand:** 2027-01-01 · **Status:** zurückgestellt, nichts implementiert. Grundlage für eine spätere Umsetzung.

**Idee:** Fremde Binärdaten, z. B. Wireshark-Mitschnitte, CAN-Botschaften oder Oszilloskop-Daten, werden über eine Konfiguration in Trice-Events umgewandelt und mit den echten Trice-Logs eines Targets zu einem Strom zusammengeführt. `tlog` und später TEO zeigen dann alles gemeinsam an, als hätte das Target die fremden Daten selbst geloggt.

**Herkunft:** Austausch mit Bero Brekalo auf LinkedIn (Dezember 2026). Er nutzt solche „Präprozessoren“ für Wireshark- und Logikanalysator-Daten, z. B. um einen Stromspitzen-Zeitpunkt am Motortreiber dem Code-Verhalten zuzuordnen. Seine Originalkommentare und die Bewertung seiner übrigen Ideen stehen in [optional-trace-analysis.md](optional-trace-analysis.md).

Baustein | Name                | Aufgabe
-------- | ------------------- | --------------------------------------------------------------------
TEE      | Trice Event Encoder | fremde Binärdaten → Trice-Events, gesteuert durch eine Konfiguration
TEM      | Trice Event Merger  | mehrere Trice-Event-Ströme → ein Strom

```text
Target A ──────────────────────┐
PCAP-Datei ── TEE (pcap.yaml) ─┼── TEM ── tlog / TEO
CAN-Log ───── TEE (can.yaml) ──┘
```

Beide Bausteine sind unabhängig voneinander nutzbar:

- **TEE allein:** `Binärdaten ── TEE ── tlog`, z. B. einen Wireshark-Mitschnitt mit Trice-Werkzeugen ansehen.
- **TEM allein:** Logs mehrerer Trice-Targets zu einem Strom zusammenführen, ganz ohne fremde Daten. Das ist vermutlich der häufigere Fall.

**Nicht-Ziele:** keine Analyse-Engine, kein Profiler, keine Trace-Reparatur, keine DLT-Implementierung. Keine Änderung an der Target-Bibliothek.

## Was bereits vorhanden ist und genutzt wird

Thema            | Ist-Zustand                                                                                                                                                                                                      | Folge für TEE/TEM
---------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------
Record-Format    | 2 Selektorbits (Stamp 0/16/32 Bit) + 14-Bit-ID, optional Stamp, 16 Bit `NC` (Anzahl Nutzbytes + 8-Bit-Cycle-Counter), Werte gleicher Breite; siehe [binary_encoding.md](../rm/binary_encoding.md#package-format) | TEE erzeugt genau diese Records; kein neues Format
Framing          | TCOBS (Standard), COBS oder keins (`-pf`); Pakete [github.com/rokath/tcobs](https://github.com/rokath/tcobs), `rokath/cobs`                                                                                      | TEE und TEM schreiben TCOBS; TEM entpackt und verpackt neu
Typen            | feste Breiten 8/16/32/64 mit 0–12 Werten, Strings (`_S`, `_N`), Puffer (`_B`), siehe TIL-Typen                                                                                                                   | TEE v1 nutzt nur diese Typen
Dictionary       | `tlog` liest genau eine TIL-Datei (`-til`)                                                                                                                                                                       | alle Quellen eines gemeinsamen Stroms brauchen eine gemeinsame TIL mit disjunkten IDs
Stamps           | `-ts16`, `-ts32` formatieren alle Stamps eines Stroms gleich                                                                                                                                                     | fremde Zeiten müssen in Einheit und Nullpunkt zum Target passen, sonst irreführende Anzeige
Tags             | Formatstrings beginnen mit Tags wie `eth:`, `can:`; Filter `-pick`, `-ban`, Farben                                                                                                                               | Quellen lassen sich ohne neue Metadaten über Tags unterscheiden und filtern
Byte-Reihenfolge | Standard Little Endian, sonst `-triceEndianness bigEndian`                                                                                                                                                       | TEE schreibt Little Endian
Aufzeichnung     | `-binaryLogfile` schreibt Rohbytes; `-p FILEBUFFER -args x.bin` dekodiert eine Datei                                                                                                                             | Ein- und Ausgabe von TEE/TEM sind Dateien in genau diesem Format
YAML             | `gopkg.in/yaml.v3` ist bereits Abhängigkeit in [go.mod](../../go.mod)                                                                                                                                            | Konfiguration ohne neue Abhängigkeit

## TEE – Trice Event Encoder

### Ablauf

1. Eingabe lesen und in Einheiten zerlegen (ein PCAP-Paket, ein Datensatz fester Länge).
2. Für jede Einheit die passenden Regeln der Konfiguration anwenden. Eine Einheit kann kein, ein oder mehrere Events ergeben.
3. Pro Event Werte extrahieren, den Record bauen (ID, Stamp, `NC`, Werte), mit TCOBS verpacken und schreiben.
4. Fehlerhafte Einheiten melden (Position in der Eingabe) und überspringen; keine stillen Verluste.

### Eingabeformate v1

Format                  | Warum                                                           | Grenze
----------------------- | --------------------------------------------------------------- | --------------------------------------
klassisches PCAP        | Beros Hauptfall; Format einfach, ohne externe Bibliothek lesbar | kein pcapng in v1
Datensätze fester Länge | deckt einfache Mess- und Protokolldaten ab                      | kein Längenfeld, keine Synchronisation

Spätere Kandidaten: pcapng, CAN-Logformate (z. B. candump), CSV von Oszilloskopen, längenpräfixierte Datensätze.

### Konfiguration (Skizze, nicht implementiert)

```yaml
version: 1
input:
  format: pcap                # pcap | fixed
  # recordSize: 16            # nur bei format: fixed
output:
  stamp: 32                   # 0, 16 oder 32 Bit
  stampUnit: us               # Einheit, in die TEE die Eingabezeit umrechnet
  stampOffset: 0              # wird addiert, um den Nullpunkt an das Target anzupassen
events:
  - id: 15000
    type: TRICE16_2
    strg: "eth:len=%u type=0x%04x\n"
    values:
      - { field: length }                 # Paketlänge aus dem PCAP-Header
      - { offset: 12, size: 2, order: be }  # EtherType
  - id: 15001
    when: { offset: 12, size: 2, order: be, equals: 0x0800 }  # nur IPv4
    type: TRICE8_B
    strg: "eth:ipv4 %02x\n"
    bytes: { offset: 14, length: 20 }   # IPv4-Header als Puffer
```

Regeln:

- `id`, `type` und `strg` entsprechen genau einem TIL-Eintrag. `type` ist ein vorhandener TIL-Typ.
- `values` liefert die Werte für feste Breiten, `bytes` den Puffer für `_B`-Typen, `text` den String für `_S`.
- `when` ist optional. Ohne `when` gilt die Regel für jede Einheit.
- Bereichsüberschreitungen (Offset hinter dem Paketende, Wert zu groß für die Breite) sind Fehler der Einheit, nicht des Laufs.

### IDs und Dictionary

- Die Konfiguration legt IDs fest. TEE vergibt keine IDs selbst; so bleiben Mitschnitte reproduzierbar.
- `trice import -updateTil til.json` ergänzt die TIL um die Einträge der Konfiguration. Gleiche ID mit anderem Typ oder Text ist ein Fehler. Vorhandene Einträge werden nie verändert.
- Empfehlung: pro Quelle ein eigener ID-Bereich, z. B. 15000–15999 für Ethernet. Die Bereiche müssen außerhalb der Target-IDs liegen (`-IDMin`/`-IDMax` beim Target-Bind).

### Zeitstempel

- PCAP liefert eine absolute Zeit pro Paket. TEE rechnet sie mit `stampUnit` und `stampOffset` in den Stamp um.
- Für eine sinnvolle gemeinsame Anzeige müssen Einheit und Nullpunkt zum Target passen. Den Offset muss der Nutzer bestimmen, z. B. über ein Ereignis, das in beiden Quellen sichtbar ist.
- 16- und 32-Bit-Stamps laufen über. TEE schreibt sie wie das Target mit Überlauf; `tlog` kann mit `unwrap()` umgehen.

### Cycle Counter

TEE erzeugt pro Ausgabestrom einen eigenen, fortlaufenden 8-Bit-Cycle-Counter im unteren Byte von `NC`. Bei mehr als 127 Nutzbytes gibt es laut Format keinen Cycle Counter.

## TEM – Trice Event Merger

### Ablauf

1. Jeden Eingang entpacken (TCOBS/COBS) und in vollständige Records zerlegen.
2. Pro Eingang den Cycle Counter prüfen und Lücken melden.
3. Records nach der gewählten Reihenfolge zusammenführen; die Reihenfolge innerhalb eines Eingangs bleibt immer erhalten.
4. Einen neuen, fortlaufenden Cycle Counter für den Ausgang setzen, neu verpacken, schreiben.

ID, Stamp und Werte bleiben unverändert.

### Reihenfolge

Modus             | Wann                         | Wie
----------------- | ---------------------------- | ----------------------------------------------------------------------------------------------------------------
Eintreffen (live) | Eingänge sind laufende Ports | Record, der zuerst vollständig vorliegt, wird zuerst geschrieben. Braucht kein Zeitmodell.
Zeit (offline)    | Eingänge sind Dateien        | stabil nach Stamp sortieren, nach Überlauf-Korrektur pro Eingang. Setzt gemeinsame Einheit und Nullpunkt voraus.

Für Dateien ergibt „Eintreffen“ keinen Sinn. Beros Fall ist offline. Daher ist die Reihenfolge nach Zeit für v1 nötig, wenn TEM mit TEE-Dateien arbeiten soll.

### Kompatibilität der Eingänge (v1)

- gleiche Byte-Reihenfolge und Framing-Art für alle Eingänge;
- keine Verschlüsselung (XTEA) und keine doppelten 16-Bit-IDs (`-d16`) in v1;
- disjunkte IDs und eine gemeinsame TIL; TEM prüft gegen diese TIL und meldet unbekannte oder doppelt belegte IDs;
- bei Sortierung nach Zeit: alle Records mit Stamp gleicher Breite und Einheit. Records ohne Stamp behalten ihre Position relativ zum vorigen Record desselben Eingangs.

### Quelle erkennen

Ohne neue Metadaten, über zwei vorhandene Mittel:

- **ID-Bereiche**, z. B. 1000–1999 Motor-Controller, 15000–15999 Ethernet;
- **Tags** in den Formatstrings der TEE-Konfiguration, z. B. `eth:`, `can:`. Filtern mit `tlog -pick eth`, Einfärben über Tag-Farben.

Mehrere Targets mit identischer Firmware haben gleiche IDs und lassen sich so nicht trennen. Dafür bleibt der Display Server zuständig: je Target ein `tlog -ds` mit eigenem Präfix.

### Puffer

Live-Eingänge haben begrenzte Puffer. Bei Überlauf werden ganze Records verworfen und gezählt. Das Target wird nie gebremst.

## CLI-Skizze (nicht implementiert)

```sh
# 1. Dictionary um die TEE-Einträge ergänzen
trice import -config eth.yaml -updateTil til.json

# 2. Wireshark-Mitschnitt in Trice-Events umwandeln
trice import -config eth.yaml -i capture.pcap -o eth.bin

# 3. mit dem Target-Mitschnitt zusammenführen, nach Zeit sortiert
trice merge -til til.json -order time -o combined.bin target.bin eth.bin

# 4. gemeinsam anzeigen
tlog -p FILEBUFFER -args combined.bin -til til.json -ts32 us
```

Als Unterbefehle von `trice`, nicht als eigene Programme: gleiche Installation, gleiche Pakete für TIL und Framing. Die Namen `import` und `merge` sind Vorschläge.

## Umsetzungsschritte

Jeder Schritt ist ein kleiner PR mit eigenen Tests. Nach jedem Schritt kann man aufhören.

Schritt    | Inhalt                                              | Abnahme
---------- | --------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------
1          | Record-Encoder in Go: ID, Stamp, `NC`, Werte, TCOBS | Round-Trip: erzeugte Records dekodiert der vorhandene `tlog -p FILEBUFFER` zu den erwarteten Zeilen, für alle Stamp-Breiten und Typen von v1
2          | Konfiguration lesen und prüfen (YAML)               | gültige und ungültige Beispiele; klare Fehlermeldung mit Zeile
3          | `trice import -updateTil`                           | neue Einträge ergänzt, identische akzeptiert, Konflikte abgelehnt, vorhandene unverändert
4          | TEE mit Format `fixed`                              | kleine Testdatei → erwartete `tlog`-Ausgabe; fehlerhafte Einheit gemeldet, Rest verarbeitet
5          | TEE mit klassischem PCAP                            | selbst erzeugte PCAP-Datei im Test (Little- und Big-Endian-Header), Zeitumrechnung, `when`-Filter
6          | `trice merge -order time` für Dateien               | zwei synthetische Ströme → korrekt verzahnt, Reihenfolge je Eingang erhalten, neue Cycle Counter, Lücken gemeldet
7          | Dokumentation in `docs/rm/` mit Beispiel            | Beispiel läuft auf Linux, macOS, Windows
8 (später) | `trice merge -order arrival` für Live-Ports         | langsamer Ausgang bremst Eingänge nicht; Verwurf gezählt

Code-Ort (Vorschlag): neue Pakete `internal/tee` und `internal/tem`; TIL über `internal/id`, Framing über `rokath/tcobs` und `rokath/cobs`.

## Offene Entscheidungen

1. Namen der Unterbefehle (`import`/`merge` oder `encode`/`merge`) und des Features.
2. Reicht für v1 TEE allein (Schritte 1–5), oder gehört `merge` nach Zeit dazu?
3. Wie bestimmt der Nutzer den Zeit-Offset zwischen Target und fremder Quelle? Nur von Hand (`stampOffset`) oder später über ein gemeinsames Ereignis?
4. Sollen TEE-Einträge in die Projekt-TIL oder in eine eigene TIL, die erst beim Zusammenführen kombiniert wird? Dafür müsste `tlog` mehrere TIL-Dateien lesen können.
5. Ausgabe des Cycle Counters von TEE: immer, oder abschaltbar für Quellen ohne Verlustmöglichkeit (Dateien)?
6. **IDs umnummerieren in TEM:** Zwei Targets mit eigener `til.json` nutzen oft überlappende IDs. Statt disjunkte Bereiche schon beim Bind zu verlangen, könnte TEM je Eingang eine TIL annehmen, IDs kollisionsfrei umnummerieren und eine kombinierte TIL schreiben, z. B. `trice merge -in target1.bin:til1.json -in target2.bin:til2.json -o combined.bin -oTil combined.json`. Das macht TEM für mehrere Trice-Quellen deutlich bequemer, kostet aber einen Umschreibschritt pro Record.

## Beziehung zu anderen Vorhaben

- **TEO** ([optional-TEO.md](optional-TEO.md)): zeigt zusammengeführte Ströme eventweise; Host Breakpoints gehen auch auf TEE-Events.
- **tlog-Schnittstellen** ([optional-CLI-interfaces.md](optional-CLI-interfaces.md)): TEE/TEM arbeiten über Dateien und brauchen kein neues `-out`. Live-Betrieb könnte später Rohdaten per TCP nutzen.
- **Display Server:** bleibt für Targets mit identischer Firmware und immer dann, wenn jede Quelle eigene Filter und eigenes Format behalten soll.
- **Hintergrund:** Beros übrige Ideen und ihre Bewertung in [optional-trace-analysis.md](optional-trace-analysis.md).
