# #3592 行操作性能验证

Apple M5，macOS arm64，Go 1.27.5，Core 071597c4，GOMAXPROCS=2。以 #3570 的 4492ea443 为基线，对比 dd8503c03，每个场景 6 次，最大文档 10 MiB。工作台仅通过 Go overlay 排除无关测试文件，保留全部基准和生产代码。机器与预算参考机 M4 不同，工具未判定的绝对耗时不计作达标。

- 编辑器 189 项，前后均为 118 项达标、10 项超出、18 项无预算、43 项未判定。工作台 36 项，前后均为 28 项达标、1 项超出、7 项未判定。前后超预算场景集合相同。2 万文件热搜索相对 1 千文件的倍率由 5.51 降至 5.43，仍高于 4。
- 表内列出 compare 的全部增长提示。耗时按脚本对比值，分配次数使用各组最大值。耗时增加较多的是 10 MiB 折行输入，工作台分配增长较多的是展开 2 万行项目树。这两条基准均未调用本次行编辑路径，现有样本无法确定增长原因。行编辑专项数据单列。

<details><summary>比较脚本标出的 21 项增长</summary>

| 场景 | 指标 | 前 | 后 |
| --- | --- | ---: | ---: |
| EditorViewPacedFrames/scroll/100KiB | allocs/op | 10020 | 10057 |
| EditorViewType/longline/10MiB | ns/op | 12258 | 14898 |
| EditorViewType/longline-wrap/100KiB | ns/op | 67344 | 78103 |
| EditorViewType/longline-wrap/10MiB | ns/op | 80206 | 105354 |
| EditorViewType/wrap/10MiB | ns/op | 49822 | 76316 |
| EditorViewPrepareReload/json/10MiB | ns/op | 23288824 | 28686632 |
| EditorViewMemory/json/10MiB | ns/op | 26350092 | 32910896 |
| EditorViewWorstFrame/open-wrap/100KiB | allocs/op | 627 | 628 |
| EditorViewWorstFrame/open-wrap/10MiB | allocs/op | 617 | 618 |
| EditorViewWorstFrame/jump-wrap/100KiB | allocs/op | 83 | 89 |
| EditorViewWorstFrame/fold/10MiB | allocs/op | 30 | 33 |
| WorkbenchOpenProject/tree/1000files | allocs/op | 2219 | 2315 |
| WorkbenchTreeExpand/folder100/1000rows | allocs/op | 702 | 721 |
| WorkbenchTreeExpand/folder100/20000rows | allocs/op | 1475 | 1793 |
| WorkbenchTreeSelect/click/1000rows | allocs/op | 787 | 812 |
| WorkbenchTreeScroll/wheel/20000rows | allocs/op | 215 | 222 |
| WorkbenchSearch/cold/1000files | allocs/op | 334 | 335 |
| WorkbenchSearch/warm/20000files | allocs/op | 623 | 635 |
| WorkbenchOutputScroll/wheel/4000lines | allocs/op | 105 | 106 |
| WorkbenchTypeLayers/window/100KiB | allocs/op | 59 | 60 |
| WorkbenchTypeLayers/console/10MiB | allocs/op | 256 | 265 |

</details>

## 报告与原始数据

- editor · [对比](editor-diff.md) · [基线](base/editor.md) · [基线样本](base/editor.txt) · [改后](head/editor.md) · [改后样本](head/editor.txt)
- workbench · [对比](workbench-diff.md) · [基线](base/workbench.md) · [基线样本](base/workbench.txt) · [改后](head/workbench.md) · [改后样本](head/workbench.txt)
