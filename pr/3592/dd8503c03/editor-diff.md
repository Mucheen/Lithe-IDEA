189 of 189 benchmarks have a base result
REGRESSION BenchmarkEditorViewPacedFrames/scroll/100KiB: 10057 allocs/op, was 10020
REGRESSION BenchmarkEditorViewType/longline/10MiB: 14898 ns/op, 22% above the median 12258 of the last 1 runs
REGRESSION BenchmarkEditorViewType/longline-wrap/100KiB: 78103 ns/op, 16% above the median 67344 of the last 1 runs
REGRESSION BenchmarkEditorViewType/longline-wrap/10MiB: 105354 ns/op, 31% above the median 80206 of the last 1 runs
REGRESSION BenchmarkEditorViewType/wrap/10MiB: 76316 ns/op, 53% above the median 49822 of the last 1 runs
REGRESSION BenchmarkEditorViewPrepareReload/json/10MiB: 28686632 ns/op, 23% above the median 23288824 of the last 1 runs
REGRESSION BenchmarkEditorViewMemory/json/10MiB: 32910896 ns/op, 25% above the median 26350092 of the last 1 runs
REGRESSION BenchmarkEditorViewWorstFrame/open-wrap/100KiB: 628 allocs/op, was 627
REGRESSION BenchmarkEditorViewWorstFrame/open-wrap/10MiB: 618 allocs/op, was 617
REGRESSION BenchmarkEditorViewWorstFrame/jump-wrap/100KiB: 89 allocs/op, was 83
REGRESSION BenchmarkEditorViewWorstFrame/fold/10MiB: 33 allocs/op, was 30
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
| BenchmarkEditorRopeBuild/go/100KiB | 16 µs (not judged: CPU differs from the reference machine) | 112 KiB | 69 | MB/s: 6412 | +3.8% ns/op, allocs = | — not judged |
| BenchmarkEditorRopeBuild/go/10MiB | 1.18 ms (not judged: CPU differs from the reference machine) | 10.8 MiB | 5897 | MB/s: 8899 | -3.6% ns/op, allocs = | — not judged |
| BenchmarkEditorRopeTypePair/go/100KiB | 362 ns (not judged: CPU differs from the reference machine) | 2.47 KiB | 6 |  | +0.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorRopeTypePair/go/10MiB | 518 ns (not judged: CPU differs from the reference machine) | 2.91 KiB | 10 |  | +1.5% ns/op, allocs = | ✅ within (scale 1.43x vs 100KiB <= 2x) |
| BenchmarkEditorRopeLineStart/go/100KiB | 502 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.3% ns/op, allocs = | ✅ within |
| BenchmarkEditorRopeLineStart/go/10MiB | 653 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.5% ns/op, allocs = | ✅ within (scale 1.30x vs 100KiB <= 2x) |
| BenchmarkEditorRopeLineOf/go/100KiB | 48.7 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorRopeLineOf/go/10MiB | 82.5 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.1% ns/op, allocs = | ✅ within (scale 1.70x vs 100KiB <= 2x) |
| BenchmarkEditorRopeViewportLines/go/100KiB | 48.9 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.2% ns/op, allocs = | ✅ within |
| BenchmarkEditorRopeViewportLines/go/10MiB | 74.3 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.6% ns/op, allocs = | ✅ within (scale 1.52x vs 100KiB <= 2x) |
| BenchmarkEditorRopeBytes/go/100KiB | 6.55 µs (not judged: CPU differs from the reference machine) | 104 KiB | 1 | MB/s: 15630 | -3.7% ns/op, allocs = | — not judged |
| BenchmarkEditorRopeBytes/go/10MiB | 676 µs (not judged: CPU differs from the reference machine) | 10 MiB | 1 | MB/s: 15520 | -7.3% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxCandidates/go/100KiB | 138 µs (not judged: CPU differs from the reference machine) | 17.6 KiB | 54 |  | -0.1% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxCandidates/go/1MiB | 138 µs (not judged: CPU differs from the reference machine) | 18 KiB | 58 |  | +0.2% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxCandidates/java/100KiB | 134 µs (not judged: CPU differs from the reference machine) | 16.8 KiB | 58 |  | +3.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxCandidates/java/1MiB | 133 µs (not judged: CPU differs from the reference machine) | 17.2 KiB | 62 |  | +2.1% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxCandidates/markdown/100KiB | 130 µs (not judged: CPU differs from the reference machine) | 10.8 KiB | 170 |  | +1.2% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxCandidates/markdown/1MiB | 135 µs (not judged: CPU differs from the reference machine) | 11.2 KiB | 174 |  | +2.5% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxViewportCold/go/100KiB | 136 µs (not judged: CPU differs from the reference machine) | 90.1 KiB | 81 |  | +2.7% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxViewportCold/go/10MiB | 149 µs (not judged: CPU differs from the reference machine) | 109 KiB | 84 |  | +0.6% ns/op, allocs = | ✅ within (scale 1.09x vs 100KiB <= 2x) |
| BenchmarkEditorSyntaxViewportCold/java/100KiB | 160 µs (not judged: CPU differs from the reference machine) | 109 KiB | 83 |  | +3.0% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxViewportCold/java/10MiB | 146 µs (not judged: CPU differs from the reference machine) | 93.3 KiB | 81 |  | -0.9% ns/op, allocs = | ✅ within (scale 0.91x vs 100KiB <= 2x) |
| BenchmarkEditorSyntaxViewportCold/markdown/100KiB | 136 µs (not judged: CPU differs from the reference machine) | 108 KiB | 224 |  | -1.1% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxViewportCold/markdown/10MiB | 122 µs (not judged: CPU differs from the reference machine) | 99.5 KiB | 166 |  | -0.1% ns/op, allocs = | ✅ within (scale 0.89x vs 100KiB <= 2x) |
| BenchmarkEditorSyntaxViewportWarm/go/100KiB | 1.7 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.3% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxViewportWarm/go/10MiB | 1.86 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +1.0% ns/op, allocs = | ✅ within (scale 1.09x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxViewportWarm/java/100KiB | 1.77 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxViewportWarm/java/10MiB | 1.65 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.3% ns/op, allocs = | ✅ within (scale 0.93x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxViewportWarm/markdown/100KiB | 1.53 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +1.7% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxViewportWarm/markdown/10MiB | 1.54 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +1.1% ns/op, allocs = | ✅ within (scale 1.00x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeInLine/go/100KiB | 4.29 µs (not judged: CPU differs from the reference machine) | 2.47 KiB | 6 |  | +0.3% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxTypeInLine/go/10MiB | 4.61 µs (not judged: CPU differs from the reference machine) | 2.89 KiB | 10 |  | +0.4% ns/op, allocs = | ✅ within (scale 1.07x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeInLine/java/100KiB | 4.02 µs (not judged: CPU differs from the reference machine) | 2.47 KiB | 6 |  | +0.7% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxTypeInLine/java/10MiB | 4.26 µs (not judged: CPU differs from the reference machine) | 2.89 KiB | 10 |  | -0.1% ns/op, allocs = | ✅ within (scale 1.06x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeInLine/markdown/100KiB | 4.16 µs (not judged: CPU differs from the reference machine) | 2.47 KiB | 6 |  | +3.4% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxTypeInLine/markdown/10MiB | 4.23 µs (not judged: CPU differs from the reference machine) | 2.89 KiB | 10 |  | +0.4% ns/op, allocs = | ✅ within (scale 1.02x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeCatchUp/go/100KiB | 61.8 µs (not judged: CPU differs from the reference machine) | 3.02 KiB | 19 |  | +0.6% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxTypeCatchUp/go/10MiB | 71.5 µs (not judged: CPU differs from the reference machine) | 3.49 KiB | 23 |  | -1.3% ns/op, allocs = | ✅ within (scale 1.16x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeCatchUp/java/100KiB | 69.8 µs (not judged: CPU differs from the reference machine) | 3.05 KiB | 19 |  | -1.3% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxTypeCatchUp/java/10MiB | 57.7 µs (not judged: CPU differs from the reference machine) | 3.48 KiB | 23 |  | +0.8% ns/op, allocs = | ✅ within (scale 0.83x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeCatchUp/markdown/100KiB | 64.9 µs (not judged: CPU differs from the reference machine) | 4.73 KiB | 114 |  | +1.3% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxTypeCatchUp/markdown/10MiB | 56 µs (not judged: CPU differs from the reference machine) | 4.54 KiB | 83 |  | +0.5% ns/op, allocs = | ✅ within (scale 0.86x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxFullPass/go/100KiB | 1.96 ms (not judged: CPU differs from the reference machine) | 120 KiB | 599 | MB/s: 52.3 | -1.6% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxFullPass/java/100KiB | 1.89 ms (not judged: CPU differs from the reference machine) | 102 KiB | 573 | MB/s: 54.1 | -1.3% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxFullPass/markdown/100KiB | 1.04 ms (not judged: CPU differs from the reference machine) | 96.5 KiB | 1213 | MB/s: 98.88 | +1.8% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxFirstUse/go | 77.2 µs (not judged: CPU differs from the reference machine) | 78.3 KiB | 92 |  | +0.6% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxFirstUse/java | 84.5 µs (not judged: CPU differs from the reference machine) | 84.3 KiB | 93 |  | +4.3% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxFirstUse/markdown | 74.7 µs (not judged: CPU differs from the reference machine) | 74.9 KiB | 100 |  | +2.7% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxSemanticBuild/go/100KiB | 66.6 µs (not judged: CPU differs from the reference machine) | 35.4 KiB | 157 |  | -2.4% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxSemanticBuild/go/10MiB | 9.45 ms (not judged: CPU differs from the reference machine) | 3.38 MiB | 13853 |  | -2.7% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxSemanticBuild/longline/100KiB | 155 µs (not judged: CPU differs from the reference machine) | 608 KiB | 16 |  | +7.5% ns/op, allocs = | — not judged |
| BenchmarkEditorViewFrameJitter/idle | 19.5 µs | 16 B | 0 | gc-pause-max-ns: 0, max-cpu-ns: 58650, mutex-wait-ns: 0, over-25ms: 0, over-5ms: 0, sched-wait-over-1ms: 0, sched-wait-over-5ms: 0, seconds: 0.2325, worst-cpu-ns: 46190, worst-ns: 68730 | +0.4% ns/op, allocs = | — no budget |
| BenchmarkEditorViewFrameJitter/busy | 19.6 µs | 16 B | 0 | gc-pause-max-ns: 0, max-cpu-ns: 65770, mutex-wait-ns: 0, over-25ms: 0, over-5ms: 0, sched-wait-over-1ms: 0, sched-wait-over-5ms: 0, seconds: 0.2328, worst-cpu-ns: 50850, worst-ns: 93940 | +0.5% ns/op, allocs = | — no budget |
| BenchmarkEditorViewMinimapEdit/type/100KiB | 505 µs (not judged: CPU differs from the reference machine) | 3.36 KiB | 6 | minimap-px/op: 320000, minimap-rows/op: 373.5 | -0.5% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMinimapEdit/type/10MiB | 504 µs (not judged: CPU differs from the reference machine) | 4.01 KiB | 10 | minimap-px/op: 320000, minimap-rows/op: 377.5 | -0.9% ns/op, allocs = | ✅ within (scale 1.00x vs 100KiB <= 2x) |
| BenchmarkEditorViewMinimapEdit/enter/100KiB | 504 µs (not judged: CPU differs from the reference machine) | 3.37 KiB | 6 | minimap-px/op: 320000, minimap-rows/op: 372.5 | -0.9% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMinimapEdit/enter/10MiB | 505 µs (not judged: CPU differs from the reference machine) | 4.02 KiB | 10 | minimap-px/op: 320000, minimap-rows/op: 377.5 | -0.9% ns/op, allocs = | ✅ within (scale 1.00x vs 100KiB <= 2x) |
| BenchmarkEditorViewMinimapEdit/caret/100KiB | 24.5 µs (not judged: CPU differs from the reference machine) | 32 B | 0 | minimap-px/op: 0, minimap-rows/op: 0 | -0.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMinimapEdit/caret/10MiB | 22.5 µs (not judged: CPU differs from the reference machine) | 32 B | 0 | minimap-px/op: 0, minimap-rows/op: 0 | -0.5% ns/op, allocs = | ✅ within (scale 0.92x vs 100KiB <= 2x) |
| BenchmarkEditorViewPacedFrames/open-wrap/100KiB | 243 ms | 1.11 MiB | 3011 | dropped: 0, frames: 30, late-max-ns: 1302000, paint-max-ns: 1172000, wake-max-ns: 994500 | +0.0% ns/op, allocs +15 | — no budget |
| BenchmarkEditorViewPacedFrames/open-wrap/10MiB | 243 ms | 3.3 MiB | 3709 | dropped: 0, frames: 30, late-max-ns: 1264000, paint-max-ns: 425100, wake-max-ns: 1017000 | +0.1% ns/op, allocs +16 | — no budget |
| BenchmarkEditorViewPacedFrames/scroll/100KiB | 993 ms | 3.37 MiB | 10020 | dropped: 0, frames: 120, late-max-ns: 1700000, paint-max-ns: 732100, wake-max-ns: 1041000 | -0.0% ns/op, allocs +2 | — no budget |
| BenchmarkEditorViewPacedFrames/scroll/10MiB | 993 ms | 2.46 MiB | 1217 | dropped: 0, frames: 120, late-max-ns: 1590000, paint-max-ns: 587700, wake-max-ns: 1047000 | +0.0% ns/op, allocs -8 | — no budget |
| BenchmarkEditorViewPaint/plain/100KiB | 18.3 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.2% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/plain/10MiB | 15.9 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.5% ns/op, allocs = | ✅ within (scale 0.87x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/large-fold/100KiB | 31.6 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.6% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/large-fold/10MiB | 34.2 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +1.5% ns/op, allocs = | ✅ within (scale 1.08x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/go/100KiB | 24.8 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +1.8% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/go/10MiB | 19.8 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +1.0% ns/op, allocs = | ✅ within (scale 0.80x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/indent-guides/100KiB | 30.1 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.7% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/indent-guides/10MiB | 26.6 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +1.4% ns/op, allocs = | ✅ within (scale 0.89x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/java/100KiB | 26.4 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +1.2% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/java/10MiB | 19.6 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.1% ns/op, allocs = | ✅ within (scale 0.74x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/wrap/100KiB | 24.1 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -3.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/wrap/10MiB | 19.8 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.0% ns/op, allocs = | ✅ within (scale 0.82x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/minimap/100KiB | 24.5 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.3% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/minimap/10MiB | 19.7 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.4% ns/op, allocs = | ✅ within (scale 0.81x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/longline/100KiB | 6.91 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/longline/10MiB | 6.89 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.5% ns/op, allocs = | ✅ within (scale 1.00x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/longline-wrap/100KiB | 49 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.2% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/longline-wrap/10MiB | 55.4 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.1% ns/op, allocs = | ✅ within (scale 1.13x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/cjk/100KiB | 30.9 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.3% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/cjk/10MiB | 25.8 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.0% ns/op, allocs = | ✅ within (scale 0.84x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/mixed/100KiB | 32.7 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.5% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/mixed/10MiB | 34.7 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +1.0% ns/op, allocs = | ✅ within (scale 1.06x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/selection/100KiB | 24.9 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +1.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/selection/10MiB | 20 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.6% ns/op, allocs = | ✅ within (scale 0.80x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/markers/100KiB | 33.9 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.9% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/markers/10MiB | 27.8 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +1.1% ns/op, allocs = | ✅ within (scale 0.82x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/colors/100KiB | 25.9 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.5% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/colors/10MiB | 21.1 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +3.0% ns/op, allocs = | ✅ within (scale 0.82x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/gutter/100KiB | 29.2 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +5.7% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/gutter/10MiB | 22.6 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.1% ns/op, allocs = | ✅ within (scale 0.77x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewType/go/100KiB | 62 µs (not judged: CPU differs from the reference machine) | 2.86 KiB | 6 |  | +0.2% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewType/go/10MiB | 50.5 µs (not judged: CPU differs from the reference machine) | 3.25 KiB | 10 |  | +0.8% ns/op, allocs = | ✅ within (scale 0.81x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/longline/100KiB | 11.5 µs (not judged: CPU differs from the reference machine) | 1.87 KiB | 6 |  | +4.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewType/longline/10MiB | 14.9 µs (not judged: CPU differs from the reference machine) | 2.32 KiB | 10 |  | +21.5% ns/op, allocs = | ✅ within (scale 1.29x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/longline-wrap/100KiB | 78.1 µs (not judged: CPU differs from the reference machine) | 2.32 KiB | 8 |  | +16.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewType/longline-wrap/10MiB | 105 µs (not judged: CPU differs from the reference machine) | 2.99 KiB | 13 |  | +31.4% ns/op, allocs = | ✅ within (scale 1.35x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/minimap/100KiB | 499 µs (not judged: CPU differs from the reference machine) | 3.27 KiB | 6 |  | -0.9% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewType/minimap/10MiB | 492 µs (not judged: CPU differs from the reference machine) | 3.91 KiB | 10 |  | -0.6% ns/op, allocs = | ✅ within (scale 0.99x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/longline-wrap-minimap/100KiB | 700 µs (not judged: CPU differs from the reference machine) | 3.82 KiB | 20 |  | -1.8% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewType/longline-wrap-minimap/10MiB | 717 µs (not judged: CPU differs from the reference machine) | 4.72 KiB | 31 |  | -27.4% ns/op, allocs = | ✅ within (scale 1.02x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/colors/100KiB | 65.1 µs (not judged: CPU differs from the reference machine) | 2.86 KiB | 6 |  | -0.8% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewType/colors/10MiB | 54.7 µs (not judged: CPU differs from the reference machine) | 3.29 KiB | 10 |  | -3.0% ns/op, allocs = | ✅ within (scale 0.84x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/wrap/100KiB | 48.2 µs (not judged: CPU differs from the reference machine) | 2.84 KiB | 7 |  | -1.1% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewType/wrap/10MiB | 76.3 µs (not judged: CPU differs from the reference machine) | 3.31 KiB | 10 |  | +53.2% ns/op, allocs = | ✅ within (scale 1.58x vs 100KiB <= 2x) |
| BenchmarkEditorViewEnter/go/100KiB | 52.9 µs (not judged: CPU differs from the reference machine) | 2.82 KiB | 6 |  | +2.7% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewEnter/go/10MiB | 46.6 µs (not judged: CPU differs from the reference machine) | 3.25 KiB | 10 |  | +0.9% ns/op, allocs = | ✅ within (scale 0.88x vs 100KiB <= 2x) |
| BenchmarkEditorViewUndoRedo/go/100KiB | 63.3 µs (not judged: CPU differs from the reference machine) | 21 B | 0 |  | +1.5% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewUndoRedo/go/10MiB | 48.9 µs (not judged: CPU differs from the reference machine) | 16 B | 0 |  | -0.7% ns/op, allocs = | ✅ within (scale 0.77x vs 100KiB <= 2x) |
| BenchmarkEditorViewCaretMove/go/100KiB | 26 µs (not judged: CPU differs from the reference machine) | 32 B | 0 |  | +0.3% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewCaretMove/go/10MiB | 22.9 µs (not judged: CPU differs from the reference machine) | 32 B | 0 |  | -0.4% ns/op, allocs = | ✅ within (scale 0.88x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPageMove/go/100KiB | 26.1 µs (not judged: CPU differs from the reference machine) | 32 B | 0 |  | -0.9% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPageMove/go/10MiB | 26.1 µs (not judged: CPU differs from the reference machine) | 32 B | 0 |  | +3.7% ns/op, allocs = | ✅ within (scale 1.00x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewScroll/go/100KiB | 24.9 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.1% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewScroll/go/10MiB | 20.2 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.4% ns/op, allocs = | ✅ within (scale 0.81x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewScroll/large-fold/100KiB | 32.1 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -1.1% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewScroll/large-fold/10MiB | 34.2 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -1.7% ns/op, allocs = | ✅ within (scale 1.07x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaste/go/100KiB | 1.68 ms (not judged: CPU differs from the reference machine) | 1.09 MiB | 666 |  | +1.4% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPaste/go/10MiB | 1.71 ms (not judged: CPU differs from the reference machine) | 1.1 MiB | 727 |  | -1.2% ns/op, allocs = | ✅ within (scale 1.02x vs 100KiB <= 2x) |
| BenchmarkEditorViewOpen/go/100KiB | 149 µs (not judged: CPU differs from the reference machine) | 121 KiB | 515 |  | -5.8% ns/op, allocs = | — not judged |
| BenchmarkEditorViewOpen/go/10MiB | 153 µs (not judged: CPU differs from the reference machine) | 121 KiB | 514 |  | -0.5% ns/op, allocs = | ✅ within (scale 1.02x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/java/100KiB | 154 µs (not judged: CPU differs from the reference machine) | 121 KiB | 515 |  | -0.1% ns/op, allocs = | — not judged |
| BenchmarkEditorViewOpen/java/10MiB | 155 µs (not judged: CPU differs from the reference machine) | 121 KiB | 514 |  | +1.2% ns/op, allocs = | ✅ within (scale 1.01x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/json/100KiB | 127 µs (not judged: CPU differs from the reference machine) | 120 KiB | 515 |  | -1.9% ns/op, allocs = | — not judged |
| BenchmarkEditorViewOpen/json/10MiB | 137 µs (not judged: CPU differs from the reference machine) | 119 KiB | 514 |  | +8.6% ns/op, allocs = | ✅ within (scale 1.08x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/markdown/100KiB | 170 µs (not judged: CPU differs from the reference machine) | 125 KiB | 521 |  | +6.5% ns/op, allocs = | — not judged |
| BenchmarkEditorViewOpen/markdown/10MiB | 161 µs (not judged: CPU differs from the reference machine) | 125 KiB | 520 |  | -0.6% ns/op, allocs = | ✅ within (scale 0.94x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/log/100KiB | 183 µs (not judged: CPU differs from the reference machine) | 120 KiB | 512 |  | -0.4% ns/op, allocs = | — not judged |
| BenchmarkEditorViewOpen/log/10MiB | 184 µs (not judged: CPU differs from the reference machine) | 120 KiB | 512 |  | -0.9% ns/op, allocs = | ✅ within (scale 1.01x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/mixed/100KiB | 168 µs (not judged: CPU differs from the reference machine) | 122 KiB | 517 |  | +0.1% ns/op, allocs = | — not judged |
| BenchmarkEditorViewOpen/mixed/10MiB | 172 µs (not judged: CPU differs from the reference machine) | 122 KiB | 517 |  | +2.9% ns/op, allocs = | ✅ within (scale 1.02x vs 100KiB <= 4x) |
| BenchmarkEditorViewPrepareReload/go/100KiB | 204 µs (not judged: CPU differs from the reference machine) | 112 KiB | 69 | MB/s: 501 | -1.0% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/go/10MiB | 8.88 ms (not judged: CPU differs from the reference machine) | 11 MiB | 5907 | MB/s: 1180 | -2.7% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/java/100KiB | 192 µs (not judged: CPU differs from the reference machine) | 112 KiB | 69 | MB/s: 533.9 | +0.6% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/java/10MiB | 8.31 ms (not judged: CPU differs from the reference machine) | 11 MiB | 5904 | MB/s: 1261 | -12.5% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/json/100KiB | 225 µs (not judged: CPU differs from the reference machine) | 112 KiB | 69 | MB/s: 455.4 | -2.9% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/json/10MiB | 28.7 ms (not judged: CPU differs from the reference machine) | 10.8 MiB | 5836 | MB/s: 365.5 | +23.2% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/markdown/100KiB | 141 µs (not judged: CPU differs from the reference machine) | 112 KiB | 70 | MB/s: 726.5 | -0.3% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/markdown/10MiB | 5.93 ms (not judged: CPU differs from the reference machine) | 10.9 MiB | 5993 | MB/s: 1768 | -3.2% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/log/100KiB | 71.3 µs (not judged: CPU differs from the reference machine) | 112 KiB | 70 | MB/s: 1438 | -1.4% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/log/10MiB | 4.08 ms (not judged: CPU differs from the reference machine) | 10.9 MiB | 6007 | MB/s: 2573 | +2.6% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/mixed/100KiB | 120 µs (not judged: CPU differs from the reference machine) | 112 KiB | 70 | MB/s: 853.5 | +1.7% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/mixed/10MiB | 6.02 ms (not judged: CPU differs from the reference machine) | 10.9 MiB | 6005 | MB/s: 1741 | -0.9% ns/op, allocs = | — not judged |
| BenchmarkEditorViewRewrap/go/100KiB | 105 µs (not judged: CPU differs from the reference machine) | 256 B | 15 |  | +1.2% ns/op, allocs = | — not judged |
| BenchmarkEditorViewRewrap/go/10MiB | 30.3 µs (not judged: CPU differs from the reference machine) | 152 B | 9 |  | -0.3% ns/op, allocs = | — not judged |
| BenchmarkEditorViewMemory/go/100KiB | 2.73 ms | 238 KiB | 623 | retained-B: 76 KiB, retained/text-byte: 0.7603 | +2.5% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/go/10MiB | 12.1 ms | 11.1 MiB | 6460 | retained-B: 902 KiB, retained/text-byte: 0.08804 | -0.6% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/json/100KiB | 2.71 ms | 237 KiB | 623 | retained-B: 76 KiB, retained/text-byte: 0.7594 | +2.2% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/json/10MiB | 32.9 ms | 10.9 MiB | 6389 | retained-B: 710 KiB, retained/text-byte: 0.06934 | +24.9% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/markdown/100KiB | 2.68 ms | 243 KiB | 630 | retained-B: 78.4 KiB, retained/text-byte: 0.783 | +2.8% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/markdown/10MiB | 9.27 ms | 11 MiB | 6552 | retained-B: 836 KiB, retained/text-byte: 0.08162 | +1.5% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/mixed/100KiB | 2.66 ms | 240 KiB | 626 | retained-B: 76.8 KiB, retained/text-byte: 0.7674 | +1.9% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/mixed/10MiB | 9.39 ms | 11 MiB | 6561 | retained-B: 803 KiB, retained/text-byte: 0.07842 | +2.2% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-typing-minimap-off/100KiB | 13.8 ms | 909 KiB | 2792 | edit-delta-B/doc: 188800, retained-B: 356 KiB, retained/text-byte: 3.558 | -0.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-typing-minimap-on/100KiB | 123 ms | 3.5 MiB | 2810 | edit-delta-B/doc: 1479000, retained-B: 1.59 MiB, retained/text-byte: 16.27 | -1.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-replace-minimap-off/100KiB | 5.49 ms | 2.76 MiB | 1230 | edit-delta-B/doc: 920900, retained-B: 974 KiB, retained/text-byte: 9.736 | +3.2% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-replace-minimap-on/100KiB | 9.49 ms | 5.44 MiB | 1263 | edit-delta-B/doc: 2236000, retained-B: 2.26 MiB, retained/text-byte: 23.13 | +1.8% ns/op, allocs = | ⚠️ over: retained-B 2.26 MiB > 2.15 MiB (+5%) |
| BenchmarkEditorViewMemory/history-branch-minimap-off/100KiB | 4.75 ms | 1.51 MiB | 953 | edit-delta-B/doc: 353600, retained-B: 521 KiB, retained/text-byte: 5.212 | +2.5% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-branch-minimap-on/100KiB | 7.96 ms | 4.17 MiB | 984 | edit-delta-B/doc: 1662000, retained-B: 1.81 MiB, retained/text-byte: 18.53 | +0.7% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-undo-redo-minimap-off/100KiB | 4.83 ms | 1.5 MiB | 936 | edit-delta-B/doc: 464000, retained-B: 528 KiB, retained/text-byte: 5.276 | +2.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-undo-redo-minimap-on/100KiB | 8.45 ms | 4.18 MiB | 969 | edit-delta-B/doc: 1778000, retained-B: 1.82 MiB, retained/text-byte: 18.66 | +0.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-close-multiple-minimap-off/100KiB | 7.06 ms | 2.6 MiB | 2286 | after-close-B: 46.5 B, edit-delta-B/doc: 232900, retained-B: 373 KiB, retained/text-byte: 3.729 | +2.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-close-multiple-minimap-on/100KiB | 11.7 ms | 10.5 MiB | 2349 | after-close-B: 78.8 B, edit-delta-B/doc: 1533000, retained-B: 2.48 MiB, retained/text-byte: 25.36 | +2.4% ns/op, allocs = | ⚠️ over: retained-B 2.48 MiB > 2.15 MiB (+15%) |
| BenchmarkEditorViewMemory/history-typing-minimap-off/10MiB | 25.7 ms | 11.9 MiB | 9714 | edit-delta-B/doc: 220100, retained-B: 9.85 MiB, retained/text-byte: 0.9848 | -1.6% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-typing-minimap-on/10MiB | 132 ms | 14.5 MiB | 9732 | edit-delta-B/doc: 1511000, retained-B: 7.38 MiB, retained/text-byte: 0.7381 | -2.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-replace-minimap-off/10MiB | 168 ms | 258 MiB | 53683 | edit-delta-B/doc: 44650000, retained-B: 43.5 MiB, retained/text-byte: 4.346 | +0.5% ns/op, allocs = | ⚠️ over: retained-B 43.5 MiB > 17 MiB (+156%) |
| BenchmarkEditorViewMemory/history-replace-minimap-on/10MiB | 178 ms | 260 MiB | 53716 | edit-delta-B/doc: 45960000, retained-B: 44.8 MiB, retained/text-byte: 4.477 | +4.4% ns/op, allocs = | ⚠️ over: retained-B 44.8 MiB > 17 MiB (+163%) |
| BenchmarkEditorViewMemory/history-branch-minimap-off/10MiB | 93.6 ms | 134 MiB | 30112 | edit-delta-B/doc: 33490000, retained-B: 39.5 MiB, retained/text-byte: 3.949 | +2.4% ns/op, allocs = | ⚠️ over: retained-B 39.5 MiB > 17 MiB (+132%) |
| BenchmarkEditorViewMemory/history-branch-minimap-on/10MiB | 95.5 ms | 137 MiB | 30143 | edit-delta-B/doc: 34800000, retained-B: 40.8 MiB, retained/text-byte: 4.079 | -0.3% ns/op, allocs = | ⚠️ over: retained-B 40.8 MiB > 17 MiB (+140%) |
| BenchmarkEditorViewMemory/history-undo-redo-minimap-off/10MiB | 92.7 ms | 134 MiB | 30087 | edit-delta-B/doc: 44640000, retained-B: 43.5 MiB, retained/text-byte: 4.346 | -3.6% ns/op, allocs = | ⚠️ over: retained-B 43.5 MiB > 17 MiB (+156%) |
| BenchmarkEditorViewMemory/history-undo-redo-minimap-on/10MiB | 98.7 ms | 137 MiB | 30120 | edit-delta-B/doc: 45960000, retained-B: 44.8 MiB, retained/text-byte: 4.476 | -1.6% ns/op, allocs = | ⚠️ over: retained-B 44.8 MiB > 17 MiB (+163%) |
| BenchmarkEditorViewMemory/history-close-multiple-minimap-off/10MiB | 150 ms | 218 MiB | 54805 | after-close-B: 1.13 KiB, edit-delta-B/doc: 22320000, retained-B: 28.8 MiB, retained/text-byte: 2.884 | -3.3% ns/op, allocs = | ⚠️ over: retained-B 28.8 MiB > 17 MiB (+70%) |
| BenchmarkEditorViewMemory/history-close-multiple-minimap-on/10MiB | 155 ms | 226 MiB | 54849 | after-close-B: 1.13 KiB, edit-delta-B/doc: 23620000, retained-B: 31 MiB, retained/text-byte: 3.095 | -3.1% ns/op, allocs = | ⚠️ over: retained-B 31 MiB > 17 MiB (+82%) |
| BenchmarkEditorViewReload/go/100KiB | 243 ns (not judged: CPU differs from the reference machine) | 229 B | 0 |  | -2.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewReload/go/10MiB | 296 ns (not judged: CPU differs from the reference machine) | 229 B | 0 |  | -3.8% ns/op, allocs = | ✅ within (scale 1.22x vs 100KiB <= 2x) |
| BenchmarkEditorViewWrapSettle/100KiB | 468 µs | 200 KiB | 627.5 | frames: 1, gc-pause-max-ns: 80790, max-cpu-ns: 700200, mutex-wait-ns: 370500, over-25ms: 0, over-5ms: 0, sched-wait-over-1ms: 0, sched-wait-over-5ms: 0, worst-cpu-ns: 700200, worst-ns: 829600 | -2.3% ns/op, allocs -3 | — no budget |
| BenchmarkEditorViewWrapSettle/10MiB | 33.8 ms | 2.52 MiB | 2194 | frames: 1122, gc-pause-max-ns: 0, max-cpu-ns: 291600, mutex-wait-ns: 0, over-25ms: 0, over-5ms: 0, sched-wait-over-1ms: 0, sched-wait-over-5ms: 0, worst-cpu-ns: 289600, worst-ns: 292000 | -2.3% ns/op, allocs -1 | — no budget |
| BenchmarkEditorViewWorstFrame/open-wrap/100KiB | 596 µs | 199 KiB | 627 | p99-ns: 556500, worst-ns: 875400 | -0.5% ns/op, allocs = | — no budget |
| BenchmarkEditorViewWorstFrame/open-wrap/10MiB | 4.89 ms | 284 KiB | 617 | p99-ns: 319000, worst-ns: 319000 | -1.1% ns/op, allocs = | — no budget |
| BenchmarkEditorViewWorstFrame/resize-wrap/100KiB | 284 µs | 655 B | 30 | p99-ns: 368800, worst-ns: 441200 | -2.2% ns/op, allocs = | — no budget |
| BenchmarkEditorViewWorstFrame/resize-wrap/10MiB | 68.8 µs | 624 B | 30 | p99-ns: 76810, worst-ns: 94000 | -1.9% ns/op, allocs = | — no budget |
| BenchmarkEditorViewWorstFrame/jump-wrap/100KiB | 65.5 µs | 5.23 KiB | 79 | p99-ns: 87460, worst-ns: 124000 | -6.0% ns/op, allocs -2 | — no budget |
| BenchmarkEditorViewWorstFrame/jump-wrap/10MiB | 70.4 µs | 7.33 KiB | 71.5 | p99-ns: 113800, worst-ns: 348300 | -1.4% ns/op, allocs +1 | — no budget |
| BenchmarkEditorViewWorstFrame/jump/100KiB | 63.5 µs | 2.05 KiB | 14 | p99-ns: 78060, worst-ns: 116800 | -0.7% ns/op, allocs = | — no budget |
| BenchmarkEditorViewWorstFrame/jump/10MiB | 54.4 µs | 2.75 KiB | 14 | p99-ns: 70560, worst-ns: 89790 | -0.1% ns/op, allocs = | — no budget |
| BenchmarkEditorViewWorstFrame/fold/100KiB | 60.3 µs | 4.11 KiB | 40 | p99-ns: 80400, worst-ns: 154900 | -0.5% ns/op, allocs = | — no budget |
| BenchmarkEditorViewWorstFrame/fold/10MiB | 46.8 µs | 3.76 KiB | 30 | p99-ns: 71460, worst-ns: 140700 | -1.1% ns/op, allocs = | — no budget |

This report never fails the build; overruns are findings to fix or to justify in the PR.

