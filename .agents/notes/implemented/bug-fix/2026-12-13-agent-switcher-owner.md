# Agent 笔记：会话菜单只在点击的入口展开

状态：已实现

## 先说结论

编辑器和侧栏可以同时显示会话切换按钮，但一个窗口同一时间只能展开一份会话菜单。点击另一处按钮时，菜单跟随这次点击移动，搜索框从空白开始。两个入口都能找到窗口里已有的会话。

## 问题

即使所有会话都在编辑器里，侧栏还会显示「1 个在编辑器中」这样的入口。过去两处按钮只检查窗口是否正在显示会话菜单，结果一次点击会同时显示两个搜索框。两处搜索框共用一个搜索词，输入会影响另一边。

## 决策

工作台记录当前菜单的类型和打开菜单的入口。编辑器用具体会话区分不同标签，侧栏始终用同一个入口标记，无论它显示一条会话还是会话总数。每个按钮只有在类型和入口都匹配时才绘制菜单。

使用 Viva 弹层默认的点击行为。点击原按钮只收起菜单，点击另一处按钮则在关闭旧菜单的同时把点击交给新按钮。选择会话、查看历史和关闭所属标签时清理原入口。「新建对话」需要沿用打开菜单的位置。

## 考虑过的备选方案

给每个按钮单独保存开关方便绘制，却需要额外协调其他按钮的关闭。只保存当前会话也有歧义，因为用户可能从只显示总数的侧栏打开菜单。将菜单固定到最后获得焦点的区域还会让键盘焦点变化影响显示位置。

## 后果

菜单沿用窗口中的会话列表和搜索字段。外部点击可以直接操作点击到的控件，点击菜单内容由弹层自身处理。新增入口时要为它确定稳定且唯一的归属。同一窗口内可以并排查看的历史面板仍按照[历史面板规则](2026-12-13-agent-history-independent-views.md)分别维护搜索状态。

## 验证

在仓库根目录执行以下命令。检查搜索框只有一个，位置跟随点击，并验证切换、重复点击、按 Esc 和点击空白处。

```sh
./scripts/desktop/desktop-go.sh test -tags dev -count=1 -timeout=2m -run '^TestAgentSwitcherOnlyOpensAtClickedHeader$' ./internal/workbench
LITHE_VISUAL_OUTPUT_DIR="$PWD/.artifacts/agent-switcher" ./scripts/desktop/desktop-go.sh test -tags 'dev vivahead lithevisual' -count=1 -timeout=2m -run '^TestVisualAgentSwitcherAnchors$' ./internal/workbench
```

## 适用范围

- `desktop/internal/workbench/agents_chat_view.go`
- `desktop/internal/workbench/agents_tab.go`
- `desktop/internal/workbench/agents_switcher_test.go`
- `desktop/internal/workbench/agents_switcher_picker_visual_test.go`
