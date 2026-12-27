36 of 36 benchmarks have a base result
REGRESSION BenchmarkWorkbenchOpenProject/tree/1000files: 2119 allocs/op, was 2089
REGRESSION BenchmarkWorkbenchOpenProject/tree/20000files: 1933 allocs/op, was 1876
REGRESSION BenchmarkWorkbenchTreeExpand/folder100/1000rows: 681 allocs/op, was 679
REGRESSION BenchmarkWorkbenchTreeSelect/click/1000rows: 731 allocs/op, was 726
REGRESSION BenchmarkWorkbenchTreeScroll/wheel/20000rows: 302 allocs/op, was 167
REGRESSION BenchmarkWorkbenchSearch/warm/1000files: 329 allocs/op, was 320
REGRESSION BenchmarkWorkbenchSearch/cold/1000files: 355 allocs/op, was 348
REGRESSION BenchmarkWorkbenchSearch/warm/20000files: 629 allocs/op, was 623
REGRESSION BenchmarkWorkbenchOutputAppend/64KiB/4000lines: 2893 allocs/op, was 2888
REGRESSION BenchmarkWorkbenchType/plain/100KiB: 160 allocs/op, was 157
REGRESSION BenchmarkWorkbenchType/plain/10MiB: 146 allocs/op, was 141
REGRESSION BenchmarkWorkbenchType/breakpoint/100KiB: 168 allocs/op, was 157
REGRESSION BenchmarkWorkbenchType/breakpointBelow/100KiB: 193 allocs/op, was 190
REGRESSION BenchmarkWorkbenchType/breakpointBelow/10MiB: 177 allocs/op, was 175
REGRESSION BenchmarkWorkbenchTypeLayers/window/100KiB: 60 allocs/op, was 58
REGRESSION BenchmarkWorkbenchTypeLayers/workbench/100KiB: 164 allocs/op, was 156
REGRESSION BenchmarkWorkbenchTypeLayers/workbench/10MiB: 146 allocs/op, was 144
REGRESSION BenchmarkWorkbenchTypeLayers/console/10MiB: 259 allocs/op, was 256
REGRESSION BenchmarkWorkbenchTypeLayers/output/100KiB: 306 allocs/op, was 302
REGRESSION BenchmarkWorkbenchTypeLayers/output/10MiB: 288 allocs/op, was 285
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
| BenchmarkWorkbenchStartup/welcome | 4.73 ms (not judged: CPU differs from the reference machine) | 2.26 MiB | 1324 |  | -11.4% ns/op, allocs -2 | — not judged |
| BenchmarkWorkbenchOpenProject/tree/1000files | 11.7 ms (not judged: CPU differs from the reference machine) | 4.56 MiB | 1928 |  | -2.9% ns/op, allocs -59 | — not judged |
| BenchmarkWorkbenchOpenProject/tree/20000files | 12.5 ms (not judged: CPU differs from the reference machine) | 4.58 MiB | 1828 |  | +0.2% ns/op, allocs +54 | ✅ within (scale 1.07x vs 1000files <= 1.5x) |
| BenchmarkWorkbenchTreeExpand/folder100/1000rows | 1.3 ms (not judged: CPU differs from the reference machine) | 142 KiB | 678 |  | +4.0% ns/op, allocs +2 | — not judged |
| BenchmarkWorkbenchTreeExpand/folder100/20000rows | 1.3 ms (not judged: CPU differs from the reference machine) | 218 KiB | 1000 |  | -1.8% ns/op, allocs -10 | ✅ within (scale 1.00x vs 1000rows <= 1.5x) |
| BenchmarkWorkbenchTreeSelect/click/1000rows | 1.62 ms (not judged: CPU differs from the reference machine) | 117 KiB | 711 |  | -1.5% ns/op, allocs -6 | — not judged |
| BenchmarkWorkbenchTreeSelect/click/20000rows | 1.64 ms (not judged: CPU differs from the reference machine) | 213 KiB | 1104 |  | -14.9% ns/op, allocs -150 | ✅ within (scale 1.01x vs 1000rows <= 1.5x) |
| BenchmarkWorkbenchTreeScroll/wheel/1000rows | 254 µs (not judged: CPU differs from the reference machine) | 13.1 KiB | 87 |  | -3.9% ns/op, allocs = | ✅ within |
| BenchmarkWorkbenchTreeScroll/wheel/20000rows | 277 µs (not judged: CPU differs from the reference machine) | 29 KiB | 153.5 |  | +2.4% ns/op, allocs +2 | ✅ within (scale 1.09x vs 1000rows <= 1.5x) |
| BenchmarkWorkbenchSearch/warm/1000files | 9.78 ms (not judged: CPU differs from the reference machine) | 35 KiB | 323.5 |  | +0.8% ns/op, allocs +6 | — not judged |
| BenchmarkWorkbenchSearch/cold/1000files | 16 ms (not judged: CPU differs from the reference machine) | 36.4 KiB | 345 |  | -0.6% ns/op, allocs +7 | — not judged |
| BenchmarkWorkbenchSearch/warm/20000files | 53 ms (not judged: CPU differs from the reference machine) | 104 KiB | 613.5 |  | -0.1% ns/op, allocs +1 | ⚠️ over: scale 5.42x vs 1000files > 4x |
| BenchmarkWorkbenchSearch/cold/20000files | 178 ms (not judged: CPU differs from the reference machine) | 105 KiB | 625 |  | +2.9% ns/op, allocs = | ✅ within (scale 11.16x vs 1000files <= 25x) |
| BenchmarkWorkbenchOutputAppend/line/0lines | 215 µs (not judged: CPU differs from the reference machine) | 7.6 KiB | 108 | MB/s: 0.345 | +1.8% ns/op, allocs = | ✅ within |
| BenchmarkWorkbenchOutputAppend/line/4000lines | 231 µs (not judged: CPU differs from the reference machine) | 9.79 KiB | 134.5 | MB/s: 0.32 | +2.4% ns/op, allocs +1 | ✅ within (scale 1.07x vs 0lines <= 1.5x) |
| BenchmarkWorkbenchOutputAppend/64KiB/0lines | 1.75 ms (not judged: CPU differs from the reference machine) | 1.02 MiB | 2896 | MB/s: 37.52 | +1.4% ns/op, allocs = | — not judged |
| BenchmarkWorkbenchOutputAppend/64KiB/4000lines | 1.86 ms (not judged: CPU differs from the reference machine) | 1.04 MiB | 2886 | MB/s: 35.27 | +6.1% ns/op, allocs +3 | ✅ within (scale 1.06x vs 0lines <= 1.5x) |
| BenchmarkWorkbenchOutputScroll/wheel/4000lines | 236 µs (not judged: CPU differs from the reference machine) | 6.94 KiB | 102.5 |  | +10.3% ns/op, allocs +1 | ✅ within |
| BenchmarkWorkbenchType/plain/100KiB | 681 µs (not judged: CPU differs from the reference machine) | 16.3 KiB | 150.5 |  | +1.7% ns/op, allocs +4 | ✅ within |
| BenchmarkWorkbenchType/plain/10MiB | 686 µs (not judged: CPU differs from the reference machine) | 43 KiB | 145 |  | +5.5% ns/op, allocs +8 | ✅ within (scale 1.01x vs 100KiB <= 2x) |
| BenchmarkWorkbenchType/breakpoint/100KiB | 706 µs (not judged: CPU differs from the reference machine) | 18.5 KiB | 161.5 |  | +9.1% ns/op, allocs +9 | ✅ within |
| BenchmarkWorkbenchType/breakpoint/10MiB | 673 µs (not judged: CPU differs from the reference machine) | 40.8 KiB | 139.5 |  | +2.2% ns/op, allocs -5 | ✅ within (scale 0.95x vs 100KiB <= 2x) |
| BenchmarkWorkbenchType/breakpointBelow/100KiB | 750 µs (not judged: CPU differs from the reference machine) | 20.9 KiB | 190 |  | +9.8% ns/op, allocs +5 | ✅ within |
| BenchmarkWorkbenchType/breakpointBelow/10MiB | 705 µs (not judged: CPU differs from the reference machine) | 46.3 KiB | 169.5 |  | +5.7% ns/op, allocs -1 | ✅ within (scale 0.94x vs 100KiB <= 2x) |
| BenchmarkWorkbenchType/breakpointEnd/100KiB | 702 µs (not judged: CPU differs from the reference machine) | 23.3 KiB | 186 |  | +2.9% ns/op, allocs +1 | ✅ within |
| BenchmarkWorkbenchType/breakpointEnd/10MiB | 714 µs (not judged: CPU differs from the reference machine) | 46.9 KiB | 171 |  | +7.6% ns/op, allocs +4 | ✅ within (scale 1.02x vs 100KiB <= 2x) |
| BenchmarkWorkbenchTypeLayers/window/100KiB | 61.6 µs (not judged: CPU differs from the reference machine) | 6.3 KiB | 56.5 | dispatch-ns/op: 5009, hits/frame: 1, late-ns/op: 22.11, late-paints/op: 0, p95-ns: 73850, paint-ns/op: 43600, paints/op: 1, publish-ns/op: 13340, rects/frame: 5, texts/frame: 72 | -0.1% ns/op, allocs +4 | ✅ within |
| BenchmarkWorkbenchTypeLayers/window/10MiB | 44.3 µs (not judged: CPU differs from the reference machine) | 3.81 KiB | 23 | dispatch-ns/op: 5261, hits/frame: 1, late-ns/op: 21.57, late-paints/op: 0, p95-ns: 54380, paint-ns/op: 26770, paints/op: 1, publish-ns/op: 12090, rects/frame: 5, texts/frame: 72 | -3.7% ns/op, allocs = | ✅ within (scale 0.72x vs 100KiB <= 2x) |
| BenchmarkWorkbenchTypeLayers/workbench/100KiB | 678 µs (not judged: CPU differs from the reference machine) | 16 KiB | 152 | dispatch-ns/op: 7685, hits/frame: 55, late-ns/op: 178500, late-paints/op: 0.8281, p95-ns: 528900, paint-ns/op: 372500, paints/op: 1.01, publish-ns/op: 109300, rects/frame: 40, texts/frame: 80 | +1.9% ns/op, allocs -2 | ✅ within |
| BenchmarkWorkbenchTypeLayers/workbench/10MiB | 685 µs (not judged: CPU differs from the reference machine) | 37.9 KiB | 141.5 | dispatch-ns/op: 8525, hits/frame: 55, late-ns/op: 196700, late-paints/op: 0.8831, p95-ns: 520700, paint-ns/op: 367600, paints/op: 1.007, publish-ns/op: 110100, rects/frame: 40.5, texts/frame: 80 | +5.1% ns/op, allocs +3 | ✅ within (scale 1.01x vs 100KiB <= 2x) |
| BenchmarkWorkbenchTypeLayers/console/100KiB | 681 µs (not judged: CPU differs from the reference machine) | 19.3 KiB | 261 | dispatch-ns/op: 6635, hits/frame: 68, late-ns/op: 227200, late-paints/op: 0.8297, p95-ns: 483200, paint-ns/op: 311900, paints/op: 1.007, publish-ns/op: 130100, rects/frame: 38, texts/frame: 72 | +3.6% ns/op, allocs -1 | ✅ within |
| BenchmarkWorkbenchTypeLayers/console/10MiB | 666 µs (not judged: CPU differs from the reference machine) | 31.2 KiB | 254 | dispatch-ns/op: 7894, hits/frame: 68, late-ns/op: 228100, late-paints/op: 0.8582, p95-ns: 469200, paint-ns/op: 300600, paints/op: 1.006, publish-ns/op: 129300, rects/frame: 38.5, texts/frame: 72 | +3.1% ns/op, allocs +6 | ✅ within (scale 0.98x vs 100KiB <= 2x) |
| BenchmarkWorkbenchTypeLayers/output/100KiB | 708 µs (not judged: CPU differs from the reference machine) | 23.1 KiB | 301 | dispatch-ns/op: 7022, hits/frame: 68, late-ns/op: 242300, late-paints/op: 0.8835, p95-ns: 471100, paint-ns/op: 309900, paints/op: 1.003, publish-ns/op: 128500, rects/frame: 38.5, texts/frame: 72 | +4.1% ns/op, allocs +10 | ✅ within |
| BenchmarkWorkbenchTypeLayers/output/10MiB | 687 µs (not judged: CPU differs from the reference machine) | 22.6 KiB | 285.5 | dispatch-ns/op: 7289, hits/frame: 68, late-ns/op: 231500, late-paints/op: 0.8601, p95-ns: 454700, paint-ns/op: 296400, paints/op: 1.003, publish-ns/op: 127400, rects/frame: 38, texts/frame: 72 | +1.9% ns/op, allocs +2 | ✅ within (scale 0.97x vs 100KiB <= 2x) |
| BenchmarkWorkbenchAgentStream/delta/10turns | 351 µs (not judged: CPU differs from the reference machine) | 42 KiB | 231 |  | -2.8% ns/op, allocs = | ✅ within |
| BenchmarkWorkbenchAgentStream/delta/400turns | 407 µs (not judged: CPU differs from the reference machine) | 102 KiB | 464 |  | +0.9% ns/op, allocs = | ✅ within (scale 1.16x vs 10turns <= 1.5x) |

This report never fails the build; overruns are findings to fix or to justify in the PR.

