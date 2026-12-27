# 依赖性能对照

Head: `c8d56ee9738b5c9a5d5ca0cc126ba03befbf5ca8` · Viva `github.com/Lithe-IDEA/viva@v0.7.2-0.20261226091543-5c199150ab9d` · 终端模块 Viva `github.com/Lithe-IDEA/viva@v0.7.2-0.20261226091543-5c199150ab9d` · Limn `github.com/ekesti/limn@v0.9.0` · Core `https://github.com/Lithe-IDEA/Lithe-core-rust.git@a1e84700f1e8e27d97533018c53cff3c7b73871c` (release) · go version go1.27.5 darwin/arm64, rustc 1.100.0 (0ef1bc386 2026-11-09) · Apple M5 (darwin/arm64, GOMAXPROCS=2) / darwin/arm64 / Apple M5

全 PR 对照，非单独 Viva 归因。中位数：前 → 后 (绝对差，相对差)。200ms × 6，默认大文档 10MiB；编码 64MiB、1x × 6。
内存场景强制 GC，不据此判断延迟。无头结果不是上屏时延。计时信号须空闲同机交替复测，未解释前不得合入。

base: [editor.txt](base/editor.txt) [workbench.txt](base/workbench.txt) [special.txt](base/special.txt) [encoding.txt](base/encoding.txt) [modules.txt](base/modules.txt) [agentManager.txt](base/agentManager.txt) [terminal.txt](base/terminal.txt) [checks.jsonl](base/checks.jsonl) [history-1.txt](base/history-1.txt) [history-2.txt](base/history-2.txt) [history-3.txt](base/history-3.txt) [history-4.txt](base/history-4.txt) [history-5.txt](base/history-5.txt) [history-6.txt](base/history-6.txt)
head: [editor.txt](head/editor.txt) [workbench.txt](head/workbench.txt) [special.txt](head/special.txt) [encoding.txt](head/encoding.txt) [modules.txt](head/modules.txt) [agentManager.txt](head/agentManager.txt) [terminal.txt](head/terminal.txt) [checks.jsonl](head/checks.jsonl) [history-1.txt](head/history-1.txt) [history-2.txt](head/history-2.txt) [history-3.txt](head/history-3.txt) [history-4.txt](head/history-4.txt) [history-5.txt](head/history-5.txt) [history-6.txt](head/history-6.txt)

[编辑器 compare](editor-compare.md) · [工作台 compare](workbench-compare.md)

- release: 未提供，未验证累计变化
- fixed: 未提供，未验证累计变化

**确定性失败 0，需复核 45**

- base: BenchmarkEditorViewPacedFrames/open-wrap/100KiB 分配峰值增加；需复核
- base: BenchmarkEditorViewWrapSettle/100KiB 分配峰值增加；需复核
- base: BenchmarkEditorViewWrapSettle/10MiB 分配峰值增加；需复核
- base: BenchmarkEditorViewWorstFrame/resize-wrap/10MiB allocs/op 增长；需复核
- base: BenchmarkEditorViewWorstFrame/jump-wrap/100KiB 分配峰值增加；需复核
- base: BenchmarkEditorViewWorstFrame/jump-wrap/10MiB allocs/op 增长；分配峰值增加；需复核；耗时改善
- base: BenchmarkEditorViewWorstFrame/fold/10MiB 分配峰值增加；需复核
- base: BenchmarkWorkbenchOpenProject/tree/1000files 分配峰值增加；需复核；耗时改善
- base: BenchmarkWorkbenchSearch/cold/20000files 分配峰值增加；需复核
- base: BenchmarkWorkbenchOutputAppend/line/4000lines 分配峰值增加；需复核
- base: BenchmarkWorkbenchOutputAppend/64KiB/0lines 分配峰值增加；需复核
- base: BenchmarkWorkbenchType/breakpointBelow/100KiB 分配峰值增加；需复核
- base: BenchmarkWorkbenchType/breakpointBelow/10MiB 分配峰值增加；需复核
- base: BenchmarkWorkbenchType/breakpointEnd/100KiB 分配峰值增加；需复核
- base: BenchmarkWorkbenchTypeLayers/window/100KiB 分配峰值增加；需复核
- base: BenchmarkWorkbenchTypeLayers/workbench/100KiB 分配峰值增加；需复核
- base: BenchmarkWorkbenchTypeLayers/workbench/10MiB 分配峰值增加；需复核
- base: BenchmarkWorkbenchTypeLayers/console/100KiB 分配峰值增加；需复核
- base: BenchmarkWorkbenchTypeLayers/console/10MiB 分配峰值增加；需复核
- base: BenchmarkWorkbenchTypeLayers/output/100KiB 分配峰值增加；需复核
- base: BenchmarkWorkbenchTypeLayers/output/10MiB 分配峰值增加；需复核
- base: BenchmarkProjectTreeFirstExpand500 allocs/op 增长；分配峰值增加；需复核
- base: BenchmarkProjectTreeResize1000 分配峰值增加；需复核
- base: BenchmarkGitLogAppend100/Projection/1000 分配峰值增加；需复核
- base: BenchmarkGitLogAppend100/Page/5000 分配峰值增加；需复核
- base: BenchmarkGitLogAppend100/Projection/10000 分配峰值增加；需复核
- base: BenchmarkGitLogSteady/Paint10kRefs50kCommits 分配峰值增加；需复核
- base: BenchmarkLargeDocumentEncoding/firstFrame/gbk/64MiB allocs/op 增长；分配峰值增加；需复核
- base: BenchmarkLargeDocumentEncoding/write/utf-16le/64MiB 分配峰值增加；需复核
- base: BenchmarkCoreCommand/GitDiff/2000lines 分配峰值增加；需复核；耗时改善
- base: BenchmarkCoreCommand/GitHistoryPage/100 allocs/op 增长；分配峰值增加；需复核
- base: BenchmarkCoreCommand/GitGraph/5000 分配峰值增加；需复核
- base: BenchmarkCoreCommand/MarkdownEditPlan 明显变慢；需复核
- base: BenchmarkCoreToggleLineComment/100KiB 分配峰值增加；需复核
- base: BenchmarkOutputEncodingBridge/ascii/4096/bytes 分配峰值增加；需复核
- base: BenchmarkOutputEncodingBridge/ascii/32768/bytes 分配峰值增加；需复核
- base: BenchmarkOutputEncodingBridge/mixed-1pct-gbk/4096/bytes 明显变慢；分配峰值增加；需复核
- base: BenchmarkOutputEncodingBridge/gbk/4096/bytes 明显变慢；分配峰值增加；需复核
- base: BenchmarkOutputEncodingBridge/gbk/32768/bytes 明显变慢；需复核
- base: BenchmarkRankNamesMarketplace1000 明显变慢；分配峰值增加；需复核
- base: BenchmarkEverywhereSearchIndex/warm 分配峰值增加；需复核
- base: BenchmarkWritePlainText 分配峰值增加；需复核
- base: BenchmarkWriteColoredText 分配峰值增加；需复核
- base: BenchmarkWriteCJKText 分配峰值增加；需复核
- base: BenchmarkWriteScrollback 分配峰值增加；需复核

## base → head

`ec5454695f7bf10c6e250e6e94c54e797d7a3d21` · Viva `github.com/Lithe-IDEA/viva@v0.7.2-0.20261226091543-5c199150ab9d` · 终端模块 Viva `github.com/Lithe-IDEA/viva@v0.7.2-0.20261226091543-5c199150ab9d` · Limn `github.com/ekesti/limn@v0.9.0` · Core `https://github.com/Lithe-IDEA/Lithe-core-rust.git@420af5119ffd6c3cd192693e772128746b7cf7ee` (release) · go version go1.27.5 darwin/arm64, rustc 1.100.0 (0ef1bc386 2026-11-09) · Apple M5 (darwin/arm64, GOMAXPROCS=2) / darwin/arm64 / Apple M5

查看历史 TestVcsFileHistoryLoadsPaginatesAndClears，独立测试进程峰值 RSS (B), 6 → 6：129466368 → 130392064 (+925696, 0.715%)

确定性测试均通过：TestWheelFollowsFrameTime, TestWheelStopsAtBounds, TestWheelMotionDoesNotAllocate, TestLogViewportPrefetchesAheadOfFastScroll, TestChromeTooltipSteadyPaint, TestFindDoesNotAllocateDuringPaint

### editor (189)

|场景|样本|ns/op|B/op|allocs/op|最大 allocs/op|专项指标|预算|判定|结论|
|---|---|---|---|---|---|---|---|---|---|
|BenchmarkEditorRopeBuild/go/100KiB|6 → 6|16183 → 15784.5 (-398.5, -2.462%)|114233.5 → 114233 (-0.5, 0%)|69 → 69 (0, 0%)|69 → 69|MB/s: 6331.19 → 6489.17 (+157.98, 2.495%)|ns≤253600 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorRopeBuild/go/10MiB|6 → 6|1262328.5 → 1217796.5 (-44532, -3.528%)|11315248 → 11315248 (0, 0%)|5897 → 5897 (0, 0%)|5897 → 5897|MB/s: 8309.5 → 8610.54 (+301.04, 3.623%)|ns≤15828640 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorRopeTypePair/go/100KiB|6 → 6|367.2 → 355.55 (-11.65, -3.173%)|2528 → 2528 (0, 0%)|6 → 6 (0, 0%)|6 → 6||ns≤2000 (CPU 不符，未判); B≤8192; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorRopeTypePair/go/10MiB|6 → 6|514 → 507.35 (-6.65, -1.294%)|2976 → 2976 (0, 0%)|10 → 10 (0, 0%)|10 → 10||ns≤2000 (CPU 不符，未判); B≤8192; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorRopeLineStart/go/100KiB|6 → 6|501.8 → 497.65 (-4.15, -0.827%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤500 (CPU 不符，未判); allocs≤0; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorRopeLineStart/go/10MiB|6 → 6|647.5 → 663.95 (+16.45, 2.541%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤500 (CPU 不符，未判); allocs≤0; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorRopeLineOf/go/100KiB|6 → 6|48.335 → 49.29 (+0.955, 1.976%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤500 (CPU 不符，未判); allocs≤0; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorRopeLineOf/go/10MiB|6 → 6|82.66 → 83.115 (+0.455, 0.55%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤500 (CPU 不符，未判); allocs≤0; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorRopeViewportLines/go/100KiB|6 → 6|49042 → 48667 (-375, -0.765%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤50000 (CPU 不符，未判); allocs≤0; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorRopeViewportLines/go/10MiB|6 → 6|74269 → 74009 (-260, -0.35%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤50000 (CPU 不符，未判); allocs≤0; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorRopeBytes/go/100KiB|6 → 6|6604 → 6566.5 (-37.5, -0.568%)|106496 → 106496 (0, 0%)|1 → 1 (0, 0%)|1 → 1|MB/s: 15509.895 → 15598.995 (+89.1, 0.574%)|ns≤61200 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorRopeBytes/go/10MiB|6 → 6|695760.5 → 679201 (-16559.5, -2.38%)|10493952 → 10493952 (0, 0%)|1 → 1 (0, 0%)|1 → 1|MB/s: 15070.975 → 15438.5 (+367.525, 2.439%)|ns≤5252880 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxCandidates/go/100KiB|6 → 6|140254 → 136877.5 (-3376.5, -2.407%)|17980 → 17975 (-5, -0.028%)|54 → 54 (0, 0%)|54 → 54||ns≤10000000 (CPU 不符，未判); B≤3145728|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxCandidates/go/1MiB|6 → 6|139181 → 136372.5 (-2808.5, -2.018%)|18436.5 → 18436.5 (0, 0%)|58 → 58 (0, 0%)|58 → 58||ns≤10000000 (CPU 不符，未判); B≤3145728|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxCandidates/java/100KiB|6 → 6|130385.5 → 129057 (-1328.5, -1.019%)|17167.5 → 17164 (-3.5, -0.02%)|58 → 58 (0, 0%)|58 → 58||ns≤10000000 (CPU 不符，未判); B≤3145728|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxCandidates/java/1MiB|6 → 6|131055.5 → 128763 (-2292.5, -1.749%)|17626 → 17626 (0, 0%)|62 → 62 (0, 0%)|62 → 62||ns≤10000000 (CPU 不符，未判); B≤3145728|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxCandidates/markdown/100KiB|6 → 6|130282.5 → 127179 (-3103.5, -2.382%)|11014 → 11014 (0, 0%)|170 → 170 (0, 0%)|170 → 170||ns≤10000000 (CPU 不符，未判); B≤3145728|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxCandidates/markdown/1MiB|6 → 6|130019 → 127791 (-2228, -1.714%)|11446 → 11445 (-1, -0.009%)|174 → 174 (0, 0%)|174 → 174||ns≤10000000 (CPU 不符，未判); B≤3145728|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportCold/go/100KiB|6 → 6|135502.5 → 133293 (-2209.5, -1.631%)|92273.5 → 92277 (+3.5, 0.004%)|81 → 81 (0, 0%)|81 → 81||ns≤8300000 (CPU 不符，未判); scale≤2|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportCold/go/10MiB|6 → 6|148581 → 146627.5 (-1953.5, -1.315%)|111592 → 111592 (0, 0%)|84 → 84 (0, 0%)|84 → 84||ns≤8300000 (CPU 不符，未判); scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportCold/java/100KiB|6 → 6|156930.5 → 153872.5 (-3058, -1.949%)|111854 → 111847.5 (-6.5, -0.006%)|83 → 83 (0, 0%)|83 → 83||ns≤8300000 (CPU 不符，未判); scale≤2|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportCold/java/10MiB|6 → 6|146087.5 → 143105.5 (-2982, -2.041%)|95580 → 95580 (0, 0%)|81 → 81 (0, 0%)|81 → 81||ns≤8300000 (CPU 不符，未判); scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportCold/markdown/100KiB|6 → 6|139584.5 → 136148.5 (-3436, -2.462%)|110927 → 110926.5 (-0.5, 0%)|224 → 224 (0, 0%)|224 → 224||ns≤8300000 (CPU 不符，未判); scale≤2|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportCold/markdown/10MiB|6 → 6|123321 → 120163 (-3158, -2.561%)|101892 → 101890 (-2, -0.002%)|166 → 166 (0, 0%)|166 → 166||ns≤8300000 (CPU 不符，未判); scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportWarm/go/100KiB|6 → 6|1639 → 1647.5 (+8.5, 0.519%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤100000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportWarm/go/10MiB|6 → 6|1734.5 → 1844.5 (+110, 6.342%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤100000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportWarm/java/100KiB|6 → 6|1668.5 → 1769 (+100.5, 6.023%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤100000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportWarm/java/10MiB|6 → 6|1642 → 1631 (-11, -0.67%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤100000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportWarm/markdown/100KiB|6 → 6|1501.5 → 1510.5 (+9, 0.599%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤100000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportWarm/markdown/10MiB|6 → 6|1514 → 1548 (+34, 2.246%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤100000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeInLine/go/100KiB|6 → 6|4309 → 4247 (-62, -1.439%)|2529 → 2529 (0, 0%)|6 → 6 (0, 0%)|6 → 6||ns≤500000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeInLine/go/10MiB|6 → 6|4566.5 → 4575.5 (+9, 0.197%)|2961 → 2961 (0, 0%)|10 → 10 (0, 0%)|10 → 10||ns≤500000 (CPU 不符，未判); scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeInLine/java/100KiB|6 → 6|3995 → 3987 (-8, -0.2%)|2529 → 2529 (0, 0%)|6 → 6 (0, 0%)|6 → 6||ns≤500000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeInLine/java/10MiB|6 → 6|4253.5 → 4243 (-10.5, -0.247%)|2961 → 2961 (0, 0%)|10 → 10 (0, 0%)|10 → 10||ns≤500000 (CPU 不符，未判); scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeInLine/markdown/100KiB|6 → 6|4044 → 4045.5 (+1.5, 0.037%)|2529 → 2529 (0, 0%)|6 → 6 (0, 0%)|6 → 6||ns≤500000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeInLine/markdown/10MiB|6 → 6|4257 → 4250 (-7, -0.164%)|2961 → 2961 (0, 0%)|10 → 10 (0, 0%)|10 → 10||ns≤500000 (CPU 不符，未判); scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeCatchUp/go/100KiB|6 → 6|62391 → 61867.5 (-523.5, -0.839%)|3090 → 3090 (0, 0%)|19 → 19 (0, 0%)|19 → 19||ns≤2000000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeCatchUp/go/10MiB|6 → 6|70742.5 → 71085.5 (+343, 0.485%)|3578 → 3578 (0, 0%)|23 → 23 (0, 0%)|23 → 23||ns≤2000000 (CPU 不符，未判); scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeCatchUp/java/100KiB|6 → 6|70337 → 69623.5 (-713.5, -1.014%)|3121 → 3121 (0, 0%)|19 → 19 (0, 0%)|19 → 19||ns≤2000000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeCatchUp/java/10MiB|6 → 6|56686.5 → 56129 (-557.5, -0.983%)|3565 → 3564 (-1, -0.028%)|23 → 23 (0, 0%)|23 → 23||ns≤2000000 (CPU 不符，未判); scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeCatchUp/markdown/100KiB|6 → 6|64517 → 63998.5 (-518.5, -0.804%)|4848 → 4848 (0, 0%)|114 → 114 (0, 0%)|114 → 114||ns≤2000000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeCatchUp/markdown/10MiB|6 → 6|55661 → 54706.5 (-954.5, -1.715%)|4649 → 4649 (0, 0%)|83 → 83 (0, 0%)|83 → 83||ns≤2000000 (CPU 不符，未判); scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxFullPass/go/100KiB|6 → 6|1980240.5 → 1960693 (-19547.5, -0.987%)|122728 → 122728 (0, 0%)|599 → 599 (0, 0%)|599 → 599|MB/s: 51.72 → 52.24 (+0.52, 1.005%)|ns≤5120000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxFullPass/java/100KiB|6 → 6|1906061.5 → 1865698 (-40363.5, -2.118%)|104712 → 104712 (0, 0%)|573 → 573 (0, 0%)|573 → 573|MB/s: 53.73 → 54.895 (+1.165, 2.168%)|ns≤5120000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxFullPass/markdown/100KiB|6 → 6|1038168 → 1029614.5 (-8553.5, -0.824%)|98840 → 98840 (0, 0%)|1213 → 1213 (0, 0%)|1213 → 1213|MB/s: 98.73 → 99.555 (+0.825, 0.836%)|ns≤5120000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxFirstUse/go|6 → 6|76931.5 → 76027 (-904.5, -1.176%)|80198 → 80196 (-2, -0.002%)|92 → 92 (0, 0%)|92 → 92||ns≤20000000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxFirstUse/java|6 → 6|82314.5 → 79201.5 (-3113, -3.782%)|86357 → 86356 (-1, -0.001%)|93 → 93 (0, 0%)|93 → 93||ns≤20000000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxFirstUse/markdown|6 → 6|73908.5 → 72670 (-1238.5, -1.676%)|76684.5 → 76684.5 (0, 0%)|100 → 100 (0, 0%)|100 → 100||ns≤20000000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxSemanticBuild/go/100KiB|6 → 6|66814 → 67531.5 (+717.5, 1.074%)|36272 → 36272 (0, 0%)|157 → 157 (0, 0%)|157 → 157||ns≤253600 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxSemanticBuild/go/10MiB|6 → 6|9460989.5 → 9309388 (-151601.5, -1.602%)|3543920 → 3543920 (0, 0%)|13853 → 13853 (0, 0%)|13853 → 13853||ns≤15828640 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxSemanticBuild/longline/100KiB|6 → 6|147456 → 142894 (-4562, -3.094%)|622976 → 622976 (0, 0%)|16 → 16 (0, 0%)|16 → 16||ns≤253600 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewFrameJitter/idle|6 → 6|19433.5 → 19312.5 (-121, -0.623%)|16 → 16 (0, 0%)|0 → 0 (0, n/a)|0 → 0|gc-pause-max-ns: 0 → 0 (0, n/a); max-cpu-ns: 66479.5 → 48875.5 (-17604, -26.48%); mutex-wait-ns: 0 → 0 (0, n/a); over-25ms: 0 → 0 (0, n/a); over-5ms: 0 → 0 (0, n/a); sched-wait-over-1ms: 0 → 0 (0, n/a); sched-wait-over-5ms: 0 → 0 (0, n/a); seconds: 0.233 → 0.233 (0, -0.021%); worst-cpu-ns: 60291.5 → 48875.5 (-11416, -18.935%); worst-ns: 74438 → 55562.5 (-18875.5, -25.357%)|—|none → none|阈值内/可能波动|
|BenchmarkEditorViewFrameJitter/busy|6 → 6|19534 → 19379 (-155, -0.793%)|16 → 16 (0, 0%)|0 → 0 (0, n/a)|0 → 0|gc-pause-max-ns: 0 → 0 (0, n/a); max-cpu-ns: 65875 → 56250.5 (-9624.5, -14.61%); mutex-wait-ns: 0 → 0 (0, n/a); over-25ms: 0 → 0 (0, n/a); over-5ms: 0 → 0 (0, n/a); sched-wait-over-1ms: 0 → 0 (0, n/a); sched-wait-over-5ms: 0 → 0 (0, n/a); seconds: 0.233 → 0.233 (+0, 0.064%); worst-cpu-ns: 53354.5 → 56250.5 (+2896, 5.428%); worst-ns: 96729 → 76750 (-19979, -20.655%)|—|none → none|阈值内/可能波动|
|BenchmarkEditorViewMinimapEdit/type/100KiB|6 → 6|506310.5 → 498752 (-7558.5, -1.493%)|3454 → 3436 (-18, -0.521%)|6 → 6 (0, 0%)|6 → 6|minimap-px/op: 320000 → 320000 (0, 0%); minimap-rows/op: 373.5 → 373.5 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewMinimapEdit/type/10MiB|6 → 6|501638.5 → 498183 (-3455.5, -0.689%)|4107 → 4098.5 (-8.5, -0.207%)|10 → 10 (0, 0%)|10 → 10|minimap-px/op: 320000 → 320000 (0, 0%); minimap-rows/op: 377.5 → 377.5 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewMinimapEdit/enter/100KiB|6 → 6|507185 → 502091 (-5094, -1.004%)|3455 → 3445 (-10, -0.289%)|6 → 6 (0, 0%)|6 → 6|minimap-px/op: 320000 → 320000 (0, 0%); minimap-rows/op: 372.5 → 372.5 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewMinimapEdit/enter/10MiB|6 → 6|507612 → 502982.5 (-4629.5, -0.912%)|4119 → 4111 (-8, -0.194%)|10 → 10 (0, 0%)|10 → 10|minimap-px/op: 320000 → 320000 (0, 0%); minimap-rows/op: 377.5 → 377.5 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewMinimapEdit/caret/100KiB|6 → 6|24470.5 → 24339 (-131.5, -0.537%)|32 → 32 (0, 0%)|0 → 0 (0, n/a)|0 → 0|minimap-px/op: 0 → 0 (0, n/a); minimap-rows/op: 0 → 0 (0, n/a)|ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewMinimapEdit/caret/10MiB|6 → 6|22578 → 22792.5 (+214.5, 0.95%)|32 → 32 (0, 0%)|0 → 0 (0, n/a)|0 → 0|minimap-px/op: 0 → 0 (0, n/a); minimap-rows/op: 0 → 0 (0, n/a)|ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewPacedFrames/open-wrap/100KiB|6 → 6|242753020.5 → 243625146.5 (+872126, 0.359%)|1168072 → 1168064 (-8, -0.001%)|3028 → 3028 (0, 0%)|3034 → 3035|dropped: 0 → 0 (0, n/a); frames: 30 → 30 (0, 0%); late-max-ns: 1172733 → 2267732.5 (+1094999.5, 93.372%); paint-max-ns: 665458 → 1116062.5 (+450604.5, 67.713%); wake-max-ns: 994191 → 2016464 (+1022273, 102.825%)|—|none → none|分配峰值增加；需复核|
|BenchmarkEditorViewPacedFrames/open-wrap/10MiB|6 → 6|242764061.5 → 243568812.5 (+804751, 0.331%)|3462560 → 3459768 (-2792, -0.081%)|3709 → 3690.5 (-18.5, -0.499%)|3716 → 3716|dropped: 0 → 0 (0, n/a); frames: 30 → 30 (0, 0%); late-max-ns: 1218690 → 2195442.5 (+976752.5, 80.148%); paint-max-ns: 406771 → 382104.5 (-24666.5, -6.064%); wake-max-ns: 1013437.5 → 2012379.5 (+998942, 98.57%)|—|none → none|阈值内/可能波动|
|BenchmarkEditorViewPacedFrames/scroll/100KiB|6 → 6|993054521 → 993889895.5 (+835374.5, 0.084%)|3537112 → 3527712 (-9400, -0.266%)|10016.5 → 10015.5 (-1, -0.01%)|10022 → 10016|dropped: 0 → 0 (0, n/a); frames: 120 → 120 (0, 0%); late-max-ns: 1671400.5 → 2439845 (+768444.5, 45.976%); paint-max-ns: 735021 → 711000 (-24021, -3.268%); wake-max-ns: 1050500 → 2024797 (+974297, 92.746%)|—|none → none|阈值内/可能波动|
|BenchmarkEditorViewPacedFrames/scroll/10MiB|6 → 6|992726229 → 993457666.5 (+731437.5, 0.074%)|2588888 → 2585820 (-3068, -0.119%)|1223.5 → 1215.5 (-8, -0.654%)|1229 → 1219|dropped: 0 → 0 (0, n/a); frames: 120 → 120 (0, 0%); late-max-ns: 1458178 → 2422606.5 (+964428.5, 66.139%); paint-max-ns: 555896 → 558187.5 (+2291.5, 0.412%); wake-max-ns: 1032874 → 2037425 (+1004551, 97.258%)|—|none → none|阈值内/可能波动|
|BenchmarkEditorViewPaint/plain/100KiB|6 → 6|18297 → 18278 (-19, -0.104%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/plain/10MiB|6 → 6|15951 → 15922 (-29, -0.182%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/large-fold/100KiB|6 → 6|31744 → 31386 (-358, -1.128%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/large-fold/10MiB|6 → 6|33809 → 33422.5 (-386.5, -1.143%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/go/100KiB|6 → 6|24151.5 → 24045 (-106.5, -0.441%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/go/10MiB|6 → 6|19416 → 19374 (-42, -0.216%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/indent-guides/100KiB|6 → 6|29748 → 29614.5 (-133.5, -0.449%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/indent-guides/10MiB|6 → 6|26279 → 26079 (-200, -0.761%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/java/100KiB|6 → 6|26128.5 → 26008 (-120.5, -0.461%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/java/10MiB|6 → 6|19580 → 19429.5 (-150.5, -0.769%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/wrap/100KiB|6 → 6|24046.5 → 24001.5 (-45, -0.187%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/wrap/10MiB|6 → 6|19833 → 19810 (-23, -0.116%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/minimap/100KiB|6 → 6|24363.5 → 24361.5 (-2, -0.008%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/minimap/10MiB|6 → 6|19730 → 19670.5 (-59.5, -0.302%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/longline/100KiB|6 → 6|6910 → 6866 (-44, -0.637%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/longline/10MiB|6 → 6|6912.5 → 6882.5 (-30, -0.434%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/longline-wrap/100KiB|6 → 6|48889.5 → 48487 (-402.5, -0.823%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/longline-wrap/10MiB|6 → 6|55766 → 55280 (-486, -0.871%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/cjk/100KiB|6 → 6|30786.5 → 30658 (-128.5, -0.417%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/cjk/10MiB|6 → 6|25849.5 → 25656 (-193.5, -0.749%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/mixed/100KiB|6 → 6|32378.5 → 32373 (-5.5, -0.017%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/mixed/10MiB|6 → 6|34398.5 → 34194 (-204.5, -0.595%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/selection/100KiB|6 → 6|24512.5 → 24469 (-43.5, -0.177%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/selection/10MiB|6 → 6|19786.5 → 19624.5 (-162, -0.819%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/markers/100KiB|6 → 6|33503.5 → 33362.5 (-141, -0.421%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/markers/10MiB|6 → 6|27633.5 → 27479 (-154.5, -0.559%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/colors/100KiB|6 → 6|25744.5 → 25665 (-79.5, -0.309%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/colors/10MiB|6 → 6|20470 → 20420 (-50, -0.244%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/gutter/100KiB|6 → 6|27556.5 → 27571 (+14.5, 0.053%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/gutter/10MiB|6 → 6|22618.5 → 22504 (-114.5, -0.506%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/go/100KiB|6 → 6|61950.5 → 61463.5 (-487, -0.786%)|2928.5 → 2925.5 (-3, -0.102%)|6 → 6 (0, 0%)|6 → 6||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/go/10MiB|6 → 6|50292.5 → 49799.5 (-493, -0.98%)|3334.5 → 3327.5 (-7, -0.21%)|10 → 10 (0, 0%)|10 → 10||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/longline/100KiB|6 → 6|11123 → 11289.5 (+166.5, 1.497%)|1911.5 → 1908 (-3.5, -0.183%)|6 → 6 (0, 0%)|6 → 6||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/longline/10MiB|6 → 6|12435 → 12485.5 (+50.5, 0.406%)|2362.5 → 2364.5 (+2, 0.085%)|10 → 10 (0, 0%)|10 → 10||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/longline-wrap/100KiB|6 → 6|67914 → 67090.5 (-823.5, -1.213%)|2370.5 → 2367.5 (-3, -0.127%)|8 → 8 (0, 0%)|8 → 8||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/longline-wrap/10MiB|6 → 6|80329 → 79621.5 (-707.5, -0.881%)|3000.5 → 3003 (+2.5, 0.083%)|13 → 13 (0, 0%)|13 → 13||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/minimap/100KiB|6 → 6|503139.5 → 494363.5 (-8776, -1.744%)|3358 → 3344.5 (-13.5, -0.402%)|6 → 6 (0, 0%)|6 → 6||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/minimap/10MiB|6 → 6|492065 → 488493 (-3572, -0.726%)|3998 → 3995 (-3, -0.075%)|10 → 10 (0, 0%)|10 → 10||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/longline-wrap-minimap/100KiB|6 → 6|694296 → 692064.5 (-2231.5, -0.321%)|3907 → 3904 (-3, -0.077%)|20 → 20 (0, 0%)|20 → 20||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/longline-wrap-minimap/10MiB|6 → 6|716490.5 → 715381 (-1109.5, -0.155%)|4831 → 4829 (-2, -0.041%)|31 → 31 (0, 0%)|31 → 31||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/colors/100KiB|6 → 6|65211.5 → 64743 (-468.5, -0.718%)|2924.5 → 2927.5 (+3, 0.103%)|6 → 6 (0, 0%)|6 → 6||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/colors/10MiB|6 → 6|54802 → 54721 (-81, -0.148%)|3373.5 → 3368.5 (-5, -0.148%)|10 → 10 (0, 0%)|10 → 10||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/wrap/100KiB|6 → 6|48018 → 47723 (-295, -0.614%)|2906 → 2904 (-2, -0.069%)|7 → 7 (0, 0%)|7 → 7||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/wrap/10MiB|6 → 6|49501 → 48966 (-535, -1.081%)|3328.5 → 3347.5 (+19, 0.571%)|10 → 10 (0, 0%)|10 → 10||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewEnter/go/100KiB|6 → 6|51607.5 → 51014.5 (-593, -1.149%)|2889 → 2886.5 (-2.5, -0.087%)|6 → 6 (0, 0%)|6 → 6||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewEnter/go/10MiB|6 → 6|46301.5 → 45660.5 (-641, -1.384%)|3326 → 3321.5 (-4.5, -0.135%)|10 → 10 (0, 0%)|10 → 10||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewUndoRedo/go/100KiB|6 → 6|62294.5 → 61366.5 (-928, -1.49%)|20.5 → 20 (-0.5, -2.439%)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewUndoRedo/go/10MiB|6 → 6|49034.5 → 48617.5 (-417, -0.85%)|16 → 16 (0, 0%)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewCaretMove/go/100KiB|6 → 6|25896 → 25884.5 (-11.5, -0.044%)|32 → 32 (0, 0%)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewCaretMove/go/10MiB|6 → 6|22867 → 23089.5 (+222.5, 0.973%)|32 → 32 (0, 0%)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPageMove/go/100KiB|6 → 6|26415 → 26000 (-415, -1.571%)|32 → 32 (0, 0%)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPageMove/go/10MiB|6 → 6|25386.5 → 25140 (-246.5, -0.971%)|32 → 32 (0, 0%)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewScroll/go/100KiB|6 → 6|24837.5 → 24800 (-37.5, -0.151%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewScroll/go/10MiB|6 → 6|20250 → 20130 (-120, -0.593%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewScroll/large-fold/100KiB|6 → 6|32243 → 32250 (+7, 0.022%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewScroll/large-fold/10MiB|6 → 6|34751.5 → 34535.5 (-216, -0.622%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaste/go/100KiB|6 → 6|1673042.5 → 1637160.5 (-35882, -2.145%)|1145177 → 1145162.5 (-14.5, -0.001%)|666 → 666 (0, 0%)|666 → 666||ns≤16000000 (CPU 不符，未判); scale≤2|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPaste/go/10MiB|6 → 6|1720757.5 → 1695124.5 (-25633, -1.49%)|1151330 → 1151324 (-6, -0.001%)|727 → 727 (0, 0%)|727 → 727||ns≤16000000 (CPU 不符，未判); scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewOpen/go/100KiB|6 → 6|149239 → 148004.5 (-1234.5, -0.827%)|123624 → 123624.5 (+0.5, 0%)|515 → 515 (0, 0%)|515 → 515||ns≤2000000 (CPU 不符，未判); scale≤4|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewOpen/go/10MiB|6 → 6|151082 → 148855.5 (-2226.5, -1.474%)|123494 → 123498 (+4, 0.003%)|514 → 514 (0, 0%)|514 → 514||ns≤2000000 (CPU 不符，未判); scale≤4|within → within|阈值内/可能波动|
|BenchmarkEditorViewOpen/java/100KiB|6 → 6|152800 → 151707 (-1093, -0.715%)|123601.5 → 123604.5 (+3, 0.002%)|515 → 515 (0, 0%)|515 → 515||ns≤2000000 (CPU 不符，未判); scale≤4|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewOpen/java/10MiB|6 → 6|154008 → 151796.5 (-2211.5, -1.436%)|123476 → 123473.5 (-2.5, -0.002%)|514 → 514 (0, 0%)|514 → 514||ns≤2000000 (CPU 不符，未判); scale≤4|within → within|阈值内/可能波动|
|BenchmarkEditorViewOpen/json/100KiB|6 → 6|126447 → 124152 (-2295, -1.815%)|122488 → 122489 (+1, 0.001%)|515 → 515 (0, 0%)|515 → 515||ns≤2000000 (CPU 不符，未判); scale≤4|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewOpen/json/10MiB|6 → 6|128444 → 126468.5 (-1975.5, -1.538%)|122360 → 122360 (0, 0%)|514 → 514 (0, 0%)|514 → 514||ns≤2000000 (CPU 不符，未判); scale≤4|within → within|阈值内/可能波动|
|BenchmarkEditorViewOpen/markdown/100KiB|6 → 6|160204.5 → 159716 (-488.5, -0.305%)|128171.5 → 128177 (+5.5, 0.004%)|521 → 521 (0, 0%)|521 → 521||ns≤2000000 (CPU 不符，未判); scale≤4|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewOpen/markdown/10MiB|6 → 6|161718.5 → 159660.5 (-2058, -1.273%)|128046 → 128042.5 (-3.5, -0.003%)|520 → 520 (0, 0%)|520 → 520||ns≤2000000 (CPU 不符，未判); scale≤4|within → within|阈值内/可能波动|
|BenchmarkEditorViewOpen/log/100KiB|6 → 6|183580.5 → 182503 (-1077.5, -0.587%)|123152.5 → 123155 (+2.5, 0.002%)|512 → 512 (0, 0%)|512 → 512||ns≤2000000 (CPU 不符，未判); scale≤4|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewOpen/log/10MiB|6 → 6|188065.5 → 183438.5 (-4627, -2.46%)|123157.5 → 123151 (-6.5, -0.005%)|512 → 512 (0, 0%)|512 → 512||ns≤2000000 (CPU 不符，未判); scale≤4|within → within|阈值内/可能波动|
|BenchmarkEditorViewOpen/mixed/100KiB|6 → 6|164523.5 → 163666 (-857.5, -0.521%)|125420 → 125419.5 (-0.5, 0%)|517 → 517 (0, 0%)|517 → 517||ns≤2000000 (CPU 不符，未判); scale≤4|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewOpen/mixed/10MiB|6 → 6|166297 → 165169.5 (-1127.5, -0.678%)|125424.5 → 125420.5 (-4, -0.003%)|517 → 517 (0, 0%)|517 → 517||ns≤2000000 (CPU 不符，未判); scale≤4|within → within|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/go/100KiB|6 → 6|209316.5 → 207377 (-1939.5, -0.927%)|114233 → 114233 (0, 0%)|69 → 69 (0, 0%)|69 → 69|MB/s: 489.345 → 493.915 (+4.57, 0.934%)|ns≤1512000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/go/10MiB|6 → 6|9022904.5 → 8962815.5 (-60089, -0.666%)|11503972 → 11503999.5 (+27.5, 0%)|5907 → 5907 (0, 0%)|5907 → 5907|MB/s: 1162.13 → 1169.92 (+7.79, 0.67%)|ns≤53428800 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/java/100KiB|6 → 6|193189 → 189872.5 (-3316.5, -1.717%)|114233 → 114233 (0, 0%)|69 → 69 (0, 0%)|69 → 69|MB/s: 530.155 → 539.415 (+9.26, 1.747%)|ns≤1512000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/java/10MiB|6 → 6|8507193 → 8316768.5 (-190424.5, -2.238%)|11495445 → 11495445 (0, 0%)|5904 → 5904 (0, 0%)|5904 → 5904|MB/s: 1232.6 → 1260.8 (+28.2, 2.288%)|ns≤53428800 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/json/100KiB|6 → 6|226121.5 → 225151 (-970.5, -0.429%)|114233 → 114233 (0, 0%)|69 → 69 (0, 0%)|69 → 69|MB/s: 453.035 → 454.985 (+1.95, 0.43%)|ns≤1512000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/json/10MiB|6 → 6|23652296 → 23613660 (-38636, -0.163%)|11307899 → 11307899 (0, 0%)|5836 → 5836 (0, 0%)|5836 → 5836|MB/s: 443.34 → 444.06 (+0.72, 0.162%)|ns≤53428800 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/markdown/100KiB|6 → 6|143354.5 → 140569.5 (-2785, -1.943%)|114361 → 114361 (0, 0%)|70 → 70 (0, 0%)|70 → 70|MB/s: 715.03 → 729.205 (+14.175, 1.982%)|ns≤1512000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/markdown/10MiB|6 → 6|6063928.5 → 5971718 (-92210.5, -1.521%)|11434452 → 11434452 (0, 0%)|5993 → 5993 (0, 0%)|5993 → 5993|MB/s: 1729.21 → 1755.915 (+26.705, 1.544%)|ns≤53428800 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/log/100KiB|6 → 6|73248.5 → 70592 (-2656.5, -3.627%)|114361 → 114361 (0, 0%)|70 → 70 (0, 0%)|70 → 70|MB/s: 1398.78 → 1451.43 (+52.65, 3.764%)|ns≤1512000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/log/10MiB|6 → 6|4020443.5 → 3852830.5 (-167613, -4.169%)|11380100.5 → 11380101.5 (+1, 0%)|6007 → 6007 (0, 0%)|6007 → 6007|MB/s: 2608.135 → 2721.595 (+113.46, 4.35%)|ns≤53428800 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/mixed/100KiB|6 → 6|122659.5 → 116935 (-5724.5, -4.667%)|114361 → 114361 (0, 0%)|70 → 70 (0, 0%)|70 → 70|MB/s: 835.24 → 876.12 (+40.88, 4.894%)|ns≤1512000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/mixed/10MiB|6 → 6|6090551 → 5967533 (-123018, -2.02%)|11402403 → 11402404 (+1, 0%)|6005 → 6005 (0, 0%)|6005 → 6005|MB/s: 1721.66 → 1757.15 (+35.49, 2.061%)|ns≤53428800 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewRewrap/go/100KiB|6 → 6|103867.5 → 102784 (-1083.5, -1.043%)|255 → 256 (+1, 0.392%)|15 → 15 (0, 0%)|15 → 15||ns≤1153600 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewRewrap/go/10MiB|6 → 6|30279 → 29953 (-326, -1.077%)|151.5 → 152 (+0.5, 0.33%)|9 → 9 (0, 0%)|9 → 9||ns≤16728640 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewMemory/go/100KiB|6 → 6|2712835.5 → 2664105.5 (-48730, -1.796%)|243664 → 243664 (0, 0%)|623 → 623 (0, 0%)|623 → 623|retained-B: 77872 → 77872 (0, 0%); retained/text-byte: 0.76 → 0.76 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/go/10MiB|6 → 6|12363122 → 11980129 (-382993, -3.098%)|11633275 → 11633275 (0, 0%)|6460 → 6460 (0, 0%)|6460 → 6460|retained-B: 923136 → 923136 (0, 0%); retained/text-byte: 0.088 → 0.088 (0, 0%)|retained-B≤17825792|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/json/100KiB|6 → 6|2633085 → 2623436.5 (-9648.5, -0.366%)|242576 → 242576 (0, 0%)|623 → 623 (0, 0%)|623 → 623|retained-B: 77792 → 77792 (0, 0%); retained/text-byte: 0.759 → 0.759 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/json/10MiB|6 → 6|26488198 → 26294609.5 (-193588.5, -0.731%)|11436112 → 11436112 (0, 0%)|6389 → 6389 (0, 0%)|6389 → 6389|retained-B: 727088 → 727088 (0, 0%); retained/text-byte: 0.069 → 0.069 (0, 0%)|retained-B≤17825792|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/markdown/100KiB|6 → 6|2618838.5 → 2617058.5 (-1780, -0.068%)|248336 → 248336 (0, 0%)|630 → 630 (0, 0%)|630 → 630|retained-B: 80256 → 80256 (0, 0%); retained/text-byte: 0.783 → 0.783 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/markdown/10MiB|6 → 6|9274599 → 8984338 (-290261, -3.13%)|11568302 → 11568302 (0, 0%)|6552 → 6552 (0, 0%)|6552 → 6552|retained-B: 855872 → 855872 (0, 0%); retained/text-byte: 0.082 → 0.082 (0, 0%)|retained-B≤17825792|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/mixed/100KiB|6 → 6|2601721 → 2594332 (-7389, -0.284%)|245552 → 245552 (0, 0%)|626 → 626 (0, 0%)|626 → 626|retained-B: 78624 → 78624 (0, 0%); retained/text-byte: 0.767 → 0.767 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/mixed/10MiB|6 → 6|9274534 → 9015892.5 (-258641.5, -2.789%)|11533596 → 11533594.5 (-1.5, 0%)|6561 → 6561 (0, 0%)|6561 → 6561|retained-B: 822320 → 822320 (0, 0%); retained/text-byte: 0.078 → 0.078 (0, 0%)|retained-B≤17825792|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-typing-minimap-off/100KiB|6 → 6|14026313.5 → 13772276.5 (-254037, -1.811%)|931024 → 931024 (0, 0%)|2792 → 2792 (0, 0%)|2792 → 2792|edit-delta-B/doc: 188792 → 188792 (0, 0%); retained-B: 364434 → 364434 (0, 0%); retained/text-byte: 3.558 → 3.558 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-typing-minimap-on/100KiB|6 → 6|123952157 → 122300094 (-1652063, -1.333%)|3669184 → 3669184 (0, 0%)|2810 → 2810 (0, 0%)|2810 → 2810|edit-delta-B/doc: 1479032 → 1479032 (0, 0%); retained-B: 1666408 → 1666408 (0, 0%); retained/text-byte: 16.27 → 16.27 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-replace-minimap-off/100KiB|6 → 6|5258045.5 → 5275580 (+17534.5, 0.333%)|2894944 → 2894944 (0, 0%)|1230 → 1230 (0, 0%)|1230 → 1230|edit-delta-B/doc: 920856 → 920856 (0, 0%); retained-B: 997227 → 997226 (-1, 0%); retained/text-byte: 9.736 → 9.736 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-replace-minimap-on/100KiB|6 → 6|9289537 → 9241480 (-48057, -0.517%)|5703376 → 5703376 (0, 0%)|1263 → 1263 (0, 0%)|1263 → 1263|edit-delta-B/doc: 2235688 → 2235688 (0, 0%); retained-B: 2369445 → 2369445 (0, 0%); retained/text-byte: 23.13 → 23.13 (0, 0%)|retained-B≤2250752|over; retained-B 2.26 MiB > 2.15 MiB (+5%) → over; retained-B 2.26 MiB > 2.15 MiB (+5%)|已有超预算|
|BenchmarkEditorViewMemory/history-branch-minimap-off/100KiB|6 → 6|4645150 → 4640362.5 (-4787.5, -0.103%)|1582959.5 → 1582959.5 (0, 0%)|953 → 953 (0, 0%)|953 → 953|edit-delta-B/doc: 353564 → 353564 (0, 0%); retained-B: 533815.5 → 533815.5 (0, 0%); retained/text-byte: 5.212 → 5.212 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-branch-minimap-on/100KiB|6 → 6|7863468.5 → 7845563 (-17905.5, -0.228%)|4373798 → 4373798 (0, 0%)|984 → 984 (0, 0%)|984 → 984|edit-delta-B/doc: 1662407 → 1662407 (0, 0%); retained-B: 1898606 → 1898606 (0, 0%); retained/text-byte: 18.54 → 18.54 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-undo-redo-minimap-off/100KiB|6 → 6|4724305 → 4711229 (-13076, -0.277%)|1575729 → 1575732 (+3, 0%)|936 → 936 (0, 0%)|936 → 936|edit-delta-B/doc: 463997 → 463998 (+1, 0%); retained-B: 540364 → 540366 (+2, 0%); retained/text-byte: 5.276 → 5.276 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-undo-redo-minimap-on/100KiB|6 → 6|8381577.5 → 8290040.5 (-91537, -1.092%)|4380161 → 4380152 (-9, 0%)|969 → 969 (0, 0%)|969 → 969|edit-delta-B/doc: 1777589 → 1777584 (-5, 0%); retained-B: 1911342 → 1911335 (-7, 0%); retained/text-byte: 18.66 → 18.66 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-close-multiple-minimap-off/100KiB|6 → 6|6927026.5 → 6880031.5 (-46995, -0.678%)|2722520 → 2722520 (0, 0%)|2286 → 2286 (0, 0%)|2286 → 2286|after-close-B: 46.55 → 45.865 (-0.685, -1.472%); edit-delta-B/doc: 232869 → 232869 (0, 0%); retained-B: 381946 → 381946 (0, 0%); retained/text-byte: 3.729 → 3.729 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-close-multiple-minimap-on/100KiB|6 → 6|11352267 → 11286927.5 (-65339.5, -0.576%)|11012648 → 11012648 (0, 0%)|2349 → 2349 (0, 0%)|2349 → 2349|after-close-B: 76.8 → 76.8 (0, 0%); edit-delta-B/doc: 1533349 → 1533349 (0, 0%); retained-B: 2597226 → 2597226 (0, 0%); retained/text-byte: 25.36 → 25.36 (0, 0%)|retained-B≤2250752|over; retained-B 2.48 MiB > 2.15 MiB (+15%) → over; retained-B 2.48 MiB > 2.15 MiB (+15%)|已有超预算|
|BenchmarkEditorViewMemory/history-typing-minimap-off/10MiB|6 → 6|26094396 → 25576739.5 (-517656.5, -1.984%)|12451614 → 12451613 (-1, 0%)|9714 → 9714 (0, 0%)|9714 → 9714|edit-delta-B/doc: 220136 → 220136 (0, 0%); retained-B: 10326236 → 10326236 (0, 0%); retained/text-byte: 0.985 → 0.985 (0, 0%)|retained-B≤17825792|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-typing-minimap-on/10MiB|6 → 6|134066636 → 132201802.5 (-1864833.5, -1.391%)|15189772 → 15189776 (+4, 0%)|9732 → 9732 (0, 0%)|9732 → 9732|edit-delta-B/doc: 1511240 → 1511240 (0, 0%); retained-B: 7739144 → 7739144 (0, 0%); retained/text-byte: 0.738 → 0.738 (0, 0%)|retained-B≤17825792|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-replace-minimap-off/10MiB|6 → 6|173224458 → 167324823 (-5899635, -3.406%)|270094140 → 270094140 (0, 0%)|53683 → 53683 (0, 0%)|53683 → 53683|edit-delta-B/doc: 44646560 → 44646560 (0, 0%); retained-B: 45568544 → 45568544 (0, 0%); retained/text-byte: 4.346 → 4.346 (0, 0%)|retained-B≤17825792|over; retained-B 43.5 MiB > 17 MiB (+156%) → over; retained-B 43.5 MiB > 17 MiB (+156%)|已有超预算|
|BenchmarkEditorViewMemory/history-replace-minimap-on/10MiB|6 → 6|178692802 → 173662354 (-5030448, -2.815%)|272902564 → 272902560 (-4, 0%)|53716 → 53716 (0, 0%)|53716 → 53716|edit-delta-B/doc: 45961392 → 45961392 (0, 0%); retained-B: 46940736 → 46940736 (0, 0%); retained/text-byte: 4.477 → 4.477 (0, 0%)|retained-B≤17825792|over; retained-B 44.8 MiB > 17 MiB (+163%) → over; retained-B 44.8 MiB > 17 MiB (+163%)|已有超预算|
|BenchmarkEditorViewMemory/history-branch-minimap-off/10MiB|6 → 6|94451167 → 91595368 (-2855799, -3.024%)|140887506.5 → 140887509 (+2.5, 0%)|30112 → 30112 (0, 0%)|30112 → 30112|edit-delta-B/doc: 33491728 → 33491728 (0, 0%); retained-B: 41409467 → 41409467 (0, 0%); retained/text-byte: 3.949 → 3.949 (0, 0%)|retained-B≤17825792|over; retained-B 39.5 MiB > 17 MiB (+132%) → over; retained-B 39.5 MiB > 17 MiB (+132%)|已有超预算|
|BenchmarkEditorViewMemory/history-branch-minimap-on/10MiB|6 → 6|97972770.5 → 95126736 (-2846034.5, -2.905%)|143678093 → 143678090 (-3, 0%)|30143 → 30143 (0, 0%)|30143 → 30143|edit-delta-B/doc: 34800443 → 34800443 (0, 0%); retained-B: 42775541 → 42775541 (0, 0%); retained/text-byte: 4.079 → 4.079 (0, 0%)|retained-B≤17825792|over; retained-B 40.8 MiB > 17 MiB (+140%) → over; retained-B 40.8 MiB > 17 MiB (+140%)|已有超预算|
|BenchmarkEditorViewMemory/history-undo-redo-minimap-off/10MiB|6 → 6|96381118 → 92911785 (-3469333, -3.6%)|140875285 → 140875285 (0, 0%)|30087 → 30087 (0, 0%)|30088 → 30087|edit-delta-B/doc: 44644736 → 44644736 (0, 0%); retained-B: 45566336 → 45566336 (0, 0%); retained/text-byte: 4.346 → 4.346 (0, 0%)|retained-B≤17825792|over; retained-B 43.5 MiB > 17 MiB (+156%) → over; retained-B 43.5 MiB > 17 MiB (+156%)|已有超预算|
|BenchmarkEditorViewMemory/history-undo-redo-minimap-on/10MiB|6 → 6|100903208.5 → 97088409.5 (-3814799, -3.781%)|143680628 → 143679434 (-1194, -0.001%)|30120 → 30120 (0, 0%)|30120 → 30120|edit-delta-B/doc: 45958784 → 45958187 (-597, -0.001%); retained-B: 46938128 → 46937147 (-981, -0.002%); retained/text-byte: 4.476 → 4.476 (0, 0%)|retained-B≤17825792|over; retained-B 44.8 MiB > 17 MiB (+163%) → over; retained-B 44.8 MiB > 17 MiB (+163%)|已有超预算|
|BenchmarkEditorViewMemory/history-close-multiple-minimap-off/10MiB|6 → 6|156162479 → 151374208 (-4788271, -3.066%)|228761184 → 228761176 (-8, 0%)|54786 → 54786 (0, 0%)|54805 → 54786|after-close-B: 1152 → 1152 (0, 0%); edit-delta-B/doc: 22323525 → 22323525 (0, 0%); retained-B: 30242965 → 30242965 (0, 0%); retained/text-byte: 2.884 → 2.884 (0, 0%)|retained-B≤17825792|over; retained-B 28.8 MiB > 17 MiB (+70%) → over; retained-B 28.8 MiB > 17 MiB (+70%)|已有超预算|
|BenchmarkEditorViewMemory/history-close-multiple-minimap-on/10MiB|6 → 6|160710292 → 156158938 (-4551354, -2.832%)|237051312 → 237049916 (-1396, -0.001%)|54849 → 54840 (-9, -0.016%)|54849 → 54849|after-close-B: 1152 → 1152 (0, 0%); edit-delta-B/doc: 23624005 → 23624005 (0, 0%); retained-B: 32458235 → 32458227 (-8, 0%); retained/text-byte: 3.095 → 3.095 (0, 0%)|retained-B≤17825792|over; retained-B 31 MiB > 17 MiB (+82%) → over; retained-B 31 MiB > 17 MiB (+82%)|已有超预算|
|BenchmarkEditorViewReload/go/100KiB|6 → 6|248.25 → 245.3 (-2.95, -1.188%)|229 → 229 (0, 0%)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewReload/go/10MiB|6 → 6|303.6 → 293.05 (-10.55, -3.475%)|229 → 229 (0, 0%)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewWrapSettle/100KiB|6 → 6|469268.5 → 475120.5 (+5852, 1.247%)|203684.5 → 203903.5 (+219, 0.108%)|626 → 627 (+1, 0.16%)|627 → 628|frames: 1 → 1 (0, 0%); gc-pause-max-ns: 171479 → 152375.5 (-19103.5, -11.14%); max-cpu-ns: 667771 → 698478.5 (+30707.5, 4.599%); mutex-wait-ns: 281172 → 279988 (-1184, -0.421%); over-25ms: 0 → 0 (0, n/a); over-5ms: 0 → 0 (0, n/a); sched-wait-over-1ms: 0 → 0 (0, n/a); sched-wait-over-5ms: 0 → 0 (0, n/a); worst-cpu-ns: 667771 → 688562 (+20791, 3.113%); worst-ns: 740146 → 814583 (+74437, 10.057%)|—|none → none|分配峰值增加；需复核|
|BenchmarkEditorViewWrapSettle/10MiB|6 → 6|34410642.5 → 34193340 (-217302.5, -0.631%)|2642933 → 2642933 (0, 0%)|2194 → 2194 (0, 0%)|2195 → 2201|frames: 1136 → 1135 (-1, -0.088%); gc-pause-max-ns: 0 → 0 (0, n/a); max-cpu-ns: 309875.5 → 303041.5 (-6834, -2.205%); mutex-wait-ns: 1500 → 27664 (+26164, 1744.267%); over-25ms: 0 → 0 (0, n/a); over-5ms: 0 → 0 (0, n/a); sched-wait-over-1ms: 0 → 0 (0, n/a); sched-wait-over-5ms: 0 → 0 (0, n/a); worst-cpu-ns: 300667 → 301541.5 (+874.5, 0.291%); worst-ns: 321166.5 → 311792 (-9374.5, -2.919%)|—|none → none|分配峰值增加；需复核|
|BenchmarkEditorViewWorstFrame/open-wrap/100KiB|6 → 6|1205893.5 → 591304 (-614589.5, -50.965%)|201777.5 → 203636 (+1858.5, 0.921%)|625.5 → 627 (+1.5, 0.24%)|627 → 627|p99-ns: 6760624.5 → 492624.5 (-6268000, -92.713%); worst-ns: 9275562 → 783646 (-8491916, -91.551%)|—|none → none|耗时改善|
|BenchmarkEditorViewWorstFrame/open-wrap/10MiB|6 → 6|2662933 → 4887383.5 (+2224450.5, 83.534%)|285205.5 → 289071 (+3865.5, 1.355%)|616 → 617 (+1, 0.162%)|617 → 617|p99-ns: 260875 → 292604.5 (+31729.5, 12.163%); worst-ns: 260875 → 292604.5 (+31729.5, 12.163%)|—|none → none|阈值内/可能波动|
|BenchmarkEditorViewWorstFrame/resize-wrap/100KiB|6 → 6|291023.5 → 284904 (-6119.5, -2.103%)|655 → 655 (0, 0%)|30 → 30 (0, 0%)|30 → 30|p99-ns: 377187.5 → 367312.5 (-9875, -2.618%); worst-ns: 454770.5 → 439146 (-15624.5, -3.436%)|—|none → none|阈值内/可能波动|
|BenchmarkEditorViewWorstFrame/resize-wrap/10MiB|6 → 6|70455 → 69700.5 (-754.5, -1.071%)|623.5 → 624 (+0.5, 0.08%)|29 → 30 (+1, 3.448%)|30 → 30|p99-ns: 92333.5 → 79812 (-12521.5, -13.561%); worst-ns: 416167 → 89854 (-326313, -78.409%)|—|none → none|allocs/op 增长；需复核|
|BenchmarkEditorViewWorstFrame/jump-wrap/100KiB|6 → 6|73871.5 → 66575 (-7296.5, -9.877%)|5408 → 5333.5 (-74.5, -1.378%)|79 → 78.5 (-0.5, -0.633%)|82 → 91|p99-ns: 96667 → 87292 (-9375, -9.698%); worst-ns: 364042 → 133291.5 (-230750.5, -63.386%)|—|none → none|分配峰值增加；需复核|
|BenchmarkEditorViewWorstFrame/jump-wrap/10MiB|6 → 6|122378 → 70857.5 (-51520.5, -42.099%)|8934 → 7496.5 (-1437.5, -16.09%)|65 → 71 (+6, 9.231%)|70 → 72|p99-ns: 273375.5 → 114604.5 (-158771, -58.078%); worst-ns: 692937.5 → 335104.5 (-357833, -51.64%)|—|none → none|allocs/op 增长；分配峰值增加；需复核；耗时改善|
|BenchmarkEditorViewWorstFrame/jump/100KiB|6 → 6|120942.5 → 66050.5 (-54892, -45.387%)|2596 → 2118.5 (-477.5, -18.394%)|15 → 14 (-1, -6.667%)|17 → 15|p99-ns: 453646 → 84229.5 (-369416.5, -81.433%); worst-ns: 1525062.5 → 349479 (-1175583.5, -77.084%)|—|none → none|耗时改善|
|BenchmarkEditorViewWorstFrame/jump/10MiB|6 → 6|79835.5 → 54209 (-25626.5, -32.099%)|2980 → 2818 (-162, -5.436%)|13 → 14 (+1, 7.692%)|14 → 14|p99-ns: 169562.5 → 70500 (-99062.5, -58.422%); worst-ns: 655000 → 82229 (-572771, -87.446%)|—|none → none|耗时改善|
|BenchmarkEditorViewWorstFrame/fold/100KiB|6 → 6|60276.5 → 61226.5 (+950, 1.576%)|4213 → 4215.5 (+2.5, 0.059%)|39.5 → 38.5 (-1, -2.532%)|40 → 40|p99-ns: 83042 → 81333.5 (-1708.5, -2.057%); worst-ns: 160583.5 → 178125.5 (+17542, 10.924%)|—|none → none|阈值内/可能波动|
|BenchmarkEditorViewWorstFrame/fold/10MiB|6 → 6|47242.5 → 47286 (+43.5, 0.092%)|3847.5 → 3847 (-0.5, -0.013%)|30 → 30 (0, 0%)|30 → 33|p99-ns: 75625 → 73583.5 (-2041.5, -2.7%); worst-ns: 153896 → 138000 (-15896, -10.329%)|—|none → none|分配峰值增加；需复核|

### workbench (36)

|场景|样本|ns/op|B/op|allocs/op|最大 allocs/op|专项指标|预算|判定|结论|
|---|---|---|---|---|---|---|---|---|---|
|BenchmarkWorkbenchStartup/welcome|6 → 6|5559934.5 → 5220568 (-339366.5, -6.104%)|2373230.5 → 2373030.5 (-200, -0.008%)|1325.5 → 1325 (-0.5, -0.038%)|1791 → 1575||ns≤50000000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkWorkbenchOpenProject/tree/1000files|6 → 6|20160677 → 16260201.5 (-3900475.5, -19.347%)|4985543 → 4976582 (-8961, -0.18%)|1886.5 → 1921 (+34.5, 1.829%)|2017 → 2256||ns≤10000000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|分配峰值增加；需复核；耗时改善|
|BenchmarkWorkbenchOpenProject/tree/20000files|6 → 6|20265568 → 16709436 (-3556132, -17.548%)|5034242 → 4976736.5 (-57505.5, -1.142%)|1950.5 → 1665 (-285.5, -14.637%)|2374 → 2002||ns≤10000000 (CPU 不符，未判); scale≤1.5|within → within|耗时改善|
|BenchmarkWorkbenchTreeExpand/folder100/1000rows|6 → 6|2463276 → 2417763.5 (-45512.5, -1.848%)|149931 → 149566 (-365, -0.243%)|698 → 698 (0, 0%)|710 → 707||ns≤16600000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|阈值内/可能波动|
|BenchmarkWorkbenchTreeExpand/folder100/20000rows|6 → 6|2561475.5 → 2557799 (-3676.5, -0.144%)|314746.5 → 310696.5 (-4050, -1.287%)|1374 → 1361.5 (-12.5, -0.91%)|1386 → 1377||ns≤16600000 (CPU 不符，未判); scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkWorkbenchTreeSelect/click/1000rows|6 → 6|2920805 → 2934175.5 (+13370.5, 0.458%)|161428 → 158952 (-2476, -1.534%)|800.5 → 776 (-24.5, -3.061%)|818 → 783||ns≤2000000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|阈值内/可能波动|
|BenchmarkWorkbenchTreeSelect/click/20000rows|6 → 6|3725086 → 3154601 (-570485, -15.315%)|429168 → 368352.5 (-60815.5, -14.171%)|1804 → 1604 (-200, -11.086%)|2224 → 1689||ns≤2000000 (CPU 不符，未判); scale≤1.5|within → within|耗时改善|
|BenchmarkWorkbenchTreeScroll/wheel/1000rows|6 → 6|516513.5 → 498753.5 (-17760, -3.438%)|14155 → 14228.5 (+73.5, 0.519%)|93.5 → 91 (-2.5, -2.674%)|94 → 91||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkWorkbenchTreeScroll/wheel/20000rows|6 → 6|524830.5 → 506867.5 (-17963, -3.423%)|45476.5 → 43679 (-1797.5, -3.953%)|220.5 → 211 (-9.5, -4.308%)|235 → 217||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkWorkbenchSearch/warm/1000files|6 → 6|13775956 → 13339981.5 (-435974.5, -3.165%)|35669.5 → 35568.5 (-101, -0.283%)|321 → 315 (-6, -1.869%)|322 → 316||ns≤50000000 (CPU 不符，未判); scale≤4|unjudged → unjudged|阈值内/可能波动|
|BenchmarkWorkbenchSearch/cold/1000files|6 → 6|24332023 → 23808799 (-523224, -2.15%)|36755 → 36757.5 (+2.5, 0.007%)|339.5 → 333 (-6.5, -1.915%)|340 → 334||ns≤1000000000 (CPU 不符，未判); scale≤25|unjudged → unjudged|阈值内/可能波动|
|BenchmarkWorkbenchSearch/warm/20000files|6 → 6|78527361.5 → 73407590.5 (-5119771, -6.52%)|107405 → 107061 (-344, -0.32%)|622.5 → 621 (-1.5, -0.241%)|642 → 636||ns≤50000000 (CPU 不符，未判); scale≤4|over; scale 5.70x vs 1000files > 4x → over; scale 5.50x vs 1000files > 4x|已有超预算|
|BenchmarkWorkbenchSearch/cold/20000files|6 → 6|296863792 → 296698187.5 (-165604.5, -0.056%)|107632 → 108264 (+632, 0.587%)|625.5 → 647 (+21.5, 3.437%)|650 → 651||ns≤1000000000 (CPU 不符，未判); scale≤25|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchOutputAppend/line/0lines|6 → 6|398548.5 → 402816 (+4267.5, 1.071%)|9070.5 → 9129 (+58.5, 0.645%)|110 → 110.5 (+0.5, 0.455%)|111 → 111|MB/s: 0.19 → 0.18 (-0.01, -5.263%)|ns≤1000000 (CPU 不符，未判); B≤65536; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkWorkbenchOutputAppend/line/4000lines|6 → 6|429321 → 427387 (-1934, -0.45%)|10508 → 10516.5 (+8.5, 0.081%)|136 → 136.5 (+0.5, 0.368%)|137 → 138|MB/s: 0.17 → 0.17 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤65536; scale≤1.5|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchOutputAppend/64KiB/0lines|6 → 6|3385486.5 → 3311650.5 (-73836, -2.181%)|1089159.5 → 1089947 (+787.5, 0.072%)|2917 → 2919 (+2, 0.069%)|2919 → 2921|MB/s: 19.37 → 19.805 (+0.435, 2.246%)|ns≤8300000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|分配峰值增加；需复核|
|BenchmarkWorkbenchOutputAppend/64KiB/4000lines|6 → 6|3362240.5 → 3337419 (-24821.5, -0.738%)|1090545 → 1090398 (-147, -0.013%)|2905.5 → 2901 (-4.5, -0.155%)|2916 → 2909|MB/s: 19.505 → 19.655 (+0.15, 0.769%)|ns≤8300000 (CPU 不符，未判); scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkWorkbenchOutputScroll/wheel/4000lines|6 → 6|414115.5 → 405599 (-8516.5, -2.057%)|7477.5 → 7411 (-66.5, -0.889%)|105 → 104 (-1, -0.952%)|105 → 104||ns≤1000000 (CPU 不符，未判); B≤65536|within → within|阈值内/可能波动|
|BenchmarkWorkbenchType/plain/100KiB|6 → 6|1258748 → 1252160 (-6588, -0.523%)|23444.5 → 22751 (-693.5, -2.958%)|157.5 → 155 (-2.5, -1.587%)|163 → 160||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|阈值内/可能波动|
|BenchmarkWorkbenchType/plain/10MiB|6 → 6|1252843 → 1251195 (-1648, -0.132%)|73868 → 71738 (-2130, -2.884%)|145.5 → 143 (-2.5, -1.718%)|149 → 147||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|阈值内/可能波动|
|BenchmarkWorkbenchType/breakpoint/100KiB|6 → 6|1273716 → 1258743 (-14973, -1.176%)|23611 → 24694 (+1083, 4.587%)|163 → 160 (-3, -1.84%)|175 → 168||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|阈值内/可能波动|
|BenchmarkWorkbenchType/breakpoint/10MiB|6 → 6|1254434.5 → 1246207.5 (-8227, -0.656%)|72827 → 72534 (-293, -0.402%)|145.5 → 143 (-2.5, -1.718%)|150 → 149||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|阈值内/可能波动|
|BenchmarkWorkbenchType/breakpointBelow/100KiB|6 → 6|1314514 → 1345410 (+30896, 2.35%)|27146.5 → 25132.5 (-2014, -7.419%)|193.5 → 200 (+6.5, 3.359%)|200 → 206||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchType/breakpointBelow/10MiB|6 → 6|1291132.5 → 1298964 (+7831.5, 0.607%)|78401.5 → 81429 (+3027.5, 3.862%)|173.5 → 176 (+2.5, 1.441%)|178 → 181||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchType/breakpointEnd/100KiB|6 → 6|1287556 → 1293304 (+5748, 0.446%)|26110 → 26454 (+344, 1.318%)|187.5 → 185.5 (-2, -1.067%)|199 → 207||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchType/breakpointEnd/10MiB|6 → 6|1285323.5 → 1302016 (+16692.5, 1.299%)|78121.5 → 80106.5 (+1985, 2.541%)|176 → 174.5 (-1.5, -0.852%)|177 → 177||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|阈值内/可能波动|
|BenchmarkWorkbenchTypeLayers/window/100KiB|6 → 6|101709 → 102071 (+362, 0.356%)|4106.5 → 4107 (+0.5, 0.012%)|30.5 → 30.5 (0, 0%)|31 → 59|dispatch-ns/op: 6499.5 → 6650.5 (+151, 2.323%); hits/frame: 1 → 1 (0, 0%); late-ns/op: 40.83 → 46.52 (+5.69, 13.936%); late-paints/op: 0 → 0 (0, n/a); p95-ns: 109583 → 108666.5 (-916.5, -0.836%); paint-ns/op: 72508.5 → 72549 (+40.5, 0.056%); paints/op: 1 → 1 (0, 0%); publish-ns/op: 22566.5 → 22504 (-62.5, -0.277%); rects/frame: 5 → 5 (0, 0%); texts/frame: 72 → 72 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchTypeLayers/window/10MiB|6 → 6|84263.5 → 84085.5 (-178, -0.211%)|4012 → 4007 (-5, -0.125%)|23.5 → 23.5 (0, 0%)|24 → 24|dispatch-ns/op: 9177 → 9571 (+394, 4.293%); hits/frame: 1 → 1 (0, 0%); late-ns/op: 41.4 → 44.64 (+3.24, 7.826%); late-paints/op: 0 → 0 (0, n/a); p95-ns: 97146 → 97541.5 (+395.5, 0.407%); paint-ns/op: 51847.5 → 51354.5 (-493, -0.951%); paints/op: 1 → 1 (0, 0%); publish-ns/op: 23093 → 22995 (-98, -0.424%); rects/frame: 5 → 5 (0, 0%); texts/frame: 72 → 72 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|阈值内/可能波动|
|BenchmarkWorkbenchTypeLayers/workbench/100KiB|6 → 6|1317853 → 1261656.5 (-56196.5, -4.264%)|18774.5 → 16962 (-1812.5, -9.654%)|168 → 158.5 (-9.5, -5.655%)|174 → 178|dispatch-ns/op: 14350.5 → 12366.5 (-1984, -13.825%); hits/frame: 55 → 55 (0, 0%); late-ns/op: 383280 → 347750.5 (-35529.5, -9.27%); late-paints/op: 0.919 → 0.835 (-0.084, -9.132%); p95-ns: 969583.5 → 974750 (+5166.5, 0.533%); paint-ns/op: 699515.5 → 690693 (-8822.5, -1.261%); paints/op: 1.019 → 1.015 (-0.004, -0.392%); publish-ns/op: 214316 → 211643.5 (-2672.5, -1.247%); rects/frame: 40 → 40 (0, 0%); texts/frame: 80 → 80 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchTypeLayers/workbench/10MiB|6 → 6|1260263.5 → 1233855 (-26408.5, -2.095%)|40131.5 → 64797.5 (+24666, 61.463%)|145 → 143 (-2, -1.379%)|149 → 155|dispatch-ns/op: 15251.5 → 14985.5 (-266, -1.744%); hits/frame: 55 → 55 (0, 0%); late-ns/op: 355678 → 331431 (-24247, -6.817%); late-paints/op: 0.845 → 0.814 (-0.031, -3.633%); p95-ns: 938000 → 916479.5 (-21520.5, -2.294%); paint-ns/op: 680400 → 676193.5 (-4206.5, -0.618%); paints/op: 1.005 → 1.007 (+0.002, 0.249%); publish-ns/op: 208264.5 → 206824.5 (-1440, -0.691%); rects/frame: 40.5 → 40 (-0.5, -1.235%); texts/frame: 80 → 80 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchTypeLayers/console/100KiB|6 → 6|1314991 → 1272065.5 (-42925.5, -3.264%)|21424.5 → 20718.5 (-706, -3.295%)|274 → 263.5 (-10.5, -3.832%)|279 → 293|dispatch-ns/op: 12410 → 12092 (-318, -2.562%); hits/frame: 68 → 68 (0, 0%); late-ns/op: 467128.5 → 419294 (-47834.5, -10.24%); late-paints/op: 0.883 → 0.809 (-0.074, -8.347%); p95-ns: 874041.5 → 890478.5 (+16437, 1.881%); paint-ns/op: 584851 → 582913 (-1938, -0.331%); paints/op: 1.005 → 1.005 (0, 0%); publish-ns/op: 248757.5 → 249763.5 (+1006, 0.404%); rects/frame: 38 → 38 (0, 0%); texts/frame: 72 → 72 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchTypeLayers/console/10MiB|6 → 6|1269747.5 → 1251678 (-18069.5, -1.423%)|18861.5 → 18701.5 (-160, -0.848%)|249 → 247.5 (-1.5, -0.602%)|252 → 258|dispatch-ns/op: 13426.5 → 12860 (-566.5, -4.219%); hits/frame: 68 → 68 (0, 0%); late-ns/op: 443879.5 → 436674 (-7205.5, -1.623%); late-paints/op: 0.864 → 0.859 (-0.005, -0.59%); p95-ns: 858562 → 833500.5 (-25061.5, -2.919%); paint-ns/op: 561761 → 557055.5 (-4705.5, -0.838%); paints/op: 1.005 → 1.005 (0, 0%); publish-ns/op: 247064.5 → 246821 (-243.5, -0.099%); rects/frame: 38 → 38 (0, 0%); texts/frame: 72 → 72 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchTypeLayers/output/100KiB|6 → 6|1329066 → 1322275.5 (-6790.5, -0.511%)|25316.5 → 25632.5 (+316, 1.248%)|305.5 → 303.5 (-2, -0.655%)|312 → 317|dispatch-ns/op: 11491 → 11375.5 (-115.5, -1.005%); hits/frame: 68 → 68 (0, 0%); late-ns/op: 446394 → 442167.5 (-4226.5, -0.947%); late-paints/op: 0.86 → 0.854 (-0.006, -0.756%); p95-ns: 871146 → 855583.5 (-15562.5, -1.786%); paint-ns/op: 579576.5 → 576842 (-2734.5, -0.472%); paints/op: 1.006 → 1.008 (+0.002, 0.249%); publish-ns/op: 247834.5 → 247295 (-539.5, -0.218%); rects/frame: 38.5 → 38 (-0.5, -1.299%); texts/frame: 72 → 72 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchTypeLayers/output/10MiB|6 → 6|1287758 → 1289323 (+1565, 0.122%)|22584 → 22615.5 (+31.5, 0.139%)|278.5 → 280.5 (+2, 0.718%)|296 → 301|dispatch-ns/op: 13225.5 → 12316.5 (-909, -6.873%); hits/frame: 68 → 68 (0, 0%); late-ns/op: 435653 → 439339.5 (+3686.5, 0.846%); late-paints/op: 0.849 → 0.858 (+0.008, 0.989%); p95-ns: 850021 → 833396 (-16625, -1.956%); paint-ns/op: 559787.5 → 556024 (-3763.5, -0.672%); paints/op: 1.002 → 1.005 (+0.002, 0.249%); publish-ns/op: 246015.5 → 245792.5 (-223, -0.091%); rects/frame: 39 → 38 (-1, -2.564%); texts/frame: 72 → 72 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchAgentStream/delta/10turns|6 → 6|681760.5 → 672037 (-9723.5, -1.426%)|43832 → 43759 (-73, -0.167%)|230.5 → 231 (+0.5, 0.217%)|231 → 231||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkWorkbenchAgentStream/delta/400turns|6 → 6|789288 → 780202.5 (-9085.5, -1.151%)|105643 → 105695 (+52, 0.049%)|463 → 463 (0, 0%)|463 → 463||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤1.5|within → within|阈值内/可能波动|

### special (28)

|场景|样本|ns/op|B/op|allocs/op|最大 allocs/op|专项指标|预算|判定|结论|
|---|---|---|---|---|---|---|---|---|---|
|BenchmarkOpenProjectWithSyntheticBuildBackend|6 → 6|21042979 → 19487864.5 (-1555114.5, -7.39%)|5705664.5 → 5522534 (-183130.5, -3.21%)|3978.5 → 3782.5 (-196, -4.926%)|12168 → 5135||—|none → none|阈值内/可能波动|
|BenchmarkProjectTreeFirstExpand500|6 → 6|10007325.5 → 8972391.5 (-1034934, -10.342%)|16328349.5 → 15822613 (-505736.5, -3.097%)|3907.5 → 4001 (+93.5, 2.393%)|3958 → 4027||—|none → none|allocs/op 增长；分配峰值增加；需复核|
|BenchmarkProjectTreeResize1000|6 → 6|632937.5 → 628249 (-4688.5, -0.741%)|10306.5 → 10345 (+38.5, 0.374%)|86 → 86 (0, 0%)|86 → 87||—|none → none|分配峰值增加；需复核|
|BenchmarkGitPanels/CommitPaint/1000changes|6 → 6|471725.5 → 470140.5 (-1585, -0.336%)|7056 → 7056 (0, 0%)|131 → 131 (0, 0%)|131 → 131||—|none → none|阈值内/可能波动|
|BenchmarkGitPanels/CommitScroll/1000changes|6 → 6|561734.5 → 558748 (-2986.5, -0.532%)|11167 → 11172 (+5, 0.045%)|138.5 → 139 (+0.5, 0.361%)|139 → 139||—|none → none|阈值内/可能波动|
|BenchmarkGitPanels/DiffPaint/5000lines|6 → 6|758871.5 → 751420 (-7451.5, -0.982%)|7616 → 7616 (0, 0%)|155 → 155 (0, 0%)|155 → 155||—|none → none|阈值内/可能波动|
|BenchmarkGitPanels/DiffScroll/5000lines|6 → 6|821363.5 → 817235 (-4128.5, -0.503%)|8112 → 8112 (0, 0%)|157 → 157 (0, 0%)|157 → 157||—|none → none|阈值内/可能波动|
|BenchmarkVcsChangeLists/Paint/1000changes|6 → 6|468196 → 466726 (-1470, -0.314%)|4432 → 4432 (0, 0%)|79 → 79 (0, 0%)|79 → 79||—|none → none|阈值内/可能波动|
|BenchmarkVcsChangeLists/Scroll/1000changes|6 → 6|553767.5 → 554680 (+912.5, 0.165%)|11687.5 → 11687.5 (0, 0%)|91 → 91 (0, 0%)|91 → 91||—|none → none|阈值内/可能波动|
|BenchmarkGitLogAppend100/Projection/1000|6 → 6|9328266.5 → 9177515.5 (-150751, -1.616%)|2456134.5 → 2499532 (+43397.5, 1.767%)|12061 → 12062 (+1, 0.008%)|12062 → 12064||—|none → none|分配峰值增加；需复核|
|BenchmarkGitLogAppend100/Page/1000|6 → 6|9617747.5 → 9492852.5 (-124895, -1.299%)|2853466 → 2821576 (-31890, -1.118%)|12253 → 12250 (-3, -0.024%)|12255 → 12255|publish-ns/op: 5242 → 4554.5 (-687.5, -13.115%)|—|none → none|阈值内/可能波动|
|BenchmarkGitLogAppend100/Projection/5000|6 → 6|44380666.5 → 43604258.5 (-776408, -1.749%)|12733764.5 → 13124857 (+391092.5, 3.071%)|55718 → 55722 (+4, 0.007%)|55725 → 55725||—|none → none|阈值内/可能波动|
|BenchmarkGitLogAppend100/Page/5000|6 → 6|45100233.5 → 43669504 (-1430729.5, -3.172%)|14345030 → 13697508.5 (-647521.5, -4.514%)|55811.5 → 55806.5 (-5, -0.009%)|55818 → 55821|publish-ns/op: 9466.5 → 6454.5 (-3012, -31.817%)|—|none → none|分配峰值增加；需复核|
|BenchmarkGitLogAppend100/Projection/10000|6 → 6|89593395.5 → 86448222 (-3145173.5, -3.51%)|29058730 → 29058797 (+67, 0%)|110345 → 110346 (+1, 0.001%)|110348 → 110360||—|none → none|分配峰值增加；需复核|
|BenchmarkGitLogAppend100/Page/10000|6 → 6|90488333.5 → 86653694.5 (-3834639, -4.238%)|32584877 → 32584874 (-3, 0%)|110477.5 → 110477.5 (0, 0%)|110491 → 110484|publish-ns/op: 10486 → 8417 (-2069, -19.731%)|—|none → none|阈值内/可能波动|
|BenchmarkGitLogSteady/Rows10k/query=|6 → 6|42.085 → 41.835 (-0.25, -0.594%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkGitLogSteady/Rows10k/query=topic09|6 → 6|42.55 → 42.33 (-0.22, -0.517%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkGitLogSteady/Selection10k|6 → 6|383.45 → 384.9 (+1.45, 0.378%)|272 → 272 (0, 0%)|2 → 2 (0, 0%)|2 → 2||—|none → none|阈值内/可能波动|
|BenchmarkGitLogSteady/Paint10kRefs50kCommits|6 → 6|589005 → 584476 (-4529, -0.769%)|6152.5 → 6172 (+19.5, 0.317%)|86 → 86 (0, 0%)|86 → 87||—|none → none|分配峰值增加；需复核|
|BenchmarkLargeDocumentWindow/wheel/10MiB|6 → 6|551771.5 → 541778.5 (-9993, -1.811%)|3052 → 3056 (+4, 0.131%)|58 → 58 (0, 0%)|104 → 104|p99-ns: 585645.5 → 569708.5 (-15937, -2.721%); worst-ns: 783062 → 936250 (+153188, 19.563%)|—|none → none|阈值内/可能波动|
|BenchmarkLargeDocumentWindow/fling/10MiB|6 → 6|1720825.5 → 1703016 (-17809.5, -1.035%)|11345 → 11352 (+7, 0.062%)|171 → 171 (0, 0%)|171 → 171|p99-ns: 1896333 → 1902250 (+5917, 0.312%); worst-ns: 1940604 → 2250750 (+310146, 15.982%)|—|none → none|阈值内/可能波动|
|BenchmarkMarkdownEditing/selection/5actions|6 → 6|1242787 → 1236538 (-6249, -0.503%)|67485 → 67515 (+30, 0.044%)|258 → 258 (0, 0%)|260 → 259||—|none → none|阈值内/可能波动|
|BenchmarkMarkdownEditing/slashInput/6headings|6 → 6|1214368.5 → 1212486.5 (-1882, -0.155%)|19811.5 → 19820.5 (+9, 0.045%)|276 → 276 (0, 0%)|277 → 277||—|none → none|阈值内/可能波动|
|BenchmarkMarkdownEditing/slashPaint/13items|6 → 6|439976 → 439885.5 (-90.5, -0.021%)|2942 → 2942.5 (+0.5, 0.017%)|73 → 73 (0, 0%)|73 → 73||—|none → none|阈值内/可能波动|
|BenchmarkPluginProcessView/Paint/1000rows|6 → 6|311501 → 309973.5 (-1527.5, -0.49%)|2112 → 2112 (0, 0%)|43 → 43 (0, 0%)|43 → 43||—|none → none|阈值内/可能波动|
|BenchmarkChromeEditorScroll/default|6 → 6|878898 → 833598 (-45300, -5.154%)|11874 → 15831 (+3957, 33.325%)|104 → 100 (-4, -3.846%)|113 → 113||—|none → none|阈值内/可能波动|
|BenchmarkChromeEditorScroll/rebound|6 → 6|849472.5 → 809326 (-40146.5, -4.726%)|21676 → 17669.5 (-4006.5, -18.484%)|101 → 94.5 (-6.5, -6.436%)|136 → 113||—|none → none|阈值内/可能波动|
|BenchmarkChromeTooltips|6 → 6|66.03 → 70.01 (+3.98, 6.028%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|

### encoding (9)

|场景|样本|ns/op|B/op|allocs/op|最大 allocs/op|专项指标|预算|判定|结论|
|---|---|---|---|---|---|---|---|---|---|
|BenchmarkLargeDocumentEncoding/read/gbk/64MiB|6 → 6|637826375 → 643303895.5 (+5477520.5, 0.859%)|386889376 → 386886416 (-2960, -0.001%)|40131 → 40134 (+3, 0.007%)|41265 → 40210|MB/s: 97.37 → 96.54 (-0.83, -0.852%)|—|none → none|阈值内/可能波动|
|BenchmarkLargeDocumentEncoding/firstFrame/gbk/64MiB|6 → 6|660617937 → 661982083.5 (+1364146.5, 0.206%)|401445816 → 402676028 (+1230212, 0.306%)|46935 → 48242 (+1307, 2.785%)|48380 → 48514|MB/s: 94.01 → 93.815 (-0.195, -0.207%)|—|none → none|allocs/op 增长；分配峰值增加；需复核|
|BenchmarkLargeDocumentEncoding/write/gbk/64MiB|6 → 6|2778147562.5 → 2762163687.5 (-15983875, -0.575%)|352928832 → 351739208 (-1189624, -0.337%)|1447 → 1448 (+1, 0.069%)|1468 → 1463|MB/s: 22.355 → 22.485 (+0.13, 0.582%)|—|none → none|阈值内/可能波动|
|BenchmarkLargeDocumentEncoding/read/utf-16le/64MiB|6 → 6|784834604 → 781812104 (-3022500, -0.385%)|527339936 → 528035864 (+695928, 0.132%)|41304.5 → 41290.5 (-14, -0.034%)|41329 → 41320|MB/s: 145.505 → 146.07 (+0.565, 0.388%)|—|none → none|阈值内/可能波动|
|BenchmarkLargeDocumentEncoding/firstFrame/utf-16le/64MiB|6 → 6|810501354 → 813660500 (+3159146, 0.39%)|542342880 → 542646208 (+303328, 0.056%)|49437.5 → 49459 (+21.5, 0.043%)|50084 → 49678|MB/s: 140.9 → 140.35 (-0.55, -0.39%)|—|none → none|阈值内/可能波动|
|BenchmarkLargeDocumentEncoding/write/utf-16le/64MiB|6 → 6|908446542 → 907735187.5 (-711354.5, -0.078%)|471571320 → 471579200 (+7880, 0.002%)|1447 → 1453.5 (+6.5, 0.449%)|1456 → 1462|MB/s: 125.705 → 125.805 (+0.1, 0.08%)|—|none → none|分配峰值增加；需复核|
|BenchmarkLargeDocumentEncoding/read/utf-8-bom/64MiB|6 → 6|120018375 → 122825354.5 (+2806979.5, 2.339%)|85072216 → 84369728 (-702488, -0.826%)|38772 → 38764.5 (-7.5, -0.019%)|38776 → 38773|MB/s: 559.16 → 546.38 (-12.78, -2.286%)|—|none → none|阈值内/可能波动|
|BenchmarkLargeDocumentEncoding/firstFrame/utf-8-bom/64MiB|6 → 6|146115270.5 → 152595271 (+6480000.5, 4.435%)|94967668 → 94954280 (-13388, -0.014%)|45470 → 45353.5 (-116.5, -0.256%)|45733 → 45639|MB/s: 459.285 → 439.85 (-19.435, -4.232%)|—|none → none|阈值内/可能波动|
|BenchmarkLargeDocumentEncoding/write/utf-8-bom/64MiB|6 → 6|57172937.5 → 56208708 (-964229.5, -1.687%)|9089984 → 9092976 (+2992, 0.033%)|110 → 118 (+8, 7.273%)|118 → 118|MB/s: 1173.795 → 1193.92 (+20.125, 1.715%)|—|none → none|阈值内/可能波动|

### modules (61)

|场景|样本|ns/op|B/op|allocs/op|最大 allocs/op|专项指标|预算|判定|结论|
|---|---|---|---|---|---|---|---|---|---|
|BenchmarkDocBlockPaint|6 → 6|19621 → 19469 (-152, -0.775%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkDocBlockScroll|6 → 6|19700 → 19518.5 (-181.5, -0.921%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkTableScroll|6 → 6|373546 → 373577.5 (+31.5, 0.008%)|9369.5 → 9366 (-3.5, -0.037%)|231 → 231 (0, 0%)|231 → 231||—|none → none|阈值内/可能波动|
|BenchmarkTableKeyDown|6 → 6|728762.5 → 725057 (-3705.5, -0.508%)|21474.5 → 21473 (-1.5, -0.007%)|605 → 605 (0, 0%)|605 → 605||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/GitStatus/2000files|6 → 6|20935907 → 18534166.5 (-2401740.5, -11.472%)|106600 → 106010.5 (-589.5, -0.553%)|190.5 → 185.5 (-5, -2.625%)|208 → 203||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/GitDiff/2000lines|6 → 6|24707308 → 20057944.5 (-4649363.5, -18.818%)|2027688.5 → 2027112 (-576.5, -0.028%)|12789 → 12782.5 (-6.5, -0.051%)|12838 → 12839||—|none → none|分配峰值增加；需复核；耗时改善|
|BenchmarkCoreCommand/GitHistoryPage/100|6 → 6|16971386.5 → 16113633.5 (-857753, -5.054%)|118040 → 118740 (+700, 0.593%)|466.5 → 481 (+14.5, 3.108%)|477 → 495||—|none → none|allocs/op 增长；分配峰值增加；需复核|
|BenchmarkCoreCommand/GitCommitFiles|6 → 6|15431397.5 → 12831219.5 (-2600178, -16.85%)|1921 → 1478.5 (-442.5, -23.035%)|20 → 19 (-1, -5%)|23 → 23||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/GitReferences/100|6 → 6|65894948 → 60700119.5 (-5194828.5, -7.884%)|69272 → 70123 (+851, 1.228%)|242 → 245 (+3, 1.24%)|284 → 271||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/GitBlame/2000lines|6 → 6|76791951.5 → 82666132 (+5874180.5, 7.649%)|798649 → 796633 (-2016, -0.252%)|46 → 41 (-5, -10.87%)|71 → 63||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/GitGraph/5000|6 → 6|40190196.5 → 39122246.5 (-1067950, -2.657%)|11629989 → 12605953 (+975964, 8.392%)|49600.5 → 49608.5 (+8, 0.016%)|49660 → 49664||—|none → none|分配峰值增加；需复核|
|BenchmarkCoreCommand/ListDirectories/2000files|6 → 6|22256400.5 → 22181560.5 (-74840, -0.336%)|877226 → 877067 (-159, -0.018%)|4233 → 4232 (-1, -0.024%)|4248 → 4248||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/ReadFile/2000lines|6 → 6|376925 → 367976 (-8949, -2.374%)|95630.5 → 95648.5 (+18, 0.019%)|22 → 22 (0, 0%)|22 → 22||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/ProjectTreeRows/20000|6 → 6|15937728 → 15555005 (-382723, -2.401%)|6317760.5 → 6348785 (+31024.5, 0.491%)|126 → 122 (-4, -3.175%)|134 → 125||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/MarkdownEditPlan|6 → 6|14588.5 → 17667 (+3078.5, 21.102%)|1657.5 → 1657 (-0.5, -0.03%)|20 → 20 (0, 0%)|20 → 20||—|none → none|明显变慢；需复核|
|BenchmarkCoreCommand/MarkdownOutline/500|6 → 6|4397663.5 → 4416475.5 (+18812, 0.428%)|601407 → 600824.5 (-582.5, -0.097%)|531 → 531 (0, 0%)|535 → 535||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/ClassifyNavigationTarget|6 → 6|12736 → 12116.5 (-619.5, -4.864%)|1657 → 1656.5 (-0.5, -0.03%)|18 → 18 (0, 0%)|18 → 18||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/HoverDoc|6 → 6|435630 → 433222.5 (-2407.5, -0.553%)|93280 → 93307.5 (+27.5, 0.029%)|283 → 284 (+1, 0.353%)|284 → 284||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/MergeCompletions/4000|6 → 6|616533 → 553392.5 (-63140.5, -10.241%)|218716.5 → 222211.5 (+3495, 1.598%)|36 → 36.5 (+0.5, 1.389%)|37 → 37||—|none → none|阈值内/可能波动|
|BenchmarkCoreToggleLineComment/100KiB|6 → 6|495673 → 494402 (-1271, -0.256%)|243798 → 245074 (+1276, 0.523%)|15 → 15 (0, 0%)|15 → 16|MB/s: 206.61 → 207.14 (+0.53, 0.257%)|—|none → none|分配峰值增加；需复核|
|BenchmarkCoreToggleLineComment/1MiB|6 → 6|5219670 → 5496041.5 (+276371.5, 5.295%)|2762711.5 → 2593964.5 (-168747, -6.108%)|21 → 19.5 (-1.5, -7.143%)|22 → 21|MB/s: 200.9 → 190.795 (-10.105, -5.03%)|—|none → none|阈值内/可能波动|
|BenchmarkCoreToggleLineComment/8MiB|6 → 6|48109396 → 47789950 (-319446, -0.664%)|22100406 → 24463518 (+2363112, 10.693%)|23 → 26 (+3, 13.043%)|34 → 31|MB/s: 174.365 → 175.555 (+1.19, 0.682%)|—|none → none|阈值内/可能波动|
|BenchmarkOutputEncodingBridge/ascii/4096/text|6 → 6|5766022.5 → 5637625 (-128397.5, -2.227%)|1924098.5 → 1924048.5 (-50, -0.003%)|1523 → 1523.5 (+0.5, 0.033%)|1528 → 1527|MB/s: 45.47 → 46.51 (+1.04, 2.287%)|—|none → none|阈值内/可能波动|
|BenchmarkOutputEncodingBridge/ascii/4096/bytes|6 → 6|6767268.5 → 6596503 (-170765.5, -2.523%)|2634642 → 2635247 (+605, 0.023%)|1660.5 → 1664 (+3.5, 0.211%)|1663 → 1669|MB/s: 38.745 → 39.745 (+1, 2.581%)|—|none → none|分配峰值增加；需复核|
|BenchmarkOutputEncodingBridge/ascii/32768/text|6 → 6|5018333 → 5192191.5 (+173858.5, 3.464%)|1991525 → 1990173.5 (-1351.5, -0.068%)|243 → 241 (-2, -0.823%)|253 → 243|MB/s: 52.25 → 50.51 (-1.74, -3.33%)|—|none → none|阈值内/可能波动|
|BenchmarkOutputEncodingBridge/ascii/32768/bytes|6 → 6|5931902 → 6025391 (+93489, 1.576%)|2657124 → 2663929.5 (+6805.5, 0.256%)|266.5 → 268 (+1.5, 0.563%)|268 → 272|MB/s: 44.205 → 43.52 (-0.685, -1.55%)|—|none → none|分配峰值增加；需复核|
|BenchmarkOutputEncodingBridge/utf8/4096/text|6 → 6|6410734 → 6330522.5 (-80211.5, -1.251%)|1930685.5 → 1931097 (+411.5, 0.021%)|1514 → 1515.5 (+1.5, 0.099%)|1516 → 1516|MB/s: 40.9 → 41.415 (+0.515, 1.259%)|—|none → none|阈值内/可能波动|
|BenchmarkOutputEncodingBridge/utf8/4096/bytes|6 → 6|7276444.5 → 7121361.5 (-155083, -2.131%)|2646855 → 2646808 (-47, -0.002%)|1648.5 → 1648.5 (0, 0%)|1651 → 1650|MB/s: 36.035 → 36.82 (+0.785, 2.178%)|—|none → none|阈值内/可能波动|
|BenchmarkOutputEncodingBridge/utf8/32768/text|6 → 6|5740195 → 5460930 (-279265, -4.865%)|1991881.5 → 1985513.5 (-6368, -0.32%)|244.5 → 242.5 (-2, -0.818%)|258 → 244|MB/s: 45.68 → 48.015 (+2.335, 5.112%)|—|none → none|阈值内/可能波动|
|BenchmarkOutputEncodingBridge/utf8/32768/bytes|6 → 6|6509161.5 → 6539362.5 (+30201, 0.464%)|2657853.5 → 2655870 (-1983.5, -0.075%)|269 → 267 (-2, -0.743%)|271 → 269|MB/s: 40.28 → 40.1 (-0.18, -0.447%)|—|none → none|阈值内/可能波动|
|BenchmarkOutputEncodingBridge/mixed-1pct-gbk/4096/bytes|6 → 6|7177037 → 8798924.5 (+1621887.5, 22.598%)|2651502 → 2651835.5 (+333.5, 0.013%)|1647.5 → 1651 (+3.5, 0.212%)|1650 → 1661|MB/s: 36.53 → 30.175 (-6.355, -17.397%)|—|none → none|明显变慢；分配峰值增加；需复核|
|BenchmarkOutputEncodingBridge/mixed-1pct-gbk/32768/bytes|6 → 6|6477814.5 → 6597369.5 (+119555, 1.846%)|2659507.5 → 2656614.5 (-2893, -0.109%)|266.5 → 266 (-0.5, -0.188%)|267 → 267|MB/s: 40.47 → 39.74 (-0.73, -1.804%)|—|none → none|阈值内/可能波动|
|BenchmarkOutputEncodingBridge/gbk/4096/bytes|6 → 6|7780177.5 → 9535301.5 (+1755124, 22.559%)|2693751.5 → 2693455 (-296.5, -0.011%)|1656 → 1657.5 (+1.5, 0.091%)|1657 → 1659|MB/s: 33.7 → 27.565 (-6.135, -18.205%)|—|none → none|明显变慢；分配峰值增加；需复核|
|BenchmarkOutputEncodingBridge/gbk/32768/bytes|6 → 6|7087625 → 14586281.5 (+7498656.5, 105.799%)|2658616.5 → 2655431.5 (-3185, -0.12%)|265 → 261.5 (-3.5, -1.321%)|267 → 265|MB/s: 37 → 17.98 (-19.02, -51.405%)|—|none → none|明显变慢；需复核|
|BenchmarkRankNamesMarketplace1000|6 → 6|4384852 → 5283173.5 (+898321.5, 20.487%)|369611.5 → 367910.5 (-1701, -0.46%)|30.5 → 30 (-0.5, -1.639%)|31 → 32||—|none → none|明显变慢；分配峰值增加；需复核|
|BenchmarkEverywhereSearchIndex/warm|6 → 6|12536797 → 13070828.5 (+534031.5, 4.26%)|40969 → 41152.5 (+183.5, 0.448%)|136.5 → 138 (+1.5, 1.099%)|138 → 139||—|none → none|分配峰值增加；需复核|
|BenchmarkEverywhereSearchIndex/rebuild|6 → 6|36187388.5 → 33634482 (-2552906.5, -7.055%)|42223.5 → 42087.5 (-136, -0.322%)|153 → 152 (-1, -0.654%)|157 → 157||—|none → none|阈值内/可能波动|
|BenchmarkWorkspaceSearchIndex/warm|6 → 6|8234119.5 → 9054705 (+820585.5, 9.966%)|141060 → 141069 (+9, 0.006%)|346 → 346 (0, 0%)|350 → 350||—|none → none|阈值内/可能波动|
|BenchmarkWorkspaceSearchIndex/rebuild|6 → 6|70475291.5 → 70359285 (-116006.5, -0.165%)|143055.5 → 144330 (+1274.5, 0.891%)|374 → 391 (+17, 4.545%)|396 → 396||—|none → none|阈值内/可能波动|
|BenchmarkTokenizeJava|6 → 6|1248650 → 1245655 (-2995, -0.24%)|14219.5 → 14243.5 (+24, 0.169%)|167.5 → 166.5 (-1, -0.597%)|171 → 171|ns/line: 12872.5 → 12842 (-30.5, -0.237%)|—|none → none|阈值内/可能波动|
|BenchmarkHighlighterLine|6 → 6|31.19 → 33.49 (+2.3, 7.374%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkHighlighterTypeLetter|6 → 6|431119.5 → 436902 (+5782.5, 1.341%)|5206.5 → 5210.5 (+4, 0.077%)|58 → 58 (0, 0%)|58 → 58||—|none → none|阈值内/可能波动|
|BenchmarkHighlighterKeystroke|6 → 6|2070 → 2053 (-17, -0.821%)|1824 → 1824 (0, 0%)|6 → 6 (0, 0%)|6 → 6||—|none → none|阈值内/可能波动|
|BenchmarkSettingsInstalledIconReopen|6 → 6|1077811.5 → 1076805 (-1006.5, -0.093%)|2922713 → 2922741.5 (+28.5, 0.001%)|128 → 128 (0, 0%)|128 → 128|icon-reads/op: 0 → 0 (0, n/a)|—|none → none|阈值内/可能波动|
|BenchmarkSettingsPagePaint/general|6 → 6|155990.5 → 154691 (-1299.5, -0.833%)|1011.5 → 1011 (-0.5, -0.049%)|6 → 6 (0, 0%)|6 → 6||—|none → none|阈值内/可能波动|
|BenchmarkSettingsPagePaint/editor|6 → 6|210803.5 → 208919.5 (-1884, -0.894%)|1686 → 1680 (-6, -0.356%)|7 → 7 (0, 0%)|7 → 7||—|none → none|阈值内/可能波动|
|BenchmarkSettingsPagePaint/fonts|6 → 6|278369.5 → 277797 (-572.5, -0.206%)|11210.5 → 11189 (-21.5, -0.192%)|144 → 144 (0, 0%)|144 → 144||—|none → none|阈值内/可能波动|
|BenchmarkSettingsPagePaint/keymap|6 → 6|384383.5 → 378489.5 (-5894, -1.533%)|24264 → 24264 (0, 0%)|232 → 232 (0, 0%)|232 → 232||—|none → none|阈值内/可能波动|
|BenchmarkSettingsPagePaint/plugins|6 → 6|362852.5 → 359571 (-3281.5, -0.904%)|48057 → 48056 (-1, -0.002%)|68 → 68 (0, 0%)|68 → 68||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeView/Open/inside/2000rows|6 → 6|3679049.5 → 3755119 (+76069.5, 2.068%)|305170 → 305139.5 (-30.5, -0.01%)|863 → 862 (-1, -0.116%)|863 → 863||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeView/Paint/inside/2000rows|6 → 6|151145.5 → 82202.5 (-68943, -45.614%)|20502 → 20469 (-33, -0.161%)|455 → 455 (0, 0%)|455 → 455||—|none → none|耗时改善|
|BenchmarkPluginNativeView/Scroll/inside/2000rows|6 → 6|368621 → 320430.5 (-48190.5, -13.073%)|46681.5 → 43579 (-3102.5, -6.646%)|1068.5 → 998 (-70.5, -6.598%)|1074 → 1028||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeView/Key/inside/2000rows|6 → 6|200727 → 202564 (+1837, 0.915%)|260715 → 260718 (+3, 0.001%)|484 → 484 (0, 0%)|485 → 485||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeView/Open/process/2000rows|6 → 6|14327397.5 → 14787566 (+460168.5, 3.212%)|568353.5 → 568326.5 (-27, -0.005%)|1505 → 1505 (0, 0%)|1515 → 1512||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeView/Paint/process/2000rows|6 → 6|170117 → 167343 (-2774, -1.631%)|22543.5 → 22543 (-0.5, -0.002%)|460 → 460 (0, 0%)|460 → 460||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeView/Scroll/process/2000rows|6 → 6|417042.5 → 415468.5 (-1574, -0.377%)|64446 → 64520.5 (+74.5, 0.116%)|1086 → 1086 (0, 0%)|1086 → 1086||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeView/Key/process/2000rows|6 → 6|521947 → 525492.5 (+3545.5, 0.679%)|295548 → 295549 (+1, 0%)|935 → 935 (0, 0%)|935 → 935||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeControls/Tree/inside|6 → 6|105911.5 → 106035.5 (+124, 0.117%)|71571.5 → 71572 (+0.5, 0.001%)|169 → 169 (0, 0%)|169 → 169||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeControls/Tree/process|6 → 6|165624 → 167468.5 (+1844.5, 1.114%)|74104 → 74110 (+6, 0.008%)|183 → 183 (0, 0%)|183 → 183||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeControls/Table/inside|6 → 6|127157.5 → 125852 (-1305.5, -1.027%)|93009.5 → 93011 (+1.5, 0.002%)|360 → 360 (0, 0%)|360 → 360||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeControls/Table/process|6 → 6|193711 → 193414 (-297, -0.153%)|94717.5 → 94727.5 (+10, 0.011%)|341 → 341 (0, 0%)|341 → 341||—|none → none|阈值内/可能波动|

### agentManager (5)

|场景|样本|ns/op|B/op|allocs/op|最大 allocs/op|专项指标|预算|判定|结论|
|---|---|---|---|---|---|---|---|---|---|
|BenchmarkAIWindowPagePaint/sessions|6 → 6|1093158 → 1087015.5 (-6142.5, -0.562%)|523096 → 523096 (0, 0%)|6142 → 6142 (0, 0%)|6142 → 6142||—|none → none|阈值内/可能波动|
|BenchmarkAIWindowPagePaint/library|6 → 6|318065 → 317929 (-136, -0.043%)|5112 → 5112 (0, 0%)|48 → 48 (0, 0%)|48 → 48||—|none → none|阈值内/可能波动|
|BenchmarkAIWindowPagePaint/usage|6 → 6|648371.5 → 650208.5 (+1837, 0.283%)|21016 → 21016 (0, 0%)|393 → 393 (0, 0%)|393 → 393||—|none → none|阈值内/可能波动|
|BenchmarkAIWindowPagePaint/agents|6 → 6|321998 → 320838.5 (-1159.5, -0.36%)|27336 → 27336 (0, 0%)|121 → 121 (0, 0%)|121 → 121||—|none → none|阈值内/可能波动|
|BenchmarkAIWindowPagePaint/providers|6 → 6|264828 → 263495.5 (-1332.5, -0.503%)|6500 → 6500 (0, 0%)|78 → 78 (0, 0%)|78 → 78||—|none → none|阈值内/可能波动|

### terminal (30)

|场景|样本|ns/op|B/op|allocs/op|最大 allocs/op|专项指标|预算|判定|结论|
|---|---|---|---|---|---|---|---|---|---|
|BenchmarkWritePlainText|6 → 6|279594.5 → 281878.5 (+2284, 0.817%)|1459 → 1467.5 (+8.5, 0.583%)|11 → 11 (0, 0%)|12 → 13|cpu-MB/s: 364.65 → 361.6 (-3.05, -0.836%); cpu-ns/op: 279727.5 → 282077.5 (+2350, 0.84%)|—|none → none|分配峰值增加；需复核|
|BenchmarkWriteColoredText|6 → 6|925944.5 → 951118 (+25173.5, 2.719%)|4513.5 → 4612 (+98.5, 2.182%)|38.5 → 39 (+0.5, 1.299%)|39 → 40|cpu-MB/s: 129.55 → 126.05 (-3.5, -2.702%); cpu-ns/op: 926185.5 → 951930 (+25744.5, 2.78%)|—|none → none|分配峰值增加；需复核|
|BenchmarkWriteCJKText|6 → 6|1339913.5 → 1355650 (+15736.5, 1.174%)|7421.5 → 7526 (+104.5, 1.408%)|55.5 → 56 (+0.5, 0.901%)|56 → 58|cpu-MB/s: 146.95 → 145.15 (-1.8, -1.225%); cpu-ns/op: 1341043.5 → 1356818 (+15774.5, 1.176%)|—|none → none|分配峰值增加；需复核|
|BenchmarkWriteScrollback|6 → 6|1746874.5 → 1757226.5 (+10352, 0.593%)|5528.5 → 5610 (+81.5, 1.474%)|117 → 119 (+2, 1.709%)|119 → 123|cpu-MB/s: 73.77 → 73.31 (-0.46, -0.624%); cpu-ns/op: 1747266.5 → 1758405 (+11138.5, 0.637%)|—|none → none|分配峰值增加；需复核|
|BenchmarkWriteScrollbackWide|6 → 6|6627283.5 → 6682025.5 (+54742, 0.826%)|40110 → 41364 (+1254, 3.126%)|303 → 312 (+9, 2.97%)|312 → 312|cpu-MB/s: 364.45 → 361.55 (-2.9, -0.796%); cpu-ns/op: 6640409 → 6693677.5 (+53268.5, 0.802%)|—|none → none|阈值内/可能波动|
|BenchmarkWriteFullScreenRedraw|6 → 6|15319.5 → 15742.5 (+423, 2.761%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0|cpu-MB/s: 163.95 → 159.6 (-4.35, -2.653%); cpu-ns/op: 15332 → 15754.5 (+422.5, 2.756%)|—|none → none|阈值内/可能波动|
|BenchmarkWriteFullScreenRedrawStamped|6 → 6|15373 → 15788 (+415, 2.7%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0|cpu-MB/s: 163.4 → 159.1 (-4.3, -2.632%); cpu-ns/op: 15385 → 15803 (+418, 2.717%)|—|none → none|阈值内/可能波动|
|BenchmarkRow|6 → 6|860.1 → 858.8 (-1.3, -0.151%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkOSC52ClipboardWrite|6 → 6|166.2 → 166.85 (+0.65, 0.391%)|16 → 16 (0, 0%)|1 → 1 (0, 0%)|1 → 1||—|none → none|阈值内/可能波动|
|BenchmarkLogicalLineNumbersLargeScrollback/live|6 → 6|104.7 → 85.845 (-18.855, -18.009%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkLogicalLineNumbersLargeScrollback/scrolled|6 → 6|84.88 → 84.535 (-0.345, -0.406%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkDecodeImage/png/1024|6 → 6|14280926.5 → 15487668 (+1206741.5, 8.45%)|8450401.5 → 8450400 (-1.5, 0%)|23 → 23 (0, 0%)|23 → 23|MB/s: 1.51 → 1.4 (-0.11, -7.285%)|—|none → none|阈值内/可能波动|
|BenchmarkDecodeImage/png/2048|6 → 6|60532401 → 43108233.5 (-17424167.5, -28.785%)|33622880 → 33622880 (0, 0%)|23 → 23 (0, 0%)|23 → 23|MB/s: 1.365 → 2.085 (+0.72, 52.747%)|—|none → none|阈值内/可能波动|
|BenchmarkDecodeImage/jpeg/1024|6 → 6|20564302 → 20477456 (-86846, -0.422%)|5803040 → 5803040 (0, 0%)|12 → 12 (0, 0%)|12 → 12|MB/s: 16.69 → 16.76 (+0.07, 0.419%)|—|none → none|阈值内/可能波动|
|BenchmarkDecodeImage/jpeg/2048|6 → 6|82713910 → 82626048.5 (-87861.5, -0.106%)|23104560 → 23104560 (0, 0%)|13 → 13 (0, 0%)|13 → 13|MB/s: 16.575 → 16.59 (+0.015, 0.09%)|—|none → none|阈值内/可能波动|
|BenchmarkImagesUnused|6 → 6|3.157 → 3.157 (+0, 0.016%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkEncodeKittyKey|6 → 6|80.35 → 81.145 (+0.795, 0.989%)|32 → 32 (0, 0%)|3 → 3 (0, 0%)|3 → 3||—|none → none|阈值内/可能波动|
|BenchmarkLinksAtScrollback|6 → 6|98.105 → 101.945 (+3.84, 3.914%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkLinksScrollback|6 → 6|2712045.5 → 2696260.5 (-15785, -0.582%)|4480339 → 4480343 (+4, 0%)|5000 → 5000 (0, 0%)|5000 → 5000||—|none → none|阈值内/可能波动|
|BenchmarkLinksScrollbackOneMatch|6 → 6|2663075.5 → 2701299 (+38223.5, 1.435%)|4480395 → 4480410 (+15, 0%)|5001 → 5001 (0, 0%)|5001 → 5001||—|none → none|阈值内/可能波动|
|BenchmarkLinksResultLimit|6 → 6|8713.5 → 8700 (-13.5, -0.155%)|1024 → 1024 (0, 0%)|16 → 16 (0, 0%)|16 → 16||—|none → none|阈值内/可能波动|
|BenchmarkLinksOSC8Scrollback|6 → 6|1225 → 1236 (+11, 0.898%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkAppendMouse|6 → 6|26.61 → 27.71 (+1.1, 4.134%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkFillHistory|6 → 6|3477296.5 → 3484172.5 (+6876, 0.198%)|2660608 → 2660608 (0, 0%)|20166 → 20166 (0, 0%)|20166 → 20166||—|none → none|阈值内/可能波动|
|BenchmarkResizeHistory|6 → 6|3505797.5 → 3559804 (+54006.5, 1.54%)|2674412 → 2670848 (-3564, -0.133%)|15452 → 15382 (-70, -0.453%)|15452 → 15392||—|none → none|阈值内/可能波动|
|BenchmarkSearchScrollback|6 → 6|2165981 → 2123470 (-42511, -1.963%)|282 → 282 (0, 0%)|2 → 2 (0, 0%)|2 → 2||—|none → none|阈值内/可能波动|
|BenchmarkSelectedText|6 → 6|19463.5 → 20952 (+1488.5, 7.648%)|4864 → 4864 (0, 0%)|1 → 1 (0, 0%)|1 → 1||—|none → none|阈值内/可能波动|
|BenchmarkWordBounds/default|6 → 6|132.5 → 135.7 (+3.2, 2.415%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkWordBounds/custom|6 → 6|100.015 → 103.4 (+3.385, 3.384%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkWidth|6 → 6|94.265 → 94.99 (+0.725, 0.769%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
