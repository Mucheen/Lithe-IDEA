# Editor performance report

- Machine: darwin/arm64, Apple M5
- Reference machine: m4-mbp (physical), Apple M4
- Time budgets: not judged: CPU differs from the reference machine
- Large size: 10MiB
- Samples: 6 per benchmark
- Base machine: darwin/arm64, Apple M5

Summary: 2 results, 0 within budget, 0 over budget, 2 without budget

| Benchmark | ns/op | B/op | allocs/op | extra metrics | vs base | Budget |
| --- | ---: | ---: | ---: | --- | --- | --- |
| BenchmarkEditorViewWrapSettle/100KiB | 302 µs | 155 KiB | 579 | frames: 1, gc-pause-max-ns: 19730, max-cpu-ns: 614500, mutex-wait-ns: 0, over-25ms: 0, over-5ms: 0, sched-wait-over-1ms: 172, sched-wait-over-5ms: 111, worst-cpu-ns: 341300, worst-ns: 2323000 | +20.8% ns/op, allocs +1 | — no budget |
| BenchmarkEditorViewWrapSettle/10MiB | 79.8 ms | 2.54 MiB | 2745 | frames: 4049, gc-pause-max-ns: 21750, max-cpu-ns: 235900, mutex-wait-ns: 0, over-25ms: 0, over-5ms: 4, sched-wait-over-1ms: 6, sched-wait-over-5ms: 5, worst-cpu-ns: 32330, worst-ns: 12630000 | +5.7% ns/op, allocs +14 | — no budget |

This report never fails the build; overruns are findings to fix or to justify in the PR.

