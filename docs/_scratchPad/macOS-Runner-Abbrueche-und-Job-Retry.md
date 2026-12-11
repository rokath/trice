# macOS-Runner-Abbrüche und gezielter Job-Retry

Bei [PR #818](https://github.com/rokath/trice/pull/818) wurden die macOS-ARM64-Jobs von [install-checks](https://github.com/rokath/trice/actions/runs/48823955428) und [Native Trice tests](https://github.com/rokath/trice/actions/runs/48823955448) im ersten Versuch abgebrochen, ohne dass GitHub Testschritte aufzeichnete. Der Archiv-Sammelcheck meldete `abandoned`, die Jobs-API meldete `cancelled`. Nach einem gezielten Neustart bestand die Archivprüfung auf demselben Commit. Die genaue Ursache des Abbruchs ist offen.

Ein Retry im Testskript kann diesen Fall nicht abfangen, weil der Job das Skript beim Abbruch nicht erreicht.

Falls die Abbrüche wiederholt Aufwand verursachen, einen separaten Workflow auf `main` prüfen:

- Nach Abschluss eines der beiden genannten PR-Workflows nur den betroffenen macOS-ARM64-Job betrachten.
- Höchstens einen Neustart auslösen, wenn der PR noch offen ist, der Lauf zu seinem aktuellen Commit gehört und GitHub einen Infrastrukturabbruch eindeutig ausweist.
- Manuelle Abbrüche, durch neue Commits ersetzte Läufe und fehlgeschlagene Testschritte vom Retry ausschließen. Der Pflichtcheck muss weiterhin die echte Archivprüfung bestehen.

Vor der Umsetzung klären, ob sich `abandoned` über eine verlässliche Schnittstelle von einem manuellen Abbruch unterscheiden lässt. `cancelled` allein reicht als Auslöser nicht aus.
