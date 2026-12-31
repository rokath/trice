# TriceAbc example

Nine small PC programs (nodes) send and receive Trice ABC commands over a simulated bus. No hardware is needed.

## Quick start

```sh
./demo.sh   # build all nodes, run them together; the nodes print to the console
./tlog.sh   # optional: decode the recorded bus traffic abc.bus (needs tlog in PATH)
```

`./build.sh` alone only builds. It needs Bash, a C compiler and Go or an installed `trice`. `TRICE_ID_WORKFLOW=bind ./build.sh` uses Bind instead of Insert/Clean.

## Where the files are

You edit                               | Purpose
-------------------------------------- | ---------------------------------------------------------------------------------------
`N1_tx/` ... `N9_bi/`                  | Each node's `main.c` and `triceConfig.h`. `_tx` sends, `_rx` receives, `_bi` does both.
[NodeLib/node.c](NodeLib/node.c)       | Shared command handlers and node runtime.
[NodeLib/nodeAbc.h](NodeLib/nodeAbc.h) | Your selection of the commands a receiver accepts. The build never overwrites it.
[BcSim/](BcSim/BcSim_ReadMe.md)        | The simulated bus.

The build creates (all ignored by Git) | Purpose
-------------------------------------- | --------------------------------------------------------------------------
`build/source/`                        | Private copies of the sources with Trice IDs. Your sources stay unchanged.
`build/source/NodeLib/nodeAbc.c`       | Generated dispatch table: Trice ID → handler function.
`build/source/NodeLib/til.c`           | Generated text table, used by N6 and N7 to print received messages.
`build/sidecars/`                      | Generated ID headers, only with `TRICE_ID_WORKFLOW=bind`.
`build/N1_tx` ... `build/N9_bi`        | The nine programs.
`abc.bus`, `abc.log`                   | Recorded binary bus traffic of a demo run and its hexadecimal log.

## More details

- [Trice ABC example: generator and receive integration](../../docs/rm/abc_asynchronous_broadcast_commands.md#example-examplestriceabc)
- [ABC nodes: layout, startup, commands, and runtime policy](../../docs/rm/abc_asynchronous_broadcast_commands.md#abc-demo-layout-startup-and-runtime-policy)
- [BcSim: byte-stream transport, API, check program, and limitations](../../docs/rm/abc_asynchronous_broadcast_commands.md#bcsim-broadcast-byte-stream-simulator)
