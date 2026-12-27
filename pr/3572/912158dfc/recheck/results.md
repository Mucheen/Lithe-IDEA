# 性能复测

本次在同一台 Apple M5 上先测改动版，再测主线。每项六轮，保留初测规模和预算。复测覆盖两份报告标记的基准组，按原脚本的阈值和样本分布重新判断。

初测标记 69 项，所在分组共复测 156 项。同一指标在两次对比均超过变化阈值的有 2 项。单次分配峰值单列。复测的确定性失败共 0 项。

主线 0ce32d810cfb4fc6c4966539fc8aa50c4c64b20e，改动 912158dfc217e1dd70ef3748fdb880dd29148122。

[head/editor.txt](head/editor.txt) · [head/workbench.txt](head/workbench.txt) · [head/special.txt](head/special.txt) · [head/encoding.txt](head/encoding.txt) · [head/modules.txt](head/modules.txt) · [head/terminal.txt](head/terminal.txt) · [base/editor.txt](base/editor.txt) · [base/workbench.txt](base/workbench.txt) · [base/special.txt](base/special.txt) · [base/encoding.txt](base/encoding.txt) · [base/modules.txt](base/modules.txt) · [base/terminal.txt](base/terminal.txt)

|场景|初测|复测|复测 ns/op|复测 allocs/op|重复增长指标|
|---|---|---|---|---|---|
|BenchmarkEditorRopeLineStart/go/100KiB|阈值内/可能波动|阈值内/可能波动|254.9 → 249|0 → 0|—|
|BenchmarkEditorRopeLineStart/go/10MiB|阈值内/可能波动|阈值内/可能波动|320.29999999999995 → 317.9|0 → 0|—|
|BenchmarkEditorRopeBytes/go/100KiB|阈值内/可能波动|阈值内/可能波动|3719.5 → 3794|1 → 1|—|
|BenchmarkEditorRopeBytes/go/10MiB|明显变慢；需复核|阈值内/可能波动|324248 → 321971.5|1 → 1|—|
|BenchmarkEditorSyntaxTypeInLine/go/100KiB|阈值内/可能波动|阈值内/可能波动|2275.5 → 2277.5|6 → 6|—|
|BenchmarkEditorSyntaxTypeInLine/go/10MiB|阈值内/可能波动|阈值内/可能波动|2270.5 → 2267.5|10 → 10|—|
|BenchmarkEditorSyntaxTypeInLine/java/100KiB|阈值内/可能波动|阈值内/可能波动|2008.5 → 2009.5|6 → 6|—|
|BenchmarkEditorSyntaxTypeInLine/java/10MiB|阈值内/可能波动|阈值内/可能波动|2109.5 → 2138|10 → 10|—|
|BenchmarkEditorSyntaxTypeInLine/markdown/100KiB|阈值内/可能波动|阈值内/可能波动|2034 → 2036.5|6 → 6|—|
|BenchmarkEditorSyntaxTypeInLine/markdown/10MiB|阈值内/可能波动|阈值内/可能波动|2110 → 2123|10 → 10|—|
|BenchmarkEditorViewFrameJitter/idle|worst-ns 增长；需复核|阈值内/可能波动|9964 → 9923|0 → 0|—|
|BenchmarkEditorViewFrameJitter/busy|worst-ns 增长；需复核|阈值内/可能波动|10081 → 10073.5|0 → 0|—|
|BenchmarkEditorViewPacedFrames/open-wrap/100KiB|分配峰值增加；需复核|分配峰值增加；需复核|242845063 → 243044229.5|3042 → 3038|—|
|BenchmarkEditorViewPacedFrames/open-wrap/10MiB|分配峰值增加；需复核|阈值内/可能波动|242657937 → 243567250.5|3719 → 3718.5|—|
|BenchmarkEditorViewPacedFrames/scroll/100KiB|阈值内/可能波动|阈值内/可能波动|993083041.5 → 993212833|10017 → 10018.5|—|
|BenchmarkEditorViewPacedFrames/scroll/10MiB|分配峰值增加；需复核|分配峰值增加；需复核|992783478.5 → 993548375|1215 → 1215.5|—|
|BenchmarkEditorViewMemory/go/100KiB|内存未见明显增长|内存未见明显增长|1470605 → 1477227|623 → 623|—|
|BenchmarkEditorViewMemory/go/10MiB|内存未见明显增长|内存未见明显增长|6473073.5 → 6499112|6460 → 6460|—|
|BenchmarkEditorViewMemory/json/100KiB|内存未见明显增长|内存未见明显增长|1457191 → 1456847.5|623 → 623|—|
|BenchmarkEditorViewMemory/json/10MiB|内存未见明显增长|内存未见明显增长|13543519.5 → 13546109.5|6389 → 6389|—|
|BenchmarkEditorViewMemory/markdown/100KiB|内存未见明显增长|内存未见明显增长|1430914 → 1443039.5|630 → 630|—|
|BenchmarkEditorViewMemory/markdown/10MiB|内存未见明显增长|内存未见明显增长|4862242 → 4862073|6552 → 6552|—|
|BenchmarkEditorViewMemory/mixed/100KiB|内存未见明显增长|内存未见明显增长|1435852 → 1446499|626 → 626|—|
|BenchmarkEditorViewMemory/mixed/10MiB|内存未见明显增长|内存未见明显增长|4880246 → 4962535|6561 → 6561|—|
|BenchmarkEditorViewMemory/history-typing-minimap-off/100KiB|内存未见明显增长|内存未见明显增长|7195921 → 7207614|2792 → 2792|—|
|BenchmarkEditorViewMemory/history-typing-minimap-on/100KiB|内存未见明显增长|内存未见明显增长|63410020.5 → 63208047|2810 → 2810|—|
|BenchmarkEditorViewMemory/history-replace-minimap-off/100KiB|内存未见明显增长|内存未见明显增长|2840467 → 2818587.5|1230 → 1230|—|
|BenchmarkEditorViewMemory/history-replace-minimap-on/100KiB|已有超预算|已有超预算|4875726 → 4868788|1263 → 1263|—|
|BenchmarkEditorViewMemory/history-branch-minimap-off/100KiB|内存未见明显增长|内存未见明显增长|2537522.5 → 2529369.5|953 → 953|—|
|BenchmarkEditorViewMemory/history-branch-minimap-on/100KiB|内存未见明显增长|内存未见明显增长|4147274 → 4168258.5|984 → 984|—|
|BenchmarkEditorViewMemory/history-undo-redo-minimap-off/100KiB|内存未见明显增长|内存未见明显增长|2556305.5 → 2561899.5|936 → 936|—|
|BenchmarkEditorViewMemory/history-undo-redo-minimap-on/100KiB|内存未见明显增长|内存未见明显增长|4387412.5 → 4395946|969 → 969|—|
|BenchmarkEditorViewMemory/history-close-multiple-minimap-off/100KiB|内存未见明显增长|内存未见明显增长|3735359 → 3749766.5|2286 → 2286|—|
|BenchmarkEditorViewMemory/history-close-multiple-minimap-on/100KiB|已有超预算|已有超预算|5956137.5 → 5977372|2349 → 2349|—|
|BenchmarkEditorViewMemory/history-typing-minimap-off/10MiB|内存未见明显增长|内存未见明显增长|13400681 → 13426440|9714 → 9714|—|
|BenchmarkEditorViewMemory/history-typing-minimap-on/10MiB|内存未见明显增长|内存未见明显增长|67934027.5 → 67751632|9732 → 9732|—|
|BenchmarkEditorViewMemory/history-replace-minimap-off/10MiB|已有超预算|已有超预算|89266763.5 → 86321861.5|53683 → 53683|—|
|BenchmarkEditorViewMemory/history-replace-minimap-on/10MiB|已有超预算|已有超预算|90158361 → 88207479|53716 → 53716|—|
|BenchmarkEditorViewMemory/history-branch-minimap-off/10MiB|已有超预算|已有超预算|48511787.5 → 47142808|30111 → 30111|—|
|BenchmarkEditorViewMemory/history-branch-minimap-on/10MiB|已有超预算|已有超预算；分配峰值增加；需复核|49687950 → 48913025|30142 → 30142|—|
|BenchmarkEditorViewMemory/history-undo-redo-minimap-off/10MiB|已有超预算|已有超预算；分配峰值增加；需复核|49363266.5 → 48060162.5|30086 → 30086|—|
|BenchmarkEditorViewMemory/history-undo-redo-minimap-on/10MiB|已有超预算|已有超预算|50964578 → 50183197.5|30119 → 30119|—|
|BenchmarkEditorViewMemory/history-close-multiple-minimap-off/10MiB|已有超预算；分配峰值增加；需复核|已有超预算|81264194.5 → 79292423.5|54792 → 54780|—|
|BenchmarkEditorViewMemory/history-close-multiple-minimap-on/10MiB|已有超预算|已有超预算；分配峰值增加；需复核|82349535 → 80995076.5|54843 → 54843|—|
|BenchmarkEditorViewWrapSettle/100KiB|分配峰值增加；需复核|分配峰值增加；需复核|252670 → 250762|626 → 627|—|
|BenchmarkEditorViewWrapSettle/10MiB|阈值内/可能波动|分配峰值增加；需复核|17872258 → 17949980.5|2196 → 2195.5|—|
|BenchmarkEditorViewWorstFrame/open-wrap/100KiB|p99-ns 增长；需复核|阈值内/可能波动|301018 → 306841.5|627 → 628|—|
|BenchmarkEditorViewWorstFrame/open-wrap/10MiB|p99-ns, worst-ns 增长；需复核|阈值内/可能波动|2547472 → 2557849.5|616 → 616|—|
|BenchmarkEditorViewWorstFrame/resize-wrap/100KiB|阈值内/可能波动|阈值内/可能波动|148548 → 149626|30 → 30|—|
|BenchmarkEditorViewWorstFrame/resize-wrap/10MiB|worst-ns 增长；需复核|阈值内/可能波动|38858 → 38990.5|30 → 30|—|
|BenchmarkEditorViewWorstFrame/jump-wrap/100KiB|allocs/op 增长；分配峰值增加；需复核|阈值内/可能波动|40514 → 41142|79 → 79.5|—|
|BenchmarkEditorViewWorstFrame/jump-wrap/10MiB|阈值内/可能波动|阈值内/可能波动|37194.5 → 36978.5|70 → 69|—|
|BenchmarkEditorViewWorstFrame/jump/100KiB|阈值内/可能波动|阈值内/可能波动|36876.5 → 37544|15 → 15|—|
|BenchmarkEditorViewWorstFrame/jump/10MiB|worst-ns 增长；需复核|阈值内/可能波动|28443.5 → 28624|14 → 14|—|
|BenchmarkEditorViewWorstFrame/fold/100KiB|阈值内/可能波动|阈值内/可能波动|34513.5 → 35090|40 → 40|—|
|BenchmarkEditorViewWorstFrame/fold/10MiB|阈值内/可能波动|分配峰值增加；需复核|26067 → 26030|30 → 30|—|
|BenchmarkWorkbenchOpenProject/tree/1000files|分配峰值增加；需复核|明显变慢；分配峰值增加；需复核|11896148 → 14739227.5|1900 → 1949.5|—|
|BenchmarkWorkbenchOpenProject/tree/20000files|分配峰值增加；需复核|阈值内/可能波动|12530927.5 → 12141830.5|1796 → 1728|—|
|BenchmarkWorkbenchTreeExpand/folder100/1000rows|分配峰值增加；需复核|分配峰值增加；需复核|1284157.5 → 1278654|675.5 → 679|—|
|BenchmarkWorkbenchTreeExpand/folder100/20000rows|阈值内/可能波动|分配峰值增加；需复核|1294600 → 1321284|1001 → 1009|—|
|BenchmarkWorkbenchTreeSelect/click/1000rows|分配峰值增加；需复核|B/op, allocs/op 增长；需复核|1405772.5 → 1617885.5|696.5 → 733.5|—|
|BenchmarkWorkbenchTreeSelect/click/20000rows|阈值内/可能波动|阈值内/可能波动|1709115.5 → 1617554|1132 → 1102|—|
|BenchmarkWorkbenchTreeScroll/wheel/1000rows|阈值内/可能波动|阈值内/可能波动|254282 → 261828|87 → 88|—|
|BenchmarkWorkbenchTreeScroll/wheel/20000rows|分配峰值增加；需复核|阈值内/可能波动|257008.5 → 260871|150.5 → 150|—|
|BenchmarkWorkbenchSearch/warm/1000files|allocs/op 增长；分配峰值增加；需复核|阈值内/可能波动|9661329 → 9740665|322 → 317|—|
|BenchmarkWorkbenchSearch/cold/1000files|allocs/op 增长；分配峰值增加；需复核|阈值内/可能波动|15133612.5 → 15127568|348 → 343|—|
|BenchmarkWorkbenchSearch/warm/20000files|已有超预算；分配峰值增加；需复核|已有超预算；分配峰值增加；需复核|52780167 → 52846812.5|615 → 625|—|
|BenchmarkWorkbenchSearch/cold/20000files|阈值内/可能波动|allocs/op 增长；分配峰值增加；需复核|165214552 → 171015781|625 → 631.5|—|
|BenchmarkWorkbenchOutputAppend/line/0lines|阈值内/可能波动|allocs/op 增长；分配峰值增加；需复核|211870.5 → 215182.5|108 → 110|—|
|BenchmarkWorkbenchOutputAppend/line/4000lines|阈值内/可能波动|allocs/op 增长；分配峰值增加；需复核|226549.5 → 229219|134 → 137|—|
|BenchmarkWorkbenchOutputAppend/64KiB/0lines|阈值内/可能波动|阈值内/可能波动|1736805.5 → 1731473.5|2896 → 2898|—|
|BenchmarkWorkbenchOutputAppend/64KiB/4000lines|分配峰值增加；需复核|分配峰值增加；需复核|1730172 → 1731275.5|2882.5 → 2885|—|
|BenchmarkWorkbenchType/plain/100KiB|allocs/op 增长；分配峰值增加；需复核|分配峰值增加；需复核|669450.5 → 670708|151 → 156|—|
|BenchmarkWorkbenchType/plain/10MiB|分配峰值增加；需复核|阈值内/可能波动|644788.5 → 660951.5|138 → 142.5|—|
|BenchmarkWorkbenchType/breakpoint/100KiB|分配峰值增加；需复核|allocs/op 增长；需复核|643346 → 668164.5|152.5 → 157.5|—|
|BenchmarkWorkbenchType/breakpoint/10MiB|阈值内/可能波动|B/op, allocs/op 增长；分配峰值增加；需复核|639609 → 657155|138.5 → 141|—|
|BenchmarkWorkbenchType/breakpointBelow/100KiB|allocs/op 增长；分配峰值增加；需复核|阈值内/可能波动|676226.5 → 681532.5|184.5 → 183|—|
|BenchmarkWorkbenchType/breakpointBelow/10MiB|分配峰值增加；需复核|阈值内/可能波动|674956 → 670999|171 → 168|—|
|BenchmarkWorkbenchType/breakpointEnd/100KiB|阈值内/可能波动|分配峰值增加；需复核|674022.5 → 678967|183 → 183.5|—|
|BenchmarkWorkbenchType/breakpointEnd/10MiB|阈值内/可能波动|分配峰值增加；需复核|674719.5 → 682326.5|170 → 170|—|
|BenchmarkWorkbenchTypeLayers/window/100KiB|分配峰值增加；需复核|分配峰值增加；需复核|60356.5 → 59485|58 → 48|—|
|BenchmarkWorkbenchTypeLayers/window/10MiB|阈值内/可能波动|明显变慢；p95-ns 增长；分配峰值增加；需复核|42260 → 49187|23 → 24|—|
|BenchmarkWorkbenchTypeLayers/workbench/100KiB|分配峰值增加；需复核|B/op, allocs/op, p95-ns 增长；分配峰值增加；需复核|650210 → 710521|151.5 → 161.5|—|
|BenchmarkWorkbenchTypeLayers/workbench/10MiB|分配峰值增加；需复核|B/op, allocs/op, p95-ns 增长；分配峰值增加；需复核|639205.5 → 702169.5|136 → 139|—|
|BenchmarkWorkbenchTypeLayers/console/100KiB|阈值内/可能波动|分配峰值增加；需复核|656513 → 681719.5|261 → 266|—|
|BenchmarkWorkbenchTypeLayers/console/10MiB|分配峰值增加；需复核|allocs/op 增长；分配峰值增加；需复核|641741 → 669183.5|249.5 → 254|—|
|BenchmarkWorkbenchTypeLayers/output/100KiB|分配峰值增加；需复核|阈值内/可能波动|692680.5 → 694878|299.5 → 296|—|
|BenchmarkWorkbenchTypeLayers/output/10MiB|分配峰值增加；需复核|分配峰值增加；需复核|660257 → 697233.5|278.5 → 285|—|
|BenchmarkProjectTreeFirstExpand500|分配峰值增加；需复核|分配峰值增加；需复核|5090700.5 → 5233529|3926.5 → 3954|—|
|BenchmarkGitLogAppend100/Projection/1000|分配峰值增加；需复核|分配峰值增加；需复核|4663081 → 4822615|12064.5 → 12064.5|—|
|BenchmarkGitLogAppend100/Page/1000|阈值内/可能波动|分配峰值增加；需复核|4839094 → 5032335.5|12252.5 → 12255.5|—|
|BenchmarkGitLogAppend100/Projection/5000|阈值内/可能波动|分配峰值增加；需复核|22149360.5 → 23167905.5|55724.5 → 55722.5|—|
|BenchmarkGitLogAppend100/Page/5000|publish-ns/op 增长；分配峰值增加；需复核|B/op 增长；分配峰值增加；需复核|22484444 → 23258109|55814.5 → 55824.5|—|
|BenchmarkGitLogAppend100/Projection/10000|阈值内/可能波动|阈值内/可能波动|43392304.5 → 45433133.5|110351 → 110347|—|
|BenchmarkGitLogAppend100/Page/10000|publish-ns/op 增长；需复核|publish-ns/op 增长；需复核|45353921 → 46813171|110482.5 → 110474|publish-ns/op|
|BenchmarkLargeDocumentWindow/wheel/10MiB|分配峰值增加；需复核|阈值内/可能波动|404694.5 → 490447|92 → 111|—|
|BenchmarkLargeDocumentWindow/fling/10MiB|阈值内/可能波动|阈值内/可能波动|974096.5 → 983837|171 → 171|—|
|BenchmarkMarkdownEditing/selection/5actions|分配峰值增加；需复核|阈值内/可能波动|645345 → 652818|252 → 252.5|—|
|BenchmarkMarkdownEditing/slashInput/6headings|阈值内/可能波动|分配峰值增加；需复核|692317.5 → 688148|276 → 276|—|
|BenchmarkMarkdownEditing/slashPaint/13items|阈值内/可能波动|阈值内/可能波动|245306.5 → 246310.5|73 → 73|—|
|BenchmarkChromeEditorScroll/default|B/op, allocs/op 增长；分配峰值增加；需复核|阈值内/可能波动|367625 → 380693|76.5 → 77|—|
|BenchmarkChromeEditorScroll/rebound|阈值内/可能波动|阈值内/可能波动|369830 → 381530.5|75.5 → 77.5|—|
|BenchmarkLargeDocumentEncoding/read/gbk/64MiB|分配峰值增加；需复核|阈值内/可能波动|334734333.5 → 337752583|40132 → 40135.5|—|
|BenchmarkLargeDocumentEncoding/firstFrame/gbk/64MiB|分配峰值增加；需复核|分配峰值增加；需复核|344641021 → 353994353.5|48302 → 48835.5|—|
|BenchmarkLargeDocumentEncoding/write/gbk/64MiB|分配峰值增加；需复核|分配峰值增加；需复核|1439643958.5 → 1467531604|1452 → 1447|—|
|BenchmarkLargeDocumentEncoding/read/utf-16le/64MiB|分配峰值增加；需复核|阈值内/可能波动|412735625 → 440600229.5|41295.5 → 41297|—|
|BenchmarkLargeDocumentEncoding/firstFrame/utf-16le/64MiB|分配峰值增加；需复核|分配峰值增加；需复核|425187708.5 → 435715208.5|49860 → 49694|—|
|BenchmarkLargeDocumentEncoding/write/utf-16le/64MiB|阈值内/可能波动|阈值内/可能波动|477772604 → 483403500.5|1462 → 1457.5|—|
|BenchmarkLargeDocumentEncoding/read/utf-8-bom/64MiB|明显变慢；需复核|阈值内/可能波动|66623125 → 71727729|38770 → 38755.5|—|
|BenchmarkLargeDocumentEncoding/firstFrame/utf-8-bom/64MiB|分配峰值增加；需复核|分配峰值增加；需复核|85208146.5 → 87456791.5|45562 → 45744|—|
|BenchmarkLargeDocumentEncoding/write/utf-8-bom/64MiB|阈值内/可能波动|阈值内/可能波动|28582542 → 28910500.5|99 → 110|—|
|BenchmarkCoreCommand/GitStatus/2000files|分配峰值增加；需复核|明显变慢；分配峰值增加；需复核|9913898.5 → 12145800.5|185.5 → 184|—|
|BenchmarkCoreCommand/GitDiff/2000lines|分配峰值增加；需复核|明显变慢；分配峰值增加；需复核|9456079 → 13047055.5|12790 → 12789|—|
|BenchmarkCoreCommand/GitHistoryPage/100|allocs/op 增长；分配峰值增加；需复核|明显变慢；需复核|8552798 → 9873038.5|473 → 447.5|—|
|BenchmarkCoreCommand/GitCommitFiles|阈值内/可能波动|明显变慢；B/op 增长；需复核|4628111.5 → 15887653.5|19 → 19|—|
|BenchmarkCoreCommand/GitReferences/100|分配峰值增加；需复核|分配峰值增加；需复核|30878777 → 34674964.5|242 → 242|—|
|BenchmarkCoreCommand/GitBlame/2000lines|明显变慢；分配峰值增加；需复核|明显变慢；需复核|41752375 → 50585010|38 → 42|ns/op|
|BenchmarkCoreCommand/GitGraph/5000|分配峰值增加；需复核|分配峰值增加；需复核|20242444 → 21652189.5|49606 → 49605.5|—|
|BenchmarkCoreCommand/ListDirectories/2000files|分配峰值增加；需复核|分配峰值增加；需复核|11283013 → 11797879|4230 → 4231.5|—|
|BenchmarkCoreCommand/ReadFile/2000lines|阈值内/可能波动|阈值内/可能波动|197147.5 → 201127|22 → 22|—|
|BenchmarkCoreCommand/ProjectTreeRows/20000|阈值内/可能波动|阈值内/可能波动|8018690.5 → 8897281.5|119.5 → 119|—|
|BenchmarkCoreCommand/MarkdownEditPlan|阈值内/可能波动|阈值内/可能波动|7696.5 → 7968.5|20 → 20|—|
|BenchmarkCoreCommand/MarkdownOutline/500|阈值内/可能波动|阈值内/可能波动|2232572.5 → 2352538.5|531 → 531|—|
|BenchmarkCoreCommand/ClassifyNavigationTarget|阈值内/可能波动|阈值内/可能波动|6757 → 7218.5|18 → 18|—|
|BenchmarkCoreCommand/HoverDoc|阈值内/可能波动|阈值内/可能波动|220552 → 231508.5|283.5 → 283|—|
|BenchmarkCoreCommand/MergeCompletions/4000|阈值内/可能波动|阈值内/可能波动|321761 → 327992.5|36 → 36|—|
|BenchmarkCoreToggleLineComment/100KiB|阈值内/可能波动|阈值内/可能波动|257655 → 249244.5|15 → 15|—|
|BenchmarkCoreToggleLineComment/1MiB|阈值内/可能波动|阈值内/可能波动|2664667.5 → 2721165|20 → 20.5|—|
|BenchmarkCoreToggleLineComment/8MiB|分配峰值增加；需复核|阈值内/可能波动|23211164 → 23779495|24 → 28.5|—|
|BenchmarkOutputEncodingBridge/ascii/4096/text|阈值内/可能波动|阈值内/可能波动|2809207 → 2906299|1523 → 1523|—|
|BenchmarkOutputEncodingBridge/ascii/4096/bytes|明显变慢；需复核|分配峰值增加；需复核|3305405.5 → 3483047.5|1658 → 1663.5|—|
|BenchmarkOutputEncodingBridge/ascii/32768/text|阈值内/可能波动|阈值内/可能波动|2564721.5 → 2672586.5|243.5 → 242|—|
|BenchmarkOutputEncodingBridge/ascii/32768/bytes|明显变慢；分配峰值增加；需复核|阈值内/可能波动|3038180.5 → 3132355|268 → 267.5|—|
|BenchmarkOutputEncodingBridge/utf8/4096/text|明显变慢；需复核|分配峰值增加；需复核|3177243 → 3211915.5|1514 → 1514.5|—|
|BenchmarkOutputEncodingBridge/utf8/4096/bytes|明显变慢；需复核|分配峰值增加；需复核|3680040 → 3710918|1649 → 1649.5|—|
|BenchmarkOutputEncodingBridge/utf8/32768/text|明显变慢；需复核|分配峰值增加；需复核|2887244 → 2892880.5|245 → 243|—|
|BenchmarkOutputEncodingBridge/utf8/32768/bytes|分配峰值增加；需复核|阈值内/可能波动|3251369.5 → 3342211|269.5 → 268|—|
|BenchmarkOutputEncodingBridge/mixed-1pct-gbk/4096/bytes|分配峰值增加；需复核|阈值内/可能波动|3681103.5 → 3768221.5|1651 → 1649|—|
|BenchmarkOutputEncodingBridge/mixed-1pct-gbk/32768/bytes|阈值内/可能波动|阈值内/可能波动|3277765 → 3374465.5|267 → 267|—|
|BenchmarkOutputEncodingBridge/gbk/4096/bytes|阈值内/可能波动|分配峰值增加；需复核|3882461 → 4023530|1654.5 → 1655.5|—|
|BenchmarkOutputEncodingBridge/gbk/32768/bytes|分配峰值增加；需复核|阈值内/可能波动|3478076 → 3698101|265.5 → 265|—|
|BenchmarkRankNamesMarketplace1000|阈值内/可能波动|阈值内/可能波动|2248661.5 → 2313491.5|30 → 29.5|—|
|BenchmarkEverywhereSearchIndex/warm|阈值内/可能波动|阈值内/可能波动|5380670.5 → 5633051.5|135.5 → 135.5|—|
|BenchmarkEverywhereSearchIndex/rebuild|分配峰值增加；需复核|明显变慢；需复核|14515250 → 17241380|152 → 148|—|
|BenchmarkWorkspaceSearchIndex/warm|阈值内/可能波动|阈值内/可能波动|5811402 → 6120608|343 → 344|—|
|BenchmarkWorkspaceSearchIndex/rebuild|分配峰值增加；需复核|阈值内/可能波动|36462760 → 39946172.5|373 → 357|—|
|BenchmarkTokenizeJava|allocs/op 增长；分配峰值增加；需复核|分配峰值增加；需复核|621288 → 644507.5|116.5 → 117.5|—|
|BenchmarkPluginNativeView/Open/inside/2000rows|阈值内/可能波动|阈值内/可能波动|3800794.5 → 3329933|862.5 → 862|—|
|BenchmarkPluginNativeView/Paint/inside/2000rows|阈值内/可能波动|阈值内/可能波动|76657 → 78569.5|455 → 455|—|
|BenchmarkPluginNativeView/Scroll/inside/2000rows|分配峰值增加；需复核|分配峰值增加；需复核|122193 → 125783|717 → 721|—|
|BenchmarkPluginNativeView/Key/inside/2000rows|阈值内/可能波动|阈值内/可能波动|107551 → 112775|484 → 484|—|
|BenchmarkPluginNativeView/Open/process/2000rows|分配峰值增加；需复核|阈值内/可能波动|10705774 → 11360846|1501.5 → 1501.5|—|
|BenchmarkPluginNativeView/Paint/process/2000rows|阈值内/可能波动|阈值内/可能波动|84847 → 89794.5|460 → 460|—|
|BenchmarkPluginNativeView/Scroll/process/2000rows|阈值内/可能波动|分配峰值增加；需复核|226251 → 235199|996 → 995.5|—|
|BenchmarkPluginNativeView/Key/process/2000rows|阈值内/可能波动|阈值内/可能波动|282057.5 → 292714|935 → 935|—|
|BenchmarkWriteCJKText|分配峰值增加；需复核|B/op, allocs/op 增长；分配峰值增加；需复核|692753 → 729835|28.5 → 30|—|
