# Optionale Ideen: Trace-Analyse

**Stand:** 2027-01-01 · **Status:** Ideensammlung, kein Umsetzungsauftrag.

**Idee:** Aufgezeichnete Trice-Logs gezielt auswerten: gute und fehlerhafte Läufe vergleichen, Laufzeiten zwischen zwei Events statistisch auswerten und Ausreißer erklären, mögliche Aufrufpfade zu einem Event bestimmen, Analyse-Einstellungen mit Kollegen teilen. Die Ideen stammen aus dem Austausch mit Bero Brekalo (Dezember 2026), der solche Werkzeuge für eigene Trace-Systeme nutzt.

**Nutzen:** Fehler in langen Mitschnitten schneller finden, vor allem bei Timing- und Interrupt-Problemen.

## Abhängigkeiten

Braucht                                       | Warum
--------------------------------------------- | -----------------------------------------------
NDJSON, Structured Logging                    | vorhanden; maschinenlesbare Eingabe für Skripte
[TEO](optional-TEO.md)                        | Host Breakpoints als interaktiver Einstieg
[TEE/TEM](optional-TEE-TEM-implementation.md) | fremde Messdaten neben den Trice-Events

## Bewertung

Idee                                            | Vorschlag
----------------------------------------------- | ----------------------------------------------------------------------------------------------------------
Mitschnitte wiedergeben                         | vorhanden: `-binaryLogfile`, `-p FILEBUFFER`; Mitschnitt mit Firmware, TIL/LI und Tool-Version archivieren
Breakpoints im Mitschnitt                       | in [TEO](optional-TEO.md) als Host Breakpoints
Gute und fehlerhafte Läufe vergleichen          | fallbezogen per Skript oder KI auf NDJSON; eigenes Werkzeug erst bei wiederkehrendem Bedarf
Profiling, Ausreißer erklären                   | per Skript oder KI auf Stamps und Feldern; `unwrap()`/`delta()` sind vorhanden
Aufrufbaum per ELF/DWARF                        | liefert nur Kandidatenpfade; extern analysieren
Teilbare Analyse-Einstellungen                  | erst bei konkretem Bedarf; bis dahin Skripte und Befehlszeilen im Repo
Szenario auf dem Target reproduzieren           | anwendungsspezifisch; ABC und [MCU-Simulation](optional-MCU-simulation.md) sind Bausteine
Instrumentierung ohne Quelländerung             | andere Architektur als Trice-Makros mit Bind; nicht geplant
Records nach Interrupt-Unterbrechung reparieren | nicht geplant; Trice erkennt Verluste per Cycle Counter

## Offene Entscheidungen

1. Gibt es einen wiederkehrenden Analysefall, der ein eigenes Werkzeug rechtfertigt, z. B. einen Trace-Vergleich in der CI?
2. Bero antworten und zu GitHub Discussions einladen (Antwortvorschlag im Anhang).

## Nächste Schritte

Keine, solange kein konkreter Bedarf besteht. Bei Bedarf: einen echten Mitschnitt nehmen und die Analyse zuerst als Skript über NDJSON umsetzen.

Anhang: Handoff zu Bero Brekalos Ideen mit seinen Originalkommentaren.

---

## Anhang: Handoff — Bero Brekalo's ideas and their relevance to Trice

**Status:** Discussion / design reference, not an implementation mandate  
**Date:** 2026-12-04  
**Context:** LinkedIn exchange with Bero Brekalo about embedded tracing, trace replay and execution analysis.

### Purpose and outcome

Preserve Bero's contributions, assess them against the existing Trice implementation and the `wip` scratchpad plans, and document the resulting design considerations. The original comments are included verbatim in the appendix. The rest of this document distinguishes Bero's reported approach from possible Trice adaptations and the conclusions of the subsequent discussion.

Bero's practical experience and independent approach have already influenced the Trice roadmap, particularly Host Breakpoints and external binary data integration. Most of the other underlying concepts are already supported by Trice, planned, or can be handled by external analysis tools and AI-assisted workflows. No fundamental architectural change or additional Trice analysis application is currently justified by this exchange alone.

### Existing architecture and terminology

- **Trice Target Library:** efficient generation of binary Trice Events on embedded targets.
- **tlog / trice log:** receive, decode and format Trice Events.
- **TEO — Trice Event Observer:** planned interactive event-oriented viewer, including Host Breakpoints.
- **TEE — Trice Event Encoder:** proposed independent CLI-configurable component converting external binary data into Trice Events.
- **TEM — Trice Event Merger:** proposed independent component merging multiple binary Trice Event Streams.
- **DS — Display Server:** existing combination of formatted log lines from separate loggers.
- **TriceABC — Asynchronous Broadcast Commands:** existing mechanism for incoming Trice records to trigger selected application handlers.

TEE is an encoder, not an execution or analysis engine. TEE can be used without TEM; TEM can merge native Trice streams without TEE. The current design principles are lightweight targets, independent host components, existing protocol compatibility, bounded buffering, no target halt caused by host processing, and simplicity over universality.

### Binary recording and interactive trace replay

Bero predominantly works with binary captures, rather than human-readable files. His Eclipse integration (a VS Code version is being worked on) allows a user to place breakpoints in a recording, navigate forward or backward through recorded tracepoints, skip uninteresting points, and apply filters. This is navigation through observed events, not reverse execution of the target or reconstruction of every machine state.

**Trice:** `-binaryLogfile` (`-blf`) and `FILEBUFFER` already support recording and offline decoding. Structured Logging additionally provides machine-readable events. TEO provides a natural interface for interactive investigation. Binary files should remain the authoritative capture where possible; decoded text, NDJSON, KV and CSV are derived views.

![Binary trace archive and derived views](ref/11_handsoff_bb/bb_binary_trace_archive.svg)

#### Archive reproducibility

Keep captures with matching `til.json`, `li.json`, firmware/build or Git revision and host-tool version. The current CLI help already recommends archiving firmware, TIL/LI and host-tool version together. Where relevant also preserve decoder/framing/encryption/byte-order settings, timestamp units or frequency, ELF/DWARF, source revision, source identification and clock mapping. A manifest or packaging convenience could help, but no new archive tool or format is required at present. The original binary capture and the matching metadata must not be silently replaced by the latest TIL/LI.

### Host Breakpoints

Bero's trace breakpoints motivated the planned TEO Host Breakpoint concept. An event matching a breakpoint halts automatic navigation in the relevant view, not the embedded application. Incoming events continue to be recorded or buffered within available capacity. Other views may continue independently.

![Host Breakpoints without stopping the target](ref/11_handsoff_bb/bb_host_breakpoints.svg)

The `wip` handoff already covers basic ID-based breakpoints, enable/disable, removal, continue, and jumping to previous/next breakpoints. Conditional breakpoints are a future option. Examples include an ID, a tag or log level, a message substring, and a typed payload threshold. Further possible predicates include event sequences, counts and timing constraints, if a concrete use case warrants them. A condition language and handling of missing fields would need separate specification. No unbounded buffer or loss-free capture guarantee is implied.

### Comparison of good and failing execution traces

Bero reports that his tool can scan one or more complete traces and identify differences between successful and failing iterations. He pays special attention to preemptions, including RTOS/Linux scheduling and traced interrupts. The exact algorithm is not described in the comments.

![Illustrative trace divergence](ref/11_handsoff_bb/bb_trace_diff.svg)

Potential analysis dimensions: event IDs and order, named field values, missing/additional events, durations and time offsets, repeated sequences, task or interrupt context. A naive line-by-line comparison can be misleading in concurrent or variable-timing systems. Alignment should account for allowed deviations, context switches, capture loss and build-dependent IDs. A previously suggested `trice diff good.bin failed.bin` is only an illustrative idea, not an existing command or a recommended implementation commitment.

**Conclusion:** Trice's structured records are already suitable input for external comparison. An AI agent can generate a small case-specific analysis program, align traces, calculate differences and present evidence. A dedicated reusable comparator is justified only by repeated workflows, reproducibility or CI needs, not by this discussion alone.

### Profiling and deviation analysis

Bero describes a separate profiling tool. Timestamp-enabled tracepoints are selected as measurement boundaries after capture; the tool reports statistics and can relate unusual times to intervening recorded events such as interrupts, waiting for external events or timeouts. He mentions high-resolution timers (e.g. SysTick on ARM). The timer's actual resolution, direction, wrap and conversion depend on the target configuration.

![Example of a long measured interval](ref/11_handsoff_bb/bb_profiling.svg)

Possible metrics include sample count, minimum, median, mean, P99 and maximum. START/END pairing must account for repeated, nested or concurrent executions; missing records, clock wrap, unmatched boundaries and inconsistent time bases must be handled explicitly. Correlation with an interrupt or timeout is not by itself proof of causation. The examples below are illustrative, not measurements from Trice or Bero:

| Metric | Example |
| --- | ---: |
| Measurements | 10,000 |
| Minimum | 12 us |
| Median | 14 us |
| Mean | 15.2 us |
| P99 | 21 us |
| Maximum | 187 us |

**Trice:** timestamp expressions already support `unwrap()` and `delta()` for log output, and Structured Logging exposes available timestamps and named fields. `-vis` exports selected numeric measurements to CSV/UDP; stateful `unwrap()` and `delta()` are not available in `-vis`. Existing analysis and visualization applications can process exported data. Perfetto/Chrome Trace and Eclipse Trace Compass/CTF adapters are already mentioned in the interface plans. A cycle counter used for loss detection must not be confused with a CPU cycle timer.

**Conclusion:** AI-assisted analysis of selected captures can calculate these statistics and correlate outliers with relevant events. There is no immediate reason to implement a dedicated profiler inside Trice.

### External measurement and protocol data integration

Bero describes preprocessors for Wireshark packet payloads (Ethernet, USB, etc.) and for logic state analyzer or Tektronix MSO recordings. His motor-driver example is correlating observed current spikes or stall detection with software behavior. The merged data is presented as if the target had traced the packet itself.

This idea became TEE and TEM. The implementation basis is now [optional-TEE-TEM-implementation.md](optional-TEE-TEM-implementation.md).

![External data integration and event correlation](ref/11_handsoff_bb/bb_event_correlation.svg)

### Shareable analysis configurations

Bero separates tracepoint definitions (XML) from execution-control definitions (XML). The latter contain filters and breakpoints and can be versioned and exchanged with colleagues. Several investigators can work on the same captured data and retain distinct analysis configurations.

TEO currently plans independent views and browser-local view preferences. This is not the same as a project-versioned, portable analysis definition. A shareable configuration could be considered if a recurring collaboration need arises, e.g.:

```yaml
breakpoints:
  - id: 12345
  - tag: err
filters:
  exclude:
    - debug
measurements:
  - name: motor_response
    start_id: 1001
    end_id: 1002
```

This is illustrative YAML, not an existing Trice file format. Reusable analysis recipes can also be maintained as ordinary Markdown, scripts, command lines or AI prompts in the project repository. TEE configuration files describe encoding/mapping, not the execution of analysis recipes. No requirement for a new common analysis configuration format follows from the discussion.

### Reverse Call Tree

Bero reports that reaching a breakpoint triggers construction of a reverse call tree using ELF/DWARF information. The comments do not specify whether this is a static candidate graph, a reconstructed dynamic path, or a hybrid.

![Illustrative candidate call path](ref/11_handsoff_bb/bb_reverse_call_tree.svg)

Source code, ELF/DWARF and recorded file/line/ID information can identify call sites and candidate paths. They cannot in general establish the actual dynamic call history in the presence of indirect calls, recursion, interrupts, task switches or optimization. Additional observed context (e.g. function entry/exit, task IDs, interrupt events, stack snapshots) may be required. AI can use the available evidence and generate targeted scripts to reconstruct candidate paths, explicitly distinguishing hypotheses from observed execution. No new Trice call-tree tool is currently required.

### Reproducible target execution

Bero distinguishes analysis of a recorded trace from executing a prepared scenario on a target. To reproduce a scenario, event timing must be definable relative to application-generated events, events generated by the other side, and specific interrupts. He explicitly states that he has no automated process for this yet. He tests reproducibility before handing over a target executable.

| | Trace replay | Target replay |
| --- | --- | --- |
| Operation | Inspect recorded events | Execute application code again |
| Target required | No | Depends on test setup |
| Timing | Historical timestamps | Must be reproduced or controlled |
| Information | Observed trace | Relevant inputs, context and scheduling |

TriceABC provides a related mechanism: incoming binary records can trigger selected application handlers. Existing host-side ABC tests and BcSim demonstrate binary transport and dispatch; the BcSim documentation explicitly says newly joining participants do not replay previous traffic. MCU simulation with LabWired is also already considered in the scratchpad. None of these by itself guarantees deterministic replay of arbitrary firmware. A complete timing-controlled scenario may require input capture, synchronization, scheduler/interrupt control or simulation and application-specific instrumentation. This is a potential use case for ABC, not a new core requirement.

### Instrumentation without modifying customer source code

Bero works primarily on customer code and keeps the original files unchanged. His Eclipse plugin displays tracepoint markers, stores trace definitions and administrative build/transport settings in XML, generates instrumented source files, and can generate clean sources and XML from instrumented sources. Multiple tracepoint sets can coexist; separate execution-control files allow different developers to analyze the same captures. Source version information can refer to Git or ClearCase. A separate merge tool carries tracepoint definitions forward when customer sources change.

Trice takes a different approach through explicit trace macros and Bind/Insert/Clean workflows. External instrumentation definitions could be useful for specific customer constraints but introduce source mapping, generated-source management and merge complexity. There is currently no reason to adopt this alternative instrumentation architecture.

### Trace integrity and interrupt preemption

Bero avoids target locking to limit effects on real-time behavior. A separate tool scans captures for interrupted record writes and attempts to restore record integrity. It uses ELF information to identify functions reachable from interrupt handlers and the trace IDs they may emit. It also flags trace-buffer overflow. The discussion does not establish that arbitrary damaged or missing data can be uniquely recovered; atomic instruction availability and implementation are platform-dependent.

Trice should retain its existing approach to consistent target-side record generation, framing, diagnostics and cycle-counter-based loss detection, subject to the selected target configuration. Detecting loss and recovering synchronization is different from reconstructing missing data. No post-hoc record-repair tool is currently recommended. Existing and future bounded host queues must report or account for loss rather than halt target execution.

### AI-assisted analysis rather than new tools

A central conclusion of the follow-up discussion is that the remaining analysis features do not necessarily need new dedicated tools. Trice already produces suitable machine-readable input. For case-specific offline work, an AI agent can inspect captures, relevant code and build metadata, generate and execute analysis scripts, and present results with supporting event evidence.

The three main candidate analyses are intelligent Trace Diff, profiling/outlier correlation and candidate reverse call trees. External clock correlation, analysis recipes and archive packaging are also possible without changes to the Trice core. AI does not remove the need for relevant instrumentation, valid metadata or reliable clocks, and cannot reconstruct unobserved states uniquely. For large captures, use programmatic processing rather than expecting an entire trace to fit in a model context. For repeatable CI, formal acceptance tests or recurring analysis, retain validated scripts and explicit assertions; do not make probabilistic AI judgments the sole test oracle.

### Assessment against current `wip` plans

| Topic | Existing or planned | Result of this discussion |
| --- | --- | --- |
| Binary recording and replay | `-binaryLogfile`, `FILEBUFFER` | Use existing capabilities |
| Host Breakpoints | TEO handoff, conditional predicates later | Already inspired by Bero |
| External data | TEE/TEM | Already inspired by Bero; see [optional-TEE-TEM-implementation.md](optional-TEE-TEM-implementation.md) |
| Measurement and visualization | Timestamp expressions, Structured Logging, `-vis`, VCD/adapters planned | Use existing data and external analysis |
| Trace comparison | Machine-readable event data | Case-specific AI/scripts first |
| Reverse call tree | ID/location data; source and optional ELF | Candidate paths via external analysis |
| Capture archive | Matching firmware/TIL/LI/tool version already recommended | Optional manifest/packaging convention |
| Shareable analysis control | Independent TEO views; local preferences | Optional portable recipes when needed |
| Cross-source clock alignment | Multiple sources; TEM availability-order merge | Separate offline analysis or later specification |
| Target replay | ABC and simulation building blocks | Application-specific, not automatic deterministic replay |
| External source instrumentation | Explicit macros, Bind/Insert/Clean | No change proposed |
| Integrity | Target protection/framing/loss diagnostics | No new repair tool proposed |

Earlier brainstorming suggested a staged roadmap (TEO foundations, trace analytics, event correlation, reproducible execution). The later code/document review and AI discussion supersede that suggestion as a development plan: keep already planned features, and treat specialized analysis as optional external workflows unless concrete demand demonstrates a gap. There is no essential new architectural idea requiring further Trice implementation at present.

### Collaboration

Bero offered direct email contact and a call. There is no current need for private discussion, but his original thinking and practical expertise should be explicitly acknowledged. GitHub Discussions is a more open and durable venue than LinkedIn for technical exchanges. Invite further suggestions or involvement without assuming that Bero wants to contribute code. His comments describe an Eclipse plugin/drop-in, a VS Code version in progress, and several separate tools; they do not establish whether those tools are open source or available for inspection.

Suggested public reply (latest concise version):

> Thank you, Bero, for sharing your original ideas and extensive practical experience. Your input has already inspired additions to the Trice roadmap, particularly Host Breakpoints and external data integration.
>
> I'd welcome your continued involvement in Trice's development. GitHub Discussions would be a great place to exchange ideas and share our experience with the wider community.
>
> https://github.com/rokath/trice/discussions

If further discussion becomes useful, ask about trace alignment algorithms, handling of interrupts/scheduling, the exact nature of the reverse call tree, clock correlation and the availability of the tools. These are optional discussion topics, not outstanding implementation tasks.

### References and review scope

The comparison is based on the `wip` branch inspected on 2026-12-04, including targeted reads of the following files. It is not a full code audit, a test run or a claim that every possible feature is absent elsewhere in the repository.

- [Idea pool](README.md)
- [TEE and TEM](optional-TEE-TEM-implementation.md)
- [TEO](optional-TEO.md)
- [Optional CLI interfaces](optional-CLI-interfaces.md)
- [VCD/GTKWave](optional-VCD-GTKWave.md)
- [MCU simulation](optional-MCU-simulation.md)
- [CLI implementation](https://github.com/rokath/trice/blob/wip/internal/args/init.go)
- [Structured Logging](https://github.com/rokath/trice/blob/wip/docs/rm/structured_logging.md)
- [Structured event translation](https://github.com/rokath/trice/blob/wip/internal/translator/structured.go)
- [ABC](https://github.com/rokath/trice/blob/wip/docs/rm/abc_asynchronous_broadcast_commands.md)
- [Visualization](https://github.com/rokath/trice/blob/wip/docs/rm/visualization.md)

### Appendix — Bero's original comments

The following text is copied unchanged from `Bero_1-7.md`, the earlier transcription of the six screenshots containing seven comments. The transcription removed screen-width wrapping; spelling and grammar were intentionally not corrected. The private contact address at the end of the last comment has been removed.

Thomas Höhenleitner
My emphasis is on replay of collected traces, I keep them in binary form and work with the binary representation (I almost never produce humanly readable (printed) files). The binary representation is easy to work with inside an IDE (currently Eclipse, but working on VSC version).
After collecting a trace (or several traces) I place a set of "breakpoints" on locations where I expect the problem to be.
I execute the trace until it hits one of the breakpoints. When it hits that breakpoint, the tool will generate a reverse call tree (using info from the elf/dwarf file). An option is then to let the tool to scam  the complete trace (and optionally others). It will then pinpoint where the difference is between the good iterations and the failing one. I can also step back between collected trace points to understand what went wrong. Special attention is given to preemptions (like RTOS/linux scheduling and traced interrupts).
While stepping through the trace (forward and/or backward), I can indicate what tracepoints seem to not to be  interesting (avoids stopping at these points). I can also use the IDE to set filters on them.

Thomas Höhenleitner
The wireshark integration is a "preprocessor" that will merge in the payload of the ethernet, usb, ... packets. When executing the trace it looks like the target traced the complete packet.
I also have an preprocessor (a bit tricky to use) to integrate with logic state analyzer captures or a Tektonix MSO, including analog and digital formats. I use it when dealing with motor drivers. You can observe something (like current spike, stall detection) on the scope and want to find what the code did to provoke it.

Thomas Höhenleitner
The execution of traces on target requires to "prepare" the execution scenario. You must be able to reproduce exact sequence including timing. This timing must be selectable relative to:
- events that your code generated
- events that the "other" side generated
- occurrence of particular interrupts
This means that you must think about what to trace (including timestamps) and how to force the perfect 100% reproducible scenario. Of course you will test the reproducibility before handing the "target executable".
I don't have an automated process for this yet.

Thomas Höhenleitner
I don't have a polished tool at this moment. I have an IDE integration with eclipse. It is implemented as a plugin/dropin in eclipse
This plugin allows you
- to insert trace points and specify the variables that you want to trace with optional timestamp, thread-ID, ...
- display inserted tracepoints
- generate tracepoints definition xml file that is used to generate sources that include the trace macro's
    + misc administrative info (how to build the target, what size and type of buffer to use, what function to use to stream out the trace data)
    +definition of all tracepoints
    + original source file versions (git or clearcase)
- "execute" a collected (and enhanced (like merged in wireshark)) trace
- add/change control for execution in a execution xml file. This contains:
    + filters (what trace points to display or suppress) during execution in forward and backward mode.
    + set breakpoints where execution stops (can be continued)
- perform generate "clean" source and xml file from source that contains trace macro's

Continued in next

Thomas Höhenleitner
A separate tool will scan the collected trace data file to verify and restore the trace integrity. On some target implementations a writing of an trace record can be interrupted by tracing in an interrupt handler. This tool will detect such situations and restore trace record integrity. On target I don't use any locking mechanism because this could impact the behavior of target code being executed. (On some platforms there are atomic instructions that can prevent the this problem, the fact that an architecture foresees atomic functions doesn't automatically inplay that they are implemented).
This tool uses the elf file to identify all functions that can be called from within interrupt handlers. It then scan all these functions to check if they generate trace records. The identifiers of these records are then used to hunt for interrupted records. If they occur in the trace data, the record integrity will be restored.

It will also detect and flag cases where a trace buffer has overflown.

Thomas Höhenleitner
Since I mostly work on code from customers it is important to notice that in my approach, I don't modify the code of the customer. The source file remains untouched. When editing the file inside that IDE you only see a=marker indicating that a tracepoint exists before or after that line. The trace point information is kept in a separate xml file.

This allows you to have several tracepoint collections on the same sources.

The same goes for the execution control xml file. You can have several execution control files using the same source and trace data. This allows different people to analyze the same trace data.

In order to collaborate, you just pas the two xml files (trace point definition and execution control). This allows your colleague to exactly reproduce what you have observed.

It is also a good practice to keep these xml files inside your version control system.

This approach has the advantage that it doesn't pollute the source code, but requires a special merging tool to inherit the traces when the customer changes the source files. I have a separate tool that will do deal with this problem.

Thomas Höhenleitner
Yet another tool is used to obtain profiling information from a trace.

When defining the tracepoints you must indicate that you want timestamps to be inserted (I usually use the high resolution timer (systick on ARM, ...)).

After you have collected your trace data from the target you have to specify the tracepoints involved in the measurement.

The tool will give you the statistics on these measurements, but can also use trace information to indicate what caused a deviation in time measurement (examples interrupt-x occurred, you waited on an external event, that didn't occur causing a timeout, ...)


bero
