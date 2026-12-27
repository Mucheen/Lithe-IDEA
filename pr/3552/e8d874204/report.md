# 依赖性能对照

Head: `e8d87420448787e649e49d0ddb2d5c8398ab0d55` · Viva `github.com/Lithe-IDEA/viva@v0.7.2-0.20261227015248-a8f0334d6f3b` · 终端模块 Viva `github.com/Lithe-IDEA/viva@v0.7.2-0.20261227015248-a8f0334d6f3b` · Limn `github.com/ekesti/limn@v0.9.0` · Core `https://github.com/Lithe-IDEA/Lithe-core-rust.git@420af5119ffd6c3cd192693e772128746b7cf7ee` (release) · go version go1.27.5 darwin/arm64, rustc 1.100.0 (0ef1bc386 2026-11-09) · Apple M5 (darwin/arm64, GOMAXPROCS=2) / darwin/arm64 / Apple M5

全 PR 对照，非单独 Viva 归因。中位数：前 → 后 (绝对差，相对差)。200ms × 6，默认大文档 10MiB；编码 64MiB、1x × 6。
内存场景强制 GC，不据此判断延迟。无头结果不是上屏时延。计时信号须空闲同机交替复测，未解释前不得合入。

base: [editor.txt](base/editor.txt) [workbench.txt](base/workbench.txt) [special.txt](base/special.txt) [encoding.txt](base/encoding.txt) [modules.txt](base/modules.txt) [agentManager.txt](base/agentManager.txt) [terminal.txt](base/terminal.txt) [checks.jsonl](base/checks.jsonl) [history-1.txt](base/history-1.txt) [history-2.txt](base/history-2.txt) [history-3.txt](base/history-3.txt) [history-4.txt](base/history-4.txt) [history-5.txt](base/history-5.txt) [history-6.txt](base/history-6.txt)
head: [editor.txt](head/editor.txt) [workbench.txt](head/workbench.txt) [special.txt](head/special.txt) [encoding.txt](head/encoding.txt) [modules.txt](head/modules.txt) [agentManager.txt](head/agentManager.txt) [terminal.txt](head/terminal.txt) [checks.jsonl](head/checks.jsonl) [history-1.txt](head/history-1.txt) [history-2.txt](head/history-2.txt) [history-3.txt](head/history-3.txt) [history-4.txt](head/history-4.txt) [history-5.txt](head/history-5.txt) [history-6.txt](head/history-6.txt)

[编辑器 compare](editor-compare.md) · [工作台 compare](workbench-compare.md)

- release: 未提供，未验证累计变化
- fixed: 未提供，未验证累计变化

**确定性失败 0，需复核 43**

- base: BenchmarkEditorViewPacedFrames/scroll/100KiB 分配峰值增加；需复核
- base: BenchmarkEditorViewWrapSettle/100KiB worst-ns 增长；需复核
- base: BenchmarkEditorViewWrapSettle/10MiB 分配峰值增加；需复核
- base: BenchmarkEditorViewWorstFrame/open-wrap/100KiB 分配峰值增加；需复核
- base: BenchmarkEditorViewWorstFrame/open-wrap/10MiB 分配峰值增加；需复核
- base: BenchmarkEditorViewWorstFrame/resize-wrap/10MiB allocs/op 增长；需复核
- base: BenchmarkEditorViewWorstFrame/jump-wrap/100KiB 分配峰值增加；需复核
- base: BenchmarkEditorViewWorstFrame/jump-wrap/10MiB allocs/op 增长；分配峰值增加；需复核；耗时改善
- base: BenchmarkEditorViewWorstFrame/fold/100KiB 分配峰值增加；需复核
- base: BenchmarkWorkbenchOpenProject/tree/1000files 分配峰值增加；需复核；耗时改善
- base: BenchmarkWorkbenchTreeExpand/folder100/20000rows 分配峰值增加；需复核
- base: BenchmarkWorkbenchOutputAppend/line/0lines 分配峰值增加；需复核
- base: BenchmarkWorkbenchOutputAppend/64KiB/0lines 分配峰值增加；需复核
- base: BenchmarkWorkbenchType/plain/10MiB 分配峰值增加；需复核
- base: BenchmarkWorkbenchType/breakpointBelow/100KiB 分配峰值增加；需复核
- base: BenchmarkWorkbenchType/breakpointEnd/100KiB 分配峰值增加；需复核
- base: BenchmarkWorkbenchType/breakpointEnd/10MiB 分配峰值增加；需复核
- base: BenchmarkWorkbenchTypeLayers/window/100KiB 分配峰值增加；需复核
- base: BenchmarkWorkbenchTypeLayers/workbench/10MiB 分配峰值增加；需复核
- base: BenchmarkWorkbenchTypeLayers/console/10MiB 分配峰值增加；需复核
- base: BenchmarkProjectTreeFirstExpand500 分配峰值增加；需复核
- base: BenchmarkProjectTreeResize1000 分配峰值增加；需复核
- base: BenchmarkVcsChangeLists/Paint/1000changes 分配峰值增加；需复核
- base: BenchmarkGitLogAppend100/Projection/5000 分配峰值增加；需复核
- base: BenchmarkGitLogSteady/Paint10kRefs50kCommits 分配峰值增加；需复核
- base: BenchmarkLargeDocumentWindow/wheel/10MiB 分配峰值增加；需复核
- base: BenchmarkLargeDocumentEncoding/read/gbk/64MiB 分配峰值增加；需复核
- base: BenchmarkLargeDocumentEncoding/firstFrame/gbk/64MiB 分配峰值增加；需复核
- base: BenchmarkLargeDocumentEncoding/firstFrame/utf-16le/64MiB 分配峰值增加；需复核
- base: BenchmarkLargeDocumentEncoding/write/utf-16le/64MiB 分配峰值增加；需复核
- base: BenchmarkCoreCommand/GitHistoryPage/100 分配峰值增加；需复核
- base: BenchmarkCoreCommand/GitGraph/5000 分配峰值增加；需复核
- base: BenchmarkCoreCommand/ProjectTreeRows/20000 分配峰值增加；需复核
- base: BenchmarkOutputEncodingBridge/ascii/4096/text 分配峰值增加；需复核
- base: BenchmarkOutputEncodingBridge/ascii/4096/bytes 分配峰值增加；需复核
- base: BenchmarkOutputEncodingBridge/ascii/32768/bytes 分配峰值增加；需复核
- base: BenchmarkOutputEncodingBridge/mixed-1pct-gbk/4096/bytes 分配峰值增加；需复核
- base: BenchmarkOutputEncodingBridge/mixed-1pct-gbk/32768/bytes 分配峰值增加；需复核
- base: BenchmarkOutputEncodingBridge/gbk/4096/bytes 分配峰值增加；需复核
- base: BenchmarkOutputEncodingBridge/gbk/32768/bytes 分配峰值增加；需复核
- base: BenchmarkRankNamesMarketplace1000 分配峰值增加；需复核
- base: BenchmarkWritePlainText 分配峰值增加；需复核
- base: BenchmarkWriteScrollback 分配峰值增加；需复核

## base → head

`ec5454695f7bf10c6e250e6e94c54e797d7a3d21` · Viva `github.com/Lithe-IDEA/viva@v0.7.2-0.20261226091543-5c199150ab9d` · 终端模块 Viva `github.com/Lithe-IDEA/viva@v0.7.2-0.20261226091543-5c199150ab9d` · Limn `github.com/ekesti/limn@v0.9.0` · Core `https://github.com/Lithe-IDEA/Lithe-core-rust.git@420af5119ffd6c3cd192693e772128746b7cf7ee` (release) · go version go1.27.5 darwin/arm64, rustc 1.100.0 (0ef1bc386 2026-11-09) · Apple M5 (darwin/arm64, GOMAXPROCS=2) / darwin/arm64 / Apple M5

查看历史 TestVcsFileHistoryLoadsPaginatesAndClears，独立测试进程峰值 RSS (B), 6 → 6：129466368 → 130293760 (+827392, 0.639%)

确定性测试均通过：TestWheelFollowsFrameTime, TestWheelStopsAtBounds, TestWheelMotionDoesNotAllocate, TestLogViewportPrefetchesAheadOfFastScroll, TestChromeTooltipSteadyPaint, TestFindDoesNotAllocateDuringPaint

### editor (189)

|场景|样本|ns/op|B/op|allocs/op|最大 allocs/op|专项指标|预算|判定|结论|
|---|---|---|---|---|---|---|---|---|---|
|BenchmarkEditorRopeBuild/go/100KiB|6 → 6|16183 → 15956.5 (-226.5, -1.4%)|114233.5 → 114233 (-0.5, 0%)|69 → 69 (0, 0%)|69 → 69|MB/s: 6331.19 → 6419.25 (+88.06, 1.391%)|ns≤253600 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorRopeBuild/go/10MiB|6 → 6|1262328.5 → 1203283.5 (-59045, -4.677%)|11315248 → 11315248 (0, 0%)|5897 → 5897 (0, 0%)|5897 → 5897|MB/s: 8309.5 → 8714.31 (+404.81, 4.872%)|ns≤15828640 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorRopeTypePair/go/100KiB|6 → 6|367.2 → 358.95 (-8.25, -2.247%)|2528 → 2528 (0, 0%)|6 → 6 (0, 0%)|6 → 6||ns≤2000 (CPU 不符，未判); B≤8192; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorRopeTypePair/go/10MiB|6 → 6|514 → 510.2 (-3.8, -0.739%)|2976 → 2976 (0, 0%)|10 → 10 (0, 0%)|10 → 10||ns≤2000 (CPU 不符，未判); B≤8192; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorRopeLineStart/go/100KiB|6 → 6|501.8 → 498.65 (-3.15, -0.628%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤500 (CPU 不符，未判); allocs≤0; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorRopeLineStart/go/10MiB|6 → 6|647.5 → 657.9 (+10.4, 1.606%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤500 (CPU 不符，未判); allocs≤0; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorRopeLineOf/go/100KiB|6 → 6|48.335 → 51.325 (+2.99, 6.186%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤500 (CPU 不符，未判); allocs≤0; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorRopeLineOf/go/10MiB|6 → 6|82.66 → 85.92 (+3.26, 3.944%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤500 (CPU 不符，未判); allocs≤0; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorRopeViewportLines/go/100KiB|6 → 6|49042 → 48695 (-347, -0.708%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤50000 (CPU 不符，未判); allocs≤0; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorRopeViewportLines/go/10MiB|6 → 6|74269 → 73994 (-275, -0.37%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤50000 (CPU 不符，未判); allocs≤0; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorRopeBytes/go/100KiB|6 → 6|6604 → 6516.5 (-87.5, -1.325%)|106496 → 106496 (0, 0%)|1 → 1 (0, 0%)|1 → 1|MB/s: 15509.895 → 15721.86 (+211.965, 1.367%)|ns≤61200 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorRopeBytes/go/10MiB|6 → 6|695760.5 → 670009 (-25751.5, -3.701%)|10493952 → 10493952 (0, 0%)|1 → 1 (0, 0%)|1 → 1|MB/s: 15070.975 → 15650.73 (+579.755, 3.847%)|ns≤5252880 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxCandidates/go/100KiB|6 → 6|140254 → 137096 (-3158, -2.252%)|17980 → 17975 (-5, -0.028%)|54 → 54 (0, 0%)|54 → 54||ns≤10000000 (CPU 不符，未判); B≤3145728|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxCandidates/go/1MiB|6 → 6|139181 → 136764 (-2417, -1.737%)|18436.5 → 18436 (-0.5, -0.003%)|58 → 58 (0, 0%)|58 → 58||ns≤10000000 (CPU 不符，未判); B≤3145728|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxCandidates/java/100KiB|6 → 6|130385.5 → 127934 (-2451.5, -1.88%)|17167.5 → 17160 (-7.5, -0.044%)|58 → 58 (0, 0%)|58 → 58||ns≤10000000 (CPU 不符，未判); B≤3145728|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxCandidates/java/1MiB|6 → 6|131055.5 → 129810 (-1245.5, -0.95%)|17626 → 17627 (+1, 0.006%)|62 → 62 (0, 0%)|62 → 62||ns≤10000000 (CPU 不符，未判); B≤3145728|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxCandidates/markdown/100KiB|6 → 6|130282.5 → 127826.5 (-2456, -1.885%)|11014 → 11015 (+1, 0.009%)|170 → 170 (0, 0%)|170 → 170||ns≤10000000 (CPU 不符，未判); B≤3145728|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxCandidates/markdown/1MiB|6 → 6|130019 → 127399 (-2620, -2.015%)|11446 → 11445 (-1, -0.009%)|174 → 174 (0, 0%)|174 → 174||ns≤10000000 (CPU 不符，未判); B≤3145728|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportCold/go/100KiB|6 → 6|135502.5 → 132487.5 (-3015, -2.225%)|92273.5 → 92275 (+1.5, 0.002%)|81 → 81 (0, 0%)|81 → 81||ns≤8300000 (CPU 不符，未判); scale≤2|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportCold/go/10MiB|6 → 6|148581 → 147919 (-662, -0.446%)|111592 → 111592 (0, 0%)|84 → 84 (0, 0%)|84 → 84||ns≤8300000 (CPU 不符，未判); scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportCold/java/100KiB|6 → 6|156930.5 → 154055.5 (-2875, -1.832%)|111854 → 111849 (-5, -0.004%)|83 → 83 (0, 0%)|83 → 83||ns≤8300000 (CPU 不符，未判); scale≤2|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportCold/java/10MiB|6 → 6|146087.5 → 144037 (-2050.5, -1.404%)|95580 → 95582 (+2, 0.002%)|81 → 81 (0, 0%)|81 → 81||ns≤8300000 (CPU 不符，未判); scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportCold/markdown/100KiB|6 → 6|139584.5 → 135756.5 (-3828, -2.742%)|110927 → 110926 (-1, -0.001%)|224 → 224 (0, 0%)|224 → 224||ns≤8300000 (CPU 不符，未判); scale≤2|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportCold/markdown/10MiB|6 → 6|123321 → 120269.5 (-3051.5, -2.474%)|101892 → 101891 (-1, -0.001%)|166 → 166 (0, 0%)|166 → 166||ns≤8300000 (CPU 不符，未判); scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportWarm/go/100KiB|6 → 6|1639 → 1662.5 (+23.5, 1.434%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤100000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportWarm/go/10MiB|6 → 6|1734.5 → 1806 (+71.5, 4.122%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤100000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportWarm/java/100KiB|6 → 6|1668.5 → 1746 (+77.5, 4.645%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤100000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportWarm/java/10MiB|6 → 6|1642 → 1620.5 (-21.5, -1.309%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤100000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportWarm/markdown/100KiB|6 → 6|1501.5 → 1531 (+29.5, 1.965%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤100000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportWarm/markdown/10MiB|6 → 6|1514 → 1527 (+13, 0.859%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤100000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeInLine/go/100KiB|6 → 6|4309 → 4226 (-83, -1.926%)|2529 → 2529 (0, 0%)|6 → 6 (0, 0%)|6 → 6||ns≤500000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeInLine/go/10MiB|6 → 6|4566.5 → 4494 (-72.5, -1.588%)|2961 → 2961 (0, 0%)|10 → 10 (0, 0%)|10 → 10||ns≤500000 (CPU 不符，未判); scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeInLine/java/100KiB|6 → 6|3995 → 3960.5 (-34.5, -0.864%)|2529 → 2529 (0, 0%)|6 → 6 (0, 0%)|6 → 6||ns≤500000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeInLine/java/10MiB|6 → 6|4253.5 → 4232 (-21.5, -0.505%)|2961 → 2961 (0, 0%)|10 → 10 (0, 0%)|10 → 10||ns≤500000 (CPU 不符，未判); scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeInLine/markdown/100KiB|6 → 6|4044 → 4053.5 (+9.5, 0.235%)|2529 → 2529 (0, 0%)|6 → 6 (0, 0%)|6 → 6||ns≤500000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeInLine/markdown/10MiB|6 → 6|4257 → 4246 (-11, -0.258%)|2961 → 2961 (0, 0%)|10 → 10 (0, 0%)|10 → 10||ns≤500000 (CPU 不符，未判); scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeCatchUp/go/100KiB|6 → 6|62391 → 61742.5 (-648.5, -1.039%)|3090 → 3090 (0, 0%)|19 → 19 (0, 0%)|19 → 19||ns≤2000000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeCatchUp/go/10MiB|6 → 6|70742.5 → 71200.5 (+458, 0.647%)|3578 → 3578 (0, 0%)|23 → 23 (0, 0%)|23 → 23||ns≤2000000 (CPU 不符，未判); scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeCatchUp/java/100KiB|6 → 6|70337 → 69197 (-1140, -1.621%)|3121 → 3121 (0, 0%)|19 → 19 (0, 0%)|19 → 19||ns≤2000000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeCatchUp/java/10MiB|6 → 6|56686.5 → 56900.5 (+214, 0.378%)|3565 → 3565 (0, 0%)|23 → 23 (0, 0%)|23 → 23||ns≤2000000 (CPU 不符，未判); scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeCatchUp/markdown/100KiB|6 → 6|64517 → 63959.5 (-557.5, -0.864%)|4848 → 4848 (0, 0%)|114 → 114 (0, 0%)|114 → 114||ns≤2000000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeCatchUp/markdown/10MiB|6 → 6|55661 → 55395 (-266, -0.478%)|4649 → 4649 (0, 0%)|83 → 83 (0, 0%)|83 → 83||ns≤2000000 (CPU 不符，未判); scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxFullPass/go/100KiB|6 → 6|1980240.5 → 1962751.5 (-17489, -0.883%)|122728 → 122728 (0, 0%)|599 → 599 (0, 0%)|599 → 599|MB/s: 51.72 → 52.185 (+0.465, 0.899%)|ns≤5120000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxFullPass/java/100KiB|6 → 6|1906061.5 → 1888004.5 (-18057, -0.947%)|104712 → 104712 (0, 0%)|573 → 573 (0, 0%)|573 → 573|MB/s: 53.73 → 54.245 (+0.515, 0.958%)|ns≤5120000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxFullPass/markdown/100KiB|6 → 6|1038168 → 1025014.5 (-13153.5, -1.267%)|98840 → 98840 (0, 0%)|1213 → 1213 (0, 0%)|1213 → 1213|MB/s: 98.73 → 100 (+1.27, 1.286%)|ns≤5120000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxFirstUse/go|6 → 6|76931.5 → 76682.5 (-249, -0.324%)|80198 → 80196 (-2, -0.002%)|92 → 92 (0, 0%)|92 → 92||ns≤20000000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxFirstUse/java|6 → 6|82314.5 → 81123.5 (-1191, -1.447%)|86357 → 86357 (0, 0%)|93 → 93 (0, 0%)|93 → 93||ns≤20000000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxFirstUse/markdown|6 → 6|73908.5 → 72795 (-1113.5, -1.507%)|76684.5 → 76685 (+0.5, 0.001%)|100 → 100 (0, 0%)|100 → 100||ns≤20000000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxSemanticBuild/go/100KiB|6 → 6|66814 → 67806 (+992, 1.485%)|36272 → 36272 (0, 0%)|157 → 157 (0, 0%)|157 → 157||ns≤253600 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxSemanticBuild/go/10MiB|6 → 6|9460989.5 → 9518101.5 (+57112, 0.604%)|3543920 → 3543920 (0, 0%)|13853 → 13853 (0, 0%)|13853 → 13853||ns≤15828640 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxSemanticBuild/longline/100KiB|6 → 6|147456 → 144633.5 (-2822.5, -1.914%)|622976 → 622976 (0, 0%)|16 → 16 (0, 0%)|16 → 16||ns≤253600 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewFrameJitter/idle|6 → 6|19433.5 → 19308.5 (-125, -0.643%)|16 → 16 (0, 0%)|0 → 0 (0, n/a)|0 → 0|gc-pause-max-ns: 0 → 0 (0, n/a); max-cpu-ns: 66479.5 → 57521 (-8958.5, -13.476%); mutex-wait-ns: 0 → 0 (0, n/a); over-25ms: 0 → 0 (0, n/a); over-5ms: 0 → 0 (0, n/a); sched-wait-over-1ms: 0 → 0 (0, n/a); sched-wait-over-5ms: 0 → 0 (0, n/a); seconds: 0.233 → 0.233 (0, -0.064%); worst-cpu-ns: 60291.5 → 57521 (-2770.5, -4.595%); worst-ns: 74438 → 72083.5 (-2354.5, -3.163%)|—|none → none|阈值内/可能波动|
|BenchmarkEditorViewFrameJitter/busy|6 → 6|19534 → 19260.5 (-273.5, -1.4%)|16 → 16 (0, 0%)|0 → 0 (0, n/a)|0 → 0|gc-pause-max-ns: 0 → 0 (0, n/a); max-cpu-ns: 65875 → 44083.5 (-21791.5, -33.08%); mutex-wait-ns: 0 → 0 (0, n/a); over-25ms: 0 → 0 (0, n/a); over-5ms: 0 → 0 (0, n/a); sched-wait-over-1ms: 0 → 0 (0, n/a); sched-wait-over-5ms: 0 → 0 (0, n/a); seconds: 0.233 → 0.233 (0, -0.021%); worst-cpu-ns: 53354.5 → 42416.5 (-10938, -20.501%); worst-ns: 96729 → 50187.5 (-46541.5, -48.115%)|—|none → none|阈值内/可能波动|
|BenchmarkEditorViewMinimapEdit/type/100KiB|6 → 6|506310.5 → 502919 (-3391.5, -0.67%)|3454 → 3445 (-9, -0.261%)|6 → 6 (0, 0%)|6 → 6|minimap-px/op: 320000 → 320000 (0, 0%); minimap-rows/op: 373.5 → 373.5 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewMinimapEdit/type/10MiB|6 → 6|501638.5 → 498744 (-2894.5, -0.577%)|4107 → 4105.5 (-1.5, -0.037%)|10 → 10 (0, 0%)|10 → 10|minimap-px/op: 320000 → 320000 (0, 0%); minimap-rows/op: 377.5 → 377.5 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewMinimapEdit/enter/100KiB|6 → 6|507185 → 502333 (-4852, -0.957%)|3455 → 3446 (-9, -0.26%)|6 → 6 (0, 0%)|6 → 6|minimap-px/op: 320000 → 320000 (0, 0%); minimap-rows/op: 372.5 → 372.5 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewMinimapEdit/enter/10MiB|6 → 6|507612 → 504095 (-3517, -0.693%)|4119 → 4111 (-8, -0.194%)|10 → 10 (0, 0%)|10 → 10|minimap-px/op: 320000 → 320000 (0, 0%); minimap-rows/op: 377.5 → 377.5 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewMinimapEdit/caret/100KiB|6 → 6|24470.5 → 24247.5 (-223, -0.911%)|32 → 32 (0, 0%)|0 → 0 (0, n/a)|0 → 0|minimap-px/op: 0 → 0 (0, n/a); minimap-rows/op: 0 → 0 (0, n/a)|ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewMinimapEdit/caret/10MiB|6 → 6|22578 → 22475 (-103, -0.456%)|32 → 32 (0, 0%)|0 → 0 (0, n/a)|0 → 0|minimap-px/op: 0 → 0 (0, n/a); minimap-rows/op: 0 → 0 (0, n/a)|ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewPacedFrames/open-wrap/100KiB|6 → 6|242753020.5 → 243441875 (+688854.5, 0.284%)|1168072 → 1163560 (-4512, -0.386%)|3028 → 2994 (-34, -1.123%)|3034 → 3034|dropped: 0 → 0 (0, n/a); frames: 30 → 30 (0, 0%); late-max-ns: 1172733 → 2323275.5 (+1150542.5, 98.108%); paint-max-ns: 665458 → 927479.5 (+262021.5, 39.375%); wake-max-ns: 994191 → 2008981.5 (+1014790.5, 102.072%)|—|none → none|阈值内/可能波动|
|BenchmarkEditorViewPacedFrames/open-wrap/10MiB|6 → 6|242764061.5 → 243560458.5 (+796397, 0.328%)|3462560 → 3459824 (-2736, -0.079%)|3709 → 3691 (-18, -0.485%)|3716 → 3716|dropped: 0 → 0 (0, n/a); frames: 30 → 30 (0, 0%); late-max-ns: 1218690 → 2186046.5 (+967356.5, 79.377%); paint-max-ns: 406771 → 376521 (-30250, -7.437%); wake-max-ns: 1013437.5 → 2012963 (+999525.5, 98.627%)|—|none → none|阈值内/可能波动|
|BenchmarkEditorViewPacedFrames/scroll/100KiB|6 → 6|993054521 → 993600999.5 (+546478.5, 0.055%)|3537112 → 3532136 (-4976, -0.141%)|10016.5 → 10018 (+1.5, 0.015%)|10022 → 10024|dropped: 0 → 0 (0, n/a); frames: 120 → 120 (0, 0%); late-max-ns: 1671400.5 → 2335341.5 (+663941, 39.724%); paint-max-ns: 735021 → 671083.5 (-63937.5, -8.699%); wake-max-ns: 1050500 → 2025604.5 (+975104.5, 92.823%)|—|none → none|分配峰值增加；需复核|
|BenchmarkEditorViewPacedFrames/scroll/10MiB|6 → 6|992726229 → 993497562.5 (+771333.5, 0.078%)|2588888 → 2582984 (-5904, -0.228%)|1223.5 → 1215 (-8.5, -0.695%)|1229 → 1215|dropped: 0 → 0 (0, n/a); frames: 120 → 120 (0, 0%); late-max-ns: 1458178 → 2392542 (+934364, 64.077%); paint-max-ns: 555896 → 604833 (+48937, 8.803%); wake-max-ns: 1032874 → 2025167.5 (+992293.5, 96.071%)|—|none → none|阈值内/可能波动|
|BenchmarkEditorViewPaint/plain/100KiB|6 → 6|18297 → 18508 (+211, 1.153%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/plain/10MiB|6 → 6|15951 → 15889.5 (-61.5, -0.386%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/large-fold/100KiB|6 → 6|31744 → 31188 (-556, -1.752%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/large-fold/10MiB|6 → 6|33809 → 33306 (-503, -1.488%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/go/100KiB|6 → 6|24151.5 → 24135.5 (-16, -0.066%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/go/10MiB|6 → 6|19416 → 19435.5 (+19.5, 0.1%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/indent-guides/100KiB|6 → 6|29748 → 29943 (+195, 0.656%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/indent-guides/10MiB|6 → 6|26279 → 26073.5 (-205.5, -0.782%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/java/100KiB|6 → 6|26128.5 → 26307 (+178.5, 0.683%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/java/10MiB|6 → 6|19580 → 19588 (+8, 0.041%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/wrap/100KiB|6 → 6|24046.5 → 24134 (+87.5, 0.364%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/wrap/10MiB|6 → 6|19833 → 19758.5 (-74.5, -0.376%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/minimap/100KiB|6 → 6|24363.5 → 24338.5 (-25, -0.103%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/minimap/10MiB|6 → 6|19730 → 19645.5 (-84.5, -0.428%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/longline/100KiB|6 → 6|6910 → 6865.5 (-44.5, -0.644%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/longline/10MiB|6 → 6|6912.5 → 6880.5 (-32, -0.463%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/longline-wrap/100KiB|6 → 6|48889.5 → 48439.5 (-450, -0.92%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/longline-wrap/10MiB|6 → 6|55766 → 55464.5 (-301.5, -0.541%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/cjk/100KiB|6 → 6|30786.5 → 30553.5 (-233, -0.757%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/cjk/10MiB|6 → 6|25849.5 → 25606 (-243.5, -0.942%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/mixed/100KiB|6 → 6|32378.5 → 32125.5 (-253, -0.781%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/mixed/10MiB|6 → 6|34398.5 → 34108 (-290.5, -0.845%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/selection/100KiB|6 → 6|24512.5 → 24419.5 (-93, -0.379%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/selection/10MiB|6 → 6|19786.5 → 19680 (-106.5, -0.538%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/markers/100KiB|6 → 6|33503.5 → 33463 (-40.5, -0.121%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/markers/10MiB|6 → 6|27633.5 → 27462 (-171.5, -0.621%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/colors/100KiB|6 → 6|25744.5 → 25561.5 (-183, -0.711%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/colors/10MiB|6 → 6|20470 → 20391 (-79, -0.386%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/gutter/100KiB|6 → 6|27556.5 → 27457 (-99.5, -0.361%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/gutter/10MiB|6 → 6|22618.5 → 22329.5 (-289, -1.278%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/go/100KiB|6 → 6|61950.5 → 61483.5 (-467, -0.754%)|2928.5 → 2925.5 (-3, -0.102%)|6 → 6 (0, 0%)|6 → 6||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/go/10MiB|6 → 6|50292.5 → 49855 (-437.5, -0.87%)|3334.5 → 3327.5 (-7, -0.21%)|10 → 10 (0, 0%)|10 → 10||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/longline/100KiB|6 → 6|11123 → 11164.5 (+41.5, 0.373%)|1911.5 → 1911 (-0.5, -0.026%)|6 → 6 (0, 0%)|6 → 6||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/longline/10MiB|6 → 6|12435 → 12570.5 (+135.5, 1.09%)|2362.5 → 2363.5 (+1, 0.042%)|10 → 10 (0, 0%)|10 → 10||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/longline-wrap/100KiB|6 → 6|67914 → 67131.5 (-782.5, -1.152%)|2370.5 → 2367 (-3.5, -0.148%)|8 → 8 (0, 0%)|8 → 8||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/longline-wrap/10MiB|6 → 6|80329 → 79691 (-638, -0.794%)|3000.5 → 3002.5 (+2, 0.067%)|13 → 13 (0, 0%)|13 → 13||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/minimap/100KiB|6 → 6|503139.5 → 494633 (-8506.5, -1.691%)|3358 → 3347 (-11, -0.328%)|6 → 6 (0, 0%)|6 → 6||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/minimap/10MiB|6 → 6|492065 → 488163 (-3902, -0.793%)|3998 → 3989 (-9, -0.225%)|10 → 10 (0, 0%)|10 → 10||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/longline-wrap-minimap/100KiB|6 → 6|694296 → 691853 (-2443, -0.352%)|3907 → 3903 (-4, -0.102%)|20 → 20 (0, 0%)|20 → 20||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/longline-wrap-minimap/10MiB|6 → 6|716490.5 → 713690 (-2800.5, -0.391%)|4831 → 4826 (-5, -0.103%)|31 → 31 (0, 0%)|31 → 31||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/colors/100KiB|6 → 6|65211.5 → 64569.5 (-642, -0.984%)|2924.5 → 2927 (+2.5, 0.085%)|6 → 6 (0, 0%)|6 → 6||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/colors/10MiB|6 → 6|54802 → 54805 (+3, 0.005%)|3373.5 → 3370.5 (-3, -0.089%)|10 → 10 (0, 0%)|10 → 10||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/wrap/100KiB|6 → 6|48018 → 47790.5 (-227.5, -0.474%)|2906 → 2905 (-1, -0.034%)|7 → 7 (0, 0%)|7 → 7||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/wrap/10MiB|6 → 6|49501 → 49056.5 (-444.5, -0.898%)|3328.5 → 3348 (+19.5, 0.586%)|10 → 10 (0, 0%)|10 → 10||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewEnter/go/100KiB|6 → 6|51607.5 → 51258.5 (-349, -0.676%)|2889 → 2886.5 (-2.5, -0.087%)|6 → 6 (0, 0%)|6 → 6||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewEnter/go/10MiB|6 → 6|46301.5 → 45858.5 (-443, -0.957%)|3326 → 3322.5 (-3.5, -0.105%)|10 → 10 (0, 0%)|10 → 10||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewUndoRedo/go/100KiB|6 → 6|62294.5 → 61482.5 (-812, -1.303%)|20.5 → 20 (-0.5, -2.439%)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewUndoRedo/go/10MiB|6 → 6|49034.5 → 48558 (-476.5, -0.972%)|16 → 16 (0, 0%)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewCaretMove/go/100KiB|6 → 6|25896 → 25690.5 (-205.5, -0.794%)|32 → 32 (0, 0%)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewCaretMove/go/10MiB|6 → 6|22867 → 22963 (+96, 0.42%)|32 → 32 (0, 0%)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPageMove/go/100KiB|6 → 6|26415 → 26045 (-370, -1.401%)|32 → 32 (0, 0%)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPageMove/go/10MiB|6 → 6|25386.5 → 25145.5 (-241, -0.949%)|32 → 32 (0, 0%)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewScroll/go/100KiB|6 → 6|24837.5 → 24738 (-99.5, -0.401%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewScroll/go/10MiB|6 → 6|20250 → 20105 (-145, -0.716%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewScroll/large-fold/100KiB|6 → 6|32243 → 32087.5 (-155.5, -0.482%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewScroll/large-fold/10MiB|6 → 6|34751.5 → 34175 (-576.5, -1.659%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaste/go/100KiB|6 → 6|1673042.5 → 1644335 (-28707.5, -1.716%)|1145177 → 1145158 (-19, -0.002%)|666 → 666 (0, 0%)|666 → 666||ns≤16000000 (CPU 不符，未判); scale≤2|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPaste/go/10MiB|6 → 6|1720757.5 → 1693034 (-27723.5, -1.611%)|1151330 → 1151324 (-6, -0.001%)|727 → 727 (0, 0%)|727 → 727||ns≤16000000 (CPU 不符，未判); scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewOpen/go/100KiB|6 → 6|149239 → 149134 (-105, -0.07%)|123624 → 123626 (+2, 0.002%)|515 → 515 (0, 0%)|515 → 515||ns≤2000000 (CPU 不符，未判); scale≤4|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewOpen/go/10MiB|6 → 6|151082 → 148788 (-2294, -1.518%)|123494 → 123498 (+4, 0.003%)|514 → 514 (0, 0%)|514 → 514||ns≤2000000 (CPU 不符，未判); scale≤4|within → within|阈值内/可能波动|
|BenchmarkEditorViewOpen/java/100KiB|6 → 6|152800 → 151642 (-1158, -0.758%)|123601.5 → 123600.5 (-1, -0.001%)|515 → 515 (0, 0%)|515 → 515||ns≤2000000 (CPU 不符，未判); scale≤4|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewOpen/java/10MiB|6 → 6|154008 → 152758 (-1250, -0.812%)|123476 → 123475 (-1, -0.001%)|514 → 514 (0, 0%)|514 → 514||ns≤2000000 (CPU 不符，未判); scale≤4|within → within|阈值内/可能波动|
|BenchmarkEditorViewOpen/json/100KiB|6 → 6|126447 → 125168 (-1279, -1.011%)|122488 → 122486 (-2, -0.002%)|515 → 515 (0, 0%)|515 → 515||ns≤2000000 (CPU 不符，未判); scale≤4|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewOpen/json/10MiB|6 → 6|128444 → 125746.5 (-2697.5, -2.1%)|122360 → 122358.5 (-1.5, -0.001%)|514 → 514 (0, 0%)|514 → 514||ns≤2000000 (CPU 不符，未判); scale≤4|within → within|阈值内/可能波动|
|BenchmarkEditorViewOpen/markdown/100KiB|6 → 6|160204.5 → 159371 (-833.5, -0.52%)|128171.5 → 128174 (+2.5, 0.002%)|521 → 521 (0, 0%)|521 → 521||ns≤2000000 (CPU 不符，未判); scale≤4|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewOpen/markdown/10MiB|6 → 6|161718.5 → 161631 (-87.5, -0.054%)|128046 → 128043 (-3, -0.002%)|520 → 520 (0, 0%)|520 → 520||ns≤2000000 (CPU 不符，未判); scale≤4|within → within|阈值内/可能波动|
|BenchmarkEditorViewOpen/log/100KiB|6 → 6|183580.5 → 183059 (-521.5, -0.284%)|123152.5 → 123153 (+0.5, 0%)|512 → 512 (0, 0%)|512 → 512||ns≤2000000 (CPU 不符，未判); scale≤4|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewOpen/log/10MiB|6 → 6|188065.5 → 182991.5 (-5074, -2.698%)|123157.5 → 123155 (-2.5, -0.002%)|512 → 512 (0, 0%)|512 → 512||ns≤2000000 (CPU 不符，未判); scale≤4|within → within|阈值内/可能波动|
|BenchmarkEditorViewOpen/mixed/100KiB|6 → 6|164523.5 → 163565.5 (-958, -0.582%)|125420 → 125419 (-1, -0.001%)|517 → 517 (0, 0%)|517 → 517||ns≤2000000 (CPU 不符，未判); scale≤4|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewOpen/mixed/10MiB|6 → 6|166297 → 165380.5 (-916.5, -0.551%)|125424.5 → 125426.5 (+2, 0.002%)|517 → 517 (0, 0%)|517 → 517||ns≤2000000 (CPU 不符，未判); scale≤4|within → within|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/go/100KiB|6 → 6|209316.5 → 207448.5 (-1868, -0.892%)|114233 → 114233 (0, 0%)|69 → 69 (0, 0%)|69 → 69|MB/s: 489.345 → 493.755 (+4.41, 0.901%)|ns≤1512000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/go/10MiB|6 → 6|9022904.5 → 8956109.5 (-66795, -0.74%)|11503972 → 11503972 (0, 0%)|5907 → 5907 (0, 0%)|5907 → 5907|MB/s: 1162.13 → 1170.795 (+8.665, 0.746%)|ns≤53428800 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/java/100KiB|6 → 6|193189 → 191958.5 (-1230.5, -0.637%)|114233 → 114233 (0, 0%)|69 → 69 (0, 0%)|69 → 69|MB/s: 530.155 → 533.555 (+3.4, 0.641%)|ns≤1512000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/java/10MiB|6 → 6|8507193 → 8315853.5 (-191339.5, -2.249%)|11495445 → 11495445 (0, 0%)|5904 → 5904 (0, 0%)|5904 → 5904|MB/s: 1232.6 → 1260.94 (+28.34, 2.299%)|ns≤53428800 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/json/100KiB|6 → 6|226121.5 → 225128 (-993.5, -0.439%)|114233 → 114233 (0, 0%)|69 → 69 (0, 0%)|69 → 69|MB/s: 453.035 → 455.035 (+2, 0.441%)|ns≤1512000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/json/10MiB|6 → 6|23652296 → 23710960.5 (+58664.5, 0.248%)|11307899 → 11307899 (0, 0%)|5836 → 5836 (0, 0%)|5836 → 5836|MB/s: 443.34 → 442.24 (-1.1, -0.248%)|ns≤53428800 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/markdown/100KiB|6 → 6|143354.5 → 140015 (-3339.5, -2.33%)|114361 → 114361 (0, 0%)|70 → 70 (0, 0%)|70 → 70|MB/s: 715.03 → 732.085 (+17.055, 2.385%)|ns≤1512000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/markdown/10MiB|6 → 6|6063928.5 → 5934424.5 (-129504, -2.136%)|11434452 → 11434452 (0, 0%)|5993 → 5993 (0, 0%)|5993 → 5993|MB/s: 1729.21 → 1766.94 (+37.73, 2.182%)|ns≤53428800 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/log/100KiB|6 → 6|73248.5 → 71093 (-2155.5, -2.943%)|114361 → 114361 (0, 0%)|70 → 70 (0, 0%)|70 → 70|MB/s: 1398.78 → 1441.215 (+42.435, 3.034%)|ns≤1512000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/log/10MiB|6 → 6|4020443.5 → 3876584 (-143859.5, -3.578%)|11380100.5 → 11380100 (-0.5, 0%)|6007 → 6007 (0, 0%)|6007 → 6007|MB/s: 2608.135 → 2704.975 (+96.84, 3.713%)|ns≤53428800 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/mixed/100KiB|6 → 6|122659.5 → 116443.5 (-6216, -5.068%)|114361 → 114361 (0, 0%)|70 → 70 (0, 0%)|70 → 70|MB/s: 835.24 → 879.835 (+44.595, 5.339%)|ns≤1512000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/mixed/10MiB|6 → 6|6090551 → 5941699 (-148852, -2.444%)|11402403 → 11402403.5 (+0.5, 0%)|6005 → 6005 (0, 0%)|6005 → 6005|MB/s: 1721.66 → 1764.795 (+43.135, 2.505%)|ns≤53428800 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewRewrap/go/100KiB|6 → 6|103867.5 → 104637 (+769.5, 0.741%)|255 → 255 (0, 0%)|15 → 15 (0, 0%)|15 → 15||ns≤1153600 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewRewrap/go/10MiB|6 → 6|30279 → 30514.5 (+235.5, 0.778%)|151.5 → 152 (+0.5, 0.33%)|9 → 9 (0, 0%)|9 → 9||ns≤16728640 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewMemory/go/100KiB|6 → 6|2712835.5 → 2675100 (-37735.5, -1.391%)|243664 → 243664 (0, 0%)|623 → 623 (0, 0%)|623 → 623|retained-B: 77872 → 77872 (0, 0%); retained/text-byte: 0.76 → 0.76 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/go/10MiB|6 → 6|12363122 → 11994877.5 (-368244.5, -2.979%)|11633275 → 11633278 (+3, 0%)|6460 → 6460 (0, 0%)|6460 → 6460|retained-B: 923136 → 923136 (0, 0%); retained/text-byte: 0.088 → 0.088 (0, 0%)|retained-B≤17825792|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/json/100KiB|6 → 6|2633085 → 2630492.5 (-2592.5, -0.098%)|242576 → 242576 (0, 0%)|623 → 623 (0, 0%)|623 → 623|retained-B: 77792 → 77792 (0, 0%); retained/text-byte: 0.759 → 0.759 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/json/10MiB|6 → 6|26488198 → 26221393 (-266805, -1.007%)|11436112 → 11436112 (0, 0%)|6389 → 6389 (0, 0%)|6389 → 6389|retained-B: 727088 → 727088 (0, 0%); retained/text-byte: 0.069 → 0.069 (0, 0%)|retained-B≤17825792|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/markdown/100KiB|6 → 6|2618838.5 → 2613002 (-5836.5, -0.223%)|248336 → 248336 (0, 0%)|630 → 630 (0, 0%)|630 → 630|retained-B: 80256 → 80256 (0, 0%); retained/text-byte: 0.783 → 0.783 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/markdown/10MiB|6 → 6|9274599 → 8968830.5 (-305768.5, -3.297%)|11568302 → 11568301 (-1, 0%)|6552 → 6552 (0, 0%)|6552 → 6552|retained-B: 855872 → 855872 (0, 0%); retained/text-byte: 0.082 → 0.082 (0, 0%)|retained-B≤17825792|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/mixed/100KiB|6 → 6|2601721 → 2581705 (-20016, -0.769%)|245552 → 245552 (0, 0%)|626 → 626 (0, 0%)|626 → 626|retained-B: 78624 → 78624 (0, 0%); retained/text-byte: 0.767 → 0.767 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/mixed/10MiB|6 → 6|9274534 → 9010878.5 (-263655.5, -2.843%)|11533596 → 11533595 (-1, 0%)|6561 → 6561 (0, 0%)|6561 → 6561|retained-B: 822320 → 822320 (0, 0%); retained/text-byte: 0.078 → 0.078 (0, 0%)|retained-B≤17825792|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-typing-minimap-off/100KiB|6 → 6|14026313.5 → 13773095 (-253218.5, -1.805%)|931024 → 931024 (0, 0%)|2792 → 2792 (0, 0%)|2792 → 2792|edit-delta-B/doc: 188792 → 188792 (0, 0%); retained-B: 364434 → 364434 (0, 0%); retained/text-byte: 3.558 → 3.558 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-typing-minimap-on/100KiB|6 → 6|123952157 → 123079490 (-872667, -0.704%)|3669184 → 3669184 (0, 0%)|2810 → 2810 (0, 0%)|2810 → 2810|edit-delta-B/doc: 1479032 → 1479032 (0, 0%); retained-B: 1666408 → 1666408 (0, 0%); retained/text-byte: 16.27 → 16.27 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-replace-minimap-off/100KiB|6 → 6|5258045.5 → 5210986.5 (-47059, -0.895%)|2894944 → 2894944 (0, 0%)|1230 → 1230 (0, 0%)|1230 → 1230|edit-delta-B/doc: 920856 → 920856 (0, 0%); retained-B: 997227 → 997226 (-1, 0%); retained/text-byte: 9.736 → 9.736 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-replace-minimap-on/100KiB|6 → 6|9289537 → 9222404 (-67133, -0.723%)|5703376 → 5703376 (0, 0%)|1263 → 1263 (0, 0%)|1263 → 1263|edit-delta-B/doc: 2235688 → 2235688 (0, 0%); retained-B: 2369445 → 2369445 (0, 0%); retained/text-byte: 23.13 → 23.13 (0, 0%)|retained-B≤2250752|over; retained-B 2.26 MiB > 2.15 MiB (+5%) → over; retained-B 2.26 MiB > 2.15 MiB (+5%)|已有超预算|
|BenchmarkEditorViewMemory/history-branch-minimap-off/100KiB|6 → 6|4645150 → 4617069.5 (-28080.5, -0.605%)|1582959.5 → 1582959.5 (0, 0%)|953 → 953 (0, 0%)|953 → 953|edit-delta-B/doc: 353564 → 353564 (0, 0%); retained-B: 533815.5 → 533815.5 (0, 0%); retained/text-byte: 5.212 → 5.212 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-branch-minimap-on/100KiB|6 → 6|7863468.5 → 7820011 (-43457.5, -0.553%)|4373798 → 4373798 (0, 0%)|984 → 984 (0, 0%)|984 → 984|edit-delta-B/doc: 1662407 → 1662407 (0, 0%); retained-B: 1898606 → 1898606 (0, 0%); retained/text-byte: 18.54 → 18.54 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-undo-redo-minimap-off/100KiB|6 → 6|4724305 → 4702575.5 (-21729.5, -0.46%)|1575729 → 1575727.5 (-1.5, 0%)|936 → 936 (0, 0%)|936 → 936|edit-delta-B/doc: 463997 → 463996 (-1, 0%); retained-B: 540364 → 540362.5 (-1.5, 0%); retained/text-byte: 5.276 → 5.276 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-undo-redo-minimap-on/100KiB|6 → 6|8381577.5 → 8292737 (-88840.5, -1.06%)|4380161 → 4380156.5 (-4.5, 0%)|969 → 969 (0, 0%)|969 → 969|edit-delta-B/doc: 1777589 → 1777586.5 (-2.5, 0%); retained-B: 1911342 → 1911338.5 (-3.5, 0%); retained/text-byte: 18.66 → 18.66 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-close-multiple-minimap-off/100KiB|6 → 6|6927026.5 → 6844937.5 (-82089, -1.185%)|2722520 → 2722520 (0, 0%)|2286 → 2286 (0, 0%)|2286 → 2286|after-close-B: 46.55 → 45.18 (-1.37, -2.943%); edit-delta-B/doc: 232869 → 232869 (0, 0%); retained-B: 381946 → 381946 (0, 0%); retained/text-byte: 3.729 → 3.729 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-close-multiple-minimap-on/100KiB|6 → 6|11352267 → 11175150 (-177117, -1.56%)|11012648 → 11012648 (0, 0%)|2349 → 2349 (0, 0%)|2349 → 2349|after-close-B: 76.8 → 76.8 (0, 0%); edit-delta-B/doc: 1533349 → 1533349 (0, 0%); retained-B: 2597226 → 2597226 (0, 0%); retained/text-byte: 25.36 → 25.36 (0, 0%)|retained-B≤2250752|over; retained-B 2.48 MiB > 2.15 MiB (+15%) → over; retained-B 2.48 MiB > 2.15 MiB (+15%)|已有超预算|
|BenchmarkEditorViewMemory/history-typing-minimap-off/10MiB|6 → 6|26094396 → 25514114.5 (-580281.5, -2.224%)|12451614 → 12451616 (+2, 0%)|9714 → 9714 (0, 0%)|9714 → 9714|edit-delta-B/doc: 220136 → 220136 (0, 0%); retained-B: 10326236 → 10326236 (0, 0%); retained/text-byte: 0.985 → 0.985 (0, 0%)|retained-B≤17825792|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-typing-minimap-on/10MiB|6 → 6|134066636 → 132487010.5 (-1579625.5, -1.178%)|15189772 → 15189776 (+4, 0%)|9732 → 9732 (0, 0%)|9732 → 9732|edit-delta-B/doc: 1511240 → 1511240 (0, 0%); retained-B: 7739144 → 7739144 (0, 0%); retained/text-byte: 0.738 → 0.738 (0, 0%)|retained-B≤17825792|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-replace-minimap-off/10MiB|6 → 6|173224458 → 166478396 (-6746062, -3.894%)|270094140 → 270094136 (-4, 0%)|53683 → 53683 (0, 0%)|53683 → 53683|edit-delta-B/doc: 44646560 → 44646560 (0, 0%); retained-B: 45568544 → 45568544 (0, 0%); retained/text-byte: 4.346 → 4.346 (0, 0%)|retained-B≤17825792|over; retained-B 43.5 MiB > 17 MiB (+156%) → over; retained-B 43.5 MiB > 17 MiB (+156%)|已有超预算|
|BenchmarkEditorViewMemory/history-replace-minimap-on/10MiB|6 → 6|178692802 → 173466437.5 (-5226364.5, -2.925%)|272902564 → 272902560 (-4, 0%)|53716 → 53716 (0, 0%)|53716 → 53716|edit-delta-B/doc: 45961392 → 45961392 (0, 0%); retained-B: 46940736 → 46940736 (0, 0%); retained/text-byte: 4.477 → 4.477 (0, 0%)|retained-B≤17825792|over; retained-B 44.8 MiB > 17 MiB (+163%) → over; retained-B 44.8 MiB > 17 MiB (+163%)|已有超预算|
|BenchmarkEditorViewMemory/history-branch-minimap-off/10MiB|6 → 6|94451167 → 90620889 (-3830278, -4.055%)|140887506.5 → 140887509 (+2.5, 0%)|30112 → 30112 (0, 0%)|30112 → 30112|edit-delta-B/doc: 33491728 → 33491728 (0, 0%); retained-B: 41409467 → 41409467 (0, 0%); retained/text-byte: 3.949 → 3.949 (0, 0%)|retained-B≤17825792|over; retained-B 39.5 MiB > 17 MiB (+132%) → over; retained-B 39.5 MiB > 17 MiB (+132%)|已有超预算|
|BenchmarkEditorViewMemory/history-branch-minimap-on/10MiB|6 → 6|97972770.5 → 94610291.5 (-3362479, -3.432%)|143678093 → 143678090 (-3, 0%)|30143 → 30143 (0, 0%)|30143 → 30143|edit-delta-B/doc: 34800443 → 34800443 (0, 0%); retained-B: 42775541 → 42775541 (0, 0%); retained/text-byte: 4.079 → 4.079 (0, 0%)|retained-B≤17825792|over; retained-B 40.8 MiB > 17 MiB (+140%) → over; retained-B 40.8 MiB > 17 MiB (+140%)|已有超预算|
|BenchmarkEditorViewMemory/history-undo-redo-minimap-off/10MiB|6 → 6|96381118 → 92442166.5 (-3938951.5, -4.087%)|140875285 → 140875285 (0, 0%)|30087 → 30087 (0, 0%)|30088 → 30087|edit-delta-B/doc: 44644736 → 44644736 (0, 0%); retained-B: 45566336 → 45566336 (0, 0%); retained/text-byte: 4.346 → 4.346 (0, 0%)|retained-B≤17825792|over; retained-B 43.5 MiB > 17 MiB (+156%) → over; retained-B 43.5 MiB > 17 MiB (+156%)|已有超预算|
|BenchmarkEditorViewMemory/history-undo-redo-minimap-on/10MiB|6 → 6|100903208.5 → 96819667 (-4083541.5, -4.047%)|143680628 → 143679434 (-1194, -0.001%)|30120 → 30120 (0, 0%)|30120 → 30120|edit-delta-B/doc: 45958784 → 45958187 (-597, -0.001%); retained-B: 46938128 → 46937147 (-981, -0.002%); retained/text-byte: 4.476 → 4.476 (0, 0%)|retained-B≤17825792|over; retained-B 44.8 MiB > 17 MiB (+163%) → over; retained-B 44.8 MiB > 17 MiB (+163%)|已有超预算|
|BenchmarkEditorViewMemory/history-close-multiple-minimap-off/10MiB|6 → 6|156162479 → 150630343 (-5532136, -3.543%)|228761184 → 228761180 (-4, 0%)|54786 → 54786 (0, 0%)|54805 → 54805|after-close-B: 1152 → 1152 (0, 0%); edit-delta-B/doc: 22323525 → 22323525 (0, 0%); retained-B: 30242965 → 30242965 (0, 0%); retained/text-byte: 2.884 → 2.884 (0, 0%)|retained-B≤17825792|over; retained-B 28.8 MiB > 17 MiB (+70%) → over; retained-B 28.8 MiB > 17 MiB (+70%)|已有超预算|
|BenchmarkEditorViewMemory/history-close-multiple-minimap-on/10MiB|6 → 6|160710292 → 155361719 (-5348573, -3.328%)|237051312 → 237048512 (-2800, -0.001%)|54849 → 54831 (-18, -0.033%)|54849 → 54849|after-close-B: 1152 → 1152 (0, 0%); edit-delta-B/doc: 23624005 → 23624005 (0, 0%); retained-B: 32458235 → 32458219 (-16, 0%); retained/text-byte: 3.095 → 3.095 (0, 0%)|retained-B≤17825792|over; retained-B 31 MiB > 17 MiB (+82%) → over; retained-B 31 MiB > 17 MiB (+82%)|已有超预算|
|BenchmarkEditorViewReload/go/100KiB|6 → 6|248.25 → 243.75 (-4.5, -1.813%)|229 → 229 (0, 0%)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewReload/go/10MiB|6 → 6|303.6 → 305.55 (+1.95, 0.642%)|229 → 229 (0, 0%)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewWrapSettle/100KiB|6 → 6|469268.5 → 479765.5 (+10497, 2.237%)|203684.5 → 203539.5 (-145, -0.071%)|626 → 626 (0, 0%)|627 → 626|frames: 1 → 1 (0, 0%); gc-pause-max-ns: 171479 → 206479.5 (+35000.5, 20.411%); max-cpu-ns: 667771 → 707750 (+39979, 5.987%); mutex-wait-ns: 281172 → 248684 (-32488, -11.554%); over-25ms: 0 → 0 (0, n/a); over-5ms: 0 → 0 (0, n/a); sched-wait-over-1ms: 0 → 0 (0, n/a); sched-wait-over-5ms: 0 → 0 (0, n/a); worst-cpu-ns: 667771 → 698458 (+30687, 4.595%); worst-ns: 740146 → 886854 (+146708, 19.821%)|—|none → none|worst-ns 增长；需复核|
|BenchmarkEditorViewWrapSettle/10MiB|6 → 6|34410642.5 → 33992756.5 (-417886, -1.214%)|2642933 → 2643026.5 (+93.5, 0.004%)|2194 → 2195 (+1, 0.046%)|2195 → 2208|frames: 1136 → 1125.5 (-10.5, -0.924%); gc-pause-max-ns: 0 → 0 (0, n/a); max-cpu-ns: 309875.5 → 296771 (-13104.5, -4.229%); mutex-wait-ns: 1500 → 0 (-1500, -100%); over-25ms: 0 → 0 (0, n/a); over-5ms: 0 → 0 (0, n/a); sched-wait-over-1ms: 0 → 0 (0, n/a); sched-wait-over-5ms: 0 → 0 (0, n/a); worst-cpu-ns: 300667 → 294375 (-6292, -2.093%); worst-ns: 321166.5 → 302271 (-18895.5, -5.883%)|—|none → none|分配峰值增加；需复核|
|BenchmarkEditorViewWorstFrame/open-wrap/100KiB|6 → 6|1205893.5 → 602201.5 (-603692, -50.062%)|201777.5 → 203135.5 (+1358, 0.673%)|625.5 → 626.5 (+1, 0.16%)|627 → 628|p99-ns: 6760624.5 → 527021 (-6233603.5, -92.205%); worst-ns: 9275562 → 815479.5 (-8460082.5, -91.208%)|—|none → none|分配峰值增加；需复核|
|BenchmarkEditorViewWorstFrame/open-wrap/10MiB|6 → 6|2662933 → 4848009 (+2185076, 82.055%)|285205.5 → 291243 (+6037.5, 2.117%)|616 → 618 (+2, 0.325%)|617 → 618|p99-ns: 260875 → 279666.5 (+18791.5, 7.203%); worst-ns: 260875 → 279666.5 (+18791.5, 7.203%)|—|none → none|分配峰值增加；需复核|
|BenchmarkEditorViewWorstFrame/resize-wrap/100KiB|6 → 6|291023.5 → 285092 (-5931.5, -2.038%)|655 → 655 (0, 0%)|30 → 30 (0, 0%)|30 → 30|p99-ns: 377187.5 → 365333.5 (-11854, -3.143%); worst-ns: 454770.5 → 443062.5 (-11708, -2.574%)|—|none → none|阈值内/可能波动|
|BenchmarkEditorViewWorstFrame/resize-wrap/10MiB|6 → 6|70455 → 69535 (-920, -1.306%)|623.5 → 624 (+0.5, 0.08%)|29 → 30 (+1, 3.448%)|30 → 30|p99-ns: 92333.5 → 79749.5 (-12584, -13.629%); worst-ns: 416167 → 87375 (-328792, -79.005%)|—|none → none|allocs/op 增长；需复核|
|BenchmarkEditorViewWorstFrame/jump-wrap/100KiB|6 → 6|73871.5 → 66606.5 (-7265, -9.835%)|5408 → 5379.5 (-28.5, -0.527%)|79 → 80.5 (+1.5, 1.899%)|82 → 85|p99-ns: 96667 → 86750 (-9917, -10.259%); worst-ns: 364042 → 103312.5 (-260729.5, -71.621%)|—|none → none|分配峰值增加；需复核|
|BenchmarkEditorViewWorstFrame/jump-wrap/10MiB|6 → 6|122378 → 70833 (-51545, -42.119%)|8934 → 7500.5 (-1433.5, -16.045%)|65 → 71 (+6, 9.231%)|70 → 72|p99-ns: 273375.5 → 113646 (-159729.5, -58.429%); worst-ns: 692937.5 → 335521 (-357416.5, -51.58%)|—|none → none|allocs/op 增长；分配峰值增加；需复核；耗时改善|
|BenchmarkEditorViewWorstFrame/jump/100KiB|6 → 6|120942.5 → 64245 (-56697.5, -46.88%)|2596 → 2102 (-494, -19.029%)|15 → 14 (-1, -6.667%)|17 → 15|p99-ns: 453646 → 79145.5 (-374500.5, -82.553%); worst-ns: 1525062.5 → 150959 (-1374103.5, -90.101%)|—|none → none|耗时改善|
|BenchmarkEditorViewWorstFrame/jump/10MiB|6 → 6|79835.5 → 54127.5 (-25708, -32.201%)|2980 → 2817 (-163, -5.47%)|13 → 14 (+1, 7.692%)|14 → 14|p99-ns: 169562.5 → 70062.5 (-99500, -58.68%); worst-ns: 655000 → 86875 (-568125, -86.737%)|—|none → none|耗时改善|
|BenchmarkEditorViewWorstFrame/fold/100KiB|6 → 6|60276.5 → 61305.5 (+1029, 1.707%)|4213 → 4215 (+2, 0.047%)|39.5 → 40 (+0.5, 1.266%)|40 → 43|p99-ns: 83042 → 81000 (-2042, -2.459%); worst-ns: 160583.5 → 197021 (+36437.5, 22.691%)|—|none → none|分配峰值增加；需复核|
|BenchmarkEditorViewWorstFrame/fold/10MiB|6 → 6|47242.5 → 47200.5 (-42, -0.089%)|3847.5 → 3846.5 (-1, -0.026%)|30 → 30 (0, 0%)|30 → 30|p99-ns: 75625 → 73833 (-1792, -2.37%); worst-ns: 153896 → 139771 (-14125, -9.178%)|—|none → none|阈值内/可能波动|

### workbench (36)

|场景|样本|ns/op|B/op|allocs/op|最大 allocs/op|专项指标|预算|判定|结论|
|---|---|---|---|---|---|---|---|---|---|
|BenchmarkWorkbenchStartup/welcome|6 → 6|5559934.5 → 5272463.5 (-287471, -5.17%)|2373230.5 → 2373396.5 (+166, 0.007%)|1325.5 → 1329 (+3.5, 0.264%)|1791 → 1533||ns≤50000000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkWorkbenchOpenProject/tree/1000files|6 → 6|20160677 → 16632803.5 (-3527873.5, -17.499%)|4985543 → 4966645 (-18898, -0.379%)|1886.5 → 1934.5 (+48, 2.544%)|2017 → 2076||ns≤10000000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|分配峰值增加；需复核；耗时改善|
|BenchmarkWorkbenchOpenProject/tree/20000files|6 → 6|20265568 → 19238800.5 (-1026767.5, -5.067%)|5034242 → 5087019 (+52777, 1.048%)|1950.5 → 1998.5 (+48, 2.461%)|2374 → 2120||ns≤10000000 (CPU 不符，未判); scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkWorkbenchTreeExpand/folder100/1000rows|6 → 6|2463276 → 2447117.5 (-16158.5, -0.656%)|149931 → 149513 (-418, -0.279%)|698 → 698 (0, 0%)|710 → 704||ns≤16600000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|阈值内/可能波动|
|BenchmarkWorkbenchTreeExpand/folder100/20000rows|6 → 6|2561475.5 → 2559185.5 (-2290, -0.089%)|314746.5 → 308767 (-5979.5, -1.9%)|1374 → 1353 (-21, -1.528%)|1386 → 1401||ns≤16600000 (CPU 不符，未判); scale≤1.5|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchTreeSelect/click/1000rows|6 → 6|2920805 → 2765094.5 (-155710.5, -5.331%)|161428 → 152054 (-9374, -5.807%)|800.5 → 772.5 (-28, -3.498%)|818 → 795||ns≤2000000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|阈值内/可能波动|
|BenchmarkWorkbenchTreeSelect/click/20000rows|6 → 6|3725086 → 3078041 (-647045, -17.37%)|429168 → 343026 (-86142, -20.072%)|1804 → 1524.5 (-279.5, -15.493%)|2224 → 1744||ns≤2000000 (CPU 不符，未判); scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkWorkbenchTreeScroll/wheel/1000rows|6 → 6|516513.5 → 499412.5 (-17101, -3.311%)|14155 → 14081.5 (-73.5, -0.519%)|93.5 → 91 (-2.5, -2.674%)|94 → 91||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkWorkbenchTreeScroll/wheel/20000rows|6 → 6|524830.5 → 505110 (-19720.5, -3.757%)|45476.5 → 43449.5 (-2027, -4.457%)|220.5 → 210 (-10.5, -4.762%)|235 → 225||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkWorkbenchSearch/warm/1000files|6 → 6|13775956 → 13398743.5 (-377212.5, -2.738%)|35669.5 → 35553 (-116.5, -0.327%)|321 → 315 (-6, -1.869%)|322 → 316||ns≤50000000 (CPU 不符，未判); scale≤4|unjudged → unjudged|阈值内/可能波动|
|BenchmarkWorkbenchSearch/cold/1000files|6 → 6|24332023 → 24621977 (+289954, 1.192%)|36755 → 36719 (-36, -0.098%)|339.5 → 334 (-5.5, -1.62%)|340 → 335||ns≤1000000000 (CPU 不符，未判); scale≤25|unjudged → unjudged|阈值内/可能波动|
|BenchmarkWorkbenchSearch/warm/20000files|6 → 6|78527361.5 → 79712694 (+1185332.5, 1.509%)|107405 → 106925 (-480, -0.447%)|622.5 → 621 (-1.5, -0.241%)|642 → 623||ns≤50000000 (CPU 不符，未判); scale≤4|over; scale 5.70x vs 1000files > 4x → over; scale 5.95x vs 1000files > 4x|已有超预算|
|BenchmarkWorkbenchSearch/cold/20000files|6 → 6|296863792 → 290612417 (-6251375, -2.106%)|107632 → 108256 (+624, 0.58%)|625.5 → 647 (+21.5, 3.437%)|650 → 649||ns≤1000000000 (CPU 不符，未判); scale≤25|within → within|阈值内/可能波动|
|BenchmarkWorkbenchOutputAppend/line/0lines|6 → 6|398548.5 → 397627 (-921.5, -0.231%)|9070.5 → 9071.5 (+1, 0.011%)|110 → 110 (0, 0%)|111 → 116|MB/s: 0.19 → 0.19 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤65536; scale≤1.5|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchOutputAppend/line/4000lines|6 → 6|429321 → 424677 (-4644, -1.082%)|10508 → 10505.5 (-2.5, -0.024%)|136 → 136 (0, 0%)|137 → 137|MB/s: 0.17 → 0.17 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤65536; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkWorkbenchOutputAppend/64KiB/0lines|6 → 6|3385486.5 → 3342822.5 (-42664, -1.26%)|1089159.5 → 1090283 (+1123.5, 0.103%)|2917 → 2918 (+1, 0.034%)|2919 → 2923|MB/s: 19.37 → 19.62 (+0.25, 1.291%)|ns≤8300000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|分配峰值增加；需复核|
|BenchmarkWorkbenchOutputAppend/64KiB/4000lines|6 → 6|3362240.5 → 3339640 (-22600.5, -0.672%)|1090545 → 1092121 (+1576, 0.145%)|2905.5 → 2907 (+1.5, 0.052%)|2916 → 2909|MB/s: 19.505 → 19.64 (+0.135, 0.692%)|ns≤8300000 (CPU 不符，未判); scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkWorkbenchOutputScroll/wheel/4000lines|6 → 6|414115.5 → 407280 (-6835.5, -1.651%)|7477.5 → 7437 (-40.5, -0.542%)|105 → 104.5 (-0.5, -0.476%)|105 → 105||ns≤1000000 (CPU 不符，未判); B≤65536|within → within|阈值内/可能波动|
|BenchmarkWorkbenchType/plain/100KiB|6 → 6|1258748 → 1250856.5 (-7891.5, -0.627%)|23444.5 → 22477 (-967.5, -4.127%)|157.5 → 153.5 (-4, -2.54%)|163 → 158||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|阈值内/可能波动|
|BenchmarkWorkbenchType/plain/10MiB|6 → 6|1252843 → 1229992.5 (-22850.5, -1.824%)|73868 → 71037 (-2831, -3.833%)|145.5 → 140.5 (-5, -3.436%)|149 → 151||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchType/breakpoint/100KiB|6 → 6|1273716 → 1263191.5 (-10524.5, -0.826%)|23611 → 24112.5 (+501.5, 2.124%)|163 → 167 (+4, 2.454%)|175 → 173||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|阈值内/可能波动|
|BenchmarkWorkbenchType/breakpoint/10MiB|6 → 6|1254434.5 → 1232562.5 (-21872, -1.744%)|72827 → 70893 (-1934, -2.656%)|145.5 → 144 (-1.5, -1.031%)|150 → 147||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|阈值内/可能波动|
|BenchmarkWorkbenchType/breakpointBelow/100KiB|6 → 6|1314514 → 1301699 (-12815, -0.975%)|27146.5 → 26440 (-706.5, -2.603%)|193.5 → 194 (+0.5, 0.258%)|200 → 204||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchType/breakpointBelow/10MiB|6 → 6|1291132.5 → 1269715.5 (-21417, -1.659%)|78401.5 → 73338.5 (-5063, -6.458%)|173.5 → 171.5 (-2, -1.153%)|178 → 178||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|阈值内/可能波动|
|BenchmarkWorkbenchType/breakpointEnd/100KiB|6 → 6|1287556 → 1276456.5 (-11099.5, -0.862%)|26110 → 26417.5 (+307.5, 1.178%)|187.5 → 187 (-0.5, -0.267%)|199 → 204||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchType/breakpointEnd/10MiB|6 → 6|1285323.5 → 1300227 (+14903.5, 1.16%)|78121.5 → 79932 (+1810.5, 2.318%)|176 → 174 (-2, -1.136%)|177 → 178||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchTypeLayers/window/100KiB|6 → 6|101709 → 101773 (+64, 0.063%)|4106.5 → 4108.5 (+2, 0.049%)|30.5 → 31 (+0.5, 1.639%)|31 → 59|dispatch-ns/op: 6499.5 → 6695.5 (+196, 3.016%); hits/frame: 1 → 1 (0, 0%); late-ns/op: 40.83 → 49.25 (+8.42, 20.622%); late-paints/op: 0 → 0 (0, n/a); p95-ns: 109583 → 111687.5 (+2104.5, 1.92%); paint-ns/op: 72508.5 → 72831.5 (+323, 0.445%); paints/op: 1 → 1 (0, 0%); publish-ns/op: 22566.5 → 22132.5 (-434, -1.923%); rects/frame: 5 → 5 (0, 0%); texts/frame: 72 → 72 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchTypeLayers/window/10MiB|6 → 6|84263.5 → 85839 (+1575.5, 1.87%)|4012 → 4027 (+15, 0.374%)|23.5 → 23.5 (0, 0%)|24 → 24|dispatch-ns/op: 9177 → 9632.5 (+455.5, 4.963%); hits/frame: 1 → 1 (0, 0%); late-ns/op: 41.4 → 41.81 (+0.41, 0.99%); late-paints/op: 0 → 0 (0, n/a); p95-ns: 97146 → 101624.5 (+4478.5, 4.61%); paint-ns/op: 51847.5 → 53174 (+1326.5, 2.558%); paints/op: 1 → 1 (0, 0%); publish-ns/op: 23093 → 22826 (-267, -1.156%); rects/frame: 5 → 5 (0, 0%); texts/frame: 72 → 72 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|阈值内/可能波动|
|BenchmarkWorkbenchTypeLayers/workbench/100KiB|6 → 6|1317853 → 1252442.5 (-65410.5, -4.963%)|18774.5 → 19512.5 (+738, 3.931%)|168 → 161 (-7, -4.167%)|174 → 171|dispatch-ns/op: 14350.5 → 12064.5 (-2286, -15.93%); hits/frame: 55 → 55 (0, 0%); late-ns/op: 383280 → 339991 (-43289, -11.294%); late-paints/op: 0.919 → 0.829 (-0.09, -9.78%); p95-ns: 969583.5 → 949583 (-20000.5, -2.063%); paint-ns/op: 699515.5 → 692543 (-6972.5, -0.997%); paints/op: 1.019 → 1.02 (+0.001, 0.049%); publish-ns/op: 214316 → 209431.5 (-4884.5, -2.279%); rects/frame: 40 → 40 (0, 0%); texts/frame: 80 → 80 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|阈值内/可能波动|
|BenchmarkWorkbenchTypeLayers/workbench/10MiB|6 → 6|1260263.5 → 1239530 (-20733.5, -1.645%)|40131.5 → 65703.5 (+25572, 63.721%)|145 → 145.5 (+0.5, 0.345%)|149 → 151|dispatch-ns/op: 15251.5 → 14760 (-491.5, -3.223%); hits/frame: 55 → 55 (0, 0%); late-ns/op: 355678 → 345385.5 (-10292.5, -2.894%); late-paints/op: 0.845 → 0.853 (+0.008, 0.929%); p95-ns: 938000 → 916604 (-21396, -2.281%); paint-ns/op: 680400 → 675717 (-4683, -0.688%); paints/op: 1.005 → 1.012 (+0.008, 0.746%); publish-ns/op: 208264.5 → 207721.5 (-543, -0.261%); rects/frame: 40.5 → 41 (+0.5, 1.235%); texts/frame: 80 → 80 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchTypeLayers/console/100KiB|6 → 6|1314991 → 1258697 (-56294, -4.281%)|21424.5 → 20956.5 (-468, -2.184%)|274 → 265 (-9, -3.285%)|279 → 269|dispatch-ns/op: 12410 → 12138.5 (-271.5, -2.188%); hits/frame: 68 → 68 (0, 0%); late-ns/op: 467128.5 → 417216 (-49912.5, -10.685%); late-paints/op: 0.883 → 0.812 (-0.071, -8.025%); p95-ns: 874041.5 → 855125.5 (-18916, -2.164%); paint-ns/op: 584851 → 576142.5 (-8708.5, -1.489%); paints/op: 1.005 → 1.005 (0, 0%); publish-ns/op: 248757.5 → 247648 (-1109.5, -0.446%); rects/frame: 38 → 38 (0, 0%); texts/frame: 72 → 72 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|阈值内/可能波动|
|BenchmarkWorkbenchTypeLayers/console/10MiB|6 → 6|1269747.5 → 1263050.5 (-6697, -0.527%)|18861.5 → 18931.5 (+70, 0.371%)|249 → 250.5 (+1.5, 0.602%)|252 → 263|dispatch-ns/op: 13426.5 → 12845 (-581.5, -4.331%); hits/frame: 68 → 68 (0, 0%); late-ns/op: 443879.5 → 447843.5 (+3964, 0.893%); late-paints/op: 0.864 → 0.876 (+0.012, 1.342%); p95-ns: 858562 → 836792 (-21770, -2.536%); paint-ns/op: 561761 → 556152 (-5609, -0.998%); paints/op: 1.005 → 1.002 (-0.002, -0.249%); publish-ns/op: 247064.5 → 245604.5 (-1460, -0.591%); rects/frame: 38 → 38 (0, 0%); texts/frame: 72 → 72 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchTypeLayers/output/100KiB|6 → 6|1329066 → 1293668 (-35398, -2.663%)|25316.5 → 25005.5 (-311, -1.228%)|305.5 → 298 (-7.5, -2.455%)|312 → 306|dispatch-ns/op: 11491 → 11409.5 (-81.5, -0.709%); hits/frame: 68 → 68 (0, 0%); late-ns/op: 446394 → 420766 (-25628, -5.741%); late-paints/op: 0.86 → 0.817 (-0.043, -5%); p95-ns: 871146 → 849917 (-21229, -2.437%); paint-ns/op: 579576.5 → 577040 (-2536.5, -0.438%); paints/op: 1.006 → 1.01 (+0.004, 0.448%); publish-ns/op: 247834.5 → 246574.5 (-1260, -0.508%); rects/frame: 38.5 → 38 (-0.5, -1.299%); texts/frame: 72 → 72 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|阈值内/可能波动|
|BenchmarkWorkbenchTypeLayers/output/10MiB|6 → 6|1287758 → 1269409.5 (-18348.5, -1.425%)|22584 → 22346.5 (-237.5, -1.052%)|278.5 → 274.5 (-4, -1.436%)|296 → 291|dispatch-ns/op: 13225.5 → 12733 (-492.5, -3.724%); hits/frame: 68 → 68 (0, 0%); late-ns/op: 435653 → 415621.5 (-20031.5, -4.598%); late-paints/op: 0.849 → 0.816 (-0.034, -3.944%); p95-ns: 850021 → 831417 (-18604, -2.189%); paint-ns/op: 559787.5 → 555937 (-3850.5, -0.688%); paints/op: 1.002 → 1.005 (+0.002, 0.249%); publish-ns/op: 246015.5 → 244654 (-1361.5, -0.553%); rects/frame: 39 → 38.5 (-0.5, -1.282%); texts/frame: 72 → 72 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|阈值内/可能波动|
|BenchmarkWorkbenchAgentStream/delta/10turns|6 → 6|681760.5 → 673366.5 (-8394, -1.231%)|43832 → 43763.5 (-68.5, -0.156%)|230.5 → 231 (+0.5, 0.217%)|231 → 231||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkWorkbenchAgentStream/delta/400turns|6 → 6|789288 → 780430 (-8858, -1.122%)|105643 → 105688 (+45, 0.043%)|463 → 463 (0, 0%)|463 → 463||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤1.5|within → within|阈值内/可能波动|

### special (28)

|场景|样本|ns/op|B/op|allocs/op|最大 allocs/op|专项指标|预算|判定|结论|
|---|---|---|---|---|---|---|---|---|---|
|BenchmarkOpenProjectWithSyntheticBuildBackend|6 → 6|21042979 → 20236142.5 (-806836.5, -3.834%)|5705664.5 → 5579760 (-125904.5, -2.207%)|3978.5 → 3906 (-72.5, -1.822%)|12168 → 4506||—|none → none|阈值内/可能波动|
|BenchmarkProjectTreeFirstExpand500|6 → 6|10007325.5 → 9236835.5 (-770490, -7.699%)|16328349.5 → 15362454 (-965895.5, -5.915%)|3907.5 → 3948 (+40.5, 1.036%)|3958 → 4004||—|none → none|分配峰值增加；需复核|
|BenchmarkProjectTreeResize1000|6 → 6|632937.5 → 630131 (-2806.5, -0.443%)|10306.5 → 10514.5 (+208, 2.018%)|86 → 86 (0, 0%)|86 → 87||—|none → none|分配峰值增加；需复核|
|BenchmarkGitPanels/CommitPaint/1000changes|6 → 6|471725.5 → 468235.5 (-3490, -0.74%)|7056 → 7056 (0, 0%)|131 → 131 (0, 0%)|131 → 131||—|none → none|阈值内/可能波动|
|BenchmarkGitPanels/CommitScroll/1000changes|6 → 6|561734.5 → 557102.5 (-4632, -0.825%)|11167 → 11172 (+5, 0.045%)|138.5 → 139 (+0.5, 0.361%)|139 → 139||—|none → none|阈值内/可能波动|
|BenchmarkGitPanels/DiffPaint/5000lines|6 → 6|758871.5 → 751855 (-7016.5, -0.925%)|7616 → 7616 (0, 0%)|155 → 155 (0, 0%)|155 → 155||—|none → none|阈值内/可能波动|
|BenchmarkGitPanels/DiffScroll/5000lines|6 → 6|821363.5 → 816276 (-5087.5, -0.619%)|8112 → 8112 (0, 0%)|157 → 157 (0, 0%)|157 → 157||—|none → none|阈值内/可能波动|
|BenchmarkVcsChangeLists/Paint/1000changes|6 → 6|468196 → 465656.5 (-2539.5, -0.542%)|4432 → 4432 (0, 0%)|79 → 79 (0, 0%)|79 → 84||—|none → none|分配峰值增加；需复核|
|BenchmarkVcsChangeLists/Scroll/1000changes|6 → 6|553767.5 → 553024 (-743.5, -0.134%)|11687.5 → 11692 (+4.5, 0.039%)|91 → 91 (0, 0%)|91 → 91||—|none → none|阈值内/可能波动|
|BenchmarkGitLogAppend100/Projection/1000|6 → 6|9328266.5 → 9189331 (-138935.5, -1.489%)|2456134.5 → 2459772 (+3637.5, 0.148%)|12061 → 12060.5 (-0.5, -0.004%)|12062 → 12062||—|none → none|阈值内/可能波动|
|BenchmarkGitLogAppend100/Page/1000|6 → 6|9617747.5 → 9377453.5 (-240294, -2.498%)|2853466 → 2807938.5 (-45527.5, -1.596%)|12253 → 12249.5 (-3.5, -0.029%)|12255 → 12255|publish-ns/op: 5242 → 4480 (-762, -14.536%)|—|none → none|阈值内/可能波动|
|BenchmarkGitLogAppend100/Projection/5000|6 → 6|44380666.5 → 43474062.5 (-906604, -2.043%)|12733764.5 → 13126398 (+392633.5, 3.083%)|55718 → 55725 (+7, 0.013%)|55725 → 55738||—|none → none|分配峰值增加；需复核|
|BenchmarkGitLogAppend100/Page/5000|6 → 6|45100233.5 → 44277654 (-822579.5, -1.824%)|14345030 → 13696523 (-648507, -4.521%)|55811.5 → 55805.5 (-6, -0.011%)|55818 → 55813|publish-ns/op: 9466.5 → 5941.5 (-3525, -37.237%)|—|none → none|阈值内/可能波动|
|BenchmarkGitLogAppend100/Projection/10000|6 → 6|89593395.5 → 85515423.5 (-4077972, -4.552%)|29058730 → 29058794 (+64, 0%)|110345 → 110346 (+1, 0.001%)|110348 → 110346||—|none → none|阈值内/可能波动|
|BenchmarkGitLogAppend100/Page/10000|6 → 6|90488333.5 → 87808076.5 (-2680257, -2.962%)|32584877 → 31479456 (-1105421, -3.392%)|110477.5 → 110473 (-4.5, -0.004%)|110491 → 110487|publish-ns/op: 10486 → 7687 (-2799, -26.693%)|—|none → none|阈值内/可能波动|
|BenchmarkGitLogSteady/Rows10k/query=|6 → 6|42.085 → 42.295 (+0.21, 0.499%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkGitLogSteady/Rows10k/query=topic09|6 → 6|42.55 → 42.67 (+0.12, 0.282%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkGitLogSteady/Selection10k|6 → 6|383.45 → 386.95 (+3.5, 0.913%)|272 → 272 (0, 0%)|2 → 2 (0, 0%)|2 → 2||—|none → none|阈值内/可能波动|
|BenchmarkGitLogSteady/Paint10kRefs50kCommits|6 → 6|589005 → 584284 (-4721, -0.802%)|6152.5 → 6164.5 (+12, 0.195%)|86 → 86 (0, 0%)|86 → 87||—|none → none|分配峰值增加；需复核|
|BenchmarkLargeDocumentWindow/wheel/10MiB|6 → 6|551771.5 → 544919 (-6852.5, -1.242%)|3052 → 3225.5 (+173.5, 5.685%)|58 → 58 (0, 0%)|104 → 111|p99-ns: 585645.5 → 768771 (+183125.5, 31.269%); worst-ns: 783062 → 943771 (+160709, 20.523%)|—|none → none|分配峰值增加；需复核|
|BenchmarkLargeDocumentWindow/fling/10MiB|6 → 6|1720825.5 → 1714087.5 (-6738, -0.392%)|11345 → 11345 (0, 0%)|171 → 171 (0, 0%)|171 → 171|p99-ns: 1896333 → 1993375 (+97042, 5.117%); worst-ns: 1940604 → 2143166.5 (+202562.5, 10.438%)|—|none → none|阈值内/可能波动|
|BenchmarkMarkdownEditing/selection/5actions|6 → 6|1242787 → 1226248.5 (-16538.5, -1.331%)|67485 → 67479 (-6, -0.009%)|258 → 258 (0, 0%)|260 → 259||—|none → none|阈值内/可能波动|
|BenchmarkMarkdownEditing/slashInput/6headings|6 → 6|1214368.5 → 1210913.5 (-3455, -0.285%)|19811.5 → 19815 (+3.5, 0.018%)|276 → 276 (0, 0%)|277 → 277||—|none → none|阈值内/可能波动|
|BenchmarkMarkdownEditing/slashPaint/13items|6 → 6|439976 → 438893 (-1083, -0.246%)|2942 → 2943 (+1, 0.034%)|73 → 73 (0, 0%)|73 → 73||—|none → none|阈值内/可能波动|
|BenchmarkPluginProcessView/Paint/1000rows|6 → 6|311501 → 308943 (-2558, -0.821%)|2112 → 2112 (0, 0%)|43 → 43 (0, 0%)|43 → 43||—|none → none|阈值内/可能波动|
|BenchmarkChromeEditorScroll/default|6 → 6|878898 → 789383 (-89515, -10.185%)|11874 → 14969.5 (+3095.5, 26.07%)|104 → 91.5 (-12.5, -12.019%)|113 → 106||—|none → none|阈值内/可能波动|
|BenchmarkChromeEditorScroll/rebound|6 → 6|849472.5 → 819970 (-29502.5, -3.473%)|21676 → 16745 (-4931, -22.749%)|101 → 98.5 (-2.5, -2.475%)|136 → 105||—|none → none|阈值内/可能波动|
|BenchmarkChromeTooltips|6 → 6|66.03 → 67.19 (+1.16, 1.757%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|

### encoding (9)

|场景|样本|ns/op|B/op|allocs/op|最大 allocs/op|专项指标|预算|判定|结论|
|---|---|---|---|---|---|---|---|---|---|
|BenchmarkLargeDocumentEncoding/read/gbk/64MiB|6 → 6|637826375 → 632654771 (-5171604, -0.811%)|386889376 → 386886792 (-2584, -0.001%)|40131 → 40133.5 (+2.5, 0.006%)|41265 → 41266|MB/s: 97.37 → 98.165 (+0.795, 0.816%)|—|none → none|分配峰值增加；需复核|
|BenchmarkLargeDocumentEncoding/firstFrame/gbk/64MiB|6 → 6|660617937 → 656045041.5 (-4572895.5, -0.692%)|401445816 → 401911160 (+465344, 0.116%)|46935 → 48176.5 (+1241.5, 2.645%)|48380 → 49025|MB/s: 94.01 → 94.665 (+0.655, 0.697%)|—|none → none|分配峰值增加；需复核|
|BenchmarkLargeDocumentEncoding/write/gbk/64MiB|6 → 6|2778147562.5 → 2764080916.5 (-14066646, -0.506%)|352928832 → 350546928 (-2381904, -0.675%)|1447 → 1447 (0, 0%)|1468 → 1458|MB/s: 22.355 → 22.47 (+0.115, 0.514%)|—|none → none|阈值内/可能波动|
|BenchmarkLargeDocumentEncoding/read/utf-16le/64MiB|6 → 6|784834604 → 782004792 (-2829812, -0.361%)|527339936 → 528041016 (+701080, 0.133%)|41304.5 → 41307.5 (+3, 0.007%)|41329 → 41318|MB/s: 145.505 → 146.035 (+0.53, 0.364%)|—|none → none|阈值内/可能波动|
|BenchmarkLargeDocumentEncoding/firstFrame/utf-16le/64MiB|6 → 6|810501354 → 799573062.5 (-10928291.5, -1.348%)|542342880 → 541521776 (-821104, -0.151%)|49437.5 → 48892 (-545.5, -1.103%)|50084 → 50844|MB/s: 140.9 → 142.825 (+1.925, 1.366%)|—|none → none|分配峰值增加；需复核|
|BenchmarkLargeDocumentEncoding/write/utf-16le/64MiB|6 → 6|908446542 → 918268646 (+9822104, 1.081%)|471571320 → 471576336 (+5016, 0.001%)|1447 → 1453 (+6, 0.415%)|1456 → 1474|MB/s: 125.705 → 124.36 (-1.345, -1.07%)|—|none → none|分配峰值增加；需复核|
|BenchmarkLargeDocumentEncoding/read/utf-8-bom/64MiB|6 → 6|120018375 → 123721333.5 (+3702958.5, 3.085%)|85072216 → 85072072 (-144, 0%)|38772 → 38765 (-7, -0.018%)|38776 → 38773|MB/s: 559.16 → 542.505 (-16.655, -2.979%)|—|none → none|阈值内/可能波动|
|BenchmarkLargeDocumentEncoding/firstFrame/utf-8-bom/64MiB|6 → 6|146115270.5 → 136706375 (-9408895.5, -6.439%)|94967668 → 94916616 (-51052, -0.054%)|45470 → 45380.5 (-89.5, -0.197%)|45733 → 45445|MB/s: 459.285 → 490.94 (+31.655, 6.892%)|—|none → none|阈值内/可能波动|
|BenchmarkLargeDocumentEncoding/write/utf-8-bom/64MiB|6 → 6|57172937.5 → 56898604 (-274333.5, -0.48%)|9089984 → 7895048 (-1194936, -13.146%)|110 → 100.5 (-9.5, -8.636%)|118 → 118|MB/s: 1173.795 → 1179.445 (+5.65, 0.481%)|—|none → none|阈值内/可能波动|

### modules (61)

|场景|样本|ns/op|B/op|allocs/op|最大 allocs/op|专项指标|预算|判定|结论|
|---|---|---|---|---|---|---|---|---|---|
|BenchmarkDocBlockPaint|6 → 6|19621 → 19487.5 (-133.5, -0.68%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkDocBlockScroll|6 → 6|19700 → 19533.5 (-166.5, -0.845%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkTableScroll|6 → 6|373546 → 372460.5 (-1085.5, -0.291%)|9369.5 → 9366.5 (-3, -0.032%)|231 → 231 (0, 0%)|231 → 231||—|none → none|阈值内/可能波动|
|BenchmarkTableKeyDown|6 → 6|728762.5 → 727236 (-1526.5, -0.209%)|21474.5 → 21474.5 (0, 0%)|605 → 605 (0, 0%)|605 → 605||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/GitStatus/2000files|6 → 6|20935907 → 18120444 (-2815463, -13.448%)|106600 → 105788 (-812, -0.762%)|190.5 → 183.5 (-7, -3.675%)|208 → 207||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/GitDiff/2000lines|6 → 6|24707308 → 21065371.5 (-3641936.5, -14.74%)|2027688.5 → 2027040 (-648.5, -0.032%)|12789 → 12783.5 (-5.5, -0.043%)|12838 → 12821||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/GitHistoryPage/100|6 → 6|16971386.5 → 15861756 (-1109630.5, -6.538%)|118040 → 118181.5 (+141.5, 0.12%)|466.5 → 468 (+1.5, 0.322%)|477 → 480||—|none → none|分配峰值增加；需复核|
|BenchmarkCoreCommand/GitCommitFiles|6 → 6|15431397.5 → 11481420.5 (-3949977, -25.597%)|1921 → 1577.5 (-343.5, -17.881%)|20 → 19 (-1, -5%)|23 → 22||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/GitReferences/100|6 → 6|65894948 → 61852797 (-4042151, -6.134%)|69272 → 70604 (+1332, 1.923%)|242 → 245 (+3, 1.24%)|284 → 271||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/GitBlame/2000lines|6 → 6|76791951.5 → 83645069.5 (+6853118, 8.924%)|798649 → 797433 (-1216, -0.152%)|46 → 42.5 (-3.5, -7.609%)|71 → 64||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/GitGraph/5000|6 → 6|40190196.5 → 39469892.5 (-720304, -1.792%)|11629989 → 12063594 (+433605, 3.728%)|49600.5 → 49598 (-2.5, -0.005%)|49660 → 49674||—|none → none|分配峰值增加；需复核|
|BenchmarkCoreCommand/ListDirectories/2000files|6 → 6|22256400.5 → 21913794 (-342606.5, -1.539%)|877226 → 877226.5 (+0.5, 0%)|4233 → 4233 (0, 0%)|4248 → 4248||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/ReadFile/2000lines|6 → 6|376925 → 373469 (-3456, -0.917%)|95630.5 → 95641.5 (+11, 0.012%)|22 → 22 (0, 0%)|22 → 22||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/ProjectTreeRows/20000|6 → 6|15937728 → 15382989.5 (-554738.5, -3.481%)|6317760.5 → 6089756 (-228004.5, -3.609%)|126 → 120 (-6, -4.762%)|134 → 135||—|none → none|分配峰值增加；需复核|
|BenchmarkCoreCommand/MarkdownEditPlan|6 → 6|14588.5 → 14161 (-427.5, -2.93%)|1657.5 → 1658 (+0.5, 0.03%)|20 → 20 (0, 0%)|20 → 20||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/MarkdownOutline/500|6 → 6|4397663.5 → 4358528.5 (-39135, -0.89%)|601407 → 602272.5 (+865.5, 0.144%)|531 → 532 (+1, 0.188%)|535 → 535||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/ClassifyNavigationTarget|6 → 6|12736 → 12121.5 (-614.5, -4.825%)|1657 → 1656.5 (-0.5, -0.03%)|18 → 18 (0, 0%)|18 → 18||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/HoverDoc|6 → 6|435630 → 434196.5 (-1433.5, -0.329%)|93280 → 93293 (+13, 0.014%)|283 → 283 (0, 0%)|284 → 284||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/MergeCompletions/4000|6 → 6|616533 → 614856.5 (-1676.5, -0.272%)|218716.5 → 220882 (+2165.5, 0.99%)|36 → 36 (0, 0%)|37 → 37||—|none → none|阈值内/可能波动|
|BenchmarkCoreToggleLineComment/100KiB|6 → 6|495673 → 494549.5 (-1123.5, -0.227%)|243798 → 248845 (+5047, 2.07%)|15 → 15 (0, 0%)|15 → 15|MB/s: 206.61 → 207.075 (+0.465, 0.225%)|—|none → none|阈值内/可能波动|
|BenchmarkCoreToggleLineComment/1MiB|6 → 6|5219670 → 5087841.5 (-131828.5, -2.526%)|2762711.5 → 2594202 (-168509.5, -6.099%)|21 → 20 (-1, -4.762%)|22 → 22|MB/s: 200.9 → 206.095 (+5.195, 2.586%)|—|none → none|阈值内/可能波动|
|BenchmarkCoreToggleLineComment/8MiB|6 → 6|48109396 → 45031771 (-3077625, -6.397%)|22100406 → 22099875 (-531, -0.002%)|23 → 22.5 (-0.5, -2.174%)|34 → 31|MB/s: 174.365 → 186.285 (+11.92, 6.836%)|—|none → none|阈值内/可能波动|
|BenchmarkOutputEncodingBridge/ascii/4096/text|6 → 6|5766022.5 → 5637077.5 (-128945, -2.236%)|1924098.5 → 1924160 (+61.5, 0.003%)|1523 → 1523.5 (+0.5, 0.033%)|1528 → 1530|MB/s: 45.47 → 46.51 (+1.04, 2.287%)|—|none → none|分配峰值增加；需复核|
|BenchmarkOutputEncodingBridge/ascii/4096/bytes|6 → 6|6767268.5 → 6643284 (-123984.5, -1.832%)|2634642 → 2634899.5 (+257.5, 0.01%)|1660.5 → 1661 (+0.5, 0.03%)|1663 → 1666|MB/s: 38.745 → 39.47 (+0.725, 1.871%)|—|none → none|分配峰值增加；需复核|
|BenchmarkOutputEncodingBridge/ascii/32768/text|6 → 6|5018333 → 4989494.5 (-28838.5, -0.575%)|1991525 → 1990979 (-546, -0.027%)|243 → 242 (-1, -0.412%)|253 → 247|MB/s: 52.25 → 52.55 (+0.3, 0.574%)|—|none → none|阈值内/可能波动|
|BenchmarkOutputEncodingBridge/ascii/32768/bytes|6 → 6|5931902 → 5862206.5 (-69695.5, -1.175%)|2657124 → 2659350 (+2226, 0.084%)|266.5 → 267.5 (+1, 0.375%)|268 → 270|MB/s: 44.205 → 44.725 (+0.52, 1.176%)|—|none → none|分配峰值增加；需复核|
|BenchmarkOutputEncodingBridge/utf8/4096/text|6 → 6|6410734 → 6217589.5 (-193144.5, -3.013%)|1930685.5 → 1930649 (-36.5, -0.002%)|1514 → 1514 (0, 0%)|1516 → 1515|MB/s: 40.9 → 42.17 (+1.27, 3.105%)|—|none → none|阈值内/可能波动|
|BenchmarkOutputEncodingBridge/utf8/4096/bytes|6 → 6|7276444.5 → 7239340.5 (-37104, -0.51%)|2646855 → 2646891 (+36, 0.001%)|1648.5 → 1648.5 (0, 0%)|1651 → 1650|MB/s: 36.035 → 36.22 (+0.185, 0.513%)|—|none → none|阈值内/可能波动|
|BenchmarkOutputEncodingBridge/utf8/32768/text|6 → 6|5740195 → 5635176.5 (-105018.5, -1.83%)|1991881.5 → 1995675 (+3793.5, 0.19%)|244.5 → 244.5 (0, 0%)|258 → 247|MB/s: 45.68 → 46.53 (+0.85, 1.861%)|—|none → none|阈值内/可能波动|
|BenchmarkOutputEncodingBridge/utf8/32768/bytes|6 → 6|6509161.5 → 6395102.5 (-114059, -1.752%)|2657853.5 → 2660237 (+2383.5, 0.09%)|269 → 268 (-1, -0.372%)|271 → 269|MB/s: 40.28 → 41.005 (+0.725, 1.8%)|—|none → none|阈值内/可能波动|
|BenchmarkOutputEncodingBridge/mixed-1pct-gbk/4096/bytes|6 → 6|7177037 → 7229667.5 (+52630.5, 0.733%)|2651502 → 2651816 (+314, 0.012%)|1647.5 → 1650 (+2.5, 0.152%)|1650 → 1651|MB/s: 36.53 → 36.26 (-0.27, -0.739%)|—|none → none|分配峰值增加；需复核|
|BenchmarkOutputEncodingBridge/mixed-1pct-gbk/32768/bytes|6 → 6|6477814.5 → 6340262 (-137552.5, -2.123%)|2659507.5 → 2659163 (-344.5, -0.013%)|266.5 → 266.5 (0, 0%)|267 → 276|MB/s: 40.47 → 41.345 (+0.875, 2.162%)|—|none → none|分配峰值增加；需复核|
|BenchmarkOutputEncodingBridge/gbk/4096/bytes|6 → 6|7780177.5 → 7499062.5 (-281115, -3.613%)|2693751.5 → 2693508.5 (-243, -0.009%)|1656 → 1655.5 (-0.5, -0.03%)|1657 → 1658|MB/s: 33.7 → 34.965 (+1.265, 3.754%)|—|none → none|分配峰值增加；需复核|
|BenchmarkOutputEncodingBridge/gbk/32768/bytes|6 → 6|7087625 → 6760109 (-327516, -4.621%)|2658616.5 → 2657846.5 (-770, -0.029%)|265 → 264 (-1, -0.377%)|267 → 268|MB/s: 37 → 38.79 (+1.79, 4.838%)|—|none → none|分配峰值增加；需复核|
|BenchmarkRankNamesMarketplace1000|6 → 6|4384852 → 4356239.5 (-28612.5, -0.653%)|369611.5 → 374276.5 (+4665, 1.262%)|30.5 → 30.5 (0, 0%)|31 → 33||—|none → none|分配峰值增加；需复核|
|BenchmarkEverywhereSearchIndex/warm|6 → 6|12536797 → 11088846.5 (-1447950.5, -11.55%)|40969 → 40942 (-27, -0.066%)|136.5 → 136 (-0.5, -0.366%)|138 → 138||—|none → none|阈值内/可能波动|
|BenchmarkEverywhereSearchIndex/rebuild|6 → 6|36187388.5 → 29077076.5 (-7110312, -19.649%)|42223.5 → 42615 (+391.5, 0.927%)|153 → 156 (+3, 1.961%)|157 → 157||—|none → none|耗时改善|
|BenchmarkWorkspaceSearchIndex/warm|6 → 6|8234119.5 → 8254367 (+20247.5, 0.246%)|141060 → 141223 (+163, 0.116%)|346 → 347.5 (+1.5, 0.434%)|350 → 350||—|none → none|阈值内/可能波动|
|BenchmarkWorkspaceSearchIndex/rebuild|6 → 6|70475291.5 → 68793347.5 (-1681944, -2.387%)|143055.5 → 144362 (+1306.5, 0.913%)|374 → 391 (+17, 4.545%)|396 → 391||—|none → none|阈值内/可能波动|
|BenchmarkTokenizeJava|6 → 6|1248650 → 1193928 (-54722, -4.382%)|14219.5 → 13847 (-372.5, -2.62%)|167.5 → 163 (-4.5, -2.687%)|171 → 168|ns/line: 12872.5 → 12308.5 (-564, -4.381%)|—|none → none|阈值内/可能波动|
|BenchmarkHighlighterLine|6 → 6|31.19 → 30.585 (-0.605, -1.94%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkHighlighterTypeLetter|6 → 6|431119.5 → 426849.5 (-4270, -0.99%)|5206.5 → 5199.5 (-7, -0.134%)|58 → 58 (0, 0%)|58 → 58||—|none → none|阈值内/可能波动|
|BenchmarkHighlighterKeystroke|6 → 6|2070 → 2040 (-30, -1.449%)|1824 → 1824 (0, 0%)|6 → 6 (0, 0%)|6 → 6||—|none → none|阈值内/可能波动|
|BenchmarkSettingsInstalledIconReopen|6 → 6|1077811.5 → 1074182 (-3629.5, -0.337%)|2922713 → 2922713 (0, 0%)|128 → 128 (0, 0%)|128 → 128|icon-reads/op: 0 → 0 (0, n/a)|—|none → none|阈值内/可能波动|
|BenchmarkSettingsPagePaint/general|6 → 6|155990.5 → 154453.5 (-1537, -0.985%)|1011.5 → 1014.5 (+3, 0.297%)|6 → 6 (0, 0%)|6 → 6||—|none → none|阈值内/可能波动|
|BenchmarkSettingsPagePaint/editor|6 → 6|210803.5 → 209047.5 (-1756, -0.833%)|1686 → 1682 (-4, -0.237%)|7 → 7 (0, 0%)|7 → 7||—|none → none|阈值内/可能波动|
|BenchmarkSettingsPagePaint/fonts|6 → 6|278369.5 → 277750 (-619.5, -0.223%)|11210.5 → 11179 (-31.5, -0.281%)|144 → 144 (0, 0%)|144 → 144||—|none → none|阈值内/可能波动|
|BenchmarkSettingsPagePaint/keymap|6 → 6|384383.5 → 376261 (-8122.5, -2.113%)|24264 → 24264 (0, 0%)|232 → 232 (0, 0%)|232 → 232||—|none → none|阈值内/可能波动|
|BenchmarkSettingsPagePaint/plugins|6 → 6|362852.5 → 359350 (-3502.5, -0.965%)|48057 → 48056 (-1, -0.002%)|68 → 68 (0, 0%)|68 → 68||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeView/Open/inside/2000rows|6 → 6|3679049.5 → 3768878.5 (+89829, 2.442%)|305170 → 305214.5 (+44.5, 0.015%)|863 → 862.5 (-0.5, -0.058%)|863 → 863||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeView/Paint/inside/2000rows|6 → 6|151145.5 → 149868.5 (-1277, -0.845%)|20502 → 20501.5 (-0.5, -0.002%)|455 → 455 (0, 0%)|455 → 455||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeView/Scroll/inside/2000rows|6 → 6|368621 → 321068 (-47553, -12.9%)|46681.5 → 43593.5 (-3088, -6.615%)|1068.5 → 998.5 (-70, -6.551%)|1074 → 1035||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeView/Key/inside/2000rows|6 → 6|200727 → 202185.5 (+1458.5, 0.727%)|260715 → 260715.5 (+0.5, 0%)|484 → 484 (0, 0%)|485 → 485||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeView/Open/process/2000rows|6 → 6|14327397.5 → 14193330.5 (-134067, -0.936%)|568353.5 → 568497.5 (+144, 0.025%)|1505 → 1505 (0, 0%)|1515 → 1511||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeView/Paint/process/2000rows|6 → 6|170117 → 166584.5 (-3532.5, -2.077%)|22543.5 → 22543 (-0.5, -0.002%)|460 → 460 (0, 0%)|460 → 460||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeView/Scroll/process/2000rows|6 → 6|417042.5 → 416228 (-814.5, -0.195%)|64446 → 64506.5 (+60.5, 0.094%)|1086 → 1086 (0, 0%)|1086 → 1086||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeView/Key/process/2000rows|6 → 6|521947 → 527124 (+5177, 0.992%)|295548 → 295548 (0, 0%)|935 → 935 (0, 0%)|935 → 935||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeControls/Tree/inside|6 → 6|105911.5 → 106080.5 (+169, 0.16%)|71571.5 → 71572.5 (+1, 0.001%)|169 → 169 (0, 0%)|169 → 169||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeControls/Tree/process|6 → 6|165624 → 167664.5 (+2040.5, 1.232%)|74104 → 74107.5 (+3.5, 0.005%)|183 → 183 (0, 0%)|183 → 183||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeControls/Table/inside|6 → 6|127157.5 → 126235 (-922.5, -0.725%)|93009.5 → 93010.5 (+1, 0.001%)|360 → 360 (0, 0%)|360 → 360||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeControls/Table/process|6 → 6|193711 → 193338.5 (-372.5, -0.192%)|94717.5 → 94719.5 (+2, 0.002%)|341 → 341 (0, 0%)|341 → 341||—|none → none|阈值内/可能波动|

### agentManager (5)

|场景|样本|ns/op|B/op|allocs/op|最大 allocs/op|专项指标|预算|判定|结论|
|---|---|---|---|---|---|---|---|---|---|
|BenchmarkAIWindowPagePaint/sessions|6 → 6|1093158 → 1096643 (+3485, 0.319%)|523096 → 523096 (0, 0%)|6142 → 6142 (0, 0%)|6142 → 6142||—|none → none|阈值内/可能波动|
|BenchmarkAIWindowPagePaint/library|6 → 6|318065 → 319248.5 (+1183.5, 0.372%)|5112 → 5112 (0, 0%)|48 → 48 (0, 0%)|48 → 48||—|none → none|阈值内/可能波动|
|BenchmarkAIWindowPagePaint/usage|6 → 6|648371.5 → 648480 (+108.5, 0.017%)|21016 → 21016 (0, 0%)|393 → 393 (0, 0%)|393 → 393||—|none → none|阈值内/可能波动|
|BenchmarkAIWindowPagePaint/agents|6 → 6|321998 → 321536.5 (-461.5, -0.143%)|27336 → 27336 (0, 0%)|121 → 121 (0, 0%)|121 → 121||—|none → none|阈值内/可能波动|
|BenchmarkAIWindowPagePaint/providers|6 → 6|264828 → 263488.5 (-1339.5, -0.506%)|6500 → 6500 (0, 0%)|78 → 78 (0, 0%)|78 → 78||—|none → none|阈值内/可能波动|

### terminal (30)

|场景|样本|ns/op|B/op|allocs/op|最大 allocs/op|专项指标|预算|判定|结论|
|---|---|---|---|---|---|---|---|---|---|
|BenchmarkWritePlainText|6 → 6|279594.5 → 278604.5 (-990, -0.354%)|1459 → 1454.5 (-4.5, -0.308%)|11 → 11 (0, 0%)|12 → 13|cpu-MB/s: 364.65 → 365.85 (+1.2, 0.329%); cpu-ns/op: 279727.5 → 278808 (-919.5, -0.329%)|—|none → none|分配峰值增加；需复核|
|BenchmarkWriteColoredText|6 → 6|925944.5 → 932796 (+6851.5, 0.74%)|4513.5 → 4549 (+35.5, 0.787%)|38.5 → 39 (+0.5, 1.299%)|39 → 39|cpu-MB/s: 129.55 → 128.55 (-1, -0.772%); cpu-ns/op: 926185.5 → 933560.5 (+7375, 0.796%)|—|none → none|阈值内/可能波动|
|BenchmarkWriteCJKText|6 → 6|1339913.5 → 1324452.5 (-15461, -1.154%)|7421.5 → 7359 (-62.5, -0.842%)|55.5 → 55 (-0.5, -0.901%)|56 → 56|cpu-MB/s: 146.95 → 148.65 (+1.7, 1.157%); cpu-ns/op: 1341043.5 → 1325533.5 (-15510, -1.157%)|—|none → none|阈值内/可能波动|
|BenchmarkWriteScrollback|6 → 6|1746874.5 → 1714157 (-32717.5, -1.873%)|5528.5 → 5408 (-120.5, -2.18%)|117 → 115 (-2, -1.709%)|119 → 120|cpu-MB/s: 73.77 → 75.125 (+1.355, 1.837%); cpu-ns/op: 1747266.5 → 1715633 (-31633.5, -1.81%)|—|none → none|分配峰值增加；需复核|
|BenchmarkWriteScrollbackWide|6 → 6|6627283.5 → 6571549 (-55734.5, -0.841%)|40110 → 40110 (0, 0%)|303 → 303 (0, 0%)|312 → 303|cpu-MB/s: 364.45 → 367.65 (+3.2, 0.878%); cpu-ns/op: 6640409 → 6582500 (-57909, -0.872%)|—|none → none|阈值内/可能波动|
|BenchmarkWriteFullScreenRedraw|6 → 6|15319.5 → 15831 (+511.5, 3.339%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0|cpu-MB/s: 163.95 → 158.65 (-5.3, -3.233%); cpu-ns/op: 15332 → 15845 (+513, 3.346%)|—|none → none|阈值内/可能波动|
|BenchmarkWriteFullScreenRedrawStamped|6 → 6|15373 → 15621 (+248, 1.613%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0|cpu-MB/s: 163.4 → 160.8 (-2.6, -1.591%); cpu-ns/op: 15385 → 15634 (+249, 1.618%)|—|none → none|阈值内/可能波动|
|BenchmarkRow|6 → 6|860.1 → 859.1 (-1, -0.116%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkOSC52ClipboardWrite|6 → 6|166.2 → 167.9 (+1.7, 1.023%)|16 → 16 (0, 0%)|1 → 1 (0, 0%)|1 → 1||—|none → none|阈值内/可能波动|
|BenchmarkLogicalLineNumbersLargeScrollback/live|6 → 6|104.7 → 74.96 (-29.74, -28.405%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|耗时改善|
|BenchmarkLogicalLineNumbersLargeScrollback/scrolled|6 → 6|84.88 → 84.94 (+0.06, 0.071%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkDecodeImage/png/1024|6 → 6|14280926.5 → 14241775 (-39151.5, -0.274%)|8450401.5 → 8450405 (+3.5, 0%)|23 → 23 (0, 0%)|23 → 23|MB/s: 1.51 → 1.51 (0, 0%)|—|none → none|阈值内/可能波动|
|BenchmarkDecodeImage/png/2048|6 → 6|60532401 → 61238583.5 (+706182.5, 1.167%)|33622880 → 33622880 (0, 0%)|23 → 23 (0, 0%)|23 → 23|MB/s: 1.365 → 1.35 (-0.015, -1.099%)|—|none → none|阈值内/可能波动|
|BenchmarkDecodeImage/jpeg/1024|6 → 6|20564302 → 20498900 (-65402, -0.318%)|5803040 → 5803040 (0, 0%)|12 → 12 (0, 0%)|12 → 12|MB/s: 16.69 → 16.74 (+0.05, 0.3%)|—|none → none|阈值内/可能波动|
|BenchmarkDecodeImage/jpeg/2048|6 → 6|82713910 → 82453236.5 (-260673.5, -0.315%)|23104560 → 23104560 (0, 0%)|13 → 13 (0, 0%)|13 → 13|MB/s: 16.575 → 16.625 (+0.05, 0.302%)|—|none → none|阈值内/可能波动|
|BenchmarkImagesUnused|6 → 6|3.157 → 3.156 (-0.001, -0.032%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkEncodeKittyKey|6 → 6|80.35 → 80.97 (+0.62, 0.772%)|32 → 32 (0, 0%)|3 → 3 (0, 0%)|3 → 3||—|none → none|阈值内/可能波动|
|BenchmarkLinksAtScrollback|6 → 6|98.105 → 97.83 (-0.275, -0.28%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkLinksScrollback|6 → 6|2712045.5 → 2645256.5 (-66789, -2.463%)|4480339 → 4480332 (-7, 0%)|5000 → 5000 (0, 0%)|5000 → 5000||—|none → none|阈值内/可能波动|
|BenchmarkLinksScrollbackOneMatch|6 → 6|2663075.5 → 2654349.5 (-8726, -0.328%)|4480395 → 4480398 (+3, 0%)|5001 → 5001 (0, 0%)|5001 → 5001||—|none → none|阈值内/可能波动|
|BenchmarkLinksResultLimit|6 → 6|8713.5 → 8470 (-243.5, -2.795%)|1024 → 1024 (0, 0%)|16 → 16 (0, 0%)|16 → 16||—|none → none|阈值内/可能波动|
|BenchmarkLinksOSC8Scrollback|6 → 6|1225 → 1239 (+14, 1.143%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkAppendMouse|6 → 6|26.61 → 27.89 (+1.28, 4.81%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkFillHistory|6 → 6|3477296.5 → 3494201.5 (+16905, 0.486%)|2660608 → 2660608 (0, 0%)|20166 → 20166 (0, 0%)|20166 → 20166||—|none → none|阈值内/可能波动|
|BenchmarkResizeHistory|6 → 6|3505797.5 → 3530743.5 (+24946, 0.712%)|2674412 → 2671705.5 (-2706.5, -0.101%)|15452 → 15387 (-65, -0.421%)|15452 → 15452||—|none → none|阈值内/可能波动|
|BenchmarkSearchScrollback|6 → 6|2165981 → 2128544.5 (-37436.5, -1.728%)|282 → 282 (0, 0%)|2 → 2 (0, 0%)|2 → 2||—|none → none|阈值内/可能波动|
|BenchmarkSelectedText|6 → 6|19463.5 → 21673.5 (+2210, 11.355%)|4864 → 4864 (0, 0%)|1 → 1 (0, 0%)|1 → 1||—|none → none|阈值内/可能波动|
|BenchmarkWordBounds/default|6 → 6|132.5 → 130.75 (-1.75, -1.321%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkWordBounds/custom|6 → 6|100.015 → 100.3 (+0.285, 0.285%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkWidth|6 → 6|94.265 → 92.935 (-1.33, -1.411%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
