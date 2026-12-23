# 橘子病房 · 床旁对话原型

这是 [康复全周期实训交接文档](https://github.com/cvnert/kangfu/blob/main/docs/rehab-journey-handoff.md) 的独立附件。只包含单病例自由对话。请在单独目录运行，勿合并到业务分支。

使用 Python 3.11 或 3.12，进入本目录后执行以下命令。

```sh
python -m venv .venv
# macOS / Linux
source .venv/bin/activate
# Windows PowerShell 请改用 .\.venv\Scripts\Activate.ps1
python -m pip install -r requirements.txt
python -m unittest test_context
python demo.py
```

在 macOS 上若没有 python 命令，第一行使用 python3。打开 http://127.0.0.1:18792/ ，关闭服务按 Ctrl+C。首次安装后 macOS 可双击「开始对话.command」。请用虚构病例。浏览器本地保存对话，点「重来」清空。

默认使用本地规则。可在启动进程前设置 AGENT_MODEL_BASE_URL、AGENT_MODEL_API_KEY、AGENT_MODEL 三项环境变量切换到模型模式，地址不含 /v1。此时对话与病例会发给配置的服务商。此原型不读取 .env。真实模型未联调，两个模式下的线索标注均不可用于正式评分。

![对话预览](对话预览.png)
