# 康复实训 Agent 服务

提供病例生成、四环节评分和学情分析 API。当前已配置 DeepSeek OpenAI 兼容接口，启动脚本会自动加载同目录 `.env`。

- Base URL：`https://api.deepseek.com`
- 默认模型：`deepseek-flash`
- 接口：`/v1/chat/completions`

```powershell
.\run.ps1
```

服务地址：`http://127.0.0.1:8101`。评分调用真实模型，失败会返回明确错误，不会回退到规则分数。API Key 只保存在本机 `.env`，不会写入代码和日志。

问诊输出分成患者回答和带教提示。带教提示提供本轮反馈、下一步问题和缺失资料说明。病例没有填写的生活能力、病史和检查结果不会自动补成事实；请在教师端补充病例。

评分使用教师启用的维度及满分，返回每项分数、依据和改进建议。总分由服务端按维度计算，0 分是有效结果。模型默认等待 60 秒，Go 代理等待 90 秒。评分失败保留问诊会话，成功保存成绩后才结束会话；同一会话重复提交返回原成绩。

长对话采用增量压缩：未整理历史超过 24 条消息或约 12000 字符时，由模型整理较早部分，通常保留最近 8 条消息原文。摘要区分患者陈述、学生已问主题、待答问题和不确定信息，并保留否定、程度、时间及帮助需求。摘要随患者回复一起保存到 PostgreSQL 的 `inquiry_sessions.context_json`，之后复用；原文变化时校验失败会重新整理。摘要是模型生成的压缩视图，病例仍是情境事实依据。

完整聊天仍保存在 `inquiry_messages`，评分继续读取完整原文。模型输出达到上限时自动再生成一次，要求精简说明并为完整结果增加输出空间，不展示截断内容。摘要、回复和重试共享 75 秒时间预算，避免无限等待；服务故障或自动恢复仍失败时会保留记录并返回明确提示。

回归检查：

```powershell
python -c "import sys,unittest; sys.path.insert(0,'.'); r=unittest.TextTestRunner(verbosity=2).run(unittest.defaultTestLoader.discover('tests')); sys.exit(not r.wasSuccessful())"
```
