36 of 36 benchmarks have a base result
REGRESSION BenchmarkWorkbenchOpenProject/tree/1000files: 2315 allocs/op, was 2219
REGRESSION BenchmarkWorkbenchTreeExpand/folder100/1000rows: 721 allocs/op, was 702
REGRESSION BenchmarkWorkbenchTreeExpand/folder100/20000rows: 1793 allocs/op, was 1475
REGRESSION BenchmarkWorkbenchTreeSelect/click/1000rows: 812 allocs/op, was 787
REGRESSION BenchmarkWorkbenchTreeScroll/wheel/20000rows: 222 allocs/op, was 215
REGRESSION BenchmarkWorkbenchSearch/cold/1000files: 335 allocs/op, was 334
REGRESSION BenchmarkWorkbenchSearch/warm/20000files: 635 allocs/op, was 623
REGRESSION BenchmarkWorkbenchOutputScroll/wheel/4000lines: 106 allocs/op, was 105
REGRESSION BenchmarkWorkbenchTypeLayers/window/100KiB: 60 allocs/op, was 59
REGRESSION BenchmarkWorkbenchTypeLayers/console/10MiB: 265 allocs/op, was 256
# Workbench performance report

- Machine: darwin/arm64, Apple M5
- Reference machine: m4-mbp (physical), Apple M4
- Time budgets: not judged: CPU differs from the reference machine
- Large size: 10MiB
- Samples: 6 per benchmark
- Base machine: darwin/arm64, Apple M5

Summary: 36 results, 28 within budget, 1 over budget, 0 without budget, 7 not judged

| Benchmark | ns/op | B/op | allocs/op | extra metrics | vs base | Budget |
| --- | ---: | ---: | ---: | --- | --- | --- |
| BenchmarkWorkbenchStartup/welcome | 5.36 ms (not judged: CPU differs from the reference machine) | 2.26 MiB | 1326 |  | +5.4% ns/op, allocs -1 | — not judged |
| BenchmarkWorkbenchOpenProject/tree/1000files | 18 ms (not judged: CPU differs from the reference machine) | 4.8 MiB | 2009 |  | -6.1% ns/op, allocs +118 | — not judged |
| BenchmarkWorkbenchOpenProject/tree/20000files | 18.5 ms (not judged: CPU differs from the reference machine) | 4.74 MiB | 1737 |  | +1.4% ns/op, allocs -153 | ✅ within (scale 1.03x vs 1000files <= 1.5x) |
| BenchmarkWorkbenchTreeExpand/folder100/1000rows | 2.47 ms (not judged: CPU differs from the reference machine) | 147 KiB | 701 |  | +2.9% ns/op, allocs +2 | — not judged |
| BenchmarkWorkbenchTreeExpand/folder100/20000rows | 2.56 ms (not judged: CPU differs from the reference machine) | 305 KiB | 1370 |  | -1.8% ns/op, allocs -26 | ✅ within (scale 1.04x vs 1000rows <= 1.5x) |
| BenchmarkWorkbenchTreeSelect/click/1000rows | 2.81 ms (not judged: CPU differs from the reference machine) | 154 KiB | 767.5 |  | +1.2% ns/op, allocs +8 | — not judged |
| BenchmarkWorkbenchTreeSelect/click/20000rows | 3.33 ms (not judged: CPU differs from the reference machine) | 395 KiB | 1716 |  | +8.7% ns/op, allocs +200 | ✅ within (scale 1.19x vs 1000rows <= 1.5x) |
| BenchmarkWorkbenchTreeScroll/wheel/1000rows | 502 µs (not judged: CPU differs from the reference machine) | 13.9 KiB | 90.5 |  | -0.2% ns/op, allocs -1 | ✅ within |
| BenchmarkWorkbenchTreeScroll/wheel/20000rows | 506 µs (not judged: CPU differs from the reference machine) | 42.5 KiB | 210 |  | -0.9% ns/op, allocs -2 | ✅ within (scale 1.01x vs 1000rows <= 1.5x) |
| BenchmarkWorkbenchSearch/warm/1000files | 13.5 ms (not judged: CPU differs from the reference machine) | 34.7 KiB | 315 |  | -1.8% ns/op, allocs -1 | — not judged |
| BenchmarkWorkbenchSearch/cold/1000files | 23.9 ms (not judged: CPU differs from the reference machine) | 36 KiB | 333.5 |  | -5.8% ns/op, allocs -1 | — not judged |
| BenchmarkWorkbenchSearch/warm/20000files | 73.4 ms (not judged: CPU differs from the reference machine) | 105 KiB | 623.5 |  | -3.2% ns/op, allocs +8 | ⚠️ over: scale 5.43x vs 1000files > 4x |
| BenchmarkWorkbenchSearch/cold/20000files | 296 ms (not judged: CPU differs from the reference machine) | 105 KiB | 627 |  | -1.2% ns/op, allocs +23 | ✅ within (scale 12.34x vs 1000files <= 25x) |
| BenchmarkWorkbenchOutputAppend/line/0lines | 400 µs (not judged: CPU differs from the reference machine) | 8.87 KiB | 110 | MB/s: 0.185 | -0.3% ns/op, allocs = | ✅ within |
| BenchmarkWorkbenchOutputAppend/line/4000lines | 427 µs (not judged: CPU differs from the reference machine) | 10.3 KiB | 136 | MB/s: 0.17 | -0.3% ns/op, allocs -1 | ✅ within (scale 1.07x vs 0lines <= 1.5x) |
| BenchmarkWorkbenchOutputAppend/64KiB/0lines | 3.32 ms (not judged: CPU differs from the reference machine) | 1.04 MiB | 2917 | MB/s: 19.75 | -2.9% ns/op, allocs -4 | — not judged |
| BenchmarkWorkbenchOutputAppend/64KiB/4000lines | 3.36 ms (not judged: CPU differs from the reference machine) | 1.04 MiB | 2907 | MB/s: 19.55 | +0.2% ns/op, allocs +3 | ✅ within (scale 1.01x vs 0lines <= 1.5x) |
| BenchmarkWorkbenchOutputScroll/wheel/4000lines | 408 µs (not judged: CPU differs from the reference machine) | 7.27 KiB | 104.5 |  | -0.4% ns/op, allocs = | ✅ within |
| BenchmarkWorkbenchType/plain/100KiB | 1.26 ms (not judged: CPU differs from the reference machine) | 22.6 KiB | 155 |  | -0.5% ns/op, allocs -3 | ✅ within |
| BenchmarkWorkbenchType/plain/10MiB | 1.25 ms (not judged: CPU differs from the reference machine) | 72.2 KiB | 144.5 |  | -1.0% ns/op, allocs -3 | ✅ within (scale 1.00x vs 100KiB <= 2x) |
| BenchmarkWorkbenchType/breakpoint/100KiB | 1.25 ms (not judged: CPU differs from the reference machine) | 20 KiB | 156 |  | -3.0% ns/op, allocs -7 | ✅ within |
| BenchmarkWorkbenchType/breakpoint/10MiB | 1.26 ms (not judged: CPU differs from the reference machine) | 71.4 KiB | 149 |  | -2.5% ns/op, allocs = | ✅ within (scale 1.00x vs 100KiB <= 2x) |
| BenchmarkWorkbenchType/breakpointBelow/100KiB | 1.3 ms (not judged: CPU differs from the reference machine) | 25.5 KiB | 189.5 |  | -1.8% ns/op, allocs -9 | ✅ within |
| BenchmarkWorkbenchType/breakpointBelow/10MiB | 1.3 ms (not judged: CPU differs from the reference machine) | 76 KiB | 175.5 |  | +0.2% ns/op, allocs +1 | ✅ within (scale 1.00x vs 100KiB <= 2x) |
| BenchmarkWorkbenchType/breakpointEnd/100KiB | 1.32 ms (not judged: CPU differs from the reference machine) | 24.6 KiB | 190.5 |  | -1.2% ns/op, allocs -4 | ✅ within |
| BenchmarkWorkbenchType/breakpointEnd/10MiB | 1.3 ms (not judged: CPU differs from the reference machine) | 77 KiB | 177 |  | -8.9% ns/op, allocs = | ✅ within (scale 0.99x vs 100KiB <= 2x) |
| BenchmarkWorkbenchTypeLayers/window/100KiB | 104 µs (not judged: CPU differs from the reference machine) | 5.31 KiB | 45 | dispatch-ns/op: 8100, hits/frame: 1, late-ns/op: 39.02, late-paints/op: 0, p95-ns: 117600, paint-ns/op: 72180, paints/op: 1, publish-ns/op: 23180, rects/frame: 5, texts/frame: 72 | +0.8% ns/op, allocs +15 | ✅ within |
| BenchmarkWorkbenchTypeLayers/window/10MiB | 80 µs (not judged: CPU differs from the reference machine) | 3.9 KiB | 23 | dispatch-ns/op: 9277, hits/frame: 1, late-ns/op: 40.38, late-paints/op: 0, p95-ns: 92750, paint-ns/op: 48620, paints/op: 1, publish-ns/op: 21970, rects/frame: 5, texts/frame: 72 | -4.5% ns/op, allocs = | ✅ within (scale 0.77x vs 100KiB <= 2x) |
| BenchmarkWorkbenchTypeLayers/workbench/100KiB | 1.29 ms (not judged: CPU differs from the reference machine) | 17.4 KiB | 164 | dispatch-ns/op: 12960, hits/frame: 55, late-ns/op: 363400, late-paints/op: 0.8705, p95-ns: 986800, paint-ns/op: 698700, paints/op: 1.022, publish-ns/op: 213200, rects/frame: 40, texts/frame: 80 | +0.2% ns/op, allocs +1 | ✅ within |
| BenchmarkWorkbenchTypeLayers/workbench/10MiB | 1.25 ms (not judged: CPU differs from the reference machine) | 38.9 KiB | 144 | dispatch-ns/op: 15250, hits/frame: 55, late-ns/op: 348600, late-paints/op: 0.8296, p95-ns: 947400, paint-ns/op: 682700, paints/op: 1.01, publish-ns/op: 210100, rects/frame: 40.5, texts/frame: 80 | -0.8% ns/op, allocs -2 | ✅ within (scale 0.97x vs 100KiB <= 2x) |
| BenchmarkWorkbenchTypeLayers/console/100KiB | 1.29 ms (not judged: CPU differs from the reference machine) | 20.7 KiB | 270.5 | dispatch-ns/op: 12490, hits/frame: 68, late-ns/op: 438700, late-paints/op: 0.8432, p95-ns: 881900, paint-ns/op: 584900, paints/op: 1.007, publish-ns/op: 250500, rects/frame: 39, texts/frame: 72 | -4.8% ns/op, allocs -6 | ✅ within |
| BenchmarkWorkbenchTypeLayers/console/10MiB | 1.24 ms (not judged: CPU differs from the reference machine) | 18.5 KiB | 249.5 | dispatch-ns/op: 13220, hits/frame: 68, late-ns/op: 423000, late-paints/op: 0.8242, p95-ns: 844600, paint-ns/op: 562800, paints/op: 1.006, publish-ns/op: 247300, rects/frame: 38, texts/frame: 72 | -5.5% ns/op, allocs -1 | ✅ within (scale 0.97x vs 100KiB <= 2x) |
| BenchmarkWorkbenchTypeLayers/output/100KiB | 1.33 ms (not judged: CPU differs from the reference machine) | 24.7 KiB | 305 | dispatch-ns/op: 11650, hits/frame: 68, late-ns/op: 447100, late-paints/op: 0.8622, p95-ns: 860200, paint-ns/op: 579400, paints/op: 1.006, publish-ns/op: 247600, rects/frame: 38, texts/frame: 72 | -3.9% ns/op, allocs -1 | ✅ within |
| BenchmarkWorkbenchTypeLayers/output/10MiB | 1.31 ms (not judged: CPU differs from the reference machine) | 22.2 KiB | 279.5 | dispatch-ns/op: 13600, hits/frame: 68, late-ns/op: 437700, late-paints/op: 0.8493, p95-ns: 850800, paint-ns/op: 561100, paints/op: 1.005, publish-ns/op: 247800, rects/frame: 38, texts/frame: 72 | -10.5% ns/op, allocs -7 | ✅ within (scale 0.98x vs 100KiB <= 2x) |
| BenchmarkWorkbenchAgentStream/delta/10turns | 695 µs (not judged: CPU differs from the reference machine) | 42.9 KiB | 230 |  | +1.5% ns/op, allocs -1 | ✅ within |
| BenchmarkWorkbenchAgentStream/delta/400turns | 789 µs (not judged: CPU differs from the reference machine) | 103 KiB | 463 |  | -0.7% ns/op, allocs = | ✅ within (scale 1.13x vs 10turns <= 1.5x) |

This report never fails the build; overruns are findings to fix or to justify in the PR.

