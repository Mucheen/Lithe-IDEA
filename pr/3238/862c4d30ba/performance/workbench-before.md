# Workbench performance report

- Machine: darwin/arm64, Apple M5
- Reference machine: m4-mbp (physical), Apple M4
- Time budgets: not judged: CPU differs from the reference machine
- Large size: 10MiB
- Samples: 6 per benchmark

Summary: 28 results, 19 within budget, 2 over budget, 0 without budget, 7 not judged

| Benchmark | ns/op | B/op | allocs/op | extra metrics | vs base | Budget |
| --- | ---: | ---: | ---: | --- | --- | --- |
| BenchmarkWorkbenchStartup/welcome | 4.86 ms (not judged: CPU differs from the reference machine) | 2.26 MiB | 1113 |  | — | — not judged |
| BenchmarkWorkbenchOpenProject/tree/1000files | 44 ms (not judged: CPU differs from the reference machine) | 13 MiB | 4124 |  | — | — not judged |
| BenchmarkWorkbenchOpenProject/tree/20000files | 34.3 ms (not judged: CPU differs from the reference machine) | 12.9 MiB | 3769 |  | — | ✅ within (scale 0.78x vs 1000files <= 1.5x) |
| BenchmarkWorkbenchTreeExpand/folder100/1000rows | 2.25 ms (not judged: CPU differs from the reference machine) | 317 KiB | 1014 |  | — | — not judged |
| BenchmarkWorkbenchTreeExpand/folder100/20000rows | 2.7 ms (not judged: CPU differs from the reference machine) | 509 KiB | 1788 |  | — | ✅ within (scale 1.20x vs 1000rows <= 1.5x) |
| BenchmarkWorkbenchTreeSelect/click/1000rows | 1.81 ms (not judged: CPU differs from the reference machine) | 312 KiB | 977.5 |  | — | — not judged |
| BenchmarkWorkbenchTreeSelect/click/20000rows | 1.83 ms (not judged: CPU differs from the reference machine) | 312 KiB | 970 |  | — | ✅ within (scale 1.01x vs 1000rows <= 1.5x) |
| BenchmarkWorkbenchTreeScroll/wheel/1000rows | 405 µs (not judged: CPU differs from the reference machine) | 55.4 KiB | 167 |  | — | ✅ within |
| BenchmarkWorkbenchTreeScroll/wheel/20000rows | 478 µs (not judged: CPU differs from the reference machine) | 85.6 KiB | 286.5 |  | — | ⚠️ over: B/op 85.6 KiB > 64 KiB (+34%) (scale 1.18x vs 1000rows <= 1.5x) |
| BenchmarkWorkbenchSearch/warm/1000files | 12.3 ms (not judged: CPU differs from the reference machine) | 158 KiB | 523 |  | — | — not judged |
| BenchmarkWorkbenchSearch/cold/1000files | 21.9 ms (not judged: CPU differs from the reference machine) | 157 KiB | 535 |  | — | — not judged |
| BenchmarkWorkbenchSearch/warm/20000files | 64.2 ms (not judged: CPU differs from the reference machine) | 224 KiB | 806.5 |  | — | ⚠️ over: scale 5.22x vs 1000files > 4x |
| BenchmarkWorkbenchSearch/cold/20000files | 248 ms (not judged: CPU differs from the reference machine) | 223 KiB | 803 |  | — | ✅ within (scale 11.33x vs 1000files <= 25x) |
| BenchmarkWorkbenchOutputAppend/line/0lines | 320 µs (not judged: CPU differs from the reference machine) | 52.5 KiB | 180 | MB/s: 0.23 | — | ✅ within |
| BenchmarkWorkbenchOutputAppend/line/4000lines | 384 µs (not judged: CPU differs from the reference machine) | 51.1 KiB | 215 | MB/s: 0.19 | — | ✅ within (scale 1.20x vs 0lines <= 1.5x) |
| BenchmarkWorkbenchOutputAppend/64KiB/0lines | 2.28 ms (not judged: CPU differs from the reference machine) | 1.07 MiB | 2969 | MB/s: 28.73 | — | — not judged |
| BenchmarkWorkbenchOutputAppend/64KiB/4000lines | 2.6 ms (not judged: CPU differs from the reference machine) | 1.09 MiB | 2955 | MB/s: 25.27 | — | ✅ within (scale 1.14x vs 0lines <= 1.5x) |
| BenchmarkWorkbenchOutputScroll/wheel/4000lines | 364 µs (not judged: CPU differs from the reference machine) | 55.5 KiB | 190 |  | — | ✅ within |
| BenchmarkWorkbenchAgentStream/delta/10turns | 482 µs (not judged: CPU differs from the reference machine) | 65.4 KiB | 261.5 |  | — | ✅ within |
| BenchmarkWorkbenchAgentStream/delta/400turns | 528 µs (not judged: CPU differs from the reference machine) | 99.7 KiB | 525 |  | — | ✅ within (scale 1.10x vs 10turns <= 1.5x) |
| BenchmarkWorkbenchType/plain/100KiB | 880 µs (not judged: CPU differs from the reference machine) | 59.7 KiB | 302.5 |  | — | ✅ within |
| BenchmarkWorkbenchType/plain/10MiB | 852 µs (not judged: CPU differs from the reference machine) | 86.1 KiB | 311.5 |  | — | ✅ within (scale 0.97x vs 100KiB <= 2x) |
| BenchmarkWorkbenchType/breakpoint/100KiB | 858 µs (not judged: CPU differs from the reference machine) | 63.1 KiB | 303.5 |  | — | ✅ within |
| BenchmarkWorkbenchType/breakpoint/10MiB | 868 µs (not judged: CPU differs from the reference machine) | 88.9 KiB | 321.5 |  | — | ✅ within (scale 1.01x vs 100KiB <= 2x) |
| BenchmarkWorkbenchType/breakpointBelow/100KiB | 727 µs (not judged: CPU differs from the reference machine) | 45 KiB | 270.5 |  | — | ✅ within |
| BenchmarkWorkbenchType/breakpointBelow/10MiB | 655 µs (not judged: CPU differs from the reference machine) | 43.5 KiB | 250.5 |  | — | ✅ within (scale 0.90x vs 100KiB <= 2x) |
| BenchmarkWorkbenchType/breakpointEnd/100KiB | 679 µs (not judged: CPU differs from the reference machine) | 49.9 KiB | 262.5 |  | — | ✅ within |
| BenchmarkWorkbenchType/breakpointEnd/10MiB | 991 µs (not judged: CPU differs from the reference machine) | 48.9 KiB | 287.5 |  | — | ✅ within (scale 1.46x vs 100KiB <= 2x) |

This report never fails the build; overruns are findings to fix or to justify in the PR.

