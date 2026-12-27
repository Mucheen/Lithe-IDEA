# 依赖性能对照

Head: `639b12b9eb4dc38474033be8955eb6f87a053130` · Viva `github.com/Lithe-IDEA/viva@v0.7.2-0.20261227015248-a8f0334d6f3b` · 终端模块 Viva `github.com/Lithe-IDEA/viva@v0.7.2-0.20261227015248-a8f0334d6f3b` · Limn `github.com/ekesti/limn@v0.9.0` · Core `https://github.com/Lithe-IDEA/Lithe-core-rust.git@420af5119ffd6c3cd192693e772128746b7cf7ee` (release) · go version go1.27.5 darwin/arm64, rustc 1.100.0 (0ef1bc386 2026-11-09) · Apple M5 (darwin/arm64, GOMAXPROCS=2) / darwin/arm64 / Apple M5

全 PR 对照，非单独 Viva 归因。中位数：前 → 后 (绝对差，相对差)。200ms × 6，默认大文档 10MiB；编码 64MiB、1x × 6。
内存场景强制 GC，不据此判断延迟。无头结果不是上屏时延。计时信号须空闲同机交替复测，未解释前不得合入。

base: [editor.txt](base/editor.txt) [workbench.txt](base/workbench.txt) [special.txt](base/special.txt) [encoding.txt](base/encoding.txt) [modules.txt](base/modules.txt) [agentManager.txt](base/agentManager.txt) [terminal.txt](base/terminal.txt) [checks.jsonl](base/checks.jsonl) [history-1.txt](base/history-1.txt) [history-2.txt](base/history-2.txt) [history-3.txt](base/history-3.txt) [history-4.txt](base/history-4.txt) [history-5.txt](base/history-5.txt) [history-6.txt](base/history-6.txt)
head: [editor.txt](head/editor.txt) [workbench.txt](head/workbench.txt) [special.txt](head/special.txt) [encoding.txt](head/encoding.txt) [modules.txt](head/modules.txt) [agentManager.txt](head/agentManager.txt) [terminal.txt](head/terminal.txt) [checks.jsonl](head/checks.jsonl) [history-1.txt](head/history-1.txt) [history-2.txt](head/history-2.txt) [history-3.txt](head/history-3.txt) [history-4.txt](head/history-4.txt) [history-5.txt](head/history-5.txt) [history-6.txt](head/history-6.txt)

[编辑器 compare](editor-compare.md) · [工作台 compare](workbench-compare.md)

- release: 未提供，未验证累计变化
- fixed: 未提供，未验证累计变化

**确定性失败 0，需复核 38**

- base: BenchmarkEditorViewPacedFrames/open-wrap/10MiB 分配峰值增加；需复核
- base: BenchmarkEditorViewPacedFrames/scroll/10MiB 分配峰值增加；需复核
- base: BenchmarkEditorViewMemory/history-branch-minimap-on/10MiB 已有超预算；分配峰值增加；需复核
- base: BenchmarkWorkbenchOpenProject/tree/1000files 分配峰值增加；需复核
- base: BenchmarkWorkbenchOpenProject/tree/20000files 分配峰值增加；需复核
- base: BenchmarkWorkbenchTreeExpand/folder100/1000rows 分配峰值增加；需复核
- base: BenchmarkWorkbenchTreeSelect/click/1000rows 分配峰值增加；需复核
- base: BenchmarkWorkbenchSearch/warm/1000files 分配峰值增加；需复核
- base: BenchmarkWorkbenchSearch/cold/20000files 分配峰值增加；需复核
- base: BenchmarkWorkbenchOutputAppend/line/0lines 分配峰值增加；需复核
- base: BenchmarkWorkbenchType/plain/100KiB 分配峰值增加；需复核
- base: BenchmarkWorkbenchTypeLayers/window/100KiB B/op, allocs/op 增长；分配峰值增加；需复核
- base: BenchmarkWorkbenchTypeLayers/workbench/100KiB 分配峰值增加；需复核
- base: BenchmarkWorkbenchTypeLayers/workbench/10MiB 分配峰值增加；需复核
- base: BenchmarkWorkbenchTypeLayers/console/100KiB 分配峰值增加；需复核
- base: BenchmarkWorkbenchTypeLayers/console/10MiB 分配峰值增加；需复核
- base: BenchmarkWorkbenchTypeLayers/output/10MiB 分配峰值增加；需复核
- base: BenchmarkProjectTreeFirstExpand500 分配峰值增加；需复核
- base: BenchmarkGitLogAppend100/Projection/1000 分配峰值增加；需复核
- base: BenchmarkGitLogAppend100/Projection/5000 分配峰值增加；需复核
- base: BenchmarkGitLogAppend100/Page/5000 分配峰值增加；需复核
- base: BenchmarkGitLogAppend100/Page/10000 分配峰值增加；需复核
- base: BenchmarkChromeEditorScroll/default 分配峰值增加；需复核
- base: BenchmarkLargeDocumentEncoding/read/gbk/64MiB 分配峰值增加；需复核
- base: BenchmarkLargeDocumentEncoding/read/utf-16le/64MiB 分配峰值增加；需复核
- base: BenchmarkLargeDocumentEncoding/write/utf-16le/64MiB 分配峰值增加；需复核
- base: BenchmarkCoreCommand/GitHistoryPage/100 分配峰值增加；需复核
- base: BenchmarkCoreCommand/MarkdownOutline/500 分配峰值增加；需复核
- base: BenchmarkCoreToggleLineComment/8MiB 分配峰值增加；需复核
- base: BenchmarkOutputEncodingBridge/ascii/32768/text 分配峰值增加；需复核
- base: BenchmarkOutputEncodingBridge/ascii/32768/bytes 分配峰值增加；需复核
- base: BenchmarkOutputEncodingBridge/utf8/4096/text 分配峰值增加；需复核
- base: BenchmarkOutputEncodingBridge/utf8/32768/text 分配峰值增加；需复核
- base: BenchmarkOutputEncodingBridge/utf8/32768/bytes 分配峰值增加；需复核
- base: BenchmarkOutputEncodingBridge/mixed-1pct-gbk/32768/bytes 分配峰值增加；需复核
- base: BenchmarkTokenizeJava 分配峰值增加；需复核
- base: BenchmarkPluginNativeView/Open/process/2000rows 分配峰值增加；需复核
- base: BenchmarkWriteScrollback 分配峰值增加；需复核

## base → head

`0ce32d810cfb4fc6c4966539fc8aa50c4c64b20e` · Viva `github.com/Lithe-IDEA/viva@v0.7.2-0.20261226091543-5c199150ab9d` · 终端模块 Viva `github.com/Lithe-IDEA/viva@v0.7.2-0.20261226091543-5c199150ab9d` · Limn `github.com/ekesti/limn@v0.9.0` · Core `https://github.com/Lithe-IDEA/Lithe-core-rust.git@420af5119ffd6c3cd192693e772128746b7cf7ee` (release) · go version go1.27.5 darwin/arm64, rustc 1.100.0 (0ef1bc386 2026-11-09) · Apple M5 (darwin/arm64, GOMAXPROCS=2) / darwin/arm64 / Apple M5

查看历史 TestVcsFileHistoryLoadsPaginatesAndClears，独立测试进程峰值 RSS (B), 6 → 6：131842048 → 130809856 (-1032192, -0.783%)

确定性测试均通过：TestWheelFollowsFrameTime, TestWheelStopsAtBounds, TestWheelMotionDoesNotAllocate, TestLogViewportPrefetchesAheadOfFastScroll, TestChromeTooltipSteadyPaint, TestFindDoesNotAllocateDuringPaint

### editor (189)

|场景|样本|ns/op|B/op|allocs/op|最大 allocs/op|专项指标|预算|判定|结论|
|---|---|---|---|---|---|---|---|---|---|
|BenchmarkEditorRopeBuild/go/100KiB|6 → 6|9268.5 → 9237.5 (-31, -0.334%)|114234 → 114234 (0, 0%)|69 → 69 (0, 0%)|69 → 69|MB/s: 11051 → 11087.775 (+36.775, 0.333%)|ns≤253600 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorRopeBuild/go/10MiB|6 → 6|625521.5 → 618058.5 (-7463, -1.193%)|11315248 → 11315248 (0, 0%)|5897 → 5897 (0, 0%)|5897 → 5897|MB/s: 16763.375 → 16965.965 (+202.59, 1.209%)|ns≤15828640 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorRopeTypePair/go/100KiB|6 → 6|193.4 → 200.2 (+6.8, 3.516%)|2528 → 2528 (0, 0%)|6 → 6 (0, 0%)|6 → 6||ns≤2000 (CPU 不符，未判); B≤8192; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorRopeTypePair/go/10MiB|6 → 6|259 → 257.9 (-1.1, -0.425%)|2976 → 2976 (0, 0%)|10 → 10 (0, 0%)|10 → 10||ns≤2000 (CPU 不符，未判); B≤8192; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorRopeLineStart/go/100KiB|6 → 6|249.5 → 249.95 (+0.45, 0.18%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤500 (CPU 不符，未判); allocs≤0; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorRopeLineStart/go/10MiB|6 → 6|336.1 → 330.5 (-5.6, -1.666%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤500 (CPU 不符，未判); allocs≤0; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorRopeLineOf/go/100KiB|6 → 6|24.72 → 24.965 (+0.245, 0.991%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤500 (CPU 不符，未判); allocs≤0; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorRopeLineOf/go/10MiB|6 → 6|42.5 → 42.175 (-0.325, -0.765%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤500 (CPU 不符，未判); allocs≤0; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorRopeViewportLines/go/100KiB|6 → 6|24303 → 24416 (+113, 0.465%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤50000 (CPU 不符，未判); allocs≤0; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorRopeViewportLines/go/10MiB|6 → 6|36891.5 → 37035 (+143.5, 0.389%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤50000 (CPU 不符，未判); allocs≤0; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorRopeBytes/go/100KiB|6 → 6|3868 → 4285 (+417, 10.781%)|106496 → 106496 (0, 0%)|1 → 1 (0, 0%)|1 → 1|MB/s: 26492.555 → 23907.775 (-2584.78, -9.757%)|ns≤61200 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorRopeBytes/go/10MiB|6 → 6|323216.5 → 323996 (+779.5, 0.241%)|10493952 → 10493952 (0, 0%)|1 → 1 (0, 0%)|1 → 1|MB/s: 32441.995 → 32363.905 (-78.09, -0.241%)|ns≤5252880 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxCandidates/go/100KiB|6 → 6|71323 → 70070 (-1253, -1.757%)|17975.5 → 17973.5 (-2, -0.011%)|54 → 54 (0, 0%)|54 → 54||ns≤10000000 (CPU 不符，未判); B≤3145728|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxCandidates/go/1MiB|6 → 6|71811.5 → 70047 (-1764.5, -2.457%)|18438 → 18437 (-1, -0.005%)|58 → 58 (0, 0%)|58 → 58||ns≤10000000 (CPU 不符，未判); B≤3145728|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxCandidates/java/100KiB|6 → 6|66990 → 66613.5 (-376.5, -0.562%)|17129.5 → 17130.5 (+1, 0.006%)|58 → 58 (0, 0%)|58 → 58||ns≤10000000 (CPU 不符，未判); B≤3145728|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxCandidates/java/1MiB|6 → 6|67316 → 67513.5 (+197.5, 0.293%)|17592 → 17593.5 (+1.5, 0.009%)|62 → 62 (0, 0%)|62 → 62||ns≤10000000 (CPU 不符，未判); B≤3145728|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxCandidates/markdown/100KiB|6 → 6|66777.5 → 65289.5 (-1488, -2.228%)|11013 → 11013.5 (+0.5, 0.005%)|170 → 170 (0, 0%)|170 → 170||ns≤10000000 (CPU 不符，未判); B≤3145728|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxCandidates/markdown/1MiB|6 → 6|66177 → 65737 (-440, -0.665%)|11443 → 11443.5 (+0.5, 0.004%)|174 → 174 (0, 0%)|174 → 174||ns≤10000000 (CPU 不符，未判); B≤3145728|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportCold/go/100KiB|6 → 6|69198 → 68242 (-956, -1.382%)|92273.5 → 92275.5 (+2, 0.002%)|81 → 81 (0, 0%)|81 → 81||ns≤8300000 (CPU 不符，未判); scale≤2|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportCold/go/10MiB|6 → 6|74408 → 73831.5 (-576.5, -0.775%)|111590 → 111592 (+2, 0.002%)|84 → 84 (0, 0%)|84 → 84||ns≤8300000 (CPU 不符，未判); scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportCold/java/100KiB|6 → 6|78048.5 → 78271 (+222.5, 0.285%)|111849 → 111849 (0, 0%)|83 → 83 (0, 0%)|83 → 83||ns≤8300000 (CPU 不符，未判); scale≤2|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportCold/java/10MiB|6 → 6|73005 → 72769 (-236, -0.323%)|95580 → 95580.5 (+0.5, 0.001%)|81 → 81 (0, 0%)|81 → 81||ns≤8300000 (CPU 不符，未判); scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportCold/markdown/100KiB|6 → 6|69498 → 68540.5 (-957.5, -1.378%)|110925.5 → 110924.5 (-1, -0.001%)|224 → 224 (0, 0%)|224 → 224||ns≤8300000 (CPU 不符，未判); scale≤2|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportCold/markdown/10MiB|6 → 6|61551 → 60765 (-786, -1.277%)|101892 → 101890 (-2, -0.002%)|166 → 166 (0, 0%)|166 → 166||ns≤8300000 (CPU 不符，未判); scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportWarm/go/100KiB|6 → 6|876.3 → 872.5 (-3.8, -0.434%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤100000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportWarm/go/10MiB|6 → 6|936.9 → 942.45 (+5.55, 0.592%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤100000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportWarm/java/100KiB|6 → 6|911.25 → 903.2 (-8.05, -0.883%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤100000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportWarm/java/10MiB|6 → 6|863.2 → 846.4 (-16.8, -1.946%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤100000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportWarm/markdown/100KiB|6 → 6|802.45 → 799.6 (-2.85, -0.355%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤100000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxViewportWarm/markdown/10MiB|6 → 6|802.05 → 798.85 (-3.2, -0.399%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤100000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeInLine/go/100KiB|6 → 6|2166.5 → 2168 (+1.5, 0.069%)|2528 → 2528 (0, 0%)|6 → 6 (0, 0%)|6 → 6||ns≤500000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeInLine/go/10MiB|6 → 6|2290.5 → 2246.5 (-44, -1.921%)|2960 → 2960 (0, 0%)|10 → 10 (0, 0%)|10 → 10||ns≤500000 (CPU 不符，未判); scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeInLine/java/100KiB|6 → 6|2037.5 → 1988 (-49.5, -2.429%)|2528 → 2528 (0, 0%)|6 → 6 (0, 0%)|6 → 6||ns≤500000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeInLine/java/10MiB|6 → 6|2124.5 → 2087 (-37.5, -1.765%)|2960 → 2960 (0, 0%)|10 → 10 (0, 0%)|10 → 10||ns≤500000 (CPU 不符，未判); scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeInLine/markdown/100KiB|6 → 6|2054 → 2001.5 (-52.5, -2.556%)|2528 → 2528 (0, 0%)|6 → 6 (0, 0%)|6 → 6||ns≤500000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeInLine/markdown/10MiB|6 → 6|2102 → 2086.5 (-15.5, -0.737%)|2960 → 2960 (0, 0%)|10 → 10 (0, 0%)|10 → 10||ns≤500000 (CPU 不符，未判); scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeCatchUp/go/100KiB|6 → 6|31965.5 → 31920.5 (-45, -0.141%)|3089 → 3089 (0, 0%)|19 → 19 (0, 0%)|19 → 19||ns≤2000000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeCatchUp/go/10MiB|6 → 6|37221.5 → 36826 (-395.5, -1.063%)|3558 → 3558 (0, 0%)|23 → 23 (0, 0%)|23 → 23||ns≤2000000 (CPU 不符，未判); scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeCatchUp/java/100KiB|6 → 6|37011 → 36656.5 (-354.5, -0.958%)|3105 → 3105 (0, 0%)|19 → 19 (0, 0%)|19 → 19||ns≤2000000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeCatchUp/java/10MiB|6 → 6|29336.5 → 29237.5 (-99, -0.337%)|3550 → 3551 (+1, 0.028%)|23 → 23 (0, 0%)|23 → 23||ns≤2000000 (CPU 不符，未判); scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeCatchUp/markdown/100KiB|6 → 6|33564.5 → 33371 (-193.5, -0.577%)|4848 → 4848 (0, 0%)|114 → 114 (0, 0%)|114 → 114||ns≤2000000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxTypeCatchUp/markdown/10MiB|6 → 6|28889 → 28943 (+54, 0.187%)|4648 → 4648 (0, 0%)|83 → 83 (0, 0%)|83 → 83||ns≤2000000 (CPU 不符，未判); scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorSyntaxFullPass/go/100KiB|6 → 6|1009031.5 → 1024404 (+15372.5, 1.523%)|122728 → 122728 (0, 0%)|599 → 599 (0, 0%)|599 → 599|MB/s: 101.51 → 99.985 (-1.525, -1.502%)|ns≤5120000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxFullPass/java/100KiB|6 → 6|970452.5 → 989247.5 (+18795, 1.937%)|104712 → 104712 (0, 0%)|573 → 573 (0, 0%)|573 → 573|MB/s: 105.54 → 103.53 (-2.01, -1.904%)|ns≤5120000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxFullPass/markdown/100KiB|6 → 6|536469 → 533918 (-2551, -0.476%)|98843 → 98842.5 (-0.5, -0.001%)|1213 → 1213 (0, 0%)|1213 → 1213|MB/s: 191.075 → 191.985 (+0.91, 0.476%)|ns≤5120000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxFirstUse/go|6 → 6|37989 → 37684 (-305, -0.803%)|80195 → 80195 (0, 0%)|92 → 92 (0, 0%)|92 → 92||ns≤20000000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxFirstUse/java|6 → 6|40034.5 → 40733 (+698.5, 1.745%)|86355 → 86355.5 (+0.5, 0.001%)|93 → 93 (0, 0%)|93 → 93||ns≤20000000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxFirstUse/markdown|6 → 6|36747.5 → 37035 (+287.5, 0.782%)|76683.5 → 76683 (-0.5, -0.001%)|100 → 100 (0, 0%)|100 → 100||ns≤20000000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxSemanticBuild/go/100KiB|6 → 6|33961.5 → 33812.5 (-149, -0.439%)|36272 → 36272 (0, 0%)|157 → 157 (0, 0%)|157 → 157||ns≤253600 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxSemanticBuild/go/10MiB|6 → 6|4757883 → 4740867.5 (-17015.5, -0.358%)|3543920 → 3543920 (0, 0%)|13853 → 13853 (0, 0%)|13853 → 13853||ns≤15828640 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorSyntaxSemanticBuild/longline/100KiB|6 → 6|72144 → 71519 (-625, -0.866%)|622976 → 622976 (0, 0%)|16 → 16 (0, 0%)|16 → 16||ns≤253600 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewFrameJitter/idle|6 → 6|9909 → 9918 (+9, 0.091%)|16 → 16 (0, 0%)|0 → 0 (0, n/a)|0 → 0|gc-pause-max-ns: 0 → 0 (0, n/a); max-cpu-ns: 28125 → 50041.5 (+21916.5, 77.925%); mutex-wait-ns: 0 → 0 (0, n/a); over-25ms: 0 → 0 (0, n/a); over-5ms: 0 → 0 (0, n/a); sched-wait-over-1ms: 0 → 0 (0, n/a); sched-wait-over-5ms: 0 → 0 (0, n/a); seconds: 0.233 → 0.232 (0, -0.15%); worst-cpu-ns: 28125 → 38541 (+10416, 37.035%); worst-ns: 31291.5 → 53812 (+22520.5, 71.97%)|—|none → none|阈值内/可能波动|
|BenchmarkEditorViewFrameJitter/busy|6 → 6|10062 → 10081 (+19, 0.189%)|16 → 16 (0, 0%)|0 → 0 (0, n/a)|0 → 0|gc-pause-max-ns: 0 → 0 (0, n/a); max-cpu-ns: 29416.5 → 31188 (+1771.5, 6.022%); mutex-wait-ns: 0 → 0 (0, n/a); over-25ms: 0 → 0 (0, n/a); over-5ms: 0 → 0 (0, n/a); sched-wait-over-1ms: 0 → 0 (0, n/a); sched-wait-over-5ms: 0 → 0 (0, n/a); seconds: 0.232 → 0.233 (+0.001, 0.215%); worst-cpu-ns: 28250 → 25792 (-2458, -8.701%); worst-ns: 36166.5 → 33645.5 (-2521, -6.971%)|—|none → none|阈值内/可能波动|
|BenchmarkEditorViewMinimapEdit/type/100KiB|6 → 6|256494.5 → 257175.5 (+681, 0.266%)|3259 → 3260 (+1, 0.031%)|6 → 6 (0, 0%)|6 → 6|minimap-px/op: 320000 → 320000 (0, 0%); minimap-rows/op: 373.5 → 373.5 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewMinimapEdit/type/10MiB|6 → 6|255643.5 → 255737 (+93.5, 0.037%)|3936 → 3932 (-4, -0.102%)|10 → 10 (0, 0%)|10 → 10|minimap-px/op: 320000 → 320000 (0, 0%); minimap-rows/op: 377.5 → 377.5 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewMinimapEdit/enter/100KiB|6 → 6|259889.5 → 257906 (-1983.5, -0.763%)|3267 → 3262 (-5, -0.153%)|6 → 6 (0, 0%)|6 → 6|minimap-px/op: 320000 → 320000 (0, 0%); minimap-rows/op: 372.5 → 372.5 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewMinimapEdit/enter/10MiB|6 → 6|258478 → 259232.5 (+754.5, 0.292%)|3940.5 → 3940 (-0.5, -0.013%)|10 → 10 (0, 0%)|10 → 10|minimap-px/op: 320000 → 320000 (0, 0%); minimap-rows/op: 377.5 → 377.5 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewMinimapEdit/caret/100KiB|6 → 6|12548 → 12451 (-97, -0.773%)|32 → 32 (0, 0%)|0 → 0 (0, n/a)|0 → 0|minimap-px/op: 0 → 0 (0, n/a); minimap-rows/op: 0 → 0 (0, n/a)|ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewMinimapEdit/caret/10MiB|6 → 6|11459.5 → 11410.5 (-49, -0.428%)|32 → 32 (0, 0%)|0 → 0 (0, n/a)|0 → 0|minimap-px/op: 0 → 0 (0, n/a); minimap-rows/op: 0 → 0 (0, n/a)|ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewPacedFrames/open-wrap/100KiB|6 → 6|243643958 → 243089312 (-554646, -0.228%)|1165448 → 1168064 (+2616, 0.224%)|3011 → 3028 (+17, 0.565%)|3035 → 3035|dropped: 0 → 0 (0, n/a); frames: 30 → 30 (0, 0%); late-max-ns: 2284425 → 2272404.5 (-12020.5, -0.526%); paint-max-ns: 1066625 → 1158062.5 (+91437.5, 8.573%); wake-max-ns: 1976462.5 → 1963756 (-12706.5, -0.643%)|—|none → none|阈值内/可能波动|
|BenchmarkEditorViewPacedFrames/open-wrap/10MiB|6 → 6|243508980.5 → 243013104.5 (-495876, -0.204%)|3462568 → 3461808 (-760, -0.022%)|3709 → 3708.5 (-0.5, -0.013%)|3715 → 3716|dropped: 0 → 0 (0, n/a); frames: 30 → 30 (0, 0%); late-max-ns: 2191673.5 → 2256758.5 (+65085, 2.97%); paint-max-ns: 398478.5 → 401437.5 (+2959, 0.743%); wake-max-ns: 2020273 → 2021754 (+1481, 0.073%)|—|none → none|分配峰值增加；需复核|
|BenchmarkEditorViewPacedFrames/scroll/100KiB|6 → 6|993798396 → 992911667 (-886729, -0.089%)|3531520 → 3535080 (+3560, 0.101%)|10018 → 10016 (-2, -0.02%)|10054 → 10021|dropped: 0 → 0 (0, n/a); frames: 120 → 120 (0, 0%); late-max-ns: 2387121 → 2392025 (+4904, 0.205%); paint-max-ns: 707146 → 729375 (+22229, 3.143%); wake-max-ns: 2026291 → 2043744.5 (+17453.5, 0.861%)|—|none → none|阈值内/可能波动|
|BenchmarkEditorViewPacedFrames/scroll/10MiB|6 → 6|993261208.5 → 992751896 (-509312.5, -0.051%)|2587016 → 2585384 (-1632, -0.063%)|1216.5 → 1217.5 (+1, 0.082%)|1219 → 1226|dropped: 0 → 0 (0, n/a); frames: 120 → 120 (0, 0%); late-max-ns: 2446945 → 2433382 (-13563, -0.554%); paint-max-ns: 568437.5 → 552729 (-15708.5, -2.763%); wake-max-ns: 2033708 → 2029437.5 (-4270.5, -0.21%)|—|none → none|分配峰值增加；需复核|
|BenchmarkEditorViewPaint/plain/100KiB|6 → 6|9492.5 → 9331.5 (-161, -1.696%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/plain/10MiB|6 → 6|8193.5 → 8148.5 (-45, -0.549%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/large-fold/100KiB|6 → 6|16138.5 → 16093.5 (-45, -0.279%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/large-fold/10MiB|6 → 6|17101.5 → 17150 (+48.5, 0.284%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/go/100KiB|6 → 6|12434 → 12359 (-75, -0.603%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/go/10MiB|6 → 6|10000.5 → 9929 (-71.5, -0.715%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/indent-guides/100KiB|6 → 6|15292 → 15232.5 (-59.5, -0.389%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/indent-guides/10MiB|6 → 6|13536 → 13395.5 (-140.5, -1.038%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/java/100KiB|6 → 6|13531.5 → 13368 (-163.5, -1.208%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/java/10MiB|6 → 6|10028 → 10011 (-17, -0.17%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/wrap/100KiB|6 → 6|12311.5 → 12329 (+17.5, 0.142%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/wrap/10MiB|6 → 6|10192 → 10135.5 (-56.5, -0.554%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/minimap/100KiB|6 → 6|12559 → 12485 (-74, -0.589%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/minimap/10MiB|6 → 6|10154.5 → 10098 (-56.5, -0.556%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/longline/100KiB|6 → 6|3550.5 → 3520.5 (-30, -0.845%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/longline/10MiB|6 → 6|3527 → 3531 (+4, 0.113%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/longline-wrap/100KiB|6 → 6|25085.5 → 24904 (-181.5, -0.724%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/longline-wrap/10MiB|6 → 6|28509.5 → 28339 (-170.5, -0.598%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/cjk/100KiB|6 → 6|15726.5 → 15734 (+7.5, 0.048%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/cjk/10MiB|6 → 6|13191 → 13178 (-13, -0.099%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/mixed/100KiB|6 → 6|16615.5 → 16558 (-57.5, -0.346%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/mixed/10MiB|6 → 6|17628.5 → 17643 (+14.5, 0.082%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/selection/100KiB|6 → 6|12614 → 12540.5 (-73.5, -0.583%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/selection/10MiB|6 → 6|10155.5 → 10129.5 (-26, -0.256%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/markers/100KiB|6 → 6|17134 → 17115.5 (-18.5, -0.108%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/markers/10MiB|6 → 6|14084 → 14146.5 (+62.5, 0.444%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/colors/100KiB|6 → 6|13164 → 13163 (-1, -0.008%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/colors/10MiB|6 → 6|10486 → 10525.5 (+39.5, 0.377%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/gutter/100KiB|6 → 6|14131.5 → 14152 (+20.5, 0.145%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaint/gutter/10MiB|6 → 6|11572.5 → 11583.5 (+11, 0.095%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/go/100KiB|6 → 6|31584 → 31579.5 (-4.5, -0.014%)|2847.5 → 2846 (-1.5, -0.053%)|6 → 6 (0, 0%)|6 → 6||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/go/10MiB|6 → 6|25606 → 25488 (-118, -0.461%)|3276.5 → 3275.5 (-1, -0.031%)|10 → 10 (0, 0%)|10 → 10||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/longline/100KiB|6 → 6|5627 → 5663 (+36, 0.64%)|1886 → 1885 (-1, -0.053%)|6 → 6 (0, 0%)|6 → 6||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/longline/10MiB|6 → 6|6208 → 6229.5 (+21.5, 0.346%)|2337 → 2338 (+1, 0.043%)|10 → 10 (0, 0%)|10 → 10||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/longline-wrap/100KiB|6 → 6|34407 → 34465 (+58, 0.169%)|2309 → 2308.5 (-0.5, -0.022%)|8 → 8 (0, 0%)|8 → 8||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/longline-wrap/10MiB|6 → 6|40712 → 40722 (+10, 0.025%)|2919 → 2925 (+6, 0.206%)|13 → 13 (0, 0%)|13 → 13||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/minimap/100KiB|6 → 6|254168 → 255474.5 (+1306.5, 0.514%)|3207.5 → 3212 (+4.5, 0.14%)|6 → 6 (0, 0%)|6 → 6||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/minimap/10MiB|6 → 6|250677 → 250929.5 (+252.5, 0.101%)|3871 → 3867.5 (-3.5, -0.09%)|10 → 10 (0, 0%)|10 → 10||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/longline-wrap-minimap/100KiB|6 → 6|355035.5 → 354931.5 (-104, -0.029%)|3805 → 3805.5 (+0.5, 0.013%)|20 → 20 (0, 0%)|20 → 20||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/longline-wrap-minimap/10MiB|6 → 6|368441 → 366438 (-2003, -0.544%)|4723 → 4723 (0, 0%)|31 → 31 (0, 0%)|31 → 31||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/colors/100KiB|6 → 6|33152 → 33194.5 (+42.5, 0.128%)|2849 → 2850 (+1, 0.035%)|6 → 6 (0, 0%)|6 → 6||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/colors/10MiB|6 → 6|27920 → 27851 (-69, -0.247%)|3278 → 3278.5 (+0.5, 0.015%)|10 → 10 (0, 0%)|10 → 10||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/wrap/100KiB|6 → 6|24352.5 → 24392.5 (+40, 0.164%)|2841.5 → 2841 (-0.5, -0.018%)|7 → 7 (0, 0%)|7 → 7||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewType/wrap/10MiB|6 → 6|25218.5 → 25177 (-41.5, -0.165%)|3271.5 → 3272 (+0.5, 0.015%)|10 → 10 (0, 0%)|10 → 10||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewEnter/go/100KiB|6 → 6|26217 → 26189 (-28, -0.107%)|2832.5 → 2827.5 (-5, -0.177%)|6 → 6 (0, 0%)|6 → 6||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewEnter/go/10MiB|6 → 6|23427 → 23408 (-19, -0.081%)|3266 → 3266 (0, 0%)|10 → 10 (0, 0%)|10 → 10||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewUndoRedo/go/100KiB|6 → 6|31914 → 31542 (-372, -1.166%)|10 → 10 (0, 0%)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewUndoRedo/go/10MiB|6 → 6|25063 → 24977 (-86, -0.343%)|8 → 8 (0, 0%)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewCaretMove/go/100KiB|6 → 6|13318 → 13202 (-116, -0.871%)|32 → 32 (0, 0%)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewCaretMove/go/10MiB|6 → 6|11778.5 → 11664.5 (-114, -0.968%)|32 → 32 (0, 0%)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPageMove/go/100KiB|6 → 6|13544 → 13326.5 (-217.5, -1.606%)|32 → 32 (0, 0%)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPageMove/go/10MiB|6 → 6|12989 → 12917.5 (-71.5, -0.55%)|32 → 32 (0, 0%)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewScroll/go/100KiB|6 → 6|12721 → 12766.5 (+45.5, 0.358%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewScroll/go/10MiB|6 → 6|10376.5 → 10344 (-32.5, -0.313%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewScroll/large-fold/100KiB|6 → 6|16466.5 → 16399 (-67.5, -0.41%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewScroll/large-fold/10MiB|6 → 6|17731 → 17615 (-116, -0.654%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤0; allocs≤0; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkEditorViewPaste/go/100KiB|6 → 6|833227 → 828677 (-4550, -0.546%)|1144826 → 1144822.5 (-3.5, 0%)|666 → 666 (0, 0%)|666 → 666||ns≤16000000 (CPU 不符，未判); scale≤2|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPaste/go/10MiB|6 → 6|859864 → 853884.5 (-5979.5, -0.695%)|1150953.5 → 1150951.5 (-2, 0%)|727 → 727 (0, 0%)|727 → 727||ns≤16000000 (CPU 不符，未判); scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewOpen/go/100KiB|6 → 6|74874.5 → 74610 (-264.5, -0.353%)|123599.5 → 123599 (-0.5, 0%)|515 → 515 (0, 0%)|515 → 515||ns≤2000000 (CPU 不符，未判); scale≤4|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewOpen/go/10MiB|6 → 6|75173.5 → 74997.5 (-176, -0.234%)|123471 → 123469.5 (-1.5, -0.001%)|514 → 514 (0, 0%)|514 → 514||ns≤2000000 (CPU 不符，未判); scale≤4|within → within|阈值内/可能波动|
|BenchmarkEditorViewOpen/java/100KiB|6 → 6|78179 → 76152 (-2027, -2.593%)|123588 → 123587 (-1, -0.001%)|515 → 515 (0, 0%)|515 → 515||ns≤2000000 (CPU 不符，未判); scale≤4|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewOpen/java/10MiB|6 → 6|76939.5 → 76890 (-49.5, -0.064%)|123462 → 123459 (-3, -0.002%)|514 → 514 (0, 0%)|514 → 514||ns≤2000000 (CPU 不符，未判); scale≤4|within → within|阈值内/可能波动|
|BenchmarkEditorViewOpen/json/100KiB|6 → 6|62610.5 → 62766.5 (+156, 0.249%)|122484 → 122484 (0, 0%)|515 → 515 (0, 0%)|515 → 515||ns≤2000000 (CPU 不符，未判); scale≤4|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewOpen/json/10MiB|6 → 6|63242.5 → 62938.5 (-304, -0.481%)|122356 → 122356 (0, 0%)|514 → 514 (0, 0%)|514 → 514||ns≤2000000 (CPU 不符，未判); scale≤4|within → within|阈值内/可能波动|
|BenchmarkEditorViewOpen/markdown/100KiB|6 → 6|80045 → 80186 (+141, 0.176%)|128147 → 128146.5 (-0.5, 0%)|521 → 521 (0, 0%)|521 → 521||ns≤2000000 (CPU 不符，未判); scale≤4|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewOpen/markdown/10MiB|6 → 6|80951.5 → 80566.5 (-385, -0.476%)|128016 → 128016 (0, 0%)|520 → 520 (0, 0%)|520 → 520||ns≤2000000 (CPU 不符，未判); scale≤4|within → within|阈值内/可能波动|
|BenchmarkEditorViewOpen/log/100KiB|6 → 6|91830.5 → 91864.5 (+34, 0.037%)|123125 → 123123.5 (-1.5, -0.001%)|512 → 512 (0, 0%)|512 → 512||ns≤2000000 (CPU 不符，未判); scale≤4|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewOpen/log/10MiB|6 → 6|92979.5 → 92222.5 (-757, -0.814%)|123122 → 123123 (+1, 0.001%)|512 → 512 (0, 0%)|512 → 512||ns≤2000000 (CPU 不符，未判); scale≤4|within → within|阈值内/可能波动|
|BenchmarkEditorViewOpen/mixed/100KiB|6 → 6|82703.5 → 82569.5 (-134, -0.162%)|125374 → 125375 (+1, 0.001%)|517 → 517 (0, 0%)|517 → 517||ns≤2000000 (CPU 不符，未判); scale≤4|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewOpen/mixed/10MiB|6 → 6|83618.5 → 83591 (-27.5, -0.033%)|125377 → 125377 (0, 0%)|517 → 517 (0, 0%)|517 → 517||ns≤2000000 (CPU 不符，未判); scale≤4|within → within|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/go/100KiB|6 → 6|105689 → 104306.5 (-1382.5, -1.308%)|114233 → 114233 (0, 0%)|69 → 69 (0, 0%)|69 → 69|MB/s: 969.31 → 981.97 (+12.66, 1.306%)|ns≤1512000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/go/10MiB|6 → 6|4709230.5 → 4712624 (+3393.5, 0.072%)|11503972 → 11503972 (0, 0%)|5907 → 5907 (0, 0%)|5907 → 5907|MB/s: 2226.64 → 2225.045 (-1.595, -0.072%)|ns≤53428800 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/java/100KiB|6 → 6|98710.5 → 96769.5 (-1941, -1.966%)|114233 → 114233 (0, 0%)|69 → 69 (0, 0%)|69 → 69|MB/s: 1037.585 → 1058.395 (+20.81, 2.006%)|ns≤1512000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/java/10MiB|6 → 6|4369122.5 → 4358699.5 (-10423, -0.239%)|11495444 → 11495446 (+2, 0%)|5904 → 5904 (0, 0%)|5904 → 5904|MB/s: 2400 → 2405.72 (+5.72, 0.238%)|ns≤53428800 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/json/100KiB|6 → 6|115678 → 115373 (-305, -0.264%)|114233 → 114233 (0, 0%)|69 → 69 (0, 0%)|69 → 69|MB/s: 885.57 → 887.905 (+2.335, 0.264%)|ns≤1512000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/json/10MiB|6 → 6|15213694.5 → 11950278.5 (-3263416, -21.451%)|11307899 → 11307898 (-1, 0%)|5836 → 5836 (0, 0%)|5836 → 5836|MB/s: 689.24 → 877.455 (+188.215, 27.308%)|ns≤53428800 (CPU 不符，未判)|unjudged → unjudged|耗时改善|
|BenchmarkEditorViewPrepareReload/markdown/100KiB|6 → 6|71281.5 → 71732.5 (+451, 0.633%)|114361 → 114361 (0, 0%)|70 → 70 (0, 0%)|70 → 70|MB/s: 1437.99 → 1428.955 (-9.035, -0.628%)|ns≤1512000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/markdown/10MiB|6 → 6|3137920 → 3115256.5 (-22663.5, -0.722%)|11434452 → 11434452 (0, 0%)|5993 → 5993 (0, 0%)|5993 → 5993|MB/s: 3341.65 → 3365.95 (+24.3, 0.727%)|ns≤53428800 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/log/100KiB|6 → 6|36490.5 → 35950 (-540.5, -1.481%)|114361 → 114361 (0, 0%)|70 → 70 (0, 0%)|70 → 70|MB/s: 2807.825 → 2850.05 (+42.225, 1.504%)|ns≤1512000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/log/10MiB|6 → 6|2044995 → 2028154.5 (-16840.5, -0.823%)|11380100 → 11380100 (0, 0%)|6007 → 6007 (0, 0%)|6007 → 6007|MB/s: 5127.57 → 5170.15 (+42.58, 0.83%)|ns≤53428800 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/mixed/100KiB|6 → 6|59718 → 59420.5 (-297.5, -0.498%)|114361 → 114361 (0, 0%)|70 → 70 (0, 0%)|70 → 70|MB/s: 1715.56 → 1724.13 (+8.57, 0.5%)|ns≤1512000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewPrepareReload/mixed/10MiB|6 → 6|3137482 → 3123279.5 (-14202.5, -0.453%)|11402403 → 11402404 (+1, 0%)|6005 → 6005 (0, 0%)|6005 → 6005|MB/s: 3342.12 → 3357.32 (+15.2, 0.455%)|ns≤53428800 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewRewrap/go/100KiB|6 → 6|53321.5 → 53012 (-309.5, -0.58%)|255.5 → 256 (+0.5, 0.196%)|15 → 15 (0, 0%)|15 → 15||ns≤1153600 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewRewrap/go/10MiB|6 → 6|15548 → 15454 (-94, -0.605%)|151 → 151 (0, 0%)|9 → 9 (0, 0%)|9 → 9||ns≤16728640 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkEditorViewMemory/go/100KiB|6 → 6|1526082.5 → 1526799.5 (+717, 0.047%)|243664 → 243664 (0, 0%)|623 → 623 (0, 0%)|623 → 623|retained-B: 77872 → 77872 (0, 0%); retained/text-byte: 0.76 → 0.76 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/go/10MiB|6 → 6|6416689.5 → 6418898.5 (+2209, 0.034%)|11633280 → 11633277.5 (-2.5, 0%)|6460 → 6460 (0, 0%)|6460 → 6460|retained-B: 923136 → 923136 (0, 0%); retained/text-byte: 0.088 → 0.088 (0, 0%)|retained-B≤17825792|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/json/100KiB|6 → 6|1499295.5 → 1503166.5 (+3871, 0.258%)|242576 → 242576 (0, 0%)|623 → 623 (0, 0%)|623 → 623|retained-B: 77792 → 77792 (0, 0%); retained/text-byte: 0.759 → 0.759 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/json/10MiB|6 → 6|16399837 → 13505311 (-2894526, -17.65%)|11436112 → 11436112 (0, 0%)|6389 → 6389 (0, 0%)|6389 → 6389|retained-B: 727088 → 727088 (0, 0%); retained/text-byte: 0.069 → 0.069 (0, 0%)|retained-B≤17825792|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/markdown/100KiB|6 → 6|1474463.5 → 1491710 (+17246.5, 1.17%)|248336 → 248336 (0, 0%)|630 → 630 (0, 0%)|630 → 630|retained-B: 80256 → 80256 (0, 0%); retained/text-byte: 0.783 → 0.783 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/markdown/10MiB|6 → 6|4828393.5 → 4844605.5 (+16212, 0.336%)|11568303 → 11568310 (+7, 0%)|6552 → 6552 (0, 0%)|6552 → 6552|retained-B: 855872 → 855872 (0, 0%); retained/text-byte: 0.082 → 0.082 (0, 0%)|retained-B≤17825792|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/mixed/100KiB|6 → 6|1472445.5 → 1495848.5 (+23403, 1.589%)|245552 → 245552 (0, 0%)|626 → 626 (0, 0%)|626 → 626|retained-B: 78624 → 78624 (0, 0%); retained/text-byte: 0.767 → 0.767 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/mixed/10MiB|6 → 6|4864274 → 4859508 (-4766, -0.098%)|11533595 → 11533596.5 (+1.5, 0%)|6561 → 6561 (0, 0%)|6561 → 6561|retained-B: 822320 → 822320 (0, 0%); retained/text-byte: 0.078 → 0.078 (0, 0%)|retained-B≤17825792|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-typing-minimap-off/100KiB|6 → 6|7334071 → 7328218 (-5853, -0.08%)|931024 → 931024 (0, 0%)|2792 → 2792 (0, 0%)|2792 → 2792|edit-delta-B/doc: 188792 → 188792 (0, 0%); retained-B: 367693 → 367640.5 (-52.5, -0.014%); retained/text-byte: 3.59 → 3.59 (0, -0.014%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-typing-minimap-on/100KiB|6 → 6|63270598.5 → 63288552 (+17953.5, 0.028%)|3669184 → 3669184 (0, 0%)|2810 → 2810 (0, 0%)|2810 → 2810|edit-delta-B/doc: 1479032 → 1479032 (0, 0%); retained-B: 1692480 → 1692480 (0, 0%); retained/text-byte: 16.52 → 16.52 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-replace-minimap-off/100KiB|6 → 6|2896870.5 → 2897090 (+219.5, 0.008%)|2894944 → 2894944 (0, 0%)|1230 → 1230 (0, 0%)|1230 → 1230|edit-delta-B/doc: 920856 → 920856 (0, 0%); retained-B: 997211 → 997211 (0, 0%); retained/text-byte: 9.736 → 9.736 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-replace-minimap-on/100KiB|6 → 6|4935205.5 → 4940519.5 (+5314, 0.108%)|5703376 → 5703376 (0, 0%)|1263 → 1263 (0, 0%)|1263 → 1263|edit-delta-B/doc: 2235688 → 2235688 (0, 0%); retained-B: 2369416 → 2369416 (0, 0%); retained/text-byte: 23.13 → 23.13 (0, 0%)|retained-B≤2250752|over; retained-B 2.26 MiB > 2.15 MiB (+5%) → over; retained-B 2.26 MiB > 2.15 MiB (+5%)|已有超预算|
|BenchmarkEditorViewMemory/history-branch-minimap-off/100KiB|6 → 6|2561179 → 2594731.5 (+33552.5, 1.31%)|1582891 → 1582891 (0, 0%)|953 → 953 (0, 0%)|953 → 953|edit-delta-B/doc: 353530 → 353530 (0, 0%); retained-B: 534714 → 534714 (0, 0%); retained/text-byte: 5.22 → 5.22 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-branch-minimap-on/100KiB|6 → 6|4206379.5 → 4218269 (+11889.5, 0.283%)|4373688 → 4373690 (+2, 0%)|984 → 984 (0, 0%)|984 → 984|edit-delta-B/doc: 1662352 → 1662353 (+1, 0%); retained-B: 1900167 → 1900134 (-33, -0.002%); retained/text-byte: 18.55 → 18.55 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-undo-redo-minimap-off/100KiB|6 → 6|2614021.5 → 2639350.5 (+25329, 0.969%)|1575663 → 1575662 (-1, 0%)|936 → 936 (0, 0%)|936 → 936|edit-delta-B/doc: 463964 → 463963.5 (-0.5, 0%); retained-B: 540317 → 540316.5 (-0.5, 0%); retained/text-byte: 5.275 → 5.275 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-undo-redo-minimap-on/100KiB|6 → 6|4487410 → 4462979 (-24431, -0.544%)|4380033 → 4380033 (0, 0%)|969 → 969 (0, 0%)|969 → 969|edit-delta-B/doc: 1777525 → 1777525 (0, 0%); retained-B: 1911250 → 1911250 (0, 0%); retained/text-byte: 18.66 → 18.66 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-close-multiple-minimap-off/100KiB|6 → 6|3792225 → 3824471.5 (+32246.5, 0.85%)|2722520 → 2722520 (0, 0%)|2286 → 2286 (0, 0%)|2286 → 2286|after-close-B: 24.975 → 25.18 (+0.205, 0.821%); edit-delta-B/doc: 232869 → 232869 (0, 0%); retained-B: 381939 → 381939 (0, 0%); retained/text-byte: 3.729 → 3.729 (0, 0%)|retained-B≤2250752|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-close-multiple-minimap-on/100KiB|6 → 6|6065599.5 → 6020941.5 (-44658, -0.736%)|11012648 → 11012648 (0, 0%)|2349 → 2349 (0, 0%)|2349 → 2349|after-close-B: 39.9 → 40.42 (+0.52, 1.303%); edit-delta-B/doc: 1533349 → 1533349 (0, 0%); retained-B: 2597213 → 2597213 (0, 0%); retained/text-byte: 25.36 → 25.36 (0, 0%)|retained-B≤2250752|over; retained-B 2.48 MiB > 2.15 MiB (+15%) → over; retained-B 2.48 MiB > 2.15 MiB (+15%)|已有超预算|
|BenchmarkEditorViewMemory/history-typing-minimap-off/10MiB|6 → 6|13536264.5 → 13402988.5 (-133276, -0.985%)|12451613 → 12451613 (0, 0%)|9714 → 9714 (0, 0%)|9714 → 9714|edit-delta-B/doc: 219992 → 219992 (0, 0%); retained-B: 10982018 → 10982018 (0, 0%); retained/text-byte: 1.047 → 1.047 (0, 0%)|retained-B≤17825792|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-typing-minimap-on/10MiB|6 → 6|68007791.5 → 68245778 (+237986.5, 0.35%)|15189775.5 → 15189770.5 (-5, 0%)|9732 → 9732 (0, 0%)|9732 → 9732|edit-delta-B/doc: 1510856 → 1510856 (0, 0%); retained-B: 9487896 → 9487896 (0, 0%); retained/text-byte: 0.905 → 0.905 (0, 0%)|retained-B≤17825792|within → within|内存未见明显增长|
|BenchmarkEditorViewMemory/history-replace-minimap-off/10MiB|6 → 6|86140292 → 85477423.5 (-662868.5, -0.77%)|270094133 → 270094138 (+5, 0%)|53683 → 53683 (0, 0%)|53683 → 53683|edit-delta-B/doc: 44646560 → 44646560 (0, 0%); retained-B: 45568160 → 45568160 (0, 0%); retained/text-byte: 4.346 → 4.346 (0, 0%)|retained-B≤17825792|over; retained-B 43.5 MiB > 17 MiB (+156%) → over; retained-B 43.5 MiB > 17 MiB (+156%)|已有超预算|
|BenchmarkEditorViewMemory/history-replace-minimap-on/10MiB|6 → 6|89294007 → 88206354 (-1087653, -1.218%)|272902567.5 → 272902565 (-2.5, 0%)|53716 → 53716 (0, 0%)|53716 → 53716|edit-delta-B/doc: 45961392 → 45961392 (0, 0%); retained-B: 46940352 → 46940352 (0, 0%); retained/text-byte: 4.477 → 4.477 (0, 0%)|retained-B≤17825792|over; retained-B 44.8 MiB > 17 MiB (+163%) → over; retained-B 44.8 MiB > 17 MiB (+163%)|已有超预算|
|BenchmarkEditorViewMemory/history-branch-minimap-off/10MiB|6 → 6|47594320.5 → 47113525 (-480795.5, -1.01%)|140886484.5 → 140886483 (-1.5, 0%)|30111 → 30111 (0, 0%)|30111 → 30111|edit-delta-B/doc: 33491216 → 33491216 (0, 0%); retained-B: 42807875 → 42807875 (0, 0%); retained/text-byte: 4.082 → 4.082 (0, 0%)|retained-B≤17825792|over; retained-B 40.8 MiB > 17 MiB (+140%) → over; retained-B 40.8 MiB > 17 MiB (+140%)|已有超预算|
|BenchmarkEditorViewMemory/history-branch-minimap-on/10MiB|6 → 6|49287816.5 → 48950733 (-337083.5, -0.684%)|143677136 → 143677136 (0, 0%)|30142 → 30142 (0, 0%)|30142 → 30143|edit-delta-B/doc: 34799965 → 34799965 (0, 0%); retained-B: 44173984 → 44173984 (0, 0%); retained/text-byte: 4.213 → 4.213 (0, 0%)|retained-B≤17825792|over; retained-B 42.1 MiB > 17 MiB (+148%) → over; retained-B 42.1 MiB > 17 MiB (+148%)|已有超预算；分配峰值增加；需复核|
|BenchmarkEditorViewMemory/history-undo-redo-minimap-off/10MiB|6 → 6|48887562.5 → 47705412.5 (-1182150, -2.418%)|140874263.5 → 140874262 (-1.5, 0%)|30086 → 30086 (0, 0%)|30087 → 30086|edit-delta-B/doc: 44644224 → 44644224 (0, 0%); retained-B: 45565517 → 45565517 (0, 0%); retained/text-byte: 4.345 → 4.345 (0, 0%)|retained-B≤17825792|over; retained-B 43.5 MiB > 17 MiB (+156%) → over; retained-B 43.5 MiB > 17 MiB (+156%)|已有超预算|
|BenchmarkEditorViewMemory/history-undo-redo-minimap-on/10MiB|6 → 6|50420359.5 → 49870454 (-549905.5, -1.091%)|143678836 → 143678478 (-358, 0%)|30119 → 30119 (0, 0%)|30119 → 30119|edit-delta-B/doc: 45957888 → 45957709 (-179, 0%); retained-B: 46936656 → 46936362 (-294, -0.001%); retained/text-byte: 4.476 → 4.476 (0, 0%)|retained-B≤17825792|over; retained-B 44.8 MiB > 17 MiB (+163%) → over; retained-B 44.8 MiB > 17 MiB (+163%)|已有超预算|
|BenchmarkEditorViewMemory/history-close-multiple-minimap-off/10MiB|6 → 6|78371437 → 77425569.5 (-945867.5, -1.207%)|228760250 → 228760247.5 (-2.5, 0%)|54780 → 54780 (0, 0%)|54792 → 54792|after-close-B: 768 → 768 (0, 0%); edit-delta-B/doc: 22323525 → 22323525 (0, 0%); retained-B: 30242832 → 30242832 (0, 0%); retained/text-byte: 2.884 → 2.884 (0, 0%)|retained-B≤17825792|over; retained-B 28.8 MiB > 17 MiB (+70%) → over; retained-B 28.8 MiB > 17 MiB (+70%)|已有超预算|
|BenchmarkEditorViewMemory/history-close-multiple-minimap-on/10MiB|6 → 6|81932937.5 → 80838979 (-1093958.5, -1.335%)|237051314.5 → 237051311.5 (-3, 0%)|54849 → 54849 (0, 0%)|54868 → 54868|after-close-B: 768 → 768 (0, 0%); edit-delta-B/doc: 23624005 → 23624005 (0, 0%); retained-B: 32458106.5 → 32458106.5 (0, 0%); retained/text-byte: 3.095 → 3.095 (0, 0%)|retained-B≤17825792|over; retained-B 31 MiB > 17 MiB (+82%) → over; retained-B 31 MiB > 17 MiB (+82%)|已有超预算|
|BenchmarkEditorViewReload/go/100KiB|6 → 6|124.7 → 126.95 (+2.25, 1.804%)|229 → 229 (0, 0%)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewReload/go/10MiB|6 → 6|152.85 → 154.1 (+1.25, 0.818%)|229 → 229 (0, 0%)|0 → 0 (0, n/a)|0 → 0||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤2|within → within|阈值内/可能波动|
|BenchmarkEditorViewWrapSettle/100KiB|6 → 6|252829.5 → 249856.5 (-2973, -1.176%)|204006 → 204116.5 (+110.5, 0.054%)|626.5 → 627 (+0.5, 0.08%)|627 → 627|frames: 1 → 1 (0, 0%); gc-pause-max-ns: 157353.5 → 126687.5 (-30666, -19.489%); max-cpu-ns: 380854.5 → 378645.5 (-2209, -0.58%); mutex-wait-ns: 353820 → 365524 (+11704, 3.308%); over-25ms: 0 → 0 (0, n/a); over-5ms: 0 → 0 (0, n/a); sched-wait-over-1ms: 0 → 0 (0, n/a); sched-wait-over-5ms: 0 → 0 (0, n/a); worst-cpu-ns: 377042 → 373416.5 (-3625.5, -0.962%); worst-ns: 445521 → 455229 (+9708, 2.179%)|—|none → none|阈值内/可能波动|
|BenchmarkEditorViewWrapSettle/10MiB|6 → 6|18048545 → 17736445.5 (-312099.5, -1.729%)|2635612.5 → 2635568 (-44.5, -0.002%)|2192 → 2192 (0, 0%)|2192 → 2192|frames: 1119 → 1126 (+7, 0.626%); gc-pause-max-ns: 0 → 0 (0, n/a); max-cpu-ns: 172771 → 159667 (-13104, -7.585%); mutex-wait-ns: 74664 → 84164 (+9500, 12.724%); over-25ms: 0 → 0 (0, n/a); over-5ms: 0 → 0 (0, n/a); sched-wait-over-1ms: 0 → 0 (0, n/a); sched-wait-over-5ms: 0 → 0 (0, n/a); worst-cpu-ns: 171479 → 159667 (-11812, -6.888%); worst-ns: 180229 → 168375 (-11854, -6.577%)|—|none → none|阈值内/可能波动|
|BenchmarkEditorViewWorstFrame/open-wrap/100KiB|6 → 6|307093 → 305701 (-1392, -0.453%)|203899.5 → 203708 (-191.5, -0.094%)|628 → 627 (-1, -0.159%)|629 → 628|p99-ns: 270354 → 257021 (-13333, -4.932%); worst-ns: 427562.5 → 449104.5 (+21542, 5.038%)|—|none → none|阈值内/可能波动|
|BenchmarkEditorViewWorstFrame/open-wrap/10MiB|6 → 6|2547482 → 2547281.5 (-200.5, -0.008%)|285025.5 → 284988 (-37.5, -0.013%)|616 → 616 (0, 0%)|617 → 616|p99-ns: 147687 → 151937.5 (+4250.5, 2.878%); worst-ns: 147687 → 151937.5 (+4250.5, 2.878%)|—|none → none|阈值内/可能波动|
|BenchmarkEditorViewWorstFrame/resize-wrap/100KiB|6 → 6|149466.5 → 152639.5 (+3173, 2.123%)|636 → 636.5 (+0.5, 0.079%)|30 → 30 (0, 0%)|30 → 30|p99-ns: 192979.5 → 196625 (+3645.5, 1.889%); worst-ns: 229833.5 → 238458 (+8624.5, 3.752%)|—|none → none|阈值内/可能波动|
|BenchmarkEditorViewWorstFrame/resize-wrap/10MiB|6 → 6|38723 → 39578 (+855, 2.208%)|620 → 621 (+1, 0.161%)|30 → 30 (0, 0%)|30 → 30|p99-ns: 44062.5 → 45520.5 (+1458, 3.309%); worst-ns: 51416.5 → 54354 (+2937.5, 5.713%)|—|none → none|阈值内/可能波动|
|BenchmarkEditorViewWorstFrame/jump-wrap/100KiB|6 → 6|43358.5 → 41184.5 (-2174, -5.014%)|5345 → 5341 (-4, -0.075%)|78.5 → 80 (+1.5, 1.911%)|82 → 81|p99-ns: 56687.5 → 51937.5 (-4750, -8.379%); worst-ns: 175375 → 64625 (-110750, -63.15%)|—|none → none|阈值内/可能波动|
|BenchmarkEditorViewWorstFrame/jump-wrap/10MiB|6 → 6|37120 → 36428 (-692, -1.864%)|6969 → 6928.5 (-40.5, -0.581%)|69.5 → 69 (-0.5, -0.719%)|71 → 70|p99-ns: 57708 → 57104.5 (-603.5, -1.046%); worst-ns: 131583.5 → 145875 (+14291.5, 10.861%)|—|none → none|阈值内/可能波动|
|BenchmarkEditorViewWorstFrame/jump/100KiB|6 → 6|38809 → 37789.5 (-1019.5, -2.627%)|2148 → 2120.5 (-27.5, -1.28%)|15 → 15.5 (+0.5, 3.333%)|16 → 16|p99-ns: 48667 → 46562.5 (-2104.5, -4.324%); worst-ns: 243812 → 79604.5 (-164207.5, -67.35%)|—|none → none|阈值内/可能波动|
|BenchmarkEditorViewWorstFrame/jump/10MiB|6 → 6|28359.5 → 28362.5 (+3, 0.011%)|2798 → 2799 (+1, 0.036%)|14 → 14 (0, 0%)|14 → 14|p99-ns: 38520.5 → 38458 (-62.5, -0.162%); worst-ns: 62167 → 56417 (-5750, -9.249%)|—|none → none|阈值内/可能波动|
|BenchmarkEditorViewWorstFrame/fold/100KiB|6 → 6|33702 → 34871.5 (+1169.5, 3.47%)|4216.5 → 4223 (+6.5, 0.154%)|39 → 39 (0, 0%)|40 → 40|p99-ns: 46666.5 → 46229.5 (-437, -0.936%); worst-ns: 114708.5 → 89604 (-25104.5, -21.885%)|—|none → none|阈值内/可能波动|
|BenchmarkEditorViewWorstFrame/fold/10MiB|6 → 6|26152 → 25991 (-161, -0.616%)|3825.5 → 3825.5 (0, 0%)|30 → 30 (0, 0%)|30 → 30|p99-ns: 43208 → 43062.5 (-145.5, -0.337%); worst-ns: 88875 → 86521 (-2354, -2.649%)|—|none → none|阈值内/可能波动|

### workbench (36)

|场景|样本|ns/op|B/op|allocs/op|最大 allocs/op|专项指标|预算|判定|结论|
|---|---|---|---|---|---|---|---|---|---|
|BenchmarkWorkbenchStartup/welcome|6 → 6|5341580 → 5341981.5 (+401.5, 0.008%)|2372993 → 2373286.5 (+293.5, 0.012%)|1325.5 → 1329 (+3.5, 0.264%)|1567 → 1398||ns≤50000000 (CPU 不符，未判)|unjudged → unjudged|阈值内/可能波动|
|BenchmarkWorkbenchOpenProject/tree/1000files|6 → 6|12035727 → 11285490.5 (-750236.5, -6.233%)|4814843 → 4805314 (-9529, -0.198%)|1986.5 → 1899.5 (-87, -4.38%)|2089 → 2187||ns≤10000000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|分配峰值增加；需复核|
|BenchmarkWorkbenchOpenProject/tree/20000files|6 → 6|12474621 → 12945893.5 (+471272.5, 3.778%)|4818175 → 4720705.5 (-97469.5, -2.023%)|1774 → 1816 (+42, 2.368%)|1876 → 1900||ns≤10000000 (CPU 不符，未判); scale≤1.5|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchTreeExpand/folder100/1000rows|6 → 6|1247632 → 1265058.5 (+17426.5, 1.397%)|144284.5 → 145171.5 (+887, 0.615%)|676 → 679 (+3, 0.444%)|679 → 693||ns≤16600000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|分配峰值增加；需复核|
|BenchmarkWorkbenchTreeExpand/folder100/20000rows|6 → 6|1324648 → 1286418 (-38230, -2.886%)|225580 → 221511 (-4069, -1.804%)|1009.5 → 992.5 (-17, -1.684%)|1026 → 1002||ns≤16600000 (CPU 不符，未判); scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkWorkbenchTreeSelect/click/1000rows|6 → 6|1645131 → 1623787 (-21344, -1.297%)|120832 → 124179 (+3347, 2.77%)|717 → 727 (+10, 1.395%)|726 → 733||ns≤2000000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|分配峰值增加；需复核|
|BenchmarkWorkbenchTreeSelect/click/20000rows|6 → 6|1929788 → 1723415.5 (-206372.5, -10.694%)|263772 → 219737 (-44035, -16.694%)|1253 → 1121.5 (-131.5, -10.495%)|1338 → 1286||ns≤2000000 (CPU 不符，未判); scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkWorkbenchTreeScroll/wheel/1000rows|6 → 6|264494.5 → 253724.5 (-10770, -4.072%)|13365.5 → 13197 (-168.5, -1.261%)|87 → 87 (0, 0%)|88 → 87||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkWorkbenchTreeScroll/wheel/20000rows|6 → 6|270340.5 → 256312.5 (-14028, -5.189%)|29220 → 29025.5 (-194.5, -0.666%)|151.5 → 149 (-2.5, -1.65%)|167 → 152||ns≤1000000 (CPU 不符，未判); B≤65536; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkWorkbenchSearch/warm/1000files|6 → 6|9706744.5 → 9587701.5 (-119043, -1.226%)|35849.5 → 35896.5 (+47, 0.131%)|318 → 318.5 (+0.5, 0.157%)|320 → 323||ns≤50000000 (CPU 不符，未判); scale≤4|unjudged → unjudged|分配峰值增加；需复核|
|BenchmarkWorkbenchSearch/cold/1000files|6 → 6|16059281.5 → 15009966.5 (-1049315, -6.534%)|37210.5 → 37407.5 (+197, 0.529%)|338 → 340.5 (+2.5, 0.74%)|348 → 348||ns≤1000000000 (CPU 不符，未判); scale≤25|unjudged → unjudged|阈值内/可能波动|
|BenchmarkWorkbenchSearch/warm/20000files|6 → 6|53106062.5 → 52794755.5 (-311307, -0.586%)|106688 → 106702 (+14, 0.013%)|613 → 613 (0, 0%)|623 → 622||ns≤50000000 (CPU 不符，未判); scale≤4|over; scale 5.47x vs 1000files > 4x → over; scale 5.51x vs 1000files > 4x|已有超预算|
|BenchmarkWorkbenchSearch/cold/20000files|6 → 6|173225532 → 166307000.5 (-6918531.5, -3.994%)|107632 → 107632 (0, 0%)|625 → 625 (0, 0%)|627 → 629||ns≤1000000000 (CPU 不符，未判); scale≤25|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchOutputAppend/line/0lines|6 → 6|211111.5 → 210900 (-211.5, -0.1%)|7768.5 → 7748.5 (-20, -0.257%)|108 → 108 (0, 0%)|108 → 109|MB/s: 0.35 → 0.35 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤65536; scale≤1.5|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchOutputAppend/line/4000lines|6 → 6|225368.5 → 227576.5 (+2208, 0.98%)|9962 → 9955 (-7, -0.07%)|134 → 134 (0, 0%)|135 → 135|MB/s: 0.33 → 0.325 (-0.005, -1.515%)|ns≤1000000 (CPU 不符，未判); B≤65536; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkWorkbenchOutputAppend/64KiB/0lines|6 → 6|1724134.5 → 1724965.5 (+831, 0.048%)|1075060.5 → 1074832 (-228.5, -0.021%)|2896 → 2896 (0, 0%)|2898 → 2898|MB/s: 38.04 → 38.025 (-0.015, -0.039%)|ns≤8300000 (CPU 不符，未判); scale≤1.5|unjudged → unjudged|阈值内/可能波动|
|BenchmarkWorkbenchOutputAppend/64KiB/4000lines|6 → 6|1752976.5 → 1725835 (-27141.5, -1.548%)|1086077 → 1086119.5 (+42.5, 0.004%)|2883 → 2883 (0, 0%)|2888 → 2885|MB/s: 37.42 → 38.005 (+0.585, 1.563%)|ns≤8300000 (CPU 不符，未判); scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkWorkbenchOutputScroll/wheel/4000lines|6 → 6|213975 → 208822.5 (-5152.5, -2.408%)|7072 → 7057.5 (-14.5, -0.205%)|102 → 102 (0, 0%)|103 → 102||ns≤1000000 (CPU 不符，未判); B≤65536|within → within|阈值内/可能波动|
|BenchmarkWorkbenchType/plain/100KiB|6 → 6|670037 → 660011 (-10026, -1.496%)|17054.5 → 14903.5 (-2151, -12.613%)|146.5 → 148 (+1.5, 1.024%)|157 → 158||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchType/plain/10MiB|6 → 6|650072 → 639674 (-10398, -1.6%)|41698.5 → 40550 (-1148.5, -2.754%)|137 → 136 (-1, -0.73%)|141 → 141||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|阈值内/可能波动|
|BenchmarkWorkbenchType/breakpoint/100KiB|6 → 6|646997 → 645684 (-1313, -0.203%)|18600 → 18595.5 (-4.5, -0.024%)|152.5 → 152.5 (0, 0%)|157 → 155||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|阈值内/可能波动|
|BenchmarkWorkbenchType/breakpoint/10MiB|6 → 6|659154.5 → 649320 (-9834.5, -1.492%)|27687 → 40718 (+13031, 47.065%)|144.5 → 139 (-5.5, -3.806%)|148 → 146||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|阈值内/可能波动|
|BenchmarkWorkbenchType/breakpointBelow/100KiB|6 → 6|683621 → 670805 (-12816, -1.875%)|22957.5 → 21785.5 (-1172, -5.105%)|185 → 181 (-4, -2.162%)|190 → 189||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|阈值内/可能波动|
|BenchmarkWorkbenchType/breakpointBelow/10MiB|6 → 6|666725.5 → 665364 (-1361.5, -0.204%)|45954 → 45895.5 (-58.5, -0.127%)|170 → 168.5 (-1.5, -0.882%)|175 → 174||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|阈值内/可能波动|
|BenchmarkWorkbenchType/breakpointEnd/100KiB|6 → 6|682570.5 → 680377.5 (-2193, -0.321%)|22726.5 → 22862.5 (+136, 0.598%)|185 → 183.5 (-1.5, -0.811%)|193 → 193||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|阈值内/可能波动|
|BenchmarkWorkbenchType/breakpointEnd/10MiB|6 → 6|662975.5 → 674854 (+11878.5, 1.792%)|45092.5 → 45473.5 (+381, 0.845%)|167 → 171 (+4, 2.395%)|176 → 173||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|阈值内/可能波动|
|BenchmarkWorkbenchTypeLayers/window/100KiB|6 → 6|61640.5 → 60406.5 (-1234, -2.002%)|6001.5 → 6540.5 (+539, 8.981%)|52.5 → 59 (+6.5, 12.381%)|58 → 59|dispatch-ns/op: 4454 → 4764.5 (+310.5, 6.971%); hits/frame: 1 → 1 (0, 0%); late-ns/op: 22.71 → 21.155 (-1.555, -6.847%); late-paints/op: 0 → 0 (0, n/a); p95-ns: 71228.5 → 69375 (-1853.5, -2.602%); paint-ns/op: 44857.5 → 42873.5 (-1984, -4.423%); paints/op: 1 → 1 (0, 0%); publish-ns/op: 12622 → 12611.5 (-10.5, -0.083%); rects/frame: 5 → 5 (0, 0%); texts/frame: 72 → 72 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|B/op, allocs/op 增长；分配峰值增加；需复核|
|BenchmarkWorkbenchTypeLayers/window/10MiB|6 → 6|46046.5 → 42948 (-3098.5, -6.729%)|3896.5 → 3900 (+3.5, 0.09%)|23 → 23 (0, 0%)|24 → 24|dispatch-ns/op: 5496.5 → 5348 (-148.5, -2.702%); hits/frame: 1 → 1 (0, 0%); late-ns/op: 23.75 → 27.515 (+3.765, 15.853%); late-paints/op: 0 → 0 (0, n/a); p95-ns: 56521 → 54083.5 (-2437.5, -4.313%); paint-ns/op: 28002.5 → 25893.5 (-2109, -7.531%); paints/op: 1 → 1 (0, 0%); publish-ns/op: 12232 → 11606.5 (-625.5, -5.114%); rects/frame: 5 → 5 (0, 0%); texts/frame: 72 → 72 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|阈值内/可能波动|
|BenchmarkWorkbenchTypeLayers/workbench/100KiB|6 → 6|665799.5 → 633789.5 (-32010, -4.808%)|16293.5 → 15681 (-612.5, -3.759%)|154 → 147 (-7, -4.545%)|156 → 158|dispatch-ns/op: 7234 → 7002.5 (-231.5, -3.2%); hits/frame: 55 → 55 (0, 0%); late-ns/op: 180265.5 → 158940 (-21325.5, -11.83%); late-paints/op: 0.831 → 0.762 (-0.069, -8.301%); p95-ns: 506937.5 → 487854 (-19083.5, -3.764%); paint-ns/op: 367828 → 361828 (-6000, -1.631%); paints/op: 1.01 → 1.012 (+0.002, 0.198%); publish-ns/op: 108432 → 107038 (-1394, -1.286%); rects/frame: 40.5 → 40 (-0.5, -1.235%); texts/frame: 80 → 80 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchTypeLayers/workbench/10MiB|6 → 6|651545 → 648442 (-3103, -0.476%)|37708 → 37394.5 (-313.5, -0.831%)|139 → 138 (-1, -0.719%)|144 → 145|dispatch-ns/op: 8102 → 7942.5 (-159.5, -1.969%); hits/frame: 55 → 55 (0, 0%); late-ns/op: 178305 → 177061.5 (-1243.5, -0.697%); late-paints/op: 0.858 → 0.845 (-0.013, -1.469%); p95-ns: 487167 → 485271 (-1896, -0.389%); paint-ns/op: 354888 → 355510.5 (+622.5, 0.175%); paints/op: 1.006 → 1.007 (+0, 0.05%); publish-ns/op: 106618.5 → 106390 (-228.5, -0.214%); rects/frame: 40 → 40 (0, 0%); texts/frame: 80 → 80 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchTypeLayers/console/100KiB|6 → 6|656914.5 → 679006.5 (+22092, 3.363%)|19788.5 → 20183.5 (+395, 1.996%)|262 → 270.5 (+8.5, 3.244%)|277 → 280|dispatch-ns/op: 6339.5 → 6470 (+130.5, 2.059%); hits/frame: 68 → 68 (0, 0%); late-ns/op: 220835 → 238474 (+17639, 7.987%); late-paints/op: 0.837 → 0.903 (+0.066, 7.882%); p95-ns: 448146 → 450771 (+2625, 0.586%); paint-ns/op: 303157.5 → 307079.5 (+3922, 1.294%); paints/op: 1.006 → 1.005 (-0.001, -0.099%); publish-ns/op: 126743.5 → 127201 (+457.5, 0.361%); rects/frame: 38 → 38 (0, 0%); texts/frame: 72 → 72 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchTypeLayers/console/10MiB|6 → 6|646075 → 638201.5 (-7873.5, -1.219%)|19716 → 19478.5 (-237.5, -1.205%)|248.5 → 248 (-0.5, -0.201%)|256 → 258|dispatch-ns/op: 7266 → 7001 (-265, -3.647%); hits/frame: 68 → 68 (0, 0%); late-ns/op: 214763.5 → 213151.5 (-1612, -0.751%); late-paints/op: 0.815 → 0.816 (+0.001, 0.123%); p95-ns: 442854.5 → 439187.5 (-3667, -0.828%); paint-ns/op: 292805.5 → 292424.5 (-381, -0.13%); paints/op: 1.003 → 1.005 (+0.002, 0.149%); publish-ns/op: 126411 → 126243.5 (-167.5, -0.133%); rects/frame: 38 → 38.5 (+0.5, 1.316%); texts/frame: 72 → 72 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchTypeLayers/output/100KiB|6 → 6|679979.5 → 687346 (+7366.5, 1.083%)|23214 → 23507.5 (+293.5, 1.264%)|291 → 296 (+5, 1.718%)|302 → 301|dispatch-ns/op: 6505 → 6309.5 (-195.5, -3.005%); hits/frame: 68 → 68 (0, 0%); late-ns/op: 218580.5 → 228757.5 (+10177, 4.656%); late-paints/op: 0.819 → 0.86 (+0.041, 4.964%); p95-ns: 457000 → 447063 (-9937, -2.174%); paint-ns/op: 305925.5 → 304623 (-1302.5, -0.426%); paints/op: 1.005 → 1.006 (+0.001, 0.1%); publish-ns/op: 127827 → 126807 (-1020, -0.798%); rects/frame: 38 → 38 (0, 0%); texts/frame: 72 → 72 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|阈值内/可能波动|
|BenchmarkWorkbenchTypeLayers/output/10MiB|6 → 6|674204.5 → 668139 (-6065.5, -0.9%)|35802 → 22815 (-12987, -36.275%)|284 → 280 (-4, -1.408%)|285 → 289|dispatch-ns/op: 6989.5 → 6995.5 (+6, 0.086%); hits/frame: 68 → 68 (0, 0%); late-ns/op: 225149.5 → 214971.5 (-10178, -4.521%); late-paints/op: 0.843 → 0.806 (-0.037, -4.42%); p95-ns: 449854.5 → 435604.5 (-14250, -3.168%); paint-ns/op: 294092 → 292258.5 (-1833.5, -0.623%); paints/op: 1.004 → 1.006 (+0.002, 0.199%); publish-ns/op: 126383.5 → 126072.5 (-311, -0.246%); rects/frame: 38 → 38 (0, 0%); texts/frame: 72 → 72 (0, 0%)|ns≤1000000 (CPU 不符，未判); B≤131072; scale≤2|within → within|分配峰值增加；需复核|
|BenchmarkWorkbenchAgentStream/delta/10turns|6 → 6|360766 → 345510.5 (-15255.5, -4.229%)|42893.5 → 42911.5 (+18, 0.042%)|231 → 231 (0, 0%)|231 → 231||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤1.5|within → within|阈值内/可能波动|
|BenchmarkWorkbenchAgentStream/delta/400turns|6 → 6|403574 → 402899.5 (-674.5, -0.167%)|104829.5 → 104834 (+4.5, 0.004%)|464 → 464 (0, 0%)|464 → 464||ns≤1000000 (CPU 不符，未判); B≤131072; scale≤1.5|within → within|阈值内/可能波动|

### special (28)

|场景|样本|ns/op|B/op|allocs/op|最大 allocs/op|专项指标|预算|判定|结论|
|---|---|---|---|---|---|---|---|---|---|
|BenchmarkOpenProjectWithSyntheticBuildBackend|6 → 6|14030777 → 13850529.5 (-180247.5, -1.285%)|5398307.5 → 5362856.5 (-35451, -0.657%)|3977 → 3881 (-96, -2.414%)|4578 → 4148||—|none → none|阈值内/可能波动|
|BenchmarkProjectTreeFirstExpand500|6 → 6|5100791.5 → 5100980 (+188.5, 0.004%)|15745635.5 → 15582055 (-163580.5, -1.039%)|3933 → 3909 (-24, -0.61%)|3954 → 4034||—|none → none|分配峰值增加；需复核|
|BenchmarkProjectTreeResize1000|6 → 6|321164 → 321952 (+788, 0.245%)|8816.5 → 8820.5 (+4, 0.045%)|78 → 78 (0, 0%)|79 → 79||—|none → none|阈值内/可能波动|
|BenchmarkGitPanels/CommitPaint/1000changes|6 → 6|242846.5 → 239715.5 (-3131, -1.289%)|7056 → 7056 (0, 0%)|131 → 131 (0, 0%)|131 → 131||—|none → none|阈值内/可能波动|
|BenchmarkGitPanels/CommitScroll/1000changes|6 → 6|285642 → 286017.5 (+375.5, 0.131%)|11169.5 → 11169.5 (0, 0%)|138.5 → 138.5 (0, 0%)|139 → 139||—|none → none|阈值内/可能波动|
|BenchmarkGitPanels/DiffPaint/5000lines|6 → 6|383931.5 → 383701 (-230.5, -0.06%)|7616 → 7616 (0, 0%)|155 → 155 (0, 0%)|155 → 155||—|none → none|阈值内/可能波动|
|BenchmarkGitPanels/DiffScroll/5000lines|6 → 6|423444 → 418431 (-5013, -1.184%)|8112 → 8112 (0, 0%)|157 → 157 (0, 0%)|157 → 157||—|none → none|阈值内/可能波动|
|BenchmarkVcsChangeLists/Paint/1000changes|6 → 6|238829 → 239039 (+210, 0.088%)|4432 → 4432 (0, 0%)|79 → 79 (0, 0%)|82 → 82||—|none → none|阈值内/可能波动|
|BenchmarkVcsChangeLists/Scroll/1000changes|6 → 6|287456 → 282398 (-5058, -1.76%)|11692 → 11692 (0, 0%)|91 → 91 (0, 0%)|91 → 91||—|none → none|阈值内/可能波动|
|BenchmarkGitLogAppend100/Projection/1000|6 → 6|4676173 → 4713099 (+36926, 0.79%)|2450221 → 2466152.5 (+15931.5, 0.65%)|12060 → 12061 (+1, 0.008%)|12061 → 12063||—|none → none|分配峰值增加；需复核|
|BenchmarkGitLogAppend100/Page/1000|6 → 6|4878018 → 4918179 (+40161, 0.823%)|2837792 → 2823716.5 (-14075.5, -0.496%)|12250.5 → 12250 (-0.5, -0.004%)|12252 → 12252|publish-ns/op: 2817 → 2683 (-134, -4.757%)|—|none → none|阈值内/可能波动|
|BenchmarkGitLogAppend100/Projection/5000|6 → 6|22189527 → 22427280.5 (+237753.5, 1.071%)|13288257 → 12512970 (-775287, -5.834%)|55725.5 → 55715.5 (-10, -0.018%)|55727 → 55730||—|none → none|分配峰值增加；需复核|
|BenchmarkGitLogAppend100/Page/5000|6 → 6|22317747.5 → 22838683.5 (+520936, 2.334%)|14308729 → 14236869 (-71860, -0.502%)|55810.5 → 55810 (-0.5, -0.001%)|55813 → 55817|publish-ns/op: 3546 → 3937.5 (+391.5, 11.041%)|—|none → none|分配峰值增加；需复核|
|BenchmarkGitLogAppend100/Projection/10000|6 → 6|44480825 → 44739825 (+259000, 0.582%)|29281115 → 27287609.5 (-1993505.5, -6.808%)|110349 → 110335 (-14, -0.013%)|110362 → 110352||—|none → none|阈值内/可能波动|
|BenchmarkGitLogAppend100/Page/10000|6 → 6|45383266.5 → 45643908 (+260641.5, 0.574%)|32362884.5 → 32365571 (+2686.5, 0.008%)|110472.5 → 110477 (+4.5, 0.004%)|110484 → 110485|publish-ns/op: 4525 → 4187.5 (-337.5, -7.459%)|—|none → none|分配峰值增加；需复核|
|BenchmarkGitLogSteady/Rows10k/query=|6 → 6|21.58 → 21.72 (+0.14, 0.649%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkGitLogSteady/Rows10k/query=topic09|6 → 6|22.255 → 21.965 (-0.29, -1.303%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkGitLogSteady/Selection10k|6 → 6|194.6 → 197.15 (+2.55, 1.31%)|272 → 272 (0, 0%)|2 → 2 (0, 0%)|2 → 2||—|none → none|阈值内/可能波动|
|BenchmarkGitLogSteady/Paint10kRefs50kCommits|6 → 6|303374.5 → 300116.5 (-3258, -1.074%)|5787 → 5773 (-14, -0.242%)|83 → 83 (0, 0%)|84 → 83||—|none → none|阈值内/可能波动|
|BenchmarkLargeDocumentWindow/wheel/10MiB|6 → 6|484849 → 479830 (-5019, -1.035%)|5775.5 → 5774 (-1.5, -0.026%)|112 → 111.5 (-0.5, -0.446%)|113 → 113|p99-ns: 556353.5 → 552250 (-4103.5, -0.738%); worst-ns: 617000 → 608812.5 (-8187.5, -1.327%)|—|none → none|阈值内/可能波动|
|BenchmarkLargeDocumentWindow/fling/10MiB|6 → 6|976864.5 → 970805.5 (-6059, -0.62%)|11395 → 11392 (-3, -0.026%)|171 → 171 (0, 0%)|171 → 171|p99-ns: 1701542 → 1677229.5 (-24312.5, -1.429%); worst-ns: 1792375 → 1739583 (-52792, -2.945%)|—|none → none|阈值内/可能波动|
|BenchmarkMarkdownEditing/selection/5actions|6 → 6|640640 → 645271 (+4631, 0.723%)|66422.5 → 66455 (+32.5, 0.049%)|252 → 252 (0, 0%)|253 → 252||—|none → none|阈值内/可能波动|
|BenchmarkMarkdownEditing/slashInput/6headings|6 → 6|689365.5 → 690230 (+864.5, 0.125%)|19756.5 → 19748 (-8.5, -0.043%)|276 → 276 (0, 0%)|276 → 276||—|none → none|阈值内/可能波动|
|BenchmarkMarkdownEditing/slashPaint/13items|6 → 6|244027 → 244205.5 (+178.5, 0.073%)|2922 → 2922 (0, 0%)|73 → 73 (0, 0%)|73 → 73||—|none → none|阈值内/可能波动|
|BenchmarkPluginProcessView/Paint/1000rows|6 → 6|158728 → 158628.5 (-99.5, -0.063%)|2112 → 2112 (0, 0%)|43 → 43 (0, 0%)|43 → 43||—|none → none|阈值内/可能波动|
|BenchmarkChromeEditorScroll/default|6 → 6|358905.5 → 377359.5 (+18454, 5.142%)|12019.5 → 12670.5 (+651, 5.416%)|74.5 → 78 (+3.5, 4.698%)|78 → 81||—|none → none|分配峰值增加；需复核|
|BenchmarkChromeEditorScroll/rebound|6 → 6|367542 → 362053 (-5489, -1.493%)|10091.5 → 12272.5 (+2181, 21.612%)|74 → 75 (+1, 1.351%)|78 → 78||—|none → none|阈值内/可能波动|
|BenchmarkChromeTooltips|6 → 6|35.05 → 35.125 (+0.075, 0.214%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|

### encoding (9)

|场景|样本|ns/op|B/op|allocs/op|最大 allocs/op|专项指标|预算|判定|结论|
|---|---|---|---|---|---|---|---|---|---|
|BenchmarkLargeDocumentEncoding/read/gbk/64MiB|6 → 6|334288812.5 → 334504958.5 (+216146, 0.065%)|387589888 → 386889912 (-699976, -0.181%)|40141 → 40139 (-2, -0.005%)|40215 → 40227|MB/s: 185.78 → 185.66 (-0.12, -0.065%)|—|none → none|分配峰值增加；需复核|
|BenchmarkLargeDocumentEncoding/firstFrame/gbk/64MiB|6 → 6|347938687 → 352882479.5 (+4943792.5, 1.421%)|401989888 → 401989444 (-444, 0%)|48565 → 48566.5 (+1.5, 0.003%)|48752 → 48590|MB/s: 178.49 → 175.99 (-2.5, -1.401%)|—|none → none|阈值内/可能波动|
|BenchmarkLargeDocumentEncoding/write/gbk/64MiB|6 → 6|1450571104 → 1439668041.5 (-10903062.5, -0.752%)|352929524 → 351737072 (-1192452, -0.338%)|1456 → 1453 (-3, -0.206%)|1464 → 1462|MB/s: 42.815 → 43.14 (+0.325, 0.759%)|—|none → none|阈值内/可能波动|
|BenchmarkLargeDocumentEncoding/read/utf-16le/64MiB|6 → 6|412413416.5 → 414813645.5 (+2400229, 0.582%)|527339424 → 527336584 (-2840, -0.001%)|41296.5 → 41289.5 (-7, -0.017%)|41305 → 41316|MB/s: 276.905 → 275.305 (-1.6, -0.578%)|—|none → none|分配峰值增加；需复核|
|BenchmarkLargeDocumentEncoding/firstFrame/utf-16le/64MiB|6 → 6|429133958 → 440655707.5 (+11521749.5, 2.685%)|544554596 → 543850584 (-704012, -0.129%)|49914.5 → 49878.5 (-36, -0.072%)|49998 → 49927|MB/s: 266.115 → 259.16 (-6.955, -2.614%)|—|none → none|阈值内/可能波动|
|BenchmarkLargeDocumentEncoding/write/utf-16le/64MiB|6 → 6|477961271 → 475013895.5 (-2947375.5, -0.617%)|471573952 → 472771432 (+1197480, 0.254%)|1451.5 → 1464 (+12.5, 0.861%)|1461 → 1481|MB/s: 238.93 → 240.41 (+1.48, 0.619%)|—|none → none|分配峰值增加；需复核|
|BenchmarkLargeDocumentEncoding/read/utf-8-bom/64MiB|6 → 6|68709625 → 67630041.5 (-1079583.5, -1.571%)|85071976 → 83665176 (-1406800, -1.654%)|38763 → 38754 (-9, -0.023%)|38773 → 38773|MB/s: 976.705 → 992.295 (+15.59, 1.596%)|—|none → none|阈值内/可能波动|
|BenchmarkLargeDocumentEncoding/firstFrame/utf-8-bom/64MiB|6 → 6|80141396 → 78621834 (-1519562, -1.896%)|95070248 → 95073080 (+2832, 0.003%)|45775 → 45818.5 (+43.5, 0.095%)|45929 → 45836|MB/s: 837.445 → 853.91 (+16.465, 1.966%)|—|none → none|阈值内/可能波动|
|BenchmarkLargeDocumentEncoding/write/utf-8-bom/64MiB|6 → 6|28635875 → 28581395.5 (-54479.5, -0.19%)|9092976 → 6703104 (-2389872, -26.283%)|118 → 99 (-19, -16.102%)|118 → 102|MB/s: 2343.53 → 2347.995 (+4.465, 0.191%)|—|none → none|阈值内/可能波动|

### modules (61)

|场景|样本|ns/op|B/op|allocs/op|最大 allocs/op|专项指标|预算|判定|结论|
|---|---|---|---|---|---|---|---|---|---|
|BenchmarkDocBlockPaint|6 → 6|9908.5 → 10058.5 (+150, 1.514%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkDocBlockScroll|6 → 6|9919 → 10074.5 (+155.5, 1.568%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkTableScroll|6 → 6|190783.5 → 192805 (+2021.5, 1.06%)|8601.5 → 8606.5 (+5, 0.058%)|231 → 231 (0, 0%)|231 → 231||—|none → none|阈值内/可能波动|
|BenchmarkTableKeyDown|6 → 6|374857.5 → 372389 (-2468.5, -0.659%)|21547 → 21541.5 (-5.5, -0.026%)|611 → 611 (0, 0%)|611 → 611||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/GitStatus/2000files|6 → 6|10757941.5 → 9434404 (-1323537.5, -12.303%)|105771.5 → 105807 (+35.5, 0.034%)|183 → 183.5 (+0.5, 0.273%)|194 → 194||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/GitDiff/2000lines|6 → 6|9520616 → 9191935 (-328681, -3.452%)|2027582 → 2027342.5 (-239.5, -0.012%)|12790 → 12787 (-3, -0.023%)|12799 → 12799||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/GitHistoryPage/100|6 → 6|8351559.5 → 8286608 (-64951.5, -0.778%)|118095.5 → 118464.5 (+369, 0.312%)|468 → 475 (+7, 1.496%)|474 → 478||—|none → none|分配峰值增加；需复核|
|BenchmarkCoreCommand/GitCommitFiles|6 → 6|4321174 → 3886795 (-434379, -10.052%)|1503.5 → 1550 (+46.5, 3.093%)|19 → 19 (0, 0%)|21 → 20||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/GitReferences/100|6 → 6|29714309.5 → 29133294.5 (-581015, -1.955%)|69455 → 69063.5 (-391.5, -0.564%)|241.5 → 240.5 (-1, -0.414%)|257 → 256||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/GitBlame/2000lines|6 → 6|41913139 → 38647027.5 (-3266111.5, -7.793%)|796530.5 → 795564 (-966.5, -0.121%)|39 → 35.5 (-3.5, -8.974%)|50 → 50||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/GitGraph/5000|6 → 6|20113873 → 20397552 (+283679, 1.41%)|12553944 → 12227837.5 (-326106.5, -2.598%)|49607.5 → 49602 (-5.5, -0.011%)|49649 → 49644||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/ListDirectories/2000files|6 → 6|10943187.5 → 11244861.5 (+301674, 2.757%)|877046 → 877064.5 (+18.5, 0.002%)|4231.5 → 4231.5 (0, 0%)|4239 → 4239||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/ReadFile/2000lines|6 → 6|196362 → 195351.5 (-1010.5, -0.515%)|95640.5 → 95620.5 (-20, -0.021%)|22 → 22 (0, 0%)|22 → 22||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/ProjectTreeRows/20000|6 → 6|8059795 → 7934752.5 (-125042.5, -1.551%)|6144050.5 → 6174970.5 (+30920, 0.503%)|120.5 → 122.5 (+2, 1.66%)|130 → 125||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/MarkdownEditPlan|6 → 6|7875.5 → 7699.5 (-176, -2.235%)|1657 → 1657 (0, 0%)|20 → 20 (0, 0%)|20 → 20||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/MarkdownOutline/500|6 → 6|2266699.5 → 2233632.5 (-33067, -1.459%)|598808.5 → 598640 (-168.5, -0.028%)|531 → 531 (0, 0%)|532 → 533||—|none → none|分配峰值增加；需复核|
|BenchmarkCoreCommand/ClassifyNavigationTarget|6 → 6|6849.5 → 6926 (+76.5, 1.117%)|1656.5 → 1656.5 (0, 0%)|18 → 18 (0, 0%)|18 → 18||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/HoverDoc|6 → 6|225424.5 → 225798.5 (+374, 0.166%)|93293.5 → 93307.5 (+14, 0.015%)|283.5 → 284 (+0.5, 0.176%)|284 → 284||—|none → none|阈值内/可能波动|
|BenchmarkCoreCommand/MergeCompletions/4000|6 → 6|323492.5 → 329639 (+6146.5, 1.9%)|221328 → 219254.5 (-2073.5, -0.937%)|37 → 36 (-1, -2.703%)|37 → 37||—|none → none|阈值内/可能波动|
|BenchmarkCoreToggleLineComment/100KiB|6 → 6|259921.5 → 260688.5 (+767, 0.295%)|243832.5 → 247735 (+3902.5, 1.6%)|15 → 15 (0, 0%)|15 → 15|MB/s: 394.005 → 392.845 (-1.16, -0.294%)|—|none → none|阈值内/可能波动|
|BenchmarkCoreToggleLineComment/1MiB|6 → 6|2646495 → 2662001.5 (+15506.5, 0.586%)|2651840 → 2531376 (-120464, -4.543%)|20 → 19 (-1, -5%)|21 → 19|MB/s: 396.22 → 393.905 (-2.315, -0.584%)|—|none → none|阈值内/可能波动|
|BenchmarkCoreToggleLineComment/8MiB|6 → 6|22995970 → 23094613.5 (+98643.5, 0.429%)|21470276 → 24621148.5 (+3150872.5, 14.676%)|21.5 → 25.5 (+4, 18.605%)|25 → 31|MB/s: 364.785 → 363.23 (-1.555, -0.426%)|—|none → none|分配峰值增加；需复核|
|BenchmarkOutputEncodingBridge/ascii/4096/text|6 → 6|2866885.5 → 2842558 (-24327.5, -0.849%)|1924136 → 1924110.5 (-25.5, -0.001%)|1523.5 → 1523 (-0.5, -0.033%)|1527 → 1525|MB/s: 91.46 → 92.24 (+0.78, 0.853%)|—|none → none|阈值内/可能波动|
|BenchmarkOutputEncodingBridge/ascii/4096/bytes|6 → 6|3421356 → 3366804.5 (-54551.5, -1.594%)|2634695 → 2633664.5 (-1030.5, -0.039%)|1661 → 1657.5 (-3.5, -0.211%)|1666 → 1661|MB/s: 76.635 → 77.875 (+1.24, 1.618%)|—|none → none|阈值内/可能波动|
|BenchmarkOutputEncodingBridge/ascii/32768/text|6 → 6|2564766.5 → 2537494 (-27272.5, -1.063%)|1992051.5 → 1992375 (+323.5, 0.016%)|243.5 → 244 (+0.5, 0.205%)|244 → 245|MB/s: 102.23 → 103.33 (+1.1, 1.076%)|—|none → none|分配峰值增加；需复核|
|BenchmarkOutputEncodingBridge/ascii/32768/bytes|6 → 6|3025378 → 2973672 (-51706, -1.709%)|2656677 → 2656267.5 (-409.5, -0.015%)|267 → 267 (0, 0%)|268 → 269|MB/s: 86.665 → 88.17 (+1.505, 1.737%)|—|none → none|分配峰值增加；需复核|
|BenchmarkOutputEncodingBridge/utf8/4096/text|6 → 6|3191704 → 3238594.5 (+46890.5, 1.469%)|1930917 → 1930879.5 (-37.5, -0.002%)|1514.5 → 1514.5 (0, 0%)|1515 → 1516|MB/s: 82.15 → 80.96 (-1.19, -1.449%)|—|none → none|分配峰值增加；需复核|
|BenchmarkOutputEncodingBridge/utf8/4096/bytes|6 → 6|3629427.5 → 3686758.5 (+57331, 1.58%)|2647298 → 2646991.5 (-306.5, -0.012%)|1650 → 1649.5 (-0.5, -0.03%)|1651 → 1650|MB/s: 72.24 → 71.12 (-1.12, -1.55%)|—|none → none|阈值内/可能波动|
|BenchmarkOutputEncodingBridge/utf8/32768/text|6 → 6|2867149 → 2891456.5 (+24307.5, 0.848%)|1988530 → 1989438.5 (+908.5, 0.046%)|243.5 → 243 (-0.5, -0.205%)|244 → 246|MB/s: 91.45 → 90.68 (-0.77, -0.842%)|—|none → none|分配峰值增加；需复核|
|BenchmarkOutputEncodingBridge/utf8/32768/bytes|6 → 6|3322469 → 3312580.5 (-9888.5, -0.298%)|2658132.5 → 2659525.5 (+1393, 0.052%)|268 → 269 (+1, 0.373%)|269 → 270|MB/s: 78.92 → 79.155 (+0.235, 0.298%)|—|none → none|分配峰值增加；需复核|
|BenchmarkOutputEncodingBridge/mixed-1pct-gbk/4096/bytes|6 → 6|3758447 → 3711685 (-46762, -1.244%)|2651613.5 → 2651592.5 (-21, -0.001%)|1648 → 1649 (+1, 0.061%)|1651 → 1651|MB/s: 69.755 → 70.635 (+0.88, 1.262%)|—|none → none|阈值内/可能波动|
|BenchmarkOutputEncodingBridge/mixed-1pct-gbk/32768/bytes|6 → 6|3369887.5 → 3296225.5 (-73662, -2.186%)|2657497.5 → 2660732 (+3234.5, 0.122%)|266 → 267 (+1, 0.376%)|267 → 272|MB/s: 77.795 → 79.53 (+1.735, 2.23%)|—|none → none|分配峰值增加；需复核|
|BenchmarkOutputEncodingBridge/gbk/4096/bytes|6 → 6|3944536.5 → 3929149.5 (-15387, -0.39%)|2693942 → 2693807 (-135, -0.005%)|1656.5 → 1657.5 (+1, 0.06%)|1660 → 1659|MB/s: 66.475 → 66.735 (+0.26, 0.391%)|—|none → none|阈值内/可能波动|
|BenchmarkOutputEncodingBridge/gbk/32768/bytes|6 → 6|3573079.5 → 3548380 (-24699.5, -0.691%)|2666280.5 → 2657258.5 (-9022, -0.338%)|268 → 265 (-3, -1.119%)|271 → 266|MB/s: 73.385 → 73.895 (+0.51, 0.695%)|—|none → none|阈值内/可能波动|
|BenchmarkRankNamesMarketplace1000|6 → 6|2431956.5 → 2248984.5 (-182972, -7.524%)|371250.5 → 370425 (-825.5, -0.222%)|30 → 30.5 (+0.5, 1.667%)|32 → 32||—|none → none|阈值内/可能波动|
|BenchmarkEverywhereSearchIndex/warm|6 → 6|5305289 → 5321226 (+15937, 0.3%)|40936 → 40938 (+2, 0.005%)|136 → 136 (0, 0%)|136 → 136||—|none → none|阈值内/可能波动|
|BenchmarkEverywhereSearchIndex/rebuild|6 → 6|14627871 → 14251646.5 (-376224.5, -2.572%)|41856.5 → 42079 (+222.5, 0.532%)|150 → 152 (+2, 1.333%)|152 → 152||—|none → none|阈值内/可能波动|
|BenchmarkWorkspaceSearchIndex/warm|6 → 6|5803597.5 → 5838252 (+34654.5, 0.597%)|141149.5 → 141044.5 (-105, -0.074%)|347 → 346 (-1, -0.288%)|347 → 347||—|none → none|阈值内/可能波动|
|BenchmarkWorkspaceSearchIndex/rebuild|6 → 6|37029882 → 36157187.5 (-872694.5, -2.357%)|142396 → 142278.5 (-117.5, -0.083%)|365 → 364.5 (-0.5, -0.137%)|375 → 375||—|none → none|阈值内/可能波动|
|BenchmarkTokenizeJava|6 → 6|617056 → 616146.5 (-909.5, -0.147%)|9644 → 9619.5 (-24.5, -0.254%)|116.5 → 116 (-0.5, -0.429%)|120 → 121|ns/line: 6361.5 → 6352 (-9.5, -0.149%)|—|none → none|分配峰值增加；需复核|
|BenchmarkHighlighterLine|6 → 6|14.985 → 15.41 (+0.425, 2.836%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkHighlighterTypeLetter|6 → 6|221599 → 220668 (-931, -0.42%)|5002 → 5000.5 (-1.5, -0.03%)|58 → 58 (0, 0%)|58 → 58||—|none → none|阈值内/可能波动|
|BenchmarkHighlighterKeystroke|6 → 6|1122 → 1122.5 (+0.5, 0.045%)|1824 → 1824 (0, 0%)|6 → 6 (0, 0%)|6 → 6||—|none → none|阈值内/可能波动|
|BenchmarkSettingsInstalledIconReopen|6 → 6|566373.5 → 583809 (+17435.5, 3.078%)|2919700.5 → 2919782 (+81.5, 0.003%)|128 → 128 (0, 0%)|128 → 128|icon-reads/op: 0 → 0 (0, n/a)|—|none → none|阈值内/可能波动|
|BenchmarkSettingsPagePaint/general|6 → 6|79683.5 → 81465 (+1781.5, 2.236%)|722.5 → 729.5 (+7, 0.969%)|6 → 6 (0, 0%)|6 → 6||—|none → none|阈值内/可能波动|
|BenchmarkSettingsPagePaint/editor|6 → 6|107794.5 → 107426.5 (-368, -0.341%)|1119 → 1112 (-7, -0.626%)|7 → 7 (0, 0%)|7 → 7||—|none → none|阈值内/可能波动|
|BenchmarkSettingsPagePaint/fonts|6 → 6|142070 → 141342.5 (-727.5, -0.512%)|10443.5 → 10437 (-6.5, -0.062%)|144 → 144 (0, 0%)|144 → 144||—|none → none|阈值内/可能波动|
|BenchmarkSettingsPagePaint/keymap|6 → 6|195644.5 → 191171.5 (-4473, -2.286%)|24260 → 24260 (0, 0%)|232 → 232 (0, 0%)|232 → 232||—|none → none|阈值内/可能波动|
|BenchmarkSettingsPagePaint/plugins|6 → 6|191248.5 → 183575 (-7673.5, -4.012%)|48021 → 48021 (0, 0%)|68 → 68 (0, 0%)|68 → 68||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeView/Open/inside/2000rows|6 → 6|3767582.5 → 3730220.5 (-37362, -0.992%)|305218 → 305238.5 (+20.5, 0.007%)|862 → 862.5 (+0.5, 0.058%)|863 → 863||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeView/Paint/inside/2000rows|6 → 6|76095 → 76397.5 (+302.5, 0.398%)|20469.5 → 20469.5 (0, 0%)|455 → 455 (0, 0%)|455 → 455||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeView/Scroll/inside/2000rows|6 → 6|123200.5 → 121654 (-1546.5, -1.255%)|31222.5 → 31124 (-98.5, -0.315%)|718 → 716 (-2, -0.279%)|727 → 726||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeView/Key/inside/2000rows|6 → 6|106640.5 → 107054.5 (+414, 0.388%)|260668 → 260664.5 (-3.5, -0.001%)|484 → 484 (0, 0%)|485 → 485||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeView/Open/process/2000rows|6 → 6|10827894 → 10579679.5 (-248214.5, -2.292%)|567954 → 568122.5 (+168.5, 0.03%)|1501.5 → 1502 (+0.5, 0.033%)|1505 → 1510||—|none → none|分配峰值增加；需复核|
|BenchmarkPluginNativeView/Paint/process/2000rows|6 → 6|85615 → 85173.5 (-441.5, -0.516%)|22537 → 22537 (0, 0%)|460 → 460 (0, 0%)|460 → 460||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeView/Scroll/process/2000rows|6 → 6|225665 → 220354 (-5311, -2.353%)|59664.5 → 57633 (-2031.5, -3.405%)|989.5 → 960.5 (-29, -2.931%)|999 → 998||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeView/Key/process/2000rows|6 → 6|283072.5 → 283185 (+112.5, 0.04%)|295521 → 295521.5 (+0.5, 0%)|935 → 935 (0, 0%)|935 → 935||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeControls/Tree/inside|6 → 6|56030 → 55653.5 (-376.5, -0.672%)|71570.5 → 71572 (+1.5, 0.002%)|169 → 169 (0, 0%)|169 → 169||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeControls/Tree/process|6 → 6|95428.5 → 95404 (-24.5, -0.026%)|74085 → 74087 (+2, 0.003%)|183 → 183 (0, 0%)|183 → 183||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeControls/Table/inside|6 → 6|65988.5 → 66152.5 (+164, 0.249%)|93012.5 → 93013.5 (+1, 0.001%)|360 → 360 (0, 0%)|360 → 360||—|none → none|阈值内/可能波动|
|BenchmarkPluginNativeControls/Table/process|6 → 6|109904 → 109763 (-141, -0.128%)|94762 → 94758.5 (-3.5, -0.004%)|341 → 341 (0, 0%)|341 → 341||—|none → none|阈值内/可能波动|

### agentManager (5)

|场景|样本|ns/op|B/op|allocs/op|最大 allocs/op|专项指标|预算|判定|结论|
|---|---|---|---|---|---|---|---|---|---|
|BenchmarkAIWindowPagePaint/sessions|6 → 6|562903.5 → 559322.5 (-3581, -0.636%)|523096 → 523096 (0, 0%)|6142 → 6142 (0, 0%)|6142 → 6142||—|none → none|阈值内/可能波动|
|BenchmarkAIWindowPagePaint/library|6 → 6|162607.5 → 163146 (+538.5, 0.331%)|5112 → 5112 (0, 0%)|48 → 48 (0, 0%)|48 → 48||—|none → none|阈值内/可能波动|
|BenchmarkAIWindowPagePaint/usage|6 → 6|334260 → 330673 (-3587, -1.073%)|21016 → 21016 (0, 0%)|393 → 393 (0, 0%)|393 → 393||—|none → none|阈值内/可能波动|
|BenchmarkAIWindowPagePaint/agents|6 → 6|164560.5 → 164078.5 (-482, -0.293%)|27336 → 27336 (0, 0%)|121 → 121 (0, 0%)|121 → 121||—|none → none|阈值内/可能波动|
|BenchmarkAIWindowPagePaint/providers|6 → 6|134401.5 → 134608 (+206.5, 0.154%)|6500 → 6500 (0, 0%)|78 → 78 (0, 0%)|78 → 78||—|none → none|阈值内/可能波动|

### terminal (30)

|场景|样本|ns/op|B/op|allocs/op|最大 allocs/op|专项指标|预算|判定|结论|
|---|---|---|---|---|---|---|---|---|---|
|BenchmarkWritePlainText|6 → 6|142362.5 → 143409 (+1046.5, 0.735%)|743.5 → 748 (+4.5, 0.605%)|5 → 6 (+1, 20%)|7 → 7|cpu-MB/s: 716.35 → 711.3 (-5.05, -0.705%); cpu-ns/op: 142388.5 → 143397.5 (+1009, 0.709%)|—|none → none|阈值内/可能波动|
|BenchmarkWriteColoredText|6 → 6|477092 → 487457 (+10365, 2.173%)|2319.5 → 2369.5 (+50, 2.156%)|19.5 → 20 (+0.5, 2.564%)|20 → 20|cpu-MB/s: 251.45 → 246.15 (-5.3, -2.108%); cpu-ns/op: 477179.5 → 487551 (+10371.5, 2.174%)|—|none → none|阈值内/可能波动|
|BenchmarkWriteCJKText|6 → 6|696080 → 691909 (-4171, -0.599%)|3844.5 → 3839 (-5.5, -0.143%)|29 → 29 (0, 0%)|29 → 29|cpu-MB/s: 282.9 → 284.7 (+1.8, 0.636%); cpu-ns/op: 696356.5 → 692021.5 (-4335, -0.623%)|—|none → none|阈值内/可能波动|
|BenchmarkWriteScrollback|6 → 6|887992.5 → 893300 (+5307.5, 0.598%)|2784 → 2810 (+26, 0.934%)|59 → 59 (0, 0%)|59 → 61|cpu-MB/s: 145.1 → 144.25 (-0.85, -0.586%); cpu-ns/op: 888189 → 893395 (+5206, 0.586%)|—|none → none|分配峰值增加；需复核|
|BenchmarkWriteScrollbackWide|6 → 6|3483260 → 3405030 (-78230, -2.246%)|21011 → 21010 (-1, -0.005%)|158 → 158 (0, 0%)|166 → 158|cpu-MB/s: 694.45 → 710.2 (+15.75, 2.268%); cpu-ns/op: 3484934.5 → 3407384.5 (-77550, -2.225%)|—|none → none|阈值内/可能波动|
|BenchmarkWriteFullScreenRedraw|6 → 6|8113.5 → 8091 (-22.5, -0.277%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0|cpu-MB/s: 309.75 → 310.65 (+0.9, 0.291%); cpu-ns/op: 8117 → 8092 (-25, -0.308%)|—|none → none|阈值内/可能波动|
|BenchmarkWriteFullScreenRedrawStamped|6 → 6|8066 → 8093 (+27, 0.335%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0|cpu-MB/s: 311.7 → 310.6 (-1.1, -0.353%); cpu-ns/op: 8066 → 8094.5 (+28.5, 0.353%)|—|none → none|阈值内/可能波动|
|BenchmarkRow|6 → 6|442.15 → 436.65 (-5.5, -1.244%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkOSC52ClipboardWrite|6 → 6|85.84 → 84.855 (-0.985, -1.147%)|16 → 16 (0, 0%)|1 → 1 (0, 0%)|1 → 1||—|none → none|阈值内/可能波动|
|BenchmarkLogicalLineNumbersLargeScrollback/live|6 → 6|45.58 → 45.01 (-0.57, -1.251%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkLogicalLineNumbersLargeScrollback/scrolled|6 → 6|43.565 → 43.575 (+0.01, 0.023%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkDecodeImage/png/1024|6 → 6|7371576 → 7349746 (-21830, -0.296%)|8450400 → 8450400 (0, 0%)|23 → 23 (0, 0%)|23 → 23|MB/s: 2.93 → 2.935 (+0.005, 0.171%)|—|none → none|阈值内/可能波动|
|BenchmarkDecodeImage/png/2048|6 → 6|29894717.5 → 29583678.5 (-311039, -1.04%)|33622880 → 33622880 (0, 0%)|23 → 23 (0, 0%)|23 → 23|MB/s: 2.76 → 2.785 (+0.025, 0.906%)|—|none → none|阈值内/可能波动|
|BenchmarkDecodeImage/jpeg/1024|6 → 6|10567182.5 → 10551624.5 (-15558, -0.147%)|5803040 → 5803040 (0, 0%)|12 → 12 (0, 0%)|12 → 12|MB/s: 32.475 → 32.52 (+0.045, 0.139%)|—|none → none|阈值内/可能波动|
|BenchmarkDecodeImage/jpeg/2048|6 → 6|42261625 → 41750391.5 (-511233.5, -1.21%)|23104571 → 23104560 (-11, 0%)|13 → 13 (0, 0%)|13 → 13|MB/s: 32.44 → 32.835 (+0.395, 1.218%)|—|none → none|阈值内/可能波动|
|BenchmarkImagesUnused|6 → 6|1.585 → 1.613 (+0.028, 1.767%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkEncodeKittyKey|6 → 6|42.025 → 41.305 (-0.72, -1.713%)|32 → 32 (0, 0%)|3 → 3 (0, 0%)|3 → 3||—|none → none|阈值内/可能波动|
|BenchmarkLinksAtScrollback|6 → 6|49.955 → 50.29 (+0.335, 0.671%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkLinksScrollback|6 → 6|1451681 → 1416924.5 (-34756.5, -2.394%)|4480184.5 → 4480193 (+8.5, 0%)|5000 → 5000 (0, 0%)|5000 → 5000||—|none → none|阈值内/可能波动|
|BenchmarkLinksScrollbackOneMatch|6 → 6|1445112.5 → 1418312.5 (-26800, -1.855%)|4480244.5 → 4480258.5 (+14, 0%)|5001 → 5001 (0, 0%)|5001 → 5001||—|none → none|阈值内/可能波动|
|BenchmarkLinksResultLimit|6 → 6|4392.5 → 4440.5 (+48, 1.093%)|1024 → 1024 (0, 0%)|16 → 16 (0, 0%)|16 → 16||—|none → none|阈值内/可能波动|
|BenchmarkLinksOSC8Scrollback|6 → 6|632.05 → 640.4 (+8.35, 1.321%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkAppendMouse|6 → 6|13.78 → 14.175 (+0.395, 2.866%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkFillHistory|6 → 6|1854086.5 → 1924161.5 (+70075, 3.779%)|2660608 → 2660610.5 (+2.5, 0%)|20166 → 20166 (0, 0%)|20166 → 20166||—|none → none|阈值内/可能波动|
|BenchmarkResizeHistory|6 → 6|1855838 → 1822510.5 (-33327.5, -1.796%)|2645816.5 → 2646151.5 (+335, 0.013%)|15257.5 → 15272 (+14.5, 0.095%)|15275 → 15272||—|none → none|阈值内/可能波动|
|BenchmarkSearchScrollback|6 → 6|1102484.5 → 1100415 (-2069.5, -0.188%)|276 → 276 (0, 0%)|2 → 2 (0, 0%)|2 → 2||—|none → none|阈值内/可能波动|
|BenchmarkSelectedText|6 → 6|10820.5 → 10894 (+73.5, 0.679%)|4864 → 4864 (0, 0%)|1 → 1 (0, 0%)|1 → 1||—|none → none|阈值内/可能波动|
|BenchmarkWordBounds/default|6 → 6|69.67 → 70.295 (+0.625, 0.897%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkWordBounds/custom|6 → 6|54.285 → 52.285 (-2, -3.684%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
|BenchmarkWidth|6 → 6|49.455 → 49.095 (-0.36, -0.728%)|0 → 0 (0, n/a)|0 → 0 (0, n/a)|0 → 0||—|none → none|阈值内/可能波动|
