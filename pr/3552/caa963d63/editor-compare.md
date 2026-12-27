189 of 189 benchmarks have a base result
REGRESSION BenchmarkEditorRopeLineStart/go/100KiB: 317 ns/op, 27% above the median 250 of the last 1 runs
REGRESSION BenchmarkEditorSyntaxTypeInLine/java/10MiB: 2831 ns/op, 33% above the median 2124 of the last 1 runs
REGRESSION BenchmarkEditorViewPacedFrames/open-wrap/10MiB: 3717 allocs/op, was 3715
REGRESSION BenchmarkEditorViewPacedFrames/scroll/10MiB: 1220 allocs/op, was 1219
REGRESSION BenchmarkEditorViewMemory/history-close-multiple-minimap-off/100KiB: 4400820 ns/op, 16% above the median 3792225 of the last 1 runs
REGRESSION BenchmarkEditorViewMemory/history-branch-minimap-off/10MiB: 30112 allocs/op, was 30111
REGRESSION BenchmarkEditorViewMemory/history-branch-minimap-on/10MiB: 30143 allocs/op, was 30142
REGRESSION BenchmarkEditorViewMemory/history-undo-redo-minimap-on/10MiB: 30120 allocs/op, was 30119
REGRESSION BenchmarkEditorViewMemory/history-close-multiple-minimap-off/10MiB: 54805 allocs/op, was 54792
REGRESSION BenchmarkEditorViewWrapSettle/100KiB: 628 allocs/op, was 627
REGRESSION BenchmarkEditorViewWrapSettle/10MiB: 2197 allocs/op, was 2192
REGRESSION BenchmarkEditorViewWorstFrame/jump-wrap/100KiB: 86 allocs/op, was 82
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
| BenchmarkEditorRopeBuild/go/100KiB | 9.18 µs (not judged: CPU differs from the reference machine) | 112 KiB | 69 | MB/s: 11160 | -0.9% ns/op, allocs = | — not judged |
| BenchmarkEditorRopeBuild/go/10MiB | 634 µs (not judged: CPU differs from the reference machine) | 10.8 MiB | 5897 | MB/s: 16540 | +1.4% ns/op, allocs = | — not judged |
| BenchmarkEditorRopeTypePair/go/100KiB | 202 ns (not judged: CPU differs from the reference machine) | 2.47 KiB | 6 |  | +4.6% ns/op, allocs = | ✅ within |
| BenchmarkEditorRopeTypePair/go/10MiB | 268 ns (not judged: CPU differs from the reference machine) | 2.91 KiB | 10 |  | +3.6% ns/op, allocs = | ✅ within (scale 1.33x vs 100KiB <= 2x) |
| BenchmarkEditorRopeLineStart/go/100KiB | 317 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +27.1% ns/op, allocs = | ✅ within |
| BenchmarkEditorRopeLineStart/go/10MiB | 383 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +13.9% ns/op, allocs = | ✅ within (scale 1.21x vs 100KiB <= 2x) |
| BenchmarkEditorRopeLineOf/go/100KiB | 27.5 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +11.3% ns/op, allocs = | ✅ within |
| BenchmarkEditorRopeLineOf/go/10MiB | 47.1 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +10.9% ns/op, allocs = | ✅ within (scale 1.71x vs 100KiB <= 2x) |
| BenchmarkEditorRopeViewportLines/go/100KiB | 25.4 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +4.5% ns/op, allocs = | ✅ within |
| BenchmarkEditorRopeViewportLines/go/10MiB | 38.4 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +4.1% ns/op, allocs = | ✅ within (scale 1.51x vs 100KiB <= 2x) |
| BenchmarkEditorRopeBytes/go/100KiB | 4.36 µs (not judged: CPU differs from the reference machine) | 104 KiB | 1 | MB/s: 23600 | +12.7% ns/op, allocs = | — not judged |
| BenchmarkEditorRopeBytes/go/10MiB | 366 µs (not judged: CPU differs from the reference machine) | 10 MiB | 1 | MB/s: 28730 | +13.3% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxCandidates/go/100KiB | 73.7 µs (not judged: CPU differs from the reference machine) | 17.6 KiB | 54 |  | +3.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxCandidates/go/1MiB | 71.6 µs (not judged: CPU differs from the reference machine) | 18 KiB | 58 |  | -0.3% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxCandidates/java/100KiB | 67.1 µs (not judged: CPU differs from the reference machine) | 16.7 KiB | 58 |  | +0.2% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxCandidates/java/1MiB | 67.7 µs (not judged: CPU differs from the reference machine) | 17.2 KiB | 62 |  | +0.6% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxCandidates/markdown/100KiB | 67.9 µs (not judged: CPU differs from the reference machine) | 10.8 KiB | 170 |  | +1.6% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxCandidates/markdown/1MiB | 68.6 µs (not judged: CPU differs from the reference machine) | 11.2 KiB | 174 |  | +3.6% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxViewportCold/go/100KiB | 70.3 µs (not judged: CPU differs from the reference machine) | 90.1 KiB | 81 |  | +1.6% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxViewportCold/go/10MiB | 75.4 µs (not judged: CPU differs from the reference machine) | 109 KiB | 84 |  | +1.3% ns/op, allocs = | ✅ within (scale 1.07x vs 100KiB <= 2x) |
| BenchmarkEditorSyntaxViewportCold/java/100KiB | 83.3 µs (not judged: CPU differs from the reference machine) | 109 KiB | 83 |  | +6.7% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxViewportCold/java/10MiB | 76 µs (not judged: CPU differs from the reference machine) | 93.3 KiB | 81 |  | +4.1% ns/op, allocs = | ✅ within (scale 0.91x vs 100KiB <= 2x) |
| BenchmarkEditorSyntaxViewportCold/markdown/100KiB | 70 µs (not judged: CPU differs from the reference machine) | 108 KiB | 224 |  | +0.8% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxViewportCold/markdown/10MiB | 64.7 µs (not judged: CPU differs from the reference machine) | 99.5 KiB | 166 |  | +5.2% ns/op, allocs = | ✅ within (scale 0.92x vs 100KiB <= 2x) |
| BenchmarkEditorSyntaxViewportWarm/go/100KiB | 852 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -2.7% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxViewportWarm/go/10MiB | 933 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.4% ns/op, allocs = | ✅ within (scale 1.10x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxViewportWarm/java/100KiB | 883 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -3.1% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxViewportWarm/java/10MiB | 845 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -2.1% ns/op, allocs = | ✅ within (scale 0.96x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxViewportWarm/markdown/100KiB | 791 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -1.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxViewportWarm/markdown/10MiB | 784 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -2.2% ns/op, allocs = | ✅ within (scale 0.99x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeInLine/go/100KiB | 2.21 µs (not judged: CPU differs from the reference machine) | 2.47 KiB | 6 |  | +1.9% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxTypeInLine/go/10MiB | 2.33 µs (not judged: CPU differs from the reference machine) | 2.89 KiB | 10 |  | +1.6% ns/op, allocs = | ✅ within (scale 1.05x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeInLine/java/100KiB | 2.01 µs (not judged: CPU differs from the reference machine) | 2.47 KiB | 6 |  | -1.3% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxTypeInLine/java/10MiB | 2.83 µs (not judged: CPU differs from the reference machine) | 2.89 KiB | 10 |  | +33.3% ns/op, allocs = | ✅ within (scale 1.41x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeInLine/markdown/100KiB | 2.25 µs (not judged: CPU differs from the reference machine) | 2.47 KiB | 6 |  | +9.4% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxTypeInLine/markdown/10MiB | 2.17 µs (not judged: CPU differs from the reference machine) | 2.89 KiB | 10 |  | +3.5% ns/op, allocs = | ✅ within (scale 0.97x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeCatchUp/go/100KiB | 32.9 µs (not judged: CPU differs from the reference machine) | 3.02 KiB | 19 |  | +2.9% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxTypeCatchUp/go/10MiB | 40.2 µs (not judged: CPU differs from the reference machine) | 3.47 KiB | 23 |  | +8.1% ns/op, allocs = | ✅ within (scale 1.22x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeCatchUp/java/100KiB | 37.8 µs (not judged: CPU differs from the reference machine) | 3.03 KiB | 19 |  | +2.1% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxTypeCatchUp/java/10MiB | 30.5 µs (not judged: CPU differs from the reference machine) | 3.47 KiB | 23 |  | +3.9% ns/op, allocs = | ✅ within (scale 0.81x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeCatchUp/markdown/100KiB | 34.9 µs (not judged: CPU differs from the reference machine) | 4.73 KiB | 114 |  | +3.9% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxTypeCatchUp/markdown/10MiB | 29.4 µs (not judged: CPU differs from the reference machine) | 4.54 KiB | 83 |  | +1.9% ns/op, allocs = | ✅ within (scale 0.84x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxFullPass/go/100KiB | 1.04 ms (not judged: CPU differs from the reference machine) | 120 KiB | 599 | MB/s: 98.14 | +3.4% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxFullPass/java/100KiB | 1.05 ms (not judged: CPU differs from the reference machine) | 102 KiB | 573 | MB/s: 97.6 | +8.1% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxFullPass/markdown/100KiB | 579 µs (not judged: CPU differs from the reference machine) | 96.5 KiB | 1213 | MB/s: 176.9 | +8.0% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxFirstUse/go | 38.6 µs (not judged: CPU differs from the reference machine) | 78.3 KiB | 92 |  | +1.7% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxFirstUse/java | 42.4 µs (not judged: CPU differs from the reference machine) | 84.3 KiB | 93 |  | +5.9% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxFirstUse/markdown | 39.1 µs (not judged: CPU differs from the reference machine) | 74.9 KiB | 100 |  | +6.5% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxSemanticBuild/go/100KiB | 35.6 µs (not judged: CPU differs from the reference machine) | 35.4 KiB | 157 |  | +4.8% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxSemanticBuild/go/10MiB | 5.13 ms (not judged: CPU differs from the reference machine) | 3.38 MiB | 13853 |  | +7.7% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxSemanticBuild/longline/100KiB | 74 µs (not judged: CPU differs from the reference machine) | 608 KiB | 16 |  | +2.6% ns/op, allocs = | — not judged |
| BenchmarkEditorViewFrameJitter/idle | 10.8 µs | 16 B | 0 | gc-pause-max-ns: 0, max-cpu-ns: 65060, mutex-wait-ns: 0, over-25ms: 0, over-5ms: 0, sched-wait-over-1ms: 0, sched-wait-over-5ms: 0, seconds: 0.2291, worst-cpu-ns: 32210, worst-ns: 124700 | +9.1% ns/op, allocs = | — no budget |
| BenchmarkEditorViewFrameJitter/busy | 11.2 µs | 16 B | 0 | gc-pause-max-ns: 0, max-cpu-ns: 56230, mutex-wait-ns: 0, over-25ms: 0, over-5ms: 0, sched-wait-over-1ms: 0, sched-wait-over-5ms: 0, seconds: 0.2266, worst-cpu-ns: 39190, worst-ns: 96230 | +11.5% ns/op, allocs = | — no budget |
| BenchmarkEditorViewMinimapEdit/type/100KiB | 274 µs (not judged: CPU differs from the reference machine) | 3.2 KiB | 6 | minimap-px/op: 320000, minimap-rows/op: 373.5 | +6.8% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMinimapEdit/type/10MiB | 264 µs (not judged: CPU differs from the reference machine) | 3.86 KiB | 10 | minimap-px/op: 320000, minimap-rows/op: 377.5 | +3.2% ns/op, allocs = | ✅ within (scale 0.96x vs 100KiB <= 2x) |
| BenchmarkEditorViewMinimapEdit/enter/100KiB | 274 µs (not judged: CPU differs from the reference machine) | 3.2 KiB | 6 | minimap-px/op: 320000, minimap-rows/op: 372.5 | +5.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMinimapEdit/enter/10MiB | 268 µs (not judged: CPU differs from the reference machine) | 3.86 KiB | 10 | minimap-px/op: 320000, minimap-rows/op: 377.5 | +3.6% ns/op, allocs = | ✅ within (scale 0.98x vs 100KiB <= 2x) |
| BenchmarkEditorViewMinimapEdit/caret/100KiB | 13.3 µs (not judged: CPU differs from the reference machine) | 32 B | 0 | minimap-px/op: 0, minimap-rows/op: 0 | +5.8% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMinimapEdit/caret/10MiB | 12.5 µs (not judged: CPU differs from the reference machine) | 32 B | 0 | minimap-px/op: 0, minimap-rows/op: 0 | +9.2% ns/op, allocs = | ✅ within (scale 0.94x vs 100KiB <= 2x) |
| BenchmarkEditorViewPacedFrames/open-wrap/100KiB | 243 ms | 1.11 MiB | 3014 | dropped: 0, frames: 30, late-max-ns: 1452000, paint-max-ns: 773300, wake-max-ns: 1025000 | -0.4% ns/op, allocs +3 | — no budget |
| BenchmarkEditorViewPacedFrames/open-wrap/10MiB | 243 ms | 3.3 MiB | 3709 | dropped: 0, frames: 30, late-max-ns: 1236000, paint-max-ns: 391100, wake-max-ns: 1033000 | -0.3% ns/op, allocs -1 | — no budget |
| BenchmarkEditorViewPacedFrames/scroll/100KiB | 993 ms | 3.37 MiB | 10020 | dropped: 0, frames: 120, late-max-ns: 1745000, paint-max-ns: 934900, wake-max-ns: 1265000 | -0.1% ns/op, allocs -3 | — no budget |
| BenchmarkEditorViewPacedFrames/scroll/10MiB | 993 ms | 2.47 MiB | 1219 | dropped: 0, frames: 120, late-max-ns: 1556000, paint-max-ns: 602400, wake-max-ns: 1158000 | -0.1% ns/op, allocs +2 | — no budget |
| BenchmarkEditorViewPaint/plain/100KiB | 9.43 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.7% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/plain/10MiB | 8.29 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +1.1% ns/op, allocs = | ✅ within (scale 0.88x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/large-fold/100KiB | 16.4 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +1.9% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/large-fold/10MiB | 17.3 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +1.1% ns/op, allocs = | ✅ within (scale 1.05x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/go/100KiB | 12.7 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +2.2% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/go/10MiB | 10 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.3% ns/op, allocs = | ✅ within (scale 0.79x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/indent-guides/100KiB | 15.4 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.9% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/indent-guides/10MiB | 13.6 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.8% ns/op, allocs = | ✅ within (scale 0.88x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/java/100KiB | 13.6 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.1% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/java/10MiB | 10.4 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +3.3% ns/op, allocs = | ✅ within (scale 0.76x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/wrap/100KiB | 12.5 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +1.7% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/wrap/10MiB | 10.3 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.8% ns/op, allocs = | ✅ within (scale 0.82x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/minimap/100KiB | 12.7 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +1.3% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/minimap/10MiB | 10.2 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.2% ns/op, allocs = | ✅ within (scale 0.80x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/longline/100KiB | 3.58 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.9% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/longline/10MiB | 3.56 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.9% ns/op, allocs = | ✅ within (scale 0.99x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/longline-wrap/100KiB | 26.2 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +4.6% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/longline-wrap/10MiB | 28.9 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +1.4% ns/op, allocs = | ✅ within (scale 1.10x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/cjk/100KiB | 17 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +8.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/cjk/10MiB | 13.3 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +1.2% ns/op, allocs = | ✅ within (scale 0.78x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/mixed/100KiB | 16.7 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.8% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/mixed/10MiB | 18 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +2.3% ns/op, allocs = | ✅ within (scale 1.08x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/selection/100KiB | 12.6 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.1% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/selection/10MiB | 10.4 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +2.2% ns/op, allocs = | ✅ within (scale 0.82x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/markers/100KiB | 17.3 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +1.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/markers/10MiB | 14.2 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.6% ns/op, allocs = | ✅ within (scale 0.82x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/colors/100KiB | 13.3 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.9% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/colors/10MiB | 10.6 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.9% ns/op, allocs = | ✅ within (scale 0.80x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/gutter/100KiB | 14.7 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +4.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/gutter/10MiB | 11.6 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.3% ns/op, allocs = | ✅ within (scale 0.79x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewType/go/100KiB | 32.3 µs (not judged: CPU differs from the reference machine) | 2.78 KiB | 6 |  | +2.2% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewType/go/10MiB | 25.7 µs (not judged: CPU differs from the reference machine) | 3.2 KiB | 10 |  | +0.2% ns/op, allocs = | ✅ within (scale 0.79x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/longline/100KiB | 5.73 µs (not judged: CPU differs from the reference machine) | 1.84 KiB | 6 |  | +1.8% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewType/longline/10MiB | 6.64 µs (not judged: CPU differs from the reference machine) | 2.28 KiB | 10 |  | +6.9% ns/op, allocs = | ✅ within (scale 1.16x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/longline-wrap/100KiB | 37.5 µs (not judged: CPU differs from the reference machine) | 2.25 KiB | 8 |  | +9.1% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewType/longline-wrap/10MiB | 45 µs (not judged: CPU differs from the reference machine) | 2.87 KiB | 13 |  | +10.5% ns/op, allocs = | ✅ within (scale 1.20x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/minimap/100KiB | 264 µs (not judged: CPU differs from the reference machine) | 3.15 KiB | 6 |  | +3.9% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewType/minimap/10MiB | 259 µs (not judged: CPU differs from the reference machine) | 3.81 KiB | 10 |  | +3.3% ns/op, allocs = | ✅ within (scale 0.98x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/longline-wrap-minimap/100KiB | 366 µs (not judged: CPU differs from the reference machine) | 3.73 KiB | 20 |  | +3.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewType/longline-wrap-minimap/10MiB | 380 µs (not judged: CPU differs from the reference machine) | 4.63 KiB | 31 |  | +3.0% ns/op, allocs = | ✅ within (scale 1.04x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/colors/100KiB | 33.8 µs (not judged: CPU differs from the reference machine) | 2.78 KiB | 6 |  | +1.9% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewType/colors/10MiB | 29.4 µs (not judged: CPU differs from the reference machine) | 3.21 KiB | 10 |  | +5.5% ns/op, allocs = | ✅ within (scale 0.87x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/wrap/100KiB | 24.7 µs (not judged: CPU differs from the reference machine) | 2.77 KiB | 7 |  | +1.3% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewType/wrap/10MiB | 25.7 µs (not judged: CPU differs from the reference machine) | 3.2 KiB | 10 |  | +1.8% ns/op, allocs = | ✅ within (scale 1.04x vs 100KiB <= 2x) |
| BenchmarkEditorViewEnter/go/100KiB | 26.8 µs (not judged: CPU differs from the reference machine) | 2.76 KiB | 6 |  | +2.1% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewEnter/go/10MiB | 23.8 µs (not judged: CPU differs from the reference machine) | 3.19 KiB | 10 |  | +1.6% ns/op, allocs = | ✅ within (scale 0.89x vs 100KiB <= 2x) |
| BenchmarkEditorViewUndoRedo/go/100KiB | 32.2 µs (not judged: CPU differs from the reference machine) | 10 B | 0 |  | +0.8% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewUndoRedo/go/10MiB | 25.3 µs (not judged: CPU differs from the reference machine) | 8 B | 0 |  | +1.0% ns/op, allocs = | ✅ within (scale 0.79x vs 100KiB <= 2x) |
| BenchmarkEditorViewCaretMove/go/100KiB | 14.1 µs (not judged: CPU differs from the reference machine) | 32 B | 0 |  | +5.6% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewCaretMove/go/10MiB | 12.4 µs (not judged: CPU differs from the reference machine) | 32 B | 0 |  | +5.5% ns/op, allocs = | ✅ within (scale 0.88x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPageMove/go/100KiB | 14.7 µs (not judged: CPU differs from the reference machine) | 32 B | 0 |  | +8.3% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPageMove/go/10MiB | 13.8 µs (not judged: CPU differs from the reference machine) | 32 B | 0 |  | +5.9% ns/op, allocs = | ✅ within (scale 0.94x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewScroll/go/100KiB | 13.7 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +7.8% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewScroll/go/10MiB | 11 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +6.3% ns/op, allocs = | ✅ within (scale 0.80x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewScroll/large-fold/100KiB | 16.8 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +2.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewScroll/large-fold/10MiB | 18.3 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +3.2% ns/op, allocs = | ✅ within (scale 1.09x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaste/go/100KiB | 848 µs (not judged: CPU differs from the reference machine) | 1.09 MiB | 666 |  | +1.8% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPaste/go/10MiB | 900 µs (not judged: CPU differs from the reference machine) | 1.1 MiB | 727 |  | +4.7% ns/op, allocs = | ✅ within (scale 1.06x vs 100KiB <= 2x) |
| BenchmarkEditorViewOpen/go/100KiB | 80.5 µs (not judged: CPU differs from the reference machine) | 121 KiB | 515 |  | +7.5% ns/op, allocs = | — not judged |
| BenchmarkEditorViewOpen/go/10MiB | 76.7 µs (not judged: CPU differs from the reference machine) | 121 KiB | 514 |  | +2.1% ns/op, allocs = | ✅ within (scale 0.95x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/java/100KiB | 84.3 µs (not judged: CPU differs from the reference machine) | 121 KiB | 515 |  | +7.8% ns/op, allocs = | — not judged |
| BenchmarkEditorViewOpen/java/10MiB | 80.7 µs (not judged: CPU differs from the reference machine) | 121 KiB | 514 |  | +4.9% ns/op, allocs = | ✅ within (scale 0.96x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/json/100KiB | 65.3 µs (not judged: CPU differs from the reference machine) | 120 KiB | 515 |  | +4.3% ns/op, allocs = | — not judged |
| BenchmarkEditorViewOpen/json/10MiB | 70.3 µs (not judged: CPU differs from the reference machine) | 119 KiB | 514 |  | +11.2% ns/op, allocs = | ✅ within (scale 1.08x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/markdown/100KiB | 81.5 µs (not judged: CPU differs from the reference machine) | 125 KiB | 521 |  | +1.8% ns/op, allocs = | — not judged |
| BenchmarkEditorViewOpen/markdown/10MiB | 82.8 µs (not judged: CPU differs from the reference machine) | 125 KiB | 520 |  | +2.3% ns/op, allocs = | ✅ within (scale 1.02x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/log/100KiB | 97.3 µs (not judged: CPU differs from the reference machine) | 120 KiB | 512 |  | +6.0% ns/op, allocs = | — not judged |
| BenchmarkEditorViewOpen/log/10MiB | 97.2 µs (not judged: CPU differs from the reference machine) | 120 KiB | 512 |  | +4.5% ns/op, allocs = | ✅ within (scale 1.00x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/mixed/100KiB | 89.1 µs (not judged: CPU differs from the reference machine) | 122 KiB | 517 |  | +7.7% ns/op, allocs = | — not judged |
| BenchmarkEditorViewOpen/mixed/10MiB | 85 µs (not judged: CPU differs from the reference machine) | 122 KiB | 517 |  | +1.7% ns/op, allocs = | ✅ within (scale 0.95x vs 100KiB <= 4x) |
| BenchmarkEditorViewPrepareReload/go/100KiB | 107 µs (not judged: CPU differs from the reference machine) | 112 KiB | 69 | MB/s: 956 | +1.4% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/go/10MiB | 4.81 ms (not judged: CPU differs from the reference machine) | 11 MiB | 5907 | MB/s: 2179 | +2.2% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/java/100KiB | 98.7 µs (not judged: CPU differs from the reference machine) | 112 KiB | 69 | MB/s: 1038 | +0.0% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/java/10MiB | 4.86 ms (not judged: CPU differs from the reference machine) | 11 MiB | 5904 | MB/s: 2159 | +11.2% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/json/100KiB | 124 µs (not judged: CPU differs from the reference machine) | 112 KiB | 69 | MB/s: 827.1 | +7.1% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/json/10MiB | 12.8 ms (not judged: CPU differs from the reference machine) | 10.8 MiB | 5836 | MB/s: 821.6 | -16.1% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/markdown/100KiB | 71.9 µs (not judged: CPU differs from the reference machine) | 112 KiB | 70 | MB/s: 1426 | +0.9% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/markdown/10MiB | 3.15 ms (not judged: CPU differs from the reference machine) | 10.9 MiB | 5993 | MB/s: 3325 | +0.5% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/log/100KiB | 36.5 µs (not judged: CPU differs from the reference machine) | 112 KiB | 70 | MB/s: 2809 | -0.0% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/log/10MiB | 2.05 ms (not judged: CPU differs from the reference machine) | 10.9 MiB | 6007 | MB/s: 5124 | +0.1% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/mixed/100KiB | 62.3 µs (not judged: CPU differs from the reference machine) | 112 KiB | 70 | MB/s: 1645 | +4.3% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/mixed/10MiB | 3.17 ms (not judged: CPU differs from the reference machine) | 10.9 MiB | 6005 | MB/s: 3307 | +1.1% ns/op, allocs = | — not judged |
| BenchmarkEditorViewRewrap/go/100KiB | 54 µs (not judged: CPU differs from the reference machine) | 255 B | 15 |  | +1.2% ns/op, allocs = | — not judged |
| BenchmarkEditorViewRewrap/go/10MiB | 16 µs (not judged: CPU differs from the reference machine) | 152 B | 9 |  | +3.1% ns/op, allocs = | — not judged |
| BenchmarkEditorViewMemory/go/100KiB | 1.55 ms | 238 KiB | 623 | retained-B: 76 KiB, retained/text-byte: 0.7603 | +1.6% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/go/10MiB | 7.19 ms | 11.1 MiB | 6460 | retained-B: 902 KiB, retained/text-byte: 0.08804 | +12.1% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/json/100KiB | 1.52 ms | 237 KiB | 623 | retained-B: 76 KiB, retained/text-byte: 0.7594 | +1.6% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/json/10MiB | 14.3 ms | 10.9 MiB | 6389 | retained-B: 710 KiB, retained/text-byte: 0.06934 | -12.9% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/markdown/100KiB | 1.54 ms | 243 KiB | 630 | retained-B: 78.4 KiB, retained/text-byte: 0.783 | +4.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/markdown/10MiB | 4.9 ms | 11 MiB | 6552 | retained-B: 836 KiB, retained/text-byte: 0.08162 | +1.6% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/mixed/100KiB | 1.5 ms | 240 KiB | 626 | retained-B: 76.8 KiB, retained/text-byte: 0.7674 | +2.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/mixed/10MiB | 4.92 ms | 11 MiB | 6561 | retained-B: 803 KiB, retained/text-byte: 0.07842 | +1.2% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-typing-minimap-off/100KiB | 7.42 ms | 909 KiB | 2792 | edit-delta-B/doc: 188800, retained-B: 359 KiB, retained/text-byte: 3.59 | +1.2% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-typing-minimap-on/100KiB | 67.3 ms | 3.5 MiB | 2810 | edit-delta-B/doc: 1479000, retained-B: 1.61 MiB, retained/text-byte: 16.48 | +6.3% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-replace-minimap-off/100KiB | 2.9 ms | 2.76 MiB | 1230 | edit-delta-B/doc: 920900, retained-B: 974 KiB, retained/text-byte: 9.736 | +0.2% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-replace-minimap-on/100KiB | 4.98 ms | 5.44 MiB | 1263 | edit-delta-B/doc: 2236000, retained-B: 2.26 MiB, retained/text-byte: 23.13 | +0.9% ns/op, allocs = | ⚠️ over: retained-B 2.26 MiB > 2.15 MiB (+5%) |
| BenchmarkEditorViewMemory/history-branch-minimap-off/100KiB | 2.62 ms | 1.51 MiB | 953 | edit-delta-B/doc: 353500, retained-B: 522 KiB, retained/text-byte: 5.22 | +2.2% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-branch-minimap-on/100KiB | 4.25 ms | 4.17 MiB | 984 | edit-delta-B/doc: 1662000, retained-B: 1.81 MiB, retained/text-byte: 18.55 | +1.1% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-undo-redo-minimap-off/100KiB | 2.66 ms | 1.5 MiB | 936 | edit-delta-B/doc: 464000, retained-B: 528 KiB, retained/text-byte: 5.275 | +1.9% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-undo-redo-minimap-on/100KiB | 4.56 ms | 4.18 MiB | 969 | edit-delta-B/doc: 1778000, retained-B: 1.82 MiB, retained/text-byte: 18.66 | +1.7% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-close-multiple-minimap-off/100KiB | 4.4 ms | 2.6 MiB | 2286 | after-close-B: 27.2 B, edit-delta-B/doc: 232900, retained-B: 373 KiB, retained/text-byte: 3.729 | +16.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-close-multiple-minimap-on/100KiB | 6.4 ms | 10.5 MiB | 2349 | after-close-B: 42.7 B, edit-delta-B/doc: 1533000, retained-B: 2.48 MiB, retained/text-byte: 25.36 | +5.6% ns/op, allocs = | ⚠️ over: retained-B 2.48 MiB > 2.15 MiB (+15%) |
| BenchmarkEditorViewMemory/history-typing-minimap-off/10MiB | 15.1 ms | 11.9 MiB | 9714 | edit-delta-B/doc: 220000, retained-B: 10.4 MiB, retained/text-byte: 1.043 | +11.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-typing-minimap-on/10MiB | 73.8 ms | 14.5 MiB | 9732 | edit-delta-B/doc: 1511000, retained-B: 9.05 MiB, retained/text-byte: 0.9048 | +8.5% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-replace-minimap-off/10MiB | 93.1 ms | 258 MiB | 53683 | edit-delta-B/doc: 44650000, retained-B: 43.5 MiB, retained/text-byte: 4.346 | +8.1% ns/op, allocs = | ⚠️ over: retained-B 43.5 MiB > 17 MiB (+156%) |
| BenchmarkEditorViewMemory/history-replace-minimap-on/10MiB | 90.7 ms | 260 MiB | 53716 | edit-delta-B/doc: 45960000, retained-B: 44.8 MiB, retained/text-byte: 4.477 | +1.6% ns/op, allocs = | ⚠️ over: retained-B 44.8 MiB > 17 MiB (+163%) |
| BenchmarkEditorViewMemory/history-branch-minimap-off/10MiB | 47.9 ms | 134 MiB | 30111 | edit-delta-B/doc: 33490000, retained-B: 40.8 MiB, retained/text-byte: 4.082 | +0.6% ns/op, allocs = | ⚠️ over: retained-B 40.8 MiB > 17 MiB (+140%) |
| BenchmarkEditorViewMemory/history-branch-minimap-on/10MiB | 50.6 ms | 137 MiB | 30142 | edit-delta-B/doc: 34800000, retained-B: 41.6 MiB, retained/text-byte: 4.163 | +2.6% ns/op, allocs = | ⚠️ over: retained-B 41.6 MiB > 17 MiB (+145%) |
| BenchmarkEditorViewMemory/history-undo-redo-minimap-off/10MiB | 52.7 ms | 134 MiB | 30087 | edit-delta-B/doc: 44640000, retained-B: 43.5 MiB, retained/text-byte: 4.345 | +7.8% ns/op, allocs +1 | ⚠️ over: retained-B 43.5 MiB > 17 MiB (+156%) |
| BenchmarkEditorViewMemory/history-undo-redo-minimap-on/10MiB | 51.8 ms | 137 MiB | 30119 | edit-delta-B/doc: 45960000, retained-B: 44.8 MiB, retained/text-byte: 4.476 | +2.8% ns/op, allocs = | ⚠️ over: retained-B 44.8 MiB > 17 MiB (+163%) |
| BenchmarkEditorViewMemory/history-close-multiple-minimap-off/10MiB | 80 ms | 218 MiB | 54792 | after-close-B: 768 B, edit-delta-B/doc: 22320000, retained-B: 28.8 MiB, retained/text-byte: 2.884 | +2.1% ns/op, allocs +12 | ⚠️ over: retained-B 28.8 MiB > 17 MiB (+70%) |
| BenchmarkEditorViewMemory/history-close-multiple-minimap-on/10MiB | 86.7 ms | 226 MiB | 54855 | after-close-B: 768 B, edit-delta-B/doc: 23620000, retained-B: 31 MiB, retained/text-byte: 3.095 | +5.8% ns/op, allocs +6 | ⚠️ over: retained-B 31 MiB > 17 MiB (+82%) |
| BenchmarkEditorViewReload/go/100KiB | 133 ns (not judged: CPU differs from the reference machine) | 229 B | 0 |  | +6.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewReload/go/10MiB | 163 ns (not judged: CPU differs from the reference machine) | 229 B | 0 |  | +6.4% ns/op, allocs = | ✅ within (scale 1.23x vs 100KiB <= 2x) |
| BenchmarkEditorViewWrapSettle/100KiB | 254 µs | 199 KiB | 626 | frames: 1, gc-pause-max-ns: 168900, max-cpu-ns: 399800, mutex-wait-ns: 475300, over-25ms: 0, over-5ms: 0, sched-wait-over-1ms: 0, sched-wait-over-5ms: 0, worst-cpu-ns: 374200, worst-ns: 505300 | +0.6% ns/op, allocs -1 | — no budget |
| BenchmarkEditorViewWrapSettle/10MiB | 20.4 ms | 2.51 MiB | 2193 | frames: 1131, gc-pause-max-ns: 0, max-cpu-ns: 202100, mutex-wait-ns: 81340, over-25ms: 0, over-5ms: 0, sched-wait-over-1ms: 0, sched-wait-over-5ms: 0, worst-cpu-ns: 199600, worst-ns: 224800 | +13.1% ns/op, allocs +1 | — no budget |
| BenchmarkEditorViewWorstFrame/open-wrap/100KiB | 318 µs | 198 KiB | 627 | p99-ns: 303700, worst-ns: 434000 | +3.5% ns/op, allocs -1 | — no budget |
| BenchmarkEditorViewWorstFrame/open-wrap/10MiB | 2.58 ms | 279 KiB | 616 | p99-ns: 172200, worst-ns: 172200 | +1.2% ns/op, allocs = | — no budget |
| BenchmarkEditorViewWorstFrame/resize-wrap/100KiB | 154 µs | 637 B | 30 | p99-ns: 205900, worst-ns: 249100 | +2.8% ns/op, allocs = | — no budget |
| BenchmarkEditorViewWorstFrame/resize-wrap/10MiB | 38.9 µs | 621 B | 30 | p99-ns: 46310, worst-ns: 60540 | +0.6% ns/op, allocs = | — no budget |
| BenchmarkEditorViewWorstFrame/jump-wrap/100KiB | 43.8 µs | 5.24 KiB | 78 | p99-ns: 61380, worst-ns: 236700 | +1.0% ns/op, allocs -1 | — no budget |
| BenchmarkEditorViewWorstFrame/jump-wrap/10MiB | 37.7 µs | 6.81 KiB | 70 | p99-ns: 60540, worst-ns: 149400 | +1.4% ns/op, allocs +1 | — no budget |
| BenchmarkEditorViewWorstFrame/jump/100KiB | 39.5 µs | 2.08 KiB | 15 | p99-ns: 53420, worst-ns: 173000 | +1.8% ns/op, allocs = | — no budget |
| BenchmarkEditorViewWorstFrame/jump/10MiB | 29.7 µs | 2.74 KiB | 14 | p99-ns: 41710, worst-ns: 96460 | +4.8% ns/op, allocs = | — no budget |
| BenchmarkEditorViewWorstFrame/fold/100KiB | 33.5 µs | 4.01 KiB | 37 | p99-ns: 49830, worst-ns: 163800 | -0.7% ns/op, allocs -2 | — no budget |
| BenchmarkEditorViewWorstFrame/fold/10MiB | 26.2 µs | 3.73 KiB | 30 | p99-ns: 44270, worst-ns: 98170 | +0.4% ns/op, allocs = | — no budget |

This report never fails the build; overruns are findings to fix or to justify in the PR.

