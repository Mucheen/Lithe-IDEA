36 of 36 benchmarks have a base result
REGRESSION BenchmarkWorkbenchOpenProject/tree/1000files: 2256 allocs/op, was 2017
REGRESSION BenchmarkWorkbenchSearch/cold/20000files: 651 allocs/op, was 650
REGRESSION BenchmarkWorkbenchOutputAppend/line/4000lines: 138 allocs/op, was 137
REGRESSION BenchmarkWorkbenchOutputAppend/64KiB/0lines: 2921 allocs/op, was 2919
REGRESSION BenchmarkWorkbenchType/breakpointBelow/100KiB: 206 allocs/op, was 200
REGRESSION BenchmarkWorkbenchType/breakpointBelow/10MiB: 181 allocs/op, was 178
REGRESSION BenchmarkWorkbenchType/breakpointEnd/100KiB: 207 allocs/op, was 199
REGRESSION BenchmarkWorkbenchTypeLayers/window/100KiB: 59 allocs/op, was 31
REGRESSION BenchmarkWorkbenchTypeLayers/workbench/100KiB: 178 allocs/op, was 174
REGRESSION BenchmarkWorkbenchTypeLayers/workbench/10MiB: 155 allocs/op, was 149
REGRESSION BenchmarkWorkbenchTypeLayers/console/100KiB: 293 allocs/op, was 279
REGRESSION BenchmarkWorkbenchTypeLayers/console/10MiB: 258 allocs/op, was 252
REGRESSION BenchmarkWorkbenchTypeLayers/output/100KiB: 317 allocs/op, was 312
REGRESSION BenchmarkWorkbenchTypeLayers/output/10MiB: 301 allocs/op, was 296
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
| BenchmarkWorkbenchStartup/welcome | 5.22 ms (not judged: CPU differs from the reference machine) | 2.26 MiB | 1325 |  | -6.1% ns/op, allocs -1 | — not judged |
| BenchmarkWorkbenchOpenProject/tree/1000files | 16.3 ms (not judged: CPU differs from the reference machine) | 4.75 MiB | 1921 |  | -19.3% ns/op, allocs +35 | — not judged |
| BenchmarkWorkbenchOpenProject/tree/20000files | 16.7 ms (not judged: CPU differs from the reference machine) | 4.75 MiB | 1665 |  | -17.5% ns/op, allocs -286 | ✅ within (scale 1.03x vs 1000files <= 1.5x) |
| BenchmarkWorkbenchTreeExpand/folder100/1000rows | 2.42 ms (not judged: CPU differs from the reference machine) | 146 KiB | 698 |  | -1.8% ns/op, allocs = | — not judged |
| BenchmarkWorkbenchTreeExpand/folder100/20000rows | 2.56 ms (not judged: CPU differs from the reference machine) | 303 KiB | 1362 |  | -0.1% ns/op, allocs -13 | ✅ within (scale 1.06x vs 1000rows <= 1.5x) |
| BenchmarkWorkbenchTreeSelect/click/1000rows | 2.93 ms (not judged: CPU differs from the reference machine) | 155 KiB | 776 |  | +0.5% ns/op, allocs -25 | — not judged |
| BenchmarkWorkbenchTreeSelect/click/20000rows | 3.15 ms (not judged: CPU differs from the reference machine) | 360 KiB | 1604 |  | -15.3% ns/op, allocs -200 | ✅ within (scale 1.08x vs 1000rows <= 1.5x) |
| BenchmarkWorkbenchTreeScroll/wheel/1000rows | 499 µs (not judged: CPU differs from the reference machine) | 13.9 KiB | 91 |  | -3.4% ns/op, allocs -3 | ✅ within |
| BenchmarkWorkbenchTreeScroll/wheel/20000rows | 507 µs (not judged: CPU differs from the reference machine) | 42.7 KiB | 211 |  | -3.4% ns/op, allocs -10 | ✅ within (scale 1.02x vs 1000rows <= 1.5x) |
| BenchmarkWorkbenchSearch/warm/1000files | 13.3 ms (not judged: CPU differs from the reference machine) | 34.7 KiB | 315 |  | -3.2% ns/op, allocs -6 | — not judged |
| BenchmarkWorkbenchSearch/cold/1000files | 23.8 ms (not judged: CPU differs from the reference machine) | 35.9 KiB | 333 |  | -2.2% ns/op, allocs -7 | — not judged |
| BenchmarkWorkbenchSearch/warm/20000files | 73.4 ms (not judged: CPU differs from the reference machine) | 105 KiB | 621 |  | -6.5% ns/op, allocs -2 | ⚠️ over: scale 5.50x vs 1000files > 4x |
| BenchmarkWorkbenchSearch/cold/20000files | 297 ms (not judged: CPU differs from the reference machine) | 106 KiB | 647 |  | -0.1% ns/op, allocs +22 | ✅ within (scale 12.46x vs 1000files <= 25x) |
| BenchmarkWorkbenchOutputAppend/line/0lines | 403 µs (not judged: CPU differs from the reference machine) | 8.92 KiB | 110.5 | MB/s: 0.18 | +1.1% ns/op, allocs +1 | ✅ within |
| BenchmarkWorkbenchOutputAppend/line/4000lines | 427 µs (not judged: CPU differs from the reference machine) | 10.3 KiB | 136.5 | MB/s: 0.17 | -0.5% ns/op, allocs +1 | ✅ within (scale 1.06x vs 0lines <= 1.5x) |
| BenchmarkWorkbenchOutputAppend/64KiB/0lines | 3.31 ms (not judged: CPU differs from the reference machine) | 1.04 MiB | 2919 | MB/s: 19.8 | -2.2% ns/op, allocs +2 | — not judged |
| BenchmarkWorkbenchOutputAppend/64KiB/4000lines | 3.34 ms (not judged: CPU differs from the reference machine) | 1.04 MiB | 2901 | MB/s: 19.66 | -0.7% ns/op, allocs -5 | ✅ within (scale 1.01x vs 0lines <= 1.5x) |
| BenchmarkWorkbenchOutputScroll/wheel/4000lines | 406 µs (not judged: CPU differs from the reference machine) | 7.24 KiB | 104 |  | -2.1% ns/op, allocs -1 | ✅ within |
| BenchmarkWorkbenchType/plain/100KiB | 1.25 ms (not judged: CPU differs from the reference machine) | 22.2 KiB | 155 |  | -0.5% ns/op, allocs -3 | ✅ within |
| BenchmarkWorkbenchType/plain/10MiB | 1.25 ms (not judged: CPU differs from the reference machine) | 70.1 KiB | 143 |  | -0.1% ns/op, allocs -3 | ✅ within (scale 1.00x vs 100KiB <= 2x) |
| BenchmarkWorkbenchType/breakpoint/100KiB | 1.26 ms (not judged: CPU differs from the reference machine) | 24.1 KiB | 160 |  | -1.2% ns/op, allocs -3 | ✅ within |
| BenchmarkWorkbenchType/breakpoint/10MiB | 1.25 ms (not judged: CPU differs from the reference machine) | 70.8 KiB | 143 |  | -0.7% ns/op, allocs -3 | ✅ within (scale 0.99x vs 100KiB <= 2x) |
| BenchmarkWorkbenchType/breakpointBelow/100KiB | 1.35 ms (not judged: CPU differs from the reference machine) | 24.5 KiB | 200 |  | +2.4% ns/op, allocs +7 | ✅ within |
| BenchmarkWorkbenchType/breakpointBelow/10MiB | 1.3 ms (not judged: CPU differs from the reference machine) | 79.5 KiB | 176 |  | +0.6% ns/op, allocs +3 | ✅ within (scale 0.97x vs 100KiB <= 2x) |
| BenchmarkWorkbenchType/breakpointEnd/100KiB | 1.29 ms (not judged: CPU differs from the reference machine) | 25.8 KiB | 185.5 |  | +0.4% ns/op, allocs -2 | ✅ within |
| BenchmarkWorkbenchType/breakpointEnd/10MiB | 1.3 ms (not judged: CPU differs from the reference machine) | 78.2 KiB | 174.5 |  | +1.3% ns/op, allocs -2 | ✅ within (scale 1.01x vs 100KiB <= 2x) |
| BenchmarkWorkbenchTypeLayers/window/100KiB | 102 µs (not judged: CPU differs from the reference machine) | 4.01 KiB | 30.5 | dispatch-ns/op: 6651, hits/frame: 1, late-ns/op: 46.52, late-paints/op: 0, p95-ns: 108700, paint-ns/op: 72550, paints/op: 1, publish-ns/op: 22500, rects/frame: 5, texts/frame: 72 | +0.4% ns/op, allocs = | ✅ within |
| BenchmarkWorkbenchTypeLayers/window/10MiB | 84.1 µs (not judged: CPU differs from the reference machine) | 3.91 KiB | 23.5 | dispatch-ns/op: 9571, hits/frame: 1, late-ns/op: 44.64, late-paints/op: 0, p95-ns: 97540, paint-ns/op: 51350, paints/op: 1, publish-ns/op: 23000, rects/frame: 5, texts/frame: 72 | -0.2% ns/op, allocs = | ✅ within (scale 0.82x vs 100KiB <= 2x) |
| BenchmarkWorkbenchTypeLayers/workbench/100KiB | 1.26 ms (not judged: CPU differs from the reference machine) | 16.6 KiB | 158.5 | dispatch-ns/op: 12370, hits/frame: 55, late-ns/op: 347800, late-paints/op: 0.8348, p95-ns: 974800, paint-ns/op: 690700, paints/op: 1.015, publish-ns/op: 211600, rects/frame: 40, texts/frame: 80 | -4.3% ns/op, allocs -10 | ✅ within |
| BenchmarkWorkbenchTypeLayers/workbench/10MiB | 1.23 ms (not judged: CPU differs from the reference machine) | 63.3 KiB | 143 | dispatch-ns/op: 14990, hits/frame: 55, late-ns/op: 331400, late-paints/op: 0.8143, p95-ns: 916500, paint-ns/op: 676200, paints/op: 1.007, publish-ns/op: 206800, rects/frame: 40, texts/frame: 80 | -2.1% ns/op, allocs -2 | ✅ within (scale 0.98x vs 100KiB <= 2x) |
| BenchmarkWorkbenchTypeLayers/console/100KiB | 1.27 ms (not judged: CPU differs from the reference machine) | 20.2 KiB | 263.5 | dispatch-ns/op: 12090, hits/frame: 68, late-ns/op: 419300, late-paints/op: 0.8092, p95-ns: 890500, paint-ns/op: 582900, paints/op: 1.005, publish-ns/op: 249800, rects/frame: 38, texts/frame: 72 | -3.3% ns/op, allocs -11 | ✅ within |
| BenchmarkWorkbenchTypeLayers/console/10MiB | 1.25 ms (not judged: CPU differs from the reference machine) | 18.3 KiB | 247.5 | dispatch-ns/op: 12860, hits/frame: 68, late-ns/op: 436700, late-paints/op: 0.8593, p95-ns: 833500, paint-ns/op: 557100, paints/op: 1.005, publish-ns/op: 246800, rects/frame: 38, texts/frame: 72 | -1.4% ns/op, allocs -2 | ✅ within (scale 0.98x vs 100KiB <= 2x) |
| BenchmarkWorkbenchTypeLayers/output/100KiB | 1.32 ms (not judged: CPU differs from the reference machine) | 25 KiB | 303.5 | dispatch-ns/op: 11380, hits/frame: 68, late-ns/op: 442200, late-paints/op: 0.8536, p95-ns: 855600, paint-ns/op: 576800, paints/op: 1.008, publish-ns/op: 247300, rects/frame: 38, texts/frame: 72 | -0.5% ns/op, allocs -2 | ✅ within |
| BenchmarkWorkbenchTypeLayers/output/10MiB | 1.29 ms (not judged: CPU differs from the reference machine) | 22.1 KiB | 280.5 | dispatch-ns/op: 12320, hits/frame: 68, late-ns/op: 439300, late-paints/op: 0.8579, p95-ns: 833400, paint-ns/op: 556000, paints/op: 1.005, publish-ns/op: 245800, rects/frame: 38, texts/frame: 72 | +0.1% ns/op, allocs +2 | ✅ within (scale 0.98x vs 100KiB <= 2x) |
| BenchmarkWorkbenchAgentStream/delta/10turns | 672 µs (not judged: CPU differs from the reference machine) | 42.7 KiB | 231 |  | -1.4% ns/op, allocs +1 | ✅ within |
| BenchmarkWorkbenchAgentStream/delta/400turns | 780 µs (not judged: CPU differs from the reference machine) | 103 KiB | 463 |  | -1.2% ns/op, allocs = | ✅ within (scale 1.16x vs 10turns <= 1.5x) |

This report never fails the build; overruns are findings to fix or to justify in the PR.

