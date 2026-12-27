36 of 36 benchmarks have a base result
REGRESSION BenchmarkWorkbenchOpenProject/tree/1000files: 2076 allocs/op, was 2017
REGRESSION BenchmarkWorkbenchTreeExpand/folder100/20000rows: 1401 allocs/op, was 1386
REGRESSION BenchmarkWorkbenchOutputAppend/line/0lines: 116 allocs/op, was 111
REGRESSION BenchmarkWorkbenchOutputAppend/64KiB/0lines: 2923 allocs/op, was 2919
REGRESSION BenchmarkWorkbenchType/plain/10MiB: 151 allocs/op, was 149
REGRESSION BenchmarkWorkbenchType/breakpointBelow/100KiB: 204 allocs/op, was 200
REGRESSION BenchmarkWorkbenchType/breakpointEnd/100KiB: 204 allocs/op, was 199
REGRESSION BenchmarkWorkbenchType/breakpointEnd/10MiB: 178 allocs/op, was 177
REGRESSION BenchmarkWorkbenchTypeLayers/window/100KiB: 59 allocs/op, was 31
REGRESSION BenchmarkWorkbenchTypeLayers/workbench/10MiB: 151 allocs/op, was 149
REGRESSION BenchmarkWorkbenchTypeLayers/console/10MiB: 263 allocs/op, was 252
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
| BenchmarkWorkbenchStartup/welcome | 5.27 ms (not judged: CPU differs from the reference machine) | 2.26 MiB | 1329 |  | -5.2% ns/op, allocs +4 | — not judged |
| BenchmarkWorkbenchOpenProject/tree/1000files | 16.6 ms (not judged: CPU differs from the reference machine) | 4.74 MiB | 1935 |  | -17.5% ns/op, allocs +48 | — not judged |
| BenchmarkWorkbenchOpenProject/tree/20000files | 19.2 ms (not judged: CPU differs from the reference machine) | 4.85 MiB | 1999 |  | -5.1% ns/op, allocs +48 | ✅ within (scale 1.16x vs 1000files <= 1.5x) |
| BenchmarkWorkbenchTreeExpand/folder100/1000rows | 2.45 ms (not judged: CPU differs from the reference machine) | 146 KiB | 698 |  | -0.7% ns/op, allocs = | — not judged |
| BenchmarkWorkbenchTreeExpand/folder100/20000rows | 2.56 ms (not judged: CPU differs from the reference machine) | 302 KiB | 1353 |  | -0.1% ns/op, allocs -21 | ✅ within (scale 1.05x vs 1000rows <= 1.5x) |
| BenchmarkWorkbenchTreeSelect/click/1000rows | 2.77 ms (not judged: CPU differs from the reference machine) | 148 KiB | 772.5 |  | -5.3% ns/op, allocs -28 | — not judged |
| BenchmarkWorkbenchTreeSelect/click/20000rows | 3.08 ms (not judged: CPU differs from the reference machine) | 335 KiB | 1525 |  | -17.4% ns/op, allocs -280 | ✅ within (scale 1.11x vs 1000rows <= 1.5x) |
| BenchmarkWorkbenchTreeScroll/wheel/1000rows | 499 µs (not judged: CPU differs from the reference machine) | 13.8 KiB | 91 |  | -3.3% ns/op, allocs -3 | ✅ within |
| BenchmarkWorkbenchTreeScroll/wheel/20000rows | 505 µs (not judged: CPU differs from the reference machine) | 42.4 KiB | 210 |  | -3.8% ns/op, allocs -11 | ✅ within (scale 1.01x vs 1000rows <= 1.5x) |
| BenchmarkWorkbenchSearch/warm/1000files | 13.4 ms (not judged: CPU differs from the reference machine) | 34.7 KiB | 315 |  | -2.7% ns/op, allocs -6 | — not judged |
| BenchmarkWorkbenchSearch/cold/1000files | 24.6 ms (not judged: CPU differs from the reference machine) | 35.9 KiB | 334 |  | +1.2% ns/op, allocs -6 | — not judged |
| BenchmarkWorkbenchSearch/warm/20000files | 79.7 ms (not judged: CPU differs from the reference machine) | 104 KiB | 621 |  | +1.5% ns/op, allocs -2 | ⚠️ over: scale 5.95x vs 1000files > 4x |
| BenchmarkWorkbenchSearch/cold/20000files | 291 ms (not judged: CPU differs from the reference machine) | 106 KiB | 647 |  | -2.1% ns/op, allocs +22 | ✅ within (scale 11.80x vs 1000files <= 25x) |
| BenchmarkWorkbenchOutputAppend/line/0lines | 398 µs (not judged: CPU differs from the reference machine) | 8.86 KiB | 110 | MB/s: 0.19 | -0.2% ns/op, allocs = | ✅ within |
| BenchmarkWorkbenchOutputAppend/line/4000lines | 425 µs (not judged: CPU differs from the reference machine) | 10.3 KiB | 136 | MB/s: 0.17 | -1.1% ns/op, allocs = | ✅ within (scale 1.07x vs 0lines <= 1.5x) |
| BenchmarkWorkbenchOutputAppend/64KiB/0lines | 3.34 ms (not judged: CPU differs from the reference machine) | 1.04 MiB | 2918 | MB/s: 19.62 | -1.3% ns/op, allocs +1 | — not judged |
| BenchmarkWorkbenchOutputAppend/64KiB/4000lines | 3.34 ms (not judged: CPU differs from the reference machine) | 1.04 MiB | 2907 | MB/s: 19.64 | -0.7% ns/op, allocs +2 | ✅ within (scale 1.00x vs 0lines <= 1.5x) |
| BenchmarkWorkbenchOutputScroll/wheel/4000lines | 407 µs (not judged: CPU differs from the reference machine) | 7.26 KiB | 104.5 |  | -1.7% ns/op, allocs -1 | ✅ within |
| BenchmarkWorkbenchType/plain/100KiB | 1.25 ms (not judged: CPU differs from the reference machine) | 22 KiB | 153.5 |  | -0.6% ns/op, allocs -4 | ✅ within |
| BenchmarkWorkbenchType/plain/10MiB | 1.23 ms (not judged: CPU differs from the reference machine) | 69.4 KiB | 140.5 |  | -1.8% ns/op, allocs -5 | ✅ within (scale 0.98x vs 100KiB <= 2x) |
| BenchmarkWorkbenchType/breakpoint/100KiB | 1.26 ms (not judged: CPU differs from the reference machine) | 23.5 KiB | 167 |  | -0.8% ns/op, allocs +4 | ✅ within |
| BenchmarkWorkbenchType/breakpoint/10MiB | 1.23 ms (not judged: CPU differs from the reference machine) | 69.2 KiB | 144 |  | -1.7% ns/op, allocs -2 | ✅ within (scale 0.98x vs 100KiB <= 2x) |
| BenchmarkWorkbenchType/breakpointBelow/100KiB | 1.3 ms (not judged: CPU differs from the reference machine) | 25.8 KiB | 194 |  | -1.0% ns/op, allocs +1 | ✅ within |
| BenchmarkWorkbenchType/breakpointBelow/10MiB | 1.27 ms (not judged: CPU differs from the reference machine) | 71.6 KiB | 171.5 |  | -1.7% ns/op, allocs -2 | ✅ within (scale 0.98x vs 100KiB <= 2x) |
| BenchmarkWorkbenchType/breakpointEnd/100KiB | 1.28 ms (not judged: CPU differs from the reference machine) | 25.8 KiB | 187 |  | -0.9% ns/op, allocs -1 | ✅ within |
| BenchmarkWorkbenchType/breakpointEnd/10MiB | 1.3 ms (not judged: CPU differs from the reference machine) | 78.1 KiB | 174 |  | +1.2% ns/op, allocs -2 | ✅ within (scale 1.02x vs 100KiB <= 2x) |
| BenchmarkWorkbenchTypeLayers/window/100KiB | 102 µs (not judged: CPU differs from the reference machine) | 4.01 KiB | 31 | dispatch-ns/op: 6696, hits/frame: 1, late-ns/op: 49.25, late-paints/op: 0, p95-ns: 111700, paint-ns/op: 72830, paints/op: 1, publish-ns/op: 22130, rects/frame: 5, texts/frame: 72 | +0.1% ns/op, allocs +1 | ✅ within |
| BenchmarkWorkbenchTypeLayers/window/10MiB | 85.8 µs (not judged: CPU differs from the reference machine) | 3.93 KiB | 23.5 | dispatch-ns/op: 9633, hits/frame: 1, late-ns/op: 41.81, late-paints/op: 0, p95-ns: 101600, paint-ns/op: 53170, paints/op: 1, publish-ns/op: 22830, rects/frame: 5, texts/frame: 72 | +1.9% ns/op, allocs = | ✅ within (scale 0.84x vs 100KiB <= 2x) |
| BenchmarkWorkbenchTypeLayers/workbench/100KiB | 1.25 ms (not judged: CPU differs from the reference machine) | 19.1 KiB | 161 | dispatch-ns/op: 12060, hits/frame: 55, late-ns/op: 340000, late-paints/op: 0.8289, p95-ns: 949600, paint-ns/op: 692500, paints/op: 1.02, publish-ns/op: 209400, rects/frame: 40, texts/frame: 80 | -5.0% ns/op, allocs -7 | ✅ within |
| BenchmarkWorkbenchTypeLayers/workbench/10MiB | 1.24 ms (not judged: CPU differs from the reference machine) | 64.2 KiB | 145.5 | dispatch-ns/op: 14760, hits/frame: 55, late-ns/op: 345400, late-paints/op: 0.8529, p95-ns: 916600, paint-ns/op: 675700, paints/op: 1.012, publish-ns/op: 207700, rects/frame: 41, texts/frame: 80 | -1.6% ns/op, allocs +1 | ✅ within (scale 0.99x vs 100KiB <= 2x) |
| BenchmarkWorkbenchTypeLayers/console/100KiB | 1.26 ms (not judged: CPU differs from the reference machine) | 20.5 KiB | 265 | dispatch-ns/op: 12140, hits/frame: 68, late-ns/op: 417200, late-paints/op: 0.812, p95-ns: 855100, paint-ns/op: 576100, paints/op: 1.005, publish-ns/op: 247600, rects/frame: 38, texts/frame: 72 | -4.3% ns/op, allocs -9 | ✅ within |
| BenchmarkWorkbenchTypeLayers/console/10MiB | 1.26 ms (not judged: CPU differs from the reference machine) | 18.5 KiB | 250.5 | dispatch-ns/op: 12850, hits/frame: 68, late-ns/op: 447800, late-paints/op: 0.876, p95-ns: 836800, paint-ns/op: 556200, paints/op: 1.002, publish-ns/op: 245600, rects/frame: 38, texts/frame: 72 | -0.5% ns/op, allocs +2 | ✅ within (scale 1.00x vs 100KiB <= 2x) |
| BenchmarkWorkbenchTypeLayers/output/100KiB | 1.29 ms (not judged: CPU differs from the reference machine) | 24.4 KiB | 298 | dispatch-ns/op: 11410, hits/frame: 68, late-ns/op: 420800, late-paints/op: 0.8171, p95-ns: 849900, paint-ns/op: 577000, paints/op: 1.01, publish-ns/op: 246600, rects/frame: 38, texts/frame: 72 | -2.7% ns/op, allocs -8 | ✅ within |
| BenchmarkWorkbenchTypeLayers/output/10MiB | 1.27 ms (not judged: CPU differs from the reference machine) | 21.8 KiB | 274.5 | dispatch-ns/op: 12730, hits/frame: 68, late-ns/op: 415600, late-paints/op: 0.8159, p95-ns: 831400, paint-ns/op: 555900, paints/op: 1.005, publish-ns/op: 244700, rects/frame: 38.5, texts/frame: 72 | -1.4% ns/op, allocs -4 | ✅ within (scale 0.98x vs 100KiB <= 2x) |
| BenchmarkWorkbenchAgentStream/delta/10turns | 673 µs (not judged: CPU differs from the reference machine) | 42.7 KiB | 231 |  | -1.2% ns/op, allocs +1 | ✅ within |
| BenchmarkWorkbenchAgentStream/delta/400turns | 780 µs (not judged: CPU differs from the reference machine) | 103 KiB | 463 |  | -1.1% ns/op, allocs = | ✅ within (scale 1.16x vs 10turns <= 1.5x) |

This report never fails the build; overruns are findings to fix or to justify in the PR.

