36 of 36 benchmarks have a base result
REGRESSION BenchmarkWorkbenchOpenProject/tree/1000files: 2165 allocs/op, was 2089
REGRESSION BenchmarkWorkbenchOpenProject/tree/20000files: 2069 allocs/op, was 1876
REGRESSION BenchmarkWorkbenchTreeExpand/folder100/20000rows: 1027 allocs/op, was 1026
REGRESSION BenchmarkWorkbenchTreeSelect/click/1000rows: 734 allocs/op, was 726
REGRESSION BenchmarkWorkbenchTreeScroll/wheel/20000rows: 314576 ns/op, 16% above the median 270340 of the last 1 runs
REGRESSION BenchmarkWorkbenchTreeScroll/wheel/20000rows: 182 allocs/op, was 167
REGRESSION BenchmarkWorkbenchSearch/warm/1000files: 323 allocs/op, was 320
REGRESSION BenchmarkWorkbenchSearch/cold/20000files: 210497968 ns/op, 22% above the median 173225532 of the last 1 runs
REGRESSION BenchmarkWorkbenchSearch/cold/20000files: 647 allocs/op, was 627
REGRESSION BenchmarkWorkbenchOutputAppend/line/0lines: 243903 ns/op, 16% above the median 211112 of the last 1 runs
REGRESSION BenchmarkWorkbenchOutputAppend/line/0lines: 109 allocs/op, was 108
REGRESSION BenchmarkWorkbenchOutputAppend/line/4000lines: 263244 ns/op, 17% above the median 225368 of the last 1 runs
REGRESSION BenchmarkWorkbenchType/breakpoint/100KiB: 161 allocs/op, was 157
REGRESSION BenchmarkWorkbenchType/breakpointBelow/100KiB: 191 allocs/op, was 190
REGRESSION BenchmarkWorkbenchType/breakpointBelow/10MiB: 176 allocs/op, was 175
REGRESSION BenchmarkWorkbenchTypeLayers/window/100KiB: 60 allocs/op, was 58
REGRESSION BenchmarkWorkbenchTypeLayers/workbench/100KiB: 160 allocs/op, was 156
REGRESSION BenchmarkWorkbenchTypeLayers/workbench/10MiB: 148 allocs/op, was 144
REGRESSION BenchmarkWorkbenchTypeLayers/output/10MiB: 286 allocs/op, was 285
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
| BenchmarkWorkbenchStartup/welcome | 4.44 ms (not judged: CPU differs from the reference machine) | 2.26 MiB | 1328 |  | -16.8% ns/op, allocs +2 | — not judged |
| BenchmarkWorkbenchOpenProject/tree/1000files | 11.1 ms (not judged: CPU differs from the reference machine) | 4.48 MiB | 1859 |  | -7.7% ns/op, allocs -128 | — not judged |
| BenchmarkWorkbenchOpenProject/tree/20000files | 11.1 ms (not judged: CPU differs from the reference machine) | 4.51 MiB | 1681 |  | -11.0% ns/op, allocs -93 | ✅ within (scale 1.00x vs 1000files <= 1.5x) |
| BenchmarkWorkbenchTreeExpand/folder100/1000rows | 1.27 ms (not judged: CPU differs from the reference machine) | 142 KiB | 678 |  | +2.0% ns/op, allocs +2 | — not judged |
| BenchmarkWorkbenchTreeExpand/folder100/20000rows | 1.3 ms (not judged: CPU differs from the reference machine) | 218 KiB | 1004 |  | -1.9% ns/op, allocs -6 | ✅ within (scale 1.02x vs 1000rows <= 1.5x) |
| BenchmarkWorkbenchTreeSelect/click/1000rows | 1.5 ms (not judged: CPU differs from the reference machine) | 118 KiB | 729.5 |  | -8.7% ns/op, allocs +13 | — not judged |
| BenchmarkWorkbenchTreeSelect/click/20000rows | 1.6 ms (not judged: CPU differs from the reference machine) | 210 KiB | 1101 |  | -16.8% ns/op, allocs -152 | ✅ within (scale 1.07x vs 1000rows <= 1.5x) |
| BenchmarkWorkbenchTreeScroll/wheel/1000rows | 258 µs (not judged: CPU differs from the reference machine) | 12.9 KiB | 87 |  | -2.4% ns/op, allocs = | ✅ within |
| BenchmarkWorkbenchTreeScroll/wheel/20000rows | 315 µs (not judged: CPU differs from the reference machine) | 33 KiB | 169 |  | +16.4% ns/op, allocs +18 | ✅ within (scale 1.22x vs 1000rows <= 1.5x) |
| BenchmarkWorkbenchSearch/warm/1000files | 10.3 ms (not judged: CPU differs from the reference machine) | 35 KiB | 318 |  | +6.5% ns/op, allocs = | — not judged |
| BenchmarkWorkbenchSearch/cold/1000files | 15.7 ms (not judged: CPU differs from the reference machine) | 36.4 KiB | 338 |  | -2.4% ns/op, allocs = | — not judged |
| BenchmarkWorkbenchSearch/warm/20000files | 54 ms (not judged: CPU differs from the reference machine) | 104 KiB | 608 |  | +1.7% ns/op, allocs -5 | ⚠️ over: scale 5.22x vs 1000files > 4x |
| BenchmarkWorkbenchSearch/cold/20000files | 210 ms (not judged: CPU differs from the reference machine) | 105 KiB | 625.5 |  | +21.5% ns/op, allocs +1 | ✅ within (scale 13.43x vs 1000files <= 25x) |
| BenchmarkWorkbenchOutputAppend/line/0lines | 244 µs (not judged: CPU differs from the reference machine) | 7.86 KiB | 109 | MB/s: 0.3 | +15.5% ns/op, allocs +1 | ✅ within |
| BenchmarkWorkbenchOutputAppend/line/4000lines | 263 µs (not judged: CPU differs from the reference machine) | 9.8 KiB | 135 | MB/s: 0.28 | +16.8% ns/op, allocs +1 | ✅ within (scale 1.08x vs 0lines <= 1.5x) |
| BenchmarkWorkbenchOutputAppend/64KiB/0lines | 1.73 ms (not judged: CPU differs from the reference machine) | 1.02 MiB | 2897 | MB/s: 37.8 | +0.6% ns/op, allocs +1 | — not judged |
| BenchmarkWorkbenchOutputAppend/64KiB/4000lines | 1.72 ms (not judged: CPU differs from the reference machine) | 1.04 MiB | 2883 | MB/s: 38.2 | -2.1% ns/op, allocs = | ✅ within (scale 0.99x vs 0lines <= 1.5x) |
| BenchmarkWorkbenchOutputScroll/wheel/4000lines | 223 µs (not judged: CPU differs from the reference machine) | 6.9 KiB | 102 |  | +4.1% ns/op, allocs = | ✅ within |
| BenchmarkWorkbenchType/plain/100KiB | 662 µs (not judged: CPU differs from the reference machine) | 15.9 KiB | 151 |  | -1.1% ns/op, allocs +5 | ✅ within |
| BenchmarkWorkbenchType/plain/10MiB | 652 µs (not judged: CPU differs from the reference machine) | 40.1 KiB | 136 |  | +0.2% ns/op, allocs -1 | ✅ within (scale 0.98x vs 100KiB <= 2x) |
| BenchmarkWorkbenchType/breakpoint/100KiB | 657 µs (not judged: CPU differs from the reference machine) | 18.1 KiB | 154 |  | +1.6% ns/op, allocs +2 | ✅ within |
| BenchmarkWorkbenchType/breakpoint/10MiB | 631 µs (not judged: CPU differs from the reference machine) | 40.3 KiB | 135 |  | -4.3% ns/op, allocs -10 | ✅ within (scale 0.96x vs 100KiB <= 2x) |
| BenchmarkWorkbenchType/breakpointBelow/100KiB | 723 µs (not judged: CPU differs from the reference machine) | 22 KiB | 184.5 |  | +5.8% ns/op, allocs -1 | ✅ within |
| BenchmarkWorkbenchType/breakpointBelow/10MiB | 703 µs (not judged: CPU differs from the reference machine) | 29.7 KiB | 169.5 |  | +5.4% ns/op, allocs -1 | ✅ within (scale 0.97x vs 100KiB <= 2x) |
| BenchmarkWorkbenchType/breakpointEnd/100KiB | 671 µs (not judged: CPU differs from the reference machine) | 21.6 KiB | 181.5 |  | -1.7% ns/op, allocs -4 | ✅ within |
| BenchmarkWorkbenchType/breakpointEnd/10MiB | 669 µs (not judged: CPU differs from the reference machine) | 45.3 KiB | 169 |  | +1.0% ns/op, allocs +2 | ✅ within (scale 1.00x vs 100KiB <= 2x) |
| BenchmarkWorkbenchTypeLayers/window/100KiB | 61.7 µs (not judged: CPU differs from the reference machine) | 6.35 KiB | 58 | dispatch-ns/op: 4770, hits/frame: 1, late-ns/op: 22.72, late-paints/op: 0, p95-ns: 71330, paint-ns/op: 43440, paints/op: 1, publish-ns/op: 12890, rects/frame: 5, texts/frame: 72 | +0.1% ns/op, allocs +6 | ✅ within |
| BenchmarkWorkbenchTypeLayers/window/10MiB | 43.3 µs (not judged: CPU differs from the reference machine) | 3.8 KiB | 23 | dispatch-ns/op: 5328, hits/frame: 1, late-ns/op: 26.46, late-paints/op: 0, p95-ns: 53560, paint-ns/op: 26120, paints/op: 1, publish-ns/op: 11840, rects/frame: 5, texts/frame: 72 | -5.9% ns/op, allocs = | ✅ within (scale 0.70x vs 100KiB <= 2x) |
| BenchmarkWorkbenchTypeLayers/workbench/100KiB | 650 µs (not judged: CPU differs from the reference machine) | 15.8 KiB | 152 | dispatch-ns/op: 6718, hits/frame: 55, late-ns/op: 172500, late-paints/op: 0.8223, p95-ns: 488100, paint-ns/op: 363000, paints/op: 1.011, publish-ns/op: 106900, rects/frame: 40, texts/frame: 80 | -2.4% ns/op, allocs -2 | ✅ within |
| BenchmarkWorkbenchTypeLayers/workbench/10MiB | 657 µs (not judged: CPU differs from the reference machine) | 22.8 KiB | 142 | dispatch-ns/op: 7689, hits/frame: 55, late-ns/op: 185600, late-paints/op: 0.8895, p95-ns: 484500, paint-ns/op: 354900, paints/op: 1.008, publish-ns/op: 106800, rects/frame: 40, texts/frame: 80 | +0.8% ns/op, allocs +3 | ✅ within (scale 1.01x vs 100KiB <= 2x) |
| BenchmarkWorkbenchTypeLayers/console/100KiB | 656 µs (not judged: CPU differs from the reference machine) | 19.1 KiB | 259 | dispatch-ns/op: 6517, hits/frame: 68, late-ns/op: 216600, late-paints/op: 0.8207, p95-ns: 450600, paint-ns/op: 304900, paints/op: 1.006, publish-ns/op: 127700, rects/frame: 38, texts/frame: 72 | -0.1% ns/op, allocs -3 | ✅ within |
| BenchmarkWorkbenchTypeLayers/console/10MiB | 644 µs (not judged: CPU differs from the reference machine) | 43.1 KiB | 249 | dispatch-ns/op: 7195, hits/frame: 68, late-ns/op: 214900, late-paints/op: 0.8221, p95-ns: 446100, paint-ns/op: 295000, paints/op: 1.003, publish-ns/op: 127800, rects/frame: 38, texts/frame: 72 | -0.3% ns/op, allocs +1 | ✅ within (scale 0.98x vs 100KiB <= 2x) |
| BenchmarkWorkbenchTypeLayers/output/100KiB | 679 µs (not judged: CPU differs from the reference machine) | 22.5 KiB | 291.5 | dispatch-ns/op: 6301, hits/frame: 68, late-ns/op: 220700, late-paints/op: 0.8273, p95-ns: 452500, paint-ns/op: 304700, paints/op: 1.006, publish-ns/op: 127700, rects/frame: 38, texts/frame: 72 | -0.1% ns/op, allocs +1 | ✅ within |
| BenchmarkWorkbenchTypeLayers/output/10MiB | 669 µs (not judged: CPU differs from the reference machine) | 34.7 KiB | 282 | dispatch-ns/op: 6980, hits/frame: 68, late-ns/op: 220600, late-paints/op: 0.8282, p95-ns: 436200, paint-ns/op: 292000, paints/op: 1.005, publish-ns/op: 126600, rects/frame: 38.5, texts/frame: 72 | -0.8% ns/op, allocs -2 | ✅ within (scale 0.98x vs 100KiB <= 2x) |
| BenchmarkWorkbenchAgentStream/delta/10turns | 352 µs (not judged: CPU differs from the reference machine) | 41.9 KiB | 231 |  | -2.4% ns/op, allocs = | ✅ within |
| BenchmarkWorkbenchAgentStream/delta/400turns | 403 µs (not judged: CPU differs from the reference machine) | 102 KiB | 464 |  | -0.2% ns/op, allocs = | ✅ within (scale 1.14x vs 10turns <= 1.5x) |

This report never fails the build; overruns are findings to fix or to justify in the PR.

