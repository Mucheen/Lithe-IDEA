# Agent CLI 更新引导界面证据

- `agents-cli-recovery-before-light-zh-Hans.png` 与 `ai-window-providers-light-zh-Hans.png` 来自前态 `c800ea811`。工作台前态灌入合成失败提示，产品代码取自主分支。
- AI 管理的模型行和更新弹窗，以及两张深色的工作台后态，使用 `e29c0c8f1`。工作台两张浅色后态使用 `714f4f099` 对应的初始实现，完整无头场景已通过。最新工作台的整组竞态截图在第二个深色场景触及整组时间上限。
- Viva 无头场景使用模拟 Agent、示例模型和示例配置。AI 管理为 1180×1480，工作台为 1440×900，单位为逻辑像素。PNG 使用 2× 缩放。
- 使用 `scripts/desktop/desktop-go.sh test -tags 'vivahead lithevisual dev'` 选择 `TestVisualAIWindowProviders` 和 `TestVisualAgents`，设置 `LITHE_VISUAL_OUTPUT_DIR` 收集图片。最新后态加入了 `-race`。
- 文件名包含明暗主题和中英文。`providers-cli-recovery-confirm` 为共用更新弹窗。
