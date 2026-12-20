# Editor performance report

- Machine: darwin/arm64, Apple M5
- Reference machine: m4-mbp (physical), Apple M4
- Time budgets: not judged: CPU differs from the reference machine
- Large size: 10MiB
- Samples: 6 per benchmark

Summary: 163 results, 102 within budget, 0 over budget, 18 without budget, 43 not judged

| Benchmark | ns/op | B/op | allocs/op | extra metrics | vs base | Budget |
| --- | ---: | ---: | ---: | --- | --- | --- |
| BenchmarkEditorRopeBuild/go/100KiB | 11 µs (not judged: CPU differs from the reference machine) | 109 KiB | 68 | MB/s: 9308 | — | — not judged |
| BenchmarkEditorRopeBuild/go/10MiB | 918 µs (not judged: CPU differs from the reference machine) | 10.5 MiB | 5896 | MB/s: 11430 | — | — not judged |
| BenchmarkEditorRopeTypePair/go/100KiB | 284 ns (not judged: CPU differs from the reference machine) | 2.44 KiB | 7 |  | — | ✅ within |
| BenchmarkEditorRopeTypePair/go/10MiB | 534 ns (not judged: CPU differs from the reference machine) | 3.02 KiB | 13 |  | — | ✅ within (scale 1.88x vs 100KiB <= 2x) |
| BenchmarkEditorRopeLineStart/go/100KiB | 282 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorRopeLineStart/go/10MiB | 365 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 1.29x vs 100KiB <= 2x) |
| BenchmarkEditorRopeLineOf/go/100KiB | 26.3 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorRopeLineOf/go/10MiB | 41.1 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 1.56x vs 100KiB <= 2x) |
| BenchmarkEditorRopeViewportLines/go/100KiB | 25.7 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorRopeViewportLines/go/10MiB | 40.2 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 1.56x vs 100KiB <= 2x) |
| BenchmarkEditorRopeBytes/go/100KiB | 7.35 µs (not judged: CPU differs from the reference machine) | 104 KiB | 1 | MB/s: 15730 | — | — not judged |
| BenchmarkEditorRopeBytes/go/10MiB | 518 µs (not judged: CPU differs from the reference machine) | 10 MiB | 1 | MB/s: 20340 | — | — not judged |
| BenchmarkEditorSyntaxCandidates/go/100KiB | 765 µs (not judged: CPU differs from the reference machine) | 52.7 KiB | 434 |  | — | ✅ within |
| BenchmarkEditorSyntaxCandidates/go/1MiB | 757 µs (not judged: CPU differs from the reference machine) | 53.4 KiB | 440 |  | — | ✅ within |
| BenchmarkEditorSyntaxCandidates/java/100KiB | 675 µs (not judged: CPU differs from the reference machine) | 52.5 KiB | 372 |  | — | ✅ within |
| BenchmarkEditorSyntaxCandidates/java/1MiB | 915 µs (not judged: CPU differs from the reference machine) | 53.2 KiB | 378 |  | — | ✅ within |
| BenchmarkEditorSyntaxCandidates/markdown/100KiB | 879 µs (not judged: CPU differs from the reference machine) | 41.3 KiB | 492 |  | — | ✅ within |
| BenchmarkEditorSyntaxCandidates/markdown/1MiB | 872 µs (not judged: CPU differs from the reference machine) | 41.8 KiB | 498 |  | — | ✅ within |
| BenchmarkEditorSyntaxViewportCold/go/100KiB | 1.14 ms (not judged: CPU differs from the reference machine) | 937 KiB | 633.5 |  | — | — not judged |
| BenchmarkEditorSyntaxViewportCold/go/10MiB | 1.04 ms (not judged: CPU differs from the reference machine) | 961 KiB | 756 |  | — | ✅ within (scale 0.92x vs 100KiB <= 2x) |
| BenchmarkEditorSyntaxViewportCold/java/100KiB | 734 µs (not judged: CPU differs from the reference machine) | 934 KiB | 543 |  | — | — not judged |
| BenchmarkEditorSyntaxViewportCold/java/10MiB | 613 µs (not judged: CPU differs from the reference machine) | 1.84 MiB | 447 |  | — | ✅ within (scale 0.83x vs 100KiB <= 2x) |
| BenchmarkEditorSyntaxViewportCold/markdown/100KiB | 960 µs (not judged: CPU differs from the reference machine) | 1.85 MiB | 629 |  | — | — not judged |
| BenchmarkEditorSyntaxViewportCold/markdown/10MiB | 987 µs (not judged: CPU differs from the reference machine) | 1.85 MiB | 678.5 |  | — | ✅ within (scale 1.03x vs 100KiB <= 2x) |
| BenchmarkEditorSyntaxViewportWarm/go/100KiB | 899 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorSyntaxViewportWarm/go/10MiB | 969 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 1.08x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxViewportWarm/java/100KiB | 955 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorSyntaxViewportWarm/java/10MiB | 887 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.93x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxViewportWarm/markdown/100KiB | 845 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorSyntaxViewportWarm/markdown/10MiB | 817 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.97x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeInLine/go/100KiB | 2.64 µs (not judged: CPU differs from the reference machine) | 2.44 KiB | 7 |  | — | — not judged |
| BenchmarkEditorSyntaxTypeInLine/go/10MiB | 2.72 µs (not judged: CPU differs from the reference machine) | 2.99 KiB | 13 |  | — | ✅ within (scale 1.03x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeInLine/java/100KiB | 2.42 µs (not judged: CPU differs from the reference machine) | 2.44 KiB | 7 |  | — | — not judged |
| BenchmarkEditorSyntaxTypeInLine/java/10MiB | 2.71 µs (not judged: CPU differs from the reference machine) | 2.99 KiB | 13 |  | — | ✅ within (scale 1.12x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeInLine/markdown/100KiB | 2.56 µs (not judged: CPU differs from the reference machine) | 2.44 KiB | 7 |  | — | — not judged |
| BenchmarkEditorSyntaxTypeInLine/markdown/10MiB | 2.73 µs (not judged: CPU differs from the reference machine) | 2.99 KiB | 13 |  | — | ✅ within (scale 1.07x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeCatchUp/go/100KiB | 481 µs (not judged: CPU differs from the reference machine) | 18.1 KiB | 203 |  | — | — not judged |
| BenchmarkEditorSyntaxTypeCatchUp/go/10MiB | 465 µs (not judged: CPU differs from the reference machine) | 27.4 KiB | 296.5 |  | — | ✅ within (scale 0.97x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeCatchUp/java/100KiB | 263 µs (not judged: CPU differs from the reference machine) | 16.8 KiB | 171 |  | — | — not judged |
| BenchmarkEditorSyntaxTypeCatchUp/java/10MiB | 220 µs (not judged: CPU differs from the reference machine) | 13.5 KiB | 133 |  | — | ✅ within (scale 0.84x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeCatchUp/markdown/100KiB | 320 µs (not judged: CPU differs from the reference machine) | 14.8 KiB | 168 |  | — | — not judged |
| BenchmarkEditorSyntaxTypeCatchUp/markdown/10MiB | 376 µs (not judged: CPU differs from the reference machine) | 15.6 KiB | 188 |  | — | ✅ within (scale 1.18x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxFullPass/go/100KiB | 55 ms (not judged: CPU differs from the reference machine) | 9.75 MiB | 29562 | MB/s: 1.86 | — | — not judged |
| BenchmarkEditorSyntaxFullPass/java/100KiB | 26.9 ms (not judged: CPU differs from the reference machine) | 8.68 MiB | 15552 | MB/s: 3.81 | — | — not judged |
| BenchmarkEditorSyntaxFullPass/markdown/100KiB | 23.4 ms (not judged: CPU differs from the reference machine) | 8.49 MiB | 16540 | MB/s: 4.37 | — | — not judged |
| BenchmarkEditorSyntaxFirstUse/go | 3.5 ms (not judged: CPU differs from the reference machine) | 15.3 MiB | 34687 |  | — | — not judged |
| BenchmarkEditorSyntaxFirstUse/java | 3.52 ms (not judged: CPU differs from the reference machine) | 29.7 MiB | 23141 |  | — | — not judged |
| BenchmarkEditorSyntaxFirstUse/markdown | 8.26 ms (not judged: CPU differs from the reference machine) | 35.3 MiB | 78340 |  | — | — not judged |
| BenchmarkEditorSyntaxSemanticBuild/go/100KiB | 37.7 µs (not judged: CPU differs from the reference machine) | 35.4 KiB | 157 |  | — | — not judged |
| BenchmarkEditorSyntaxSemanticBuild/go/10MiB | 5.43 ms (not judged: CPU differs from the reference machine) | 3.38 MiB | 13853 |  | — | — not judged |
| BenchmarkEditorSyntaxSemanticBuild/longline/100KiB | 85.8 µs (not judged: CPU differs from the reference machine) | 608 KiB | 16 |  | — | — not judged |
| BenchmarkEditorViewFrameJitter/idle | 11.1 µs | 16 B | 0 | gc-pause-max-ns: 0, max-cpu-ns: 47830, mutex-wait-ns: 0, over-25ms: 0, over-5ms: 0, sched-wait-over-1ms: 0, sched-wait-over-5ms: 0, seconds: 0.2314, worst-cpu-ns: 35900, worst-ns: 73400 | — | — no budget |
| BenchmarkEditorViewFrameJitter/busy | 21.3 µs | 16 B | 0 | gc-pause-max-ns: 0, max-cpu-ns: 53920, mutex-wait-ns: 0, over-25ms: 1, over-5ms: 5, sched-wait-over-1ms: 2, sched-wait-over-5ms: 2, seconds: 0.2404, worst-cpu-ns: 33770, worst-ns: 25070000 | — | — no budget |
| BenchmarkEditorViewPacedFrames/open-wrap/100KiB | 242 ms | 1.42 MiB | 11983 | dropped: 0, frames: 30, late-max-ns: 1464000, paint-max-ns: 873100, wake-max-ns: 870600 | — | — no budget |
| BenchmarkEditorViewPacedFrames/open-wrap/10MiB | 243 ms | 3.51 MiB | 11689 | dropped: 1, frames: 29, late-max-ns: 10770000, paint-max-ns: 630300, wake-max-ns: 10730000 | — | — no budget |
| BenchmarkEditorViewPacedFrames/scroll/100KiB | 992 ms | 6.51 MiB | 52806 | dropped: 0, frames: 120, late-max-ns: 4037000, paint-max-ns: 2355000, wake-max-ns: 2024000 | — | — no budget |
| BenchmarkEditorViewPacedFrames/scroll/10MiB | 993 ms | 5.49 MiB | 44835 | dropped: 0, frames: 120, late-max-ns: 3581000, paint-max-ns: 2249000, wake-max-ns: 2153000 | — | — no budget |
| BenchmarkEditorViewPaint/plain/100KiB | 23.8 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/plain/10MiB | 13.7 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.58x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/large-fold/100KiB | 22 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/large-fold/10MiB | 22.5 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 1.02x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/go/100KiB | 14.4 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/go/10MiB | 11 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.76x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/indent-guides/100KiB | 16.6 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/indent-guides/10MiB | 14.5 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.87x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/java/100KiB | 14.9 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/java/10MiB | 11.3 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.76x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/wrap/100KiB | 13.6 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/wrap/10MiB | 11 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.81x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/minimap/100KiB | 13.5 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/minimap/10MiB | 11.2 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.82x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/longline/100KiB | 4.44 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/longline/10MiB | 4.42 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.99x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/longline-wrap/100KiB | 30.5 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/longline-wrap/10MiB | 32 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 1.05x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/cjk/100KiB | 17.7 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/cjk/10MiB | 14.3 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.81x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/mixed/100KiB | 19.3 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/mixed/10MiB | 19.4 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 1.01x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/selection/100KiB | 14.1 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/selection/10MiB | 11 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.78x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/markers/100KiB | 22.9 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/markers/10MiB | 19.2 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.84x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/colors/100KiB | 15.3 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/colors/10MiB | 11.5 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.75x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/gutter/100KiB | 15.5 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/gutter/10MiB | 12.7 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.82x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewType/go/100KiB | 33.8 µs (not judged: CPU differs from the reference machine) | 2.66 KiB | 7 |  | — | ✅ within |
| BenchmarkEditorViewType/go/10MiB | 26.2 µs (not judged: CPU differs from the reference machine) | 3.24 KiB | 13 |  | — | ✅ within (scale 0.78x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/longline/100KiB | 6.56 µs (not judged: CPU differs from the reference machine) | 1.79 KiB | 7 |  | — | ✅ within |
| BenchmarkEditorViewType/longline/10MiB | 7.04 µs (not judged: CPU differs from the reference machine) | 2.37 KiB | 13 |  | — | ✅ within (scale 1.07x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/longline-wrap/100KiB | 38.8 µs (not judged: CPU differs from the reference machine) | 2.14 KiB | 9 |  | — | ✅ within |
| BenchmarkEditorViewType/longline-wrap/10MiB | 47 µs (not judged: CPU differs from the reference machine) | 2.84 KiB | 16 |  | — | ✅ within (scale 1.21x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/minimap/100KiB | 290 µs (not judged: CPU differs from the reference machine) | 2.8 KiB | 7 |  | — | ✅ within |
| BenchmarkEditorViewType/minimap/10MiB | 277 µs (not judged: CPU differs from the reference machine) | 3.37 KiB | 13 |  | — | ✅ within (scale 0.96x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/longline-wrap-minimap/100KiB | 412 µs (not judged: CPU differs from the reference machine) | 3.22 KiB | 21 |  | — | ✅ within |
| BenchmarkEditorViewType/longline-wrap-minimap/10MiB | 435 µs (not judged: CPU differs from the reference machine) | 4.23 KiB | 34 |  | — | ✅ within (scale 1.06x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/colors/100KiB | 38.2 µs (not judged: CPU differs from the reference machine) | 2.67 KiB | 7 |  | — | ✅ within |
| BenchmarkEditorViewType/colors/10MiB | 36.4 µs (not judged: CPU differs from the reference machine) | 3.25 KiB | 13 |  | — | ✅ within (scale 0.95x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/wrap/100KiB | 28 µs (not judged: CPU differs from the reference machine) | 2.68 KiB | 8 |  | — | ✅ within |
| BenchmarkEditorViewType/wrap/10MiB | 32.6 µs (not judged: CPU differs from the reference machine) | 3.24 KiB | 13 |  | — | ✅ within (scale 1.16x vs 100KiB <= 2x) |
| BenchmarkEditorViewEnter/go/100KiB | 29.2 µs (not judged: CPU differs from the reference machine) | 2.66 KiB | 7 |  | — | ✅ within |
| BenchmarkEditorViewEnter/go/10MiB | 28.3 µs (not judged: CPU differs from the reference machine) | 3.24 KiB | 13 |  | — | ✅ within (scale 0.97x vs 100KiB <= 2x) |
| BenchmarkEditorViewUndoRedo/go/100KiB | 35.5 µs (not judged: CPU differs from the reference machine) | 11 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewUndoRedo/go/10MiB | 29.5 µs (not judged: CPU differs from the reference machine) | 9.5 B | 0 |  | — | ✅ within (scale 0.83x vs 100KiB <= 2x) |
| BenchmarkEditorViewCaretMove/go/100KiB | 15.4 µs (not judged: CPU differs from the reference machine) | 32 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewCaretMove/go/10MiB | 13.7 µs (not judged: CPU differs from the reference machine) | 32 B | 0 |  | — | ✅ within (scale 0.89x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPageMove/go/100KiB | 14.9 µs (not judged: CPU differs from the reference machine) | 32 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPageMove/go/10MiB | 17.4 µs (not judged: CPU differs from the reference machine) | 32 B | 0 |  | — | ✅ within (scale 1.17x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewScroll/go/100KiB | 16 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewScroll/go/10MiB | 12.5 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.79x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewScroll/large-fold/100KiB | 18.3 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewScroll/large-fold/10MiB | 19.8 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 1.09x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaste/go/100KiB | 951 µs (not judged: CPU differs from the reference machine) | 1.07 MiB | 665 |  | — | — not judged |
| BenchmarkEditorViewPaste/go/10MiB | 915 µs (not judged: CPU differs from the reference machine) | 1.07 MiB | 726 |  | — | ✅ within (scale 0.96x vs 100KiB <= 2x) |
| BenchmarkEditorViewOpen/go/100KiB | 106 µs (not judged: CPU differs from the reference machine) | 119 KiB | 509 |  | — | — not judged |
| BenchmarkEditorViewOpen/go/10MiB | 100 µs (not judged: CPU differs from the reference machine) | 119 KiB | 508 |  | — | ✅ within (scale 0.94x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/java/100KiB | 106 µs (not judged: CPU differs from the reference machine) | 119 KiB | 509 |  | — | — not judged |
| BenchmarkEditorViewOpen/java/10MiB | 100 µs (not judged: CPU differs from the reference machine) | 119 KiB | 508 |  | — | ✅ within (scale 0.95x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/json/100KiB | 92.3 µs (not judged: CPU differs from the reference machine) | 118 KiB | 509 |  | — | — not judged |
| BenchmarkEditorViewOpen/json/10MiB | 90.3 µs (not judged: CPU differs from the reference machine) | 118 KiB | 508 |  | — | ✅ within (scale 0.98x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/markdown/100KiB | 119 µs (not judged: CPU differs from the reference machine) | 124 KiB | 515 |  | — | — not judged |
| BenchmarkEditorViewOpen/markdown/10MiB | 106 µs (not judged: CPU differs from the reference machine) | 123 KiB | 514 |  | — | ✅ within (scale 0.89x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/log/100KiB | 116 µs (not judged: CPU differs from the reference machine) | 118 KiB | 506 |  | — | — not judged |
| BenchmarkEditorViewOpen/log/10MiB | 117 µs (not judged: CPU differs from the reference machine) | 118 KiB | 506 |  | — | ✅ within (scale 1.01x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/mixed/100KiB | 106 µs (not judged: CPU differs from the reference machine) | 121 KiB | 511 |  | — | — not judged |
| BenchmarkEditorViewOpen/mixed/10MiB | 107 µs (not judged: CPU differs from the reference machine) | 121 KiB | 511 |  | — | ✅ within (scale 1.00x vs 100KiB <= 4x) |
| BenchmarkEditorViewPrepareReload/go/100KiB | 122 µs (not judged: CPU differs from the reference machine) | 109 KiB | 68 | MB/s: 838.2 | — | — not judged |
| BenchmarkEditorViewPrepareReload/go/10MiB | 9.17 ms (not judged: CPU differs from the reference machine) | 10.7 MiB | 5900 | MB/s: 1144 | — | — not judged |
| BenchmarkEditorViewPrepareReload/java/100KiB | 105 µs (not judged: CPU differs from the reference machine) | 109 KiB | 68 | MB/s: 974.2 | — | — not judged |
| BenchmarkEditorViewPrepareReload/java/10MiB | 8.34 ms (not judged: CPU differs from the reference machine) | 10.7 MiB | 5897 | MB/s: 1257 | — | — not judged |
| BenchmarkEditorViewPrepareReload/json/100KiB | 175 µs (not judged: CPU differs from the reference machine) | 109 KiB | 68 | MB/s: 586.7 | — | — not judged |
| BenchmarkEditorViewPrepareReload/json/10MiB | 15.1 ms (not judged: CPU differs from the reference machine) | 10.5 MiB | 5829 | MB/s: 694.9 | — | — not judged |
| BenchmarkEditorViewPrepareReload/markdown/100KiB | 81.1 µs (not judged: CPU differs from the reference machine) | 109 KiB | 69 | MB/s: 1264 | — | — not judged |
| BenchmarkEditorViewPrepareReload/markdown/10MiB | 5.94 ms (not judged: CPU differs from the reference machine) | 10.6 MiB | 5986 | MB/s: 1766 | — | — not judged |
| BenchmarkEditorViewPrepareReload/log/100KiB | 40.6 µs (not judged: CPU differs from the reference machine) | 109 KiB | 69 | MB/s: 2521 | — | — not judged |
| BenchmarkEditorViewPrepareReload/log/10MiB | 3.72 ms (not judged: CPU differs from the reference machine) | 10.6 MiB | 6000 | MB/s: 2822 | — | — not judged |
| BenchmarkEditorViewPrepareReload/mixed/100KiB | 66.1 µs (not judged: CPU differs from the reference machine) | 109 KiB | 69 | MB/s: 1549 | — | — not judged |
| BenchmarkEditorViewPrepareReload/mixed/10MiB | 5.87 ms (not judged: CPU differs from the reference machine) | 10.6 MiB | 5998 | MB/s: 1786 | — | — not judged |
| BenchmarkEditorViewRewrap/go/100KiB | 57.7 µs (not judged: CPU differs from the reference machine) | 256 B | 15 |  | — | — not judged |
| BenchmarkEditorViewRewrap/go/10MiB | 16.9 µs (not judged: CPU differs from the reference machine) | 152 B | 9 |  | — | — not judged |
| BenchmarkEditorViewMemory/go/100KiB | 2.66 ms | 234 KiB | 616 | retained-B: 71.9 KiB, retained/text-byte: 0.719 | — | ✅ within |
| BenchmarkEditorViewMemory/go/10MiB | 12 ms | 10.8 MiB | 6447 | retained-B: 641 KiB, retained/text-byte: 0.06257 | — | ✅ within |
| BenchmarkEditorViewMemory/json/100KiB | 2.7 ms | 233 KiB | 616 | retained-B: 71.8 KiB, retained/text-byte: 0.7181 | — | ✅ within |
| BenchmarkEditorViewMemory/json/10MiB | 17.8 ms | 10.7 MiB | 6376 | retained-B: 452 KiB, retained/text-byte: 0.04417 | — | ✅ within |
| BenchmarkEditorViewMemory/markdown/100KiB | 2.71 ms | 238 KiB | 623 | retained-B: 74.2 KiB, retained/text-byte: 0.7413 | — | ✅ within |
| BenchmarkEditorViewMemory/markdown/10MiB | 8.77 ms | 10.8 MiB | 6539 | retained-B: 571 KiB, retained/text-byte: 0.05579 | — | ✅ within |
| BenchmarkEditorViewMemory/mixed/100KiB | 2.63 ms | 235 KiB | 619 | retained-B: 72.3 KiB, retained/text-byte: 0.7225 | — | ✅ within |
| BenchmarkEditorViewMemory/mixed/10MiB | 8.69 ms | 10.7 MiB | 6548 | retained-B: 538 KiB, retained/text-byte: 0.05251 | — | ✅ within |
| BenchmarkEditorViewReload/go/100KiB | 59.5 ns (not judged: CPU differs from the reference machine) | 222 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewReload/go/10MiB | 89.3 ns (not judged: CPU differs from the reference machine) | 222 B | 0 |  | — | ✅ within (scale 1.50x vs 100KiB <= 2x) |
| BenchmarkEditorViewWrapSettle/100KiB | 250 µs | 154 KiB | 578 | frames: 1, gc-pause-max-ns: 27730, max-cpu-ns: 433700, mutex-wait-ns: 0, over-25ms: 0, over-5ms: 0, sched-wait-over-1ms: 220.5, sched-wait-over-5ms: 139, worst-cpu-ns: 338900, worst-ns: 1245000 | — | — no budget |
| BenchmarkEditorViewWrapSettle/10MiB | 75.5 ms | 2.52 MiB | 2731 | frames: 3384, gc-pause-max-ns: 0, max-cpu-ns: 177400, mutex-wait-ns: 0, over-25ms: 0, over-5ms: 6, sched-wait-over-1ms: 5, sched-wait-over-5ms: 5, worst-cpu-ns: 33440, worst-ns: 12560000 | — | — no budget |
| BenchmarkEditorViewWorstFrame/open-wrap/100KiB | 340 µs | 155 KiB | 578 | p99-ns: 417200, worst-ns: 1610000 | — | — no budget |
| BenchmarkEditorViewWorstFrame/open-wrap/10MiB | 4.99 ms | 240 KiB | 564 | p99-ns: 172300, worst-ns: 172300 | — | — no budget |
| BenchmarkEditorViewWorstFrame/resize-wrap/100KiB | 152 µs | 572 B | 27 | p99-ns: 225500, worst-ns: 1565000 | — | — no budget |
| BenchmarkEditorViewWorstFrame/resize-wrap/10MiB | 37.1 µs | 517 B | 27 | p99-ns: 47830, worst-ns: 1365000 | — | — no budget |
| BenchmarkEditorViewWorstFrame/jump-wrap/100KiB | 29.8 µs | 3.83 KiB | 17 | p99-ns: 42440, worst-ns: 2575000 | — | — no budget |
| BenchmarkEditorViewWorstFrame/jump-wrap/10MiB | 42.6 µs | 5.96 KiB | 22.5 | p99-ns: 65520, worst-ns: 17040000 | — | — no budget |
| BenchmarkEditorViewWorstFrame/jump/100KiB | 29.2 µs | 1.69 KiB | 2 | p99-ns: 37900, worst-ns: 3804000 | — | — no budget |
| BenchmarkEditorViewWorstFrame/jump/10MiB | 32.8 µs | 2.5 KiB | 2 | p99-ns: 41560, worst-ns: 3038000 | — | — no budget |
| BenchmarkEditorViewWorstFrame/fold/100KiB | 25 µs | 3.42 KiB | 22 | p99-ns: 42880, worst-ns: 2341000 | — | — no budget |
| BenchmarkEditorViewWorstFrame/fold/10MiB | 25 µs | 3.42 KiB | 22 | p99-ns: 43250, worst-ns: 1947000 | — | — no budget |

This report never fails the build; overruns are findings to fix or to justify in the PR.

