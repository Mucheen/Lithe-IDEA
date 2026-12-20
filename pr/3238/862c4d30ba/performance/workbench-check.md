# Workbench performance report

- Machine: darwin/arm64, Apple M5
- Reference machine: m4-mbp (physical), Apple M4
- Time budgets: not judged: CPU differs from the reference machine
- Large size: none seen
- Samples: 6 per benchmark
- Base machine: darwin/arm64, Apple M5

Summary: 8 results, 3 within budget, 2 over budget, 0 without budget, 3 not judged

| Benchmark | ns/op | B/op | allocs/op | extra metrics | vs base | Budget |
| --- | ---: | ---: | ---: | --- | --- | --- |
| BenchmarkWorkbenchOpenProject/tree/1000files | 36.2 ms (not judged: CPU differs from the reference machine) | 12.9 MiB | 4151 |  | -17.6% ns/op, allocs +28 | — not judged |
| BenchmarkWorkbenchOpenProject/tree/20000files | 37 ms (not judged: CPU differs from the reference machine) | 12.8 MiB | 3755 |  | +7.9% ns/op, allocs -15 | ✅ within (scale 1.02x vs 1000files <= 1.5x) |
| BenchmarkWorkbenchTreeScroll/wheel/1000rows | 375 µs (not judged: CPU differs from the reference machine) | 55.7 KiB | 166.5 |  | -7.4% ns/op, allocs -1 | ✅ within |
| BenchmarkWorkbenchTreeScroll/wheel/20000rows | 404 µs (not judged: CPU differs from the reference machine) | 80.9 KiB | 267 |  | -15.6% ns/op, allocs -20 | ⚠️ over: B/op 80.9 KiB > 64 KiB (+26%) (scale 1.08x vs 1000rows <= 1.5x) |
| BenchmarkWorkbenchSearch/warm/1000files | 10.4 ms (not judged: CPU differs from the reference machine) | 157 KiB | 522.5 |  | -15.5% ns/op, allocs -1 | — not judged |
| BenchmarkWorkbenchSearch/cold/1000files | 15.8 ms (not judged: CPU differs from the reference machine) | 157 KiB | 540 |  | -27.6% ns/op, allocs +5 | — not judged |
| BenchmarkWorkbenchSearch/warm/20000files | 53.4 ms (not judged: CPU differs from the reference machine) | 223 KiB | 806 |  | -16.9% ns/op, allocs -1 | ⚠️ over: scale 5.13x vs 1000files > 4x |
| BenchmarkWorkbenchSearch/cold/20000files | 174 ms (not judged: CPU differs from the reference machine) | 223 KiB | 803 |  | -29.8% ns/op, allocs = | ✅ within (scale 11.00x vs 1000files <= 25x) |

This report never fails the build; overruns are findings to fix or to justify in the PR.

