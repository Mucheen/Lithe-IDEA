# Workbench performance report

- Machine: darwin/arm64, Apple M5
- Reference machine: m4-mbp (physical), Apple M4
- Time budgets: not judged: CPU differs from the reference machine
- Large size: 10MiB
- Samples: 6 per benchmark
- Base machine: darwin/arm64, Apple M5

Summary: 28 results, 19 within budget, 2 over budget, 0 without budget, 7 not judged

| Benchmark | ns/op | B/op | allocs/op | extra metrics | vs base | Budget |
| --- | ---: | ---: | ---: | --- | --- | --- |
| BenchmarkWorkbenchStartup/welcome | 5.29 ms (not judged: CPU differs from the reference machine) | 2.27 MiB | 1123 |  | +8.8% ns/op, allocs +10 | — not judged |
| BenchmarkWorkbenchOpenProject/tree/1000files | 31.7 ms (not judged: CPU differs from the reference machine) | 12.9 MiB | 3943 |  | -27.8% ns/op, allocs -181 | — not judged |
| BenchmarkWorkbenchOpenProject/tree/20000files | 42.2 ms (not judged: CPU differs from the reference machine) | 12.9 MiB | 3945 |  | +23.1% ns/op, allocs +176 | ✅ within (scale 1.33x vs 1000files <= 1.5x) |
| BenchmarkWorkbenchTreeExpand/folder100/1000rows | 2.01 ms (not judged: CPU differs from the reference machine) | 317 KiB | 1013 |  | -10.4% ns/op, allocs -1 | — not judged |
| BenchmarkWorkbenchTreeExpand/folder100/20000rows | 2.25 ms (not judged: CPU differs from the reference machine) | 467 KiB | 1617 |  | -16.8% ns/op, allocs -171 | ✅ within (scale 1.12x vs 1000rows <= 1.5x) |
| BenchmarkWorkbenchTreeSelect/click/1000rows | 2.07 ms (not judged: CPU differs from the reference machine) | 263 KiB | 1104 |  | +14.6% ns/op, allocs +127 | — not judged |
| BenchmarkWorkbenchTreeSelect/click/20000rows | 1.43 ms (not judged: CPU differs from the reference machine) | 311 KiB | 958 |  | -21.6% ns/op, allocs -12 | ✅ within (scale 0.69x vs 1000rows <= 1.5x) |
| BenchmarkWorkbenchTreeScroll/wheel/1000rows | 395 µs (not judged: CPU differs from the reference machine) | 56.1 KiB | 169 |  | -2.5% ns/op, allocs +2 | ✅ within |
| BenchmarkWorkbenchTreeScroll/wheel/20000rows | 402 µs (not judged: CPU differs from the reference machine) | 81.1 KiB | 268 |  | -15.9% ns/op, allocs -19 | ⚠️ over: B/op 81.1 KiB > 64 KiB (+27%) (scale 1.02x vs 1000rows <= 1.5x) |
| BenchmarkWorkbenchSearch/warm/1000files | 10.6 ms (not judged: CPU differs from the reference machine) | 160 KiB | 530 |  | -14.1% ns/op, allocs +7 | — not judged |
| BenchmarkWorkbenchSearch/cold/1000files | 16.5 ms (not judged: CPU differs from the reference machine) | 167 KiB | 564 |  | -24.7% ns/op, allocs +29 | — not judged |
| BenchmarkWorkbenchSearch/warm/20000files | 53.8 ms (not judged: CPU differs from the reference machine) | 223 KiB | 806 |  | -16.2% ns/op, allocs -1 | ⚠️ over: scale 5.09x vs 1000files > 4x |
| BenchmarkWorkbenchSearch/cold/20000files | 172 ms (not judged: CPU differs from the reference machine) | 223 KiB | 803 |  | -30.8% ns/op, allocs = | ✅ within (scale 10.42x vs 1000files <= 25x) |
| BenchmarkWorkbenchOutputAppend/line/0lines | 266 µs (not judged: CPU differs from the reference machine) | 53.4 KiB | 183 | MB/s: 0.275 | -17.0% ns/op, allocs +3 | ✅ within |
| BenchmarkWorkbenchOutputAppend/line/4000lines | 319 µs (not judged: CPU differs from the reference machine) | 57.6 KiB | 223.5 | MB/s: 0.23 | -16.8% ns/op, allocs +9 | ✅ within (scale 1.20x vs 0lines <= 1.5x) |
| BenchmarkWorkbenchOutputAppend/64KiB/0lines | 2.07 ms (not judged: CPU differs from the reference machine) | 1.08 MiB | 2988 | MB/s: 31.67 | -9.3% ns/op, allocs +19 | — not judged |
| BenchmarkWorkbenchOutputAppend/64KiB/4000lines | 2.3 ms (not judged: CPU differs from the reference machine) | 1.1 MiB | 2979 | MB/s: 28.56 | -11.5% ns/op, allocs +24 | ✅ within (scale 1.11x vs 0lines <= 1.5x) |
| BenchmarkWorkbenchOutputScroll/wheel/4000lines | 339 µs (not judged: CPU differs from the reference machine) | 55.9 KiB | 193 |  | -6.9% ns/op, allocs +3 | ✅ within |
| BenchmarkWorkbenchAgentStream/delta/10turns | 418 µs (not judged: CPU differs from the reference machine) | 65.8 KiB | 265 |  | -13.3% ns/op, allocs +4 | ✅ within |
| BenchmarkWorkbenchAgentStream/delta/400turns | 511 µs (not judged: CPU differs from the reference machine) | 100 KiB | 530 |  | -3.2% ns/op, allocs +5 | ✅ within (scale 1.22x vs 10turns <= 1.5x) |
| BenchmarkWorkbenchType/plain/100KiB | 839 µs (not judged: CPU differs from the reference machine) | 62.2 KiB | 302.5 |  | -4.7% ns/op, allocs = | ✅ within |
| BenchmarkWorkbenchType/plain/10MiB | 835 µs (not judged: CPU differs from the reference machine) | 88.5 KiB | 312.5 |  | -1.9% ns/op, allocs +1 | ✅ within (scale 1.00x vs 100KiB <= 2x) |
| BenchmarkWorkbenchType/breakpoint/100KiB | 766 µs (not judged: CPU differs from the reference machine) | 59.2 KiB | 288 |  | -10.7% ns/op, allocs -16 | ✅ within |
| BenchmarkWorkbenchType/breakpoint/10MiB | 794 µs (not judged: CPU differs from the reference machine) | 90.8 KiB | 301.5 |  | -8.5% ns/op, allocs -20 | ✅ within (scale 1.04x vs 100KiB <= 2x) |
| BenchmarkWorkbenchType/breakpointBelow/100KiB | 720 µs (not judged: CPU differs from the reference machine) | 54 KiB | 267.5 |  | -0.9% ns/op, allocs -3 | ✅ within |
| BenchmarkWorkbenchType/breakpointBelow/10MiB | 674 µs (not judged: CPU differs from the reference machine) | 76.9 KiB | 273 |  | +3.0% ns/op, allocs +23 | ✅ within (scale 0.94x vs 100KiB <= 2x) |
| BenchmarkWorkbenchType/breakpointEnd/100KiB | 732 µs (not judged: CPU differs from the reference machine) | 52.4 KiB | 258 |  | +7.9% ns/op, allocs -5 | ✅ within |
| BenchmarkWorkbenchType/breakpointEnd/10MiB | 691 µs (not judged: CPU differs from the reference machine) | 79.9 KiB | 277 |  | -30.3% ns/op, allocs -11 | ✅ within (scale 0.94x vs 100KiB <= 2x) |

This report never fails the build; overruns are findings to fix or to justify in the PR.

