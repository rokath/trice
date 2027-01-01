# Trice — Trace IDs for Embedded C

[![License](https://img.shields.io/github/license/rokath/trice)](./LICENSE.md)
[![Latest release](https://img.shields.io/github/v/release/rokath/trice)](./docs/TriceGuide.md#project-resources)
[![Downloads](https://img.shields.io/github/downloads/rokath/trice/total)](./docs/TriceGuide.md#project-resources)
[![Target library CI](https://github.com/rokath/trice/actions/workflows/trice_lib_ci_full.yml/badge.svg)](./.github/workflows/trice_lib_ci_full.yml)

**Write `printf`-style log calls in C. Your PC formats the text.**

Firmware (C, `rpm = 1500`)        | UART or RTT           | PC (`trice log`)
--------------------------------- | --------------------- | ------------------
`trice("Speed = %u rpm\n", rpm);` | ID + `1500` in binary | `Speed = 1500 rpm`

1. [Add the library](docs/TriceUserManual.md#bring-trice-into-your-firmware) to your firmware, [configure UART or RTT](docs/rm/quickstarts.md) and call `trice()`.
2. Run `trice bind` before compiling. It assigns message IDs and stores the format strings in `til.json`.
3. Build and flash your firmware. On your PC, run [`trice log`](docs/TriceUserManual.md#decode-the-bytes) from the directory containing `til.json`.

**[Try the PC demo without a board](docs/TriceUserManual.md#see-your-first-log)** — [set up the tools](docs/TriceUserManual.md#get-lib-and-tools), then run `./demo/deferred/run.sh` from the repository root.

<div align="right" markdown="1">

*Hi, I am Trice.*<sup><a href="#note-name">*</a></sup>

</div>
<img align="right" src="docs/ref/TriceGirl-167x222.png" width="115" alt="Trice project mascot">

**Log C-code in 3 or 7 Assembler instructions (< ~16 clocks) per call.**<sup>[1](#note-speed)</sup><br>
Printf-like calls.<sup>[2](#note-calls)</sup> Compact records.<sup>[3](#note-records)</sup> Even from interrupt handlers.<sup>[4](#note-interrupts)</sup> Compiler-independent.<sup>[5](#note-compiler)</sup> ID-free user code.<sup>[6](#note-ids)</sup> Aliases for legacy code.<sup>[7](#note-aliases)</sup> Flash ~1 KB; no printf lib<sup>[8](#note-memory)</sup>

Trace interrupts, sensor readings and command responses.<sup>[9](#note-commands)</sup> Read the log as text,<sup>[10](#note-text)</sup> work with structured values,<sup>[11](#note-fields)</sup> [save measurements as CSV](docs/rm/visualization.md#save-two-values-as-csv) or plot them live.<sup>[12](#note-plots)</sup>

**[Explore Trice in the Guide](docs/TriceGuide.md#entry-points)** · **[Features at a glance](docs/rm/feature_overview.md)**

Before upgrading a 1.x project, read the [migration guide](docs/rm/id_management.md#migrating-1x-scripts-and-projects): format braces, CLI options, tags and generated paths have changed. Keep old captures with their [matching host tool and dictionaries](docs/rm/id_management.md#compatibility-with-firmware-and-host-tool-versions).

**Keep interrupt logging light:** transmit raw hardware counter stamps and let the host [reconstruct wraps and convert units](docs/rm/stamp_expressions.md). Moving this arithmetic to the host can significantly reduce target CPU work, especially when logging in interrupt handlers.

<details markdown="1"><summary>Small demo animation</summary>

![Colored Trice output with source locations and timestamps](./docs/ref/life0.gif)

</details>
<br>

[Project statistics](https://rokath.github.io/trice/stats/) · [Code signing policy](CODE_SIGNING_POLICY.md)

If Trice helps your work, [support the project](docs/rm/project_resources.md#support-and-sponsoring).

---

Footnotes:

<a id="note-name"></a>\* The name combines ***TR***ace ***I***Ds, ***C*** and ***E***mbedded systems.

<!-- Keep these links in an ordinary list: GitHub does not rewrite relative document links inside Markdown footnotes. -->
1. <a id="note-speed"></a>Record creation in an optimized configuration; transmission is handled separately. See the [measurement and configuration](docs/rm/performance.md#clock-measurements-and-disassembly-for-fastest-configurations).
2. <a id="note-calls"></a>[Printf-like syntax and supported formats](docs/rm/printf_comparison.md).
3. <a id="note-records"></a>[Compact binary records and transfer size](docs/rm/binary_encoding.md#minimal-transfer-bytes-amount).
4. <a id="note-interrupts"></a>Trice calls can be used directly inside interrupt handlers. The [example output](docs/rm/cli.md#example-output) shows interrupt-originated `ISR:` messages mixed with events from normal application code.
5. <a id="note-compiler"></a>[Target-code portability and modularity](docs/rm/overview.md#portability-and-modularity).
6. <a id="note-ids"></a>[Bind](docs/rm/bind.md) keeps numeric IDs out of user log calls; see its [supported constructs and compiler requirements](docs/rm/bind.md#bind-limits).
7. <a id="note-aliases"></a>[Aliases for existing logging and assert macros](docs/rm/legacy_user_code.md#legacy-user-code-option-trice-aliases-adaptation).
8. <a id="note-memory"></a>[Small configurations and measured memory use](docs/rm/memory_usage.md#reproducible-f030-comparison).
9. <a id="note-commands"></a>[Asynchronous Broadcast Commands and responses](docs/rm/abc_asynchronous_broadcast_commands.md).
10. <a id="note-text"></a>[Text output and event boundaries](docs/rm/structured_logging.md#output-formats-and-event-boundaries).
11. <a id="note-fields"></a>[Structured Logging with named values](docs/rm/structured_logging.md).
12. <a id="note-plots"></a>[Live visualization with the LabPlot demo](docs/rm/visualization.md#setting-up-the-labplot-demo).
