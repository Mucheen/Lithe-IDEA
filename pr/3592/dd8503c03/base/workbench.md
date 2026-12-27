# Workbench performance report

- Machine: darwin/arm64, Apple M5
- Reference machine: m4-mbp (physical), Apple M4
- Time budgets: not judged: CPU differs from the reference machine
- Large size: 10MiB
- Samples: 6 per benchmark

Summary: 36 results, 28 within budget, 1 over budget, 0 without budget, 7 not judged

| Benchmark | ns/op | B/op | allocs/op | extra metrics | vs base | Budget |
| --- | ---: | ---: | ---: | --- | --- | --- |
| BenchmarkWorkbenchStartup/welcome | 5.08 ms (not judged: CPU differs from the reference machine) | 2.26 MiB | 1327 |  | — | — not judged |
| BenchmarkWorkbenchOpenProject/tree/1000files | 19.2 ms (not judged: CPU differs from the reference machine) | 4.75 MiB | 1891 |  | — | — not judged |
| BenchmarkWorkbenchOpenProject/tree/20000files | 18.3 ms (not judged: CPU differs from the reference machine) | 4.79 MiB | 1890 |  | — | ✅ within (scale 0.95x vs 1000files <= 1.5x) |
| BenchmarkWorkbenchTreeExpand/folder100/1000rows | 2.4 ms (not judged: CPU differs from the reference machine) | 146 KiB | 699.5 |  | — | — not judged |
| BenchmarkWorkbenchTreeExpand/folder100/20000rows | 2.61 ms (not judged: CPU differs from the reference machine) | 312 KiB | 1395 |  | — | ✅ within (scale 1.09x vs 1000rows <= 1.5x) |
| BenchmarkWorkbenchTreeSelect/click/1000rows | 2.77 ms (not judged: CPU differs from the reference machine) | 148 KiB | 760 |  | — | — not judged |
| BenchmarkWorkbenchTreeSelect/click/20000rows | 3.06 ms (not judged: CPU differs from the reference machine) | 333 KiB | 1516 |  | — | ✅ within (scale 1.11x vs 1000rows <= 1.5x) |
| BenchmarkWorkbenchTreeScroll/wheel/1000rows | 503 µs (not judged: CPU differs from the reference machine) | 14.2 KiB | 91 |  | — | ✅ within |
| BenchmarkWorkbenchTreeScroll/wheel/20000rows | 511 µs (not judged: CPU differs from the reference machine) | 43 KiB | 211.5 |  | — | ✅ within (scale 1.02x vs 1000rows <= 1.5x) |
| BenchmarkWorkbenchSearch/warm/1000files | 13.8 ms (not judged: CPU differs from the reference machine) | 34.7 KiB | 315.5 |  | — | — not judged |
| BenchmarkWorkbenchSearch/cold/1000files | 25.4 ms (not judged: CPU differs from the reference machine) | 35.9 KiB | 334 |  | — | — not judged |
| BenchmarkWorkbenchSearch/warm/20000files | 75.9 ms (not judged: CPU differs from the reference machine) | 104 KiB | 616 |  | — | ⚠️ over: scale 5.51x vs 1000files > 4x |
| BenchmarkWorkbenchSearch/cold/20000files | 299 ms (not judged: CPU differs from the reference machine) | 105 KiB | 604.5 |  | — | ✅ within (scale 11.77x vs 1000files <= 25x) |
| BenchmarkWorkbenchOutputAppend/line/0lines | 401 µs (not judged: CPU differs from the reference machine) | 8.85 KiB | 110 | MB/s: 0.185 | — | ✅ within |
| BenchmarkWorkbenchOutputAppend/line/4000lines | 428 µs (not judged: CPU differs from the reference machine) | 10.3 KiB | 137 | MB/s: 0.17 | — | ✅ within (scale 1.07x vs 0lines <= 1.5x) |
| BenchmarkWorkbenchOutputAppend/64KiB/0lines | 3.42 ms (not judged: CPU differs from the reference machine) | 1.04 MiB | 2921 | MB/s: 19.17 | — | — not judged |
| BenchmarkWorkbenchOutputAppend/64KiB/4000lines | 3.35 ms (not judged: CPU differs from the reference machine) | 1.04 MiB | 2905 | MB/s: 19.58 | — | ✅ within (scale 0.98x vs 0lines <= 1.5x) |
| BenchmarkWorkbenchOutputScroll/wheel/4000lines | 410 µs (not judged: CPU differs from the reference machine) | 7.26 KiB | 104.5 |  | — | ✅ within |
| BenchmarkWorkbenchType/plain/100KiB | 1.26 ms (not judged: CPU differs from the reference machine) | 22.3 KiB | 158 |  | — | ✅ within |
| BenchmarkWorkbenchType/plain/10MiB | 1.27 ms (not judged: CPU differs from the reference machine) | 73.9 KiB | 147.5 |  | — | ✅ within (scale 1.00x vs 100KiB <= 2x) |
| BenchmarkWorkbenchType/breakpoint/100KiB | 1.29 ms (not judged: CPU differs from the reference machine) | 23.3 KiB | 162.5 |  | — | ✅ within |
| BenchmarkWorkbenchType/breakpoint/10MiB | 1.29 ms (not judged: CPU differs from the reference machine) | 74 KiB | 149 |  | — | ✅ within (scale 1.00x vs 100KiB <= 2x) |
| BenchmarkWorkbenchType/breakpointBelow/100KiB | 1.33 ms (not judged: CPU differs from the reference machine) | 26.8 KiB | 198 |  | — | ✅ within |
| BenchmarkWorkbenchType/breakpointBelow/10MiB | 1.3 ms (not judged: CPU differs from the reference machine) | 77.8 KiB | 175 |  | — | ✅ within (scale 0.98x vs 100KiB <= 2x) |
| BenchmarkWorkbenchType/breakpointEnd/100KiB | 1.33 ms (not judged: CPU differs from the reference machine) | 26.4 KiB | 194 |  | — | ✅ within |
| BenchmarkWorkbenchType/breakpointEnd/10MiB | 1.43 ms (not judged: CPU differs from the reference machine) | 48.7 KiB | 177 |  | — | ✅ within (scale 1.07x vs 100KiB <= 2x) |
| BenchmarkWorkbenchTypeLayers/window/100KiB | 104 µs (not judged: CPU differs from the reference machine) | 4.01 KiB | 30 | dispatch-ns/op: 6596, hits/frame: 1, late-ns/op: 39.33, late-paints/op: 0, p95-ns: 116500, paint-ns/op: 72960, paints/op: 1, publish-ns/op: 22740, rects/frame: 5, texts/frame: 72 | — | ✅ within |
| BenchmarkWorkbenchTypeLayers/window/10MiB | 83.8 µs (not judged: CPU differs from the reference machine) | 3.91 KiB | 23 | dispatch-ns/op: 9539, hits/frame: 1, late-ns/op: 41.27, late-paints/op: 0, p95-ns: 98770, paint-ns/op: 50770, paints/op: 1, publish-ns/op: 23110, rects/frame: 5, texts/frame: 72 | — | ✅ within (scale 0.81x vs 100KiB <= 2x) |
| BenchmarkWorkbenchTypeLayers/workbench/100KiB | 1.29 ms (not judged: CPU differs from the reference machine) | 16.7 KiB | 163.5 | dispatch-ns/op: 12980, hits/frame: 55, late-ns/op: 363300, late-paints/op: 0.8778, p95-ns: 940100, paint-ns/op: 697700, paints/op: 1.017, publish-ns/op: 210400, rects/frame: 41, texts/frame: 80 | — | ✅ within |
| BenchmarkWorkbenchTypeLayers/workbench/10MiB | 1.26 ms (not judged: CPU differs from the reference machine) | 65.4 KiB | 146 | dispatch-ns/op: 15070, hits/frame: 55, late-ns/op: 349400, late-paints/op: 0.8488, p95-ns: 942700, paint-ns/op: 683800, paints/op: 1.014, publish-ns/op: 209800, rects/frame: 40.5, texts/frame: 80 | — | ✅ within (scale 0.98x vs 100KiB <= 2x) |
| BenchmarkWorkbenchTypeLayers/console/100KiB | 1.35 ms (not judged: CPU differs from the reference machine) | 21.4 KiB | 276 | dispatch-ns/op: 14570, hits/frame: 68, late-ns/op: 475100, late-paints/op: 0.8731, p95-ns: 986500, paint-ns/op: 606200, paints/op: 1.006, publish-ns/op: 257100, rects/frame: 38.5, texts/frame: 72 | — | ✅ within |
| BenchmarkWorkbenchTypeLayers/console/10MiB | 1.32 ms (not judged: CPU differs from the reference machine) | 18.6 KiB | 250.5 | dispatch-ns/op: 14900, hits/frame: 68, late-ns/op: 459800, late-paints/op: 0.8753, p95-ns: 981400, paint-ns/op: 581700, paints/op: 1.005, publish-ns/op: 253900, rects/frame: 38.5, texts/frame: 72 | — | ✅ within (scale 0.97x vs 100KiB <= 2x) |
| BenchmarkWorkbenchTypeLayers/output/100KiB | 1.38 ms (not judged: CPU differs from the reference machine) | 25.1 KiB | 306 | dispatch-ns/op: 13190, hits/frame: 68, late-ns/op: 459100, late-paints/op: 0.8587, p95-ns: 947700, paint-ns/op: 601200, paints/op: 1.011, publish-ns/op: 254700, rects/frame: 38, texts/frame: 72 | — | ✅ within |
| BenchmarkWorkbenchTypeLayers/output/10MiB | 1.46 ms (not judged: CPU differs from the reference machine) | 22.7 KiB | 286 | dispatch-ns/op: 19490, hits/frame: 68, late-ns/op: 495800, late-paints/op: 0.8827, p95-ns: 1178000, paint-ns/op: 620400, paints/op: 1.008, publish-ns/op: 269100, rects/frame: 38, texts/frame: 72 | — | ✅ within (scale 1.06x vs 100KiB <= 2x) |
| BenchmarkWorkbenchAgentStream/delta/10turns | 685 µs (not judged: CPU differs from the reference machine) | 42.8 KiB | 231 |  | — | ✅ within |
| BenchmarkWorkbenchAgentStream/delta/400turns | 795 µs (not judged: CPU differs from the reference machine) | 103 KiB | 463 |  | — | ✅ within (scale 1.16x vs 10turns <= 1.5x) |

This report never fails the build; overruns are findings to fix or to justify in the PR.

