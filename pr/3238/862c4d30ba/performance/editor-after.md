# Editor performance report

- Machine: darwin/arm64, Apple M5
- Reference machine: m4-mbp (physical), Apple M4
- Time budgets: not judged: CPU differs from the reference machine
- Large size: 10MiB
- Samples: 6 per benchmark
- Base machine: darwin/arm64, Apple M5

Summary: 163 results, 102 within budget, 0 over budget, 18 without budget, 43 not judged

| Benchmark | ns/op | B/op | allocs/op | extra metrics | vs base | Budget |
| --- | ---: | ---: | ---: | --- | --- | --- |
| BenchmarkEditorRopeBuild/go/100KiB | 10.7 µs (not judged: CPU differs from the reference machine) | 109 KiB | 68 | MB/s: 9578 | -2.8% ns/op, allocs = | — not judged |
| BenchmarkEditorRopeBuild/go/10MiB | 741 µs (not judged: CPU differs from the reference machine) | 10.5 MiB | 5896 | MB/s: 14150 | -19.3% ns/op, allocs = | — not judged |
| BenchmarkEditorRopeTypePair/go/100KiB | 257 ns (not judged: CPU differs from the reference machine) | 2.44 KiB | 7 |  | -9.3% ns/op, allocs = | ✅ within |
| BenchmarkEditorRopeTypePair/go/10MiB | 460 ns (not judged: CPU differs from the reference machine) | 3.02 KiB | 13 |  | -13.9% ns/op, allocs = | ✅ within (scale 1.79x vs 100KiB <= 2x) |
| BenchmarkEditorRopeLineStart/go/100KiB | 260 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -8.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorRopeLineStart/go/10MiB | 319 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -12.6% ns/op, allocs = | ✅ within (scale 1.23x vs 100KiB <= 2x) |
| BenchmarkEditorRopeLineOf/go/100KiB | 25.1 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -4.2% ns/op, allocs = | ✅ within |
| BenchmarkEditorRopeLineOf/go/10MiB | 38.2 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -7.1% ns/op, allocs = | ✅ within (scale 1.52x vs 100KiB <= 2x) |
| BenchmarkEditorRopeViewportLines/go/100KiB | 25.8 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +0.2% ns/op, allocs = | ✅ within |
| BenchmarkEditorRopeViewportLines/go/10MiB | 38.2 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -4.9% ns/op, allocs = | ✅ within (scale 1.48x vs 100KiB <= 2x) |
| BenchmarkEditorRopeBytes/go/100KiB | 4.21 µs (not judged: CPU differs from the reference machine) | 104 KiB | 1 | MB/s: 24340 | -42.8% ns/op, allocs = | — not judged |
| BenchmarkEditorRopeBytes/go/10MiB | 447 µs (not judged: CPU differs from the reference machine) | 10 MiB | 1 | MB/s: 23460 | -13.7% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxCandidates/go/100KiB | 704 µs (not judged: CPU differs from the reference machine) | 52.7 KiB | 434 |  | -8.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxCandidates/go/1MiB | 665 µs (not judged: CPU differs from the reference machine) | 53.3 KiB | 440 |  | -12.2% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxCandidates/java/100KiB | 566 µs (not judged: CPU differs from the reference machine) | 52.5 KiB | 372 |  | -16.1% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxCandidates/java/1MiB | 562 µs (not judged: CPU differs from the reference machine) | 53.1 KiB | 378 |  | -38.6% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxCandidates/markdown/100KiB | 837 µs (not judged: CPU differs from the reference machine) | 41.3 KiB | 492 |  | -4.7% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxCandidates/markdown/1MiB | 840 µs (not judged: CPU differs from the reference machine) | 41.8 KiB | 498 |  | -3.6% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxViewportCold/go/100KiB | 1.03 ms (not judged: CPU differs from the reference machine) | 937 KiB | 632 |  | -8.8% ns/op, allocs -2 | — not judged |
| BenchmarkEditorSyntaxViewportCold/go/10MiB | 973 µs (not judged: CPU differs from the reference machine) | 961 KiB | 756 |  | -6.5% ns/op, allocs = | ✅ within (scale 0.94x vs 100KiB <= 2x) |
| BenchmarkEditorSyntaxViewportCold/java/100KiB | 598 µs (not judged: CPU differs from the reference machine) | 934 KiB | 543 |  | -18.6% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxViewportCold/java/10MiB | 559 µs (not judged: CPU differs from the reference machine) | 1.84 MiB | 447 |  | -8.9% ns/op, allocs = | ✅ within (scale 0.93x vs 100KiB <= 2x) |
| BenchmarkEditorSyntaxViewportCold/markdown/100KiB | 852 µs (not judged: CPU differs from the reference machine) | 1.85 MiB | 618 |  | -11.3% ns/op, allocs -11 | — not judged |
| BenchmarkEditorSyntaxViewportCold/markdown/10MiB | 854 µs (not judged: CPU differs from the reference machine) | 1.85 MiB | 663.5 |  | -13.4% ns/op, allocs -15 | ✅ within (scale 1.00x vs 100KiB <= 2x) |
| BenchmarkEditorSyntaxViewportWarm/go/100KiB | 845 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -6.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxViewportWarm/go/10MiB | 923 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -4.7% ns/op, allocs = | ✅ within (scale 1.09x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxViewportWarm/java/100KiB | 884 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -7.5% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxViewportWarm/java/10MiB | 818 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -7.8% ns/op, allocs = | ✅ within (scale 0.93x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxViewportWarm/markdown/100KiB | 783 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -7.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorSyntaxViewportWarm/markdown/10MiB | 834 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | +2.0% ns/op, allocs = | ✅ within (scale 1.06x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeInLine/go/100KiB | 2.44 µs (not judged: CPU differs from the reference machine) | 2.44 KiB | 7 |  | -7.4% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxTypeInLine/go/10MiB | 2.61 µs (not judged: CPU differs from the reference machine) | 2.98 KiB | 13 |  | -4.0% ns/op, allocs = | ✅ within (scale 1.07x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeInLine/java/100KiB | 2.33 µs (not judged: CPU differs from the reference machine) | 2.44 KiB | 7 |  | -3.4% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxTypeInLine/java/10MiB | 2.44 µs (not judged: CPU differs from the reference machine) | 2.98 KiB | 13 |  | -10.3% ns/op, allocs = | ✅ within (scale 1.04x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeInLine/markdown/100KiB | 2.37 µs (not judged: CPU differs from the reference machine) | 2.44 KiB | 7 |  | -7.6% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxTypeInLine/markdown/10MiB | 2.49 µs (not judged: CPU differs from the reference machine) | 2.99 KiB | 13 |  | -8.7% ns/op, allocs = | ✅ within (scale 1.05x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeCatchUp/go/100KiB | 460 µs (not judged: CPU differs from the reference machine) | 18.1 KiB | 203 |  | -4.4% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxTypeCatchUp/go/10MiB | 447 µs (not judged: CPU differs from the reference machine) | 27.4 KiB | 296 |  | -3.9% ns/op, allocs -1 | ✅ within (scale 0.97x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeCatchUp/java/100KiB | 255 µs (not judged: CPU differs from the reference machine) | 16.8 KiB | 171 |  | -3.1% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxTypeCatchUp/java/10MiB | 209 µs (not judged: CPU differs from the reference machine) | 13.5 KiB | 133 |  | -5.1% ns/op, allocs = | ✅ within (scale 0.82x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeCatchUp/markdown/100KiB | 303 µs (not judged: CPU differs from the reference machine) | 14.8 KiB | 168 |  | -5.1% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxTypeCatchUp/markdown/10MiB | 306 µs (not judged: CPU differs from the reference machine) | 15.6 KiB | 188 |  | -18.7% ns/op, allocs = | ✅ within (scale 1.01x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxFullPass/go/100KiB | 45.2 ms (not judged: CPU differs from the reference machine) | 9.72 MiB | 29201 | MB/s: 2.265 | -17.8% ns/op, allocs -361 | — not judged |
| BenchmarkEditorSyntaxFullPass/java/100KiB | 26.7 ms (not judged: CPU differs from the reference machine) | 8.68 MiB | 15552 | MB/s: 3.84 | -0.7% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxFullPass/markdown/100KiB | 22.5 ms (not judged: CPU differs from the reference machine) | 8.46 MiB | 16225 | MB/s: 4.555 | -4.0% ns/op, allocs -315 | — not judged |
| BenchmarkEditorSyntaxFirstUse/go | 2.98 ms (not judged: CPU differs from the reference machine) | 16.9 MiB | 34680 |  | -14.8% ns/op, allocs -7 | — not judged |
| BenchmarkEditorSyntaxFirstUse/java | 3.21 ms (not judged: CPU differs from the reference machine) | 30.6 MiB | 23141 |  | -8.7% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxFirstUse/markdown | 7.27 ms (not judged: CPU differs from the reference machine) | 35.3 MiB | 78340 |  | -12.0% ns/op, allocs -1 | — not judged |
| BenchmarkEditorSyntaxSemanticBuild/go/100KiB | 34.9 µs (not judged: CPU differs from the reference machine) | 35.4 KiB | 157 |  | -7.2% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxSemanticBuild/go/10MiB | 4.82 ms (not judged: CPU differs from the reference machine) | 3.38 MiB | 13853 |  | -11.2% ns/op, allocs = | — not judged |
| BenchmarkEditorSyntaxSemanticBuild/longline/100KiB | 75.2 µs (not judged: CPU differs from the reference machine) | 608 KiB | 16 |  | -12.4% ns/op, allocs = | — not judged |
| BenchmarkEditorViewFrameJitter/idle | 10.3 µs | 16 B | 0 | gc-pause-max-ns: 0, max-cpu-ns: 40750, mutex-wait-ns: 0, over-25ms: 0, over-5ms: 0, sched-wait-over-1ms: 0, sched-wait-over-5ms: 0, seconds: 0.2353, worst-cpu-ns: 32080, worst-ns: 44230 | -7.1% ns/op, allocs = | — no budget |
| BenchmarkEditorViewFrameJitter/busy | 19.8 µs | 16 B | 0 | gc-pause-max-ns: 0, max-cpu-ns: 33980, mutex-wait-ns: 0, over-25ms: 3.5, over-5ms: 4.5, sched-wait-over-1ms: 1.5, sched-wait-over-5ms: 1.5, seconds: 0.2354, worst-cpu-ns: 19940, worst-ns: 30060000 | -7.0% ns/op, allocs = | — no budget |
| BenchmarkEditorViewPacedFrames/open-wrap/100KiB | 243 ms | 1.42 MiB | 11981 | dropped: 0, frames: 30, late-max-ns: 1713000, paint-max-ns: 1060000, wake-max-ns: 1501000 | +0.2% ns/op, allocs -2 | — no budget |
| BenchmarkEditorViewPacedFrames/open-wrap/10MiB | 243 ms | 3.51 MiB | 11689 | dropped: 1, frames: 29, late-max-ns: 14810000, paint-max-ns: 357000, wake-max-ns: 14760000 | +0.1% ns/op, allocs = | — no budget |
| BenchmarkEditorViewPacedFrames/scroll/100KiB | 993 ms | 6.51 MiB | 52806 | dropped: 0, frames: 120, late-max-ns: 4700000, paint-max-ns: 2655000, wake-max-ns: 1816000 | +0.1% ns/op, allocs = | — no budget |
| BenchmarkEditorViewPacedFrames/scroll/10MiB | 993 ms | 5.49 MiB | 44835 | dropped: 0, frames: 120, late-max-ns: 5215000, paint-max-ns: 3407000, wake-max-ns: 3042000 | +0.0% ns/op, allocs = | — no budget |
| BenchmarkEditorViewPaint/plain/100KiB | 9.39 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -60.5% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/plain/10MiB | 8.26 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -39.6% ns/op, allocs = | ✅ within (scale 0.88x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/large-fold/100KiB | 16.3 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -26.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/large-fold/10MiB | 17.3 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -23.1% ns/op, allocs = | ✅ within (scale 1.07x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/go/100KiB | 12.6 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -12.6% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/go/10MiB | 10 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -8.7% ns/op, allocs = | ✅ within (scale 0.80x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/indent-guides/100KiB | 15.5 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -6.8% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/indent-guides/10MiB | 13.5 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -6.9% ns/op, allocs = | ✅ within (scale 0.87x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/java/100KiB | 13.7 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -8.2% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/java/10MiB | 10.4 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -7.8% ns/op, allocs = | ✅ within (scale 0.76x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/wrap/100KiB | 12.4 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -8.9% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/wrap/10MiB | 10.2 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -7.0% ns/op, allocs = | ✅ within (scale 0.82x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/minimap/100KiB | 12.7 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -6.2% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/minimap/10MiB | 10.6 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -4.9% ns/op, allocs = | ✅ within (scale 0.84x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/longline/100KiB | 3.98 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -10.3% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/longline/10MiB | 4.01 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -9.2% ns/op, allocs = | ✅ within (scale 1.01x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/longline-wrap/100KiB | 25.6 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -16.3% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/longline-wrap/10MiB | 29.5 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -7.7% ns/op, allocs = | ✅ within (scale 1.15x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/cjk/100KiB | 15.9 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -10.3% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/cjk/10MiB | 13 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -9.3% ns/op, allocs = | ✅ within (scale 0.82x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/mixed/100KiB | 16.8 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -13.1% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/mixed/10MiB | 17.8 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -8.3% ns/op, allocs = | ✅ within (scale 1.06x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/selection/100KiB | 12.6 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -10.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/selection/10MiB | 10.2 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -7.4% ns/op, allocs = | ✅ within (scale 0.80x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/markers/100KiB | 21.6 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -5.7% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/markers/10MiB | 17.8 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -7.3% ns/op, allocs = | ✅ within (scale 0.82x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/colors/100KiB | 13.5 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -12.2% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/colors/10MiB | 10.6 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -7.9% ns/op, allocs = | ✅ within (scale 0.79x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/gutter/100KiB | 14.9 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -4.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPaint/gutter/10MiB | 11.8 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -7.3% ns/op, allocs = | ✅ within (scale 0.79x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewType/go/100KiB | 31.8 µs (not judged: CPU differs from the reference machine) | 2.66 KiB | 7 |  | -5.7% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewType/go/10MiB | 25.5 µs (not judged: CPU differs from the reference machine) | 3.24 KiB | 13 |  | -2.7% ns/op, allocs = | ✅ within (scale 0.80x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/longline/100KiB | 6.07 µs (not judged: CPU differs from the reference machine) | 1.79 KiB | 7 |  | -7.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewType/longline/10MiB | 6.56 µs (not judged: CPU differs from the reference machine) | 2.37 KiB | 13 |  | -6.9% ns/op, allocs = | ✅ within (scale 1.08x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/longline-wrap/100KiB | 34.9 µs (not judged: CPU differs from the reference machine) | 2.15 KiB | 9 |  | -10.2% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewType/longline-wrap/10MiB | 41 µs (not judged: CPU differs from the reference machine) | 2.85 KiB | 16 |  | -12.7% ns/op, allocs = | ✅ within (scale 1.18x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/minimap/100KiB | 257 µs (not judged: CPU differs from the reference machine) | 2.76 KiB | 7 |  | -11.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewType/minimap/10MiB | 254 µs (not judged: CPU differs from the reference machine) | 3.33 KiB | 13 |  | -8.4% ns/op, allocs = | ✅ within (scale 0.99x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/longline-wrap-minimap/100KiB | 359 µs (not judged: CPU differs from the reference machine) | 3.17 KiB | 21 |  | -12.8% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewType/longline-wrap-minimap/10MiB | 372 µs (not judged: CPU differs from the reference machine) | 4.19 KiB | 34 |  | -14.6% ns/op, allocs = | ✅ within (scale 1.03x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/colors/100KiB | 33.2 µs (not judged: CPU differs from the reference machine) | 2.66 KiB | 7 |  | -13.2% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewType/colors/10MiB | 27.9 µs (not judged: CPU differs from the reference machine) | 3.24 KiB | 13 |  | -23.4% ns/op, allocs = | ✅ within (scale 0.84x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/wrap/100KiB | 24.2 µs (not judged: CPU differs from the reference machine) | 2.68 KiB | 8 |  | -13.5% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewType/wrap/10MiB | 24.8 µs (not judged: CPU differs from the reference machine) | 3.24 KiB | 13 |  | -23.9% ns/op, allocs = | ✅ within (scale 1.02x vs 100KiB <= 2x) |
| BenchmarkEditorViewEnter/go/100KiB | 26.1 µs (not judged: CPU differs from the reference machine) | 2.66 KiB | 7 |  | -10.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewEnter/go/10MiB | 23.2 µs (not judged: CPU differs from the reference machine) | 3.24 KiB | 13 |  | -18.0% ns/op, allocs = | ✅ within (scale 0.89x vs 100KiB <= 2x) |
| BenchmarkEditorViewUndoRedo/go/100KiB | 32.4 µs (not judged: CPU differs from the reference machine) | 10 B | 0 |  | -8.8% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewUndoRedo/go/10MiB | 25.1 µs (not judged: CPU differs from the reference machine) | 8 B | 0 |  | -14.8% ns/op, allocs = | ✅ within (scale 0.78x vs 100KiB <= 2x) |
| BenchmarkEditorViewCaretMove/go/100KiB | 13.5 µs (not judged: CPU differs from the reference machine) | 32 B | 0 |  | -12.6% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewCaretMove/go/10MiB | 11.8 µs (not judged: CPU differs from the reference machine) | 32 B | 0 |  | -13.4% ns/op, allocs = | ✅ within (scale 0.88x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPageMove/go/100KiB | 13.5 µs (not judged: CPU differs from the reference machine) | 32 B | 0 |  | -9.3% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewPageMove/go/10MiB | 13.1 µs (not judged: CPU differs from the reference machine) | 32 B | 0 |  | -24.6% ns/op, allocs = | ✅ within (scale 0.97x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewScroll/go/100KiB | 13.1 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -18.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewScroll/go/10MiB | 10.4 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -16.7% ns/op, allocs = | ✅ within (scale 0.80x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewScroll/large-fold/100KiB | 16.4 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -10.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewScroll/large-fold/10MiB | 17.8 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | -10.3% ns/op, allocs = | ✅ within (scale 1.08x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaste/go/100KiB | 862 µs (not judged: CPU differs from the reference machine) | 1.07 MiB | 665 |  | -9.3% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPaste/go/10MiB | 862 µs (not judged: CPU differs from the reference machine) | 1.07 MiB | 726 |  | -5.8% ns/op, allocs = | ✅ within (scale 1.00x vs 100KiB <= 2x) |
| BenchmarkEditorViewOpen/go/100KiB | 96.6 µs (not judged: CPU differs from the reference machine) | 119 KiB | 509 |  | -9.1% ns/op, allocs = | — not judged |
| BenchmarkEditorViewOpen/go/10MiB | 98.4 µs (not judged: CPU differs from the reference machine) | 119 KiB | 508 |  | -1.8% ns/op, allocs = | ✅ within (scale 1.02x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/java/100KiB | 97.8 µs (not judged: CPU differs from the reference machine) | 119 KiB | 509 |  | -7.4% ns/op, allocs = | — not judged |
| BenchmarkEditorViewOpen/java/10MiB | 101 µs (not judged: CPU differs from the reference machine) | 119 KiB | 508 |  | +1.1% ns/op, allocs = | ✅ within (scale 1.04x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/json/100KiB | 83.7 µs (not judged: CPU differs from the reference machine) | 118 KiB | 509 |  | -9.3% ns/op, allocs = | — not judged |
| BenchmarkEditorViewOpen/json/10MiB | 83.5 µs (not judged: CPU differs from the reference machine) | 118 KiB | 508 |  | -7.6% ns/op, allocs = | ✅ within (scale 1.00x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/markdown/100KiB | 102 µs (not judged: CPU differs from the reference machine) | 124 KiB | 515 |  | -14.2% ns/op, allocs = | — not judged |
| BenchmarkEditorViewOpen/markdown/10MiB | 105 µs (not judged: CPU differs from the reference machine) | 124 KiB | 514 |  | -0.8% ns/op, allocs = | ✅ within (scale 1.02x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/log/100KiB | 115 µs (not judged: CPU differs from the reference machine) | 118 KiB | 506 |  | -0.7% ns/op, allocs = | — not judged |
| BenchmarkEditorViewOpen/log/10MiB | 105 µs (not judged: CPU differs from the reference machine) | 118 KiB | 506 |  | -10.1% ns/op, allocs = | ✅ within (scale 0.92x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/mixed/100KiB | 104 µs (not judged: CPU differs from the reference machine) | 121 KiB | 511 |  | -2.1% ns/op, allocs = | — not judged |
| BenchmarkEditorViewOpen/mixed/10MiB | 99.8 µs (not judged: CPU differs from the reference machine) | 121 KiB | 511 |  | -6.4% ns/op, allocs = | ✅ within (scale 0.96x vs 100KiB <= 4x) |
| BenchmarkEditorViewPrepareReload/go/100KiB | 108 µs (not judged: CPU differs from the reference machine) | 109 KiB | 68 | MB/s: 952.2 | -12.0% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/go/10MiB | 8.61 ms (not judged: CPU differs from the reference machine) | 10.7 MiB | 5900 | MB/s: 1218 | -6.1% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/java/100KiB | 98.6 µs (not judged: CPU differs from the reference machine) | 109 KiB | 68 | MB/s: 1039 | -6.2% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/java/10MiB | 8.03 ms (not judged: CPU differs from the reference machine) | 10.7 MiB | 5897 | MB/s: 1306 | -3.8% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/json/100KiB | 119 µs (not judged: CPU differs from the reference machine) | 109 KiB | 68 | MB/s: 862.4 | -32.0% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/json/10MiB | 12.5 ms (not judged: CPU differs from the reference machine) | 10.5 MiB | 5829 | MB/s: 839.6 | -17.2% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/markdown/100KiB | 72.1 µs (not judged: CPU differs from the reference machine) | 109 KiB | 69 | MB/s: 1422 | -11.1% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/markdown/10MiB | 5.59 ms (not judged: CPU differs from the reference machine) | 10.6 MiB | 5986 | MB/s: 1875 | -5.8% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/log/100KiB | 37.8 µs (not judged: CPU differs from the reference machine) | 109 KiB | 69 | MB/s: 2711 | -7.0% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/log/10MiB | 3.46 ms (not judged: CPU differs from the reference machine) | 10.6 MiB | 6000 | MB/s: 3034 | -7.0% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/mixed/100KiB | 61.2 µs (not judged: CPU differs from the reference machine) | 109 KiB | 69 | MB/s: 1674 | -7.4% ns/op, allocs = | — not judged |
| BenchmarkEditorViewPrepareReload/mixed/10MiB | 5.63 ms (not judged: CPU differs from the reference machine) | 10.6 MiB | 5998 | MB/s: 1861 | -4.1% ns/op, allocs = | — not judged |
| BenchmarkEditorViewRewrap/go/100KiB | 53.7 µs (not judged: CPU differs from the reference machine) | 256 B | 15 |  | -7.0% ns/op, allocs = | — not judged |
| BenchmarkEditorViewRewrap/go/10MiB | 15.6 µs (not judged: CPU differs from the reference machine) | 152 B | 9 |  | -7.5% ns/op, allocs = | — not judged |
| BenchmarkEditorViewMemory/go/100KiB | 2.56 ms | 234 KiB | 616 | retained-B: 71.9 KiB, retained/text-byte: 0.7191 | -4.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/go/10MiB | 11.6 ms | 10.8 MiB | 6447 | retained-B: 641 KiB, retained/text-byte: 0.06257 | -3.1% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/json/100KiB | 2.53 ms | 233 KiB | 616 | retained-B: 71.9 KiB, retained/text-byte: 0.7182 | -6.4% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/json/10MiB | 14.6 ms | 10.7 MiB | 6376 | retained-B: 452 KiB, retained/text-byte: 0.04417 | -18.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/markdown/100KiB | 2.52 ms | 238 KiB | 623 | retained-B: 74.2 KiB, retained/text-byte: 0.7414 | -7.1% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/markdown/10MiB | 8.24 ms | 10.8 MiB | 6539 | retained-B: 571 KiB, retained/text-byte: 0.05579 | -6.1% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/mixed/100KiB | 2.47 ms | 235 KiB | 619 | retained-B: 72.3 KiB, retained/text-byte: 0.7225 | -6.0% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewMemory/mixed/10MiB | 8.29 ms | 10.7 MiB | 6548 | retained-B: 538 KiB, retained/text-byte: 0.05251 | -4.7% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewReload/go/100KiB | 55.6 ns (not judged: CPU differs from the reference machine) | 222 B | 0 |  | -6.5% ns/op, allocs = | ✅ within |
| BenchmarkEditorViewReload/go/10MiB | 82.2 ns (not judged: CPU differs from the reference machine) | 222 B | 0 |  | -7.9% ns/op, allocs = | ✅ within (scale 1.48x vs 100KiB <= 2x) |
| BenchmarkEditorViewWrapSettle/100KiB | 241 µs | 154 KiB | 578 | frames: 1, gc-pause-max-ns: 21600, max-cpu-ns: 412700, mutex-wait-ns: 0, over-25ms: 0, over-5ms: 0, sched-wait-over-1ms: 233.5, sched-wait-over-5ms: 144, worst-cpu-ns: 327400, worst-ns: 1323000 | -3.6% ns/op, allocs = | — no budget |
| BenchmarkEditorViewWrapSettle/10MiB | 92.6 ms | 2.52 MiB | 2731 | frames: 4686, gc-pause-max-ns: 0, max-cpu-ns: 166600, mutex-wait-ns: 0, over-25ms: 0, over-5ms: 3, sched-wait-over-1ms: 5.5, sched-wait-over-5ms: 5, worst-cpu-ns: 32980, worst-ns: 15050000 | +22.6% ns/op, allocs = | — no budget |
| BenchmarkEditorViewWorstFrame/open-wrap/100KiB | 312 µs | 155 KiB | 578 | p99-ns: 344800, worst-ns: 1678000 | -8.2% ns/op, allocs = | — no budget |
| BenchmarkEditorViewWorstFrame/open-wrap/10MiB | 4.81 ms | 240 KiB | 564 | p99-ns: 144200, worst-ns: 144200 | -3.8% ns/op, allocs = | — no budget |
| BenchmarkEditorViewWorstFrame/resize-wrap/100KiB | 140 µs | 566 B | 27 | p99-ns: 195500, worst-ns: 1368000 | -7.5% ns/op, allocs = | — no budget |
| BenchmarkEditorViewWorstFrame/resize-wrap/10MiB | 34.5 µs | 526 B | 27 | p99-ns: 44080, worst-ns: 1227000 | -7.0% ns/op, allocs = | — no budget |
| BenchmarkEditorViewWorstFrame/jump-wrap/100KiB | 27.4 µs | 3.81 KiB | 17 | p99-ns: 39000, worst-ns: 3028000 | -7.9% ns/op, allocs = | — no budget |
| BenchmarkEditorViewWorstFrame/jump-wrap/10MiB | 39.4 µs | 5.88 KiB | 22 | p99-ns: 61170, worst-ns: 13870000 | -7.4% ns/op, allocs -1 | — no budget |
| BenchmarkEditorViewWorstFrame/jump/100KiB | 26.8 µs | 1.61 KiB | 1 | p99-ns: 34480, worst-ns: 2848000 | -8.4% ns/op, allocs -1 | — no budget |
| BenchmarkEditorViewWorstFrame/jump/10MiB | 29.8 µs | 2.4 KiB | 1.5 | p99-ns: 37400, worst-ns: 3041000 | -9.2% ns/op, allocs -1 | — no budget |
| BenchmarkEditorViewWorstFrame/fold/100KiB | 23.3 µs | 3.42 KiB | 22 | p99-ns: 37770, worst-ns: 2058000 | -6.5% ns/op, allocs = | — no budget |
| BenchmarkEditorViewWorstFrame/fold/10MiB | 23.9 µs | 3.42 KiB | 22 | p99-ns: 39100, worst-ns: 1756000 | -4.3% ns/op, allocs = | — no budget |

This report never fails the build; overruns are findings to fix or to justify in the PR.

