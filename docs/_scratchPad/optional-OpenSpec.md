# Optionale Arbeitsweise: OpenSpec

**Stand:** 2027-01-01 · **Status:** Vorschlag, nicht eingeführt.

**Idee:** Größere Änderungen mit [OpenSpec](https://github.com/Fission-AI/OpenSpec) planen: erst Anforderungen, Entwurf und Aufgaben als Dateien im Repo festhalten und prüfen, dann mit dem Coding-Agenten umsetzen und gegen die Anforderungen testen.

**Nutzen:** Weniger Missverständnisse bei Änderungen mit vielen Wechselwirkungen, z. B. Puffer, RTT, CLI oder Konfigurationsmatrix. Für kleine Fixes zu aufwendig.

## Abhängigkeiten

Braucht         | Warum
--------------- | -----------------------------------------------------------------
nichts in Trice | Werkzeug für die Arbeitsweise; Node.js-Installation lokal nötig
Passt zu        | AGENTS.md und `handsoff_<tag>.md` als Ergänzung, nicht als Ersatz

## Ist-Zustand

Nicht installiert, keine `openspec/`-Dateien im Repo.

## Offene Entscheidungen

1. Einführen oder nicht.
2. Pilotaufgabe. Der bisherige Vorschlag „Verhalten bei Verlust des J-Link während RTT“ ist inzwischen weitgehend geklärt (siehe `docs/rm/rtt.md`, Abschnitt „Direct RTT plus deferred UART without an RTT host“). Neuer Kandidat: der erste Anwendungsfall aus [CLI-Schnittstellen](optional-CLI-interfaces.md).

## Nächste Schritte

1. Pilot wählen.
2. OpenSpec lokal installieren, für den Pilot einen Vorschlag erstellen, reviewen, umsetzen.
3. Nach dem Pilot entscheiden, ob es dauerhaft genutzt wird.

Anhang: Handoff zu OpenSpec.

---

## Anhang: Handoff: OpenSpec für Trice und Codex

**Stand:** 14. November 2026  
**Zweck:** Zusammenfassung und Arbeitsgrundlage für einen späteren Chat bzw. einen Coding-Agenten.  
**Projekt:** [Trice](https://github.com/rokath/trice)  
**Status:** Konzept und Einführungsvorschlag. OpenSpec wurde im Rahmen dieses Hand-offs **nicht** installiert, und das Trice-Repository wurde **nicht** verändert.

### 1. Was ist OpenSpec?

[OpenSpec](https://github.com/Fission-AI/OpenSpec) ist ein Open-Source-Werkzeug von Fission AI für **Spec-Driven Development (SDD)** mit KI-Coding-Assistenten, darunter Codex. Es organisiert Anforderungen, Entwurfsentscheidungen und Implementierungsschritte als versionierbare Dateien im Projekt.

Leitprinzip:

> Erst festlegen, **was** geändert werden soll und **woran die korrekte Umsetzung erkennbar ist**; dann implementieren und gegen diese Vereinbarung prüfen.

Typischer Ablauf:

1. **Explore:** Problem, bestehenden Code und Alternativen untersuchen (optional).
2. **Propose:** Änderungsvorschlag, Requirements, ggf. Design und Aufgaben formulieren.
3. **Review:** Entwickler prüft und korrigiert die Spezifikation, **bevor Code geändert wird**.
4. **Apply:** Codex implementiert die vereinbarten Aufgaben.
5. **Verify:** Tests und Abgleich mit den Requirements; Abweichungen berichtigen.
6. **Archive:** Änderung abschließen; dauerhafte Projektspezifikationen aktualisieren.

OpenSpec ist **kein** Compiler, Testframework und kein Garant für korrekten Code. Die Qualität der Spezifikation und der Tests bleibt entscheidend.

### 2. Warum für Trice interessant?

Trice ist ein konfigurierbares C-basiertes Embedded-Tracing-/Logging-System mit Host-Werkzeugen. Bei größeren Änderungen bestehen mehrere, leicht zu übersehende Wechselwirkungen:

- Direct/Deferred Mode, SEGGER RTT und UART, verbundenes oder getrenntes Debug-Probe.
- Buffering, Reentrancy, Critical Sections, `TRICE_PROTECT`, `TRICE_OFF`.
- Unterschiedliche MCU-Demos, u. a. STM32F030 und STM32L432 mit vielen Konfigurationen.
- Host-CLI, Tests, CI und Dokumentation können von derselben Änderung betroffen sein.

Bislang werden Aufgaben für Codex oft in freien `handsoff_*.md`-Dateien beschrieben. Diese sind weiterhin nützlich, besonders für Projektkontext und die Übergabe zwischen Chats. OpenSpec **ergänzt** sie um standardisierte Änderungsartefakte, nachvollziehbare Anforderungen und einen expliziten Implementierungs-/Prüfprozess.

**Sinnvolle Einsatzfälle:** CLI-Umbauten, Buffering/RTT-Verhalten, Konfigurationsmatrix, API-Änderungen, neue Host-/Target-Funktionen.  
**Eher nicht sinnvoll:** kleine, lokal eindeutige Bugfixes oder reine Textkorrekturen; der Spezifikationsaufwand sollte proportional zum Risiko bleiben.

### 3. Dateien im Repository

Schematisches Beispiel für einen Änderungsordner (Details hängen vom konfigurierten OpenSpec-Schema und der Version ab):

```text
trice/
├── AGENTS.md                     # falls bereits vorhanden: Projektregeln, separat von OpenSpec
├── openspec/
│   ├── config.yaml               # projektspezifische OpenSpec-Konfiguration
│   ├── specs/                    # langfristig gültige Anforderungen
│   └── changes/
│       └── rtt-disconnect/
│           ├── proposal.md       # Motivation, Ziel, Umfang
│           ├── design.md         # Entwurfsentscheidungen (sofern erforderlich)
│           ├── tasks.md          # Arbeitsschritte / Checkliste
│           └── specs/
│               └── rtt-disconnect/
│                   └── spec.md  # Anforderungen und Szenarien dieser Änderung
└── .agents/skills/               # durch OpenSpec erzeugte Agent-Skills (versionsabhängig)
```

Das ist **ein illustratives Layout**, keine Behauptung, dass diese Dateien bereits existieren oder bei jeder Änderung zwingend erzeugt werden.

Die Spezifikationsdateien sollten zusammen mit den Codeänderungen in Git versioniert werden. Sie erklären später, *warum* eine Implementierung so gestaltet wurde.

### 4. Installation und Initialisierung auf dem Mac

Für einen Mac mit Homebrew:

```sh
brew install openspec
openspec --version
```

Falls bereits installiert:

```sh
brew upgrade openspec
openspec --version
```

Danach **im lokalen Trice-Repository** (Verzeichnis vor Ort anpassen):

```sh
cd /pfad/zu/trice
git status --short
openspec init --tools codex
```

**Wichtige Vorsichtsmaßnahmen:**

- Vor `init` den Git-Status prüfen; vorhandene OpenSpec-/Agent-Dateien sichten.
- `init` kann integrationsbezogene Dateien erzeugen/aktualisieren und alte OpenSpec-Artefakte bereinigen. Änderungen mit `git status` und `git diff` prüfen.
- Bei bereits vorhandener OpenSpec-Installation zuerst `openspec --version`, `openspec init --help` und die ausgegebene Codex-Aufrufsyntax ansehen.
- Der genaue Pfad der erzeugten Skills kann von der OpenSpec-Version abhängen.

Hilfreiche Terminalbefehle:

```sh
openspec list
openspec list --specs
openspec --help
openspec update --dry-run
```

`openspec update` aktualisiert die erzeugten Agent-Anweisungen eines bereits initialisierten Projekts. Ein Update der CLI und das Aktualisieren der Projektintegration sind getrennte Schritte.

### 5. OpenSpec in Codex benutzen

**Unterscheidung:** `openspec ...` wird im **Terminal** ausgeführt; OpenSpec-Skills werden im **Codex-Chat** aufgerufen.

Nach der Initialisierung die **tatsächlich ausgegebene Syntax** verwenden. In aktuellen OpenSpec-Versionen für Codex sind dies beispielsweise:

```text
$openspec-explore
$openspec-propose
$openspec-apply
$openspec-archive
```

Aeltere Beispiele in Dokumentation oder im Netz verwenden `/opsx:propose` usw. Die konkrete lokale Integration hat Vorrang. Weitere Skills und Bezeichnungen können vom aktiven Profil abhängen.

**Empfohlener Arbeitsmodus:**

1. In Codex bestehendes Verhalten und relevante Quelldateien untersuchen lassen.
2. Mit `$openspec-propose` einen Vorschlag erstellen lassen: **noch keinen Produktionscode ändern**.
3. `proposal.md`, Requirements, Design und `tasks.md` manuell prüfen; offene Punkte und unzulässige Annahmen korrigieren.
4. Anforderungen durch konkrete, nachprüfbare Szenarien ergaenzen.
5. Erst nach Freigabe `$openspec-apply` ausführen.
6. Für relevante Target-/Host-Konfigurationen Build, Tests, CI und Dokumentation prüfen; Ergebnisse dokumentieren.
7. Nach Abschluss archivieren und committen.

Bei größeren Arbeiten können neue Codex-Sessions auf die im Repository gespeicherten Spezifikationen zurückgreifen, statt ausschließlich vom Chatverlauf abzuhängen.

### 6. Erster Pilot für Trice: J-Link-Verlust bei RTT

**Mögliche Pilotaufgabe:** Erwartetes Verhalten von Trice beim Trennen eines J-Link/Debug-Probes während RTT-Ausgabe definieren und gegebenenfalls verbessern.

Das Beispiel ist ein **Kandidat**, kein bereits beschlossener Änderungswunsch. Insbesondere darf der Coding-Agent aus den folgenden Fragen **keine bestehenden Garantien erfinden**.

#### Vor der Implementierung klären

- Was ist das dokumentierte Ist-Verhalten in Direct und Deferred Mode?
- Welche Buffer-Arten sind beteiligt, welche laufen voll, und was passiert dann mit Records?
- Darf oder muss Trice bei fehlendem Host blockieren? Unter welchen Konfigurationen?
- Welche Eigenschaften müssen in Interrupt-Kontexten erhalten bleiben?
- Welche Rolle spielen `TRICE_PROTECT`, Critical Sections und unterschiedliche RT(T)-Konfigurationen?
- Welches Verhalten ist nach Wiederverbinden des Debuggers erforderlich?
- Was ist die erwartete Politik für Record-Verlust, Reihenfolge und Fehlermeldung?
- Wie lässt sich das ohne physisches Abziehen reproduzierbar testen?

#### Mögliche Akzeptanzkriterien (erst nach technischer Klärung verbindlich)

- Für jeden betroffenen Modus ist das Verhalten bei Host-Verlust und -Wiederkehr beschrieben.
- Die getroffene Entscheidung über Blockieren, Verwerfen oder Puffern ist explizit und begründet.
- Betroffene Konfigurationen und deren Regressionstests sind identifiziert.
- Fehlerfälle sind deterministisch testbar oder als Hardwaretests gekennzeichnet.
- Keine nicht beabsichtigten Änderungen an UART oder `TRICE_OFF`.
- Dokumentation und Ergebnisse der Tests passen zur Implementierung.

#### Beispielprompt für Codex

```text
$openspec-propose

Repository: rokath/trice.

Untersuche das bestehende Verhalten bei Verlust einer J-Link-Verbindung
während SEGGER-RTT-Ausgabe. Berücksichtige Direct/Deferred Mode,
Puffer, Interrupt-Kontext, TRICE_PROTECT und relevante Beispiele/Tests.

Erstelle zunächst ausschließlich eine OpenSpec-Änderung mit:
- Beschreibung von Ist-Verhalten und Problem,
- klar abgegrenztem Ziel und Nicht-Zielen,
- prüfbaren Anforderungen und Szenarien,
- Alternativen/Trade-offs,
- Aufgaben und Testplan.

Ändere vor meiner ausdrücklichen Freigabe KEINEN Produktionscode.
Keine Vermutungen über bestehendes Trice-Verhalten als Fakten ausgeben.
Zeige offene technische Entscheidungen und erforderliche Rückfragen.
```

Der Agent sollte sein Ist-Verhalten aus dem **tatsächlichen Repository** und den Tests ableiten, nicht aus dieser Hand-off-Datei.

### 7. Zusammenspiel mit AGENTS.md und handsoff-Dateien

| Instrument | Rolle |
|---|---|
| `AGENTS.md` | Dauerhafte Arbeitsregeln für Coding-Agenten: Build, Stil, Tests, verbotene Seiteneffekte. |
| `handsoff_*.md` | Freie Übergaben und Hintergrundwissen für spätere Chats/Aufgaben. |
| `openspec/specs/` | Längerfristig gültige fachlich-technische Anforderungen. |
| `openspec/changes/<name>/` | Begrenzte, nachvollziehbare Einzelveränderung samt Vorschlag, Aufgaben und Spezifikationsdelta. |
| Git/CI | Versionshistorie und ausführbarer Nachweis der Qualität. |

Keine Informationen blind duplizieren. Zum Beispiel sollten allgemeine Trice-Build-/Testregeln in `AGENTS.md` stehen, während eine einzelne RTT-Verhaltensänderung in OpenSpec spezifiziert wird.

### 8. Einführungsempfehlung und Abnahmekriterien

**Klein anfangen:** Zunächst einen einzigen überschaubaren Pilot-Change auswählen. Bestehende Trice-Workflows nicht gleichzeitig umbauen.

Erfolgreich ist der Versuch, wenn:

1. Codex die relevanten Anforderungen **vor** der Implementierung konkretisiert.
2. Der Entwickler das Verhalten und die Alternativen ohne erneutes Rekonstruieren eines Chats prüfen kann.
3. `tasks.md` den wirklichen Fortschritt abbildet.
4. Builds/Tests und Dokumentation den vereinbarten Szenarien entsprechen.
5. Ein neuer Chat bzw. eine neue Codex-Session die Aufgabe aus Repository-Dateien fortsetzen kann.
6. Der zusätzliche Prozessaufwand in einem vernünftigen Verhältnis zum vermiedenen Fehlerrisiko steht.

Wenn diese Vorteile nicht eintreten, für einfache Änderungen weiter direkt mit Codex arbeiten.

### 9. Nächste Schritte für einen späteren Agenten

- **Nicht blind installieren oder implementieren.** Zuerst lokale Version, Repositorystatus und bestehende Instruktionen prüfen.
- Aktuelle offizielle OpenSpec-Dokumentation mit installierter Version abgleichen.
- OpenSpec in einem sauberen Trice-Branch oder einem getrennten Worktree initialisieren.
- Mögliche Pilotaufgabe mit dem Entwickler festlegen; keine Beispielanforderung eigenmächtig als entschieden behandeln.
- Einen Change **nur spezifizieren**, zur Begutachtung vorlegen und erst nach Freigabe anwenden.
- Vorhandene CI-/Testmatrix berücksichtigen, ohne unnötige riesige Testquellen zum Maßstab für alle Beispiele zu machen.

### 10. Quellen

- Projekt: https://github.com/Fission-AI/OpenSpec
- Dokumentationsübersicht: https://openspec.dev/docs
- Installation: https://github.com/Fission-AI/OpenSpec/blob/main/docs-lab/start/installation.md
- Projekt-Setup: https://github.com/Fission-AI/OpenSpec/blob/main/docs-lab/start/setup.md
- CLI-Referenz: https://github.com/Fission-AI/OpenSpec/blob/main/docs-lab/reference/cli.md
- Trice: https://github.com/rokath/trice

*Hinweis: OpenSpec entwickelt sich schnell. Kommandos, Skill-Namen und erzeugte Verzeichnisse können sich ändern; vor der praktischen Anwendung die installierte Version und deren Hilfe prüfen.*
