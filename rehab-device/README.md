# 微雪 2.16 英寸屏幕 · 康复语音问诊

适用：**ESP32-S3-Touch-AMOLED-2.16**，CO5300 480×480 屏幕，16 MB Flash / 8 MB PSRAM。

## 使用

1. 用 USB 数据线连接开发板。
2. 双击项目根目录的 `打开设备问诊.cmd`（原来的 `打开板子调试.cmd` 也可使用）。
3. 首页是设备问诊。用平台的学生账号登录，选择已发布病例；如需计入教师布置的作业，再选择对应作业，点“开始问诊”。教师账号不能用于学生实训。
4. 在右侧选择 COM3（插拔后编号可能变化），点“连接板子”。关闭其他占用串口的程序。点击“语音输入”，说完后结束识别，校对输入框里的文字并点击“发送问题”。也可以直接打字。
5. 平台模拟患者生成回复后，完整文字保存在平台，自动同步到板子；只有收到渲染回执且文字校验一致，页面才显示同步成功。可关闭自动朗读，或重播患者回复。语音输入不会自动循环开启。
6. 继续追问，结束时点“结束并评分”。评分与原始完整对话进入现有平台提交记录，教师可查看。页面刷新会恢复本次问诊，不会自动重发。网络失败时点击原问题的重试按钮；重新登录同一学生账号也可恢复当前浏览器标签保留的问诊。
7. 长文字自动分页，电脑可前后翻页；短按板子的 **+/KEY**（GPIO18）循环翻页。不要将 BOOT 或电源键当作翻页键。

原来只测试文字、麦克风和串口的页面保留在 `http://127.0.0.1:18765/debug`，首页有“屏幕调试”入口。该调试页不调用患者 Agent、不提交成绩。

首页发送的是学生的问题，由平台患者回答后再显示到板子；调试页则把输入框里的文字直接显示到板子。

“语音输入”现在使用 **SenseVoice 中文模型 + Silero 语音活动检测** 和电脑默认麦克风，替换原 Windows 听写引擎。点击按钮后才打开麦克风，按钮变成“结束识别”，页面显示输入设备、音量及识别状态；停顿约 0.7 秒后分句识别，自动加标点。再次点击或点“停止语音”后先关闭麦克风，再处理最后一句。单次最多 60 秒，离开页面时主动停止，页面失联超过 10 秒也会停止。音频不上传、不保存，识别结果先放入输入框，**校对后点击发送**才传给板子。静音不直接送入识别器；过大的音量会提示。模型仍可能识别错误，不保证方言或嘈杂环境的准确率。

当前电脑已安装本机运行依赖与模型。其他 Windows 电脑可执行 `powershell -ExecutionPolicy Bypass -File rehab-device/setup-speech.ps1`；会将固定版本 Python 依赖装到 `artifacts/speech-tools`，从 sherpa-onnx 官方发布下载模型到 `artifacts/speech-models`，核对发布的 SHA-256 后解压。SenseVoice int8 模型约 239 MB，运行时使用 CPU；无需 Windows 中文听写包、云端语音密钥或修改板子固件。若没有音量，请在“Windows 设置 → 系统 → 声音 → 输入”选好麦克风，并在麦克风隐私设置中允许桌面应用访问。

“电脑朗读”仍使用浏览器语音合成及电脑扬声器。本阶段未驱动板载音频。

此版本完成 **电脑语音 → 真实患者 Agent → 电脑朗读与 USB 屏幕 → 平台评分**。电脑需保持运行并联网；板子仍通过 USB 接收文字。本版本没有启用板载麦克风、扬声器或独立 Wi-Fi 对话。

## 平台连接与数据

- 默认平台地址为 `https://101.35.131.94`。本机桥使用 `certs/platform.pem` 校验服务器证书和 IP；该公有证书通过已验证的 SSH 通道核对指纹，不包含私钥。不会跳过 TLS 校验，也不会修改 Windows 全局证书信任。
- 更换平台时设置 `REHAB_DEVICE_API_URL`；私有 CA 通过 `REHAB_DEVICE_CA_FILE` 指定。远程服务必须使用 HTTPS，HTTP 只允许本机测试。更换证书后需从可信管理员获取新证书，重新启动本机服务。
- 登录密码仅用于当次登录。平台 token 仅在本机进程内存中保存；浏览器 sessionStorage 保存本机会话标识和恢复所需会话 ID、待重试问题。退出会清除本机登录信息和当前板子文字；平台已保存问诊及成绩不会被删除。
- 原始音频留在本机识别、不上传、不落盘；用户校对并发送后的问题文字、患者回复会进入现有平台。模型上下文由现有 Agent 压缩，评分仍使用服务端完整原始问诊，不以页面最近 100 条的显示范围代替完整记录。
- 重启本机服务会清除内存登录；同一浏览器标签重新登录可恢复。主动退出或清空浏览器会话存储后，历史成绩仍可在平台查看。

## 运行与依赖

- Arduino ESP32 Core：沿用本机 3.3.10-cn。
- Arduino_GFX：沿用 `D:/esp32/libraries/GFX_Library_for_Arduino` 的 1.6.9。
- U8g2 2.36.19（文泉驿 GB2312 字库）、ArduinoJson 7.3.2：从 Arduino 官方索引按 SHA-256 校验下载到 `artifacts/firmware-libraries`。
- Python 3.12+、pyserial 3.5。当前启动脚本使用本机 Codex Python 和 `artifacts/board-tools` 中已安装的 pyserial。其他电脑执行 `python -m pip install -r requirements.txt` 后运行 `python server.py`。
- `build.ps1` 编译固件，不自动烧录；开发环境路径可在脚本中按实际安装位置调整。

## 协议与限制

USB CDC/JTAG，115200 baud，UTF-8 NDJSON（每行一个 JSON）。请求含 `v:1`、唯一 `id` 和 `type`。

- `display` + `text`：显示文字；最多 6000 UTF-8 字节，常用简体中文、ASCII、换行。
- `page` + `page`：跳到从 0 开始的页码。
- `status` + `state`：ready/listening/thinking/speaking/error。
- `ping`、`clear`：查询或清空。
- `capture`：返回 JSON 头和 460800 字节 RGB565 小端 framebuffer，仅 CLI/验证脚本使用。

字库覆盖 GB2312 常用汉字，生僻字、表情和部分特殊符号未承诺支持。用户文字只存于内存，断电清空。文字摘要校验用于检测串口截断，不是安全签名。

本机服务只绑定 `127.0.0.1:18765`，校验 Host、Origin 和每次启动的随机操作令牌；不会向局域网开放串口控制。板子不保存平台账号、密码或模型 API key。本机桥使用当前学生登录凭据访问平台受权限保护的接口。

语音接口也使用相同的本机访问与操作令牌校验：`POST /v1/speech/start`、`/poll`、`/stop`。会话 ID 隔离过期请求，同一时刻最多一个采集会话，语音与串口使用独立的锁。接口不接受任意音频文件路径；`sensevoice_worker.py --wave` 只供命令行使用合成 WAV 做识别验证。旧 `speech-worker.ps1/.cs` 保留用于比较测试，不再被默认语音流程调用，也不会在新模型失败时悄悄回退。

## 验证与恢复

协议测试：`python -m unittest discover -s tests -v`。

实体板测试：先关闭调试服务释放串口，再运行 `python send.py --port COM3 --file demo.txt`。`--capture screen.rgb565` 可回读实际绘制缓冲区，不能替代实体屏幕的光学检查。

原始 16 MB 固件备份及校验清单位于项目 `artifacts/device-backups/`；该目录已忽略，勿上传公共仓库。烧录只替换 app0（地址 0x10000），保留引导程序、分区表、NVS 和原始 `D:/esp32/HelloESP32` 源文件。恢复时从备份中取出原 app0 分区（0x10000 起，0x140000 字节）写回同一地址。

当前电脑可通过 `python flash.py --restore --port COM3` 执行上述恢复；执行前须关闭调试服务释放串口。`flash.py` 会先验证完整备份的长度及 SHA-256，校验不通过时不写入。

2026-11-27 中文识别升级验证：同一组 8 条康复用语合成音频，在忽略标点与单字数字格式差异后，Windows 听写字符错误率约 9.65%，SenseVoice 为 0%；样本小且为合成声音，不能据此宣称真人识别准确率为 100%。具体文本对比见 `artifacts/speech-accuracy-comparison.json`。检查了“喝水”识别、静音、低强度噪声、结束时保留最后一句及关闭采集流程。模型通过 HTTP 返回页面并发送到 COM3，收到文字校验回执。真人麦克风与实际讲话准确率仍需现场确认。

真实模型集成测试：先设置 `REHAB_SPEECH_INTEGRATION=1`，再运行 `python -m unittest discover -s rehab-device/tests -v`。依赖本机模型及 `artifacts/speech-probe.wav`、`artifacts/speech-benchmark` 合成音频；默认单元测试跳过这些模型测试。浏览器流程证据见 `artifacts/device-speech-live-validation.json`、`artifacts/device-speech-ui-validation.json`。

2026-11-27 语音启动修复：真实麦克风流程中，停止指令线程阻塞读取 stdin 时会卡住 Windows 原生识别依赖的初始化；`--wave` 文件测试没有该线程，因此先前未覆盖此问题。现在使用 Python 3.12+ 非阻塞管道轮询，并在开始加载依赖时立即报告准备状态。新增保持控制管道打开时的真实模型启动测试，以及父进程关闭管道后自动停止测试；28 项测试通过。实际本机页面通过 HTTP 启动 USB 默认麦克风约 1.8 秒进入聆听，音量峰值 33/100，手动停止正常；测试没有保存音频或转写内容。COM3 ping 确认屏幕就绪。现场讲话准确率仍需用实际问诊用语体验，不以连通测试代替准确率测试。证据见 `artifacts/speech-microphone-startup-validation.json`。页面分别提示启动前取消、切换页面自动停止和已连接但无识别结果，不再将启动取消误报为麦克风权限问题。

2026-11-27 验证：编译通过，实际固件 746000 字节；13 项 Python 测试通过；COM3 真实硬件握手、中文渲染回执、两页显示、错误恢复、状态提示、清空、5040 字节长文完整性通过；电脑页面真实串口操作和 1280/390 像素布局检查通过。板子 framebuffer 已回读并检查中文、换行和页码。实体屏幕的光学显示、物理按键和真人麦克风输入需在设备旁确认，不冒充为自动验证结果。

官方参考：
- https://docs.waveshare.com/ESP32-S3-Touch-AMOLED-2.16
- https://docs.waveshare.com/ESP32-S3-Touch-AMOLED-2.16/Arduino
- https://github.com/moononournation/Arduino_GFX
- https://github.com/olikraus/u8g2
- https://k2-fsa.github.io/sherpa/onnx/sense-voice/pretrained.html
- https://github.com/k2-fsa/sherpa-onnx
