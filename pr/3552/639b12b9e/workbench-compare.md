36 of 36 benchmarks have a base result
REGRESSION BenchmarkWorkbenchOpenProject/tree/1000files: 2187 allocs/op, was 2089
REGRESSION BenchmarkWorkbenchOpenProject/tree/20000files: 1900 allocs/op, was 1876
REGRESSION BenchmarkWorkbenchTreeExpand/folder100/1000rows: 693 allocs/op, was 679
REGRESSION BenchmarkWorkbenchTreeSelect/click/1000rows: 733 allocs/op, was 726
REGRESSION BenchmarkWorkbenchSearch/warm/1000files: 323 allocs/op, was 320
REGRESSION BenchmarkWorkbenchSearch/cold/20000files: 629 allocs/op, was 627
REGRESSION BenchmarkWorkbenchOutputAppend/line/0lines: 109 allocs/op, was 108
REGRESSION BenchmarkWorkbenchType/plain/100KiB: 158 allocs/op, was 157
REGRESSION BenchmarkWorkbenchTypeLayers/window/100KiB: 59 allocs/op, was 58
REGRESSION BenchmarkWorkbenchTypeLayers/workbench/100KiB: 158 allocs/op, was 156
REGRESSION BenchmarkWorkbenchTypeLayers/workbench/10MiB: 145 allocs/op, was 144
REGRESSION BenchmarkWorkbenchTypeLayers/console/100KiB: 280 allocs/op, was 277
REGRESSION BenchmarkWorkbenchTypeLayers/console/10MiB: 258 allocs/op, was 256
REGRESSION BenchmarkWorkbenchTypeLayers/output/10MiB: 289 allocs/op, was 285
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
| BenchmarkWorkbenchStartup/welcome | 5.34 ms (not judged: CPU differs from the reference machine) | 2.26 MiB | 1329 |  | +0.0% ns/op, allocs +4 | — not judged |
| BenchmarkWorkbenchOpenProject/tree/1000files | 11.3 ms (not judged: CPU differs from the reference machine) | 4.58 MiB | 1900 |  | -6.2% ns/op, allocs -87 | — not judged |
| BenchmarkWorkbenchOpenProject/tree/20000files | 12.9 ms (not judged: CPU differs from the reference machine) | 4.5 MiB | 1816 |  | +3.8% ns/op, allocs +42 | ✅ within (scale 1.15x vs 1000files <= 1.5x) |
| BenchmarkWorkbenchTreeExpand/folder100/1000rows | 1.27 ms (not judged: CPU differs from the reference machine) | 142 KiB | 679 |  | +1.4% ns/op, allocs +3 | — not judged |
| BenchmarkWorkbenchTreeExpand/folder100/20000rows | 1.29 ms (not judged: CPU differs from the reference machine) | 216 KiB | 992.5 |  | -2.9% ns/op, allocs -17 | ✅ within (scale 1.02x vs 1000rows <= 1.5x) |
| BenchmarkWorkbenchTreeSelect/click/1000rows | 1.62 ms (not judged: CPU differs from the reference machine) | 121 KiB | 727 |  | -1.3% ns/op, allocs +10 | — not judged |
| BenchmarkWorkbenchTreeSelect/click/20000rows | 1.72 ms (not judged: CPU differs from the reference machine) | 215 KiB | 1122 |  | -10.7% ns/op, allocs -132 | ✅ within (scale 1.06x vs 1000rows <= 1.5x) |
| BenchmarkWorkbenchTreeScroll/wheel/1000rows | 254 µs (not judged: CPU differs from the reference machine) | 12.9 KiB | 87 |  | -4.1% ns/op, allocs = | ✅ within |
| BenchmarkWorkbenchTreeScroll/wheel/20000rows | 256 µs (not judged: CPU differs from the reference machine) | 28.3 KiB | 149 |  | -5.2% ns/op, allocs -3 | ✅ within (scale 1.01x vs 1000rows <= 1.5x) |
| BenchmarkWorkbenchSearch/warm/1000files | 9.59 ms (not judged: CPU differs from the reference machine) | 35.1 KiB | 318.5 |  | -1.2% ns/op, allocs +1 | — not judged |
| BenchmarkWorkbenchSearch/cold/1000files | 15 ms (not judged: CPU differs from the reference machine) | 36.5 KiB | 340.5 |  | -6.5% ns/op, allocs +3 | — not judged |
| BenchmarkWorkbenchSearch/warm/20000files | 52.8 ms (not judged: CPU differs from the reference machine) | 104 KiB | 613 |  | -0.6% ns/op, allocs = | ⚠️ over: scale 5.51x vs 1000files > 4x |
| BenchmarkWorkbenchSearch/cold/20000files | 166 ms (not judged: CPU differs from the reference machine) | 105 KiB | 625 |  | -4.0% ns/op, allocs = | ✅ within (scale 11.08x vs 1000files <= 25x) |
| BenchmarkWorkbenchOutputAppend/line/0lines | 211 µs (not judged: CPU differs from the reference machine) | 7.57 KiB | 108 | MB/s: 0.35 | -0.1% ns/op, allocs = | ✅ within |
| BenchmarkWorkbenchOutputAppend/line/4000lines | 228 µs (not judged: CPU differs from the reference machine) | 9.72 KiB | 134 | MB/s: 0.325 | +1.0% ns/op, allocs = | ✅ within (scale 1.08x vs 0lines <= 1.5x) |
| BenchmarkWorkbenchOutputAppend/64KiB/0lines | 1.72 ms (not judged: CPU differs from the reference machine) | 1.03 MiB | 2896 | MB/s: 38.03 | +0.0% ns/op, allocs = | — not judged |
| BenchmarkWorkbenchOutputAppend/64KiB/4000lines | 1.73 ms (not judged: CPU differs from the reference machine) | 1.04 MiB | 2883 | MB/s: 38.01 | -1.5% ns/op, allocs = | ✅ within (scale 1.00x vs 0lines <= 1.5x) |
| BenchmarkWorkbenchOutputScroll/wheel/4000lines | 209 µs (not judged: CPU differs from the reference machine) | 6.89 KiB | 102 |  | -2.4% ns/op, allocs = | ✅ within |
| BenchmarkWorkbenchType/plain/100KiB | 660 µs (not judged: CPU differs from the reference machine) | 14.6 KiB | 148 |  | -1.5% ns/op, allocs +2 | ✅ within |
| BenchmarkWorkbenchType/plain/10MiB | 640 µs (not judged: CPU differs from the reference machine) | 39.6 KiB | 136 |  | -1.6% ns/op, allocs -1 | ✅ within (scale 0.97x vs 100KiB <= 2x) |
| BenchmarkWorkbenchType/breakpoint/100KiB | 646 µs (not judged: CPU differs from the reference machine) | 18.2 KiB | 152.5 |  | -0.2% ns/op, allocs = | ✅ within |
| BenchmarkWorkbenchType/breakpoint/10MiB | 649 µs (not judged: CPU differs from the reference machine) | 39.8 KiB | 139 |  | -1.5% ns/op, allocs -6 | ✅ within (scale 1.01x vs 100KiB <= 2x) |
| BenchmarkWorkbenchType/breakpointBelow/100KiB | 671 µs (not judged: CPU differs from the reference machine) | 21.3 KiB | 181 |  | -1.9% ns/op, allocs -4 | ✅ within |
| BenchmarkWorkbenchType/breakpointBelow/10MiB | 665 µs (not judged: CPU differs from the reference machine) | 44.8 KiB | 168.5 |  | -0.2% ns/op, allocs -2 | ✅ within (scale 0.99x vs 100KiB <= 2x) |
| BenchmarkWorkbenchType/breakpointEnd/100KiB | 680 µs (not judged: CPU differs from the reference machine) | 22.3 KiB | 183.5 |  | -0.3% ns/op, allocs -2 | ✅ within |
| BenchmarkWorkbenchType/breakpointEnd/10MiB | 675 µs (not judged: CPU differs from the reference machine) | 44.4 KiB | 171 |  | +1.8% ns/op, allocs +4 | ✅ within (scale 0.99x vs 100KiB <= 2x) |
| BenchmarkWorkbenchTypeLayers/window/100KiB | 60.4 µs (not judged: CPU differs from the reference machine) | 6.39 KiB | 59 | dispatch-ns/op: 4765, hits/frame: 1, late-ns/op: 21.16, late-paints/op: 0, p95-ns: 69380, paint-ns/op: 42870, paints/op: 1, publish-ns/op: 12610, rects/frame: 5, texts/frame: 72 | -2.0% ns/op, allocs +7 | ✅ within |
| BenchmarkWorkbenchTypeLayers/window/10MiB | 42.9 µs (not judged: CPU differs from the reference machine) | 3.81 KiB | 23 | dispatch-ns/op: 5348, hits/frame: 1, late-ns/op: 27.52, late-paints/op: 0, p95-ns: 54080, paint-ns/op: 25890, paints/op: 1, publish-ns/op: 11610, rects/frame: 5, texts/frame: 72 | -6.7% ns/op, allocs = | ✅ within (scale 0.71x vs 100KiB <= 2x) |
| BenchmarkWorkbenchTypeLayers/workbench/100KiB | 634 µs (not judged: CPU differs from the reference machine) | 15.3 KiB | 147 | dispatch-ns/op: 7003, hits/frame: 55, late-ns/op: 158900, late-paints/op: 0.7617, p95-ns: 487900, paint-ns/op: 361800, paints/op: 1.012, publish-ns/op: 107000, rects/frame: 40, texts/frame: 80 | -4.8% ns/op, allocs -7 | ✅ within |
| BenchmarkWorkbenchTypeLayers/workbench/10MiB | 648 µs (not judged: CPU differs from the reference machine) | 36.5 KiB | 138 | dispatch-ns/op: 7943, hits/frame: 55, late-ns/op: 177100, late-paints/op: 0.845, p95-ns: 485300, paint-ns/op: 355500, paints/op: 1.007, publish-ns/op: 106400, rects/frame: 40, texts/frame: 80 | -0.5% ns/op, allocs -1 | ✅ within (scale 1.02x vs 100KiB <= 2x) |
| BenchmarkWorkbenchTypeLayers/console/100KiB | 679 µs (not judged: CPU differs from the reference machine) | 19.7 KiB | 270.5 | dispatch-ns/op: 6470, hits/frame: 68, late-ns/op: 238500, late-paints/op: 0.9033, p95-ns: 450800, paint-ns/op: 307100, paints/op: 1.005, publish-ns/op: 127200, rects/frame: 38, texts/frame: 72 | +3.4% ns/op, allocs +9 | ✅ within |
| BenchmarkWorkbenchTypeLayers/console/10MiB | 638 µs (not judged: CPU differs from the reference machine) | 19 KiB | 248 | dispatch-ns/op: 7001, hits/frame: 68, late-ns/op: 213200, late-paints/op: 0.8156, p95-ns: 439200, paint-ns/op: 292400, paints/op: 1.005, publish-ns/op: 126200, rects/frame: 38.5, texts/frame: 72 | -1.2% ns/op, allocs -1 | ✅ within (scale 0.94x vs 100KiB <= 2x) |
| BenchmarkWorkbenchTypeLayers/output/100KiB | 687 µs (not judged: CPU differs from the reference machine) | 23 KiB | 296 | dispatch-ns/op: 6310, hits/frame: 68, late-ns/op: 228800, late-paints/op: 0.8596, p95-ns: 447100, paint-ns/op: 304600, paints/op: 1.006, publish-ns/op: 126800, rects/frame: 38, texts/frame: 72 | +1.1% ns/op, allocs +5 | ✅ within |
| BenchmarkWorkbenchTypeLayers/output/10MiB | 668 µs (not judged: CPU differs from the reference machine) | 22.3 KiB | 280 | dispatch-ns/op: 6996, hits/frame: 68, late-ns/op: 215000, late-paints/op: 0.8056, p95-ns: 435600, paint-ns/op: 292300, paints/op: 1.006, publish-ns/op: 126100, rects/frame: 38, texts/frame: 72 | -0.9% ns/op, allocs -4 | ✅ within (scale 0.97x vs 100KiB <= 2x) |
| BenchmarkWorkbenchAgentStream/delta/10turns | 346 µs (not judged: CPU differs from the reference machine) | 41.9 KiB | 231 |  | -4.2% ns/op, allocs = | ✅ within |
| BenchmarkWorkbenchAgentStream/delta/400turns | 403 µs (not judged: CPU differs from the reference machine) | 102 KiB | 464 |  | -0.2% ns/op, allocs = | ✅ within (scale 1.17x vs 10turns <= 1.5x) |

This report never fails the build; overruns are findings to fix or to justify in the PR.

