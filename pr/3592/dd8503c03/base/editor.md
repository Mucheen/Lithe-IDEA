# Editor performance report

- Machine: darwin/arm64, Apple M5
- Reference machine: m4-mbp (physical), Apple M4
- Time budgets: not judged: CPU differs from the reference machine
- Large size: 10MiB
- Samples: 6 per benchmark

Summary: 189 results, 118 within budget, 10 over budget, 18 without budget, 43 not judged

| Benchmark | ns/op | B/op | allocs/op | extra metrics | vs base | Budget |
| --- | ---: | ---: | ---: | --- | --- | --- |
| BenchmarkEditorRopeBuild/go/100KiB | 15.4 µs (not judged: CPU differs from the reference machine) | 112 KiB | 69 | MB/s: 6647 | — | — not judged |
| BenchmarkEditorRopeBuild/go/10MiB | 1.22 ms (not judged: CPU differs from the reference machine) | 10.8 MiB | 5897 | MB/s: 8577 | — | — not judged |
| BenchmarkEditorRopeTypePair/go/100KiB | 361 ns (not judged: CPU differs from the reference machine) | 2.47 KiB | 6 |  | — | ✅ within |
| BenchmarkEditorRopeTypePair/go/10MiB | 510 ns (not judged: CPU differs from the reference machine) | 2.91 KiB | 10 |  | — | ✅ within (scale 1.42x vs 100KiB <= 2x) |
| BenchmarkEditorRopeLineStart/go/100KiB | 503 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorRopeLineStart/go/10MiB | 650 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 1.29x vs 100KiB <= 2x) |
| BenchmarkEditorRopeLineOf/go/100KiB | 48.7 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorRopeLineOf/go/10MiB | 82.4 ns (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 1.69x vs 100KiB <= 2x) |
| BenchmarkEditorRopeViewportLines/go/100KiB | 49 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorRopeViewportLines/go/10MiB | 74.8 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 1.53x vs 100KiB <= 2x) |
| BenchmarkEditorRopeBytes/go/100KiB | 6.8 µs (not judged: CPU differs from the reference machine) | 104 KiB | 1 | MB/s: 15060 | — | — not judged |
| BenchmarkEditorRopeBytes/go/10MiB | 729 µs (not judged: CPU differs from the reference machine) | 10 MiB | 1 | MB/s: 14380 | — | — not judged |
| BenchmarkEditorSyntaxCandidates/go/100KiB | 138 µs (not judged: CPU differs from the reference machine) | 17.6 KiB | 54 |  | — | ✅ within |
| BenchmarkEditorSyntaxCandidates/go/1MiB | 138 µs (not judged: CPU differs from the reference machine) | 18 KiB | 58 |  | — | ✅ within |
| BenchmarkEditorSyntaxCandidates/java/100KiB | 130 µs (not judged: CPU differs from the reference machine) | 16.8 KiB | 58 |  | — | ✅ within |
| BenchmarkEditorSyntaxCandidates/java/1MiB | 131 µs (not judged: CPU differs from the reference machine) | 17.2 KiB | 62 |  | — | ✅ within |
| BenchmarkEditorSyntaxCandidates/markdown/100KiB | 128 µs (not judged: CPU differs from the reference machine) | 10.8 KiB | 170 |  | — | ✅ within |
| BenchmarkEditorSyntaxCandidates/markdown/1MiB | 131 µs (not judged: CPU differs from the reference machine) | 11.2 KiB | 174 |  | — | ✅ within |
| BenchmarkEditorSyntaxViewportCold/go/100KiB | 132 µs (not judged: CPU differs from the reference machine) | 90.1 KiB | 81 |  | — | — not judged |
| BenchmarkEditorSyntaxViewportCold/go/10MiB | 148 µs (not judged: CPU differs from the reference machine) | 109 KiB | 84 |  | — | ✅ within (scale 1.12x vs 100KiB <= 2x) |
| BenchmarkEditorSyntaxViewportCold/java/100KiB | 155 µs (not judged: CPU differs from the reference machine) | 109 KiB | 83 |  | — | — not judged |
| BenchmarkEditorSyntaxViewportCold/java/10MiB | 147 µs (not judged: CPU differs from the reference machine) | 93.3 KiB | 81 |  | — | ✅ within (scale 0.95x vs 100KiB <= 2x) |
| BenchmarkEditorSyntaxViewportCold/markdown/100KiB | 138 µs (not judged: CPU differs from the reference machine) | 108 KiB | 224 |  | — | — not judged |
| BenchmarkEditorSyntaxViewportCold/markdown/10MiB | 122 µs (not judged: CPU differs from the reference machine) | 99.5 KiB | 166 |  | — | ✅ within (scale 0.88x vs 100KiB <= 2x) |
| BenchmarkEditorSyntaxViewportWarm/go/100KiB | 1.7 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorSyntaxViewportWarm/go/10MiB | 1.84 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 1.09x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxViewportWarm/java/100KiB | 1.77 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorSyntaxViewportWarm/java/10MiB | 1.65 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.93x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxViewportWarm/markdown/100KiB | 1.51 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorSyntaxViewportWarm/markdown/10MiB | 1.52 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 1.01x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeInLine/go/100KiB | 4.28 µs (not judged: CPU differs from the reference machine) | 2.47 KiB | 6 |  | — | — not judged |
| BenchmarkEditorSyntaxTypeInLine/go/10MiB | 4.59 µs (not judged: CPU differs from the reference machine) | 2.89 KiB | 10 |  | — | ✅ within (scale 1.07x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeInLine/java/100KiB | 3.99 µs (not judged: CPU differs from the reference machine) | 2.47 KiB | 6 |  | — | — not judged |
| BenchmarkEditorSyntaxTypeInLine/java/10MiB | 4.26 µs (not judged: CPU differs from the reference machine) | 2.89 KiB | 10 |  | — | ✅ within (scale 1.07x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeInLine/markdown/100KiB | 4.02 µs (not judged: CPU differs from the reference machine) | 2.47 KiB | 6 |  | — | — not judged |
| BenchmarkEditorSyntaxTypeInLine/markdown/10MiB | 4.21 µs (not judged: CPU differs from the reference machine) | 2.89 KiB | 10 |  | — | ✅ within (scale 1.05x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeCatchUp/go/100KiB | 61.5 µs (not judged: CPU differs from the reference machine) | 3.02 KiB | 19 |  | — | — not judged |
| BenchmarkEditorSyntaxTypeCatchUp/go/10MiB | 72.4 µs (not judged: CPU differs from the reference machine) | 3.49 KiB | 23 |  | — | ✅ within (scale 1.18x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeCatchUp/java/100KiB | 70.8 µs (not judged: CPU differs from the reference machine) | 3.05 KiB | 19 |  | — | — not judged |
| BenchmarkEditorSyntaxTypeCatchUp/java/10MiB | 57.3 µs (not judged: CPU differs from the reference machine) | 3.48 KiB | 23 |  | — | ✅ within (scale 0.81x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxTypeCatchUp/markdown/100KiB | 64 µs (not judged: CPU differs from the reference machine) | 4.73 KiB | 114 |  | — | — not judged |
| BenchmarkEditorSyntaxTypeCatchUp/markdown/10MiB | 55.8 µs (not judged: CPU differs from the reference machine) | 4.54 KiB | 83 |  | — | ✅ within (scale 0.87x vs 100KiB <= 1.5x) |
| BenchmarkEditorSyntaxFullPass/go/100KiB | 1.99 ms (not judged: CPU differs from the reference machine) | 120 KiB | 599 | MB/s: 51.45 | — | — not judged |
| BenchmarkEditorSyntaxFullPass/java/100KiB | 1.92 ms (not judged: CPU differs from the reference machine) | 102 KiB | 573 | MB/s: 53.41 | — | — not judged |
| BenchmarkEditorSyntaxFullPass/markdown/100KiB | 1.02 ms (not judged: CPU differs from the reference machine) | 96.5 KiB | 1213 | MB/s: 100.6 | — | — not judged |
| BenchmarkEditorSyntaxFirstUse/go | 76.8 µs (not judged: CPU differs from the reference machine) | 78.3 KiB | 92 |  | — | — not judged |
| BenchmarkEditorSyntaxFirstUse/java | 81 µs (not judged: CPU differs from the reference machine) | 84.3 KiB | 93 |  | — | — not judged |
| BenchmarkEditorSyntaxFirstUse/markdown | 72.7 µs (not judged: CPU differs from the reference machine) | 74.9 KiB | 100 |  | — | — not judged |
| BenchmarkEditorSyntaxSemanticBuild/go/100KiB | 68.2 µs (not judged: CPU differs from the reference machine) | 35.4 KiB | 157 |  | — | — not judged |
| BenchmarkEditorSyntaxSemanticBuild/go/10MiB | 9.71 ms (not judged: CPU differs from the reference machine) | 3.38 MiB | 13853 |  | — | — not judged |
| BenchmarkEditorSyntaxSemanticBuild/longline/100KiB | 144 µs (not judged: CPU differs from the reference machine) | 608 KiB | 16 |  | — | — not judged |
| BenchmarkEditorViewFrameJitter/idle | 19.4 µs | 16 B | 0 | gc-pause-max-ns: 0, max-cpu-ns: 62150, mutex-wait-ns: 0, over-25ms: 0, over-5ms: 0, sched-wait-over-1ms: 0, sched-wait-over-5ms: 0, seconds: 0.2329, worst-cpu-ns: 54130, worst-ns: 77420 | — | — no budget |
| BenchmarkEditorViewFrameJitter/busy | 19.5 µs | 16 B | 0 | gc-pause-max-ns: 0, max-cpu-ns: 62710, mutex-wait-ns: 0, over-25ms: 0, over-5ms: 0, sched-wait-over-1ms: 0, sched-wait-over-5ms: 0, seconds: 0.2327, worst-cpu-ns: 54630, worst-ns: 82020 | — | — no budget |
| BenchmarkEditorViewMinimapEdit/type/100KiB | 508 µs (not judged: CPU differs from the reference machine) | 3.37 KiB | 6 | minimap-px/op: 320000, minimap-rows/op: 373.5 | — | ✅ within |
| BenchmarkEditorViewMinimapEdit/type/10MiB | 509 µs (not judged: CPU differs from the reference machine) | 4.03 KiB | 10 | minimap-px/op: 320000, minimap-rows/op: 377.5 | — | ✅ within (scale 1.00x vs 100KiB <= 2x) |
| BenchmarkEditorViewMinimapEdit/enter/100KiB | 508 µs (not judged: CPU differs from the reference machine) | 3.38 KiB | 6 | minimap-px/op: 320000, minimap-rows/op: 372.5 | — | ✅ within |
| BenchmarkEditorViewMinimapEdit/enter/10MiB | 509 µs (not judged: CPU differs from the reference machine) | 4.03 KiB | 10 | minimap-px/op: 320000, minimap-rows/op: 377.5 | — | ✅ within (scale 1.00x vs 100KiB <= 2x) |
| BenchmarkEditorViewMinimapEdit/caret/100KiB | 24.5 µs (not judged: CPU differs from the reference machine) | 32 B | 0 | minimap-px/op: 0, minimap-rows/op: 0 | — | ✅ within |
| BenchmarkEditorViewMinimapEdit/caret/10MiB | 22.6 µs (not judged: CPU differs from the reference machine) | 32 B | 0 | minimap-px/op: 0, minimap-rows/op: 0 | — | ✅ within (scale 0.92x vs 100KiB <= 2x) |
| BenchmarkEditorViewPacedFrames/open-wrap/100KiB | 243 ms | 1.11 MiB | 2996 | dropped: 0, frames: 30, late-max-ns: 1322000, paint-max-ns: 997500, wake-max-ns: 1011000 | — | — no budget |
| BenchmarkEditorViewPacedFrames/open-wrap/10MiB | 243 ms | 3.3 MiB | 3693 | dropped: 0, frames: 30, late-max-ns: 1259000, paint-max-ns: 463600, wake-max-ns: 1009000 | — | — no budget |
| BenchmarkEditorViewPacedFrames/scroll/100KiB | 993 ms | 3.37 MiB | 10016 | dropped: 0, frames: 120, late-max-ns: 1498000, paint-max-ns: 656300, wake-max-ns: 1047000 | — | — no budget |
| BenchmarkEditorViewPacedFrames/scroll/10MiB | 993 ms | 2.46 MiB | 1224 | dropped: 0, frames: 120, late-max-ns: 1357000, paint-max-ns: 466800, wake-max-ns: 1033000 | — | — no budget |
| BenchmarkEditorViewPaint/plain/100KiB | 18.3 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/plain/10MiB | 16 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.87x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/large-fold/100KiB | 31.5 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/large-fold/10MiB | 33.7 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 1.07x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/go/100KiB | 24.4 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/go/10MiB | 19.6 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.81x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/indent-guides/100KiB | 29.9 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/indent-guides/10MiB | 26.3 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.88x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/java/100KiB | 26.1 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/java/10MiB | 19.6 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.75x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/wrap/100KiB | 24.8 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/wrap/10MiB | 19.8 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.80x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/minimap/100KiB | 24.4 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/minimap/10MiB | 19.8 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.81x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/longline/100KiB | 6.92 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/longline/10MiB | 6.93 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 1.00x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/longline-wrap/100KiB | 48.8 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/longline-wrap/10MiB | 55.5 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 1.14x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/cjk/100KiB | 30.8 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/cjk/10MiB | 25.8 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.84x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/mixed/100KiB | 32.5 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/mixed/10MiB | 34.3 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 1.06x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/selection/100KiB | 24.6 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/selection/10MiB | 19.8 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.81x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/markers/100KiB | 33.6 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/markers/10MiB | 27.5 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.82x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/colors/100KiB | 25.8 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/colors/10MiB | 20.5 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.80x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaint/gutter/100KiB | 27.7 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPaint/gutter/10MiB | 22.6 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.82x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewType/go/100KiB | 61.8 µs (not judged: CPU differs from the reference machine) | 2.86 KiB | 6 |  | — | ✅ within |
| BenchmarkEditorViewType/go/10MiB | 50.1 µs (not judged: CPU differs from the reference machine) | 3.25 KiB | 10 |  | — | ✅ within (scale 0.81x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/longline/100KiB | 11.1 µs (not judged: CPU differs from the reference machine) | 1.86 KiB | 6 |  | — | ✅ within |
| BenchmarkEditorViewType/longline/10MiB | 12.3 µs (not judged: CPU differs from the reference machine) | 2.31 KiB | 10 |  | — | ✅ within (scale 1.10x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/longline-wrap/100KiB | 67.3 µs (not judged: CPU differs from the reference machine) | 2.31 KiB | 8 |  | — | ✅ within |
| BenchmarkEditorViewType/longline-wrap/10MiB | 80.2 µs (not judged: CPU differs from the reference machine) | 2.93 KiB | 13 |  | — | ✅ within (scale 1.19x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/minimap/100KiB | 503 µs (not judged: CPU differs from the reference machine) | 3.28 KiB | 6 |  | — | ✅ within |
| BenchmarkEditorViewType/minimap/10MiB | 495 µs (not judged: CPU differs from the reference machine) | 3.92 KiB | 10 |  | — | ✅ within (scale 0.98x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/longline-wrap-minimap/100KiB | 713 µs (not judged: CPU differs from the reference machine) | 3.82 KiB | 20 |  | — | ✅ within |
| BenchmarkEditorViewType/longline-wrap-minimap/10MiB | 987 µs (not judged: CPU differs from the reference machine) | 4.86 KiB | 31 |  | — | ✅ within (scale 1.38x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/colors/100KiB | 65.7 µs (not judged: CPU differs from the reference machine) | 2.86 KiB | 6 |  | — | ✅ within |
| BenchmarkEditorViewType/colors/10MiB | 56.4 µs (not judged: CPU differs from the reference machine) | 3.29 KiB | 10 |  | — | ✅ within (scale 0.86x vs 100KiB <= 2x) |
| BenchmarkEditorViewType/wrap/100KiB | 48.8 µs (not judged: CPU differs from the reference machine) | 2.84 KiB | 7 |  | — | ✅ within |
| BenchmarkEditorViewType/wrap/10MiB | 49.8 µs (not judged: CPU differs from the reference machine) | 3.26 KiB | 10 |  | — | ✅ within (scale 1.02x vs 100KiB <= 2x) |
| BenchmarkEditorViewEnter/go/100KiB | 51.5 µs (not judged: CPU differs from the reference machine) | 2.82 KiB | 6 |  | — | ✅ within |
| BenchmarkEditorViewEnter/go/10MiB | 46.2 µs (not judged: CPU differs from the reference machine) | 3.25 KiB | 10 |  | — | ✅ within (scale 0.90x vs 100KiB <= 2x) |
| BenchmarkEditorViewUndoRedo/go/100KiB | 62.4 µs (not judged: CPU differs from the reference machine) | 21 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewUndoRedo/go/10MiB | 49.2 µs (not judged: CPU differs from the reference machine) | 16 B | 0 |  | — | ✅ within (scale 0.79x vs 100KiB <= 2x) |
| BenchmarkEditorViewCaretMove/go/100KiB | 25.9 µs (not judged: CPU differs from the reference machine) | 32 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewCaretMove/go/10MiB | 23 µs (not judged: CPU differs from the reference machine) | 32 B | 0 |  | — | ✅ within (scale 0.89x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPageMove/go/100KiB | 26.3 µs (not judged: CPU differs from the reference machine) | 32 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewPageMove/go/10MiB | 25.2 µs (not judged: CPU differs from the reference machine) | 32 B | 0 |  | — | ✅ within (scale 0.96x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewScroll/go/100KiB | 25 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewScroll/go/10MiB | 20.3 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 0.81x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewScroll/large-fold/100KiB | 32.4 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewScroll/large-fold/10MiB | 34.7 µs (not judged: CPU differs from the reference machine) | 0 B | 0 |  | — | ✅ within (scale 1.07x vs 100KiB <= 1.5x) |
| BenchmarkEditorViewPaste/go/100KiB | 1.65 ms (not judged: CPU differs from the reference machine) | 1.09 MiB | 666 |  | — | — not judged |
| BenchmarkEditorViewPaste/go/10MiB | 1.74 ms (not judged: CPU differs from the reference machine) | 1.1 MiB | 727 |  | — | ✅ within (scale 1.05x vs 100KiB <= 2x) |
| BenchmarkEditorViewOpen/go/100KiB | 159 µs (not judged: CPU differs from the reference machine) | 121 KiB | 515 |  | — | — not judged |
| BenchmarkEditorViewOpen/go/10MiB | 153 µs (not judged: CPU differs from the reference machine) | 121 KiB | 514 |  | — | ✅ within (scale 0.97x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/java/100KiB | 154 µs (not judged: CPU differs from the reference machine) | 121 KiB | 515 |  | — | — not judged |
| BenchmarkEditorViewOpen/java/10MiB | 153 µs (not judged: CPU differs from the reference machine) | 121 KiB | 514 |  | — | ✅ within (scale 1.00x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/json/100KiB | 129 µs (not judged: CPU differs from the reference machine) | 120 KiB | 515 |  | — | — not judged |
| BenchmarkEditorViewOpen/json/10MiB | 126 µs (not judged: CPU differs from the reference machine) | 119 KiB | 514 |  | — | ✅ within (scale 0.98x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/markdown/100KiB | 160 µs (not judged: CPU differs from the reference machine) | 125 KiB | 521 |  | — | — not judged |
| BenchmarkEditorViewOpen/markdown/10MiB | 162 µs (not judged: CPU differs from the reference machine) | 125 KiB | 520 |  | — | ✅ within (scale 1.01x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/log/100KiB | 184 µs (not judged: CPU differs from the reference machine) | 120 KiB | 512 |  | — | — not judged |
| BenchmarkEditorViewOpen/log/10MiB | 186 µs (not judged: CPU differs from the reference machine) | 120 KiB | 512 |  | — | ✅ within (scale 1.01x vs 100KiB <= 4x) |
| BenchmarkEditorViewOpen/mixed/100KiB | 168 µs (not judged: CPU differs from the reference machine) | 122 KiB | 517 |  | — | — not judged |
| BenchmarkEditorViewOpen/mixed/10MiB | 167 µs (not judged: CPU differs from the reference machine) | 122 KiB | 517 |  | — | ✅ within (scale 1.00x vs 100KiB <= 4x) |
| BenchmarkEditorViewPrepareReload/go/100KiB | 207 µs (not judged: CPU differs from the reference machine) | 112 KiB | 69 | MB/s: 495.8 | — | — not judged |
| BenchmarkEditorViewPrepareReload/go/10MiB | 9.13 ms (not judged: CPU differs from the reference machine) | 11 MiB | 5907 | MB/s: 1149 | — | — not judged |
| BenchmarkEditorViewPrepareReload/java/100KiB | 191 µs (not judged: CPU differs from the reference machine) | 112 KiB | 69 | MB/s: 537 | — | — not judged |
| BenchmarkEditorViewPrepareReload/java/10MiB | 9.5 ms (not judged: CPU differs from the reference machine) | 11 MiB | 5904 | MB/s: 1115 | — | — not judged |
| BenchmarkEditorViewPrepareReload/json/100KiB | 232 µs (not judged: CPU differs from the reference machine) | 112 KiB | 69 | MB/s: 442.1 | — | — not judged |
| BenchmarkEditorViewPrepareReload/json/10MiB | 23.3 ms (not judged: CPU differs from the reference machine) | 10.8 MiB | 5836 | MB/s: 450.3 | — | — not judged |
| BenchmarkEditorViewPrepareReload/markdown/100KiB | 142 µs (not judged: CPU differs from the reference machine) | 112 KiB | 70 | MB/s: 724.2 | — | — not judged |
| BenchmarkEditorViewPrepareReload/markdown/10MiB | 6.13 ms (not judged: CPU differs from the reference machine) | 10.9 MiB | 5993 | MB/s: 1711 | — | — not judged |
| BenchmarkEditorViewPrepareReload/log/100KiB | 72.3 µs (not judged: CPU differs from the reference machine) | 112 KiB | 70 | MB/s: 1418 | — | — not judged |
| BenchmarkEditorViewPrepareReload/log/10MiB | 3.97 ms (not judged: CPU differs from the reference machine) | 10.9 MiB | 6007 | MB/s: 2639 | — | — not judged |
| BenchmarkEditorViewPrepareReload/mixed/100KiB | 118 µs (not judged: CPU differs from the reference machine) | 112 KiB | 70 | MB/s: 868.1 | — | — not judged |
| BenchmarkEditorViewPrepareReload/mixed/10MiB | 6.08 ms (not judged: CPU differs from the reference machine) | 10.9 MiB | 6005 | MB/s: 1724 | — | — not judged |
| BenchmarkEditorViewRewrap/go/100KiB | 104 µs (not judged: CPU differs from the reference machine) | 255 B | 15 |  | — | — not judged |
| BenchmarkEditorViewRewrap/go/10MiB | 30.4 µs (not judged: CPU differs from the reference machine) | 152 B | 9 |  | — | — not judged |
| BenchmarkEditorViewMemory/go/100KiB | 2.67 ms | 238 KiB | 623 | retained-B: 76 KiB, retained/text-byte: 0.7603 | — | ✅ within |
| BenchmarkEditorViewMemory/go/10MiB | 12.2 ms | 11.1 MiB | 6460 | retained-B: 902 KiB, retained/text-byte: 0.08804 | — | ✅ within |
| BenchmarkEditorViewMemory/json/100KiB | 2.65 ms | 237 KiB | 623 | retained-B: 76 KiB, retained/text-byte: 0.7594 | — | ✅ within |
| BenchmarkEditorViewMemory/json/10MiB | 26.4 ms | 10.9 MiB | 6389 | retained-B: 710 KiB, retained/text-byte: 0.06934 | — | ✅ within |
| BenchmarkEditorViewMemory/markdown/100KiB | 2.61 ms | 243 KiB | 630 | retained-B: 78.4 KiB, retained/text-byte: 0.783 | — | ✅ within |
| BenchmarkEditorViewMemory/markdown/10MiB | 9.13 ms | 11 MiB | 6552 | retained-B: 836 KiB, retained/text-byte: 0.08162 | — | ✅ within |
| BenchmarkEditorViewMemory/mixed/100KiB | 2.61 ms | 240 KiB | 626 | retained-B: 76.8 KiB, retained/text-byte: 0.7674 | — | ✅ within |
| BenchmarkEditorViewMemory/mixed/10MiB | 9.19 ms | 11 MiB | 6561 | retained-B: 803 KiB, retained/text-byte: 0.07842 | — | ✅ within |
| BenchmarkEditorViewMemory/history-typing-minimap-off/100KiB | 13.9 ms | 909 KiB | 2792 | edit-delta-B/doc: 188800, retained-B: 356 KiB, retained/text-byte: 3.558 | — | ✅ within |
| BenchmarkEditorViewMemory/history-typing-minimap-on/100KiB | 125 ms | 3.5 MiB | 2810 | edit-delta-B/doc: 1479000, retained-B: 1.59 MiB, retained/text-byte: 16.27 | — | ✅ within |
| BenchmarkEditorViewMemory/history-replace-minimap-off/100KiB | 5.32 ms | 2.76 MiB | 1230 | edit-delta-B/doc: 920900, retained-B: 974 KiB, retained/text-byte: 9.736 | — | ✅ within |
| BenchmarkEditorViewMemory/history-replace-minimap-on/100KiB | 9.33 ms | 5.44 MiB | 1263 | edit-delta-B/doc: 2236000, retained-B: 2.26 MiB, retained/text-byte: 23.13 | — | ⚠️ over: retained-B 2.26 MiB > 2.15 MiB (+5%) |
| BenchmarkEditorViewMemory/history-branch-minimap-off/100KiB | 4.63 ms | 1.51 MiB | 953 | edit-delta-B/doc: 353600, retained-B: 521 KiB, retained/text-byte: 5.212 | — | ✅ within |
| BenchmarkEditorViewMemory/history-branch-minimap-on/100KiB | 7.9 ms | 4.17 MiB | 984 | edit-delta-B/doc: 1662000, retained-B: 1.81 MiB, retained/text-byte: 18.54 | — | ✅ within |
| BenchmarkEditorViewMemory/history-undo-redo-minimap-off/100KiB | 4.72 ms | 1.5 MiB | 936 | edit-delta-B/doc: 464000, retained-B: 528 KiB, retained/text-byte: 5.276 | — | ✅ within |
| BenchmarkEditorViewMemory/history-undo-redo-minimap-on/100KiB | 8.42 ms | 4.18 MiB | 969 | edit-delta-B/doc: 1778000, retained-B: 1.82 MiB, retained/text-byte: 18.66 | — | ✅ within |
| BenchmarkEditorViewMemory/history-close-multiple-minimap-off/100KiB | 6.9 ms | 2.6 MiB | 2286 | after-close-B: 46.5 B, edit-delta-B/doc: 232900, retained-B: 373 KiB, retained/text-byte: 3.729 | — | ✅ within |
| BenchmarkEditorViewMemory/history-close-multiple-minimap-on/100KiB | 11.4 ms | 10.5 MiB | 2349 | after-close-B: 76.8 B, edit-delta-B/doc: 1533000, retained-B: 2.48 MiB, retained/text-byte: 25.36 | — | ⚠️ over: retained-B 2.48 MiB > 2.15 MiB (+15%) |
| BenchmarkEditorViewMemory/history-typing-minimap-off/10MiB | 26.1 ms | 11.9 MiB | 9714 | edit-delta-B/doc: 220100, retained-B: 9.85 MiB, retained/text-byte: 0.9848 | — | ✅ within |
| BenchmarkEditorViewMemory/history-typing-minimap-on/10MiB | 134 ms | 14.5 MiB | 9732 | edit-delta-B/doc: 1511000, retained-B: 7.38 MiB, retained/text-byte: 0.7381 | — | ✅ within |
| BenchmarkEditorViewMemory/history-replace-minimap-off/10MiB | 167 ms | 258 MiB | 53683 | edit-delta-B/doc: 44650000, retained-B: 43.5 MiB, retained/text-byte: 4.346 | — | ⚠️ over: retained-B 43.5 MiB > 17 MiB (+156%) |
| BenchmarkEditorViewMemory/history-replace-minimap-on/10MiB | 171 ms | 260 MiB | 53716 | edit-delta-B/doc: 45960000, retained-B: 44.8 MiB, retained/text-byte: 4.477 | — | ⚠️ over: retained-B 44.8 MiB > 17 MiB (+163%) |
| BenchmarkEditorViewMemory/history-branch-minimap-off/10MiB | 91.4 ms | 134 MiB | 30112 | edit-delta-B/doc: 33490000, retained-B: 39.5 MiB, retained/text-byte: 3.949 | — | ⚠️ over: retained-B 39.5 MiB > 17 MiB (+132%) |
| BenchmarkEditorViewMemory/history-branch-minimap-on/10MiB | 95.8 ms | 137 MiB | 30143 | edit-delta-B/doc: 34800000, retained-B: 40.8 MiB, retained/text-byte: 4.079 | — | ⚠️ over: retained-B 40.8 MiB > 17 MiB (+140%) |
| BenchmarkEditorViewMemory/history-undo-redo-minimap-off/10MiB | 96.2 ms | 134 MiB | 30087 | edit-delta-B/doc: 44640000, retained-B: 43.5 MiB, retained/text-byte: 4.346 | — | ⚠️ over: retained-B 43.5 MiB > 17 MiB (+156%) |
| BenchmarkEditorViewMemory/history-undo-redo-minimap-on/10MiB | 100 ms | 137 MiB | 30120 | edit-delta-B/doc: 45960000, retained-B: 44.8 MiB, retained/text-byte: 4.476 | — | ⚠️ over: retained-B 44.8 MiB > 17 MiB (+163%) |
| BenchmarkEditorViewMemory/history-close-multiple-minimap-off/10MiB | 155 ms | 218 MiB | 54805 | after-close-B: 1.13 KiB, edit-delta-B/doc: 22320000, retained-B: 28.8 MiB, retained/text-byte: 2.884 | — | ⚠️ over: retained-B 28.8 MiB > 17 MiB (+70%) |
| BenchmarkEditorViewMemory/history-close-multiple-minimap-on/10MiB | 160 ms | 226 MiB | 54849 | after-close-B: 1.13 KiB, edit-delta-B/doc: 23620000, retained-B: 31 MiB, retained/text-byte: 3.095 | — | ⚠️ over: retained-B 31 MiB > 17 MiB (+82%) |
| BenchmarkEditorViewReload/go/100KiB | 248 ns (not judged: CPU differs from the reference machine) | 229 B | 0 |  | — | ✅ within |
| BenchmarkEditorViewReload/go/10MiB | 308 ns (not judged: CPU differs from the reference machine) | 229 B | 0 |  | — | ✅ within (scale 1.24x vs 100KiB <= 2x) |
| BenchmarkEditorViewWrapSettle/100KiB | 479 µs | 201 KiB | 630.5 | frames: 1, gc-pause-max-ns: 206300, max-cpu-ns: 720500, mutex-wait-ns: 336000, over-25ms: 0, over-5ms: 0, sched-wait-over-1ms: 0, sched-wait-over-5ms: 0, worst-cpu-ns: 613200, worst-ns: 892600 | — | — no budget |
| BenchmarkEditorViewWrapSettle/10MiB | 34.6 ms | 2.52 MiB | 2195 | frames: 1139, gc-pause-max-ns: 0, max-cpu-ns: 317600, mutex-wait-ns: 35000, over-25ms: 0, over-5ms: 0, sched-wait-over-1ms: 0, sched-wait-over-5ms: 0, worst-cpu-ns: 317600, worst-ns: 320200 | — | — no budget |
| BenchmarkEditorViewWorstFrame/open-wrap/100KiB | 599 µs | 199 KiB | 627 | p99-ns: 513500, worst-ns: 898400 | — | — no budget |
| BenchmarkEditorViewWorstFrame/open-wrap/10MiB | 4.94 ms | 282 KiB | 617 | p99-ns: 308000, worst-ns: 308000 | — | — no budget |
| BenchmarkEditorViewWorstFrame/resize-wrap/100KiB | 290 µs | 656 B | 30 | p99-ns: 384200, worst-ns: 469400 | — | — no budget |
| BenchmarkEditorViewWorstFrame/resize-wrap/10MiB | 70.1 µs | 624 B | 30 | p99-ns: 84250, worst-ns: 118000 | — | — no budget |
| BenchmarkEditorViewWorstFrame/jump-wrap/100KiB | 69.7 µs | 5.27 KiB | 81 | p99-ns: 100600, worst-ns: 185700 | — | — no budget |
| BenchmarkEditorViewWorstFrame/jump-wrap/10MiB | 71.4 µs | 7.33 KiB | 71 | p99-ns: 117100, worst-ns: 303100 | — | — no budget |
| BenchmarkEditorViewWorstFrame/jump/100KiB | 64 µs | 2.06 KiB | 14 | p99-ns: 80400, worst-ns: 140700 | — | — no budget |
| BenchmarkEditorViewWorstFrame/jump/10MiB | 54.5 µs | 2.75 KiB | 14 | p99-ns: 73650, worst-ns: 130900 | — | — no budget |
| BenchmarkEditorViewWorstFrame/fold/100KiB | 60.6 µs | 4.12 KiB | 40 | p99-ns: 83920, worst-ns: 164200 | — | — no budget |
| BenchmarkEditorViewWorstFrame/fold/10MiB | 47.4 µs | 3.76 KiB | 30 | p99-ns: 74830, worst-ns: 145600 | — | — no budget |

This report never fails the build; overruns are findings to fix or to justify in the PR.

