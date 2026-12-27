189 of 189 benchmarks have a base result
REGRESSION BenchmarkEditorRopeBytes/go/100KiB: 4570 ns/op, 18% above the median 3868 of the last 1 runs
REGRESSION BenchmarkEditorRopeBytes/go/10MiB: 405562 ns/op, 25% above the median 323216 of the last 1 runs
REGRESSION BenchmarkEditorViewPacedFrames/open-wrap/100KiB: 3041 allocs/op, was 3035
REGRESSION BenchmarkEditorViewPacedFrames/open-wrap/10MiB: 3716 allocs/op, was 3715
REGRESSION BenchmarkEditorViewPacedFrames/scroll/10MiB: 1224 allocs/op, was 1219
REGRESSION BenchmarkEditorViewMemory/history-close-multiple-minimap-off/10MiB: 54805 allocs/op, was 54792
REGRESSION BenchmarkEditorViewWrapSettle/100KiB: 628 allocs/op, was 627
REGRESSION BenchmarkEditorViewWorstFrame/jump-wrap/100KiB: 83 allocs/op, was 82
# Editor performance report

- Machine: darwin/arm64, Apple M5
- Reference machine: m4-mbp (physical), Apple M4
- Time budgets: not judged: CPU differs from the reference machine
- Large size: 10MiB
- Samples: 6 per benchmark
- Base machine: darwin/arm64, Apple M5

Summary: 189 results, 118 within budget, 10 over budget, 18 without budget, 43 not judged

| Benchmark | ns/op | B/op | allocs/op | extra metrics | vs base | Budget |
| --- | ---: | ---: | ---: | --- | --- | --- |
| BenchmarkEditorRopeBuild/go/100KiB | 9.22 µs (not judged: CPU differs from the reference machine) | 112 KiB | 69 | MB/s: 11110 | -0.5% ns/op, allocs = | — not judged |
| BenchmarkEditorRopeBuild/go/10MiB | 634 µs (not judged: CPU differs from the reference machine) | 10.8 MiB | 5897 | MB/s: 16540 | +1.4% ns/op, allocs = | — not judged |
| BenchmarkEditorRopeTypePair/go/100KiB | 199 ns (not judged: CPU differs from the reference machine) | 2.47 KiB | 6 |  | +2.7% ns/op, allocs = | ✅ within |
| BenchmarkEditorRopeTypePair/go/10MiB | 260 ns (not judged: CPU differs from the reference machine) | 2.91 KiB | 10 |  | +0.4% ns/op, allocs = | ✅ within (scale 1.31x vs 100KiB <= 2x) |
| BenchmarkEditorRopeLineStart/go/100KiB | 259 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +3.9% ns/op, allocs = | ✅ within |
| BenchmarkEditorRopeLineStart/go/10MiB | 329 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -2.2% ns/op, allocs = | ✅ within (scale 1.27x vs 100KiB <= 2x) |
| BenchmarkEditorRopeLineOf/go/100KiB | 25.3 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +2.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorRopeLineOf/go/10MiB | 42.4 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.1% ns/op, allocs = | ✅ within (scale 1.68x vs 100KiB <= 2x) |
| BenchmarkEditorRopeViewportLines/go/100KiB | 25 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +2.8% ns/op, allocs = | ✅ within |
| BenchmarkEditorRopeViewportLines/go/10MiB | 38.1 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +3.2% ns/op, allocs = | ✅ within (scale 1.52x vs 100KiB <= 2x) |
| BenchmarkEditorRopeBytes/go/100KiB | 4.57 µs (not judged: CPU differs from the reference machine) | 104 KiB | 1 | MB/s: 22530 | +18.1% ns/op, allocs = | — not judged |
| BenchmarkEditorRopeBytes/go/10MiB | 406 µs (not judged: CPU differs from the reference machine) | 10 MiB | 1 | MB/s: 25860 | +25.5% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxCandidates/go/100KiB | 71.6 µs (not judged: CPU differs from the reference machine) | 17.6 KiB | 54 |  | +0.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxCandidates/go/1MiB | 72.6 µs (not judged: CPU differs from the reference machine) | 18 KiB | 58 |  | +1.1% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxCandidates/java/100KiB | 68.3 µs (not judged: CPU differs from the reference machine) | 16.7 KiB | 58 |  | +1.9% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxCandidates/java/1MiB | 67.5 µs (not judged: CPU differs from the reference machine) | 17.2 KiB | 62 |  | +0.3% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxCandidates/markdown/100KiB | 67 µs (not judged: CPU differs from the reference machine) | 10.8 KiB | 170 |  | +0.3% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxCandidates/markdown/1MiB | 67.4 µs (not judged: CPU differs from the reference machine) | 11.2 KiB | 174 |  | +1.8% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxViewportCold/go/100KiB | 68.8 µs (not judged: CPU differs from the reference machine) | 90.1 KiB | 81 |  | -0.6% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxViewportCold/go/10MiB | 76.6 µs (not judged: CPU differs from the reference machine) | 109 KiB | 84 |  | +3.0% ns/op, allocs = | ✅ within (scale 1.11x vs 100KiB <= 2x) |
| BenchmarkEditorSyntaxViewportCold/java/100KiB | 79 µs (not judged: CPU differs from the reference machine) | 109 KiB | 83 |  | +1.2% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxViewportCold/java/10MiB | 74.3 µs (not judged: CPU differs from the reference machine) | 93.3 KiB | 81 |  | +1.7% ns/op, allocs = | ✅ within (scale 0.94x vs 100KiB <= 2x) |
| BenchmarkEditorSyntaxViewportCold/markdown/100KiB | 70.5 µs (not judged: CPU differs from the reference machine) | 108 KiB | 224 |  | +1.4% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxViewportCold/markdown/10MiB | 62.6 µs (not judged: CPU differs from the reference machine) | 99.5 KiB | 166 |  | +1.7% ns/op, allocs = | ✅ within (scale 0.89x vs 100KiB <= 2x) |
| BenchmarkEditorSyntaxViewportWarm/go/100KiB | 880 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxViewportWarm/go/10MiB | 922 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -1.5% ns/op, allocs = | ✅ within (scale 1.05x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxViewportWarm/java/100KiB | 935 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +2.6% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxViewportWarm/java/10MiB | 876 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +1.5% ns/op, allocs = | ✅ within (scale 0.94x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxViewportWarm/markdown/100KiB | 833 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +3.8% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxViewportWarm/markdown/10MiB | 831 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +3.6% ns/op, allocs = | ✅ within (scale 1.00x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeInLine/go/100KiB | 2.23 µs (not judged: CPU differs from the reference machine) | 2.47 KiB | 6 |  | +2.9% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxTypeInLine/go/10MiB | 2.36 µs (not judged: CPU differs from the reference machine) | 2.89 KiB | 10 |  | +3.1% ns/op, allocs = | ✅ within (scale 1.06x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeInLine/java/100KiB | 2.04 µs (not judged: CPU differs from the reference machine) | 2.47 KiB | 6 |  | +0.0% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxTypeInLine/java/10MiB | 2.19 µs (not judged: CPU differs from the reference machine) | 2.89 KiB | 10 |  | +3.2% ns/op, allocs = | ✅ within (scale 1.08x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeInLine/markdown/100KiB | 2.07 µs (not judged: CPU differs from the reference machine) | 2.47 KiB | 6 |  | +0.7% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxTypeInLine/markdown/10MiB | 2.17 µs (not judged: CPU differs from the reference machine) | 2.89 KiB | 10 |  | +3.4% ns/op, allocs = | ✅ within (scale 1.05x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeCatchUp/go/100KiB | 32.3 µs (not judged: CPU differs from the reference machine) | 3.02 KiB | 19 |  | +1.0% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxTypeCatchUp/go/10MiB | 36.8 µs (not judged: CPU differs from the reference machine) | 3.47 KiB | 23 |  | -1.2% ns/op, allocs = | ✅ within (scale 1.14x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeCatchUp/java/100KiB | 36.5 µs (not judged: CPU differs from the reference machine) | 3.03 KiB | 19 |  | -1.4% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxTypeCatchUp/java/10MiB | 29.2 µs (not judged: CPU differs from the reference machine) | 3.47 KiB | 23 |  | -0.5% ns/op, allocs = | ✅ within (scale 0.80x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeCatchUp/markdown/100KiB | 33.5 µs (not judged: CPU differs from the reference machine) | 4.73 KiB | 114 |  | -0.2% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxTypeCatchUp/markdown/10MiB | 29.2 µs (not judged: CPU differs from the reference machine) | 4.54 KiB | 83 |  | +1.0% ns/op, allocs = | ✅ within (scale 0.87x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxFullPass/go/100KiB | 1.01 ms (not judged: CPU differs from the reference machine) | 120 KiB | 599 | MB/s: 101.3 | +0.2% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxFullPass/java/100KiB | 975 µs (not judged: CPU differs from the reference machine) | 102 KiB | 573 | MB/s: 105.1 | +0.5% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxFullPass/markdown/100KiB | 543 µs (not judged: CPU differs from the reference machine) | 96.5 KiB | 1213 | MB/s: 188.8 | +1.2% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxFirstUse/go | 37.9 µs (not judged: CPU differs from the reference machine) | 78.3 KiB | 92 |  | -0.3% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxFirstUse/java | 40.9 µs (not judged: CPU differs from the reference machine) | 84.3 KiB | 93 |  | +2.1% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxFirstUse/markdown | 36.9 µs (not judged: CPU differs from the reference machine) | 74.9 KiB | 100 |  | +0.4% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxSemanticBuild/go/100KiB | 35 µs (not judged: CPU differs from the reference machine) | 35.4 KiB | 157 |  | +2.9% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxSemanticBuild/go/10MiB | 4.86 ms (not judged: CPU differs from the reference machine) | 3.38 MiB | 13853 |  | +2.1% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxSemanticBuild/longline/100KiB | 73.1 µs (not judged: CPU differs from the reference machine) | 608 KiB | 16 |  | +1.3% ns/op, allocs = | — not judged |
| BenchmarkEditorViewFrameJitter/idle | 10.1 µs | 16 B | 0 | gc-pause-max-ns: 0, max-cpu-ns: 45130, mutex-wait-ns: 0, over-25ms: 0, over-5ms: 0, sched-wait-over-1ms: 0, sched-wait-over-5ms: 0, seconds: 0.2324, worst-cpu-ns: 45130, worst-ns: 63980 | +2.3% ns/op, allocs = | — no budget |
| BenchmarkEditorViewFrameJitter/busy | 11.3 µs | 16 B | 0 | gc-pause-max-ns: 0, max-cpu-ns: 44060, mutex-wait-ns: 0, over-25ms: 0, over-5ms: 0, sched-wait-over-1ms: 0, sched-wait-over-5ms: 0, seconds: 0.232, worst-cpu-ns: 38310, worst-ns: 64880 | +12.6% ns/op, allocs = | — no budget |
| BenchmarkEditorViewMinimapEdit/type/100KiB | 264 µs (not judged: CPU differs from the reference machine) | 3.19 KiB | 6 | minimap-px/op: 320000, minimap-rows/op: 373.5 | +3.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMinimapEdit/type/10MiB | 261 µs (not judged: CPU differs from the reference machine) | 3.86 KiB | 10 | minimap-px/op: 320000, minimap-rows/op: 377.5 | +2.0% ns/op, allocs = | ✅ within (scale 0.99x vs 100KiB <= 2x) |
| BenchmarkEditorViewMinimapEdit/enter/100KiB | 261 µs (not judged: CPU differs from the reference machine) | 3.2 KiB | 6 | minimap-px/op: 320000, minimap-rows/op: 372.5 | +0.3% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMinimapEdit/enter/10MiB | 261 µs (not judged: CPU differs from the reference machine) | 3.86 KiB | 10 | minimap-px/op: 320000, minimap-rows/op: 377.5 | +1.0% ns/op, allocs = | ✅ within (scale 1.00x vs 100KiB <= 2x) |
| BenchmarkEditorViewMinimapEdit/caret/100KiB | 13.7 µs (not judged: CPU differs from the reference machine) | 32 B | 0 | minimap-px/op: 0, minimap-rows/op: 0 | +8.8% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMinimapEdit/caret/10MiB | 12 µs (not judged: CPU differs from the reference machine) | 32 B | 0 | minimap-px/op: 0, minimap-rows/op: 0 | +4.3% ns/op, allocs = | ✅ within (scale 0.88x vs 100KiB <= 2x) |
| BenchmarkEditorViewPacedFrames/open-wrap/100KiB | 243 ms | 1.12 MiB | 3035 | dropped: 0, frames: 30, late-max-ns: 1525000, paint-max-ns: 765700, wake-max-ns: 1041000 | -0.4% ns/op, allocs +24 | — no budget |
| BenchmarkEditorViewPacedFrames/open-wrap/10MiB | 243 ms | 3.3 MiB | 3710 | dropped: 0, frames: 30, late-max-ns: 1236000, paint-max-ns: 423700, wake-max-ns: 1020000 | -0.3% ns/op, allocs +1 | — no budget |
| BenchmarkEditorViewPacedFrames/scroll/100KiB | 993 ms | 3.37 MiB | 10016 | dropped: 0, frames: 120, late-max-ns: 1573000, paint-max-ns: 629000, wake-max-ns: 1108000 | -0.1% ns/op, allocs -2 | — no budget |
| BenchmarkEditorViewPacedFrames/scroll/10MiB | 993 ms | 2.47 MiB | 1221 | dropped: 0, frames: 120, late-max-ns: 1431000, paint-max-ns: 491800, wake-max-ns: 1036000 | -0.1% ns/op, allocs +5 | — no budget |
| BenchmarkEditorViewPaint/plain/100KiB | 9.54 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.5% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/plain/10MiB | 8.24 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.5% ns/op, allocs = | ✅ within (scale 0.86x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/large-fold/100KiB | 16.2 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/large-fold/10MiB | 17.3 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +1.4% ns/op, allocs = | ✅ within (scale 1.07x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/go/100KiB | 12.5 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/go/10MiB | 10.2 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +1.5% ns/op, allocs = | ✅ within (scale 0.81x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/indent-guides/100KiB | 15.4 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.6% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/indent-guides/10MiB | 13.7 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +1.2% ns/op, allocs = | ✅ within (scale 0.89x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/java/100KiB | 13.6 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.7% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/java/10MiB | 10.2 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +1.7% ns/op, allocs = | ✅ within (scale 0.75x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/wrap/100KiB | 12.5 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +1.6% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/wrap/10MiB | 10.3 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +1.0% ns/op, allocs = | ✅ within (scale 0.82x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/minimap/100KiB | 12.8 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +1.9% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/minimap/10MiB | 10.3 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +1.4% ns/op, allocs = | ✅ within (scale 0.80x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/longline/100KiB | 3.56 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.2% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/longline/10MiB | 3.57 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +1.3% ns/op, allocs = | ✅ within (scale 1.00x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/longline-wrap/100KiB | 25.2 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.6% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/longline-wrap/10MiB | 29.8 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +4.5% ns/op, allocs = | ✅ within (scale 1.18x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/cjk/100KiB | 15.9 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +1.3% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/cjk/10MiB | 13.5 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +2.6% ns/op, allocs = | ✅ within (scale 0.85x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/mixed/100KiB | 16.8 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +1.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/mixed/10MiB | 18 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +1.9% ns/op, allocs = | ✅ within (scale 1.07x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/selection/100KiB | 12.8 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +1.1% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/selection/10MiB | 10.3 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +1.4% ns/op, allocs = | ✅ within (scale 0.81x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/markers/100KiB | 17.5 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +1.9% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/markers/10MiB | 14.1 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.5% ns/op, allocs = | ✅ within (scale 0.81x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/colors/100KiB | 13.7 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +4.2% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/colors/10MiB | 10.6 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.7% ns/op, allocs = | ✅ within (scale 0.77x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/gutter/100KiB | 14.8 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +4.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/gutter/10MiB | 11.7 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +1.2% ns/op, allocs = | ✅ within (scale 0.79x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewType/go/100KiB | 31.9 µs (not judged: CPU differs from the reference machine) | 2.78 KiB | 6 |  | +0.9% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewType/go/10MiB | 25.7 µs (not judged: CPU differs from the reference machine) | 3.2 KiB | 10 |  | +0.4% ns/op, allocs = | ✅ within (scale 0.81x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/longline/100KiB | 5.72 µs (not judged: CPU differs from the reference machine) | 1.84 KiB | 6 |  | +1.7% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewType/longline/10MiB | 6.44 µs (not judged: CPU differs from the reference machine) | 2.28 KiB | 10 |  | +3.7% ns/op, allocs = | ✅ within (scale 1.13x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/longline-wrap/100KiB | 35.9 µs (not judged: CPU differs from the reference machine) | 2.25 KiB | 8 |  | +4.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewType/longline-wrap/10MiB | 43.1 µs (not judged: CPU differs from the reference machine) | 2.86 KiB | 13 |  | +6.0% ns/op, allocs = | ✅ within (scale 1.20x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/minimap/100KiB | 256 µs (not judged: CPU differs from the reference machine) | 3.14 KiB | 6 |  | +0.9% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewType/minimap/10MiB | 253 µs (not judged: CPU differs from the reference machine) | 3.79 KiB | 10 |  | +0.9% ns/op, allocs = | ✅ within (scale 0.99x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/longline-wrap-minimap/100KiB | 360 µs (not judged: CPU differs from the reference machine) | 3.73 KiB | 20 |  | +1.5% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewType/longline-wrap-minimap/10MiB | 375 µs (not judged: CPU differs from the reference machine) | 4.62 KiB | 31 |  | +1.9% ns/op, allocs = | ✅ within (scale 1.04x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/colors/100KiB | 33.5 µs (not judged: CPU differs from the reference machine) | 2.79 KiB | 6 |  | +1.1% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewType/colors/10MiB | 28.1 µs (not judged: CPU differs from the reference machine) | 3.2 KiB | 10 |  | +0.6% ns/op, allocs = | ✅ within (scale 0.84x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/wrap/100KiB | 24.8 µs (not judged: CPU differs from the reference machine) | 2.78 KiB | 7 |  | +1.6% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewType/wrap/10MiB | 25.3 µs (not judged: CPU differs from the reference machine) | 3.2 KiB | 10 |  | +0.4% ns/op, allocs = | ✅ within (scale 1.02x vs 100KiB <= 2x) |
| BenchmarkEditorViewEnter/go/100KiB | 26.6 µs (not judged: CPU differs from the reference machine) | 2.76 KiB | 6 |  | +1.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewEnter/go/10MiB | 23.6 µs (not judged: CPU differs from the reference machine) | 3.19 KiB | 10 |  | +0.6% ns/op, allocs = | ✅ within (scale 0.89x vs 100KiB <= 2x) |
| BenchmarkEditorViewUndoRedo/go/100KiB | 32.1 µs (not judged: CPU differs from the reference machine) | 10 B | 0 |  | +0.5% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewUndoRedo/go/10MiB | 25.3 µs (not judged: CPU differs from the reference machine) | 8 B | 0 |  | +1.0% ns/op, allocs = | ✅ within (scale 0.79x vs 100KiB <= 2x) |
| BenchmarkEditorViewCaretMove/go/100KiB | 13.5 µs (not judged: CPU differs from the reference machine) | 32 B | 0 |  | +1.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewCaretMove/go/10MiB | 12.2 µs (not judged: CPU differs from the reference machine) | 32 B | 0 |  | +3.5% ns/op, allocs = | ✅ within (scale 0.91x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPageMove/go/100KiB | 13.5 µs (not judged: CPU differs from the reference machine) | 32 B | 0 |  | -0.3% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPageMove/go/10MiB | 13.4 µs (not judged: CPU differs from the reference machine) | 32 B | 0 |  | +3.1% ns/op, allocs = | ✅ within (scale 0.99x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewScroll/go/100KiB | 12.9 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +1.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewScroll/go/10MiB | 10.6 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +1.9% ns/op, allocs = | ✅ within (scale 0.82x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewScroll/large-fold/100KiB | 16.7 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +1.2% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewScroll/large-fold/10MiB | 17.8 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.6% ns/op, allocs = | ✅ within (scale 1.07x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaste/go/100KiB | 856 µs (not judged: CPU differs from the reference machine) | 1.09 MiB | 666 |  | +2.8% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPaste/go/10MiB | 867 µs (not judged: CPU differs from the reference machine) | 1.1 MiB | 727 |  | +0.8% ns/op, allocs = | ✅ within (scale 1.01x vs 100KiB <= 2x) |
| BenchmarkEditorViewOpen/go/100KiB | 76.8 µs (not judged: CPU differs from the reference machine) | 121 KiB | 515 |  | +2.6% ns/op, allocs = | — not judged |
| BenchmarkEditorViewOpen/go/10MiB | 77.1 µs (not judged: CPU differs from the reference machine) | 121 KiB | 514 |  | +2.5% ns/op, allocs = | ✅ within (scale 1.00x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/java/100KiB | 78 µs (not judged: CPU differs from the reference machine) | 121 KiB | 515 |  | -0.2% ns/op, allocs = | — not judged |
| BenchmarkEditorViewOpen/java/10MiB | 78.4 µs (not judged: CPU differs from the reference machine) | 121 KiB | 514 |  | +1.9% ns/op, allocs = | ✅ within (scale 1.01x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/json/100KiB | 63.9 µs (not judged: CPU differs from the reference machine) | 120 KiB | 515 |  | +2.1% ns/op, allocs = | — not judged |
| BenchmarkEditorViewOpen/json/10MiB | 64.3 µs (not judged: CPU differs from the reference machine) | 119 KiB | 514 |  | +1.7% ns/op, allocs = | ✅ within (scale 1.01x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/markdown/100KiB | 81.9 µs (not judged: CPU differs from the reference machine) | 125 KiB | 521 |  | +2.3% ns/op, allocs = | — not judged |
| BenchmarkEditorViewOpen/markdown/10MiB | 82 µs (not judged: CPU differs from the reference machine) | 125 KiB | 520 |  | +1.3% ns/op, allocs = | ✅ within (scale 1.00x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/log/100KiB | 93.5 µs (not judged: CPU differs from the reference machine) | 120 KiB | 512 |  | +1.8% ns/op, allocs = | — not judged |
| BenchmarkEditorViewOpen/log/10MiB | 93.4 µs (not judged: CPU differs from the reference machine) | 120 KiB | 512 |  | +0.4% ns/op, allocs = | ✅ within (scale 1.00x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/mixed/100KiB | 85 µs (not judged: CPU differs from the reference machine) | 122 KiB | 517 |  | +2.8% ns/op, allocs = | — not judged |
| BenchmarkEditorViewOpen/mixed/10MiB | 84.9 µs (not judged: CPU differs from the reference machine) | 122 KiB | 517 |  | +1.5% ns/op, allocs = | ✅ within (scale 1.00x vs 100KiB <= 4x) |
| BenchmarkEditorViewPrepareReload/go/100KiB | 107 µs (not judged: CPU differs from the reference machine) | 112 KiB | 69 | MB/s: 958.2 | +1.1% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/go/10MiB | 4.76 ms (not judged: CPU differs from the reference machine) | 11 MiB | 5907 | MB/s: 2203 | +1.1% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/java/100KiB | 97.6 µs (not judged: CPU differs from the reference machine) | 112 KiB | 69 | MB/s: 1049 | -1.1% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/java/10MiB | 4.42 ms (not judged: CPU differs from the reference machine) | 11 MiB | 5904 | MB/s: 2374 | +1.1% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/json/100KiB | 120 µs (not judged: CPU differs from the reference machine) | 112 KiB | 69 | MB/s: 851.3 | +4.0% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/json/10MiB | 12.8 ms (not judged: CPU differs from the reference machine) | 10.8 MiB | 5836 | MB/s: 821.7 | -16.1% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/markdown/100KiB | 71.6 µs (not judged: CPU differs from the reference machine) | 112 KiB | 70 | MB/s: 1432 | +0.4% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/markdown/10MiB | 3.19 ms (not judged: CPU differs from the reference machine) | 10.9 MiB | 5993 | MB/s: 3287 | +1.7% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/log/100KiB | 36.7 µs (not judged: CPU differs from the reference machine) | 112 KiB | 70 | MB/s: 2795 | +0.5% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/log/10MiB | 2.08 ms (not judged: CPU differs from the reference machine) | 10.9 MiB | 6007 | MB/s: 5041 | +1.7% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/mixed/100KiB | 62.2 µs (not judged: CPU differs from the reference machine) | 112 KiB | 70 | MB/s: 1647 | +4.2% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/mixed/10MiB | 3.17 ms (not judged: CPU differs from the reference machine) | 10.9 MiB | 6005 | MB/s: 3305 | +1.1% ns/op, allocs = | — not judged |
| BenchmarkEditorViewRewrap/go/100KiB | 54.2 µs (not judged: CPU differs from the reference machine) | 255 B | 15 |  | +1.6% ns/op, allocs = | — not judged |
| BenchmarkEditorViewRewrap/go/10MiB | 16.1 µs (not judged: CPU differs from the reference machine) | 152 B | 9 |  | +3.3% ns/op, allocs = | — not judged |
| BenchmarkEditorViewMemory/go/100KiB | 1.53 ms | 238 KiB | 623 | retained-B: 76 KiB, retained/text-byte: 0.7603 | -0.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/go/10MiB | 6.63 ms | 11.1 MiB | 6460 | retained-B: 902 KiB, retained/text-byte: 0.08804 | +3.3% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/json/100KiB | 1.51 ms | 237 KiB | 623 | retained-B: 76 KiB, retained/text-byte: 0.7594 | +0.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/json/10MiB | 14.4 ms | 10.9 MiB | 6389 | retained-B: 710 KiB, retained/text-byte: 0.06934 | -12.2% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/markdown/100KiB | 1.49 ms | 243 KiB | 630 | retained-B: 78.4 KiB, retained/text-byte: 0.783 | +1.3% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/markdown/10MiB | 4.95 ms | 11 MiB | 6552 | retained-B: 836 KiB, retained/text-byte: 0.08162 | +2.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/mixed/100KiB | 1.51 ms | 240 KiB | 626 | retained-B: 76.8 KiB, retained/text-byte: 0.7674 | +2.7% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/mixed/10MiB | 4.98 ms | 11 MiB | 6561 | retained-B: 803 KiB, retained/text-byte: 0.07842 | +2.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-typing-minimap-off/100KiB | 7.38 ms | 909 KiB | 2792 | edit-delta-B/doc: 188800, retained-B: 359 KiB, retained/text-byte: 3.59 | +0.6% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-typing-minimap-on/100KiB | 64.1 ms | 3.5 MiB | 2810 | edit-delta-B/doc: 1479000, retained-B: 1.61 MiB, retained/text-byte: 16.52 | +1.3% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-replace-minimap-off/100KiB | 2.94 ms | 2.76 MiB | 1230 | edit-delta-B/doc: 920900, retained-B: 974 KiB, retained/text-byte: 9.736 | +1.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-replace-minimap-on/100KiB | 5.06 ms | 5.44 MiB | 1263 | edit-delta-B/doc: 2236000, retained-B: 2.26 MiB, retained/text-byte: 23.13 | +2.5% ns/op, allocs = | ⚠️ over: retained-B 2.26 MiB > 2.15 MiB (+5%) |
| BenchmarkEditorViewMemory/history-branch-minimap-off/100KiB | 2.65 ms | 1.51 MiB | 953 | edit-delta-B/doc: 353500, retained-B: 522 KiB, retained/text-byte: 5.22 | +3.3% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-branch-minimap-on/100KiB | 4.35 ms | 4.17 MiB | 984 | edit-delta-B/doc: 1662000, retained-B: 1.81 MiB, retained/text-byte: 18.55 | +3.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-undo-redo-minimap-off/100KiB | 2.67 ms | 1.5 MiB | 936 | edit-delta-B/doc: 464000, retained-B: 528 KiB, retained/text-byte: 5.275 | +2.3% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-undo-redo-minimap-on/100KiB | 4.5 ms | 4.18 MiB | 969 | edit-delta-B/doc: 1778000, retained-B: 1.82 MiB, retained/text-byte: 18.66 | +0.3% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-close-multiple-minimap-off/100KiB | 3.91 ms | 2.6 MiB | 2286 | after-close-B: 25.2 B, edit-delta-B/doc: 232900, retained-B: 373 KiB, retained/text-byte: 3.729 | +3.1% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-close-multiple-minimap-on/100KiB | 6.05 ms | 10.5 MiB | 2349 | after-close-B: 40.4 B, edit-delta-B/doc: 1533000, retained-B: 2.48 MiB, retained/text-byte: 25.36 | -0.3% ns/op, allocs = | ⚠️ over: retained-B 2.48 MiB > 2.15 MiB (+15%) |
| BenchmarkEditorViewMemory/history-typing-minimap-off/10MiB | 13.9 ms | 11.9 MiB | 9714 | edit-delta-B/doc: 220000, retained-B: 10.5 MiB, retained/text-byte: 1.047 | +2.6% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-typing-minimap-on/10MiB | 68.5 ms | 14.5 MiB | 9732 | edit-delta-B/doc: 1511000, retained-B: 9.05 MiB, retained/text-byte: 0.9048 | +0.8% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-replace-minimap-off/10MiB | 88.2 ms | 258 MiB | 53683 | edit-delta-B/doc: 44650000, retained-B: 43.5 MiB, retained/text-byte: 4.346 | +2.4% ns/op, allocs = | ⚠️ over: retained-B 43.5 MiB > 17 MiB (+156%) |
| BenchmarkEditorViewMemory/history-replace-minimap-on/10MiB | 89.9 ms | 260 MiB | 53716 | edit-delta-B/doc: 45960000, retained-B: 44.8 MiB, retained/text-byte: 4.477 | +0.6% ns/op, allocs = | ⚠️ over: retained-B 44.8 MiB > 17 MiB (+163%) |
| BenchmarkEditorViewMemory/history-branch-minimap-off/10MiB | 48.6 ms | 134 MiB | 30111 | edit-delta-B/doc: 33490000, retained-B: 40.8 MiB, retained/text-byte: 4.082 | +2.1% ns/op, allocs = | ⚠️ over: retained-B 40.8 MiB > 17 MiB (+140%) |
| BenchmarkEditorViewMemory/history-branch-minimap-on/10MiB | 50.3 ms | 137 MiB | 30142 | edit-delta-B/doc: 34800000, retained-B: 41.6 MiB, retained/text-byte: 4.163 | +2.0% ns/op, allocs = | ⚠️ over: retained-B 41.6 MiB > 17 MiB (+145%) |
| BenchmarkEditorViewMemory/history-undo-redo-minimap-off/10MiB | 49.2 ms | 134 MiB | 30086 | edit-delta-B/doc: 44640000, retained-B: 43.5 MiB, retained/text-byte: 4.345 | +0.6% ns/op, allocs = | ⚠️ over: retained-B 43.5 MiB > 17 MiB (+156%) |
| BenchmarkEditorViewMemory/history-undo-redo-minimap-on/10MiB | 51.2 ms | 137 MiB | 30119 | edit-delta-B/doc: 45960000, retained-B: 44.8 MiB, retained/text-byte: 4.476 | +1.5% ns/op, allocs = | ⚠️ over: retained-B 44.8 MiB > 17 MiB (+163%) |
| BenchmarkEditorViewMemory/history-close-multiple-minimap-off/10MiB | 80.5 ms | 218 MiB | 54805 | after-close-B: 768 B, edit-delta-B/doc: 22320000, retained-B: 28.8 MiB, retained/text-byte: 2.884 | +2.8% ns/op, allocs +25 | ⚠️ over: retained-B 28.8 MiB > 17 MiB (+70%) |
| BenchmarkEditorViewMemory/history-close-multiple-minimap-on/10MiB | 83.6 ms | 226 MiB | 54855 | after-close-B: 768 B, edit-delta-B/doc: 23620000, retained-B: 31 MiB, retained/text-byte: 3.095 | +2.0% ns/op, allocs +6 | ⚠️ over: retained-B 31 MiB > 17 MiB (+82%) |
| BenchmarkEditorViewReload/go/100KiB | 134 ns (not judged: CPU differs from the reference machine) | 229 B | 0 |  | +7.6% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewReload/go/10MiB | 156 ns (not judged: CPU differs from the reference machine) | 229 B | 0 |  | +1.8% ns/op, allocs = | ✅ within (scale 1.16x vs 100KiB <= 2x) |
| BenchmarkEditorViewWrapSettle/100KiB | 253 µs | 199 KiB | 626 | frames: 1, gc-pause-max-ns: 127600, max-cpu-ns: 376300, mutex-wait-ns: 531900, over-25ms: 0, over-5ms: 0, sched-wait-over-1ms: 0, sched-wait-over-5ms: 0, worst-cpu-ns: 364000, worst-ns: 462900 | +0.2% ns/op, allocs -1 | — no budget |
| BenchmarkEditorViewWrapSettle/10MiB | 18.8 ms | 2.51 MiB | 2192 | frames: 1117, gc-pause-max-ns: 0, max-cpu-ns: 176400, mutex-wait-ns: 52340, over-25ms: 0, over-5ms: 0, sched-wait-over-1ms: 0, sched-wait-over-5ms: 0, worst-cpu-ns: 176400, worst-ns: 180800 | +4.1% ns/op, allocs = | — no budget |
| BenchmarkEditorViewWorstFrame/open-wrap/100KiB | 324 µs | 198 KiB | 627 | p99-ns: 313100, worst-ns: 434600 | +5.5% ns/op, allocs -1 | — no budget |
| BenchmarkEditorViewWorstFrame/open-wrap/10MiB | 2.57 ms | 278 KiB | 616 | p99-ns: 172400, worst-ns: 172400 | +0.8% ns/op, allocs = | — no budget |
| BenchmarkEditorViewWorstFrame/resize-wrap/100KiB | 150 µs | 636 B | 30 | p99-ns: 201400, worst-ns: 235600 | +0.1% ns/op, allocs = | — no budget |
| BenchmarkEditorViewWorstFrame/resize-wrap/10MiB | 38.9 µs | 620 B | 30 | p99-ns: 48350, worst-ns: 72020 | +0.5% ns/op, allocs = | — no budget |
| BenchmarkEditorViewWorstFrame/jump-wrap/100KiB | 41 µs | 5.27 KiB | 82 | p99-ns: 53710, worst-ns: 140300 | -5.4% ns/op, allocs +4 | — no budget |
| BenchmarkEditorViewWorstFrame/jump-wrap/10MiB | 39.2 µs | 6.85 KiB | 70.5 | p99-ns: 61920, worst-ns: 145500 | +5.6% ns/op, allocs +1 | — no budget |
| BenchmarkEditorViewWorstFrame/jump/100KiB | 37 µs | 2.06 KiB | 15 | p99-ns: 47130, worst-ns: 92100 | -4.8% ns/op, allocs = | — no budget |
| BenchmarkEditorViewWorstFrame/jump/10MiB | 29.7 µs | 2.73 KiB | 13 | p99-ns: 41170, worst-ns: 95500 | +4.9% ns/op, allocs -1 | — no budget |
| BenchmarkEditorViewWorstFrame/fold/100KiB | 35 µs | 4.11 KiB | 39 | p99-ns: 49440, worst-ns: 128200 | +3.9% ns/op, allocs = | — no budget |
| BenchmarkEditorViewWorstFrame/fold/10MiB | 26.3 µs | 3.74 KiB | 30 | p99-ns: 44250, worst-ns: 86560 | +0.6% ns/op, allocs = | — no budget |

This report never fails the build; overruns are findings to fix or to justify in the PR.

