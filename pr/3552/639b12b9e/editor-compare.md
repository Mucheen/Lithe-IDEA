189 of 189 benchmarks have a base result
REGRESSION BenchmarkEditorViewPacedFrames/open-wrap/10MiB: 3716 allocs/op, was 3715
REGRESSION BenchmarkEditorViewPacedFrames/scroll/10MiB: 1226 allocs/op, was 1219
REGRESSION BenchmarkEditorViewMemory/history-branch-minimap-on/10MiB: 30143 allocs/op, was 30142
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
| BenchmarkEditorRopeBuild/go/100KiB | 9.24 µs (not judged: CPU differs from the reference machine) | 112 KiB | 69 | MB/s: 11090 | -0.3% ns/op, allocs = | — not judged |
| BenchmarkEditorRopeBuild/go/10MiB | 618 µs (not judged: CPU differs from the reference machine) | 10.8 MiB | 5897 | MB/s: 16970 | -1.2% ns/op, allocs = | — not judged |
| BenchmarkEditorRopeTypePair/go/100KiB | 200 ns (not judged: CPU differs from the reference machine) | 2.47 KiB | 6 |  | +3.5% ns/op, allocs = | ✅ within |
| BenchmarkEditorRopeTypePair/go/10MiB | 258 ns (not judged: CPU differs from the reference machine) | 2.91 KiB | 10 |  | -0.4% ns/op, allocs = | ✅ within (scale 1.29x vs 100KiB <= 2x) |
| BenchmarkEditorRopeLineStart/go/100KiB | 250 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.2% ns/op, allocs = | ✅ within |
| BenchmarkEditorRopeLineStart/go/10MiB | 331 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -1.7% ns/op, allocs = | ✅ within (scale 1.32x vs 100KiB <= 2x) |
| BenchmarkEditorRopeLineOf/go/100KiB | 25 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +1.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorRopeLineOf/go/10MiB | 42.2 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.8% ns/op, allocs = | ✅ within (scale 1.69x vs 100KiB <= 2x) |
| BenchmarkEditorRopeViewportLines/go/100KiB | 24.4 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.5% ns/op, allocs = | ✅ within |
| BenchmarkEditorRopeViewportLines/go/10MiB | 37 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.4% ns/op, allocs = | ✅ within (scale 1.52x vs 100KiB <= 2x) |
| BenchmarkEditorRopeBytes/go/100KiB | 4.29 µs (not judged: CPU differs from the reference machine) | 104 KiB | 1 | MB/s: 23910 | +10.8% ns/op, allocs = | — not judged |
| BenchmarkEditorRopeBytes/go/10MiB | 324 µs (not judged: CPU differs from the reference machine) | 10 MiB | 1 | MB/s: 32360 | +0.2% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxCandidates/go/100KiB | 70.1 µs (not judged: CPU differs from the reference machine) | 17.6 KiB | 54 |  | -1.8% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxCandidates/go/1MiB | 70 µs (not judged: CPU differs from the reference machine) | 18 KiB | 58 |  | -2.5% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxCandidates/java/100KiB | 66.6 µs (not judged: CPU differs from the reference machine) | 16.7 KiB | 58 |  | -0.6% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxCandidates/java/1MiB | 67.5 µs (not judged: CPU differs from the reference machine) | 17.2 KiB | 62 |  | +0.3% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxCandidates/markdown/100KiB | 65.3 µs (not judged: CPU differs from the reference machine) | 10.8 KiB | 170 |  | -2.2% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxCandidates/markdown/1MiB | 65.7 µs (not judged: CPU differs from the reference machine) | 11.2 KiB | 174 |  | -0.7% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxViewportCold/go/100KiB | 68.2 µs (not judged: CPU differs from the reference machine) | 90.1 KiB | 81 |  | -1.4% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxViewportCold/go/10MiB | 73.8 µs (not judged: CPU differs from the reference machine) | 109 KiB | 84 |  | -0.8% ns/op, allocs = | ✅ within (scale 1.08x vs 100KiB <= 2x) |
| BenchmarkEditorSyntaxViewportCold/java/100KiB | 78.3 µs (not judged: CPU differs from the reference machine) | 109 KiB | 83 |  | +0.3% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxViewportCold/java/10MiB | 72.8 µs (not judged: CPU differs from the reference machine) | 93.3 KiB | 81 |  | -0.3% ns/op, allocs = | ✅ within (scale 0.93x vs 100KiB <= 2x) |
| BenchmarkEditorSyntaxViewportCold/markdown/100KiB | 68.5 µs (not judged: CPU differs from the reference machine) | 108 KiB | 224 |  | -1.4% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxViewportCold/markdown/10MiB | 60.8 µs (not judged: CPU differs from the reference machine) | 99.5 KiB | 166 |  | -1.3% ns/op, allocs = | ✅ within (scale 0.89x vs 100KiB <= 2x) |
| BenchmarkEditorSyntaxViewportWarm/go/100KiB | 873 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxViewportWarm/go/10MiB | 942 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.6% ns/op, allocs = | ✅ within (scale 1.08x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxViewportWarm/java/100KiB | 903 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.9% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxViewportWarm/java/10MiB | 846 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -1.9% ns/op, allocs = | ✅ within (scale 0.94x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxViewportWarm/markdown/100KiB | 800 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxViewportWarm/markdown/10MiB | 799 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.4% ns/op, allocs = | ✅ within (scale 1.00x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeInLine/go/100KiB | 2.17 µs (not judged: CPU differs from the reference machine) | 2.47 KiB | 6 |  | +0.1% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxTypeInLine/go/10MiB | 2.25 µs (not judged: CPU differs from the reference machine) | 2.89 KiB | 10 |  | -1.9% ns/op, allocs = | ✅ within (scale 1.04x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeInLine/java/100KiB | 1.99 µs (not judged: CPU differs from the reference machine) | 2.47 KiB | 6 |  | -2.4% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxTypeInLine/java/10MiB | 2.09 µs (not judged: CPU differs from the reference machine) | 2.89 KiB | 10 |  | -1.8% ns/op, allocs = | ✅ within (scale 1.05x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeInLine/markdown/100KiB | 2 µs (not judged: CPU differs from the reference machine) | 2.47 KiB | 6 |  | -2.6% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxTypeInLine/markdown/10MiB | 2.09 µs (not judged: CPU differs from the reference machine) | 2.89 KiB | 10 |  | -0.7% ns/op, allocs = | ✅ within (scale 1.04x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeCatchUp/go/100KiB | 31.9 µs (not judged: CPU differs from the reference machine) | 3.02 KiB | 19 |  | -0.1% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxTypeCatchUp/go/10MiB | 36.8 µs (not judged: CPU differs from the reference machine) | 3.47 KiB | 23 |  | -1.1% ns/op, allocs = | ✅ within (scale 1.15x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeCatchUp/java/100KiB | 36.7 µs (not judged: CPU differs from the reference machine) | 3.03 KiB | 19 |  | -1.0% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxTypeCatchUp/java/10MiB | 29.2 µs (not judged: CPU differs from the reference machine) | 3.47 KiB | 23 |  | -0.3% ns/op, allocs = | ✅ within (scale 0.80x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeCatchUp/markdown/100KiB | 33.4 µs (not judged: CPU differs from the reference machine) | 4.73 KiB | 114 |  | -0.6% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxTypeCatchUp/markdown/10MiB | 28.9 µs (not judged: CPU differs from the reference machine) | 4.54 KiB | 83 |  | +0.2% ns/op, allocs = | ✅ within (scale 0.87x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxFullPass/go/100KiB | 1.02 ms (not judged: CPU differs from the reference machine) | 120 KiB | 599 | MB/s: 99.98 | +1.5% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxFullPass/java/100KiB | 989 µs (not judged: CPU differs from the reference machine) | 102 KiB | 573 | MB/s: 103.5 | +1.9% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxFullPass/markdown/100KiB | 534 µs (not judged: CPU differs from the reference machine) | 96.5 KiB | 1213 | MB/s: 192 | -0.5% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxFirstUse/go | 37.7 µs (not judged: CPU differs from the reference machine) | 78.3 KiB | 92 |  | -0.8% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxFirstUse/java | 40.7 µs (not judged: CPU differs from the reference machine) | 84.3 KiB | 93 |  | +1.7% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxFirstUse/markdown | 37 µs (not judged: CPU differs from the reference machine) | 74.9 KiB | 100 |  | +0.8% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxSemanticBuild/go/100KiB | 33.8 µs (not judged: CPU differs from the reference machine) | 35.4 KiB | 157 |  | -0.4% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxSemanticBuild/go/10MiB | 4.74 ms (not judged: CPU differs from the reference machine) | 3.38 MiB | 13853 |  | -0.4% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxSemanticBuild/longline/100KiB | 71.5 µs (not judged: CPU differs from the reference machine) | 608 KiB | 16 |  | -0.9% ns/op, allocs = | — not judged |
| BenchmarkEditorViewFrameJitter/idle | 9.92 µs | 16 B | 0 | gc-pause-max-ns: 0, max-cpu-ns: 50040, mutex-wait-ns: 0, over-25ms: 0, over-5ms: 0, sched-wait-over-1ms: 0, sched-wait-over-5ms: 0, seconds: 0.2324, worst-cpu-ns: 38540, worst-ns: 53810 | +0.1% ns/op, allocs = | — no budget |
| BenchmarkEditorViewFrameJitter/busy | 10.1 µs | 16 B | 0 | gc-pause-max-ns: 0, max-cpu-ns: 31190, mutex-wait-ns: 0, over-25ms: 0, over-5ms: 0, sched-wait-over-1ms: 0, sched-wait-over-5ms: 0, seconds: 0.2329, worst-cpu-ns: 25790, worst-ns: 33650 | +0.2% ns/op, allocs = | — no budget |
| BenchmarkEditorViewMinimapEdit/type/100KiB | 257 µs (not judged: CPU differs from the reference machine) | 3.18 KiB | 6 | minimap-px/op: 320000, minimap-rows/op: 373.5 | +0.3% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMinimapEdit/type/10MiB | 256 µs (not judged: CPU differs from the reference machine) | 3.84 KiB | 10 | minimap-px/op: 320000, minimap-rows/op: 377.5 | +0.0% ns/op, allocs = | ✅ within (scale 0.99x vs 100KiB <= 2x) |
| BenchmarkEditorViewMinimapEdit/enter/100KiB | 258 µs (not judged: CPU differs from the reference machine) | 3.19 KiB | 6 | minimap-px/op: 320000, minimap-rows/op: 372.5 | -0.8% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMinimapEdit/enter/10MiB | 259 µs (not judged: CPU differs from the reference machine) | 3.85 KiB | 10 | minimap-px/op: 320000, minimap-rows/op: 377.5 | +0.3% ns/op, allocs = | ✅ within (scale 1.01x vs 100KiB <= 2x) |
| BenchmarkEditorViewMinimapEdit/caret/100KiB | 12.5 µs (not judged: CPU differs from the reference machine) | 32 B | 0 | minimap-px/op: 0, minimap-rows/op: 0 | -0.8% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMinimapEdit/caret/10MiB | 11.4 µs (not judged: CPU differs from the reference machine) | 32 B | 0 | minimap-px/op: 0, minimap-rows/op: 0 | -0.4% ns/op, allocs = | ✅ within (scale 0.92x vs 100KiB <= 2x) |
| BenchmarkEditorViewPacedFrames/open-wrap/100KiB | 243 ms | 1.11 MiB | 3028 | dropped: 0, frames: 30, late-max-ns: 2272000, paint-max-ns: 1158000, wake-max-ns: 1964000 | -0.2% ns/op, allocs +17 | — no budget |
| BenchmarkEditorViewPacedFrames/open-wrap/10MiB | 243 ms | 3.3 MiB | 3709 | dropped: 0, frames: 30, late-max-ns: 2257000, paint-max-ns: 401400, wake-max-ns: 2022000 | -0.2% ns/op, allocs -1 | — no budget |
| BenchmarkEditorViewPacedFrames/scroll/100KiB | 993 ms | 3.37 MiB | 10016 | dropped: 0, frames: 120, late-max-ns: 2392000, paint-max-ns: 729400, wake-max-ns: 2044000 | -0.1% ns/op, allocs -2 | — no budget |
| BenchmarkEditorViewPacedFrames/scroll/10MiB | 993 ms | 2.47 MiB | 1218 | dropped: 0, frames: 120, late-max-ns: 2433000, paint-max-ns: 552700, wake-max-ns: 2029000 | -0.1% ns/op, allocs +1 | — no budget |
| BenchmarkEditorViewPaint/plain/100KiB | 9.33 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -1.7% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/plain/10MiB | 8.15 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.5% ns/op, allocs = | ✅ within (scale 0.87x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/large-fold/100KiB | 16.1 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.3% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/large-fold/10MiB | 17.1 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.3% ns/op, allocs = | ✅ within (scale 1.07x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/go/100KiB | 12.4 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.6% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/go/10MiB | 9.93 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.7% ns/op, allocs = | ✅ within (scale 0.80x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/indent-guides/100KiB | 15.2 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/indent-guides/10MiB | 13.4 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -1.0% ns/op, allocs = | ✅ within (scale 0.88x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/java/100KiB | 13.4 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -1.2% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/java/10MiB | 10 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.2% ns/op, allocs = | ✅ within (scale 0.75x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/wrap/100KiB | 12.3 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.1% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/wrap/10MiB | 10.1 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.6% ns/op, allocs = | ✅ within (scale 0.82x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/minimap/100KiB | 12.5 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.6% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/minimap/10MiB | 10.1 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.6% ns/op, allocs = | ✅ within (scale 0.81x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/longline/100KiB | 3.52 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.8% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/longline/10MiB | 3.53 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.1% ns/op, allocs = | ✅ within (scale 1.00x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/longline-wrap/100KiB | 24.9 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.7% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/longline-wrap/10MiB | 28.3 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.6% ns/op, allocs = | ✅ within (scale 1.14x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/cjk/100KiB | 15.7 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/cjk/10MiB | 13.2 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.1% ns/op, allocs = | ✅ within (scale 0.84x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/mixed/100KiB | 16.6 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.3% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/mixed/10MiB | 17.6 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.1% ns/op, allocs = | ✅ within (scale 1.07x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/selection/100KiB | 12.5 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.6% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/selection/10MiB | 10.1 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.3% ns/op, allocs = | ✅ within (scale 0.81x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/markers/100KiB | 17.1 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.1% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/markers/10MiB | 14.1 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.4% ns/op, allocs = | ✅ within (scale 0.83x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/colors/100KiB | 13.2 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/colors/10MiB | 10.5 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.4% ns/op, allocs = | ✅ within (scale 0.80x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/gutter/100KiB | 14.2 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.1% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/gutter/10MiB | 11.6 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.1% ns/op, allocs = | ✅ within (scale 0.82x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewType/go/100KiB | 31.6 µs (not judged: CPU differs from the reference machine) | 2.78 KiB | 6 |  | -0.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewType/go/10MiB | 25.5 µs (not judged: CPU differs from the reference machine) | 3.2 KiB | 10 |  | -0.5% ns/op, allocs = | ✅ within (scale 0.81x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/longline/100KiB | 5.66 µs (not judged: CPU differs from the reference machine) | 1.84 KiB | 6 |  | +0.6% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewType/longline/10MiB | 6.23 µs (not judged: CPU differs from the reference machine) | 2.28 KiB | 10 |  | +0.3% ns/op, allocs = | ✅ within (scale 1.10x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/longline-wrap/100KiB | 34.5 µs (not judged: CPU differs from the reference machine) | 2.25 KiB | 8 |  | +0.2% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewType/longline-wrap/10MiB | 40.7 µs (not judged: CPU differs from the reference machine) | 2.86 KiB | 13 |  | +0.0% ns/op, allocs = | ✅ within (scale 1.18x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/minimap/100KiB | 255 µs (not judged: CPU differs from the reference machine) | 3.14 KiB | 6 |  | +0.5% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewType/minimap/10MiB | 251 µs (not judged: CPU differs from the reference machine) | 3.78 KiB | 10 |  | +0.1% ns/op, allocs = | ✅ within (scale 0.98x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/longline-wrap-minimap/100KiB | 355 µs (not judged: CPU differs from the reference machine) | 3.72 KiB | 20 |  | -0.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewType/longline-wrap-minimap/10MiB | 366 µs (not judged: CPU differs from the reference machine) | 4.61 KiB | 31 |  | -0.5% ns/op, allocs = | ✅ within (scale 1.03x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/colors/100KiB | 33.2 µs (not judged: CPU differs from the reference machine) | 2.78 KiB | 6 |  | +0.1% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewType/colors/10MiB | 27.9 µs (not judged: CPU differs from the reference machine) | 3.2 KiB | 10 |  | -0.2% ns/op, allocs = | ✅ within (scale 0.84x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/wrap/100KiB | 24.4 µs (not judged: CPU differs from the reference machine) | 2.77 KiB | 7 |  | +0.2% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewType/wrap/10MiB | 25.2 µs (not judged: CPU differs from the reference machine) | 3.2 KiB | 10 |  | -0.2% ns/op, allocs = | ✅ within (scale 1.03x vs 100KiB <= 2x) |
| BenchmarkEditorViewEnter/go/100KiB | 26.2 µs (not judged: CPU differs from the reference machine) | 2.76 KiB | 6 |  | -0.1% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewEnter/go/10MiB | 23.4 µs (not judged: CPU differs from the reference machine) | 3.19 KiB | 10 |  | -0.1% ns/op, allocs = | ✅ within (scale 0.89x vs 100KiB <= 2x) |
| BenchmarkEditorViewUndoRedo/go/100KiB | 31.5 µs (not judged: CPU differs from the reference machine) | 10 B | 0 |  | -1.2% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewUndoRedo/go/10MiB | 25 µs (not judged: CPU differs from the reference machine) | 8 B | 0 |  | -0.3% ns/op, allocs = | ✅ within (scale 0.79x vs 100KiB <= 2x) |
| BenchmarkEditorViewCaretMove/go/100KiB | 13.2 µs (not judged: CPU differs from the reference machine) | 32 B | 0 |  | -0.9% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewCaretMove/go/10MiB | 11.7 µs (not judged: CPU differs from the reference machine) | 32 B | 0 |  | -1.0% ns/op, allocs = | ✅ within (scale 0.88x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPageMove/go/100KiB | 13.3 µs (not judged: CPU differs from the reference machine) | 32 B | 0 |  | -1.6% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPageMove/go/10MiB | 12.9 µs (not judged: CPU differs from the reference machine) | 32 B | 0 |  | -0.6% ns/op, allocs = | ✅ within (scale 0.97x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewScroll/go/100KiB | 12.8 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewScroll/go/10MiB | 10.3 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.3% ns/op, allocs = | ✅ within (scale 0.81x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewScroll/large-fold/100KiB | 16.4 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewScroll/large-fold/10MiB | 17.6 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -0.7% ns/op, allocs = | ✅ within (scale 1.07x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaste/go/100KiB | 829 µs (not judged: CPU differs from the reference machine) | 1.09 MiB | 666 |  | -0.5% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPaste/go/10MiB | 854 µs (not judged: CPU differs from the reference machine) | 1.1 MiB | 727 |  | -0.7% ns/op, allocs = | ✅ within (scale 1.03x vs 100KiB <= 2x) |
| BenchmarkEditorViewOpen/go/100KiB | 74.6 µs (not judged: CPU differs from the reference machine) | 121 KiB | 515 |  | -0.4% ns/op, allocs = | — not judged |
| BenchmarkEditorViewOpen/go/10MiB | 75 µs (not judged: CPU differs from the reference machine) | 121 KiB | 514 |  | -0.2% ns/op, allocs = | ✅ within (scale 1.01x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/java/100KiB | 76.2 µs (not judged: CPU differs from the reference machine) | 121 KiB | 515 |  | -2.6% ns/op, allocs = | — not judged |
| BenchmarkEditorViewOpen/java/10MiB | 76.9 µs (not judged: CPU differs from the reference machine) | 121 KiB | 514 |  | -0.1% ns/op, allocs = | ✅ within (scale 1.01x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/json/100KiB | 62.8 µs (not judged: CPU differs from the reference machine) | 120 KiB | 515 |  | +0.2% ns/op, allocs = | — not judged |
| BenchmarkEditorViewOpen/json/10MiB | 62.9 µs (not judged: CPU differs from the reference machine) | 119 KiB | 514 |  | -0.5% ns/op, allocs = | ✅ within (scale 1.00x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/markdown/100KiB | 80.2 µs (not judged: CPU differs from the reference machine) | 125 KiB | 521 |  | +0.2% ns/op, allocs = | — not judged |
| BenchmarkEditorViewOpen/markdown/10MiB | 80.6 µs (not judged: CPU differs from the reference machine) | 125 KiB | 520 |  | -0.5% ns/op, allocs = | ✅ within (scale 1.00x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/log/100KiB | 91.9 µs (not judged: CPU differs from the reference machine) | 120 KiB | 512 |  | +0.0% ns/op, allocs = | — not judged |
| BenchmarkEditorViewOpen/log/10MiB | 92.2 µs (not judged: CPU differs from the reference machine) | 120 KiB | 512 |  | -0.8% ns/op, allocs = | ✅ within (scale 1.00x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/mixed/100KiB | 82.6 µs (not judged: CPU differs from the reference machine) | 122 KiB | 517 |  | -0.2% ns/op, allocs = | — not judged |
| BenchmarkEditorViewOpen/mixed/10MiB | 83.6 µs (not judged: CPU differs from the reference machine) | 122 KiB | 517 |  | -0.0% ns/op, allocs = | ✅ within (scale 1.01x vs 100KiB <= 4x) |
| BenchmarkEditorViewPrepareReload/go/100KiB | 104 µs (not judged: CPU differs from the reference machine) | 112 KiB | 69 | MB/s: 982 | -1.3% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/go/10MiB | 4.71 ms (not judged: CPU differs from the reference machine) | 11 MiB | 5907 | MB/s: 2225 | +0.1% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/java/100KiB | 96.8 µs (not judged: CPU differs from the reference machine) | 112 KiB | 69 | MB/s: 1058 | -2.0% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/java/10MiB | 4.36 ms (not judged: CPU differs from the reference machine) | 11 MiB | 5904 | MB/s: 2406 | -0.2% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/json/100KiB | 115 µs (not judged: CPU differs from the reference machine) | 112 KiB | 69 | MB/s: 887.9 | -0.3% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/json/10MiB | 12 ms (not judged: CPU differs from the reference machine) | 10.8 MiB | 5836 | MB/s: 877.5 | -21.5% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/markdown/100KiB | 71.7 µs (not judged: CPU differs from the reference machine) | 112 KiB | 70 | MB/s: 1429 | +0.6% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/markdown/10MiB | 3.12 ms (not judged: CPU differs from the reference machine) | 10.9 MiB | 5993 | MB/s: 3366 | -0.7% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/log/100KiB | 36 µs (not judged: CPU differs from the reference machine) | 112 KiB | 70 | MB/s: 2850 | -1.5% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/log/10MiB | 2.03 ms (not judged: CPU differs from the reference machine) | 10.9 MiB | 6007 | MB/s: 5170 | -0.8% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/mixed/100KiB | 59.4 µs (not judged: CPU differs from the reference machine) | 112 KiB | 70 | MB/s: 1724 | -0.5% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/mixed/10MiB | 3.12 ms (not judged: CPU differs from the reference machine) | 10.9 MiB | 6005 | MB/s: 3357 | -0.5% ns/op, allocs = | — not judged |
| BenchmarkEditorViewRewrap/go/100KiB | 53 µs (not judged: CPU differs from the reference machine) | 256 B | 15 |  | -0.6% ns/op, allocs = | — not judged |
| BenchmarkEditorViewRewrap/go/10MiB | 15.5 µs (not judged: CPU differs from the reference machine) | 151 B | 9 |  | -0.6% ns/op, allocs = | — not judged |
| BenchmarkEditorViewMemory/go/100KiB | 1.53 ms | 238 KiB | 623 | retained-B: 76 KiB, retained/text-byte: 0.7603 | +0.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/go/10MiB | 6.42 ms | 11.1 MiB | 6460 | retained-B: 902 KiB, retained/text-byte: 0.08804 | +0.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/json/100KiB | 1.5 ms | 237 KiB | 623 | retained-B: 76 KiB, retained/text-byte: 0.7594 | +0.3% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/json/10MiB | 13.5 ms | 10.9 MiB | 6389 | retained-B: 710 KiB, retained/text-byte: 0.06934 | -17.6% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/markdown/100KiB | 1.49 ms | 243 KiB | 630 | retained-B: 78.4 KiB, retained/text-byte: 0.783 | +1.2% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/markdown/10MiB | 4.84 ms | 11 MiB | 6552 | retained-B: 836 KiB, retained/text-byte: 0.08162 | +0.3% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/mixed/100KiB | 1.5 ms | 240 KiB | 626 | retained-B: 76.8 KiB, retained/text-byte: 0.7674 | +1.6% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/mixed/10MiB | 4.86 ms | 11 MiB | 6561 | retained-B: 803 KiB, retained/text-byte: 0.07842 | -0.1% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-typing-minimap-off/100KiB | 7.33 ms | 909 KiB | 2792 | edit-delta-B/doc: 188800, retained-B: 359 KiB, retained/text-byte: 3.59 | -0.1% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-typing-minimap-on/100KiB | 63.3 ms | 3.5 MiB | 2810 | edit-delta-B/doc: 1479000, retained-B: 1.61 MiB, retained/text-byte: 16.52 | +0.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-replace-minimap-off/100KiB | 2.9 ms | 2.76 MiB | 1230 | edit-delta-B/doc: 920900, retained-B: 974 KiB, retained/text-byte: 9.736 | +0.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-replace-minimap-on/100KiB | 4.94 ms | 5.44 MiB | 1263 | edit-delta-B/doc: 2236000, retained-B: 2.26 MiB, retained/text-byte: 23.13 | +0.1% ns/op, allocs = | ⚠️ over: retained-B 2.26 MiB > 2.15 MiB (+5%) |
| BenchmarkEditorViewMemory/history-branch-minimap-off/100KiB | 2.59 ms | 1.51 MiB | 953 | edit-delta-B/doc: 353500, retained-B: 522 KiB, retained/text-byte: 5.22 | +1.3% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-branch-minimap-on/100KiB | 4.22 ms | 4.17 MiB | 984 | edit-delta-B/doc: 1662000, retained-B: 1.81 MiB, retained/text-byte: 18.55 | +0.3% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-undo-redo-minimap-off/100KiB | 2.64 ms | 1.5 MiB | 936 | edit-delta-B/doc: 464000, retained-B: 528 KiB, retained/text-byte: 5.275 | +1.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-undo-redo-minimap-on/100KiB | 4.46 ms | 4.18 MiB | 969 | edit-delta-B/doc: 1778000, retained-B: 1.82 MiB, retained/text-byte: 18.66 | -0.5% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-close-multiple-minimap-off/100KiB | 3.82 ms | 2.6 MiB | 2286 | after-close-B: 25.2 B, edit-delta-B/doc: 232900, retained-B: 373 KiB, retained/text-byte: 3.729 | +0.9% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-close-multiple-minimap-on/100KiB | 6.02 ms | 10.5 MiB | 2349 | after-close-B: 40.4 B, edit-delta-B/doc: 1533000, retained-B: 2.48 MiB, retained/text-byte: 25.36 | -0.7% ns/op, allocs = | ⚠️ over: retained-B 2.48 MiB > 2.15 MiB (+15%) |
| BenchmarkEditorViewMemory/history-typing-minimap-off/10MiB | 13.4 ms | 11.9 MiB | 9714 | edit-delta-B/doc: 220000, retained-B: 10.5 MiB, retained/text-byte: 1.047 | -1.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-typing-minimap-on/10MiB | 68.2 ms | 14.5 MiB | 9732 | edit-delta-B/doc: 1511000, retained-B: 9.05 MiB, retained/text-byte: 0.9048 | +0.3% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/history-replace-minimap-off/10MiB | 85.5 ms | 258 MiB | 53683 | edit-delta-B/doc: 44650000, retained-B: 43.5 MiB, retained/text-byte: 4.346 | -0.8% ns/op, allocs = | ⚠️ over: retained-B 43.5 MiB > 17 MiB (+156%) |
| BenchmarkEditorViewMemory/history-replace-minimap-on/10MiB | 88.2 ms | 260 MiB | 53716 | edit-delta-B/doc: 45960000, retained-B: 44.8 MiB, retained/text-byte: 4.477 | -1.2% ns/op, allocs = | ⚠️ over: retained-B 44.8 MiB > 17 MiB (+163%) |
| BenchmarkEditorViewMemory/history-branch-minimap-off/10MiB | 47.1 ms | 134 MiB | 30111 | edit-delta-B/doc: 33490000, retained-B: 40.8 MiB, retained/text-byte: 4.082 | -1.0% ns/op, allocs = | ⚠️ over: retained-B 40.8 MiB > 17 MiB (+140%) |
| BenchmarkEditorViewMemory/history-branch-minimap-on/10MiB | 49 ms | 137 MiB | 30142 | edit-delta-B/doc: 34800000, retained-B: 42.1 MiB, retained/text-byte: 4.213 | -0.7% ns/op, allocs = | ⚠️ over: retained-B 42.1 MiB > 17 MiB (+148%) |
| BenchmarkEditorViewMemory/history-undo-redo-minimap-off/10MiB | 47.7 ms | 134 MiB | 30086 | edit-delta-B/doc: 44640000, retained-B: 43.5 MiB, retained/text-byte: 4.345 | -2.4% ns/op, allocs = | ⚠️ over: retained-B 43.5 MiB > 17 MiB (+156%) |
| BenchmarkEditorViewMemory/history-undo-redo-minimap-on/10MiB | 49.9 ms | 137 MiB | 30119 | edit-delta-B/doc: 45960000, retained-B: 44.8 MiB, retained/text-byte: 4.476 | -1.1% ns/op, allocs = | ⚠️ over: retained-B 44.8 MiB > 17 MiB (+163%) |
| BenchmarkEditorViewMemory/history-close-multiple-minimap-off/10MiB | 77.4 ms | 218 MiB | 54780 | after-close-B: 768 B, edit-delta-B/doc: 22320000, retained-B: 28.8 MiB, retained/text-byte: 2.884 | -1.2% ns/op, allocs = | ⚠️ over: retained-B 28.8 MiB > 17 MiB (+70%) |
| BenchmarkEditorViewMemory/history-close-multiple-minimap-on/10MiB | 80.8 ms | 226 MiB | 54849 | after-close-B: 768 B, edit-delta-B/doc: 23620000, retained-B: 31 MiB, retained/text-byte: 3.095 | -1.3% ns/op, allocs = | ⚠️ over: retained-B 31 MiB > 17 MiB (+82%) |
| BenchmarkEditorViewReload/go/100KiB | 127 ns (not judged: CPU differs from the reference machine) | 229 B | 0 |  | +1.8% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewReload/go/10MiB | 154 ns (not judged: CPU differs from the reference machine) | 229 B | 0 |  | +0.8% ns/op, allocs = | ✅ within (scale 1.21x vs 100KiB <= 2x) |
| BenchmarkEditorViewWrapSettle/100KiB | 250 µs | 199 KiB | 627 | frames: 1, gc-pause-max-ns: 126700, max-cpu-ns: 378600, mutex-wait-ns: 365500, over-25ms: 0, over-5ms: 0, sched-wait-over-1ms: 0, sched-wait-over-5ms: 0, worst-cpu-ns: 373400, worst-ns: 455200 | -1.2% ns/op, allocs +1 | — no budget |
| BenchmarkEditorViewWrapSettle/10MiB | 17.7 ms | 2.51 MiB | 2192 | frames: 1126, gc-pause-max-ns: 0, max-cpu-ns: 159700, mutex-wait-ns: 84160, over-25ms: 0, over-5ms: 0, sched-wait-over-1ms: 0, sched-wait-over-5ms: 0, worst-cpu-ns: 159700, worst-ns: 168400 | -1.7% ns/op, allocs = | — no budget |
| BenchmarkEditorViewWorstFrame/open-wrap/100KiB | 306 µs | 199 KiB | 627 | p99-ns: 257000, worst-ns: 449100 | -0.5% ns/op, allocs -1 | — no budget |
| BenchmarkEditorViewWorstFrame/open-wrap/10MiB | 2.55 ms | 278 KiB | 616 | p99-ns: 151900, worst-ns: 151900 | -0.0% ns/op, allocs = | — no budget |
| BenchmarkEditorViewWorstFrame/resize-wrap/100KiB | 153 µs | 637 B | 30 | p99-ns: 196600, worst-ns: 238500 | +2.1% ns/op, allocs = | — no budget |
| BenchmarkEditorViewWorstFrame/resize-wrap/10MiB | 39.6 µs | 621 B | 30 | p99-ns: 45520, worst-ns: 54350 | +2.2% ns/op, allocs = | — no budget |
| BenchmarkEditorViewWorstFrame/jump-wrap/100KiB | 41.2 µs | 5.22 KiB | 80 | p99-ns: 51940, worst-ns: 64630 | -5.0% ns/op, allocs +2 | — no budget |
| BenchmarkEditorViewWorstFrame/jump-wrap/10MiB | 36.4 µs | 6.77 KiB | 69 | p99-ns: 57100, worst-ns: 145900 | -1.9% ns/op, allocs -1 | — no budget |
| BenchmarkEditorViewWorstFrame/jump/100KiB | 37.8 µs | 2.07 KiB | 15.5 | p99-ns: 46560, worst-ns: 79600 | -2.6% ns/op, allocs +1 | — no budget |
| BenchmarkEditorViewWorstFrame/jump/10MiB | 28.4 µs | 2.73 KiB | 14 | p99-ns: 38460, worst-ns: 56420 | +0.0% ns/op, allocs = | — no budget |
| BenchmarkEditorViewWorstFrame/fold/100KiB | 34.9 µs | 4.12 KiB | 39 | p99-ns: 46230, worst-ns: 89600 | +3.5% ns/op, allocs = | — no budget |
| BenchmarkEditorViewWorstFrame/fold/10MiB | 26 µs | 3.74 KiB | 30 | p99-ns: 43060, worst-ns: 86520 | -0.6% ns/op, allocs = | — no budget |

This report never fails the build; overruns are findings to fix or to justify in the PR.

