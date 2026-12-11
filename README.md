# Agent CLI 更新引导界面证据

- 供应商正常模型行来自 `c800ea811` 的基线。失败提示及确认框来自本功能实现的提交前工作树，对应 `714f4f099` 的界面代码。
- Viva 无头场景使用模拟 Agent、示例模型、示例配置。供应商页为 1180×1480，工作台为 1440×900，尺寸为逻辑像素。PNG 使用 2× 缩放。
- 使用 `scripts/desktop/desktop-go.sh test -tags 'vivahead lithevisual dev'` 运行 `TestVisualAIWindowProviders` 和 `TestVisualAgents`，设置 `LITHE_VISUAL_OUTPUT_DIR` 收集图片。
- 文件名包含明暗主题和中英文。`providers-cli-recovery-confirm` 为共用更新弹窗。
