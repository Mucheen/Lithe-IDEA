189 of 189 benchmarks have a base result
REGRESSION BenchmarkEditorViewPacedFrames/scroll/100KiB: 10024 allocs/op, was 10022
REGRESSION BenchmarkEditorViewWrapSettle/10MiB: 2208 allocs/op, was 2195
REGRESSION BenchmarkEditorViewWorstFrame/open-wrap/100KiB: 628 allocs/op, was 627
REGRESSION BenchmarkEditorViewWorstFrame/open-wrap/10MiB: 4848009 ns/op, 82% above the median 2662933 of the last 1 runs
REGRESSION BenchmarkEditorViewWorstFrame/open-wrap/10MiB: 618 allocs/op, was 617
REGRESSION BenchmarkEditorViewWorstFrame/jump-wrap/100KiB: 85 allocs/op, was 82
REGRESSION BenchmarkEditorViewWorstFrame/jump-wrap/10MiB: 72 allocs/op, was 70
REGRESSION BenchmarkEditorViewWorstFrame/fold/100KiB: 43 allocs/op, was 40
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
| BenchmarkEditorRopeBuild/go/100KiB | 16 µs (not judged: CPU differs from the reference machine) | 112 KiB | 69 | MB/s: 6419 | -1.4% ns/op, allocs = | — not judged |
| BenchmarkEditorRopeBuild/go/10MiB | 1.2 ms (not judged: CPU differs from the reference machine) | 10.8 MiB | 5897 | MB/s: 8714 | -4.7% ns/op, allocs = | — not judged |
| BenchmarkEditorRopeTypePair/go/100KiB | 359 ns (not judged: CPU differs from the reference machine) | 2.47 KiB | 6 |  | -2.2% ns/op, allocs = | ✅ within |
| BenchmarkEditorRopeTypePair/go/10MiB | 510 ns (not judged: CPU differs from the reference machine) | 2.91 KiB | 10 |  | -0.7% ns/op, allocs = | ✅ within (scale 1.42x vs 100KiB <= 2x) |
| BenchmarkEditorRopeLineStart/go/100KiB | 499 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.6% ns/op, allocs = | ✅ within |
| BenchmarkEditorRopeLineStart/go/10MiB | 658 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +1.6% ns/op, allocs = | ✅ within (scale 1.32x vs 100KiB <= 2x) |
| BenchmarkEditorRopeLineOf/go/100KiB | 51.3 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +6.2% ns/op, allocs = | ✅ within |
| BenchmarkEditorRopeLineOf/go/10MiB | 85.9 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +3.9% ns/op, allocs = | ✅ within (scale 1.67x vs 100KiB <= 2x) |
| BenchmarkEditorRopeViewportLines/go/100KiB | 48.7 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.7% ns/op, allocs = | ✅ within |
| BenchmarkEditorRopeViewportLines/go/10MiB | 74 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.4% ns/op, allocs = | ✅ within (scale 1.52x vs 100KiB <= 2x) |
| BenchmarkEditorRopeBytes/go/100KiB | 6.52 µs (not judged: CPU differs from the reference machine) | 104 KiB | 1 | MB/s: 15720 | -1.3% ns/op, allocs = | — not judged |
| BenchmarkEditorRopeBytes/go/10MiB | 670 µs (not judged: CPU differs from the reference machine) | 10 MiB | 1 | MB/s: 15650 | -3.7% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxCandidates/go/100KiB | 137 µs (not judged: CPU differs from the reference machine) | 17.6 KiB | 54 |  | -2.3% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxCandidates/go/1MiB | 137 µs (not judged: CPU differs from the reference machine) | 18 KiB | 58 |  | -1.7% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxCandidates/java/100KiB | 128 µs (not judged: CPU differs from the reference machine) | 16.8 KiB | 58 |  | -1.9% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxCandidates/java/1MiB | 130 µs (not judged: CPU differs from the reference machine) | 17.2 KiB | 62 |  | -1.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxCandidates/markdown/100KiB | 128 µs (not judged: CPU differs from the reference machine) | 10.8 KiB | 170 |  | -1.9% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxCandidates/markdown/1MiB | 127 µs (not judged: CPU differs from the reference machine) | 11.2 KiB | 174 |  | -2.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxViewportCold/go/100KiB | 132 µs (not judged: CPU differs from the reference machine) | 90.1 KiB | 81 |  | -2.2% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxViewportCold/go/10MiB | 148 µs (not judged: CPU differs from the reference machine) | 109 KiB | 84 |  | -0.4% ns/op, allocs = | ✅ within (scale 1.12x vs 100KiB <= 2x) |
| BenchmarkEditorSyntaxViewportCold/java/100KiB | 154 µs (not judged: CPU differs from the reference machine) | 109 KiB | 83 |  | -1.8% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxViewportCold/java/10MiB | 144 µs (not judged: CPU differs from the reference machine) | 93.3 KiB | 81 |  | -1.4% ns/op, allocs = | ✅ within (scale 0.93x vs 100KiB <= 2x) |
| BenchmarkEditorSyntaxViewportCold/markdown/100KiB | 136 µs (not judged: CPU differs from the reference machine) | 108 KiB | 224 |  | -2.7% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxViewportCold/markdown/10MiB | 120 µs (not judged: CPU differs from the reference machine) | 99.5 KiB | 166 |  | -2.5% ns/op, allocs = | ✅ within (scale 0.89x vs 100KiB <= 2x) |
| BenchmarkEditorSyntaxViewportWarm/go/100KiB | 1.66 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +1.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxViewportWarm/go/10MiB | 1.81 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +4.1% ns/op, allocs = | ✅ within (scale 1.09x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxViewportWarm/java/100KiB | 1.75 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +4.6% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxViewportWarm/java/10MiB | 1.62 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -1.3% ns/op, allocs = | ✅ within (scale 0.93x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxViewportWarm/markdown/100KiB | 1.53 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +2.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxViewportWarm/markdown/10MiB | 1.53 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.9% ns/op, allocs = | ✅ within (scale 1.00x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeInLine/go/100KiB | 4.23 µs (not judged: CPU differs from the reference machine) | 2.47 KiB | 6 |  | -1.9% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxTypeInLine/go/10MiB | 4.49 µs (not judged: CPU differs from the reference machine) | 2.89 KiB | 10 |  | -1.6% ns/op, allocs = | ✅ within (scale 1.06x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeInLine/java/100KiB | 3.96 µs (not judged: CPU differs from the reference machine) | 2.47 KiB | 6 |  | -0.9% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxTypeInLine/java/10MiB | 4.23 µs (not judged: CPU differs from the reference machine) | 2.89 KiB | 10 |  | -0.5% ns/op, allocs = | ✅ within (scale 1.07x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeInLine/markdown/100KiB | 4.05 µs (not judged: CPU differs from the reference machine) | 2.47 KiB | 6 |  | +0.2% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxTypeInLine/markdown/10MiB | 4.25 µs (not judged: CPU differs from the reference machine) | 2.89 KiB | 10 |  | -0.3% ns/op, allocs = | ✅ within (scale 1.05x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeCatchUp/go/100KiB | 61.7 µs (not judged: CPU differs from the reference machine) | 3.02 KiB | 19 |  | -1.0% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxTypeCatchUp/go/10MiB | 71.2 µs (not judged: CPU differs from the reference machine) | 3.49 KiB | 23 |  | +0.6% ns/op, allocs = | ✅ within (scale 1.15x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeCatchUp/java/100KiB | 69.2 µs (not judged: CPU differs from the reference machine) | 3.05 KiB | 19 |  | -1.6% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxTypeCatchUp/java/10MiB | 56.9 µs (not judged: CPU differs from the reference machine) | 3.48 KiB | 23 |  | +0.4% ns/op, allocs = | ✅ within (scale 0.82x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeCatchUp/markdown/100KiB | 64 µs (not judged: CPU differs from the reference machine) | 4.73 KiB | 114 |  | -0.9% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxTypeCatchUp/markdown/10MiB | 55.4 µs (not judged: CPU differs from the reference machine) | 4.54 KiB | 83 |  | -0.5% ns/op, allocs = | ✅ within (scale 0.87x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxFullPass/go/100KiB | 1.96 ms (not judged: CPU differs from the reference machine) | 120 KiB | 599 | MB/s: 52.19 | -0.9% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxFullPass/java/100KiB | 1.89 ms (not judged: CPU differs from the reference machine) | 102 KiB | 573 | MB/s: 54.24 | -0.9% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxFullPass/markdown/100KiB | 1.03 ms (not judged: CPU differs from the reference machine) | 96.5 KiB | 1213 | MB/s: 100 | -1.3% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxFirstUse/go | 76.7 µs (not judged: CPU differs from the reference machine) | 78.3 KiB | 92 |  | -0.3% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxFirstUse/java | 81.1 µs (not judged: CPU differs from the reference machine) | 84.3 KiB | 93 |  | -1.4% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxFirstUse/markdown | 72.8 µs (not judged: CPU differs from the reference machine) | 74.9 KiB | 100 |  | -1.5% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxSemanticBuild/go/100KiB | 67.8 µs (not judged: CPU differs from the reference machine) | 35.4 KiB | 157 |  | +1.5% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxSemanticBuild/go/10MiB | 9.52 ms (not judged: CPU differs from the reference machine) | 3.38 MiB | 13853 |  | +0.6% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxSemanticBuild/longline/100KiB | 145 µs (not judged: CPU differs from the reference machine) | 608 KiB | 16 |  | -1.9% ns/op, allocs = | — not judged |
| BenchmarkEditorViewFrameJitter/idle | 19.3 µs | 16 B | 0 | gc-pause-max-ns: 0, max-cpu-ns: 57520, mutex-wait-ns: 0, over-25ms: 0, over-5ms: 0, sched-wait-over-1ms: 0, sched-wait-over-5ms: 0, seconds: 0.2326, worst-cpu-ns: 57520, worst-ns: 72080 | -0.6% ns/op, allocs = | — no budget |
| BenchmarkEditorViewFrameJitter/busy | 19.3 µs | 16 B | 0 | gc-pause-max-ns: 0, max-cpu-ns: 44080, mutex-wait-ns: 0, over-25ms: 0, over-5ms: 0, sched-wait-over-1ms: 0, sched-wait-over-5ms: 0, seconds: 0.2326, worst-cpu-ns: 42420, worst-ns: 50190 | -1.4% ns/op, allocs = | — no budget |
| BenchmarkEditorViewMinimapEdit/type/100KiB | 503 µs (not judged: CPU differs from the reference machine) | 3.36 KiB | 6 | minimap-px/op: 320000, minimap-rows/op: 373.5 | -0.7% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMinimapEdit/type/10MiB | 499 µs (not judged: CPU differs from the reference machine) | 4.01 KiB | 10 | minimap-px/op: 320000, minimap-rows/op: 377.5 | -0.6% ns/op, allocs = | ✅ within (scale 0.99x vs 100KiB <= 2x) |
| BenchmarkEditorViewMinimapEdit/enter/100KiB | 502 µs (not judged: CPU differs from the reference machine) | 3.37 KiB | 6 | minimap-px/op: 320000, minimap-rows/op: 372.5 | -1.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMinimapEdit/enter/10MiB | 504 µs (not judged: CPU differs from the reference machine) | 4.01 KiB | 10 | minimap-px/op: 320000, minimap-rows/op: 377.5 | -0.7% ns/op, allocs = | ✅ within (scale 1.00x vs 100KiB <= 2x) |
| BenchmarkEditorViewMinimapEdit/caret/100KiB | 24.2 µs (not judged: CPU differs from the reference machine) | 32 B | 0 | minimap-px/op: 0, minimap-rows/op: 0 | -0.9% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMinimapEdit/caret/10MiB | 22.5 µs (not judged: CPU differs from the reference machine) | 32 B | 0 | minimap-px/op: 0, minimap-rows/op: 0 | -0.5% ns/op, allocs = | ✅ within (scale 0.93x vs 100KiB <= 2x) |
| BenchmarkEditorViewPacedFrames/open-wrap/100KiB | 243 ms | 1.11 MiB | 2994 | dropped: 0, frames: 30, late-max-ns: 2323000, paint-max-ns: 927500, wake-max-ns: 2009000 | +0.3% ns/op, allocs -34 | — no budget |
| BenchmarkEditorViewPacedFrames/open-wrap/10MiB | 244 ms | 3.3 MiB | 3691 | dropped: 0, frames: 30, late-max-ns: 2186000, paint-max-ns: 376500, wake-max-ns: 2013000 | +0.3% ns/op, allocs -18 | — no budget |
| BenchmarkEditorViewPacedFrames/scroll/100KiB | 994 ms | 3.37 MiB | 10018 | dropped: 0, frames: 120, late-max-ns: 2335000, paint-max-ns: 671100, wake-max-ns: 2026000 | +0.1% ns/op, allocs +2 | — no budget |
| BenchmarkEditorViewPacedFrames/scroll/10MiB | 993 ms | 2.46 MiB | 1215 | dropped: 0, frames: 120, late-max-ns: 2393000, paint-max-ns: 604800, wake-max-ns: 2025000 | +0.1% ns/op, allocs -9 | — no budget |
| BenchmarkEditorViewPaint/plain/100KiB | 18.5 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +1.2% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/plain/10MiB | 15.9 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.4% ns/op, allocs = | ✅ within (scale 0.86x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/large-fold/100KiB | 31.2 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -1.8% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/large-fold/10MiB | 33.3 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -1.5% ns/op, allocs = | ✅ within (scale 1.07x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/go/100KiB | 24.1 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.1% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/go/10MiB | 19.4 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.1% ns/op, allocs = | ✅ within (scale 0.81x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/indent-guides/100KiB | 29.9 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.7% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/indent-guides/10MiB | 26.1 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.8% ns/op, allocs = | ✅ within (scale 0.87x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/java/100KiB | 26.3 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.7% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/java/10MiB | 19.6 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.0% ns/op, allocs = | ✅ within (scale 0.74x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/wrap/100KiB | 24.1 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/wrap/10MiB | 19.8 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.4% ns/op, allocs = | ✅ within (scale 0.82x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/minimap/100KiB | 24.3 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.1% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/minimap/10MiB | 19.6 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.4% ns/op, allocs = | ✅ within (scale 0.81x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/longline/100KiB | 6.87 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.6% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/longline/10MiB | 6.88 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.5% ns/op, allocs = | ✅ within (scale 1.00x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/longline-wrap/100KiB | 48.4 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.9% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/longline-wrap/10MiB | 55.5 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.5% ns/op, allocs = | ✅ within (scale 1.15x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/cjk/100KiB | 30.6 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.8% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/cjk/10MiB | 25.6 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.9% ns/op, allocs = | ✅ within (scale 0.84x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/mixed/100KiB | 32.1 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.8% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/mixed/10MiB | 34.1 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.8% ns/op, allocs = | ✅ within (scale 1.06x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/selection/100KiB | 24.4 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/selection/10MiB | 19.7 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.5% ns/op, allocs = | ✅ within (scale 0.81x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/markers/100KiB | 33.5 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.1% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/markers/10MiB | 27.5 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.6% ns/op, allocs = | ✅ within (scale 0.82x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/colors/100KiB | 25.6 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.7% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/colors/10MiB | 20.4 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.4% ns/op, allocs = | ✅ within (scale 0.80x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/gutter/100KiB | 27.5 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/gutter/10MiB | 22.3 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -1.3% ns/op, allocs = | ✅ within (scale 0.81x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewType/go/100KiB | 61.5 µs (not judged: CPU differs from the reference machine) | 2.86 KiB | 6 |  | -0.8% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewType/go/10MiB | 49.9 µs (not judged: CPU differs from the reference machine) | 3.25 KiB | 10 |  | -0.9% ns/op, allocs = | ✅ within (scale 0.81x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/longline/100KiB | 11.2 µs (not judged: CPU differs from the reference machine) | 1.87 KiB | 6 |  | +0.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewType/longline/10MiB | 12.6 µs (not judged: CPU differs from the reference machine) | 2.31 KiB | 10 |  | +1.1% ns/op, allocs = | ✅ within (scale 1.13x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/longline-wrap/100KiB | 67.1 µs (not judged: CPU differs from the reference machine) | 2.31 KiB | 8 |  | -1.2% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewType/longline-wrap/10MiB | 79.7 µs (not judged: CPU differs from the reference machine) | 2.93 KiB | 13 |  | -0.8% ns/op, allocs = | ✅ within (scale 1.19x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/minimap/100KiB | 495 µs (not judged: CPU differs from the reference machine) | 3.27 KiB | 6 |  | -1.7% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewType/minimap/10MiB | 488 µs (not judged: CPU differs from the reference machine) | 3.9 KiB | 10 |  | -0.8% ns/op, allocs = | ✅ within (scale 0.99x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/longline-wrap-minimap/100KiB | 692 µs (not judged: CPU differs from the reference machine) | 3.81 KiB | 20 |  | -0.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewType/longline-wrap-minimap/10MiB | 714 µs (not judged: CPU differs from the reference machine) | 4.71 KiB | 31 |  | -0.4% ns/op, allocs = | ✅ within (scale 1.03x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/colors/100KiB | 64.6 µs (not judged: CPU differs from the reference machine) | 2.86 KiB | 6 |  | -1.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewType/colors/10MiB | 54.8 µs (not judged: CPU differs from the reference machine) | 3.29 KiB | 10 |  | +0.0% ns/op, allocs = | ✅ within (scale 0.85x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/wrap/100KiB | 47.8 µs (not judged: CPU differs from the reference machine) | 2.84 KiB | 7 |  | -0.5% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewType/wrap/10MiB | 49.1 µs (not judged: CPU differs from the reference machine) | 3.27 KiB | 10 |  | -0.9% ns/op, allocs = | ✅ within (scale 1.03x vs 100KiB <= 2x) |
| BenchmarkEditorViewEnter/go/100KiB | 51.3 µs (not judged: CPU differs from the reference machine) | 2.82 KiB | 6 |  | -0.7% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewEnter/go/10MiB | 45.9 µs (not judged: CPU differs from the reference machine) | 3.24 KiB | 10 |  | -1.0% ns/op, allocs = | ✅ within (scale 0.89x vs 100KiB <= 2x) |
| BenchmarkEditorViewUndoRedo/go/100KiB | 61.5 µs (not judged: CPU differs from the reference machine) | 20 B | 0 |  | -1.3% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewUndoRedo/go/10MiB | 48.6 µs (not judged: CPU differs from the reference machine) | 16 B | 0 |  | -1.0% ns/op, allocs = | ✅ within (scale 0.79x vs 100KiB <= 2x) |
| BenchmarkEditorViewCaretMove/go/100KiB | 25.7 µs (not judged: CPU differs from the reference machine) | 32 B | 0 |  | -0.8% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewCaretMove/go/10MiB | 23 µs (not judged: CPU differs from the reference machine) | 32 B | 0 |  | +0.4% ns/op, allocs = | ✅ within (scale 0.89x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPageMove/go/100KiB | 26 µs (not judged: CPU differs from the reference machine) | 32 B | 0 |  | -1.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPageMove/go/10MiB | 25.1 µs (not judged: CPU differs from the reference machine) | 32 B | 0 |  | -0.9% ns/op, allocs = | ✅ within (scale 0.97x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewScroll/go/100KiB | 24.7 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewScroll/go/10MiB | 20.1 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.7% ns/op, allocs = | ✅ within (scale 0.81x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewScroll/large-fold/100KiB | 32.1 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.5% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewScroll/large-fold/10MiB | 34.2 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -1.7% ns/op, allocs = | ✅ within (scale 1.07x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaste/go/100KiB | 1.64 ms (not judged: CPU differs from the reference machine) | 1.09 MiB | 666 |  | -1.7% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPaste/go/10MiB | 1.69 ms (not judged: CPU differs from the reference machine) | 1.1 MiB | 727 |  | -1.6% ns/op, allocs = | ✅ within (scale 1.03x vs 100KiB <= 2x) |
| BenchmarkEditorViewOpen/go/100KiB | 149 µs (not judged: CPU differs from the reference machine) | 121 KiB | 515 |  | -0.1% ns/op, allocs = | — not judged |
| BenchmarkEditorViewOpen/go/10MiB | 149 µs (not judged: CPU differs from the reference machine) | 121 KiB | 514 |  | -1.5% ns/op, allocs = | ✅ within (scale 1.00x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/java/100KiB | 152 µs (not judged: CPU differs from the reference machine) | 121 KiB | 515 |  | -0.8% ns/op, allocs = | — not judged |
| BenchmarkEditorViewOpen/java/10MiB | 153 µs (not judged: CPU differs from the reference machine) | 121 KiB | 514 |  | -0.8% ns/op, allocs = | ✅ within (scale 1.01x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/json/100KiB | 125 µs (not judged: CPU differs from the reference machine) | 120 KiB | 515 |  | -1.0% ns/op, allocs = | — not judged |
| BenchmarkEditorViewOpen/json/10MiB | 126 µs (not judged: CPU differs from the reference machine) | 119 KiB | 514 |  | -2.1% ns/op, allocs = | ✅ within (scale 1.00x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/markdown/100KiB | 159 µs (not judged: CPU differs from the reference machine) | 125 KiB | 521 |  | -0.5% ns/op, allocs = | — not judged |
| BenchmarkEditorViewOpen/markdown/10MiB | 162 µs (not judged: CPU differs from the reference machine) | 125 KiB | 520 |  | -0.1% ns/op, allocs = | ✅ within (scale 1.01x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/log/100KiB | 183 µs (not judged: CPU differs from the reference machine) | 120 KiB | 512 |  | -0.3% ns/op, allocs = | — not judged |
| BenchmarkEditorViewOpen/log/10MiB | 183 µs (not judged: CPU differs from the reference machine) | 120 KiB | 512 |  | -2.7% ns/op, allocs = | ✅ within (scale 1.00x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/mixed/100KiB | 164 µs (not judged: CPU differs from the reference machine) | 122 KiB | 517 |  | -0.6% ns/op, allocs = | — not judged |
| BenchmarkEditorViewOpen/mixed/10MiB | 165 µs (not judged: CPU differs from the reference machine) | 122 KiB | 517 |  | -0.6% ns/op, allocs = | ✅ within (scale 1.01x vs 100KiB <= 4x) |
| BenchmarkEditorViewPrepareReload/go/100KiB | 207 µs (not judged: CPU differs from the reference machine) | 112 KiB | 69 | MB/s: 493.8 | -0.9% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/go/10MiB | 8.96 ms (not judged: CPU differs from the reference machine) | 11 MiB | 5907 | MB/s: 1171 | -0.7% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/java/100KiB | 192 µs (not judged: CPU differs from the reference machine) | 112 KiB | 69 | MB/s: 533.6 | -0.6% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/java/10MiB | 8.32 ms (not judged: CPU differs from the reference machine) | 11 MiB | 5904 | MB/s: 1261 | -2.2% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/json/100KiB | 225 µs (not judged: CPU differs from the reference machine) | 112 KiB | 69 | MB/s: 455 | -0.4% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/json/10MiB | 23.7 ms (not judged: CPU differs from the reference machine) | 10.8 MiB | 5836 | MB/s: 442.2 | +0.2% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/markdown/100KiB | 140 µs (not judged: CPU differs from the reference machine) | 112 KiB | 70 | MB/s: 732.1 | -2.3% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/markdown/10MiB | 5.93 ms (not judged: CPU differs from the reference machine) | 10.9 MiB | 5993 | MB/s: 1767 | -2.1% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/log/100KiB | 71.1 µs (not judged: CPU differs from the reference machine) | 112 KiB | 70 | MB/s: 1441 | -2.9% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/log/10MiB | 3.88 ms (not judged: CPU differs from the reference machine) | 10.9 MiB | 6007 | MB/s: 2705 | -3.6% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/mixed/100KiB | 116 µs (not judged: CPU differs from the reference machine) | 112 KiB | 70 | MB/s: 879.8 | -5.1% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/mixed/10MiB | 5.94 ms (not judged: CPU differs from the reference machine) | 10.9 MiB | 6005 | MB/s: 1765 | -2.4% ns/op, allocs = | — not judged |
| BenchmarkEditorViewRewrap/go/100KiB | 105 µs (not judged: CPU differs from the reference machine) | 255 B | 15 |  | +0.7% ns/op, allocs = | — not judged |
| BenchmarkEditorViewRewrap/go/10MiB | 30.5 µs (not judged: CPU differs from the reference machine) | 152 B | 9 |  | +0.8% ns/op, allocs = | — not judged |
| BenchmarkEditorViewMemory/go/100KiB | 2.68 ms | 238 KiB | 623 | retained-B: 76 KiB, retained/text-byte: 0.7603 | -1.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/go/10MiB | 12 ms | 11.1 MiB | 6460 | retained-B: 902 KiB, retained/text-byte: 0.08804 | -3.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/json/100KiB | 2.63 ms | 237 KiB | 623 | retained-B: 76 KiB, retained/text-byte: 0.7594 | -0.1% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/json/10MiB | 26.2 ms | 10.9 MiB | 6389 | retained-B: 710 KiB, retained/text-byte: 0.06934 | -1.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/markdown/100KiB | 2.61 ms | 243 KiB | 630 | retained-B: 78.4 KiB, retained/text-byte: 0.783 | -0.2% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/markdown/10MiB | 8.97 ms | 11 MiB | 6552 | retained-B: 836 KiB, retained/text-byte: 0.08162 | -3.3% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/mixed/100KiB | 2.58 ms | 240 KiB | 626 | retained-B: 76.8 KiB, retained/text-byte: 0.7674 | -0.8% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/mixed/10MiB | 9.01 ms | 11 MiB | 6561 | retained-B: 803 KiB, retained/text-byte: 0.07842 | -2.8% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-typing-minimap-off/100KiB | 13.8 ms | 909 KiB | 2792 | edit-delta-B/doc: 188800, retained-B: 356 KiB, retained/text-byte: 3.558 | -1.8% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-typing-minimap-on/100KiB | 123 ms | 3.5 MiB | 2810 | edit-delta-B/doc: 1479000, retained-B: 1.59 MiB, retained/text-byte: 16.27 | -0.7% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-replace-minimap-off/100KiB | 5.21 ms | 2.76 MiB | 1230 | edit-delta-B/doc: 920900, retained-B: 974 KiB, retained/text-byte: 9.736 | -0.9% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-replace-minimap-on/100KiB | 9.22 ms | 5.44 MiB | 1263 | edit-delta-B/doc: 2236000, retained-B: 2.26 MiB, retained/text-byte: 23.13 | -0.7% ns/op, allocs = | ⚠️ over: retained-B 2.26 MiB > 2.15 MiB (+5%) |
| BenchmarkEditorViewMemory/history-branch-minimap-off/100KiB | 4.62 ms | 1.51 MiB | 953 | edit-delta-B/doc: 353600, retained-B: 521 KiB, retained/text-byte: 5.212 | -0.6% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-branch-minimap-on/100KiB | 7.82 ms | 4.17 MiB | 984 | edit-delta-B/doc: 1662000, retained-B: 1.81 MiB, retained/text-byte: 18.54 | -0.6% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-undo-redo-minimap-off/100KiB | 4.7 ms | 1.5 MiB | 936 | edit-delta-B/doc: 464000, retained-B: 528 KiB, retained/text-byte: 5.276 | -0.5% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-undo-redo-minimap-on/100KiB | 8.29 ms | 4.18 MiB | 969 | edit-delta-B/doc: 1778000, retained-B: 1.82 MiB, retained/text-byte: 18.66 | -1.1% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-close-multiple-minimap-off/100KiB | 6.84 ms | 2.6 MiB | 2286 | after-close-B: 45.2 B, edit-delta-B/doc: 232900, retained-B: 373 KiB, retained/text-byte: 3.729 | -1.2% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-close-multiple-minimap-on/100KiB | 11.2 ms | 10.5 MiB | 2349 | after-close-B: 76.8 B, edit-delta-B/doc: 1533000, retained-B: 2.48 MiB, retained/text-byte: 25.36 | -1.6% ns/op, allocs = | ⚠️ over: retained-B 2.48 MiB > 2.15 MiB (+15%) |
| BenchmarkEditorViewMemory/history-typing-minimap-off/10MiB | 25.5 ms | 11.9 MiB | 9714 | edit-delta-B/doc: 220100, retained-B: 9.85 MiB, retained/text-byte: 0.9848 | -2.2% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-typing-minimap-on/10MiB | 132 ms | 14.5 MiB | 9732 | edit-delta-B/doc: 1511000, retained-B: 7.38 MiB, retained/text-byte: 0.7381 | -1.2% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-replace-minimap-off/10MiB | 166 ms | 258 MiB | 53683 | edit-delta-B/doc: 44650000, retained-B: 43.5 MiB, retained/text-byte: 4.346 | -3.9% ns/op, allocs = | ⚠️ over: retained-B 43.5 MiB > 17 MiB (+156%) |
| BenchmarkEditorViewMemory/history-replace-minimap-on/10MiB | 173 ms | 260 MiB | 53716 | edit-delta-B/doc: 45960000, retained-B: 44.8 MiB, retained/text-byte: 4.477 | -2.9% ns/op, allocs = | ⚠️ over: retained-B 44.8 MiB > 17 MiB (+163%) |
| BenchmarkEditorViewMemory/history-branch-minimap-off/10MiB | 90.6 ms | 134 MiB | 30112 | edit-delta-B/doc: 33490000, retained-B: 39.5 MiB, retained/text-byte: 3.949 | -4.1% ns/op, allocs = | ⚠️ over: retained-B 39.5 MiB > 17 MiB (+132%) |
| BenchmarkEditorViewMemory/history-branch-minimap-on/10MiB | 94.6 ms | 137 MiB | 30143 | edit-delta-B/doc: 34800000, retained-B: 40.8 MiB, retained/text-byte: 4.079 | -3.4% ns/op, allocs = | ⚠️ over: retained-B 40.8 MiB > 17 MiB (+140%) |
| BenchmarkEditorViewMemory/history-undo-redo-minimap-off/10MiB | 92.4 ms | 134 MiB | 30087 | edit-delta-B/doc: 44640000, retained-B: 43.5 MiB, retained/text-byte: 4.346 | -4.1% ns/op, allocs = | ⚠️ over: retained-B 43.5 MiB > 17 MiB (+156%) |
| BenchmarkEditorViewMemory/history-undo-redo-minimap-on/10MiB | 96.8 ms | 137 MiB | 30120 | edit-delta-B/doc: 45960000, retained-B: 44.8 MiB, retained/text-byte: 4.476 | -4.0% ns/op, allocs = | ⚠️ over: retained-B 44.8 MiB > 17 MiB (+163%) |
| BenchmarkEditorViewMemory/history-close-multiple-minimap-off/10MiB | 151 ms | 218 MiB | 54786 | after-close-B: 1.13 KiB, edit-delta-B/doc: 22320000, retained-B: 28.8 MiB, retained/text-byte: 2.884 | -3.5% ns/op, allocs = | ⚠️ over: retained-B 28.8 MiB > 17 MiB (+70%) |
| BenchmarkEditorViewMemory/history-close-multiple-minimap-on/10MiB | 155 ms | 226 MiB | 54831 | after-close-B: 1.13 KiB, edit-delta-B/doc: 23620000, retained-B: 31 MiB, retained/text-byte: 3.095 | -3.3% ns/op, allocs -18 | ⚠️ over: retained-B 31 MiB > 17 MiB (+82%) |
| BenchmarkEditorViewReload/go/100KiB | 244 ns (not judged: CPU differs from the reference machine) | 229 B | 0 |  | -1.8% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewReload/go/10MiB | 306 ns (not judged: CPU differs from the reference machine) | 229 B | 0 |  | +0.6% ns/op, allocs = | ✅ within (scale 1.25x vs 100KiB <= 2x) |
| BenchmarkEditorViewWrapSettle/100KiB | 480 µs | 199 KiB | 626 | frames: 1, gc-pause-max-ns: 206500, max-cpu-ns: 707800, mutex-wait-ns: 248700, over-25ms: 0, over-5ms: 0, sched-wait-over-1ms: 0, sched-wait-over-5ms: 0, worst-cpu-ns: 698500, worst-ns: 886900 | +2.2% ns/op, allocs = | — no budget |
| BenchmarkEditorViewWrapSettle/10MiB | 34 ms | 2.52 MiB | 2195 | frames: 1126, gc-pause-max-ns: 0, max-cpu-ns: 296800, mutex-wait-ns: 0, over-25ms: 0, over-5ms: 0, sched-wait-over-1ms: 0, sched-wait-over-5ms: 0, worst-cpu-ns: 294400, worst-ns: 302300 | -1.2% ns/op, allocs +1 | — no budget |
| BenchmarkEditorViewWorstFrame/open-wrap/100KiB | 602 µs | 198 KiB | 626.5 | p99-ns: 527000, worst-ns: 815500 | -50.1% ns/op, allocs +1 | — no budget |
| BenchmarkEditorViewWorstFrame/open-wrap/10MiB | 4.85 ms | 284 KiB | 618 | p99-ns: 279700, worst-ns: 279700 | +82.1% ns/op, allocs +2 | — no budget |
| BenchmarkEditorViewWorstFrame/resize-wrap/100KiB | 285 µs | 655 B | 30 | p99-ns: 365300, worst-ns: 443100 | -2.0% ns/op, allocs = | — no budget |
| BenchmarkEditorViewWorstFrame/resize-wrap/10MiB | 69.5 µs | 624 B | 30 | p99-ns: 79750, worst-ns: 87380 | -1.3% ns/op, allocs +1 | — no budget |
| BenchmarkEditorViewWorstFrame/jump-wrap/100KiB | 66.6 µs | 5.25 KiB | 80.5 | p99-ns: 86750, worst-ns: 103300 | -9.8% ns/op, allocs +2 | — no budget |
| BenchmarkEditorViewWorstFrame/jump-wrap/10MiB | 70.8 µs | 7.32 KiB | 71 | p99-ns: 113600, worst-ns: 335500 | -42.1% ns/op, allocs +6 | — no budget |
| BenchmarkEditorViewWorstFrame/jump/100KiB | 64.2 µs | 2.05 KiB | 14 | p99-ns: 79150, worst-ns: 151000 | -46.9% ns/op, allocs -1 | — no budget |
| BenchmarkEditorViewWorstFrame/jump/10MiB | 54.1 µs | 2.75 KiB | 14 | p99-ns: 70060, worst-ns: 86880 | -32.2% ns/op, allocs +1 | — no budget |
| BenchmarkEditorViewWorstFrame/fold/100KiB | 61.3 µs | 4.12 KiB | 40 | p99-ns: 81000, worst-ns: 197000 | +1.7% ns/op, allocs +1 | — no budget |
| BenchmarkEditorViewWorstFrame/fold/10MiB | 47.2 µs | 3.76 KiB | 30 | p99-ns: 73830, worst-ns: 139800 | -0.1% ns/op, allocs = | — no budget |

This report never fails the build; overruns are findings to fix or to justify in the PR.

