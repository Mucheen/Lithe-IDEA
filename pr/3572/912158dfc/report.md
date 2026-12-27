# 依赖性能对照

Head: `912158dfc217e1dd70ef3748fdb880dd29148122` · Viva `github.com/Lithe-IDEA/viva@v0.7.2-0.20261226091543-5c199150ab9d` · 终端模块 Viva `github.com/Lithe-IDEA/viva@v0.7.2-0.20261226091543-5c199150ab9d` · Limn `github.com/ekesti/limn@v0.9.0` · Core `https://github.com/Lithe-IDEA/Lithe-core-rust.git@a1e84700f1e8e27d97533018c53cff3c7b73871c` (release) · go version go1.27.5 darwin/arm64, rustc 1.100.0 (0ef1bc386 2026-11-09) · Apple M5 (darwin/arm64, GOMAXPROCS=2) / darwin/arm64 / Apple M5

全 PR 对照，非单独 Viva 归因。中位数：前 → 后 (绝对差，相对差)。200ms × 6，默认大文档 10MiB；编码 64MiB、1x × 6。
内存场景强制 GC，不据此判断延迟。无头结果不是上屏时延。计时信号须空闲同机交替复测，未解释前不得合入。

base: [editor.txt](base/editor.txt) [workbench.txt](base/workbench.txt) [special.txt](base/special.txt) [encoding.txt](base/encoding.txt) [modules.txt](base/modules.txt) [agentManager.txt](base/agentManager.txt) [terminal.txt](base/terminal.txt) [checks.jsonl](base/checks.jsonl) [history-1.txt](base/history-1.txt) [history-2.txt](base/history-2.txt) [history-3.txt](base/history-3.txt) [history-4.txt](base/history-4.txt) [history-5.txt](base/history-5.txt) [history-6.txt](base/history-6.txt)
head: [editor.txt](head/editor.txt) [workbench.txt](head/workbench.txt) [special.txt](head/special.txt) [encoding.txt](head/encoding.txt) [modules.txt](head/modules.txt) [agentManager.txt](head/agentManager.txt) [terminal.txt](head/terminal.txt) [checks.jsonl](head/checks.jsonl) [history-1.txt](head/history-1.txt) [history-2.txt](head/history-2.txt) [history-3.txt](head/history-3.txt) [history-4.txt](head/history-4.txt) [history-5.txt](head/history-5.txt) [history-6.txt](head/history-6.txt)

[编辑器 compare](editor-compare.md) · [工作台 compare](workbench-compare.md)

- release: 未提供，未验证累计变化
- fixed: 未提供，未验证累计变化

**确定性失败 0，需复核 69**

- base: BenchmarkEditorRopeBytes/go/10MiB 明显变慢；需复核
- base: BenchmarkEditorViewFrameJitter/idle worst-ns 增长；需复核
- base: BenchmarkEditorViewFrameJitter/busy worst-ns 增长；需复核
- base: BenchmarkEditorViewPacedFrames/open-wrap/100KiB 分配峰值增加；需复核
- base: BenchmarkEditorViewPacedFrames/open-wrap/10MiB 分配峰值增加；需复核
- base: BenchmarkEditorViewPacedFrames/scroll/10MiB 分配峰值增加；需复核
- base: BenchmarkEditorViewMemory/history-close-multiple-minimap-off/10MiB 已有超预算；分配峰值增加；需复核
- base: BenchmarkEditorViewWrapSettle/100KiB 分配峰值增加；需复核
- base: BenchmarkEditorViewWorstFrame/open-wrap/100KiB p99-ns 增长；需复核
- base: BenchmarkEditorViewWorstFrame/open-wrap/10MiB p99-ns, worst-ns 增长；需复核
- base: BenchmarkEditorViewWorstFrame/resize-wrap/10MiB worst-ns 增长；需复核
- base: BenchmarkEditorViewWorstFrame/jump-wrap/100KiB allocs/op 增长；分配峰值增加；需复核
- base: BenchmarkEditorViewWorstFrame/jump/10MiB worst-ns 增长；需复核
- base: BenchmarkWorkbenchOpenProject/tree/1000files 分配峰值增加；需复核
- base: BenchmarkWorkbenchOpenProject/tree/20000files 分配峰值增加；需复核
- base: BenchmarkWorkbenchTreeExpand/folder100/1000rows 分配峰值增加；需复核
- base: BenchmarkWorkbenchTreeSelect/click/1000rows 分配峰值增加；需复核
- base: BenchmarkWorkbenchTreeScroll/wheel/20000rows 分配峰值增加；需复核
- base: BenchmarkWorkbenchSearch/warm/1000files allocs/op 增长；分配峰值增加；需复核
- base: BenchmarkWorkbenchSearch/cold/1000files allocs/op 增长；分配峰值增加；需复核
- base: BenchmarkWorkbenchSearch/warm/20000files 已有超预算；分配峰值增加；需复核
- base: BenchmarkWorkbenchOutputAppend/64KiB/4000lines 分配峰值增加；需复核
- base: BenchmarkWorkbenchType/plain/100KiB allocs/op 增长；分配峰值增加；需复核
- base: BenchmarkWorkbenchType/plain/10MiB 分配峰值增加；需复核
- base: BenchmarkWorkbenchType/breakpoint/100KiB 分配峰值增加；需复核
- base: BenchmarkWorkbenchType/breakpointBelow/100KiB allocs/op 增长；分配峰值增加；需复核
- base: BenchmarkWorkbenchType/breakpointBelow/10MiB 分配峰值增加；需复核
- base: BenchmarkWorkbenchTypeLayers/window/100KiB 分配峰值增加；需复核
- base: BenchmarkWorkbenchTypeLayers/workbench/100KiB 分配峰值增加；需复核
- base: BenchmarkWorkbenchTypeLayers/workbench/10MiB 分配峰值增加；需复核
- base: BenchmarkWorkbenchTypeLayers/console/10MiB 分配峰值增加；需复核
- base: BenchmarkWorkbenchTypeLayers/output/100KiB 分配峰值增加；需复核
- base: BenchmarkWorkbenchTypeLayers/output/10MiB 分配峰值增加；需复核
- base: BenchmarkProjectTreeFirstExpand500 分配峰值增加；需复核
- base: BenchmarkGitLogAppend100/Projection/1000 分配峰值增加；需复核
- base: BenchmarkGitLogAppend100/Page/5000 publish-ns/op 增长；分配峰值增加；需复核
- base: BenchmarkGitLogAppend100/Page/10000 publish-ns/op 增长；需复核
- base: BenchmarkLargeDocumentWindow/wheel/10MiB 分配峰值增加；需复核
- base: BenchmarkMarkdownEditing/selection/5actions 分配峰值增加；需复核
- base: BenchmarkChromeEditorScroll/default B/op, allocs/op 增长；分配峰值增加；需复核
- base: BenchmarkLargeDocumentEncoding/read/gbk/64MiB 分配峰值增加；需复核
- base: BenchmarkLargeDocumentEncoding/firstFrame/gbk/64MiB 分配峰值增加；需复核
- base: BenchmarkLargeDocumentEncoding/write/gbk/64MiB 分配峰值增加；需复核
- base: BenchmarkLargeDocumentEncoding/read/utf-16le/64MiB 分配峰值增加；需复核
- base: BenchmarkLargeDocumentEncoding/firstFrame/utf-16le/64MiB 分配峰值增加；需复核
- base: BenchmarkLargeDocumentEncoding/read/utf-8-bom/64MiB 明显变慢；需复核
- base: BenchmarkLargeDocumentEncoding/firstFrame/utf-8-bom/64MiB 分配峰值增加；需复核
- base: BenchmarkCoreCommand/GitStatus/2000files 分配峰值增加；需复核
- base: BenchmarkCoreCommand/GitDiff/2000lines 分配峰值增加；需复核
- base: BenchmarkCoreCommand/GitHistoryPage/100 allocs/op 增长；分配峰值增加；需复核
- base: BenchmarkCoreCommand/GitReferences/100 分配峰值增加；需复核
- base: BenchmarkCoreCommand/GitBlame/2000lines 明显变慢；分配峰值增加；需复核
- base: BenchmarkCoreCommand/GitGraph/5000 分配峰值增加；需复核
- base: BenchmarkCoreCommand/ListDirectories/2000files 分配峰值增加；需复核
- base: BenchmarkCoreToggleLineComment/8MiB 分配峰值增加；需复核
- base: BenchmarkOutputEncodingBridge/ascii/4096/bytes 明显变慢；需复核
- base: BenchmarkOutputEncodingBridge/ascii/32768/bytes 明显变慢；分配峰值增加；需复核
- base: BenchmarkOutputEncodingBridge/utf8/4096/text 明显变慢；需复核
- base: BenchmarkOutputEncodingBridge/utf8/4096/bytes 明显变慢；需复核
- base: BenchmarkOutputEncodingBridge/utf8/32768/text 明显变慢；需复核
- base: BenchmarkOutputEncodingBridge/utf8/32768/bytes 分配峰值增加；需复核
- base: BenchmarkOutputEncodingBridge/mixed-1pct-gbk/4096/bytes 分配峰值增加；需复核
- base: BenchmarkOutputEncodingBridge/gbk/32768/bytes 分配峰值增加；需复核
- base: BenchmarkEverywhereSearchIndex/rebuild 分配峰值增加；需复核
- base: BenchmarkWorkspaceSearchIndex/rebuild 分配峰值增加；需复核
- base: BenchmarkTokenizeJava allocs/op 增长；分配峰值增加；需复核
- base: BenchmarkPluginNativeView/Scroll/inside/2000rows 分配峰值增加；需复核
- base: BenchmarkPluginNativeView/Open/process/2000rows 分配峰值增加；需复核
- base: BenchmarkWriteCJKText 分配峰值增加；需复核

## base → head

`0ce32d810cfb4fc6c4966539fc8aa50c4c64b20e` · Viva `github.com/Lithe-IDEA/viva@v0.7.2-0.20261226091543-5c199150ab9d` · 终端模块 Viva `github.com/Lithe-IDEA/viva@v0.7.2-0.20261226091543-5c199150ab9d` · Limn `github.com/ekesti/limn@v0.9.0` · Core `https://github.com/Lithe-IDEA/Lithe-core-rust.git@420af5119ffd6c3cd192693e772128746b7cf7ee` (release) · go version go1.27.5 darwin/arm64, rustc 1.100.0 (0ef1bc386 2026-11-09) · Apple M5 (darwin/arm64, GOMAXPROCS=2) / darwin/arm64 / Apple M5

查看历史 TestVcsFileHistoryLoadsPaginatesAndClears，独立测试进程峰值 RSS (B), 6 → 6：131842048 → 130220032 (-1622016, -1.23%)

确定性测试均通过：TestWheelFollowsFrameTime, TestWheelStopsAtBounds, TestWheelMotionDoesNotAllocate, TestLogViewportPrefetchesAheadOfFastScroll, TestChromeTooltipSteadyPaint, TestFindDoesNotAllocateDuringPaint

### editor (189)

|场景|样本|ns/op|B/op|allocs/op|最大 allocs/op|专项指标|预算|判定|结论|
|---|---|---|---|---|---|---|---|---|---|
|BenchmarkEditorRopeBuild/go/100KiB|6 → 6|9268.5 → 9221 (-47.5, -0.512%)|114234 → 114233 (-1, -0.001%)|69 → 69 (0, 0%)|69 → 69|MB/s: 11051 → 11107.375 (+56.375, 0.51%)|ns≤253600 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorRopeBuild/go/10MiB|6 → 6|625521.5 → 634016 (+8494.5, 1.358%)|11315248 → 11315248 (0, 0%)|5897 → 5897 (0, 0%)|5897 → 5897|MB/s: 16763.375 → 16538.77 (-224.605, -1.34%)|ns≤15828640 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorRopeTypePair/go/100KiB|6 → 6|193.4 → 198.7 (+5.3, 2.74%)|2528 → 2528 (0, 0%)|6 → 6 (0, 0%)|6 → 6||ns≤2000 (CPU 不符，未判); B≤8192; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorRopeTypePair/go/10MiB|6 → 6|259 → 260.05 (+1.05, 0.405%)|2976 → 2976 (0, 0%)|10 → 10 (0, 0%)|10 → 10||ns≤2000 (CPU 不符，未判); B≤8192; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorRopeLineStart/go/100KiB|6 → 6|249.5 → 259.35 (+9.85, 3.948%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤500 (CPU 不符，未判); allocs≤0; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorRopeLineStart/go/10MiB|6 → 6|336.1 → 328.75 (-7.35, -2.187%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤500 (CPU 不符，未判); allocs≤0; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorRopeLineOf/go/100KiB|6 → 6|24.72 → 25.325 (+0.605, 2.447%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤500 (CPU 不符，未判); allocs≤0; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorRopeLineOf/go/10MiB|6 → 6|42.5 → 42.44 (-0.06, -0.141%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤500 (CPU 不符，未判); allocs≤0; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorRopeViewportLines/go/100KiB|6 → 6|24303 → 24990 (+687, 2.827%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤50000 (CPU 不符，未判); allocs≤0; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorRopeViewportLines/go/10MiB|6 → 6|36891.5 → 38078 (+1186.5, 3.216%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤50000 (CPU 不符，未判); allocs≤0; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorRopeBytes/go/100KiB|6 → 6|3868 → 4570 (+702, 18.149%)|106496 → 106496 (0, 0%)|1 → 1 (0, 0%)|1 → 1|MB/s: 26492.555 → 22525.22 (-3967.335, -14.975%)|ns≤61200 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorRopeBytes/go/10MiB|6 → 6|323216.5 → 405562.5 (+82346, 25.477%)|10493952 → 10493952 (0, 0%)|1 → 1 (0, 0%)|1 → 1|MB/s: 32441.995 → 25855.505 (-6586.49, -20.302%)|ns≤5252880 (CPU 不符，未判)|unjudged → unjudged|明显变慢；需复核|
|BenchmarkEditorSyntaxCandidates/go/100KiB|6 → 6|71323 → 71610.5 (+287.5, 0.403%)|17975.5 → 17974.5 (-1, -0.006%)|54 → 54 (0, 0%)|54 → 54||ns≤10000000 (CPU 不符，未判); B≤3145728|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxCandidates/go/1MiB|6 → 6|71811.5 → 72637 (+825.5, 1.15%)|18438 → 18435.5 (-2.5, -0.014%)|58 → 58 (0, 0%)|58 → 58||ns≤10000000 (CPU 不符，未判); B≤3145728|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxCandidates/java/100KiB|6 → 6|66990 → 68283 (+1293, 1.93%)|17129.5 → 17132.5 (+3, 0.018%)|58 → 58 (0, 0%)|58 → 58||ns≤10000000 (CPU 不符，未判); B≤3145728|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxCandidates/java/1MiB|6 → 6|67316 → 67531 (+215, 0.319%)|17592 → 17591 (-1, -0.006%)|62 → 62 (0, 0%)|62 → 62||ns≤10000000 (CPU 不符，未判); B≤3145728|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxCandidates/markdown/100KiB|6 → 6|66777.5 → 66986 (+208.5, 0.312%)|11013 → 11011.5 (-1.5, -0.014%)|170 → 170 (0, 0%)|170 → 170||ns≤10000000 (CPU 不符，未判); B≤3145728|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxCandidates/markdown/1MiB|6 → 6|66177 → 67393.5 (+1216.5, 1.838%)|11443 → 11443.5 (+0.5, 0.004%)|174 → 174 (0, 0%)|174 → 174||ns≤10000000 (CPU 不符，未判); B≤3145728|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportCold/go/100KiB|6 → 6|69198 → 68816 (-382, -0.552%)|92273.5 → 92271 (-2.5, -0.003%)|81 → 81 (0, 0%)|81 → 81||ns≤8300000 (CPU 不符，未判); scale≤2|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportCold/go/10MiB|6 → 6|74408 → 76622.5 (+2214.5, 2.976%)|111590 → 111591 (+1, 0.001%)|84 → 84 (0, 0%)|84 → 84||ns≤8300000 (CPU 不符，未判); scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportCold/java/100KiB|6 → 6|78048.5 → 78953.5 (+905, 1.16%)|111849 → 111849 (0, 0%)|83 → 83 (0, 0%)|83 → 83||ns≤8300000 (CPU 不符，未判); scale≤2|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportCold/java/10MiB|6 → 6|73005 → 74258.5 (+1253.5, 1.717%)|95580 → 95580 (0, 0%)|81 → 81 (0, 0%)|81 → 81||ns≤8300000 (CPU 不符，未判); scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportCold/markdown/100KiB|6 → 6|69498 → 70487 (+989, 1.423%)|110925.5 → 110926.5 (+1, 0.001%)|224 → 224 (0, 0%)|224 → 224||ns≤8300000 (CPU 不符，未判); scale≤2|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportCold/markdown/10MiB|6 → 6|61551 → 62594.5 (+1043.5, 1.695%)|101892 → 101891 (-1, -0.001%)|166 → 166 (0, 0%)|166 → 166||ns≤8300000 (CPU 不符，未判); scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportWarm/go/100KiB|6 → 6|876.3 → 879.65 (+3.35, 0.382%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤100000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportWarm/go/10MiB|6 → 6|936.9 → 922.45 (-14.45, -1.542%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤100000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportWarm/java/100KiB|6 → 6|911.25 → 934.65 (+23.4, 2.568%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤100000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportWarm/java/10MiB|6 → 6|863.2 → 876.05 (+12.85, 1.489%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤100000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportWarm/markdown/100KiB|6 → 6|802.45 → 832.75 (+30.3, 3.776%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤100000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportWarm/markdown/10MiB|6 → 6|802.05 → 830.8 (+28.75, 3.585%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤100000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeInLine/go/100KiB|6 → 6|2166.5 → 2230 (+63.5, 2.931%)|2528 → 2528 (0, 0%)|6 → 6 (0, 0%)|6 → 6||ns≤500000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeInLine/go/10MiB|6 → 6|2290.5 → 2360.5 (+70, 3.056%)|2960 → 2960 (0, 0%)|10 → 10 (0, 0%)|10 → 10||ns≤500000 (CPU 不符，未判); scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeInLine/java/100KiB|6 → 6|2037.5 → 2038 (+0.5, 0.025%)|2528 → 2528 (0, 0%)|6 → 6 (0, 0%)|6 → 6||ns≤500000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeInLine/java/10MiB|6 → 6|2124.5 → 2192 (+67.5, 3.177%)|2960 → 2960 (0, 0%)|10 → 10 (0, 0%)|10 → 10||ns≤500000 (CPU 不符，未判); scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeInLine/markdown/100KiB|6 → 6|2054 → 2069 (+15, 0.73%)|2528 → 2528 (0, 0%)|6 → 6 (0, 0%)|6 → 6||ns≤500000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeInLine/markdown/10MiB|6 → 6|2102 → 2172.5 (+70.5, 3.354%)|2960 → 2960 (0, 0%)|10 → 10 (0, 0%)|10 → 10||ns≤500000 (CPU 不符，未判); scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeCatchUp/go/100KiB|6 → 6|31965.5 → 32272.5 (+307, 0.96%)|3089 → 3089 (0, 0%)|19 → 19 (0, 0%)|19 → 19||ns≤2000000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeCatchUp/go/10MiB|6 → 6|37221.5 → 36763.5 (-458, -1.23%)|3558 → 3557.5 (-0.5, -0.014%)|23 → 23 (0, 0%)|23 → 23||ns≤2000000 (CPU 不符，未判); scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeCatchUp/java/100KiB|6 → 6|37011 → 36488 (-523, -1.413%)|3105 → 3105 (0, 0%)|19 → 19 (0, 0%)|19 → 19||ns≤2000000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeCatchUp/java/10MiB|6 → 6|29336.5 → 29187 (-149.5, -0.51%)|3550 → 3550.5 (+0.5, 0.014%)|23 → 23 (0, 0%)|23 → 23||ns≤2000000 (CPU 不符，未判); scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeCatchUp/markdown/100KiB|6 → 6|33564.5 → 33500 (-64.5, -0.192%)|4848 → 4848 (0, 0%)|114 → 114 (0, 0%)|114 → 114||ns≤2000000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeCatchUp/markdown/10MiB|6 → 6|28889 → 29176.5 (+287.5, 0.995%)|4648 → 4648 (0, 0%)|83 → 83 (0, 0%)|83 → 83||ns≤2000000 (CPU 不符，未判); scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxFullPass/go/100KiB|6 → 6|1009031.5 → 1010857 (+1825.5, 0.181%)|122728 → 122728 (0, 0%)|599 → 599 (0, 0%)|599 → 599|MB/s: 101.51 → 101.325 (-0.185, -0.182%)|ns≤5120000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxFullPass/java/100KiB|6 → 6|970452.5 → 974957 (+4504.5, 0.464%)|104712 → 104712 (0, 0%)|573 → 573 (0, 0%)|573 → 573|MB/s: 105.54 → 105.055 (-0.485, -0.46%)|ns≤5120000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxFullPass/markdown/100KiB|6 → 6|536469 → 542929 (+6460, 1.204%)|98843 → 98847.5 (+4.5, 0.005%)|1213 → 1213 (0, 0%)|1213 → 1213|MB/s: 191.075 → 188.795 (-2.28, -1.193%)|ns≤5120000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxFirstUse/go|6 → 6|37989 → 37894 (-95, -0.25%)|80195 → 80195.5 (+0.5, 0.001%)|92 → 92 (0, 0%)|92 → 92||ns≤20000000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxFirstUse/java|6 → 6|40034.5 → 40892.5 (+858, 2.143%)|86355 → 86357 (+2, 0.002%)|93 → 93 (0, 0%)|93 → 93||ns≤20000000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxFirstUse/markdown|6 → 6|36747.5 → 36909 (+161.5, 0.439%)|76683.5 → 76683.5 (0, 0%)|100 → 100 (0, 0%)|100 → 100||ns≤20000000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxSemanticBuild/go/100KiB|6 → 6|33961.5 → 34950.5 (+989, 2.912%)|36272 → 36272 (0, 0%)|157 → 157 (0, 0%)|157 → 157||ns≤253600 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxSemanticBuild/go/10MiB|6 → 6|4757883 → 4857302.5 (+99419.5, 2.09%)|3543920 → 3543920 (0, 0%)|13853 → 13853 (0, 0%)|13853 → 13853||ns≤15828640 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxSemanticBuild/longline/100KiB|6 → 6|72144 → 73113 (+969, 1.343%)|622976 → 622976 (0, 0%)|16 → 16 (0, 0%)|16 → 16||ns≤253600 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewFrameJitter/idle|6 → 6|9909 → 10132 (+223, 2.25%)|16 → 16 (0, 0%)|0 → 0 (0, n/a)|0 → 0|gc-pause-max-ns: 0 → 0 (0, n/a); max-cpu-ns: 28125 → 45125 (+17000, 60.444%); mutex-wait-ns: 0 → 0 (0, n/a); over-25ms: 0 → 0 (0, n/a); over-5ms: 0 → 0 (0, n/a); sched-wait-over-1ms: 0 → 0 (0, n/a); sched-wait-over-5ms: 0 → 0 (0, n/a); seconds: 0.233 → 0.232 (0, -0.107%); worst-cpu-ns: 28125 → 45125 (+17000, 60.444%); worst-ns: 31291.5 → 63979 (+32687.5, 104.461%)|—|none → none|worst-ns 增长；需复核|
|BenchmarkEditorViewFrameJitter/busy|6 → 6|10062 → 11334.5 (+1272.5, 12.647%)|16 → 16 (0, 0%)|0 → 0 (0, n/a)|0 → 0|gc-pause-max-ns: 0 → 0 (0, n/a); max-cpu-ns: 29416.5 → 44062.5 (+14646, 49.788%); mutex-wait-ns: 0 → 0 (0, n/a); over-25ms: 0 → 0 (0, n/a); over-5ms: 0 → 0 (0, n/a); sched-wait-over-1ms: 0 → 0 (0, n/a); sched-wait-over-5ms: 0 → 0 (0, n/a); seconds: 0.232 → 0.232 (0, -0.151%); worst-cpu-ns: 28250 → 38312.5 (+10062.5, 35.619%); worst-ns: 36166.5 → 64875 (+28708.5, 79.379%)|—|none → none|worst-ns 增长；需复核|
|BenchmarkEditorViewMinimapEdit/type/100KiB|6 → 6|256494.5 → 264096.5 (+7602, 2.964%)|3259 → 3266.5 (+7.5, 0.23%)|6 → 6 (0, 0%)|6 → 6|minimap-px/op: 320000 → 320000 (0, 0%); minimap-rows/op: 373.5 → 373.5 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewMinimapEdit/type/10MiB|6 → 6|255643.5 → 260630 (+4986.5, 1.951%)|3936 → 3957 (+21, 0.534%)|10 → 10 (0, 0%)|10 → 10|minimap-px/op: 320000 → 320000 (0, 0%); minimap-rows/op: 377.5 → 377.5 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewMinimapEdit/enter/100KiB|6 → 6|259889.5 → 260701 (+811.5, 0.312%)|3267 → 3275 (+8, 0.245%)|6 → 6 (0, 0%)|6 → 6|minimap-px/op: 320000 → 320000 (0, 0%); minimap-rows/op: 372.5 → 372.5 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewMinimapEdit/enter/10MiB|6 → 6|258478 → 261103.5 (+2625.5, 1.016%)|3940.5 → 3952.5 (+12, 0.305%)|10 → 10 (0, 0%)|10 → 10|minimap-px/op: 320000 → 320000 (0, 0%); minimap-rows/op: 377.5 → 377.5 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewMinimapEdit/caret/100KiB|6 → 6|12548 → 13653.5 (+1105.5, 8.81%)|32 → 32 (0, 0%)|0 → 0 (0, n/a)|0 → 0|minimap-px/op: 0 → 0 (0, n/a); minimap-rows/op: 0 → 0 (0, n/a)|ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewMinimapEdit/caret/10MiB|6 → 6|11459.5 → 11952 (+492.5, 4.298%)|32 → 32 (0, 0%)|0 → 0 (0, n/a)|0 → 0|minimap-px/op: 0 → 0 (0, n/a); minimap-rows/op: 0 → 0 (0, n/a)|ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewPacedFrames/open-wrap/100KiB|6 → 6|243643958 → 242766521.5 (-877436.5, -0.36%)|1165448 → 1170232 (+4784, 0.41%)|3011 → 3035 (+24, 0.797%)|3035 → 3041|dropped: 0 → 0 (0, n/a); frames: 30 → 30 (0, 0%); late-max-ns: 2284425 → 1524836.5 (-759588.5, -33.251%); paint-max-ns: 1066625 → 765687.5 (-300937.5, -28.214%); wake-max-ns: 1976462.5 → 1040944 (-935518.5, -47.333%)|—|none → none|分配峰值增加；需复核|
|BenchmarkEditorViewPacedFrames/open-wrap/10MiB|6 → 6|243508980.5 → 242686333.5 (-822647, -0.338%)|3462568 → 3462624 (+56, 0.002%)|3709 → 3709.5 (+0.5, 0.013%)|3715 → 3716|dropped: 0 → 0 (0, n/a); frames: 30 → 30 (0, 0%); late-max-ns: 2191673.5 → 1235883.5 (-955790, -43.61%); paint-max-ns: 398478.5 → 423687.5 (+25209, 6.326%); wake-max-ns: 2020273 → 1020442 (-999831, -49.49%)|—|none → none|分配峰值增加；需复核|
|BenchmarkEditorViewPacedFrames/scroll/100KiB|6 → 6|993798396 → 992749229.5 (-1049166.5, -0.106%)|3531520 → 3535072 (+3552, 0.101%)|10018 → 10016 (-2, -0.02%)|10054 → 10027|dropped: 0 → 0 (0, n/a); frames: 120 → 120 (0, 0%); late-max-ns: 2387121 → 1572546 (-814575, -34.124%); paint-max-ns: 707146 → 629000 (-78146, -11.051%); wake-max-ns: 2026291 → 1107996.5 (-918294.5, -45.319%)|—|none → none|阈值内/可能波动|
|BenchmarkEditorViewPacedFrames/scroll/10MiB|6 → 6|993261208.5 → 992738125.5 (-523083, -0.053%)|2587016 → 2586944 (-72, -0.003%)|1216.5 → 1221 (+4.5, 0.37%)|1219 → 1224|dropped: 0 → 0 (0, n/a); frames: 120 → 120 (0, 0%); late-max-ns: 2446945 → 1430890 (-1016055, -41.523%); paint-max-ns: 568437.5 → 491771 (-76666.5, -13.487%); wake-max-ns: 2033708 → 1035599.5 (-998108.5, -49.078%)|—|none → none|分配峰值增加；需复核|
|BenchmarkEditorViewPaint/plain/100KiB|6 → 6|9492.5 → 9541.5 (+49, 0.516%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/plain/10MiB|6 → 6|8193.5 → 8236.5 (+43, 0.525%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/large-fold/100KiB|6 → 6|16138.5 → 16201.5 (+63, 0.39%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/large-fold/10MiB|6 → 6|17101.5 → 17337 (+235.5, 1.377%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/go/100KiB|6 → 6|12434 → 12479 (+45, 0.362%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/go/10MiB|6 → 6|10000.5 → 10152 (+151.5, 1.515%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/indent-guides/100KiB|6 → 6|15292 → 15379.5 (+87.5, 0.572%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/indent-guides/10MiB|6 → 6|13536 → 13695 (+159, 1.175%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/java/100KiB|6 → 6|13531.5 → 13624 (+92.5, 0.684%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/java/10MiB|6 → 6|10028 → 10199 (+171, 1.705%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/wrap/100KiB|6 → 6|12311.5 → 12510.5 (+199, 1.616%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/wrap/10MiB|6 → 6|10192 → 10293.5 (+101.5, 0.996%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/minimap/100KiB|6 → 6|12559 → 12799.5 (+240.5, 1.915%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/minimap/10MiB|6 → 6|10154.5 → 10301.5 (+147, 1.448%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/longline/100KiB|6 → 6|3550.5 → 3559 (+8.5, 0.239%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/longline/10MiB|6 → 6|3527 → 3571.5 (+44.5, 1.262%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/longline-wrap/100KiB|6 → 6|25085.5 → 25223.5 (+138, 0.55%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/longline-wrap/10MiB|6 → 6|28509.5 → 29804.5 (+1295, 4.542%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/cjk/100KiB|6 → 6|15726.5 → 15934.5 (+208, 1.323%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/cjk/10MiB|6 → 6|13191 → 13537.5 (+346.5, 2.627%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/mixed/100KiB|6 → 6|16615.5 → 16786 (+170.5, 1.026%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/mixed/10MiB|6 → 6|17628.5 → 17963 (+334.5, 1.897%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/selection/100KiB|6 → 6|12614 → 12757.5 (+143.5, 1.138%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/selection/10MiB|6 → 6|10155.5 → 10293 (+137.5, 1.354%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/markers/100KiB|6 → 6|17134 → 17461 (+327, 1.908%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/markers/10MiB|6 → 6|14084 → 14149.5 (+65.5, 0.465%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/colors/100KiB|6 → 6|13164 → 13713.5 (+549.5, 4.174%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/colors/10MiB|6 → 6|10486 → 10558.5 (+72.5, 0.691%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/gutter/100KiB|6 → 6|14131.5 → 14759.5 (+628, 4.444%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/gutter/10MiB|6 → 6|11572.5 → 11715 (+142.5, 1.231%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/go/100KiB|6 → 6|31584 → 31870.5 (+286.5, 0.907%)|2847.5 → 2847.5 (0, 0%)|6 → 6 (0, 0%)|6 → 6||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/go/10MiB|6 → 6|25606 → 25702.5 (+96.5, 0.377%)|3276.5 → 3279.5 (+3, 0.092%)|10 → 10 (0, 0%)|10 → 10||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/longline/100KiB|6 → 6|5627 → 5723 (+96, 1.706%)|1886 → 1886 (0, 0%)|6 → 6 (0, 0%)|6 → 6||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/longline/10MiB|6 → 6|6208 → 6440.5 (+232.5, 3.745%)|2337 → 2338 (+1, 0.043%)|10 → 10 (0, 0%)|10 → 10||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/longline-wrap/100KiB|6 → 6|34407 → 35912 (+1505, 4.374%)|2309 → 2307.5 (-1.5, -0.065%)|8 → 8 (0, 0%)|8 → 8||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/longline-wrap/10MiB|6 → 6|40712 → 43138.5 (+2426.5, 5.96%)|2919 → 2925.5 (+6.5, 0.223%)|13 → 13 (0, 0%)|13 → 13||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/minimap/100KiB|6 → 6|254168 → 256448 (+2280, 0.897%)|3207.5 → 3215 (+7.5, 0.234%)|6 → 6 (0, 0%)|6 → 6||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/minimap/10MiB|6 → 6|250677 → 252973.5 (+2296.5, 0.916%)|3871 → 3880 (+9, 0.232%)|10 → 10 (0, 0%)|10 → 10||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/longline-wrap-minimap/100KiB|6 → 6|355035.5 → 360325 (+5289.5, 1.49%)|3805 → 3815.5 (+10.5, 0.276%)|20 → 20 (0, 0%)|20 → 20||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/longline-wrap-minimap/10MiB|6 → 6|368441 → 375348.5 (+6907.5, 1.875%)|4723 → 4728.5 (+5.5, 0.116%)|31 → 31 (0, 0%)|31 → 31||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/colors/100KiB|6 → 6|33152 → 33507 (+355, 1.071%)|2849 → 2852.5 (+3.5, 0.123%)|6 → 6 (0, 0%)|6 → 6||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/colors/10MiB|6 → 6|27920 → 28093 (+173, 0.62%)|3278 → 3280.5 (+2.5, 0.076%)|10 → 10 (0, 0%)|10 → 10||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/wrap/100KiB|6 → 6|24352.5 → 24754 (+401.5, 1.649%)|2841.5 → 2843.5 (+2, 0.07%)|7 → 7 (0, 0%)|7 → 7||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/wrap/10MiB|6 → 6|25218.5 → 25331.5 (+113, 0.448%)|3271.5 → 3276 (+4.5, 0.138%)|10 → 10 (0, 0%)|10 → 10||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewEnter/go/100KiB|6 → 6|26217 → 26586 (+369, 1.407%)|2832.5 → 2823.5 (-9, -0.318%)|6 → 6 (0, 0%)|6 → 6||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewEnter/go/10MiB|6 → 6|23427 → 23561.5 (+134.5, 0.574%)|3266 → 3266 (0, 0%)|10 → 10 (0, 0%)|10 → 10||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewUndoRedo/go/100KiB|6 → 6|31914 → 32085 (+171, 0.536%)|10 → 10 (0, 0%)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewUndoRedo/go/10MiB|6 → 6|25063 → 25321.5 (+258.5, 1.031%)|8 → 8 (0, 0%)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewCaretMove/go/100KiB|6 → 6|13318 → 13454 (+136, 1.021%)|32 → 32 (0, 0%)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewCaretMove/go/10MiB|6 → 6|11778.5 → 12190.5 (+412, 3.498%)|32 → 32 (0, 0%)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPageMove/go/100KiB|6 → 6|13544 → 13500 (-44, -0.325%)|32 → 32 (0, 0%)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPageMove/go/10MiB|6 → 6|12989 → 13390.5 (+401.5, 3.091%)|32 → 32 (0, 0%)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewScroll/go/100KiB|6 → 6|12721 → 12897 (+176, 1.384%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewScroll/go/10MiB|6 → 6|10376.5 → 10569 (+192.5, 1.855%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewScroll/large-fold/100KiB|6 → 6|16466.5 → 16669.5 (+203, 1.233%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewScroll/large-fold/10MiB|6 → 6|17731 → 17835.5 (+104.5, 0.589%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaste/go/100KiB|6 → 6|833227 → 856198.5 (+22971.5, 2.757%)|1144826 → 1144833.5 (+7.5, 0.001%)|666 → 666 (0, 0%)|666 → 666||ns≤16000000 (CPU 不符，未判); scale≤2|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPaste/go/10MiB|6 → 6|859864 → 866906.5 (+7042.5, 0.819%)|1150953.5 → 1150957 (+3.5, 0%)|727 → 727 (0, 0%)|727 → 727||ns≤16000000 (CPU 不符，未判); scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewOpen/go/100KiB|6 → 6|74874.5 → 76806 (+1931.5, 2.58%)|123599.5 → 123597 (-2.5, -0.002%)|515 → 515 (0, 0%)|515 → 515||ns≤2000000 (CPU 不符，未判); scale≤4|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewOpen/go/10MiB|6 → 6|75173.5 → 77089.5 (+1916, 2.549%)|123471 → 123472.5 (+1.5, 0.001%)|514 → 514 (0, 0%)|514 → 514||ns≤2000000 (CPU 不符，未判); scale≤4|within → within|阈值内/可能波动|
|BenchmarkEditorViewOpen/java/100KiB|6 → 6|78179 → 78020 (-159, -0.203%)|123588 → 123587.5 (-0.5, 0%)|515 → 515 (0, 0%)|515 → 515||ns≤2000000 (CPU 不符，未判); scale≤4|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewOpen/java/10MiB|6 → 6|76939.5 → 78426 (+1486.5, 1.932%)|123462 → 123461.5 (-0.5, 0%)|514 → 514 (0, 0%)|514 → 514||ns≤2000000 (CPU 不符，未判); scale≤4|within → within|阈值内/可能波动|
|BenchmarkEditorViewOpen/json/100KiB|6 → 6|62610.5 → 63897.5 (+1287, 2.056%)|122484 → 122483 (-1, -0.001%)|515 → 515 (0, 0%)|515 → 515||ns≤2000000 (CPU 不符，未判); scale≤4|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewOpen/json/10MiB|6 → 6|63242.5 → 64310.5 (+1068, 1.689%)|122356 → 122356 (0, 0%)|514 → 514 (0, 0%)|514 → 514||ns≤2000000 (CPU 不符，未判); scale≤4|within → within|阈值内/可能波动|
|BenchmarkEditorViewOpen/markdown/100KiB|6 → 6|80045 → 81895.5 (+1850.5, 2.312%)|128147 → 128148 (+1, 0.001%)|521 → 521 (0, 0%)|521 → 521||ns≤2000000 (CPU 不符，未判); scale≤4|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewOpen/markdown/10MiB|6 → 6|80951.5 → 81968 (+1016.5, 1.256%)|128016 → 128019 (+3, 0.002%)|520 → 520 (0, 0%)|520 → 520||ns≤2000000 (CPU 不符，未判); scale≤4|within → within|阈值内/可能波动|
|BenchmarkEditorViewOpen/log/100KiB|6 → 6|91830.5 → 93487.5 (+1657, 1.804%)|123125 → 123126.5 (+1.5, 0.001%)|512 → 512 (0, 0%)|512 → 512||ns≤2000000 (CPU 不符，未判); scale≤4|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewOpen/log/10MiB|6 → 6|92979.5 → 93368.5 (+389, 0.418%)|123122 → 123123 (+1, 0.001%)|512 → 512 (0, 0%)|512 → 512||ns≤2000000 (CPU 不符，未判); scale≤4|within → within|阈值内/可能波动|
|BenchmarkEditorViewOpen/mixed/100KiB|6 → 6|82703.5 → 84979 (+2275.5, 2.751%)|125374 → 125376 (+2, 0.002%)|517 → 517 (0, 0%)|517 → 517||ns≤2000000 (CPU 不符，未判); scale≤4|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewOpen/mixed/10MiB|6 → 6|83618.5 → 84859.5 (+1241, 1.484%)|125377 → 125379.5 (+2.5, 0.002%)|517 → 517 (0, 0%)|517 → 517||ns≤2000000 (CPU 不符，未判); scale≤4|within → within|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/go/100KiB|6 → 6|105689 → 106898 (+1209, 1.144%)|114233 → 114233 (0, 0%)|69 → 69 (0, 0%)|69 → 69|MB/s: 969.31 → 958.205 (-11.105, -1.146%)|ns≤1512000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/go/10MiB|6 → 6|4709230.5 → 4760832 (+51601.5, 1.096%)|11503972 → 11503972 (0, 0%)|5907 → 5907 (0, 0%)|5907 → 5907|MB/s: 2226.64 → 2202.565 (-24.075, -1.081%)|ns≤53428800 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/java/100KiB|6 → 6|98710.5 → 97624.5 (-1086, -1.1%)|114233 → 114233 (0, 0%)|69 → 69 (0, 0%)|69 → 69|MB/s: 1037.585 → 1049.13 (+11.545, 1.113%)|ns≤1512000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/java/10MiB|6 → 6|4369122.5 → 4417885 (+48762.5, 1.116%)|11495444 → 11495444 (0, 0%)|5904 → 5904 (0, 0%)|5904 → 5904|MB/s: 2400 → 2373.5 (-26.5, -1.104%)|ns≤53428800 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/json/100KiB|6 → 6|115678 → 120344.5 (+4666.5, 4.034%)|114233 → 114233 (0, 0%)|69 → 69 (0, 0%)|69 → 69|MB/s: 885.57 → 851.305 (-34.265, -3.869%)|ns≤1512000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/json/10MiB|6 → 6|15213694.5 → 12765014 (-2448680.5, -16.095%)|11307899 → 11307898 (-1, 0%)|5836 → 5836 (0, 0%)|5836 → 5836|MB/s: 689.24 → 821.695 (+132.455, 19.218%)|ns≤53428800 (CPU 不符，未判)|unjudged → unjudged|耗时改善|
|BenchmarkEditorViewPrepareReload/markdown/100KiB|6 → 6|71281.5 → 71590 (+308.5, 0.433%)|114361 → 114361 (0, 0%)|70 → 70 (0, 0%)|70 → 70|MB/s: 1437.99 → 1431.8 (-6.19, -0.43%)|ns≤1512000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/markdown/10MiB|6 → 6|3137920 → 3189883 (+51963, 1.656%)|11434452 → 11434466.5 (+14.5, 0%)|5993 → 5993 (0, 0%)|5993 → 5993|MB/s: 3341.65 → 3287.215 (-54.435, -1.629%)|ns≤53428800 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/log/100KiB|6 → 6|36490.5 → 36655.5 (+165, 0.452%)|114361 → 114361 (0, 0%)|70 → 70 (0, 0%)|70 → 70|MB/s: 2807.825 → 2795.175 (-12.65, -0.451%)|ns≤1512000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/log/10MiB|6 → 6|2044995 → 2079996.5 (+35001.5, 1.712%)|11380100 → 11380100 (0, 0%)|6007 → 6007 (0, 0%)|6007 → 6007|MB/s: 5127.57 → 5041.46 (-86.11, -1.679%)|ns≤53428800 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/mixed/100KiB|6 → 6|59718 → 62214.5 (+2496.5, 4.18%)|114361 → 114361 (0, 0%)|70 → 70 (0, 0%)|70 → 70|MB/s: 1715.56 → 1646.755 (-68.805, -4.011%)|ns≤1512000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/mixed/10MiB|6 → 6|3137482 → 3173193.5 (+35711.5, 1.138%)|11402403 → 11402403.5 (+0.5, 0%)|6005 → 6005 (0, 0%)|6005 → 6005|MB/s: 3342.12 → 3304.54 (-37.58, -1.124%)|ns≤53428800 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewRewrap/go/100KiB|6 → 6|53321.5 → 54176 (+854.5, 1.603%)|255.5 → 255 (-0.5, -0.196%)|15 → 15 (0, 0%)|15 → 15||ns≤1153600 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewRewrap/go/10MiB|6 → 6|15548 → 16065.5 (+517.5, 3.328%)|151 → 152 (+1, 0.662%)|9 → 9 (0, 0%)|9 → 9||ns≤16728640 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewMemory/go/100KiB|6 → 6|1526082.5 → 1525889.5 (-193, -0.013%)|243664 → 243664 (0, 0%)|623 → 623 (0, 0%)|623 → 623|retained-B: 77872 → 77872 (0, 0%); retained/text-byte: 0.76 → 0.76 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/go/10MiB|6 → 6|6416689.5 → 6626340.5 (+209651, 3.267%)|11633280 → 11633278 (-2, 0%)|6460 → 6460 (0, 0%)|6460 → 6460|retained-B: 923136 → 923136 (0, 0%); retained/text-byte: 0.088 → 0.088 (0, 0%)|retained-B≤17825792|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/json/100KiB|6 → 6|1499295.5 → 1505363 (+6067.5, 0.405%)|242576 → 242576 (0, 0%)|623 → 623 (0, 0%)|623 → 623|retained-B: 77792 → 77792 (0, 0%); retained/text-byte: 0.759 → 0.759 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/json/10MiB|6 → 6|16399837 → 14394403 (-2005434, -12.228%)|11436112 → 11436112 (0, 0%)|6389 → 6389 (0, 0%)|6389 → 6389|retained-B: 727088 → 727088 (0, 0%); retained/text-byte: 0.069 → 0.069 (0, 0%)|retained-B≤17825792|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/markdown/100KiB|6 → 6|1474463.5 → 1493883.5 (+19420, 1.317%)|248336 → 248336 (0, 0%)|630 → 630 (0, 0%)|630 → 630|retained-B: 80256 → 80256 (0, 0%); retained/text-byte: 0.783 → 0.783 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/markdown/10MiB|6 → 6|4828393.5 → 4945142 (+116748.5, 2.418%)|11568303 → 11568303 (0, 0%)|6552 → 6552 (0, 0%)|6552 → 6552|retained-B: 855872 → 855872 (0, 0%); retained/text-byte: 0.082 → 0.082 (0, 0%)|retained-B≤17825792|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/mixed/100KiB|6 → 6|1472445.5 → 1511507 (+39061.5, 2.653%)|245552 → 245552 (0, 0%)|626 → 626 (0, 0%)|626 → 626|retained-B: 78624 → 78624 (0, 0%); retained/text-byte: 0.767 → 0.767 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/mixed/10MiB|6 → 6|4864274 → 4981336 (+117062, 2.407%)|11533595 → 11533594.5 (-0.5, 0%)|6561 → 6561 (0, 0%)|6561 → 6561|retained-B: 822320 → 822320 (0, 0%); retained/text-byte: 0.078 → 0.078 (0, 0%)|retained-B≤17825792|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-typing-minimap-off/100KiB|6 → 6|7334071 → 7381488.5 (+47417.5, 0.647%)|931024 → 931024 (0, 0%)|2792 → 2792 (0, 0%)|2792 → 2792|edit-delta-B/doc: 188792 → 188792 (0, 0%); retained-B: 367693 → 367640.5 (-52.5, -0.014%); retained/text-byte: 3.59 → 3.59 (0, -0.014%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-typing-minimap-on/100KiB|6 → 6|63270598.5 → 64078515.5 (+807917, 1.277%)|3669184 → 3669184 (0, 0%)|2810 → 2810 (0, 0%)|2810 → 2810|edit-delta-B/doc: 1479032 → 1479032 (0, 0%); retained-B: 1692480 → 1692480 (0, 0%); retained/text-byte: 16.52 → 16.52 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-replace-minimap-off/100KiB|6 → 6|2896870.5 → 2937309 (+40438.5, 1.396%)|2894944 → 2894944 (0, 0%)|1230 → 1230 (0, 0%)|1230 → 1230|edit-delta-B/doc: 920856 → 920856 (0, 0%); retained-B: 997211 → 997211 (0, 0%); retained/text-byte: 9.736 → 9.736 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-replace-minimap-on/100KiB|6 → 6|4935205.5 → 5056625 (+121419.5, 2.46%)|5703376 → 5703376 (0, 0%)|1263 → 1263 (0, 0%)|1263 → 1263|edit-delta-B/doc: 2235688 → 2235688 (0, 0%); retained-B: 2369416 → 2369417.5 (+1.5, 0%); retained/text-byte: 23.13 → 23.13 (0, 0%)|retained-B≤2250752|over; retained-B 2.26 MiB > 2.15 MiB (+5%) → over; retained-B 2.26 MiB > 2.15 MiB (+5%)|已有超预算|
|BenchmarkEditorViewMemory/history-branch-minimap-off/100KiB|6 → 6|2561179 → 2645477 (+84298, 3.291%)|1582891 → 1582892 (+1, 0%)|953 → 953 (0, 0%)|953 → 953|edit-delta-B/doc: 353530 → 353530 (0, 0%); retained-B: 534714 → 534702 (-12, -0.002%); retained/text-byte: 5.22 → 5.22 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-branch-minimap-on/100KiB|6 → 6|4206379.5 → 4351388.5 (+145009, 3.447%)|4373688 → 4373690 (+2, 0%)|984 → 984 (0, 0%)|984 → 984|edit-delta-B/doc: 1662352 → 1662353 (+1, 0%); retained-B: 1900167 → 1900134 (-33, -0.002%); retained/text-byte: 18.55 → 18.55 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-undo-redo-minimap-off/100KiB|6 → 6|2614021.5 → 2673655.5 (+59634, 2.281%)|1575663 → 1575663 (0, 0%)|936 → 936 (0, 0%)|936 → 936|edit-delta-B/doc: 463964 → 463964 (0, 0%); retained-B: 540317 → 540317 (0, 0%); retained/text-byte: 5.275 → 5.275 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-undo-redo-minimap-on/100KiB|6 → 6|4487410 → 4501139.5 (+13729.5, 0.306%)|4380033 → 4380033 (0, 0%)|969 → 969 (0, 0%)|969 → 969|edit-delta-B/doc: 1777525 → 1777525 (0, 0%); retained-B: 1911250 → 1911250 (0, 0%); retained/text-byte: 18.66 → 18.66 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-close-multiple-minimap-off/100KiB|6 → 6|3792225 → 3911152.5 (+118927.5, 3.136%)|2722520 → 2722520 (0, 0%)|2286 → 2286 (0, 0%)|2286 → 2286|after-close-B: 24.975 → 25.185 (+0.21, 0.841%); edit-delta-B/doc: 232869 → 232869 (0, 0%); retained-B: 381939 → 381939 (0, 0%); retained/text-byte: 3.729 → 3.729 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-close-multiple-minimap-on/100KiB|6 → 6|6065599.5 → 6048509 (-17090.5, -0.282%)|11012648 → 11012648 (0, 0%)|2349 → 2349 (0, 0%)|2349 → 2349|after-close-B: 39.9 → 40.42 (+0.52, 1.303%); edit-delta-B/doc: 1533349 → 1533349 (0, 0%); retained-B: 2597213 → 2597213 (0, 0%); retained/text-byte: 25.36 → 25.36 (0, 0%)|retained-B≤2250752|over; retained-B 2.48 MiB > 2.15 MiB (+15%) → over; retained-B 2.48 MiB > 2.15 MiB (+15%)|已有超预算|
|BenchmarkEditorViewMemory/history-typing-minimap-off/10MiB|6 → 6|13536264.5 → 13884465 (+348200.5, 2.572%)|12451613 → 12451614.5 (+1.5, 0%)|9714 → 9714 (0, 0%)|9714 → 9714|edit-delta-B/doc: 219992 → 219992 (0, 0%); retained-B: 10982018 → 10982018 (0, 0%); retained/text-byte: 1.047 → 1.047 (0, 0%)|retained-B≤17825792|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-typing-minimap-on/10MiB|6 → 6|68007791.5 → 68545715.5 (+537924, 0.791%)|15189775.5 → 15189778 (+2.5, 0%)|9732 → 9732 (0, 0%)|9732 → 9732|edit-delta-B/doc: 1510856 → 1510856 (0, 0%); retained-B: 9487896 → 9487896 (0, 0%); retained/text-byte: 0.905 → 0.905 (0, 0%)|retained-B≤17825792|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-replace-minimap-off/10MiB|6 → 6|86140292 → 88170042 (+2029750, 2.356%)|270094133 → 270094135.5 (+2.5, 0%)|53683 → 53683 (0, 0%)|53683 → 53683|edit-delta-B/doc: 44646560 → 44646560 (0, 0%); retained-B: 45568160 → 45568160 (0, 0%); retained/text-byte: 4.346 → 4.346 (0, 0%)|retained-B≤17825792|over; retained-B 43.5 MiB > 17 MiB (+156%) → over; retained-B 43.5 MiB > 17 MiB (+156%)|已有超预算|
|BenchmarkEditorViewMemory/history-replace-minimap-on/10MiB|6 → 6|89294007 → 89866931 (+572924, 0.642%)|272902567.5 → 272902565 (-2.5, 0%)|53716 → 53716 (0, 0%)|53716 → 53716|edit-delta-B/doc: 45961392 → 45961392 (0, 0%); retained-B: 46940352 → 46940352 (0, 0%); retained/text-byte: 4.477 → 4.477 (0, 0%)|retained-B≤17825792|over; retained-B 44.8 MiB > 17 MiB (+163%) → over; retained-B 44.8 MiB > 17 MiB (+163%)|已有超预算|
|BenchmarkEditorViewMemory/history-branch-minimap-off/10MiB|6 → 6|47594320.5 → 48571095.5 (+976775, 2.052%)|140886484.5 → 140886487.5 (+3, 0%)|30111 → 30111 (0, 0%)|30111 → 30111|edit-delta-B/doc: 33491216 → 33491216 (0, 0%); retained-B: 42807875 → 42807875 (0, 0%); retained/text-byte: 4.082 → 4.082 (0, 0%)|retained-B≤17825792|over; retained-B 40.8 MiB > 17 MiB (+140%) → over; retained-B 40.8 MiB > 17 MiB (+140%)|已有超预算|
|BenchmarkEditorViewMemory/history-branch-minimap-on/10MiB|6 → 6|49287816.5 → 50287213.5 (+999397, 2.028%)|143677136 → 143677492 (+356, 0%)|30142 → 30142 (0, 0%)|30142 → 30142|edit-delta-B/doc: 34799965 → 34800144 (+179, 0.001%); retained-B: 44173984 → 43649568 (-524416, -1.187%); retained/text-byte: 4.213 → 4.163 (-0.05, -1.187%)|retained-B≤17825792|over; retained-B 42.1 MiB > 17 MiB (+148%) → over; retained-B 41.6 MiB > 17 MiB (+145%)|已有超预算|
|BenchmarkEditorViewMemory/history-undo-redo-minimap-off/10MiB|6 → 6|48887562.5 → 49194750 (+307187.5, 0.628%)|140874263.5 → 140874256 (-7.5, 0%)|30086 → 30086 (0, 0%)|30087 → 30086|edit-delta-B/doc: 44644224 → 44644224 (0, 0%); retained-B: 45565517 → 45565517 (0, 0%); retained/text-byte: 4.345 → 4.345 (0, 0%)|retained-B≤17825792|over; retained-B 43.5 MiB > 17 MiB (+156%) → over; retained-B 43.5 MiB > 17 MiB (+156%)|已有超预算|
|BenchmarkEditorViewMemory/history-undo-redo-minimap-on/10MiB|6 → 6|50420359.5 → 51157760.5 (+737401, 1.463%)|143678836 → 143678840 (+4, 0%)|30119 → 30119 (0, 0%)|30119 → 30119|edit-delta-B/doc: 45957888 → 45957888 (0, 0%); retained-B: 46936656 → 46936656 (0, 0%); retained/text-byte: 4.476 → 4.476 (0, 0%)|retained-B≤17825792|over; retained-B 44.8 MiB > 17 MiB (+163%) → over; retained-B 44.8 MiB > 17 MiB (+163%)|已有超预算|
|BenchmarkEditorViewMemory/history-close-multiple-minimap-off/10MiB|6 → 6|78371437 → 80529417 (+2157980, 2.754%)|228760250 → 228763970.5 (+3720.5, 0.002%)|54780 → 54805 (+25, 0.046%)|54792 → 54805|after-close-B: 768 → 768 (0, 0%); edit-delta-B/doc: 22323525 → 22323529 (+4, 0%); retained-B: 30242832 → 30242854 (+22, 0%); retained/text-byte: 2.884 → 2.884 (0, 0%)|retained-B≤17825792|over; retained-B 28.8 MiB > 17 MiB (+70%) → over; retained-B 28.8 MiB > 17 MiB (+70%)|已有超预算；分配峰值增加；需复核|
|BenchmarkEditorViewMemory/history-close-multiple-minimap-on/10MiB|6 → 6|81932937.5 → 83600451.5 (+1667514, 2.035%)|237051314.5 → 237052263.5 (+949, 0%)|54849 → 54855 (+6, 0.011%)|54868 → 54868|after-close-B: 768 → 768 (0, 0%); edit-delta-B/doc: 23624005 → 23624011 (+6, 0%); retained-B: 32458106.5 → 32458117 (+10.5, 0%); retained/text-byte: 3.095 → 3.095 (0, 0%)|retained-B≤17825792|over; retained-B 31 MiB > 17 MiB (+82%) → over; retained-B 31 MiB > 17 MiB (+82%)|已有超预算|
|BenchmarkEditorViewReload/go/100KiB|6 → 6|124.7 → 134.15 (+9.45, 7.578%)|229 → 229 (0, 0%)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewReload/go/10MiB|6 → 6|152.85 → 155.55 (+2.7, 1.766%)|229 → 229 (0, 0%)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewWrapSettle/100KiB|6 → 6|252829.5 → 253459 (+629.5, 0.249%)|204006 → 203748 (-258, -0.126%)|626.5 → 626 (-0.5, -0.08%)|627 → 628|frames: 1 → 1 (0, 0%); gc-pause-max-ns: 157353.5 → 127583 (-29770.5, -18.92%); max-cpu-ns: 380854.5 → 376250 (-4604.5, -1.209%); mutex-wait-ns: 353820 → 531860 (+178040, 50.319%); over-25ms: 0 → 0 (0, n/a); over-5ms: 0 → 0 (0, n/a); sched-wait-over-1ms: 0 → 0 (0, n/a); sched-wait-over-5ms: 0 → 0 (0, n/a); worst-cpu-ns: 377042 → 363958.5 (-13083.5, -3.47%); worst-ns: 445521 → 462854.5 (+17333.5, 3.891%)|—|none → none|分配峰值增加；需复核|
|BenchmarkEditorViewWrapSettle/10MiB|6 → 6|18048545 → 18794209 (+745664, 4.131%)|2635612.5 → 2636094 (+481.5, 0.018%)|2192 → 2192 (0, 0%)|2192 → 2192|frames: 1119 → 1116.5 (-2.5, -0.223%); gc-pause-max-ns: 0 → 0 (0, n/a); max-cpu-ns: 172771 → 176417 (+3646, 2.11%); mutex-wait-ns: 74664 → 52336 (-22328, -29.905%); over-25ms: 0 → 0 (0, n/a); over-5ms: 0 → 0 (0, n/a); sched-wait-over-1ms: 0 → 0 (0, n/a); sched-wait-over-5ms: 0 → 0 (0, n/a); worst-cpu-ns: 171479 → 176417 (+4938, 2.88%); worst-ns: 180229 → 180791.5 (+562.5, 0.312%)|—|none → none|阈值内/可能波动|
|BenchmarkEditorViewWorstFrame/open-wrap/100KiB|6 → 6|307093 → 323948 (+16855, 5.489%)|203899.5 → 203122.5 (-777, -0.381%)|628 → 627 (-1, -0.159%)|629 → 628|p99-ns: 270354 → 313083.5 (+42729.5, 15.805%); worst-ns: 427562.5 → 434604 (+7041.5, 1.647%)|—|none → none|p99-ns 增长；需复核|
|BenchmarkEditorViewWorstFrame/open-wrap/10MiB|6 → 6|2547482 → 2567149 (+19667, 0.772%)|285025.5 → 285165 (+139.5, 0.049%)|616 → 616 (0, 0%)|617 → 616|p99-ns: 147687 → 172396 (+24709, 16.731%); worst-ns: 147687 → 172396 (+24709, 16.731%)|—|none → none|p99-ns, worst-ns 增长；需复核|
|BenchmarkEditorViewWorstFrame/resize-wrap/100KiB|6 → 6|149466.5 → 149686.5 (+220, 0.147%)|636 → 636 (0, 0%)|30 → 30 (0, 0%)|30 → 30|p99-ns: 192979.5 → 201396 (+8416.5, 4.361%); worst-ns: 229833.5 → 235583 (+5749.5, 2.502%)|—|none → none|阈值内/可能波动|
|BenchmarkEditorViewWorstFrame/resize-wrap/10MiB|6 → 6|38723 → 38927 (+204, 0.527%)|620 → 620 (0, 0%)|30 → 30 (0, 0%)|30 → 30|p99-ns: 44062.5 → 48353.5 (+4291, 9.738%); worst-ns: 51416.5 → 72020.5 (+20604, 40.073%)|—|none → none|worst-ns 增长；需复核|
|BenchmarkEditorViewWorstFrame/jump-wrap/100KiB|6 → 6|43358.5 → 41002.5 (-2356, -5.434%)|5345 → 5395 (+50, 0.935%)|78.5 → 82 (+3.5, 4.459%)|82 → 83|p99-ns: 56687.5 → 53708 (-2979.5, -5.256%); worst-ns: 175375 → 140271 (-35104, -20.017%)|—|none → none|allocs/op 增长；分配峰值增加；需复核|
|BenchmarkEditorViewWorstFrame/jump-wrap/10MiB|6 → 6|37120 → 39207 (+2087, 5.622%)|6969 → 7015 (+46, 0.66%)|69.5 → 70.5 (+1, 1.439%)|71 → 71|p99-ns: 57708 → 61916.5 (+4208.5, 7.293%); worst-ns: 131583.5 → 145458.5 (+13875, 10.545%)|—|none → none|阈值内/可能波动|
|BenchmarkEditorViewWorstFrame/jump/100KiB|6 → 6|38809 → 36962.5 (-1846.5, -4.758%)|2148 → 2107.5 (-40.5, -1.885%)|15 → 15 (0, 0%)|16 → 15|p99-ns: 48667 → 47125 (-1542, -3.168%); worst-ns: 243812 → 92104 (-151708, -62.223%)|—|none → none|阈值内/可能波动|
|BenchmarkEditorViewWorstFrame/jump/10MiB|6 → 6|28359.5 → 29738.5 (+1379, 4.863%)|2798 → 2800 (+2, 0.071%)|14 → 13 (-1, -7.143%)|14 → 14|p99-ns: 38520.5 → 41166.5 (+2646, 6.869%); worst-ns: 62167 → 95499.5 (+33332.5, 53.618%)|—|none → none|worst-ns 增长；需复核|
|BenchmarkEditorViewWorstFrame/fold/100KiB|6 → 6|33702 → 35004.5 (+1302.5, 3.865%)|4216.5 → 4213 (-3.5, -0.083%)|39 → 39 (0, 0%)|40 → 40|p99-ns: 46666.5 → 49437.5 (+2771, 5.938%); worst-ns: 114708.5 → 128187.5 (+13479, 11.751%)|—|none → none|阈值内/可能波动|
|BenchmarkEditorViewWorstFrame/fold/10MiB|6 → 6|26152 → 26319.5 (+167.5, 0.64%)|3825.5 → 3826 (+0.5, 0.013%)|30 → 30 (0, 0%)|30 → 30|p99-ns: 43208 → 44250 (+1042, 2.412%); worst-ns: 88875 → 86562.5 (-2312.5, -2.602%)|—|none → none|阈值内/可能波动|

### workbench (36)

|场景|样本|ns/op|B/op|allocs/op|最大 allocs/op|专项指标|预算|判定|结论|
|---|---|---|---|---|---|---|---|---|---|
|BenchmarkWorkbenchStartup/welcome|6 → 6|5341580 → 4732560.5 (-609019.5, -11.401%)|2372993 → 2372831 (-162, -0.007%)|1325.5 → 1324 (-1.5, -0.113%)|1567 → 1497||ns≤50000000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkWorkbenchOpenProject/tree/1000files|6 → 6|12035727 → 11688260 (-347467, -2.887%)|4814843 → 4784006.5 (-30836.5, -0.64%)|1986.5 → 1927.5 (-59, -2.97%)|2089 → 2119||ns≤10000000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|分配峰值增加；需复核|
|BenchmarkWorkbenchOpenProject/tree/20000files|6 → 6|12474621 → 12502505.5 (+27884.5, 0.224%)|4818175 → 4807317 (-10858, -0.225%)|1774 → 1827.5 (+53.5, 3.016%)|1876 → 1933||ns≤10000000 (CPU 不符，未判); scale≤1.5|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchTreeExpand/folder100/1000rows|6 → 6|1247632 → 1298092 (+50460, 4.044%)|144284.5 → 144924.5 (+640, 0.444%)|676 → 678 (+2, 0.296%)|679 → 681||ns≤16600000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|分配峰值增加；需复核|
|BenchmarkWorkbenchTreeExpand/folder100/20000rows|6 → 6|1324648 → 1300741 (-23907, -1.805%)|225580 → 223365 (-2215, -0.982%)|1009.5 → 1000 (-9.5, -0.941%)|1026 → 1026||ns≤16600000 (CPU 不符，未判); scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkWorkbenchTreeSelect/click/1000rows|6 → 6|1645131 → 1620420.5 (-24710.5, -1.502%)|120832 → 119387 (-1445, -1.196%)|717 → 711 (-6, -0.837%)|726 → 731||ns≤2000000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|分配峰值增加；需复核|
|BenchmarkWorkbenchTreeSelect/click/20000rows|6 → 6|1929788 → 1642239 (-287549, -14.901%)|263772 → 218392.5 (-45379.5, -17.204%)|1253 → 1103.5 (-149.5, -11.931%)|1338 → 1183||ns≤2000000 (CPU 不符，未判); scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkWorkbenchTreeScroll/wheel/1000rows|6 → 6|264494.5 → 254084 (-10410.5, -3.936%)|13365.5 → 13368 (+2.5, 0.019%)|87 → 87 (0, 0%)|88 → 88||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkWorkbenchTreeScroll/wheel/20000rows|6 → 6|270340.5 → 276921 (+6580.5, 2.434%)|29220 → 29724.5 (+504.5, 1.727%)|151.5 → 153.5 (+2, 1.32%)|167 → 302||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤1.5|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchSearch/warm/1000files|6 → 6|9706744.5 → 9781360.5 (+74616, 0.769%)|35849.5 → 35888 (+38.5, 0.107%)|318 → 323.5 (+5.5, 1.73%)|320 → 329||ns≤50000000 (CPU 不符，未判); scale≤4|unjudged → unjudged|allocs/op 增长；分配峰值增加；需复核|
|BenchmarkWorkbenchSearch/cold/1000files|6 → 6|16059281.5 → 15967642.5 (-91639, -0.571%)|37210.5 → 37315 (+104.5, 0.281%)|338 → 345 (+7, 2.071%)|348 → 355||ns≤1000000000 (CPU 不符，未判); scale≤25|unjudged → unjudged|allocs/op 增长；分配峰值增加；需复核|
|BenchmarkWorkbenchSearch/warm/20000files|6 → 6|53106062.5 → 53046500 (-59562.5, -0.112%)|106688 → 106828 (+140, 0.131%)|613 → 613.5 (+0.5, 0.082%)|623 → 629||ns≤50000000 (CPU 不符，未判); scale≤4|over; scale 5.47x vs 1000files > 4x → over; scale 5.42x vs 1000files > 4x|已有超预算；分配峰值增加；需复核|
|BenchmarkWorkbenchSearch/cold/20000files|6 → 6|173225532 → 178169073 (+4943541, 2.854%)|107632 → 107632 (0, 0%)|625 → 625 (0, 0%)|627 → 626||ns≤1000000000 (CPU 不符，未判); scale≤25|within → within|阈值内/可能波动|
|BenchmarkWorkbenchOutputAppend/line/0lines|6 → 6|211111.5 → 215000 (+3888.5, 1.842%)|7768.5 → 7783 (+14.5, 0.187%)|108 → 108 (0, 0%)|108 → 108|MB/s: 0.35 → 0.345 (-0.005, -1.429%)|ns≤1000000 (CPU 不符，未判); B≤65536; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkWorkbenchOutputAppend/line/4000lines|6 → 6|225368.5 → 230687 (+5318.5, 2.36%)|9962 → 10022 (+60, 0.602%)|134 → 134.5 (+0.5, 0.373%)|135 → 135|MB/s: 0.33 → 0.32 (-0.01, -3.03%)|ns≤1000000 (CPU 不符，未判); B≤65536; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkWorkbenchOutputAppend/64KiB/0lines|6 → 6|1724134.5 → 1748221 (+24086.5, 1.397%)|1075060.5 → 1074225 (-835.5, -0.078%)|2896 → 2896 (0, 0%)|2898 → 2898|MB/s: 38.04 → 37.515 (-0.525, -1.38%)|ns≤8300000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|阈值内/可能波动|
|BenchmarkWorkbenchOutputAppend/64KiB/4000lines|6 → 6|1752976.5 → 1859391.5 (+106415, 6.071%)|1086077 → 1086920 (+843, 0.078%)|2883 → 2885.5 (+2.5, 0.087%)|2888 → 2893|MB/s: 37.42 → 35.275 (-2.145, -5.732%)|ns≤8300000 (CPU 不符，未判); scale≤1.5|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchOutputScroll/wheel/4000lines|6 → 6|213975 → 236057 (+22082, 10.32%)|7072 → 7105.5 (+33.5, 0.474%)|102 → 102.5 (+0.5, 0.49%)|103 → 103||ns≤1000000 (CPU 不符，未判); B≤65536|within → within|阈值内/可能波动|
|BenchmarkWorkbenchType/plain/100KiB|6 → 6|670037 → 681134 (+11097, 1.656%)|17054.5 → 16725.5 (-329, -1.929%)|146.5 → 150.5 (+4, 2.73%)|157 → 160||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|allocs/op 增长；分配峰值增加；需复核|
|BenchmarkWorkbenchType/plain/10MiB|6 → 6|650072 → 685879.5 (+35807.5, 5.508%)|41698.5 → 44061 (+2362.5, 5.666%)|137 → 145 (+8, 5.839%)|141 → 146||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchType/breakpoint/100KiB|6 → 6|646997 → 706071.5 (+59074.5, 9.131%)|18600 → 18963 (+363, 1.952%)|152.5 → 161.5 (+9, 5.902%)|157 → 168||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchType/breakpoint/10MiB|6 → 6|659154.5 → 673408 (+14253.5, 2.162%)|27687 → 41742.5 (+14055.5, 50.766%)|144.5 → 139.5 (-5, -3.46%)|148 → 144||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|阈值内/可能波动|
|BenchmarkWorkbenchType/breakpointBelow/100KiB|6 → 6|683621 → 750333 (+66712, 9.759%)|22957.5 → 21427.5 (-1530, -6.664%)|185 → 190 (+5, 2.703%)|190 → 193||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|allocs/op 增长；分配峰值增加；需复核|
|BenchmarkWorkbenchType/breakpointBelow/10MiB|6 → 6|666725.5 → 704710 (+37984.5, 5.697%)|45954 → 47413 (+1459, 3.175%)|170 → 169.5 (-0.5, -0.294%)|175 → 177||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchType/breakpointEnd/100KiB|6 → 6|682570.5 → 702180 (+19609.5, 2.873%)|22726.5 → 23813.5 (+1087, 4.783%)|185 → 186 (+1, 0.541%)|193 → 193||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|阈值内/可能波动|
|BenchmarkWorkbenchType/breakpointEnd/10MiB|6 → 6|662975.5 → 713615.5 (+50640, 7.638%)|45092.5 → 48069 (+2976.5, 6.601%)|167 → 171 (+4, 2.395%)|176 → 175||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|阈值内/可能波动|
|BenchmarkWorkbenchTypeLayers/window/100KiB|6 → 6|61640.5 → 61599.5 (-41, -0.067%)|6001.5 → 6449 (+447.5, 7.456%)|52.5 → 56.5 (+4, 7.619%)|58 → 60|dispatch-ns/op: 4454 → 5009 (+555, 12.461%); hits/frame: 1 → 1 (0, 0%); late-ns/op: 22.71 → 22.105 (-0.605, -2.664%); late-paints/op: 0 → 0 (0, n/a); p95-ns: 71228.5 → 73854 (+2625.5, 3.686%); paint-ns/op: 44857.5 → 43602.5 (-1255, -2.798%); paints/op: 1 → 1 (0, 0%); publish-ns/op: 12622 → 13342 (+720, 5.704%); rects/frame: 5 → 5 (0, 0%); texts/frame: 72 → 72 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchTypeLayers/window/10MiB|6 → 6|46046.5 → 44324.5 (-1722, -3.74%)|3896.5 → 3901 (+4.5, 0.115%)|23 → 23 (0, 0%)|24 → 24|dispatch-ns/op: 5496.5 → 5260.5 (-236, -4.294%); hits/frame: 1 → 1 (0, 0%); late-ns/op: 23.75 → 21.57 (-2.18, -9.179%); late-paints/op: 0 → 0 (0, n/a); p95-ns: 56521 → 54375 (-2146, -3.797%); paint-ns/op: 28002.5 → 26765.5 (-1237, -4.417%); paints/op: 1 → 1 (0, 0%); publish-ns/op: 12232 → 12086 (-146, -1.194%); rects/frame: 5 → 5 (0, 0%); texts/frame: 72 → 72 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|阈值内/可能波动|
|BenchmarkWorkbenchTypeLayers/workbench/100KiB|6 → 6|665799.5 → 678287.5 (+12488, 1.876%)|16293.5 → 16382.5 (+89, 0.546%)|154 → 152 (-2, -1.299%)|156 → 164|dispatch-ns/op: 7234 → 7685 (+451, 6.234%); hits/frame: 55 → 55 (0, 0%); late-ns/op: 180265.5 → 178469 (-1796.5, -0.997%); late-paints/op: 0.831 → 0.828 (-0.003, -0.301%); p95-ns: 506937.5 → 528854.5 (+21917, 4.323%); paint-ns/op: 367828 → 372466.5 (+4638.5, 1.261%); paints/op: 1.01 → 1.01 (-0.001, -0.049%); publish-ns/op: 108432 → 109289.5 (+857.5, 0.791%); rects/frame: 40.5 → 40 (-0.5, -1.235%); texts/frame: 80 → 80 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchTypeLayers/workbench/10MiB|6 → 6|651545 → 684952.5 (+33407.5, 5.127%)|37708 → 38816 (+1108, 2.938%)|139 → 141.5 (+2.5, 1.799%)|144 → 146|dispatch-ns/op: 8102 → 8525 (+423, 5.221%); hits/frame: 55 → 55 (0, 0%); late-ns/op: 178305 → 196667 (+18362, 10.298%); late-paints/op: 0.858 → 0.883 (+0.025, 2.973%); p95-ns: 487167 → 520708 (+33541, 6.885%); paint-ns/op: 354888 → 367589.5 (+12701.5, 3.579%); paints/op: 1.006 → 1.007 (+0.001, 0.099%); publish-ns/op: 106618.5 → 110086.5 (+3468, 3.253%); rects/frame: 40 → 40.5 (+0.5, 1.25%); texts/frame: 80 → 80 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchTypeLayers/console/100KiB|6 → 6|656914.5 → 680863 (+23948.5, 3.646%)|19788.5 → 19744 (-44.5, -0.225%)|262 → 261 (-1, -0.382%)|277 → 277|dispatch-ns/op: 6339.5 → 6634.5 (+295, 4.653%); hits/frame: 68 → 68 (0, 0%); late-ns/op: 220835 → 227205.5 (+6370.5, 2.885%); late-paints/op: 0.837 → 0.83 (-0.008, -0.908%); p95-ns: 448146 → 483208.5 (+35062.5, 7.824%); paint-ns/op: 303157.5 → 311866 (+8708.5, 2.873%); paints/op: 1.006 → 1.007 (+0.001, 0.099%); publish-ns/op: 126743.5 → 130110.5 (+3367, 2.657%); rects/frame: 38 → 38 (0, 0%); texts/frame: 72 → 72 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|阈值内/可能波动|
|BenchmarkWorkbenchTypeLayers/console/10MiB|6 → 6|646075 → 666275 (+20200, 3.127%)|19716 → 31964.5 (+12248.5, 62.125%)|248.5 → 254 (+5.5, 2.213%)|256 → 259|dispatch-ns/op: 7266 → 7893.5 (+627.5, 8.636%); hits/frame: 68 → 68 (0, 0%); late-ns/op: 214763.5 → 228098.5 (+13335, 6.209%); late-paints/op: 0.815 → 0.858 (+0.044, 5.346%); p95-ns: 442854.5 → 469208.5 (+26354, 5.951%); paint-ns/op: 292805.5 → 300575 (+7769.5, 2.653%); paints/op: 1.003 → 1.006 (+0.003, 0.299%); publish-ns/op: 126411 → 129254.5 (+2843.5, 2.249%); rects/frame: 38 → 38.5 (+0.5, 1.316%); texts/frame: 72 → 72 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchTypeLayers/output/100KiB|6 → 6|679979.5 → 707803.5 (+27824, 4.092%)|23214 → 23661.5 (+447.5, 1.928%)|291 → 301 (+10, 3.436%)|302 → 306|dispatch-ns/op: 6505 → 7022 (+517, 7.948%); hits/frame: 68 → 68 (0, 0%); late-ns/op: 218580.5 → 242290 (+23709.5, 10.847%); late-paints/op: 0.819 → 0.883 (+0.065, 7.882%); p95-ns: 457000 → 471062.5 (+14062.5, 3.077%); paint-ns/op: 305925.5 → 309900.5 (+3975, 1.299%); paints/op: 1.005 → 1.003 (-0.002, -0.199%); publish-ns/op: 127827 → 128450 (+623, 0.487%); rects/frame: 38 → 38.5 (+0.5, 1.316%); texts/frame: 72 → 72 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchTypeLayers/output/10MiB|6 → 6|674204.5 → 686765 (+12560.5, 1.863%)|35802 → 23178 (-12624, -35.261%)|284 → 285.5 (+1.5, 0.528%)|285 → 288|dispatch-ns/op: 6989.5 → 7289 (+299.5, 4.285%); hits/frame: 68 → 68 (0, 0%); late-ns/op: 225149.5 → 231549 (+6399.5, 2.842%); late-paints/op: 0.843 → 0.86 (+0.017, 2.047%); p95-ns: 449854.5 → 454708.5 (+4854, 1.079%); paint-ns/op: 294092 → 296433.5 (+2341.5, 0.796%); paints/op: 1.004 → 1.003 (-0.001, -0.1%); publish-ns/op: 126383.5 → 127393 (+1009.5, 0.799%); rects/frame: 38 → 38 (0, 0%); texts/frame: 72 → 72 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchAgentStream/delta/10turns|6 → 6|360766 → 350500.5 (-10265.5, -2.845%)|42893.5 → 42962 (+68.5, 0.16%)|231 → 231 (0, 0%)|231 → 231||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkWorkbenchAgentStream/delta/400turns|6 → 6|403574 → 407006.5 (+3432.5, 0.851%)|104829.5 → 104840 (+10.5, 0.01%)|464 → 464 (0, 0%)|464 → 464||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤1.5|within → within|阈值内/可能波动|

### special (28)

|场景|样本|ns/op|B/op|allocs/op|最大 allocs/op|专项指标|预算|判定|结论|
|---|---|---|---|---|---|---|---|---|---|
|BenchmarkOpenProjectWithSyntheticBuildBackend|6 → 6|14030777 → 14841064 (+810287, 5.775%)|5398307.5 → 5314978.5 (-83329, -1.544%)|3977 → 3758.5 (-218.5, -5.494%)|4578 → 4470||—|none → none|阈值内/可能波动|
|BenchmarkProjectTreeFirstExpand500|6 → 6|5100791.5 → 5353382 (+252590.5, 4.952%)|15745635.5 → 15877896 (+132260.5, 0.84%)|3933 → 3946.5 (+13.5, 0.343%)|3954 → 3974||—|none → none|分配峰值增加；需复核|
|BenchmarkProjectTreeResize1000|6 → 6|321164 → 326467.5 (+5303.5, 1.651%)|8816.5 → 8850 (+33.5, 0.38%)|78 → 78 (0, 0%)|79 → 79||—|none → none|阈值内/可能波动|
|BenchmarkGitPanels/CommitPaint/1000changes|6 → 6|242846.5 → 243587.5 (+741, 0.305%)|7056 → 7056 (0, 0%)|131 → 131 (0, 0%)|131 → 131||—|none → none|阈值内/可能波动|
|BenchmarkGitPanels/CommitScroll/1000changes|6 → 6|285642 → 293172.5 (+7530.5, 2.636%)|11169.5 → 11172 (+2.5, 0.022%)|138.5 → 139 (+0.5, 0.361%)|139 → 139||—|none → none|阈值内/可能波动|
|BenchmarkGitPanels/DiffPaint/5000lines|6 → 6|383931.5 → 392049.5 (+8118, 2.114%)|7616 → 7616 (0, 0%)|155 → 155 (0, 0%)|155 → 155||—|none → none|阈值内/可能波动|
|BenchmarkGitPanels/DiffScroll/5000lines|6 → 6|423444 → 469364.5 (+45920.5, 10.845%)|8112 → 8112 (0, 0%)|157 → 157 (0, 0%)|157 → 157||—|none → none|阈值内/可能波动|
|BenchmarkVcsChangeLists/Paint/1000changes|6 → 6|238829 → 273637.5 (+34808.5, 14.575%)|4432 → 4432 (0, 0%)|79 → 79 (0, 0%)|82 → 82||—|none → none|阈值内/可能波动|
|BenchmarkVcsChangeLists/Scroll/1000changes|6 → 6|287456 → 294543 (+7087, 2.465%)|11692 → 11692 (0, 0%)|91 → 91 (0, 0%)|91 → 91||—|none → none|阈值内/可能波动|
|BenchmarkGitLogAppend100/Projection/1000|6 → 6|4676173 → 5010610.5 (+334437.5, 7.152%)|2450221 → 2469249 (+19028, 0.777%)|12060 → 12061 (+1, 0.008%)|12061 → 12063||—|none → none|分配峰值增加；需复核|
|BenchmarkGitLogAppend100/Page/1000|6 → 6|4878018 → 5155821.5 (+277803.5, 5.695%)|2837792 → 2820709.5 (-17082.5, -0.602%)|12250.5 → 12250.5 (0, 0%)|12252 → 12251|publish-ns/op: 2817 → 3020.5 (+203.5, 7.224%)|—|none → none|阈值内/可能波动|
|BenchmarkGitLogAppend100/Projection/5000|6 → 6|22189527 → 22920999.5 (+731472.5, 3.296%)|13288257 → 12674892.5 (-613364.5, -4.616%)|55725.5 → 55717 (-8.5, -0.015%)|55727 → 55725||—|none → none|阈值内/可能波动|
|BenchmarkGitLogAppend100/Page/5000|6 → 6|22317747.5 → 23630139 (+1312391.5, 5.88%)|14308729 → 14488637 (+179908, 1.257%)|55810.5 → 55812 (+1.5, 0.003%)|55813 → 55828|publish-ns/op: 3546 → 4905 (+1359, 38.325%)|—|none → none|publish-ns/op 增长；分配峰值增加；需复核|
|BenchmarkGitLogAppend100/Projection/10000|6 → 6|44480825 → 45017966.5 (+537141.5, 1.208%)|29281115 → 27286082.5 (-1995032.5, -6.813%)|110349 → 110332.5 (-16.5, -0.015%)|110362 → 110350||—|none → none|阈值内/可能波动|
|BenchmarkGitLogAppend100/Page/10000|6 → 6|45383266.5 → 47589658.5 (+2206392, 4.862%)|32362884.5 → 30368898.5 (-1993986, -6.161%)|110472.5 → 110458 (-14.5, -0.013%)|110484 → 110472|publish-ns/op: 4525 → 5591.5 (+1066.5, 23.569%)|—|none → none|publish-ns/op 增长；需复核|
|BenchmarkGitLogSteady/Rows10k/query=|6 → 6|21.58 → 21.955 (+0.375, 1.738%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkGitLogSteady/Rows10k/query=topic09|6 → 6|22.255 → 21.94 (-0.315, -1.415%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkGitLogSteady/Selection10k|6 → 6|194.6 → 209.75 (+15.15, 7.785%)|272 → 272 (0, 0%)|2 → 2 (0, 0%)|2 → 2||—|none → none|阈值内/可能波动|
|BenchmarkGitLogSteady/Paint10kRefs50kCommits|6 → 6|303374.5 → 306508 (+3133.5, 1.033%)|5787 → 5792 (+5, 0.086%)|83 → 83 (0, 0%)|84 → 84||—|none → none|阈值内/可能波动|
|BenchmarkLargeDocumentWindow/wheel/10MiB|6 → 6|484849 → 436294 (-48555, -10.014%)|5775.5 → 5055.5 (-720, -12.466%)|112 → 97 (-15, -13.393%)|113 → 115|p99-ns: 556353.5 → 577750 (+21396.5, 3.846%); worst-ns: 617000 → 627083.5 (+10083.5, 1.634%)|—|none → none|分配峰值增加；需复核|
|BenchmarkLargeDocumentWindow/fling/10MiB|6 → 6|976864.5 → 988639.5 (+11775, 1.205%)|11395 → 11395 (0, 0%)|171 → 171 (0, 0%)|171 → 171|p99-ns: 1701542 → 1737750 (+36208, 2.128%); worst-ns: 1792375 → 1807083.5 (+14708.5, 0.821%)|—|none → none|阈值内/可能波动|
|BenchmarkMarkdownEditing/selection/5actions|6 → 6|640640 → 671744.5 (+31104.5, 4.855%)|66422.5 → 66468.5 (+46, 0.069%)|252 → 252 (0, 0%)|253 → 254||—|none → none|分配峰值增加；需复核|
|BenchmarkMarkdownEditing/slashInput/6headings|6 → 6|689365.5 → 690309 (+943.5, 0.137%)|19756.5 → 19744 (-12.5, -0.063%)|276 → 276 (0, 0%)|276 → 276||—|none → none|阈值内/可能波动|
|BenchmarkMarkdownEditing/slashPaint/13items|6 → 6|244027 → 243470.5 (-556.5, -0.228%)|2922 → 2922 (0, 0%)|73 → 73 (0, 0%)|73 → 73||—|none → none|阈值内/可能波动|
|BenchmarkPluginProcessView/Paint/1000rows|6 → 6|158728 → 161385.5 (+2657.5, 1.674%)|2112 → 2112 (0, 0%)|43 → 43 (0, 0%)|43 → 43||—|none → none|阈值内/可能波动|
|BenchmarkChromeEditorScroll/default|6 → 6|358905.5 → 394751.5 (+35846, 9.988%)|12019.5 → 13219 (+1199.5, 9.98%)|74.5 → 79.5 (+5, 6.711%)|78 → 85||—|none → none|B/op, allocs/op 增长；分配峰值增加；需复核|
|BenchmarkChromeEditorScroll/rebound|6 → 6|367542 → 381812 (+14270, 3.883%)|10091.5 → 8239 (-1852.5, -18.357%)|74 → 76 (+2, 2.703%)|78 → 78||—|none → none|阈值内/可能波动|
|BenchmarkChromeTooltips|6 → 6|35.05 → 35.28 (+0.23, 0.656%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|

### encoding (9)

|场景|样本|ns/op|B/op|allocs/op|最大 allocs/op|专项指标|预算|判定|结论|
|---|---|---|---|---|---|---|---|---|---|
|BenchmarkLargeDocumentEncoding/read/gbk/64MiB|6 → 6|334288812.5 → 341287083.5 (+6998271, 2.093%)|387589888 → 386891768 (-698120, -0.18%)|40141 → 40143.5 (+2.5, 0.006%)|40215 → 40225|MB/s: 185.78 → 181.97 (-3.81, -2.051%)|—|none → none|分配峰值增加；需复核|
|BenchmarkLargeDocumentEncoding/firstFrame/gbk/64MiB|6 → 6|347938687 → 355740125 (+7801438, 2.242%)|401989888 → 402132340 (+142452, 0.035%)|48565 → 48704.5 (+139.5, 0.287%)|48752 → 48775|MB/s: 178.49 → 174.575 (-3.915, -2.193%)|—|none → none|分配峰值增加；需复核|
|BenchmarkLargeDocumentEncoding/write/gbk/64MiB|6 → 6|1450571104 → 1510322729 (+59751625, 4.119%)|352929524 → 350546840 (-2382684, -0.675%)|1456 → 1447 (-9, -0.618%)|1464 → 1472|MB/s: 42.815 → 41.12 (-1.695, -3.959%)|—|none → none|分配峰值增加；需复核|
|BenchmarkLargeDocumentEncoding/read/utf-16le/64MiB|6 → 6|412413416.5 → 447148916.5 (+34735500, 8.422%)|527339424 → 527342296 (+2872, 0.001%)|41296.5 → 41301.5 (+5, 0.012%)|41305 → 41322|MB/s: 276.905 → 255.865 (-21.04, -7.598%)|—|none → none|分配峰值增加；需复核|
|BenchmarkLargeDocumentEncoding/firstFrame/utf-16le/64MiB|6 → 6|429133958 → 465964145.5 (+36830187.5, 8.582%)|544554596 → 543216984 (-1337612, -0.246%)|49914.5 → 49692.5 (-222, -0.445%)|49998 → 50038|MB/s: 266.115 → 245.08 (-21.035, -7.904%)|—|none → none|分配峰值增加；需复核|
|BenchmarkLargeDocumentEncoding/write/utf-16le/64MiB|6 → 6|477961271 → 549113250 (+71151979, 14.887%)|471573952 → 471579136 (+5184, 0.001%)|1451.5 → 1457.5 (+6, 0.413%)|1461 → 1461|MB/s: 238.93 → 208.045 (-30.885, -12.926%)|—|none → none|阈值内/可能波动|
|BenchmarkLargeDocumentEncoding/read/utf-8-bom/64MiB|6 → 6|68709625 → 82760688 (+14051063, 20.45%)|85071976 → 85072072 (+96, 0%)|38763 → 38773 (+10, 0.026%)|38773 → 38773|MB/s: 976.705 → 810.955 (-165.75, -16.97%)|—|none → none|明显变慢；需复核|
|BenchmarkLargeDocumentEncoding/firstFrame/utf-8-bom/64MiB|6 → 6|80141396 → 91224916.5 (+11083520.5, 13.83%)|95070248 → 95212096 (+141848, 0.149%)|45775 → 45952.5 (+177.5, 0.388%)|45929 → 46061|MB/s: 837.445 → 735.725 (-101.72, -12.146%)|—|none → none|分配峰值增加；需复核|
|BenchmarkLargeDocumentEncoding/write/utf-8-bom/64MiB|6 → 6|28635875 → 29249833 (+613958, 2.144%)|9092976 → 6703104 (-2389872, -26.283%)|118 → 99 (-19, -16.102%)|118 → 102|MB/s: 2343.53 → 2294.335 (-49.195, -2.099%)|—|none → none|阈值内/可能波动|

### modules (61)

|场景|样本|ns/op|B/op|allocs/op|最大 allocs/op|专项指标|预算|判定|结论|
|---|---|---|---|---|---|---|---|---|---|
|BenchmarkDocBlockPaint|6 → 6|9908.5 → 10088 (+179.5, 1.812%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkDocBlockScroll|6 → 6|9919 → 10257.5 (+338.5, 3.413%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkTableScroll|6 → 6|190783.5 → 194528 (+3744.5, 1.963%)|8601.5 → 8609.5 (+8, 0.093%)|231 → 231 (0, 0%)|231 → 231||—|none → none|阈值内/可能波动|
|BenchmarkTableKeyDown|6 → 6|374857.5 → 382093 (+7235.5, 1.93%)|21547 → 21566 (+19, 0.088%)|611 → 610 (-1, -0.164%)|611 → 610||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/GitStatus/2000files|6 → 6|10757941.5 → 11233082.5 (+475141, 4.417%)|105771.5 → 105920.5 (+149, 0.141%)|183 → 184.5 (+1.5, 0.82%)|194 → 199||—|none → none|分配峰值增加；需复核|
|BenchmarkCoreCommand/GitDiff/2000lines|6 → 6|9520616 → 10114656.5 (+594040.5, 6.24%)|2027582 → 2027791.5 (+209.5, 0.01%)|12790 → 12792 (+2, 0.016%)|12799 → 12800||—|none → none|分配峰值增加；需复核|
|BenchmarkCoreCommand/GitHistoryPage/100|6 → 6|8351559.5 → 8885210 (+533650.5, 6.39%)|118095.5 → 118614.5 (+519, 0.439%)|468 → 482 (+14, 2.991%)|474 → 485||—|none → none|allocs/op 增长；分配峰值增加；需复核|
|BenchmarkCoreCommand/GitCommitFiles|6 → 6|4321174 → 6765400 (+2444226, 56.564%)|1503.5 → 1452 (-51.5, -3.425%)|19 → 19 (0, 0%)|21 → 21||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/GitReferences/100|6 → 6|29714309.5 → 33045610.5 (+3331301, 11.211%)|69455 → 69514 (+59, 0.085%)|241.5 → 241.5 (0, 0%)|257 → 264||—|none → none|分配峰值增加；需复核|
|BenchmarkCoreCommand/GitBlame/2000lines|6 → 6|41913139 → 49513895.5 (+7600756.5, 18.135%)|796530.5 → 796771 (+240.5, 0.03%)|39 → 39 (0, 0%)|50 → 63||—|none → none|明显变慢；分配峰值增加；需复核|
|BenchmarkCoreCommand/GitGraph/5000|6 → 6|20113873 → 20722362 (+608489, 3.025%)|12553944 → 12552264.5 (-1679.5, -0.013%)|49607.5 → 49605 (-2.5, -0.005%)|49649 → 49652||—|none → none|分配峰值增加；需复核|
|BenchmarkCoreCommand/ListDirectories/2000files|6 → 6|10943187.5 → 11704992 (+761804.5, 6.961%)|877046 → 877113.5 (+67.5, 0.008%)|4231.5 → 4232 (+0.5, 0.012%)|4239 → 4242||—|none → none|分配峰值增加；需复核|
|BenchmarkCoreCommand/ReadFile/2000lines|6 → 6|196362 → 201484 (+5122, 2.608%)|95640.5 → 95642 (+1.5, 0.002%)|22 → 22 (0, 0%)|22 → 22||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/ProjectTreeRows/20000|6 → 6|8059795 → 8077189 (+17394, 0.216%)|6144050.5 → 6144030.5 (-20, 0%)|120.5 → 121 (+0.5, 0.415%)|130 → 125||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/MarkdownEditPlan|6 → 6|7875.5 → 7875 (-0.5, -0.006%)|1657 → 1657 (0, 0%)|20 → 20 (0, 0%)|20 → 20||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/MarkdownOutline/500|6 → 6|2266699.5 → 2299139 (+32439.5, 1.431%)|598808.5 → 599973.5 (+1165, 0.195%)|531 → 531 (0, 0%)|532 → 532||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/ClassifyNavigationTarget|6 → 6|6849.5 → 7018 (+168.5, 2.46%)|1656.5 → 1657 (+0.5, 0.03%)|18 → 18 (0, 0%)|18 → 18||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/HoverDoc|6 → 6|225424.5 → 228348.5 (+2924, 1.297%)|93293.5 → 93296.5 (+3, 0.003%)|283.5 → 284 (+0.5, 0.176%)|284 → 284||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/MergeCompletions/4000|6 → 6|323492.5 → 347455 (+23962.5, 7.407%)|221328 → 221283.5 (-44.5, -0.02%)|37 → 36.5 (-0.5, -1.351%)|37 → 37||—|none → none|阈值内/可能波动|
|BenchmarkCoreToggleLineComment/100KiB|6 → 6|259921.5 → 269919 (+9997.5, 3.846%)|243832.5 → 242764 (-1068.5, -0.438%)|15 → 15 (0, 0%)|15 → 15|MB/s: 394.005 → 379.41 (-14.595, -3.704%)|—|none → none|阈值内/可能波动|
|BenchmarkCoreToggleLineComment/1MiB|6 → 6|2646495 → 2791015.5 (+144520.5, 5.461%)|2651840 → 2517714 (-134126, -5.058%)|20 → 19 (-1, -5%)|21 → 20|MB/s: 396.22 → 376.145 (-20.075, -5.067%)|—|none → none|阈值内/可能波动|
|BenchmarkCoreToggleLineComment/8MiB|6 → 6|22995970 → 23669400.5 (+673430.5, 2.928%)|21470276 → 20421734 (-1048542, -4.884%)|21.5 → 23 (+1.5, 6.977%)|25 → 26|MB/s: 364.785 → 354.415 (-10.37, -2.843%)|—|none → none|分配峰值增加；需复核|
|BenchmarkOutputEncodingBridge/ascii/4096/text|6 → 6|2866885.5 → 2946944.5 (+80059, 2.793%)|1924136 → 1924152 (+16, 0.001%)|1523.5 → 1522.5 (-1, -0.066%)|1527 → 1526|MB/s: 91.46 → 88.97 (-2.49, -2.723%)|—|none → none|阈值内/可能波动|
|BenchmarkOutputEncodingBridge/ascii/4096/bytes|6 → 6|3421356 → 4399325 (+977969, 28.584%)|2634695 → 2634610.5 (-84.5, -0.003%)|1661 → 1662 (+1, 0.06%)|1666 → 1665|MB/s: 76.635 → 59.62 (-17.015, -22.203%)|—|none → none|明显变慢；需复核|
|BenchmarkOutputEncodingBridge/ascii/32768/text|6 → 6|2564766.5 → 2860964.5 (+296198, 11.549%)|1992051.5 → 1988443.5 (-3608, -0.181%)|243.5 → 241 (-2.5, -1.027%)|244 → 243|MB/s: 102.23 → 91.645 (-10.585, -10.354%)|—|none → none|阈值内/可能波动|
|BenchmarkOutputEncodingBridge/ascii/32768/bytes|6 → 6|3025378 → 3548497 (+523119, 17.291%)|2656677 → 2658628 (+1951, 0.073%)|267 → 266 (-1, -0.375%)|268 → 269|MB/s: 86.665 → 73.89 (-12.775, -14.741%)|—|none → none|明显变慢；分配峰值增加；需复核|
|BenchmarkOutputEncodingBridge/utf8/4096/text|6 → 6|3191704 → 3881280.5 (+689576.5, 21.605%)|1930917 → 1930362 (-555, -0.029%)|1514.5 → 1513 (-1.5, -0.099%)|1515 → 1515|MB/s: 82.15 → 67.62 (-14.53, -17.687%)|—|none → none|明显变慢；需复核|
|BenchmarkOutputEncodingBridge/utf8/4096/bytes|6 → 6|3629427.5 → 4394882.5 (+765455, 21.09%)|2647298 → 2646673.5 (-624.5, -0.024%)|1650 → 1650 (0, 0%)|1651 → 1651|MB/s: 72.24 → 59.735 (-12.505, -17.31%)|—|none → none|明显变慢；需复核|
|BenchmarkOutputEncodingBridge/utf8/32768/text|6 → 6|2867149 → 3373350.5 (+506201.5, 17.655%)|1988530 → 1989126 (+596, 0.03%)|243.5 → 242 (-1.5, -0.616%)|244 → 244|MB/s: 91.45 → 77.73 (-13.72, -15.003%)|—|none → none|明显变慢；需复核|
|BenchmarkOutputEncodingBridge/utf8/32768/bytes|6 → 6|3322469 → 3820543 (+498074, 14.991%)|2658132.5 → 2655543.5 (-2589, -0.097%)|268 → 268 (0, 0%)|269 → 270|MB/s: 78.92 → 68.65 (-10.27, -13.013%)|—|none → none|分配峰值增加；需复核|
|BenchmarkOutputEncodingBridge/mixed-1pct-gbk/4096/bytes|6 → 6|3758447 → 4203130 (+444683, 11.832%)|2651613.5 → 2651136.5 (-477, -0.018%)|1648 → 1648 (0, 0%)|1651 → 1654|MB/s: 69.755 → 62.37 (-7.385, -10.587%)|—|none → none|分配峰值增加；需复核|
|BenchmarkOutputEncodingBridge/mixed-1pct-gbk/32768/bytes|6 → 6|3369887.5 → 3745291.5 (+375404, 11.14%)|2657497.5 → 2655921.5 (-1576, -0.059%)|266 → 265.5 (-0.5, -0.188%)|267 → 267|MB/s: 77.795 → 70.02 (-7.775, -9.994%)|—|none → none|阈值内/可能波动|
|BenchmarkOutputEncodingBridge/gbk/4096/bytes|6 → 6|3944536.5 → 4415973.5 (+471437, 11.952%)|2693942 → 2693890 (-52, -0.002%)|1656.5 → 1657.5 (+1, 0.06%)|1660 → 1660|MB/s: 66.475 → 59.38 (-7.095, -10.673%)|—|none → none|阈值内/可能波动|
|BenchmarkOutputEncodingBridge/gbk/32768/bytes|6 → 6|3573079.5 → 3749161 (+176081.5, 4.928%)|2666280.5 → 2663901.5 (-2379, -0.089%)|268 → 268 (0, 0%)|271 → 272|MB/s: 73.385 → 69.96 (-3.425, -4.667%)|—|none → none|分配峰值增加；需复核|
|BenchmarkRankNamesMarketplace1000|6 → 6|2431956.5 → 2408717 (-23239.5, -0.956%)|371250.5 → 366908.5 (-4342, -1.17%)|30 → 29.5 (-0.5, -1.667%)|32 → 31||—|none → none|阈值内/可能波动|
|BenchmarkEverywhereSearchIndex/warm|6 → 6|5305289 → 5564187 (+258898, 4.88%)|40936 → 40858 (-78, -0.191%)|136 → 135.5 (-0.5, -0.368%)|136 → 136||—|none → none|阈值内/可能波动|
|BenchmarkEverywhereSearchIndex/rebuild|6 → 6|14627871 → 16479152.5 (+1851281.5, 12.656%)|41856.5 → 41861 (+4.5, 0.011%)|150 → 150 (0, 0%)|152 → 153||—|none → none|分配峰值增加；需复核|
|BenchmarkWorkspaceSearchIndex/warm|6 → 6|5803597.5 → 5836685.5 (+33088, 0.57%)|141149.5 → 140936 (-213.5, -0.151%)|347 → 344 (-3, -0.865%)|347 → 347||—|none → none|阈值内/可能波动|
|BenchmarkWorkspaceSearchIndex/rebuild|6 → 6|37029882 → 38971861.5 (+1941979.5, 5.244%)|142396 → 142916 (+520, 0.365%)|365 → 373 (+8, 2.192%)|375 → 376||—|none → none|分配峰值增加；需复核|
|BenchmarkTokenizeJava|6 → 6|617056 → 644342.5 (+27286.5, 4.422%)|9644 → 10009.5 (+365.5, 3.79%)|116.5 → 119 (+2.5, 2.146%)|120 → 122|ns/line: 6361.5 → 6642.5 (+281, 4.417%)|—|none → none|allocs/op 增长；分配峰值增加；需复核|
|BenchmarkHighlighterLine|6 → 6|14.985 → 17.065 (+2.08, 13.881%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkHighlighterTypeLetter|6 → 6|221599 → 219729 (-1870, -0.844%)|5002 → 4999 (-3, -0.06%)|58 → 58 (0, 0%)|58 → 58||—|none → none|阈值内/可能波动|
|BenchmarkHighlighterKeystroke|6 → 6|1122 → 1157.5 (+35.5, 3.164%)|1824 → 1824 (0, 0%)|6 → 6 (0, 0%)|6 → 6||—|none → none|阈值内/可能波动|
|BenchmarkSettingsInstalledIconReopen|6 → 6|566373.5 → 569249 (+2875.5, 0.508%)|2919700.5 → 2919708 (+7.5, 0%)|128 → 128 (0, 0%)|128 → 128|icon-reads/op: 0 → 0 (0, n/a)|—|none → none|阈值内/可能波动|
|BenchmarkSettingsPagePaint/general|6 → 6|79683.5 → 79828.5 (+145, 0.182%)|722.5 → 728 (+5.5, 0.761%)|6 → 6 (0, 0%)|6 → 6||—|none → none|阈值内/可能波动|
|BenchmarkSettingsPagePaint/editor|6 → 6|107794.5 → 110114.5 (+2320, 2.152%)|1119 → 1128.5 (+9.5, 0.849%)|7 → 7 (0, 0%)|7 → 7||—|none → none|阈值内/可能波动|
|BenchmarkSettingsPagePaint/fonts|6 → 6|142070 → 142821 (+751, 0.529%)|10443.5 → 10449 (+5.5, 0.053%)|144 → 144 (0, 0%)|144 → 144||—|none → none|阈值内/可能波动|
|BenchmarkSettingsPagePaint/keymap|6 → 6|195644.5 → 197329.5 (+1685, 0.861%)|24260 → 24260 (0, 0%)|232 → 232 (0, 0%)|232 → 232||—|none → none|阈值内/可能波动|
|BenchmarkSettingsPagePaint/plugins|6 → 6|191248.5 → 185856 (-5392.5, -2.82%)|48021 → 48021 (0, 0%)|68 → 68 (0, 0%)|68 → 68||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeView/Open/inside/2000rows|6 → 6|3767582.5 → 3213683.5 (-553899, -14.702%)|305218 → 304936.5 (-281.5, -0.092%)|862 → 862.5 (+0.5, 0.058%)|863 → 863||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeView/Paint/inside/2000rows|6 → 6|76095 → 77545 (+1450, 1.906%)|20469.5 → 20470 (+0.5, 0.002%)|455 → 455 (0, 0%)|455 → 455||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeView/Scroll/inside/2000rows|6 → 6|123200.5 → 125709.5 (+2509, 2.037%)|31222.5 → 31358.5 (+136, 0.436%)|718 → 721.5 (+3.5, 0.487%)|727 → 732||—|none → none|分配峰值增加；需复核|
|BenchmarkPluginNativeView/Key/inside/2000rows|6 → 6|106640.5 → 108179.5 (+1539, 1.443%)|260668 → 260666.5 (-1.5, -0.001%)|484 → 484 (0, 0%)|485 → 485||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeView/Open/process/2000rows|6 → 6|10827894 → 10312496.5 (-515397.5, -4.76%)|567954 → 567807.5 (-146.5, -0.026%)|1501.5 → 1501 (-0.5, -0.033%)|1505 → 1506||—|none → none|分配峰值增加；需复核|
|BenchmarkPluginNativeView/Paint/process/2000rows|6 → 6|85615 → 85698.5 (+83.5, 0.098%)|22537 → 22537 (0, 0%)|460 → 460 (0, 0%)|460 → 460||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeView/Scroll/process/2000rows|6 → 6|225665 → 225738.5 (+73.5, 0.033%)|59664.5 → 60041.5 (+377, 0.632%)|989.5 → 993 (+3.5, 0.354%)|999 → 998||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeView/Key/process/2000rows|6 → 6|283072.5 → 286245.5 (+3173, 1.121%)|295521 → 295524 (+3, 0.001%)|935 → 935 (0, 0%)|935 → 935||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeControls/Tree/inside|6 → 6|56030 → 57625 (+1595, 2.847%)|71570.5 → 71575.5 (+5, 0.007%)|169 → 169 (0, 0%)|169 → 169||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeControls/Tree/process|6 → 6|95428.5 → 97416 (+1987.5, 2.083%)|74085 → 74105.5 (+20.5, 0.028%)|183 → 183 (0, 0%)|183 → 183||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeControls/Table/inside|6 → 6|65988.5 → 67632.5 (+1644, 2.491%)|93012.5 → 93014.5 (+2, 0.002%)|360 → 360 (0, 0%)|360 → 360||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeControls/Table/process|6 → 6|109904 → 110604 (+700, 0.637%)|94762 → 94795 (+33, 0.035%)|341 → 341 (0, 0%)|341 → 341||—|none → none|阈值内/可能波动|

### agentManager (5)

|场景|样本|ns/op|B/op|allocs/op|最大 allocs/op|专项指标|预算|判定|结论|
|---|---|---|---|---|---|---|---|---|---|
|BenchmarkAIWindowPagePaint/sessions|6 → 6|562903.5 → 569395.5 (+6492, 1.153%)|523096 → 523096 (0, 0%)|6142 → 6142 (0, 0%)|6142 → 6142||—|none → none|阈值内/可能波动|
|BenchmarkAIWindowPagePaint/library|6 → 6|162607.5 → 164669.5 (+2062, 1.268%)|5112 → 5112 (0, 0%)|48 → 48 (0, 0%)|48 → 48||—|none → none|阈值内/可能波动|
|BenchmarkAIWindowPagePaint/usage|6 → 6|334260 → 338764.5 (+4504.5, 1.348%)|21016 → 21016 (0, 0%)|393 → 393 (0, 0%)|393 → 393||—|none → none|阈值内/可能波动|
|BenchmarkAIWindowPagePaint/agents|6 → 6|164560.5 → 165980 (+1419.5, 0.863%)|27336 → 27336 (0, 0%)|121 → 121 (0, 0%)|121 → 121||—|none → none|阈值内/可能波动|
|BenchmarkAIWindowPagePaint/providers|6 → 6|134401.5 → 137431.5 (+3030, 2.254%)|6500 → 6500 (0, 0%)|78 → 78 (0, 0%)|78 → 78||—|none → none|阈值内/可能波动|

### terminal (30)

|场景|样本|ns/op|B/op|allocs/op|最大 allocs/op|专项指标|预算|判定|结论|
|---|---|---|---|---|---|---|---|---|---|
|BenchmarkWritePlainText|6 → 6|142362.5 → 144759.5 (+2397, 1.684%)|743.5 → 753.5 (+10, 1.345%)|5 → 6 (+1, 20%)|7 → 7|cpu-MB/s: 716.35 → 704.65 (-11.7, -1.633%); cpu-ns/op: 142388.5 → 144747.5 (+2359, 1.657%)|—|none → none|阈值内/可能波动|
|BenchmarkWriteColoredText|6 → 6|477092 → 488143.5 (+11051.5, 2.316%)|2319.5 → 2367 (+47.5, 2.048%)|19.5 → 20 (+0.5, 2.564%)|20 → 20|cpu-MB/s: 251.45 → 245.8 (-5.65, -2.247%); cpu-ns/op: 477179.5 → 488188.5 (+11009, 2.307%)|—|none → none|阈值内/可能波动|
|BenchmarkWriteCJKText|6 → 6|696080 → 696158 (+78, 0.011%)|3844.5 → 3867.5 (+23, 0.598%)|29 → 29 (0, 0%)|29 → 31|cpu-MB/s: 282.9 → 283 (+0.1, 0.035%); cpu-ns/op: 696356.5 → 696134 (-222.5, -0.032%)|—|none → none|分配峰值增加；需复核|
|BenchmarkWriteScrollback|6 → 6|887992.5 → 877055.5 (-10937, -1.232%)|2784 → 2768.5 (-15.5, -0.557%)|59 → 58.5 (-0.5, -0.847%)|59 → 59|cpu-MB/s: 145.1 → 146.95 (+1.85, 1.275%); cpu-ns/op: 888189 → 877194 (-10995, -1.238%)|—|none → none|阈值内/可能波动|
|BenchmarkWriteScrollbackWide|6 → 6|3483260 → 3440539 (-42721, -1.226%)|21011 → 20846 (-165, -0.785%)|158 → 157 (-1, -0.633%)|166 → 158|cpu-MB/s: 694.45 → 702.95 (+8.5, 1.224%); cpu-ns/op: 3484934.5 → 3442788.5 (-42146, -1.209%)|—|none → none|阈值内/可能波动|
|BenchmarkWriteFullScreenRedraw|6 → 6|8113.5 → 8112 (-1.5, -0.018%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0|cpu-MB/s: 309.75 → 309.8 (+0.05, 0.016%); cpu-ns/op: 8117 → 8115 (-2, -0.025%)|—|none → none|阈值内/可能波动|
|BenchmarkWriteFullScreenRedrawStamped|6 → 6|8066 → 8176 (+110, 1.364%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0|cpu-MB/s: 311.7 → 307.5 (-4.2, -1.347%); cpu-ns/op: 8066 → 8175 (+109, 1.351%)|—|none → none|阈值内/可能波动|
|BenchmarkRow|6 → 6|442.15 → 441.3 (-0.85, -0.192%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkOSC52ClipboardWrite|6 → 6|85.84 → 86.685 (+0.845, 0.984%)|16 → 16 (0, 0%)|1 → 1 (0, 0%)|1 → 1||—|none → none|阈值内/可能波动|
|BenchmarkLogicalLineNumbersLargeScrollback/live|6 → 6|45.58 → 41.96 (-3.62, -7.942%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkLogicalLineNumbersLargeScrollback/scrolled|6 → 6|43.565 → 44.105 (+0.54, 1.24%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkDecodeImage/png/1024|6 → 6|7371576 → 7477055 (+105479, 1.431%)|8450400 → 8450400.5 (+0.5, 0%)|23 → 23 (0, 0%)|23 → 23|MB/s: 2.93 → 2.885 (-0.045, -1.536%)|—|none → none|阈值内/可能波动|
|BenchmarkDecodeImage/png/2048|6 → 6|29894717.5 → 29576598.5 (-318119, -1.064%)|33622880 → 33622883 (+3, 0%)|23 → 23 (0, 0%)|23 → 23|MB/s: 2.76 → 2.79 (+0.03, 1.087%)|—|none → none|阈值内/可能波动|
|BenchmarkDecodeImage/jpeg/1024|6 → 6|10567182.5 → 10666621 (+99438.5, 0.941%)|5803040 → 5803040 (0, 0%)|12 → 12 (0, 0%)|12 → 12|MB/s: 32.475 → 32.17 (-0.305, -0.939%)|—|none → none|阈值内/可能波动|
|BenchmarkDecodeImage/jpeg/2048|6 → 6|42261625 → 43361171 (+1099546, 2.602%)|23104571 → 23104560 (-11, 0%)|13 → 13 (0, 0%)|13 → 13|MB/s: 32.44 → 31.635 (-0.805, -2.482%)|—|none → none|阈值内/可能波动|
|BenchmarkImagesUnused|6 → 6|1.585 → 1.631 (+0.046, 2.934%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkEncodeKittyKey|6 → 6|42.025 → 42.005 (-0.02, -0.048%)|32 → 32 (0, 0%)|3 → 3 (0, 0%)|3 → 3||—|none → none|阈值内/可能波动|
|BenchmarkLinksAtScrollback|6 → 6|49.955 → 51.315 (+1.36, 2.722%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkLinksScrollback|6 → 6|1451681 → 1439727 (-11954, -0.823%)|4480184.5 → 4480181.5 (-3, 0%)|5000 → 5000 (0, 0%)|5000 → 5000||—|none → none|阈值内/可能波动|
|BenchmarkLinksScrollbackOneMatch|6 → 6|1445112.5 → 1440748.5 (-4364, -0.302%)|4480244.5 → 4480246.5 (+2, 0%)|5001 → 5001 (0, 0%)|5001 → 5001||—|none → none|阈值内/可能波动|
|BenchmarkLinksResultLimit|6 → 6|4392.5 → 4495 (+102.5, 2.334%)|1024 → 1024 (0, 0%)|16 → 16 (0, 0%)|16 → 16||—|none → none|阈值内/可能波动|
|BenchmarkLinksOSC8Scrollback|6 → 6|632.05 → 682.1 (+50.05, 7.919%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkAppendMouse|6 → 6|13.78 → 13.865 (+0.085, 0.617%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkFillHistory|6 → 6|1854086.5 → 1913143 (+59056.5, 3.185%)|2660608 → 2660608 (0, 0%)|20166 → 20166 (0, 0%)|20166 → 20166||—|none → none|阈值内/可能波动|
|BenchmarkResizeHistory|6 → 6|1855838 → 1825384 (-30454, -1.641%)|2645816.5 → 2643870 (-1946.5, -0.074%)|15257.5 → 15233.5 (-24, -0.157%)|15275 → 15272||—|none → none|阈值内/可能波动|
|BenchmarkSearchScrollback|6 → 6|1102484.5 → 1115870 (+13385.5, 1.214%)|276 → 276 (0, 0%)|2 → 2 (0, 0%)|2 → 2||—|none → none|阈值内/可能波动|
|BenchmarkSelectedText|6 → 6|10820.5 → 10481.5 (-339, -3.133%)|4864 → 4864 (0, 0%)|1 → 1 (0, 0%)|1 → 1||—|none → none|阈值内/可能波动|
|BenchmarkWordBounds/default|6 → 6|69.67 → 67.775 (-1.895, -2.72%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkWordBounds/custom|6 → 6|54.285 → 52.32 (-1.965, -3.62%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkWidth|6 → 6|49.455 → 48.65 (-0.805, -1.628%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
