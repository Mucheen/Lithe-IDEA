# 依赖性能对照

Head: `caa963d63e73f91c701f40ceff2119be4b55ec2c` · Viva `github.com/Lithe-IDEA/viva@v0.7.2-0.20261227015248-a8f0334d6f3b` · 终端模块 Viva `github.com/Lithe-IDEA/viva@v0.7.2-0.20261226091543-5c199150ab9d` · Limn `github.com/ekesti/limn@v0.9.0` · Core `https://github.com/Lithe-IDEA/Lithe-core-rust.git@420af5119ffd6c3cd192693e772128746b7cf7ee` (release) · go version go1.27.5 darwin/arm64, rustc 1.100.0 (0ef1bc386 2026-11-09) · Apple M5 (darwin/arm64, GOMAXPROCS=2) / darwin/arm64 / Apple M5

全 PR 对照，非单独 Viva 归因。中位数：前 → 后 (绝对差，相对差)。200ms × 6，默认大文档 10MiB；编码 64MiB、1x × 6。
内存场景强制 GC，不据此判断延迟。无头结果不是上屏时延。计时信号须空闲同机交替复测，未解释前不得合入。

base: [editor.txt](base/editor.txt) [workbench.txt](base/workbench.txt) [special.txt](base/special.txt) [encoding.txt](base/encoding.txt) [modules.txt](base/modules.txt) [agentManager.txt](base/agentManager.txt) [terminal.txt](base/terminal.txt) [checks.jsonl](base/checks.jsonl) [history-1.txt](base/history-1.txt) [history-2.txt](base/history-2.txt) [history-3.txt](base/history-3.txt) [history-4.txt](base/history-4.txt) [history-5.txt](base/history-5.txt) [history-6.txt](base/history-6.txt)
head: [editor.txt](head/editor.txt) [workbench.txt](head/workbench.txt) [special.txt](head/special.txt) [encoding.txt](head/encoding.txt) [modules.txt](head/modules.txt) [agentManager.txt](head/agentManager.txt) [terminal.txt](head/terminal.txt) [checks.jsonl](head/checks.jsonl) [history-1.txt](head/history-1.txt) [history-2.txt](head/history-2.txt) [history-3.txt](head/history-3.txt) [history-4.txt](head/history-4.txt) [history-5.txt](head/history-5.txt) [history-6.txt](head/history-6.txt)

[编辑器 compare](editor-compare.md) · [工作台 compare](workbench-compare.md)

- release: 未提供，未验证累计变化
- fixed: 未提供，未验证累计变化

**确定性失败 0，需复核 55**

- base: BenchmarkEditorRopeLineStart/go/100KiB 明显变慢；需复核
- base: BenchmarkEditorSyntaxTypeInLine/java/10MiB 明显变慢；需复核
- base: BenchmarkEditorViewFrameJitter/busy worst-ns 增长；需复核
- base: BenchmarkEditorViewPacedFrames/open-wrap/10MiB 分配峰值增加；需复核
- base: BenchmarkEditorViewPacedFrames/scroll/10MiB 分配峰值增加；需复核
- base: BenchmarkEditorViewMemory/history-branch-minimap-off/10MiB 已有超预算；分配峰值增加；需复核
- base: BenchmarkEditorViewMemory/history-branch-minimap-on/10MiB 已有超预算；分配峰值增加；需复核
- base: BenchmarkEditorViewMemory/history-undo-redo-minimap-on/10MiB 已有超预算；分配峰值增加；需复核
- base: BenchmarkEditorViewMemory/history-close-multiple-minimap-off/10MiB 已有超预算；分配峰值增加；需复核
- base: BenchmarkEditorViewWrapSettle/100KiB 分配峰值增加；需复核
- base: BenchmarkEditorViewWrapSettle/10MiB worst-ns 增长；分配峰值增加；需复核
- base: BenchmarkEditorViewWorstFrame/open-wrap/10MiB p99-ns, worst-ns 增长；需复核
- base: BenchmarkEditorViewWorstFrame/resize-wrap/10MiB worst-ns 增长；需复核
- base: BenchmarkEditorViewWorstFrame/jump-wrap/100KiB 分配峰值增加；需复核
- base: BenchmarkEditorViewWorstFrame/jump/10MiB worst-ns 增长；需复核
- base: BenchmarkWorkbenchOpenProject/tree/1000files 分配峰值增加；需复核
- base: BenchmarkWorkbenchOpenProject/tree/20000files 分配峰值增加；需复核
- base: BenchmarkWorkbenchTreeExpand/folder100/20000rows 分配峰值增加；需复核
- base: BenchmarkWorkbenchTreeSelect/click/1000rows 分配峰值增加；需复核
- base: BenchmarkWorkbenchTreeScroll/wheel/20000rows 明显变慢；B/op, allocs/op 增长；分配峰值增加；需复核
- base: BenchmarkWorkbenchSearch/warm/1000files 分配峰值增加；需复核
- base: BenchmarkWorkbenchSearch/cold/20000files 明显变慢；分配峰值增加；需复核
- base: BenchmarkWorkbenchOutputAppend/line/0lines 明显变慢；分配峰值增加；需复核
- base: BenchmarkWorkbenchOutputAppend/line/4000lines 明显变慢；需复核
- base: BenchmarkWorkbenchType/breakpoint/100KiB 分配峰值增加；需复核
- base: BenchmarkWorkbenchType/breakpointBelow/100KiB 分配峰值增加；需复核
- base: BenchmarkWorkbenchType/breakpointBelow/10MiB 分配峰值增加；需复核
- base: BenchmarkWorkbenchTypeLayers/window/100KiB 分配峰值增加；需复核
- base: BenchmarkWorkbenchTypeLayers/workbench/100KiB 分配峰值增加；需复核
- base: BenchmarkWorkbenchTypeLayers/workbench/10MiB 分配峰值增加；需复核
- base: BenchmarkWorkbenchTypeLayers/output/10MiB 分配峰值增加；需复核
- base: BenchmarkProjectTreeFirstExpand500 分配峰值增加；需复核
- base: BenchmarkGitLogAppend100/Projection/1000 分配峰值增加；需复核
- base: BenchmarkGitLogAppend100/Page/5000 分配峰值增加；需复核
- base: BenchmarkChromeEditorScroll/default 分配峰值增加；需复核
- base: BenchmarkLargeDocumentEncoding/read/gbk/64MiB 分配峰值增加；需复核
- base: BenchmarkLargeDocumentEncoding/firstFrame/gbk/64MiB 分配峰值增加；需复核
- base: BenchmarkLargeDocumentEncoding/read/utf-16le/64MiB 分配峰值增加；需复核
- base: BenchmarkLargeDocumentEncoding/firstFrame/utf-16le/64MiB 分配峰值增加；需复核
- base: BenchmarkLargeDocumentEncoding/write/utf-16le/64MiB 分配峰值增加；需复核
- base: BenchmarkLargeDocumentEncoding/read/utf-8-bom/64MiB 分配峰值增加；需复核
- base: BenchmarkLargeDocumentEncoding/firstFrame/utf-8-bom/64MiB 分配峰值增加；需复核
- base: BenchmarkCoreCommand/GitStatus/2000files 分配峰值增加；需复核
- base: BenchmarkCoreCommand/GitDiff/2000lines 分配峰值增加；需复核
- base: BenchmarkCoreCommand/GitReferences/100 明显变慢；分配峰值增加；需复核
- base: BenchmarkCoreCommand/ListDirectories/2000files 分配峰值增加；需复核
- base: BenchmarkCoreToggleLineComment/100KiB 分配峰值增加；需复核
- base: BenchmarkCoreToggleLineComment/8MiB 分配峰值增加；需复核
- base: BenchmarkOutputEncodingBridge/ascii/32768/text 分配峰值增加；需复核
- base: BenchmarkOutputEncodingBridge/utf8/32768/text allocs/op 增长；分配峰值增加；需复核
- base: BenchmarkOutputEncodingBridge/utf8/32768/bytes 分配峰值增加；需复核
- base: BenchmarkOutputEncodingBridge/mixed-1pct-gbk/32768/bytes 分配峰值增加；需复核
- base: BenchmarkOutputEncodingBridge/gbk/32768/bytes 分配峰值增加；需复核
- base: BenchmarkRankNamesMarketplace1000 分配峰值增加；需复核
- base: BenchmarkPluginNativeView/Open/process/2000rows 分配峰值增加；需复核

## base → head

`0ce32d810cfb4fc6c4966539fc8aa50c4c64b20e` · Viva `github.com/Lithe-IDEA/viva@v0.7.2-0.20261226091543-5c199150ab9d` · 终端模块 Viva `github.com/Lithe-IDEA/viva@v0.7.2-0.20261226091543-5c199150ab9d` · Limn `github.com/ekesti/limn@v0.9.0` · Core `https://github.com/Lithe-IDEA/Lithe-core-rust.git@420af5119ffd6c3cd192693e772128746b7cf7ee` (release) · go version go1.27.5 darwin/arm64, rustc 1.100.0 (0ef1bc386 2026-11-09) · Apple M5 (darwin/arm64, GOMAXPROCS=2) / darwin/arm64 / Apple M5

查看历史 TestVcsFileHistoryLoadsPaginatesAndClears，独立测试进程峰值 RSS (B), 6 → 6：131842048 → 131235840 (-606208, -0.46%)

确定性测试均通过：TestWheelFollowsFrameTime, TestWheelStopsAtBounds, TestWheelMotionDoesNotAllocate, TestLogViewportPrefetchesAheadOfFastScroll, TestChromeTooltipSteadyPaint, TestFindDoesNotAllocateDuringPaint

### editor (189)

|场景|样本|ns/op|B/op|allocs/op|最大 allocs/op|专项指标|预算|判定|结论|
|---|---|---|---|---|---|---|---|---|---|
|BenchmarkEditorRopeBuild/go/100KiB|6 → 6|9268.5 → 9180.5 (-88, -0.949%)|114234 → 114234 (0, 0%)|69 → 69 (0, 0%)|69 → 69|MB/s: 11051 → 11156.61 (+105.61, 0.956%)|ns≤253600 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorRopeBuild/go/10MiB|6 → 6|625521.5 → 634029 (+8507.5, 1.36%)|11315248 → 11315248 (0, 0%)|5897 → 5897 (0, 0%)|5897 → 5897|MB/s: 16763.375 → 16538.335 (-225.04, -1.342%)|ns≤15828640 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorRopeTypePair/go/100KiB|6 → 6|193.4 → 202.2 (+8.8, 4.55%)|2528 → 2528 (0, 0%)|6 → 6 (0, 0%)|6 → 6||ns≤2000 (CPU 不符，未判); B≤8192; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorRopeTypePair/go/10MiB|6 → 6|259 → 268.3 (+9.3, 3.591%)|2976 → 2976 (0, 0%)|10 → 10 (0, 0%)|10 → 10||ns≤2000 (CPU 不符，未判); B≤8192; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorRopeLineStart/go/100KiB|6 → 6|249.5 → 317 (+67.5, 27.054%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤500 (CPU 不符，未判); allocs≤0; scale≤2|within → within|明显变慢；需复核|
|BenchmarkEditorRopeLineStart/go/10MiB|6 → 6|336.1 → 382.9 (+46.8, 13.924%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤500 (CPU 不符，未判); allocs≤0; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorRopeLineOf/go/100KiB|6 → 6|24.72 → 27.51 (+2.79, 11.286%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤500 (CPU 不符，未判); allocs≤0; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorRopeLineOf/go/10MiB|6 → 6|42.5 → 47.15 (+4.65, 10.941%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤500 (CPU 不符，未判); allocs≤0; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorRopeViewportLines/go/100KiB|6 → 6|24303 → 25397.5 (+1094.5, 4.504%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤50000 (CPU 不符，未判); allocs≤0; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorRopeViewportLines/go/10MiB|6 → 6|36891.5 → 38391 (+1499.5, 4.065%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤50000 (CPU 不符，未判); allocs≤0; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorRopeBytes/go/100KiB|6 → 6|3868 → 4360 (+492, 12.72%)|106496 → 106496 (0, 0%)|1 → 1 (0, 0%)|1 → 1|MB/s: 26492.555 → 23598.37 (-2894.185, -10.925%)|ns≤61200 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorRopeBytes/go/10MiB|6 → 6|323216.5 → 366044.5 (+42828, 13.251%)|10493952 → 10493952 (0, 0%)|1 → 1 (0, 0%)|1 → 1|MB/s: 32441.995 → 28731.9 (-3710.095, -11.436%)|ns≤5252880 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxCandidates/go/100KiB|6 → 6|71323 → 73718 (+2395, 3.358%)|17975.5 → 17977.5 (+2, 0.011%)|54 → 54 (0, 0%)|54 → 54||ns≤10000000 (CPU 不符，未判); B≤3145728|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxCandidates/go/1MiB|6 → 6|71811.5 → 71613 (-198.5, -0.276%)|18438 → 18438 (0, 0%)|58 → 58 (0, 0%)|58 → 58||ns≤10000000 (CPU 不符，未判); B≤3145728|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxCandidates/java/100KiB|6 → 6|66990 → 67114 (+124, 0.185%)|17129.5 → 17129 (-0.5, -0.003%)|58 → 58 (0, 0%)|58 → 58||ns≤10000000 (CPU 不符，未判); B≤3145728|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxCandidates/java/1MiB|6 → 6|67316 → 67690.5 (+374.5, 0.556%)|17592 → 17593 (+1, 0.006%)|62 → 62 (0, 0%)|62 → 62||ns≤10000000 (CPU 不符，未判); B≤3145728|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxCandidates/markdown/100KiB|6 → 6|66777.5 → 67865 (+1087.5, 1.629%)|11013 → 11012.5 (-0.5, -0.005%)|170 → 170 (0, 0%)|170 → 170||ns≤10000000 (CPU 不符，未判); B≤3145728|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxCandidates/markdown/1MiB|6 → 6|66177 → 68567.5 (+2390.5, 3.612%)|11443 → 11444.5 (+1.5, 0.013%)|174 → 174 (0, 0%)|174 → 174||ns≤10000000 (CPU 不符，未判); B≤3145728|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportCold/go/100KiB|6 → 6|69198 → 70296.5 (+1098.5, 1.587%)|92273.5 → 92273 (-0.5, -0.001%)|81 → 81 (0, 0%)|81 → 81||ns≤8300000 (CPU 不符，未判); scale≤2|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportCold/go/10MiB|6 → 6|74408 → 75394.5 (+986.5, 1.326%)|111590 → 111589 (-1, -0.001%)|84 → 84 (0, 0%)|84 → 84||ns≤8300000 (CPU 不符，未判); scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportCold/java/100KiB|6 → 6|78048.5 → 83283.5 (+5235, 6.707%)|111849 → 111850.5 (+1.5, 0.001%)|83 → 83 (0, 0%)|83 → 83||ns≤8300000 (CPU 不符，未判); scale≤2|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportCold/java/10MiB|6 → 6|73005 → 75982.5 (+2977.5, 4.078%)|95580 → 95580 (0, 0%)|81 → 81 (0, 0%)|81 → 81||ns≤8300000 (CPU 不符，未判); scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportCold/markdown/100KiB|6 → 6|69498 → 70021.5 (+523.5, 0.753%)|110925.5 → 110925.5 (0, 0%)|224 → 224 (0, 0%)|224 → 224||ns≤8300000 (CPU 不符，未判); scale≤2|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportCold/markdown/10MiB|6 → 6|61551 → 64723.5 (+3172.5, 5.154%)|101892 → 101892.5 (+0.5, 0%)|166 → 166 (0, 0%)|166 → 166||ns≤8300000 (CPU 不符，未判); scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportWarm/go/100KiB|6 → 6|876.3 → 852.25 (-24.05, -2.744%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤100000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportWarm/go/10MiB|6 → 6|936.9 → 933.35 (-3.55, -0.379%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤100000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportWarm/java/100KiB|6 → 6|911.25 → 882.85 (-28.4, -3.117%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤100000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportWarm/java/10MiB|6 → 6|863.2 → 845.1 (-18.1, -2.097%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤100000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportWarm/markdown/100KiB|6 → 6|802.45 → 790.9 (-11.55, -1.439%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤100000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportWarm/markdown/10MiB|6 → 6|802.05 → 784.3 (-17.75, -2.213%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤100000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeInLine/go/100KiB|6 → 6|2166.5 → 2207 (+40.5, 1.869%)|2528 → 2528 (0, 0%)|6 → 6 (0, 0%)|6 → 6||ns≤500000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeInLine/go/10MiB|6 → 6|2290.5 → 2326.5 (+36, 1.572%)|2960 → 2960 (0, 0%)|10 → 10 (0, 0%)|10 → 10||ns≤500000 (CPU 不符，未判); scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeInLine/java/100KiB|6 → 6|2037.5 → 2011 (-26.5, -1.301%)|2528 → 2528 (0, 0%)|6 → 6 (0, 0%)|6 → 6||ns≤500000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeInLine/java/10MiB|6 → 6|2124.5 → 2831 (+706.5, 33.255%)|2960 → 2960.5 (+0.5, 0.017%)|10 → 10 (0, 0%)|10 → 10||ns≤500000 (CPU 不符，未判); scale≤1.5|within → within|明显变慢；需复核|
|BenchmarkEditorSyntaxTypeInLine/markdown/100KiB|6 → 6|2054 → 2247 (+193, 9.396%)|2528 → 2528 (0, 0%)|6 → 6 (0, 0%)|6 → 6||ns≤500000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeInLine/markdown/10MiB|6 → 6|2102 → 2175 (+73, 3.473%)|2960 → 2960 (0, 0%)|10 → 10 (0, 0%)|10 → 10||ns≤500000 (CPU 不符，未判); scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeCatchUp/go/100KiB|6 → 6|31965.5 → 32886 (+920.5, 2.88%)|3089 → 3089 (0, 0%)|19 → 19 (0, 0%)|19 → 19||ns≤2000000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeCatchUp/go/10MiB|6 → 6|37221.5 → 40245 (+3023.5, 8.123%)|3558 → 3558 (0, 0%)|23 → 23 (0, 0%)|23 → 23||ns≤2000000 (CPU 不符，未判); scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeCatchUp/java/100KiB|6 → 6|37011 → 37775 (+764, 2.064%)|3105 → 3106 (+1, 0.032%)|19 → 19 (0, 0%)|19 → 19||ns≤2000000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeCatchUp/java/10MiB|6 → 6|29336.5 → 30466 (+1129.5, 3.85%)|3550 → 3551 (+1, 0.028%)|23 → 23 (0, 0%)|23 → 23||ns≤2000000 (CPU 不符，未判); scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeCatchUp/markdown/100KiB|6 → 6|33564.5 → 34867 (+1302.5, 3.881%)|4848 → 4848 (0, 0%)|114 → 114 (0, 0%)|114 → 114||ns≤2000000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeCatchUp/markdown/10MiB|6 → 6|28889 → 29438.5 (+549.5, 1.902%)|4648 → 4648.5 (+0.5, 0.011%)|83 → 83 (0, 0%)|83 → 83||ns≤2000000 (CPU 不符，未判); scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxFullPass/go/100KiB|6 → 6|1009031.5 → 1043653.5 (+34622, 3.431%)|122728 → 122728 (0, 0%)|599 → 599 (0, 0%)|599 → 599|MB/s: 101.51 → 98.145 (-3.365, -3.315%)|ns≤5120000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxFullPass/java/100KiB|6 → 6|970452.5 → 1049376.5 (+78924, 8.133%)|104712 → 104712 (0, 0%)|573 → 573 (0, 0%)|573 → 573|MB/s: 105.54 → 97.605 (-7.935, -7.518%)|ns≤5120000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxFullPass/markdown/100KiB|6 → 6|536469 → 579494.5 (+43025.5, 8.02%)|98843 → 98848 (+5, 0.005%)|1213 → 1213 (0, 0%)|1213 → 1213|MB/s: 191.075 → 176.895 (-14.18, -7.421%)|ns≤5120000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxFirstUse/go|6 → 6|37989 → 38640.5 (+651.5, 1.715%)|80195 → 80196.5 (+1.5, 0.002%)|92 → 92 (0, 0%)|92 → 92||ns≤20000000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxFirstUse/java|6 → 6|40034.5 → 42384.5 (+2350, 5.87%)|86355 → 86356 (+1, 0.001%)|93 → 93 (0, 0%)|93 → 93||ns≤20000000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxFirstUse/markdown|6 → 6|36747.5 → 39140 (+2392.5, 6.511%)|76683.5 → 76684.5 (+1, 0.001%)|100 → 100 (0, 0%)|100 → 100||ns≤20000000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxSemanticBuild/go/100KiB|6 → 6|33961.5 → 35604.5 (+1643, 4.838%)|36272 → 36272 (0, 0%)|157 → 157 (0, 0%)|157 → 157||ns≤253600 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxSemanticBuild/go/10MiB|6 → 6|4757883 → 5125470 (+367587, 7.726%)|3543920 → 3543920 (0, 0%)|13853 → 13853 (0, 0%)|13853 → 13853||ns≤15828640 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxSemanticBuild/longline/100KiB|6 → 6|72144 → 74004 (+1860, 2.578%)|622976 → 622976 (0, 0%)|16 → 16 (0, 0%)|16 → 16||ns≤253600 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewFrameJitter/idle|6 → 6|9909 → 10810 (+901, 9.093%)|16 → 16 (0, 0%)|0 → 0 (0, n/a)|0 → 0|gc-pause-max-ns: 0 → 0 (0, n/a); max-cpu-ns: 28125 → 65062.5 (+36937.5, 131.333%); mutex-wait-ns: 0 → 0 (0, n/a); over-25ms: 0 → 0 (0, n/a); over-5ms: 0 → 0 (0, n/a); sched-wait-over-1ms: 0 → 0 (0, n/a); sched-wait-over-5ms: 0 → 0 (0, n/a); seconds: 0.233 → 0.229 (-0.004, -1.547%); worst-cpu-ns: 28125 → 32208.5 (+4083.5, 14.519%); worst-ns: 31291.5 → 124708.5 (+93417, 298.538%)|—|none → none|阈值内/可能波动|
|BenchmarkEditorViewFrameJitter/busy|6 → 6|10062 → 11223.5 (+1161.5, 11.543%)|16 → 16 (0, 0%)|0 → 0 (0, n/a)|0 → 0|gc-pause-max-ns: 0 → 0 (0, n/a); max-cpu-ns: 29416.5 → 56229 (+26812.5, 91.148%); mutex-wait-ns: 0 → 0 (0, n/a); over-25ms: 0 → 0 (0, n/a); over-5ms: 0 → 0 (0, n/a); sched-wait-over-1ms: 0 → 0 (0, n/a); sched-wait-over-5ms: 0 → 0 (0, n/a); seconds: 0.232 → 0.227 (-0.006, -2.496%); worst-cpu-ns: 28250 → 39188 (+10938, 38.719%); worst-ns: 36166.5 → 96229 (+60062.5, 166.072%)|—|none → none|worst-ns 增长；需复核|
|BenchmarkEditorViewMinimapEdit/type/100KiB|6 → 6|256494.5 → 273859 (+17364.5, 6.77%)|3259 → 3272 (+13, 0.399%)|6 → 6 (0, 0%)|6 → 6|minimap-px/op: 320000 → 320000 (0, 0%); minimap-rows/op: 373.5 → 373.5 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewMinimapEdit/type/10MiB|6 → 6|255643.5 → 263752.5 (+8109, 3.172%)|3936 → 3953 (+17, 0.432%)|10 → 10 (0, 0%)|10 → 10|minimap-px/op: 320000 → 320000 (0, 0%); minimap-rows/op: 377.5 → 377.5 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewMinimapEdit/enter/100KiB|6 → 6|259889.5 → 273937.5 (+14048, 5.405%)|3267 → 3278 (+11, 0.337%)|6 → 6 (0, 0%)|6 → 6|minimap-px/op: 320000 → 320000 (0, 0%); minimap-rows/op: 372.5 → 372.5 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewMinimapEdit/enter/10MiB|6 → 6|258478 → 267857.5 (+9379.5, 3.629%)|3940.5 → 3953 (+12.5, 0.317%)|10 → 10 (0, 0%)|10 → 10|minimap-px/op: 320000 → 320000 (0, 0%); minimap-rows/op: 377.5 → 377.5 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewMinimapEdit/caret/100KiB|6 → 6|12548 → 13270 (+722, 5.754%)|32 → 32 (0, 0%)|0 → 0 (0, n/a)|0 → 0|minimap-px/op: 0 → 0 (0, n/a); minimap-rows/op: 0 → 0 (0, n/a)|ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewMinimapEdit/caret/10MiB|6 → 6|11459.5 → 12511.5 (+1052, 9.18%)|32 → 32 (0, 0%)|0 → 0 (0, n/a)|0 → 0|minimap-px/op: 0 → 0 (0, n/a); minimap-rows/op: 0 → 0 (0, n/a)|ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewPacedFrames/open-wrap/100KiB|6 → 6|243643958 → 242765853.5 (-878104.5, -0.36%)|1165448 → 1166736 (+1288, 0.111%)|3011 → 3014 (+3, 0.1%)|3035 → 3035|dropped: 0 → 0 (0, n/a); frames: 30 → 30 (0, 0%); late-max-ns: 2284425 → 1452109 (-832316, -36.434%); paint-max-ns: 1066625 → 773312.5 (-293312.5, -27.499%); wake-max-ns: 1976462.5 → 1025026.5 (-951436, -48.138%)|—|none → none|阈值内/可能波动|
|BenchmarkEditorViewPacedFrames/open-wrap/10MiB|6 → 6|243508980.5 → 242744229 (-764751.5, -0.314%)|3462568 → 3461800 (-768, -0.022%)|3709 → 3708.5 (-0.5, -0.013%)|3715 → 3717|dropped: 0 → 0 (0, n/a); frames: 30 → 30 (0, 0%); late-max-ns: 2191673.5 → 1235545.5 (-956128, -43.625%); paint-max-ns: 398478.5 → 391104.5 (-7374, -1.851%); wake-max-ns: 2020273 → 1032757 (-987516, -48.88%)|—|none → none|分配峰值增加；需复核|
|BenchmarkEditorViewPacedFrames/scroll/100KiB|6 → 6|993798396 → 992849875 (-948521, -0.095%)|3531520 → 3535048 (+3528, 0.1%)|10018 → 10015.5 (-2.5, -0.025%)|10054 → 10021|dropped: 0 → 0 (0, n/a); frames: 120 → 120 (0, 0%); late-max-ns: 2387121 → 1745027.5 (-642093.5, -26.898%); paint-max-ns: 707146 → 934874.5 (+227728.5, 32.204%); wake-max-ns: 2026291 → 1264932 (-761359, -37.574%)|—|none → none|阈值内/可能波动|
|BenchmarkEditorViewPacedFrames/scroll/10MiB|6 → 6|993261208.5 → 992756042 (-505166.5, -0.051%)|2587016 → 2588984 (+1968, 0.076%)|1216.5 → 1218.5 (+2, 0.164%)|1219 → 1220|dropped: 0 → 0 (0, n/a); frames: 120 → 120 (0, 0%); late-max-ns: 2446945 → 1555562 (-891383, -36.428%); paint-max-ns: 568437.5 → 602375 (+33937.5, 5.97%); wake-max-ns: 2033708 → 1158258 (-875450, -43.047%)|—|none → none|分配峰值增加；需复核|
|BenchmarkEditorViewPaint/plain/100KiB|6 → 6|9492.5 → 9427 (-65.5, -0.69%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/plain/10MiB|6 → 6|8193.5 → 8286.5 (+93, 1.135%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/large-fold/100KiB|6 → 6|16138.5 → 16438 (+299.5, 1.856%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/large-fold/10MiB|6 → 6|17101.5 → 17283.5 (+182, 1.064%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/go/100KiB|6 → 6|12434 → 12709 (+275, 2.212%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/go/10MiB|6 → 6|10000.5 → 10030 (+29.5, 0.295%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/indent-guides/100KiB|6 → 6|15292 → 15428 (+136, 0.889%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/indent-guides/10MiB|6 → 6|13536 → 13648.5 (+112.5, 0.831%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/java/100KiB|6 → 6|13531.5 → 13551 (+19.5, 0.144%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/java/10MiB|6 → 6|10028 → 10355 (+327, 3.261%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/wrap/100KiB|6 → 6|12311.5 → 12517.5 (+206, 1.673%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/wrap/10MiB|6 → 6|10192 → 10274 (+82, 0.805%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/minimap/100KiB|6 → 6|12559 → 12719.5 (+160.5, 1.278%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/minimap/10MiB|6 → 6|10154.5 → 10172.5 (+18, 0.177%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/longline/100KiB|6 → 6|3550.5 → 3582.5 (+32, 0.901%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/longline/10MiB|6 → 6|3527 → 3558.5 (+31.5, 0.893%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/longline-wrap/100KiB|6 → 6|25085.5 → 26237 (+1151.5, 4.59%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/longline-wrap/10MiB|6 → 6|28509.5 → 28904.5 (+395, 1.386%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/cjk/100KiB|6 → 6|15726.5 → 17046.5 (+1320, 8.393%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/cjk/10MiB|6 → 6|13191 → 13345.5 (+154.5, 1.171%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/mixed/100KiB|6 → 6|16615.5 → 16743.5 (+128, 0.77%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/mixed/10MiB|6 → 6|17628.5 → 18028 (+399.5, 2.266%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/selection/100KiB|6 → 6|12614 → 12622.5 (+8.5, 0.067%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/selection/10MiB|6 → 6|10155.5 → 10376 (+220.5, 2.171%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/markers/100KiB|6 → 6|17134 → 17303 (+169, 0.986%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/markers/10MiB|6 → 6|14084 → 14169.5 (+85.5, 0.607%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/colors/100KiB|6 → 6|13164 → 13276 (+112, 0.851%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/colors/10MiB|6 → 6|10486 → 10576 (+90, 0.858%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/gutter/100KiB|6 → 6|14131.5 → 14702.5 (+571, 4.041%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/gutter/10MiB|6 → 6|11572.5 → 11601.5 (+29, 0.251%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/go/100KiB|6 → 6|31584 → 32275 (+691, 2.188%)|2847.5 → 2842 (-5.5, -0.193%)|6 → 6 (0, 0%)|6 → 6||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/go/10MiB|6 → 6|25606 → 25652 (+46, 0.18%)|3276.5 → 3280.5 (+4, 0.122%)|10 → 10 (0, 0%)|10 → 10||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/longline/100KiB|6 → 6|5627 → 5729.5 (+102.5, 1.822%)|1886 → 1885 (-1, -0.053%)|6 → 6 (0, 0%)|6 → 6||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/longline/10MiB|6 → 6|6208 → 6639 (+431, 6.943%)|2337 → 2338.5 (+1.5, 0.064%)|10 → 10 (0, 0%)|10 → 10||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/longline-wrap/100KiB|6 → 6|34407 → 37548.5 (+3141.5, 9.13%)|2309 → 2306 (-3, -0.13%)|8 → 8 (0, 0%)|8 → 8||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/longline-wrap/10MiB|6 → 6|40712 → 44992.5 (+4280.5, 10.514%)|2919 → 2937 (+18, 0.617%)|13 → 13 (0, 0%)|13 → 13||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/minimap/100KiB|6 → 6|254168 → 264062.5 (+9894.5, 3.893%)|3207.5 → 3222 (+14.5, 0.452%)|6 → 6 (0, 0%)|6 → 6||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/minimap/10MiB|6 → 6|250677 → 259063.5 (+8386.5, 3.346%)|3871 → 3900 (+29, 0.749%)|10 → 10 (0, 0%)|10 → 10||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/longline-wrap-minimap/100KiB|6 → 6|355035.5 → 365832 (+10796.5, 3.041%)|3805 → 3818.5 (+13.5, 0.355%)|20 → 20 (0, 0%)|20 → 20||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/longline-wrap-minimap/10MiB|6 → 6|368441 → 379607 (+11166, 3.031%)|4723 → 4737 (+14, 0.296%)|31 → 31 (0, 0%)|31 → 31||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/colors/100KiB|6 → 6|33152 → 33790.5 (+638.5, 1.926%)|2849 → 2851.5 (+2.5, 0.088%)|6 → 6 (0, 0%)|6 → 6||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/colors/10MiB|6 → 6|27920 → 29448 (+1528, 5.473%)|3278 → 3284.5 (+6.5, 0.198%)|10 → 10 (0, 0%)|10 → 10||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/wrap/100KiB|6 → 6|24352.5 → 24675.5 (+323, 1.326%)|2841.5 → 2841.5 (0, 0%)|7 → 7 (0, 0%)|7 → 7||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/wrap/10MiB|6 → 6|25218.5 → 25673 (+454.5, 1.802%)|3271.5 → 3278 (+6.5, 0.199%)|10 → 10 (0, 0%)|10 → 10||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewEnter/go/100KiB|6 → 6|26217 → 26770.5 (+553.5, 2.111%)|2832.5 → 2823.5 (-9, -0.318%)|6 → 6 (0, 0%)|6 → 6||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewEnter/go/10MiB|6 → 6|23427 → 23795.5 (+368.5, 1.573%)|3266 → 3271 (+5, 0.153%)|10 → 10 (0, 0%)|10 → 10||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewUndoRedo/go/100KiB|6 → 6|31914 → 32154.5 (+240.5, 0.754%)|10 → 10 (0, 0%)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewUndoRedo/go/10MiB|6 → 6|25063 → 25317.5 (+254.5, 1.015%)|8 → 8 (0, 0%)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewCaretMove/go/100KiB|6 → 6|13318 → 14059.5 (+741.5, 5.568%)|32 → 32 (0, 0%)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewCaretMove/go/10MiB|6 → 6|11778.5 → 12427.5 (+649, 5.51%)|32 → 32 (0, 0%)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPageMove/go/100KiB|6 → 6|13544 → 14668.5 (+1124.5, 8.303%)|32 → 32 (0, 0%)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPageMove/go/10MiB|6 → 6|12989 → 13750 (+761, 5.859%)|32 → 32 (0, 0%)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewScroll/go/100KiB|6 → 6|12721 → 13712.5 (+991.5, 7.794%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewScroll/go/10MiB|6 → 6|10376.5 → 11033.5 (+657, 6.332%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewScroll/large-fold/100KiB|6 → 6|16466.5 → 16803.5 (+337, 2.047%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewScroll/large-fold/10MiB|6 → 6|17731 → 18295 (+564, 3.181%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaste/go/100KiB|6 → 6|833227 → 848204.5 (+14977.5, 1.798%)|1144826 → 1144833 (+7, 0.001%)|666 → 666 (0, 0%)|666 → 666||ns≤16000000 (CPU 不符，未判); scale≤2|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPaste/go/10MiB|6 → 6|859864 → 900113 (+40249, 4.681%)|1150953.5 → 1150972.5 (+19, 0.002%)|727 → 727 (0, 0%)|727 → 727||ns≤16000000 (CPU 不符，未判); scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewOpen/go/100KiB|6 → 6|74874.5 → 80461.5 (+5587, 7.462%)|123599.5 → 123598.5 (-1, -0.001%)|515 → 515 (0, 0%)|515 → 515||ns≤2000000 (CPU 不符，未判); scale≤4|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewOpen/go/10MiB|6 → 6|75173.5 → 76748 (+1574.5, 2.094%)|123471 → 123472 (+1, 0.001%)|514 → 514 (0, 0%)|514 → 514||ns≤2000000 (CPU 不符，未判); scale≤4|within → within|阈值内/可能波动|
|BenchmarkEditorViewOpen/java/100KiB|6 → 6|78179 → 84285.5 (+6106.5, 7.811%)|123588 → 123589 (+1, 0.001%)|515 → 515 (0, 0%)|515 → 515||ns≤2000000 (CPU 不符，未判); scale≤4|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewOpen/java/10MiB|6 → 6|76939.5 → 80692 (+3752.5, 4.877%)|123462 → 123462 (0, 0%)|514 → 514 (0, 0%)|514 → 514||ns≤2000000 (CPU 不符，未判); scale≤4|within → within|阈值内/可能波动|
|BenchmarkEditorViewOpen/json/100KiB|6 → 6|62610.5 → 65290 (+2679.5, 4.28%)|122484 → 122484.5 (+0.5, 0%)|515 → 515 (0, 0%)|515 → 515||ns≤2000000 (CPU 不符，未判); scale≤4|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewOpen/json/10MiB|6 → 6|63242.5 → 70314.5 (+7072, 11.182%)|122356 → 122356 (0, 0%)|514 → 514 (0, 0%)|514 → 514||ns≤2000000 (CPU 不符，未判); scale≤4|within → within|阈值内/可能波动|
|BenchmarkEditorViewOpen/markdown/100KiB|6 → 6|80045 → 81470.5 (+1425.5, 1.781%)|128147 → 128145 (-2, -0.002%)|521 → 521 (0, 0%)|521 → 521||ns≤2000000 (CPU 不符，未判); scale≤4|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewOpen/markdown/10MiB|6 → 6|80951.5 → 82840 (+1888.5, 2.333%)|128016 → 128016.5 (+0.5, 0%)|520 → 520 (0, 0%)|520 → 520||ns≤2000000 (CPU 不符，未判); scale≤4|within → within|阈值内/可能波动|
|BenchmarkEditorViewOpen/log/100KiB|6 → 6|91830.5 → 97333.5 (+5503, 5.993%)|123125 → 123124 (-1, -0.001%)|512 → 512 (0, 0%)|512 → 512||ns≤2000000 (CPU 不符，未判); scale≤4|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewOpen/log/10MiB|6 → 6|92979.5 → 97176.5 (+4197, 4.514%)|123122 → 123125.5 (+3.5, 0.003%)|512 → 512 (0, 0%)|512 → 512||ns≤2000000 (CPU 不符，未判); scale≤4|within → within|阈值内/可能波动|
|BenchmarkEditorViewOpen/mixed/100KiB|6 → 6|82703.5 → 89052 (+6348.5, 7.676%)|125374 → 125380.5 (+6.5, 0.005%)|517 → 517 (0, 0%)|517 → 517||ns≤2000000 (CPU 不符，未判); scale≤4|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewOpen/mixed/10MiB|6 → 6|83618.5 → 85042.5 (+1424, 1.703%)|125377 → 125380 (+3, 0.002%)|517 → 517 (0, 0%)|517 → 517||ns≤2000000 (CPU 不符，未判); scale≤4|within → within|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/go/100KiB|6 → 6|105689 → 107145 (+1456, 1.378%)|114233 → 114233 (0, 0%)|69 → 69 (0, 0%)|69 → 69|MB/s: 969.31 → 956.005 (-13.305, -1.373%)|ns≤1512000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/go/10MiB|6 → 6|4709230.5 → 4811108.5 (+101878, 2.163%)|11503972 → 11503972.5 (+0.5, 0%)|5907 → 5907 (0, 0%)|5907 → 5907|MB/s: 2226.64 → 2179.495 (-47.145, -2.117%)|ns≤53428800 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/java/100KiB|6 → 6|98710.5 → 98721 (+10.5, 0.011%)|114233 → 114233 (0, 0%)|69 → 69 (0, 0%)|69 → 69|MB/s: 1037.585 → 1037.51 (-0.075, -0.007%)|ns≤1512000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/java/10MiB|6 → 6|4369122.5 → 4857707 (+488584.5, 11.183%)|11495444 → 11495444 (0, 0%)|5904 → 5904 (0, 0%)|5904 → 5904|MB/s: 2400 → 2159.37 (-240.63, -10.026%)|ns≤53428800 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/json/100KiB|6 → 6|115678 → 123854.5 (+8176.5, 7.068%)|114233 → 114233 (0, 0%)|69 → 69 (0, 0%)|69 → 69|MB/s: 885.57 → 827.105 (-58.465, -6.602%)|ns≤1512000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/json/10MiB|6 → 6|15213694.5 → 12764727.5 (-2448967, -16.097%)|11307899 → 11307898 (-1, 0%)|5836 → 5836 (0, 0%)|5836 → 5836|MB/s: 689.24 → 821.57 (+132.33, 19.199%)|ns≤53428800 (CPU 不符，未判)|unjudged → unjudged|耗时改善|
|BenchmarkEditorViewPrepareReload/markdown/100KiB|6 → 6|71281.5 → 71893 (+611.5, 0.858%)|114361 → 114361 (0, 0%)|70 → 70 (0, 0%)|70 → 70|MB/s: 1437.99 → 1425.765 (-12.225, -0.85%)|ns≤1512000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/markdown/10MiB|6 → 6|3137920 → 3153910 (+15990, 0.51%)|11434452 → 11434452 (0, 0%)|5993 → 5993 (0, 0%)|5993 → 5993|MB/s: 3341.65 → 3324.75 (-16.9, -0.506%)|ns≤53428800 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/log/100KiB|6 → 6|36490.5 → 36476 (-14.5, -0.04%)|114361 → 114361 (0, 0%)|70 → 70 (0, 0%)|70 → 70|MB/s: 2807.825 → 2808.96 (+1.135, 0.04%)|ns≤1512000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/log/10MiB|6 → 6|2044995 → 2046592.5 (+1597.5, 0.078%)|11380100 → 11380100 (0, 0%)|6007 → 6007 (0, 0%)|6007 → 6007|MB/s: 5127.57 → 5123.59 (-3.98, -0.078%)|ns≤53428800 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/mixed/100KiB|6 → 6|59718 → 62290.5 (+2572.5, 4.308%)|114361 → 114361 (0, 0%)|70 → 70 (0, 0%)|70 → 70|MB/s: 1715.56 → 1644.755 (-70.805, -4.127%)|ns≤1512000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/mixed/10MiB|6 → 6|3137482 → 3170437 (+32955, 1.05%)|11402403 → 11402403.5 (+0.5, 0%)|6005 → 6005 (0, 0%)|6005 → 6005|MB/s: 3342.12 → 3307.405 (-34.715, -1.039%)|ns≤53428800 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewRewrap/go/100KiB|6 → 6|53321.5 → 53957.5 (+636, 1.193%)|255.5 → 255 (-0.5, -0.196%)|15 → 15 (0, 0%)|15 → 15||ns≤1153600 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewRewrap/go/10MiB|6 → 6|15548 → 16034.5 (+486.5, 3.129%)|151 → 152 (+1, 0.662%)|9 → 9 (0, 0%)|9 → 9||ns≤16728640 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewMemory/go/100KiB|6 → 6|1526082.5 → 1550537 (+24454.5, 1.602%)|243664 → 243664 (0, 0%)|623 → 623 (0, 0%)|623 → 623|retained-B: 77872 → 77872 (0, 0%); retained/text-byte: 0.76 → 0.76 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/go/10MiB|6 → 6|6416689.5 → 7190300.5 (+773611, 12.056%)|11633280 → 11633280 (0, 0%)|6460 → 6460 (0, 0%)|6460 → 6460|retained-B: 923136 → 923136 (0, 0%); retained/text-byte: 0.088 → 0.088 (0, 0%)|retained-B≤17825792|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/json/100KiB|6 → 6|1499295.5 → 1523066 (+23770.5, 1.585%)|242576 → 242576 (0, 0%)|623 → 623 (0, 0%)|623 → 623|retained-B: 77792 → 77792 (0, 0%); retained/text-byte: 0.759 → 0.759 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/json/10MiB|6 → 6|16399837 → 14282995.5 (-2116841.5, -12.908%)|11436112 → 11436112 (0, 0%)|6389 → 6389 (0, 0%)|6389 → 6389|retained-B: 727088 → 727088 (0, 0%); retained/text-byte: 0.069 → 0.069 (0, 0%)|retained-B≤17825792|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/markdown/100KiB|6 → 6|1474463.5 → 1539067 (+64603.5, 4.381%)|248336 → 248336 (0, 0%)|630 → 630 (0, 0%)|630 → 630|retained-B: 80256 → 80256 (0, 0%); retained/text-byte: 0.783 → 0.783 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/markdown/10MiB|6 → 6|4828393.5 → 4904446 (+76052.5, 1.575%)|11568303 → 11568303 (0, 0%)|6552 → 6552 (0, 0%)|6552 → 6552|retained-B: 855872 → 855872 (0, 0%); retained/text-byte: 0.082 → 0.082 (0, 0%)|retained-B≤17825792|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/mixed/100KiB|6 → 6|1472445.5 → 1501645.5 (+29200, 1.983%)|245552 → 245552 (0, 0%)|626 → 626 (0, 0%)|626 → 626|retained-B: 78624 → 78624 (0, 0%); retained/text-byte: 0.767 → 0.767 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/mixed/10MiB|6 → 6|4864274 → 4922754 (+58480, 1.202%)|11533595 → 11533594.5 (-0.5, 0%)|6561 → 6561 (0, 0%)|6561 → 6561|retained-B: 822320 → 822320 (0, 0%); retained/text-byte: 0.078 → 0.078 (0, 0%)|retained-B≤17825792|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-typing-minimap-off/100KiB|6 → 6|7334071 → 7421190.5 (+87119.5, 1.188%)|931024 → 931024 (0, 0%)|2792 → 2792 (0, 0%)|2792 → 2792|edit-delta-B/doc: 188792 → 188792 (0, 0%); retained-B: 367693 → 367640.5 (-52.5, -0.014%); retained/text-byte: 3.59 → 3.59 (0, -0.014%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-typing-minimap-on/100KiB|6 → 6|63270598.5 → 67269057.5 (+3998459, 6.32%)|3669184 → 3669184 (0, 0%)|2810 → 2810 (0, 0%)|2810 → 2810|edit-delta-B/doc: 1479032 → 1479032 (0, 0%); retained-B: 1692480 → 1688134.5 (-4345.5, -0.257%); retained/text-byte: 16.52 → 16.48 (-0.04, -0.242%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-replace-minimap-off/100KiB|6 → 6|2896870.5 → 2904008.5 (+7138, 0.246%)|2894944 → 2894944 (0, 0%)|1230 → 1230 (0, 0%)|1230 → 1230|edit-delta-B/doc: 920856 → 920856 (0, 0%); retained-B: 997211 → 997211 (0, 0%); retained/text-byte: 9.736 → 9.736 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-replace-minimap-on/100KiB|6 → 6|4935205.5 → 4978812 (+43606.5, 0.884%)|5703376 → 5703376 (0, 0%)|1263 → 1263 (0, 0%)|1263 → 1263|edit-delta-B/doc: 2235688 → 2235688 (0, 0%); retained-B: 2369416 → 2369416.5 (+0.5, 0%); retained/text-byte: 23.13 → 23.13 (0, 0%)|retained-B≤2250752|over; retained-B 2.26 MiB > 2.15 MiB (+5%) → over; retained-B 2.26 MiB > 2.15 MiB (+5%)|已有超预算|
|BenchmarkEditorViewMemory/history-branch-minimap-off/100KiB|6 → 6|2561179 → 2617537 (+56358, 2.2%)|1582891 → 1582893 (+2, 0%)|953 → 953 (0, 0%)|953 → 953|edit-delta-B/doc: 353530 → 353531 (+1, 0%); retained-B: 534714 → 534690 (-24, -0.004%); retained/text-byte: 5.22 → 5.22 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-branch-minimap-on/100KiB|6 → 6|4206379.5 → 4252604 (+46224.5, 1.099%)|4373688 → 4373690 (+2, 0%)|984 → 984 (0, 0%)|984 → 984|edit-delta-B/doc: 1662352 → 1662353 (+1, 0%); retained-B: 1900167 → 1900134 (-33, -0.002%); retained/text-byte: 18.55 → 18.55 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-undo-redo-minimap-off/100KiB|6 → 6|2614021.5 → 2663190.5 (+49169, 1.881%)|1575663 → 1575662 (-1, 0%)|936 → 936 (0, 0%)|936 → 936|edit-delta-B/doc: 463964 → 463963.5 (-0.5, 0%); retained-B: 540317 → 540316.5 (-0.5, 0%); retained/text-byte: 5.275 → 5.275 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-undo-redo-minimap-on/100KiB|6 → 6|4487410 → 4562876 (+75466, 1.682%)|4380033 → 4380034.5 (+1.5, 0%)|969 → 969 (0, 0%)|969 → 969|edit-delta-B/doc: 1777525 → 1777525.5 (+0.5, 0%); retained-B: 1911250 → 1911251 (+1, 0%); retained/text-byte: 18.66 → 18.66 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-close-multiple-minimap-off/100KiB|6 → 6|3792225 → 4400819.5 (+608594.5, 16.048%)|2722520 → 2722520 (0, 0%)|2286 → 2286 (0, 0%)|2286 → 2286|after-close-B: 24.975 → 27.19 (+2.215, 8.869%); edit-delta-B/doc: 232869 → 232869 (0, 0%); retained-B: 381939 → 381940 (+1, 0%); retained/text-byte: 3.729 → 3.729 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-close-multiple-minimap-on/100KiB|6 → 6|6065599.5 → 6404725.5 (+339126, 5.591%)|11012648 → 11012648 (0, 0%)|2349 → 2349 (0, 0%)|2349 → 2349|after-close-B: 39.9 → 42.67 (+2.77, 6.942%); edit-delta-B/doc: 1533349 → 1533349 (0, 0%); retained-B: 2597213 → 2597214 (+1, 0%); retained/text-byte: 25.36 → 25.36 (0, 0%)|retained-B≤2250752|over; retained-B 2.48 MiB > 2.15 MiB (+15%) → over; retained-B 2.48 MiB > 2.15 MiB (+15%)|已有超预算|
|BenchmarkEditorViewMemory/history-typing-minimap-off/10MiB|6 → 6|13536264.5 → 15078599.5 (+1542335, 11.394%)|12451613 → 12451615 (+2, 0%)|9714 → 9714 (0, 0%)|9714 → 9714|edit-delta-B/doc: 219992 → 220002 (+10, 0.005%); retained-B: 10982018 → 10938299 (-43719, -0.398%); retained/text-byte: 1.047 → 1.043 (-0.004, -0.382%)|retained-B≤17825792|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-typing-minimap-on/10MiB|6 → 6|68007791.5 → 73777847.5 (+5770056, 8.484%)|15189775.5 → 15189778 (+2.5, 0%)|9732 → 9732 (0, 0%)|9732 → 9732|edit-delta-B/doc: 1510856 → 1510856 (0, 0%); retained-B: 9487896 → 9487896 (0, 0%); retained/text-byte: 0.905 → 0.905 (0, 0%)|retained-B≤17825792|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-replace-minimap-off/10MiB|6 → 6|86140292 → 93110500 (+6970208, 8.092%)|270094133 → 270094134.5 (+1.5, 0%)|53683 → 53683 (0, 0%)|53683 → 53683|edit-delta-B/doc: 44646560 → 44646560 (0, 0%); retained-B: 45568160 → 45568160 (0, 0%); retained/text-byte: 4.346 → 4.346 (0, 0%)|retained-B≤17825792|over; retained-B 43.5 MiB > 17 MiB (+156%) → over; retained-B 43.5 MiB > 17 MiB (+156%)|已有超预算|
|BenchmarkEditorViewMemory/history-replace-minimap-on/10MiB|6 → 6|89294007 → 90699173.5 (+1405166.5, 1.574%)|272902567.5 → 272902570 (+2.5, 0%)|53716 → 53716 (0, 0%)|53716 → 53716|edit-delta-B/doc: 45961392 → 45961392 (0, 0%); retained-B: 46940352 → 46940352 (0, 0%); retained/text-byte: 4.477 → 4.477 (0, 0%)|retained-B≤17825792|over; retained-B 44.8 MiB > 17 MiB (+163%) → over; retained-B 44.8 MiB > 17 MiB (+163%)|已有超预算|
|BenchmarkEditorViewMemory/history-branch-minimap-off/10MiB|6 → 6|47594320.5 → 47890116.5 (+295796, 0.621%)|140886484.5 → 140886486 (+1.5, 0%)|30111 → 30111 (0, 0%)|30111 → 30112|edit-delta-B/doc: 33491216 → 33491216 (0, 0%); retained-B: 42807875 → 42807875 (0, 0%); retained/text-byte: 4.082 → 4.082 (0, 0%)|retained-B≤17825792|over; retained-B 40.8 MiB > 17 MiB (+140%) → over; retained-B 40.8 MiB > 17 MiB (+140%)|已有超预算；分配峰值增加；需复核|
|BenchmarkEditorViewMemory/history-branch-minimap-on/10MiB|6 → 6|49287816.5 → 50564057 (+1276240.5, 2.589%)|143677136 → 143677498 (+362, 0%)|30142 → 30142 (0, 0%)|30142 → 30143|edit-delta-B/doc: 34799965 → 34800144 (+179, 0.001%); retained-B: 44173984 → 43649568 (-524416, -1.187%); retained/text-byte: 4.213 → 4.163 (-0.05, -1.187%)|retained-B≤17825792|over; retained-B 42.1 MiB > 17 MiB (+148%) → over; retained-B 41.6 MiB > 17 MiB (+145%)|已有超预算；分配峰值增加；需复核|
|BenchmarkEditorViewMemory/history-undo-redo-minimap-off/10MiB|6 → 6|48887562.5 → 52682344 (+3794781.5, 7.762%)|140874263.5 → 140874644 (+380.5, 0%)|30086 → 30087 (+1, 0.003%)|30087 → 30087|edit-delta-B/doc: 44644224 → 44644416 (+192, 0%); retained-B: 45565517 → 45565824 (+307, 0.001%); retained/text-byte: 4.345 → 4.345 (0, 0%)|retained-B≤17825792|over; retained-B 43.5 MiB > 17 MiB (+156%) → over; retained-B 43.5 MiB > 17 MiB (+156%)|已有超预算|
|BenchmarkEditorViewMemory/history-undo-redo-minimap-on/10MiB|6 → 6|50420359.5 → 51849911.5 (+1429552, 2.835%)|143678836 → 143678840 (+4, 0%)|30119 → 30119 (0, 0%)|30119 → 30120|edit-delta-B/doc: 45957888 → 45957888 (0, 0%); retained-B: 46936656 → 46936656 (0, 0%); retained/text-byte: 4.476 → 4.476 (0, 0%)|retained-B≤17825792|over; retained-B 44.8 MiB > 17 MiB (+163%) → over; retained-B 44.8 MiB > 17 MiB (+163%)|已有超预算；分配峰值增加；需复核|
|BenchmarkEditorViewMemory/history-close-multiple-minimap-off/10MiB|6 → 6|78371437 → 79998042 (+1626605, 2.076%)|228760250 → 228762109 (+1859, 0.001%)|54780 → 54792 (+12, 0.022%)|54792 → 54805|after-close-B: 768 → 768 (0, 0%); edit-delta-B/doc: 22323525 → 22323525 (0, 0%); retained-B: 30242832 → 30242843 (+11, 0%); retained/text-byte: 2.884 → 2.884 (0, 0%)|retained-B≤17825792|over; retained-B 28.8 MiB > 17 MiB (+70%) → over; retained-B 28.8 MiB > 17 MiB (+70%)|已有超预算；分配峰值增加；需复核|
|BenchmarkEditorViewMemory/history-close-multiple-minimap-on/10MiB|6 → 6|81932937.5 → 86696993 (+4764055.5, 5.815%)|237051314.5 → 237052247.5 (+933, 0%)|54849 → 54855 (+6, 0.011%)|54868 → 54868|after-close-B: 768 → 768 (0, 0%); edit-delta-B/doc: 23624005 → 23624005 (0, 0%); retained-B: 32458106.5 → 32458112 (+5.5, 0%); retained/text-byte: 3.095 → 3.095 (0, 0%)|retained-B≤17825792|over; retained-B 31 MiB > 17 MiB (+82%) → over; retained-B 31 MiB > 17 MiB (+82%)|已有超预算|
|BenchmarkEditorViewReload/go/100KiB|6 → 6|124.7 → 132.7 (+8, 6.415%)|229 → 229 (0, 0%)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewReload/go/10MiB|6 → 6|152.85 → 162.7 (+9.85, 6.444%)|229 → 229 (0, 0%)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewWrapSettle/100KiB|6 → 6|252829.5 → 254265 (+1435.5, 0.568%)|204006 → 203811 (-195, -0.096%)|626.5 → 626 (-0.5, -0.08%)|627 → 628|frames: 1 → 1 (0, 0%); gc-pause-max-ns: 157353.5 → 168916 (+11562.5, 7.348%); max-cpu-ns: 380854.5 → 399833.5 (+18979, 4.983%); mutex-wait-ns: 353820 → 475296 (+121476, 34.333%); over-25ms: 0 → 0 (0, n/a); over-5ms: 0 → 0 (0, n/a); sched-wait-over-1ms: 0 → 0 (0, n/a); sched-wait-over-5ms: 0 → 0 (0, n/a); worst-cpu-ns: 377042 → 374167 (-2875, -0.763%); worst-ns: 445521 → 505250 (+59729, 13.407%)|—|none → none|分配峰值增加；需复核|
|BenchmarkEditorViewWrapSettle/10MiB|6 → 6|18048545 → 20403977 (+2355432, 13.051%)|2635612.5 → 2636950 (+1337.5, 0.051%)|2192 → 2193 (+1, 0.046%)|2192 → 2197|frames: 1119 → 1131 (+12, 1.072%); gc-pause-max-ns: 0 → 0 (0, n/a); max-cpu-ns: 172771 → 202062.5 (+29291.5, 16.954%); mutex-wait-ns: 74664 → 81336 (+6672, 8.936%); over-25ms: 0 → 0 (0, n/a); over-5ms: 0 → 0 (0, n/a); sched-wait-over-1ms: 0 → 0 (0, n/a); sched-wait-over-5ms: 0 → 0 (0, n/a); worst-cpu-ns: 171479 → 199646.5 (+28167.5, 16.426%); worst-ns: 180229 → 224812.5 (+44583.5, 24.737%)|—|none → none|worst-ns 增长；分配峰值增加；需复核|
|BenchmarkEditorViewWorstFrame/open-wrap/100KiB|6 → 6|307093 → 317754 (+10661, 3.472%)|203899.5 → 203121.5 (-778, -0.382%)|628 → 627 (-1, -0.159%)|629 → 627|p99-ns: 270354 → 303666.5 (+33312.5, 12.322%); worst-ns: 427562.5 → 433979 (+6416.5, 1.501%)|—|none → none|阈值内/可能波动|
|BenchmarkEditorViewWorstFrame/open-wrap/10MiB|6 → 6|2547482 → 2577469 (+29987, 1.177%)|285025.5 → 285224 (+198.5, 0.07%)|616 → 616 (0, 0%)|617 → 617|p99-ns: 147687 → 172208.5 (+24521.5, 16.604%); worst-ns: 147687 → 172208.5 (+24521.5, 16.604%)|—|none → none|p99-ns, worst-ns 增长；需复核|
|BenchmarkEditorViewWorstFrame/resize-wrap/100KiB|6 → 6|149466.5 → 153647.5 (+4181, 2.797%)|636 → 637 (+1, 0.157%)|30 → 30 (0, 0%)|30 → 30|p99-ns: 192979.5 → 205916.5 (+12937, 6.704%); worst-ns: 229833.5 → 249063 (+19229.5, 8.367%)|—|none → none|阈值内/可能波动|
|BenchmarkEditorViewWorstFrame/resize-wrap/10MiB|6 → 6|38723 → 38936 (+213, 0.55%)|620 → 620.5 (+0.5, 0.081%)|30 → 30 (0, 0%)|30 → 30|p99-ns: 44062.5 → 46313 (+2250.5, 5.108%); worst-ns: 51416.5 → 60542 (+9125.5, 17.748%)|—|none → none|worst-ns 增长；需复核|
|BenchmarkEditorViewWorstFrame/jump-wrap/100KiB|6 → 6|43358.5 → 43792 (+433.5, 1%)|5345 → 5369.5 (+24.5, 0.458%)|78.5 → 78 (-0.5, -0.637%)|82 → 86|p99-ns: 56687.5 → 61375 (+4687.5, 8.269%); worst-ns: 175375 → 236729 (+61354, 34.984%)|—|none → none|分配峰值增加；需复核|
|BenchmarkEditorViewWorstFrame/jump-wrap/10MiB|6 → 6|37120 → 37653.5 (+533.5, 1.437%)|6969 → 6973 (+4, 0.057%)|69.5 → 70 (+0.5, 0.719%)|71 → 71|p99-ns: 57708 → 60542 (+2834, 4.911%); worst-ns: 131583.5 → 149437.5 (+17854, 13.569%)|—|none → none|阈值内/可能波动|
|BenchmarkEditorViewWorstFrame/jump/100KiB|6 → 6|38809 → 39513.5 (+704.5, 1.815%)|2148 → 2133 (-15, -0.698%)|15 → 15 (0, 0%)|16 → 16|p99-ns: 48667 → 53417 (+4750, 9.76%); worst-ns: 243812 → 172979 (-70833, -29.052%)|—|none → none|阈值内/可能波动|
|BenchmarkEditorViewWorstFrame/jump/10MiB|6 → 6|28359.5 → 29730.5 (+1371, 4.834%)|2798 → 2804.5 (+6.5, 0.232%)|14 → 14 (0, 0%)|14 → 14|p99-ns: 38520.5 → 41708.5 (+3188, 8.276%); worst-ns: 62167 → 96458 (+34291, 55.159%)|—|none → none|worst-ns 增长；需复核|
|BenchmarkEditorViewWorstFrame/fold/100KiB|6 → 6|33702 → 33452.5 (-249.5, -0.74%)|4216.5 → 4101.5 (-115, -2.727%)|39 → 37 (-2, -5.128%)|40 → 40|p99-ns: 46666.5 → 49833.5 (+3167, 6.786%); worst-ns: 114708.5 → 163833.5 (+49125, 42.826%)|—|none → none|阈值内/可能波动|
|BenchmarkEditorViewWorstFrame/fold/10MiB|6 → 6|26152 → 26248.5 (+96.5, 0.369%)|3825.5 → 3824 (-1.5, -0.039%)|30 → 30 (0, 0%)|30 → 30|p99-ns: 43208 → 44271 (+1063, 2.46%); worst-ns: 88875 → 98166.5 (+9291.5, 10.455%)|—|none → none|阈值内/可能波动|

### workbench (36)

|场景|样本|ns/op|B/op|allocs/op|最大 allocs/op|专项指标|预算|判定|结论|
|---|---|---|---|---|---|---|---|---|---|
|BenchmarkWorkbenchStartup/welcome|6 → 6|5341580 → 4442114.5 (-899465.5, -16.839%)|2372993 → 2373128 (+135, 0.006%)|1325.5 → 1327.5 (+2, 0.151%)|1567 → 1408||ns≤50000000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkWorkbenchOpenProject/tree/1000files|6 → 6|12035727 → 11105691.5 (-930035.5, -7.727%)|4814843 → 4699321 (-115522, -2.399%)|1986.5 → 1859 (-127.5, -6.418%)|2089 → 2165||ns≤10000000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|分配峰值增加；需复核|
|BenchmarkWorkbenchOpenProject/tree/20000files|6 → 6|12474621 → 11100580.5 (-1374040.5, -11.015%)|4818175 → 4729567.5 (-88607.5, -1.839%)|1774 → 1681 (-93, -5.242%)|1876 → 2069||ns≤10000000 (CPU 不符，未判); scale≤1.5|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchTreeExpand/folder100/1000rows|6 → 6|1247632 → 1272795.5 (+25163.5, 2.017%)|144284.5 → 144929 (+644.5, 0.447%)|676 → 678 (+2, 0.296%)|679 → 679||ns≤16600000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|阈值内/可能波动|
|BenchmarkWorkbenchTreeExpand/folder100/20000rows|6 → 6|1324648 → 1299719 (-24929, -1.882%)|225580 → 223356.5 (-2223.5, -0.986%)|1009.5 → 1004 (-5.5, -0.545%)|1026 → 1027||ns≤16600000 (CPU 不符，未判); scale≤1.5|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchTreeSelect/click/1000rows|6 → 6|1645131 → 1501296 (-143835, -8.743%)|120832 → 121317 (+485, 0.401%)|717 → 729.5 (+12.5, 1.743%)|726 → 734||ns≤2000000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|分配峰值增加；需复核|
|BenchmarkWorkbenchTreeSelect/click/20000rows|6 → 6|1929788 → 1604688 (-325100, -16.846%)|263772 → 215503 (-48269, -18.3%)|1253 → 1101 (-152, -12.131%)|1338 → 1133||ns≤2000000 (CPU 不符，未判); scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkWorkbenchTreeScroll/wheel/1000rows|6 → 6|264494.5 → 258040.5 (-6454, -2.44%)|13365.5 → 13215.5 (-150, -1.122%)|87 → 87 (0, 0%)|88 → 88||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkWorkbenchTreeScroll/wheel/20000rows|6 → 6|270340.5 → 314575.5 (+44235, 16.363%)|29220 → 33750 (+4530, 15.503%)|151.5 → 169 (+17.5, 11.551%)|167 → 182||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤1.5|within → within|明显变慢；B/op, allocs/op 增长；分配峰值增加；需复核|
|BenchmarkWorkbenchSearch/warm/1000files|6 → 6|9706744.5 → 10340805 (+634060.5, 6.532%)|35849.5 → 35849 (-0.5, -0.001%)|318 → 318 (0, 0%)|320 → 323||ns≤50000000 (CPU 不符，未判); scale≤4|unjudged → unjudged|分配峰值增加；需复核|
|BenchmarkWorkbenchSearch/cold/1000files|6 → 6|16059281.5 → 15673820 (-385461.5, -2.4%)|37210.5 → 37238.5 (+28, 0.075%)|338 → 338 (0, 0%)|348 → 348||ns≤1000000000 (CPU 不符，未判); scale≤25|unjudged → unjudged|阈值内/可能波动|
|BenchmarkWorkbenchSearch/warm/20000files|6 → 6|53106062.5 → 53987958.5 (+881896, 1.661%)|106688 → 106505 (-183, -0.172%)|613 → 608 (-5, -0.816%)|623 → 623||ns≤50000000 (CPU 不符，未判); scale≤4|over; scale 5.47x vs 1000files > 4x → over; scale 5.22x vs 1000files > 4x|已有超预算|
|BenchmarkWorkbenchSearch/cold/20000files|6 → 6|173225532 → 210497968.5 (+37272436.5, 21.517%)|107632 → 107648 (+16, 0.015%)|625 → 625.5 (+0.5, 0.08%)|627 → 647||ns≤1000000000 (CPU 不符，未判); scale≤25|within → within|明显变慢；分配峰值增加；需复核|
|BenchmarkWorkbenchOutputAppend/line/0lines|6 → 6|211111.5 → 243903 (+32791.5, 15.533%)|7768.5 → 8045.5 (+277, 3.566%)|108 → 109 (+1, 0.926%)|108 → 109|MB/s: 0.35 → 0.3 (-0.05, -14.286%)|ns≤1000000 (CPU 不符，未判); B≤65536; scale≤1.5|within → within|明显变慢；分配峰值增加；需复核|
|BenchmarkWorkbenchOutputAppend/line/4000lines|6 → 6|225368.5 → 263244.5 (+37876, 16.806%)|9962 → 10031.5 (+69.5, 0.698%)|134 → 135 (+1, 0.746%)|135 → 135|MB/s: 0.33 → 0.28 (-0.05, -15.152%)|ns≤1000000 (CPU 不符，未判); B≤65536; scale≤1.5|within → within|明显变慢；需复核|
|BenchmarkWorkbenchOutputAppend/64KiB/0lines|6 → 6|1724134.5 → 1734807.5 (+10673, 0.619%)|1075060.5 → 1074255 (-805.5, -0.075%)|2896 → 2896.5 (+0.5, 0.017%)|2898 → 2898|MB/s: 38.04 → 37.805 (-0.235, -0.618%)|ns≤8300000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|阈值内/可能波动|
|BenchmarkWorkbenchOutputAppend/64KiB/4000lines|6 → 6|1752976.5 → 1716792 (-36184.5, -2.064%)|1086077 → 1086628 (+551, 0.051%)|2883 → 2883 (0, 0%)|2888 → 2885|MB/s: 37.42 → 38.2 (+0.78, 2.084%)|ns≤8300000 (CPU 不符，未判); scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkWorkbenchOutputScroll/wheel/4000lines|6 → 6|213975 → 222644 (+8669, 4.051%)|7072 → 7069 (-3, -0.042%)|102 → 102 (0, 0%)|103 → 102||ns≤1000000 (CPU 不符，未判); B≤65536|within → within|阈值内/可能波动|
|BenchmarkWorkbenchType/plain/100KiB|6 → 6|670037 → 662444 (-7593, -1.133%)|17054.5 → 16288.5 (-766, -4.491%)|146.5 → 151 (+4.5, 3.072%)|157 → 154||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|阈值内/可能波动|
|BenchmarkWorkbenchType/plain/10MiB|6 → 6|650072 → 651618 (+1546, 0.238%)|41698.5 → 41099.5 (-599, -1.437%)|137 → 136 (-1, -0.73%)|141 → 140||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|阈值内/可能波动|
|BenchmarkWorkbenchType/breakpoint/100KiB|6 → 6|646997 → 657029.5 (+10032.5, 1.551%)|18600 → 18523 (-77, -0.414%)|152.5 → 154 (+1.5, 0.984%)|157 → 161||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchType/breakpoint/10MiB|6 → 6|659154.5 → 630743 (-28411.5, -4.31%)|27687 → 41219.5 (+13532.5, 48.877%)|144.5 → 135 (-9.5, -6.574%)|148 → 143||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|阈值内/可能波动|
|BenchmarkWorkbenchType/breakpointBelow/100KiB|6 → 6|683621 → 723187 (+39566, 5.788%)|22957.5 → 22495 (-462.5, -2.015%)|185 → 184.5 (-0.5, -0.27%)|190 → 191||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchType/breakpointBelow/10MiB|6 → 6|666725.5 → 702774 (+36048.5, 5.407%)|45954 → 30454.5 (-15499.5, -33.728%)|170 → 169.5 (-0.5, -0.294%)|175 → 176||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchType/breakpointEnd/100KiB|6 → 6|682570.5 → 671109 (-11461.5, -1.679%)|22726.5 → 22156 (-570.5, -2.51%)|185 → 181.5 (-3.5, -1.892%)|193 → 184||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|阈值内/可能波动|
|BenchmarkWorkbenchType/breakpointEnd/10MiB|6 → 6|662975.5 → 669329.5 (+6354, 0.958%)|45092.5 → 46402 (+1309.5, 2.904%)|167 → 169 (+2, 1.198%)|176 → 174||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|阈值内/可能波动|
|BenchmarkWorkbenchTypeLayers/window/100KiB|6 → 6|61640.5 → 61703 (+62.5, 0.101%)|6001.5 → 6498 (+496.5, 8.273%)|52.5 → 58 (+5.5, 10.476%)|58 → 60|dispatch-ns/op: 4454 → 4769.5 (+315.5, 7.084%); hits/frame: 1 → 1 (0, 0%); late-ns/op: 22.71 → 22.72 (+0.01, 0.044%); late-paints/op: 0 → 0 (0, n/a); p95-ns: 71228.5 → 71333.5 (+105, 0.147%); paint-ns/op: 44857.5 → 43442.5 (-1415, -3.154%); paints/op: 1 → 1 (0, 0%); publish-ns/op: 12622 → 12885.5 (+263.5, 2.088%); rects/frame: 5 → 5 (0, 0%); texts/frame: 72 → 72 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchTypeLayers/window/10MiB|6 → 6|46046.5 → 43341 (-2705.5, -5.876%)|3896.5 → 3890.5 (-6, -0.154%)|23 → 23 (0, 0%)|24 → 24|dispatch-ns/op: 5496.5 → 5327.5 (-169, -3.075%); hits/frame: 1 → 1 (0, 0%); late-ns/op: 23.75 → 26.465 (+2.715, 11.432%); late-paints/op: 0 → 0 (0, n/a); p95-ns: 56521 → 53562.5 (-2958.5, -5.234%); paint-ns/op: 28002.5 → 26115.5 (-1887, -6.739%); paints/op: 1 → 1 (0, 0%); publish-ns/op: 12232 → 11836 (-396, -3.237%); rects/frame: 5 → 5 (0, 0%); texts/frame: 72 → 72 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|阈值内/可能波动|
|BenchmarkWorkbenchTypeLayers/workbench/100KiB|6 → 6|665799.5 → 649550 (-16249.5, -2.441%)|16293.5 → 16198 (-95.5, -0.586%)|154 → 152 (-2, -1.299%)|156 → 160|dispatch-ns/op: 7234 → 6718 (-516, -7.133%); hits/frame: 55 → 55 (0, 0%); late-ns/op: 180265.5 → 172452.5 (-7813, -4.334%); late-paints/op: 0.831 → 0.822 (-0.008, -0.999%); p95-ns: 506937.5 → 488125 (-18812.5, -3.711%); paint-ns/op: 367828 → 362981 (-4847, -1.318%); paints/op: 1.01 → 1.011 (+0, 0.049%); publish-ns/op: 108432 → 106915 (-1517, -1.399%); rects/frame: 40.5 → 40 (-0.5, -1.235%); texts/frame: 80 → 80 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchTypeLayers/workbench/10MiB|6 → 6|651545 → 656807 (+5262, 0.808%)|37708 → 23357 (-14351, -38.058%)|139 → 142 (+3, 2.158%)|144 → 148|dispatch-ns/op: 8102 → 7689 (-413, -5.098%); hits/frame: 55 → 55 (0, 0%); late-ns/op: 178305 → 185647.5 (+7342.5, 4.118%); late-paints/op: 0.858 → 0.889 (+0.032, 3.714%); p95-ns: 487167 → 484459 (-2708, -0.556%); paint-ns/op: 354888 → 354880 (-8, -0.002%); paints/op: 1.006 → 1.008 (+0.002, 0.149%); publish-ns/op: 106618.5 → 106808 (+189.5, 0.178%); rects/frame: 40 → 40 (0, 0%); texts/frame: 80 → 80 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchTypeLayers/console/100KiB|6 → 6|656914.5 → 656388.5 (-526, -0.08%)|19788.5 → 19591.5 (-197, -0.996%)|262 → 259 (-3, -1.145%)|277 → 267|dispatch-ns/op: 6339.5 → 6517 (+177.5, 2.8%); hits/frame: 68 → 68 (0, 0%); late-ns/op: 220835 → 216625.5 (-4209.5, -1.906%); late-paints/op: 0.837 → 0.821 (-0.017, -1.983%); p95-ns: 448146 → 450604 (+2458, 0.548%); paint-ns/op: 303157.5 → 304898 (+1740.5, 0.574%); paints/op: 1.006 → 1.006 (0, 0%); publish-ns/op: 126743.5 → 127709.5 (+966, 0.762%); rects/frame: 38 → 38 (0, 0%); texts/frame: 72 → 72 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|阈值内/可能波动|
|BenchmarkWorkbenchTypeLayers/console/10MiB|6 → 6|646075 → 644440 (-1635, -0.253%)|19716 → 44115 (+24399, 123.752%)|248.5 → 249 (+0.5, 0.201%)|256 → 256|dispatch-ns/op: 7266 → 7194.5 (-71.5, -0.984%); hits/frame: 68 → 68 (0, 0%); late-ns/op: 214763.5 → 214890.5 (+127, 0.059%); late-paints/op: 0.815 → 0.822 (+0.007, 0.915%); p95-ns: 442854.5 → 446104.5 (+3250, 0.734%); paint-ns/op: 292805.5 → 295023.5 (+2218, 0.757%); paints/op: 1.003 → 1.003 (0, 0%); publish-ns/op: 126411 → 127752.5 (+1341.5, 1.061%); rects/frame: 38 → 38 (0, 0%); texts/frame: 72 → 72 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|阈值内/可能波动|
|BenchmarkWorkbenchTypeLayers/output/100KiB|6 → 6|679979.5 → 679167.5 (-812, -0.119%)|23214 → 23030.5 (-183.5, -0.79%)|291 → 291.5 (+0.5, 0.172%)|302 → 298|dispatch-ns/op: 6505 → 6301 (-204, -3.136%); hits/frame: 68 → 68 (0, 0%); late-ns/op: 218580.5 → 220745.5 (+2165, 0.99%); late-paints/op: 0.819 → 0.827 (+0.008, 1.013%); p95-ns: 457000 → 452479 (-4521, -0.989%); paint-ns/op: 305925.5 → 304662.5 (-1263, -0.413%); paints/op: 1.005 → 1.006 (+0.001, 0.1%); publish-ns/op: 127827 → 127650 (-177, -0.138%); rects/frame: 38 → 38 (0, 0%); texts/frame: 72 → 72 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|阈值内/可能波动|
|BenchmarkWorkbenchTypeLayers/output/10MiB|6 → 6|674204.5 → 668681.5 (-5523, -0.819%)|35802 → 35523 (-279, -0.779%)|284 → 282 (-2, -0.704%)|285 → 286|dispatch-ns/op: 6989.5 → 6979.5 (-10, -0.143%); hits/frame: 68 → 68 (0, 0%); late-ns/op: 225149.5 → 220560.5 (-4589, -2.038%); late-paints/op: 0.843 → 0.828 (-0.015, -1.732%); p95-ns: 449854.5 → 436188 (-13666.5, -3.038%); paint-ns/op: 294092 → 291997 (-2095, -0.712%); paints/op: 1.004 → 1.005 (+0.001, 0.1%); publish-ns/op: 126383.5 → 126611 (+227.5, 0.18%); rects/frame: 38 → 38.5 (+0.5, 1.316%); texts/frame: 72 → 72 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchAgentStream/delta/10turns|6 → 6|360766 → 352041 (-8725, -2.418%)|42893.5 → 42896 (+2.5, 0.006%)|231 → 231 (0, 0%)|231 → 231||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkWorkbenchAgentStream/delta/400turns|6 → 6|403574 → 402767.5 (-806.5, -0.2%)|104829.5 → 104821.5 (-8, -0.008%)|464 → 464 (0, 0%)|464 → 464||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤1.5|within → within|阈值内/可能波动|

### special (28)

|场景|样本|ns/op|B/op|allocs/op|最大 allocs/op|专项指标|预算|判定|结论|
|---|---|---|---|---|---|---|---|---|---|
|BenchmarkOpenProjectWithSyntheticBuildBackend|6 → 6|14030777 → 14280085 (+249308, 1.777%)|5398307.5 → 5372944 (-25363.5, -0.47%)|3977 → 3919.5 (-57.5, -1.446%)|4578 → 4135||—|none → none|阈值内/可能波动|
|BenchmarkProjectTreeFirstExpand500|6 → 6|5100791.5 → 5137269.5 (+36478, 0.715%)|15745635.5 → 15764008.5 (+18373, 0.117%)|3933 → 3976 (+43, 1.093%)|3954 → 3993||—|none → none|分配峰值增加；需复核|
|BenchmarkProjectTreeResize1000|6 → 6|321164 → 322435.5 (+1271.5, 0.396%)|8816.5 → 9084 (+267.5, 3.034%)|78 → 79 (+1, 1.282%)|79 → 79||—|none → none|阈值内/可能波动|
|BenchmarkGitPanels/CommitPaint/1000changes|6 → 6|242846.5 → 274486 (+31639.5, 13.029%)|7056 → 7056 (0, 0%)|131 → 131 (0, 0%)|131 → 131||—|none → none|阈值内/可能波动|
|BenchmarkGitPanels/CommitScroll/1000changes|6 → 6|285642 → 286769 (+1127, 0.395%)|11169.5 → 11172 (+2.5, 0.022%)|138.5 → 139 (+0.5, 0.361%)|139 → 139||—|none → none|阈值内/可能波动|
|BenchmarkGitPanels/DiffPaint/5000lines|6 → 6|383931.5 → 388654.5 (+4723, 1.23%)|7616 → 7616 (0, 0%)|155 → 155 (0, 0%)|155 → 155||—|none → none|阈值内/可能波动|
|BenchmarkGitPanels/DiffScroll/5000lines|6 → 6|423444 → 422517 (-927, -0.219%)|8112 → 8112 (0, 0%)|157 → 157 (0, 0%)|157 → 157||—|none → none|阈值内/可能波动|
|BenchmarkVcsChangeLists/Paint/1000changes|6 → 6|238829 → 240006.5 (+1177.5, 0.493%)|4432 → 4432 (0, 0%)|79 → 79 (0, 0%)|82 → 82||—|none → none|阈值内/可能波动|
|BenchmarkVcsChangeLists/Scroll/1000changes|6 → 6|287456 → 285403.5 (-2052.5, -0.714%)|11692 → 11689.5 (-2.5, -0.021%)|91 → 91 (0, 0%)|91 → 91||—|none → none|阈值内/可能波动|
|BenchmarkGitLogAppend100/Projection/1000|6 → 6|4676173 → 4726134 (+49961, 1.068%)|2450221 → 2452786 (+2565, 0.105%)|12060 → 12060 (0, 0%)|12061 → 12062||—|none → none|分配峰值增加；需复核|
|BenchmarkGitLogAppend100/Page/1000|6 → 6|4878018 → 4866963.5 (-11054.5, -0.227%)|2837792 → 2824616.5 (-13175.5, -0.464%)|12250.5 → 12250.5 (0, 0%)|12252 → 12252|publish-ns/op: 2817 → 2703.5 (-113.5, -4.029%)|—|none → none|阈值内/可能波动|
|BenchmarkGitLogAppend100/Projection/5000|6 → 6|22189527 → 22331620.5 (+142093.5, 0.64%)|13288257 → 12801201.5 (-487055.5, -3.665%)|55725.5 → 55718.5 (-7, -0.013%)|55727 → 55725||—|none → none|阈值内/可能波动|
|BenchmarkGitLogAppend100/Page/5000|6 → 6|22317747.5 → 22538071 (+220323.5, 0.987%)|14308729 → 13949115.5 (-359613.5, -2.513%)|55810.5 → 55806.5 (-4, -0.007%)|55813 → 55814|publish-ns/op: 3546 → 3452 (-94, -2.651%)|—|none → none|分配峰值增加；需复核|
|BenchmarkGitLogAppend100/Projection/10000|6 → 6|44480825 → 44516787.5 (+35962.5, 0.081%)|29281115 → 28615178.5 (-665936.5, -2.274%)|110349 → 110341.5 (-7.5, -0.007%)|110362 → 110362||—|none → none|阈值内/可能波动|
|BenchmarkGitLogAppend100/Page/10000|6 → 6|45383266.5 → 45869691.5 (+486425, 1.072%)|32362884.5 → 31697490.5 (-665394, -2.056%)|110472.5 → 110466.5 (-6, -0.005%)|110484 → 110480|publish-ns/op: 4525 → 4150 (-375, -8.287%)|—|none → none|阈值内/可能波动|
|BenchmarkGitLogSteady/Rows10k/query=|6 → 6|21.58 → 21.9 (+0.32, 1.483%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkGitLogSteady/Rows10k/query=topic09|6 → 6|22.255 → 21.785 (-0.47, -2.112%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkGitLogSteady/Selection10k|6 → 6|194.6 → 196.25 (+1.65, 0.848%)|272 → 272 (0, 0%)|2 → 2 (0, 0%)|2 → 2||—|none → none|阈值内/可能波动|
|BenchmarkGitLogSteady/Paint10kRefs50kCommits|6 → 6|303374.5 → 304089.5 (+715, 0.236%)|5787 → 5774 (-13, -0.225%)|83 → 83 (0, 0%)|84 → 83||—|none → none|阈值内/可能波动|
|BenchmarkLargeDocumentWindow/wheel/10MiB|6 → 6|484849 → 483460 (-1389, -0.286%)|5775.5 → 6004.5 (+229, 3.965%)|112 → 107.5 (-4.5, -4.018%)|113 → 113|p99-ns: 556353.5 → 557749.5 (+1396, 0.251%); worst-ns: 617000 → 619583.5 (+2583.5, 0.419%)|—|none → none|阈值内/可能波动|
|BenchmarkLargeDocumentWindow/fling/10MiB|6 → 6|976864.5 → 971492.5 (-5372, -0.55%)|11395 → 11391.5 (-3.5, -0.031%)|171 → 171 (0, 0%)|171 → 171|p99-ns: 1701542 → 1676583 (-24959, -1.467%); worst-ns: 1792375 → 1721313 (-71062, -3.965%)|—|none → none|阈值内/可能波动|
|BenchmarkMarkdownEditing/selection/5actions|6 → 6|640640 → 642714 (+2074, 0.324%)|66422.5 → 66429 (+6.5, 0.01%)|252 → 252 (0, 0%)|253 → 253||—|none → none|阈值内/可能波动|
|BenchmarkMarkdownEditing/slashInput/6headings|6 → 6|689365.5 → 686946 (-2419.5, -0.351%)|19756.5 → 19755 (-1.5, -0.008%)|276 → 276 (0, 0%)|276 → 276||—|none → none|阈值内/可能波动|
|BenchmarkMarkdownEditing/slashPaint/13items|6 → 6|244027 → 244500 (+473, 0.194%)|2922 → 2922 (0, 0%)|73 → 73 (0, 0%)|73 → 73||—|none → none|阈值内/可能波动|
|BenchmarkPluginProcessView/Paint/1000rows|6 → 6|158728 → 158515 (-213, -0.134%)|2112 → 2112 (0, 0%)|43 → 43 (0, 0%)|43 → 43||—|none → none|阈值内/可能波动|
|BenchmarkChromeEditorScroll/default|6 → 6|358905.5 → 368387 (+9481.5, 2.642%)|12019.5 → 13221.5 (+1202, 10%)|74.5 → 74.5 (0, 0%)|78 → 80||—|none → none|分配峰值增加；需复核|
|BenchmarkChromeEditorScroll/rebound|6 → 6|367542 → 371262 (+3720, 1.012%)|10091.5 → 11046.5 (+955, 9.463%)|74 → 75.5 (+1.5, 2.027%)|78 → 77||—|none → none|阈值内/可能波动|
|BenchmarkChromeTooltips|6 → 6|35.05 → 35.165 (+0.115, 0.328%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|

### encoding (9)

|场景|样本|ns/op|B/op|allocs/op|最大 allocs/op|专项指标|预算|判定|结论|
|---|---|---|---|---|---|---|---|---|---|
|BenchmarkLargeDocumentEncoding/read/gbk/64MiB|6 → 6|334288812.5 → 331741208.5 (-2547604, -0.762%)|387589888 → 386892672 (-697216, -0.18%)|40141 → 40148 (+7, 0.017%)|40215 → 40608|MB/s: 185.78 → 187.205 (+1.425, 0.767%)|—|none → none|分配峰值增加；需复核|
|BenchmarkLargeDocumentEncoding/firstFrame/gbk/64MiB|6 → 6|347938687 → 346439771 (-1498916, -0.431%)|401989888 → 402838252 (+848364, 0.211%)|48565 → 48807 (+242, 0.498%)|48752 → 49007|MB/s: 178.49 → 179.265 (+0.775, 0.434%)|—|none → none|分配峰值增加；需复核|
|BenchmarkLargeDocumentEncoding/write/gbk/64MiB|6 → 6|1450571104 → 1448475354.5 (-2095749.5, -0.144%)|352929524 → 350547008 (-2382516, -0.675%)|1456 → 1446.5 (-9.5, -0.652%)|1464 → 1456|MB/s: 42.815 → 42.88 (+0.065, 0.152%)|—|none → none|阈值内/可能波动|
|BenchmarkLargeDocumentEncoding/read/utf-16le/64MiB|6 → 6|412413416.5 → 409593208.5 (-2820208, -0.684%)|527339424 → 527339416 (-8, 0%)|41296.5 → 41297.5 (+1, 0.002%)|41305 → 41309|MB/s: 276.905 → 278.81 (+1.905, 0.688%)|—|none → none|分配峰值增加；需复核|
|BenchmarkLargeDocumentEncoding/firstFrame/utf-16le/64MiB|6 → 6|429133958 → 434535750 (+5401792, 1.259%)|544554596 → 543978684 (-575912, -0.106%)|49914.5 → 49951 (+36.5, 0.073%)|49998 → 50235|MB/s: 266.115 → 262.81 (-3.305, -1.242%)|—|none → none|分配峰值增加；需复核|
|BenchmarkLargeDocumentEncoding/write/utf-16le/64MiB|6 → 6|477961271 → 483520312.5 (+5559041.5, 1.163%)|471573952 → 472769156 (+1195204, 0.253%)|1451.5 → 1461 (+9.5, 0.654%)|1461 → 1469|MB/s: 238.93 → 236.18 (-2.75, -1.151%)|—|none → none|分配峰值增加；需复核|
|BenchmarkLargeDocumentEncoding/read/utf-8-bom/64MiB|6 → 6|68709625 → 69998229 (+1288604, 1.875%)|85071976 → 85072312 (+336, 0%)|38763 → 38771.5 (+8.5, 0.022%)|38773 → 38777|MB/s: 976.705 → 959.21 (-17.495, -1.791%)|—|none → none|分配峰值增加；需复核|
|BenchmarkLargeDocumentEncoding/firstFrame/utf-8-bom/64MiB|6 → 6|80141396 → 91816146 (+11674750, 14.568%)|95070248 → 95219464 (+149216, 0.157%)|45775 → 46090 (+315, 0.688%)|45929 → 46173|MB/s: 837.445 → 733.765 (-103.68, -12.381%)|—|none → none|分配峰值增加；需复核|
|BenchmarkLargeDocumentEncoding/write/utf-8-bom/64MiB|6 → 6|28635875 → 28638667 (+2792, 0.01%)|9092976 → 9089984 (-2992, -0.033%)|118 → 110 (-8, -6.78%)|118 → 118|MB/s: 2343.53 → 2343.3 (-0.23, -0.01%)|—|none → none|阈值内/可能波动|

### modules (61)

|场景|样本|ns/op|B/op|allocs/op|最大 allocs/op|专项指标|预算|判定|结论|
|---|---|---|---|---|---|---|---|---|---|
|BenchmarkDocBlockPaint|6 → 6|9908.5 → 9959 (+50.5, 0.51%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkDocBlockScroll|6 → 6|9919 → 10292 (+373, 3.76%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkTableScroll|6 → 6|190783.5 → 191579 (+795.5, 0.417%)|8601.5 → 8603.5 (+2, 0.023%)|231 → 231 (0, 0%)|231 → 231||—|none → none|阈值内/可能波动|
|BenchmarkTableKeyDown|6 → 6|374857.5 → 370727.5 (-4130, -1.102%)|21547 → 21546.5 (-0.5, -0.002%)|611 → 611 (0, 0%)|611 → 611||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/GitStatus/2000files|6 → 6|10757941.5 → 10142046 (-615895.5, -5.725%)|105771.5 → 105832 (+60.5, 0.057%)|183 → 184 (+1, 0.546%)|194 → 195||—|none → none|分配峰值增加；需复核|
|BenchmarkCoreCommand/GitDiff/2000lines|6 → 6|9520616 → 9647614 (+126998, 1.334%)|2027582 → 2027028 (-554, -0.027%)|12790 → 12784 (-6, -0.047%)|12799 → 12805||—|none → none|分配峰值增加；需复核|
|BenchmarkCoreCommand/GitHistoryPage/100|6 → 6|8351559.5 → 8506490 (+154930.5, 1.855%)|118095.5 → 118554.5 (+459, 0.389%)|468 → 467.5 (-0.5, -0.107%)|474 → 472||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/GitCommitFiles|6 → 6|4321174 → 5125539 (+804365, 18.615%)|1503.5 → 1448 (-55.5, -3.691%)|19 → 19 (0, 0%)|21 → 20||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/GitReferences/100|6 → 6|29714309.5 → 38328068 (+8613758.5, 28.989%)|69455 → 69913 (+458, 0.659%)|241.5 → 242 (+0.5, 0.207%)|257 → 259||—|none → none|明显变慢；分配峰值增加；需复核|
|BenchmarkCoreCommand/GitBlame/2000lines|6 → 6|41913139 → 40902402.5 (-1010736.5, -2.412%)|796530.5 → 796980 (+449.5, 0.056%)|39 → 39 (0, 0%)|50 → 50||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/GitGraph/5000|6 → 6|20113873 → 20190585.5 (+76712.5, 0.381%)|12553944 → 11741312 (-812632, -6.473%)|49607.5 → 49593 (-14.5, -0.029%)|49649 → 49634||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/ListDirectories/2000files|6 → 6|10943187.5 → 11187262.5 (+244075, 2.23%)|877046 → 877043 (-3, 0%)|4231.5 → 4231.5 (0, 0%)|4239 → 4241||—|none → none|分配峰值增加；需复核|
|BenchmarkCoreCommand/ReadFile/2000lines|6 → 6|196362 → 195940.5 (-421.5, -0.215%)|95640.5 → 95650 (+9.5, 0.01%)|22 → 22 (0, 0%)|22 → 22||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/ProjectTreeRows/20000|6 → 6|8059795 → 8232669.5 (+172874.5, 2.145%)|6144050.5 → 6063009.5 (-81041, -1.319%)|120.5 → 120.5 (0, 0%)|130 → 126||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/MarkdownEditPlan|6 → 6|7875.5 → 8182 (+306.5, 3.892%)|1657 → 1657 (0, 0%)|20 → 20 (0, 0%)|20 → 20||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/MarkdownOutline/500|6 → 6|2266699.5 → 2367434.5 (+100735, 4.444%)|598808.5 → 600270 (+1461.5, 0.244%)|531 → 531 (0, 0%)|532 → 532||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/ClassifyNavigationTarget|6 → 6|6849.5 → 7001 (+151.5, 2.212%)|1656.5 → 1656.5 (0, 0%)|18 → 18 (0, 0%)|18 → 18||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/HoverDoc|6 → 6|225424.5 → 227472 (+2047.5, 0.908%)|93293.5 → 93296.5 (+3, 0.003%)|283.5 → 284 (+0.5, 0.176%)|284 → 284||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/MergeCompletions/4000|6 → 6|323492.5 → 325354.5 (+1862, 0.576%)|221328 → 221907.5 (+579.5, 0.262%)|37 → 37 (0, 0%)|37 → 37||—|none → none|阈值内/可能波动|
|BenchmarkCoreToggleLineComment/100KiB|6 → 6|259921.5 → 259038.5 (-883, -0.34%)|243832.5 → 249719.5 (+5887, 2.414%)|15 → 15 (0, 0%)|15 → 16|MB/s: 394.005 → 395.345 (+1.34, 0.34%)|—|none → none|分配峰值增加；需复核|
|BenchmarkCoreToggleLineComment/1MiB|6 → 6|2646495 → 2641338 (-5157, -0.195%)|2651840 → 2608824.5 (-43015.5, -1.622%)|20 → 19.5 (-0.5, -2.5%)|21 → 20|MB/s: 396.22 → 396.99 (+0.77, 0.194%)|—|none → none|阈值内/可能波动|
|BenchmarkCoreToggleLineComment/8MiB|6 → 6|22995970 → 23114660 (+118690, 0.516%)|21470276 → 24621129 (+3150853, 14.675%)|21.5 → 25.5 (+4, 18.605%)|25 → 29|MB/s: 364.785 → 362.915 (-1.87, -0.513%)|—|none → none|分配峰值增加；需复核|
|BenchmarkOutputEncodingBridge/ascii/4096/text|6 → 6|2866885.5 → 2958032 (+91146.5, 3.179%)|1924136 → 1924697 (+561, 0.029%)|1523.5 → 1525 (+1.5, 0.098%)|1527 → 1527|MB/s: 91.46 → 88.64 (-2.82, -3.083%)|—|none → none|阈值内/可能波动|
|BenchmarkOutputEncodingBridge/ascii/4096/bytes|6 → 6|3421356 → 3479701.5 (+58345.5, 1.705%)|2634695 → 2635005.5 (+310.5, 0.012%)|1661 → 1660.5 (-0.5, -0.03%)|1666 → 1661|MB/s: 76.635 → 75.355 (-1.28, -1.67%)|—|none → none|阈值内/可能波动|
|BenchmarkOutputEncodingBridge/ascii/32768/text|6 → 6|2564766.5 → 2617839 (+53072.5, 2.069%)|1992051.5 → 1989964 (-2087.5, -0.105%)|243.5 → 242 (-1.5, -0.616%)|244 → 246|MB/s: 102.23 → 100.16 (-2.07, -2.025%)|—|none → none|分配峰值增加；需复核|
|BenchmarkOutputEncodingBridge/ascii/32768/bytes|6 → 6|3025378 → 3023134 (-2244, -0.074%)|2656677 → 2653798 (-2879, -0.108%)|267 → 267 (0, 0%)|268 → 267|MB/s: 86.665 → 86.75 (+0.085, 0.098%)|—|none → none|阈值内/可能波动|
|BenchmarkOutputEncodingBridge/utf8/4096/text|6 → 6|3191704 → 3188253.5 (-3450.5, -0.108%)|1930917 → 1930212.5 (-704.5, -0.036%)|1514.5 → 1512.5 (-2, -0.132%)|1515 → 1513|MB/s: 82.15 → 82.24 (+0.09, 0.11%)|—|none → none|阈值内/可能波动|
|BenchmarkOutputEncodingBridge/utf8/4096/bytes|6 → 6|3629427.5 → 3704417 (+74989.5, 2.066%)|2647298 → 2647357.5 (+59.5, 0.002%)|1650 → 1649.5 (-0.5, -0.03%)|1651 → 1650|MB/s: 72.24 → 70.785 (-1.455, -2.014%)|—|none → none|阈值内/可能波动|
|BenchmarkOutputEncodingBridge/utf8/32768/text|6 → 6|2867149 → 2970705.5 (+103556.5, 3.612%)|1988530 → 1991663 (+3133, 0.158%)|243.5 → 246 (+2.5, 1.027%)|244 → 250|MB/s: 91.45 → 88.265 (-3.185, -3.483%)|—|none → none|allocs/op 增长；分配峰值增加；需复核|
|BenchmarkOutputEncodingBridge/utf8/32768/bytes|6 → 6|3322469 → 3373916 (+51447, 1.548%)|2658132.5 → 2658474.5 (+342, 0.013%)|268 → 269 (+1, 0.373%)|269 → 270|MB/s: 78.92 → 77.715 (-1.205, -1.527%)|—|none → none|分配峰值增加；需复核|
|BenchmarkOutputEncodingBridge/mixed-1pct-gbk/4096/bytes|6 → 6|3758447 → 3689272 (-69175, -1.841%)|2651613.5 → 2651277.5 (-336, -0.013%)|1648 → 1648 (0, 0%)|1651 → 1650|MB/s: 69.755 → 71.06 (+1.305, 1.871%)|—|none → none|阈值内/可能波动|
|BenchmarkOutputEncodingBridge/mixed-1pct-gbk/32768/bytes|6 → 6|3369887.5 → 3301414 (-68473.5, -2.032%)|2657497.5 → 2657922 (+424.5, 0.016%)|266 → 268 (+2, 0.752%)|267 → 269|MB/s: 77.795 → 79.41 (+1.615, 2.076%)|—|none → none|分配峰值增加；需复核|
|BenchmarkOutputEncodingBridge/gbk/4096/bytes|6 → 6|3944536.5 → 3978681.5 (+34145, 0.866%)|2693942 → 2692834 (-1108, -0.041%)|1656.5 → 1652.5 (-4, -0.241%)|1660 → 1656|MB/s: 66.475 → 65.91 (-0.565, -0.85%)|—|none → none|阈值内/可能波动|
|BenchmarkOutputEncodingBridge/gbk/32768/bytes|6 → 6|3573079.5 → 3632159.5 (+59080, 1.653%)|2666280.5 → 2656274.5 (-10006, -0.375%)|268 → 265 (-3, -1.119%)|271 → 272|MB/s: 73.385 → 72.195 (-1.19, -1.622%)|—|none → none|分配峰值增加；需复核|
|BenchmarkRankNamesMarketplace1000|6 → 6|2431956.5 → 2250910.5 (-181046, -7.444%)|371250.5 → 372811.5 (+1561, 0.42%)|30 → 30.5 (+0.5, 1.667%)|32 → 33||—|none → none|分配峰值增加；需复核|
|BenchmarkEverywhereSearchIndex/warm|6 → 6|5305289 → 5368193.5 (+62904.5, 1.186%)|40936 → 40940.5 (+4.5, 0.011%)|136 → 136 (0, 0%)|136 → 136||—|none → none|阈值内/可能波动|
|BenchmarkEverywhereSearchIndex/rebuild|6 → 6|14627871 → 14495584.5 (-132286.5, -0.904%)|41856.5 → 41600.5 (-256, -0.612%)|150 → 148 (-2, -1.333%)|152 → 152||—|none → none|阈值内/可能波动|
|BenchmarkWorkspaceSearchIndex/warm|6 → 6|5803597.5 → 5974238 (+170640.5, 2.94%)|141149.5 → 140870 (-279.5, -0.198%)|347 → 343.5 (-3.5, -1.009%)|347 → 347||—|none → none|阈值内/可能波动|
|BenchmarkWorkspaceSearchIndex/rebuild|6 → 6|37029882 → 36752455 (-277427, -0.749%)|142396 → 142916 (+520, 0.365%)|365 → 373 (+8, 2.192%)|375 → 374||—|none → none|阈值内/可能波动|
|BenchmarkTokenizeJava|6 → 6|617056 → 617052.5 (-3.5, -0.001%)|9644 → 9687.5 (+43.5, 0.451%)|116.5 → 116 (-0.5, -0.429%)|120 → 119|ns/line: 6361.5 → 6361 (-0.5, -0.008%)|—|none → none|阈值内/可能波动|
|BenchmarkHighlighterLine|6 → 6|14.985 → 14.84 (-0.145, -0.968%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkHighlighterTypeLetter|6 → 6|221599 → 220069.5 (-1529.5, -0.69%)|5002 → 5007 (+5, 0.1%)|58 → 58 (0, 0%)|58 → 58||—|none → none|阈值内/可能波动|
|BenchmarkHighlighterKeystroke|6 → 6|1122 → 1128 (+6, 0.535%)|1824 → 1824 (0, 0%)|6 → 6 (0, 0%)|6 → 6||—|none → none|阈值内/可能波动|
|BenchmarkSettingsInstalledIconReopen|6 → 6|566373.5 → 565425 (-948.5, -0.167%)|2919700.5 → 2919664 (-36.5, -0.001%)|128 → 128 (0, 0%)|128 → 128|icon-reads/op: 0 → 0 (0, n/a)|—|none → none|阈值内/可能波动|
|BenchmarkSettingsPagePaint/general|6 → 6|79683.5 → 78843.5 (-840, -1.054%)|722.5 → 723.5 (+1, 0.138%)|6 → 6 (0, 0%)|6 → 6||—|none → none|阈值内/可能波动|
|BenchmarkSettingsPagePaint/editor|6 → 6|107794.5 → 106703 (-1091.5, -1.013%)|1119 → 1108.5 (-10.5, -0.938%)|7 → 7 (0, 0%)|7 → 7||—|none → none|阈值内/可能波动|
|BenchmarkSettingsPagePaint/fonts|6 → 6|142070 → 140829 (-1241, -0.874%)|10443.5 → 10434.5 (-9, -0.086%)|144 → 144 (0, 0%)|144 → 144||—|none → none|阈值内/可能波动|
|BenchmarkSettingsPagePaint/keymap|6 → 6|195644.5 → 191440 (-4204.5, -2.149%)|24260 → 24260 (0, 0%)|232 → 232 (0, 0%)|232 → 232||—|none → none|阈值内/可能波动|
|BenchmarkSettingsPagePaint/plugins|6 → 6|191248.5 → 184018 (-7230.5, -3.781%)|48021 → 48020 (-1, -0.002%)|68 → 68 (0, 0%)|68 → 68||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeView/Open/inside/2000rows|6 → 6|3767582.5 → 3772754.5 (+5172, 0.137%)|305218 → 305194.5 (-23.5, -0.008%)|862 → 862 (0, 0%)|863 → 863||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeView/Paint/inside/2000rows|6 → 6|76095 → 76616.5 (+521.5, 0.685%)|20469.5 → 20470 (+0.5, 0.002%)|455 → 455 (0, 0%)|455 → 455||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeView/Scroll/inside/2000rows|6 → 6|123200.5 → 122566.5 (-634, -0.515%)|31222.5 → 31189.5 (-33, -0.106%)|718 → 718 (0, 0%)|727 → 726||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeView/Key/inside/2000rows|6 → 6|106640.5 → 108612.5 (+1972, 1.849%)|260668 → 260673 (+5, 0.002%)|484 → 484 (0, 0%)|485 → 485||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeView/Open/process/2000rows|6 → 6|10827894 → 10731400 (-96494, -0.891%)|567954 → 567909 (-45, -0.008%)|1501.5 → 1501 (-0.5, -0.033%)|1505 → 1513||—|none → none|分配峰值增加；需复核|
|BenchmarkPluginNativeView/Paint/process/2000rows|6 → 6|85615 → 86012.5 (+397.5, 0.464%)|22537 → 22537 (0, 0%)|460 → 460 (0, 0%)|460 → 460||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeView/Scroll/process/2000rows|6 → 6|225665 → 226274.5 (+609.5, 0.27%)|59664.5 → 59995.5 (+331, 0.555%)|989.5 → 993.5 (+4, 0.404%)|999 → 999||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeView/Key/process/2000rows|6 → 6|283072.5 → 284535.5 (+1463, 0.517%)|295521 → 295522 (+1, 0%)|935 → 935 (0, 0%)|935 → 935||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeControls/Tree/inside|6 → 6|56030 → 55994 (-36, -0.064%)|71570.5 → 71572 (+1.5, 0.002%)|169 → 169 (0, 0%)|169 → 169||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeControls/Tree/process|6 → 6|95428.5 → 94843 (-585.5, -0.614%)|74085 → 74090.5 (+5.5, 0.007%)|183 → 183 (0, 0%)|183 → 183||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeControls/Table/inside|6 → 6|65988.5 → 66664.5 (+676, 1.024%)|93012.5 → 93015.5 (+3, 0.003%)|360 → 360 (0, 0%)|360 → 360||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeControls/Table/process|6 → 6|109904 → 109571 (-333, -0.303%)|94762 → 94749.5 (-12.5, -0.013%)|341 → 341 (0, 0%)|341 → 341||—|none → none|阈值内/可能波动|

### agentManager (5)

|场景|样本|ns/op|B/op|allocs/op|最大 allocs/op|专项指标|预算|判定|结论|
|---|---|---|---|---|---|---|---|---|---|
|BenchmarkAIWindowPagePaint/sessions|6 → 6|562903.5 → 559944 (-2959.5, -0.526%)|523096 → 523096 (0, 0%)|6142 → 6142 (0, 0%)|6142 → 6142||—|none → none|阈值内/可能波动|
|BenchmarkAIWindowPagePaint/library|6 → 6|162607.5 → 163276 (+668.5, 0.411%)|5112 → 5112 (0, 0%)|48 → 48 (0, 0%)|48 → 48||—|none → none|阈值内/可能波动|
|BenchmarkAIWindowPagePaint/usage|6 → 6|334260 → 332496.5 (-1763.5, -0.528%)|21016 → 21016 (0, 0%)|393 → 393 (0, 0%)|393 → 393||—|none → none|阈值内/可能波动|
|BenchmarkAIWindowPagePaint/agents|6 → 6|164560.5 → 164442 (-118.5, -0.072%)|27336 → 27336 (0, 0%)|121 → 121 (0, 0%)|121 → 121||—|none → none|阈值内/可能波动|
|BenchmarkAIWindowPagePaint/providers|6 → 6|134401.5 → 134531 (+129.5, 0.096%)|6500 → 6500 (0, 0%)|78 → 78 (0, 0%)|78 → 78||—|none → none|阈值内/可能波动|

### terminal (30)

|场景|样本|ns/op|B/op|allocs/op|最大 allocs/op|专项指标|预算|判定|结论|
|---|---|---|---|---|---|---|---|---|---|
|BenchmarkWritePlainText|6 → 6|142362.5 → 143588 (+1225.5, 0.861%)|743.5 → 750.5 (+7, 0.941%)|5 → 6 (+1, 20%)|7 → 7|cpu-MB/s: 716.35 → 710.3 (-6.05, -0.845%); cpu-ns/op: 142388.5 → 143604.5 (+1216, 0.854%)|—|none → none|阈值内/可能波动|
|BenchmarkWriteColoredText|6 → 6|477092 → 483511 (+6419, 1.345%)|2319.5 → 2338.5 (+19, 0.819%)|19.5 → 20 (+0.5, 2.564%)|20 → 20|cpu-MB/s: 251.45 → 248.15 (-3.3, -1.312%); cpu-ns/op: 477179.5 → 483595.5 (+6416, 1.345%)|—|none → none|阈值内/可能波动|
|BenchmarkWriteCJKText|6 → 6|696080 → 696553 (+473, 0.068%)|3844.5 → 3850 (+5.5, 0.143%)|29 → 29 (0, 0%)|29 → 29|cpu-MB/s: 282.9 → 282.75 (-0.15, -0.053%); cpu-ns/op: 696356.5 → 696679 (+322.5, 0.046%)|—|none → none|阈值内/可能波动|
|BenchmarkWriteScrollback|6 → 6|887992.5 → 877701 (-10291.5, -1.159%)|2784 → 2763 (-21, -0.754%)|59 → 58 (-1, -1.695%)|59 → 59|cpu-MB/s: 145.1 → 146.8 (+1.7, 1.172%); cpu-ns/op: 888189 → 877919 (-10270, -1.156%)|—|none → none|阈值内/可能波动|
|BenchmarkWriteScrollbackWide|6 → 6|3483260 → 3393234 (-90026, -2.585%)|21011 → 20682 (-329, -1.566%)|158 → 156 (-2, -1.266%)|166 → 158|cpu-MB/s: 694.45 → 712.75 (+18.3, 2.635%); cpu-ns/op: 3484934.5 → 3395117.5 (-89817, -2.577%)|—|none → none|阈值内/可能波动|
|BenchmarkWriteFullScreenRedraw|6 → 6|8113.5 → 8036.5 (-77, -0.949%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0|cpu-MB/s: 309.75 → 312.7 (+2.95, 0.952%); cpu-ns/op: 8117 → 8039 (-78, -0.961%)|—|none → none|阈值内/可能波动|
|BenchmarkWriteFullScreenRedrawStamped|6 → 6|8066 → 8012 (-54, -0.669%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0|cpu-MB/s: 311.7 → 313.7 (+2, 0.642%); cpu-ns/op: 8066 → 8014.5 (-51.5, -0.638%)|—|none → none|阈值内/可能波动|
|BenchmarkRow|6 → 6|442.15 → 437.95 (-4.2, -0.95%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkOSC52ClipboardWrite|6 → 6|85.84 → 85.97 (+0.13, 0.151%)|16 → 16 (0, 0%)|1 → 1 (0, 0%)|1 → 1||—|none → none|阈值内/可能波动|
|BenchmarkLogicalLineNumbersLargeScrollback/live|6 → 6|45.58 → 45.49 (-0.09, -0.197%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkLogicalLineNumbersLargeScrollback/scrolled|6 → 6|43.565 → 43.605 (+0.04, 0.092%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkDecodeImage/png/1024|6 → 6|7371576 → 7346521.5 (-25054.5, -0.34%)|8450400 → 8450400 (0, 0%)|23 → 23 (0, 0%)|23 → 23|MB/s: 2.93 → 2.94 (+0.01, 0.341%)|—|none → none|阈值内/可能波动|
|BenchmarkDecodeImage/png/2048|6 → 6|29894717.5 → 29909244 (+14526.5, 0.049%)|33622880 → 33622880 (0, 0%)|23 → 23 (0, 0%)|23 → 23|MB/s: 2.76 → 2.76 (0, 0%)|—|none → none|阈值内/可能波动|
|BenchmarkDecodeImage/jpeg/1024|6 → 6|10567182.5 → 10546631.5 (-20551, -0.194%)|5803040 → 5803042.5 (+2.5, 0%)|12 → 12 (0, 0%)|12 → 12|MB/s: 32.475 → 32.54 (+0.065, 0.2%)|—|none → none|阈值内/可能波动|
|BenchmarkDecodeImage/jpeg/2048|6 → 6|42261625 → 41905679.5 (-355945.5, -0.842%)|23104571 → 23104560 (-11, 0%)|13 → 13 (0, 0%)|13 → 13|MB/s: 32.44 → 32.715 (+0.275, 0.848%)|—|none → none|阈值内/可能波动|
|BenchmarkImagesUnused|6 → 6|1.585 → 1.619 (+0.034, 2.114%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkEncodeKittyKey|6 → 6|42.025 → 41.45 (-0.575, -1.368%)|32 → 32 (0, 0%)|3 → 3 (0, 0%)|3 → 3||—|none → none|阈值内/可能波动|
|BenchmarkLinksAtScrollback|6 → 6|49.955 → 52.58 (+2.625, 5.255%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkLinksScrollback|6 → 6|1451681 → 1457869.5 (+6188.5, 0.426%)|4480184.5 → 4480189.5 (+5, 0%)|5000 → 5000 (0, 0%)|5000 → 5000||—|none → none|阈值内/可能波动|
|BenchmarkLinksScrollbackOneMatch|6 → 6|1445112.5 → 1461915 (+16802.5, 1.163%)|4480244.5 → 4480251 (+6.5, 0%)|5001 → 5001 (0, 0%)|5001 → 5001||—|none → none|阈值内/可能波动|
|BenchmarkLinksResultLimit|6 → 6|4392.5 → 4628.5 (+236, 5.373%)|1024 → 1024 (0, 0%)|16 → 16 (0, 0%)|16 → 16||—|none → none|阈值内/可能波动|
|BenchmarkLinksOSC8Scrollback|6 → 6|632.05 → 645.85 (+13.8, 2.183%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkAppendMouse|6 → 6|13.78 → 14.2 (+0.42, 3.048%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkFillHistory|6 → 6|1854086.5 → 1831216.5 (-22870, -1.233%)|2660608 → 2660608.5 (+0.5, 0%)|20166 → 20166 (0, 0%)|20166 → 20166||—|none → none|阈值内/可能波动|
|BenchmarkResizeHistory|6 → 6|1855838 → 1812939 (-42899, -2.312%)|2645816.5 → 2643650.5 (-2166, -0.082%)|15257.5 → 15232 (-25.5, -0.167%)|15275 → 15272||—|none → none|阈值内/可能波动|
|BenchmarkSearchScrollback|6 → 6|1102484.5 → 1099842 (-2642.5, -0.24%)|276 → 276 (0, 0%)|2 → 2 (0, 0%)|2 → 2||—|none → none|阈值内/可能波动|
|BenchmarkSelectedText|6 → 6|10820.5 → 10240.5 (-580, -5.36%)|4864 → 4864 (0, 0%)|1 → 1 (0, 0%)|1 → 1||—|none → none|阈值内/可能波动|
|BenchmarkWordBounds/default|6 → 6|69.67 → 69.05 (-0.62, -0.89%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkWordBounds/custom|6 → 6|54.285 → 52.685 (-1.6, -2.947%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkWidth|6 → 6|49.455 → 48.97 (-0.485, -0.981%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
