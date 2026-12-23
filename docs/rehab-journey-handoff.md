# 沉浸式康复实训开发交接

> 2026 年 12 月 24 日补充。用户已授权接入正式工程并新增侧边栏入口，`rehab-journey` 功能分支已完成三阶段本地联调，并在用户确认后部署到正式域名。当前状态见[接入说明](rehab-journey-integration.md)、[验收记录](rehab-journey-acceptance.md)和[部署记录](rehab-journey-deployment.md)。下文保留原型交接背景，其中“暂不接入”的授权状态已经更新。

**接手位置**　正式项目 [cvnert/kangfu](https://github.com/cvnert/kangfu) 的代码基线为 `ae99423`。已验证交互方向的是 [橘子病房 · 床旁对话版](https://github.com/cvnert/kangfu/tree/ba0f5844abaaa9a0b8471057e99591b2919e5776)。正式平台已有单项训练，但尚未接入全周期实训。此次交接只增加文档与独立附件。

**回家第一件事**　先跑对话版，拿下文的“扶杯子”场景验证连续追问，再接真实模型。继续在独立原型里验证跨阶段记忆，暂不动正式平台。电脑上没有项目也可直接[下载独立 Demo ZIP](https://github.com/cvnert/kangfu/archive/ba0f5844abaaa9a0b8471057e99591b2919e5776.zip)。

## 1. 用户已经确认的方向

学生扮演实习治疗师。教师上传病例或用 AI 生成病例，审核后把患者分配给学生。学生进入指定患者的病房，用自己的话问诊，在连续的康复阶段中收集信息、作出决策、观察变化、解释和调整方案。最终结果要进入现有学生能力评估。

| 需要保留 | 设计和验收时注意 |
| --- | --- |
| 自由对话是主要操作 | 学生自己组织语言。可以从患者说的一句话继续追问，也可以先回应疑虑。 |
| 复用原项目的患者情绪系统 | 心情、信任、配合分别变化。患者会反问，学生能道歉修复、重说一句并比较反应。 |
| 同一患者连续经历多个阶段 | 患者记得前文。学生前面发现的困难、目标和方案成为复评与随访的依据。 |
| 教师控制教学内容 | 支持上传资料和 AI 生成两种来源。生成内容先审后发，区分已提供事实、待补信息、教学情境。 |
| 结果进入能力评估 | 教师能从能力维度回到学生说过的话、提交的方案和前后变化，能复核和调分。 |
| 独立验证，暂不涉及硬件 | 保留现有四项普通实训及限时问诊考站。当前没有授权把原型直接并入正式平台。 |

《中国式家长》是回合推进、人物互动和养成反馈的参考。用户试过两个早期方案，单纯排活动刷属性、按天选卡答题都偏离了目标。已认可的是**自由对话、患者表情变化、反馈和重练**。游戏机制要让学生练习临床沟通和决策。不要按患者心情好坏、恢复快慢或游戏结局直接给学生打分。

## 2. 在另一台电脑运行

[附件源码](https://github.com/cvnert/kangfu/tree/docs/ward-demo) 独立存放，和主项目没有共同 Git 历史。已经下载 ZIP 的，解压后进入含 `demo.py` 的目录，跳过克隆。请用单独目录，**不要把附件分支合并进主项目或业务分支**。

~~~sh
git clone --single-branch --branch docs/ward-demo https://github.com/cvnert/kangfu.git ward-demo
cd ward-demo
~~~

推荐 Python 3.11 或 3.12。交接机为 macOS，实际使用 Python 3.9.6 加兼容依赖。Windows 命令未在实机验证。下面的命令无需激活虚拟环境。

**macOS / Linux**

~~~sh
python3 -m venv .venv
.venv/bin/python -m pip install -r requirements.txt
.venv/bin/python -m unittest -v test_context
.venv/bin/python demo.py
~~~

**Windows PowerShell**

~~~powershell
py -3 -m venv .venv
.\.venv\Scripts\python.exe -m pip install -r requirements.txt
.\.venv\Scripts\python.exe -m unittest -v test_context
.\.venv\Scripts\python.exe demo.py
~~~

使用 [http://127.0.0.1:18792/](http://127.0.0.1:18792/)，保留终端，按 Ctrl+C 停止。服务校验 Host，请用这个 IP。直接双击 index.html 无法进行对话。macOS 安装好依赖后可用「开始对话.command」。原型不需要 Go、Node 或数据库。对话存在当前浏览器的 localStorage 中，点「重来」清空，换电脑不会迁移原来的聊天记录。

![当前试玩版界面](https://github.com/cvnert/kangfu/blob/ba0f5844abaaa9a0b8471057e99591b2919e5776/%E5%AF%B9%E8%AF%9D%E9%A2%84%E8%A7%88.png?raw=true)

### 两种对话模式

- **本地规则试玩**。不配置密钥即可运行。用关键词判断语义、生成预设回复，再调用原项目的情绪和关系变化逻辑。适合看交互及做回归，仍可能误解自然语言。
- **模型对话**。启动前给当前终端设置下表前三个环境变量，重启服务，检查页面底部的模式。使用原项目的 `app.inquiry.respond`。交接机没有模型密钥，尚未验证真实模型返回、超时和费用。已有本地服务必须先停止，否则启动脚本只会打开旧服务。

| 环境变量 | 说明 |
| --- | --- |
| `AGENT_MODEL_BASE_URL` | 使用 DeepSeek 时可填 `https://api.deepseek.com`。客户端会拼接 `/v1/chat/completions`，这里不要重复写 `/v1`。 |
| `AGENT_MODEL_API_KEY` | 仅在本机通过安全方式注入，不写入仓库、网页或聊天记录。 |
| `AGENT_MODEL` | 对应账号可用的模型标识。 |
| `AGENT_MODEL_TIMEOUT` | 可选，单位秒。 |

附件直接读进程环境，不自动读取 .env。模型模式会将病例与对话发送给配置的服务商。使用虚构教学资料。后续教师上传资料须先处理身份信息，不上传真实患者原件到这个原型。

### 快速回归

1. 输入“张叔，您左手怎么了？”观察张叔说到左手能抬起，扶杯时会松开。若他在等上一问的答复，新的反问可能延迟。
2. 紧接用户原句“不用担心 张叔 在别人帮助下能办到吗”。应沿用扶杯语境，说清女儿托住杯底时能做到什么。换成先问穿衬衫，再追问同一句，答案应改为扶住衣襟、扣扣子。不能反复用“没听明白”代替回答。
3. 试“快点说，别磨叽”，再试“对不起，我刚才太急了。您慢慢说”。查看表情、心情、信任和配合的变化。道歉可以缓和关系，不自动算作回答了恢复问题。
4. 张叔问“这只手还能恢复到以前吗”时，试“现在还不能确定，咱们先看看您拿杯子时哪一步需要帮助，好吗？”检查是否识别到说明不确定性和下一步安排。用「换个说法」回到同一状态比较另一种回答。
5. 打开复盘，核对原话、反问、回应和反馈。附件的线索标记两种模式下都依赖关键词，只供演示，**不要把它写入学生正式成绩**。

附件中 `index.html` 管页面、表情、回退和本地记录，`demo.py` 管单病例、模式切换和本机 HTTP 服务，`followup.py` 补省略动作的追问，`test_context.py` 是三组回归。图片为 `ward.png` 和 `faces.png`。本地规则里另有托杯底和扣衣襟等细节，**模型模式的病例还未收全这些事实**。接手时优先统一病例事实，避免两套回复口径分叉。模型用例核对事实、语义和反馈，不要求逐字复现脚本。

## 3. 下一步先跑通一个完整病例

建议沿用张建国，62 岁，退休放映员，脑梗后左手操作受限。患者怕耽误女儿上班，希望早晨自己穿上衬衫。用这件事贯穿全程。以下均为拟议教学脚本，阶段数量、期限和评分权重都未定稿。

| 阶段 | 学生做什么 | 必须带到下一阶段的信息 |
| --- | --- | --- |
| 接诊问诊 | 回应担心，追问能做的动作、哪一步需要协助、家庭支持和本人目标 | 有原话依据的事实、未回应问题、患者关系状态 |
| 初次评定 | 选择要观察的活动，说明为什么，获取教师预设的表现 | 任务、条件、具体步骤、协助程度及学生解释 |
| 制定计划 | 把本人目标和评定依据对应到计划，向患者解释并听取意见 | 目标、措施、理由、患者反馈、原方案版本 |
| 阶段复评 | 教师脚本推进模拟时间，学生对照同条件记录，说明为什么调整方案 | 初评和复评对照、环境或协助条件差异、调整理由 |
| 出院宣教 | 与患者及家属讨论分工，请对方复述，澄清误解 | 双方实际达成的安排与待确认问题 |
| 居家随访 | 追问在家执行情况、遇到的障碍，再次调整安排 | 随访证据、未解决事项、全程报告 |

**最小验收切片**：先做“问诊 → 初评 → 复评”三段。学生 A 已问到扣扣子困难，进入复评后患者能联系前文，学生能看到自己的初评并解释变化。学生 B 进入同一模板时从头开始。刷新能续接。改动病例草稿不影响两人的已发布版本。等这条路径可用再补余下阶段。

模拟天数可以主动推进。第一版建议固定病程，优先确认教学逻辑。后续增加教师审核的情境分支。患者心情影响说话方式，不能凭空改变病史、量表值或治疗结果。区分完整教学脚本、当前患者知道的事实、学生已经获得的资料。未来阶段和教师参考答案不要提前送到学生端。

## 4. 正式项目代码入口

正式项目单独克隆，运行说明见 [根 README](../README.md)。前端 Vue 3 + TypeScript，开发入口 `5173/app/`，Go API 8100，Python Agent 8101，PostgreSQL 持久化。先读下面文件，尽量沿用已有实现。

| 工作 | 代码入口与注意事项 |
| --- | --- |
| 教师建病例 | [CaseEditor.vue](../rehab-web/src/pages/teacher/CaseEditor.vue)、[CaseGenerator.vue](../rehab-web/src/components/CaseGenerator.vue)、[CaseImport.vue](../rehab-web/src/pages/teacher/CaseImport.vue)、[case_generation.go](../rehab-server/internal/httpapi/case_generation.go)。现有 `POST /v1/teacher/cases/ai-generate` 到 Agent `/v1/agent/cases/generate`。扩展生成结构，增加阶段资料、解锁条件、评分依据、审核预览。上传格式和解析范围待定。 |
| 对话与重练 | [Inquiry.vue](../rehab-web/src/components/practice/Inquiry.vue)、[EmotionTimeline.vue](../rehab-web/src/components/EmotionTimeline.vue)、[RelationshipMeters.vue](../rehab-web/src/components/RelationshipMeters.vue)、[handlers_inquiry.go](../rehab-server/internal/httpapi/handlers_inquiry.go)、[rehearse.go](../rehab-server/internal/httpapi/rehearse.go)。已有开会话、发消息、结束、重练与反应记录。 |
| 患者扮演 | [inquiry.py](../rehab-agent/app/inquiry.py) 的 `respond` 组合 [emotion.py](../rehab-agent/app/emotion.py)、[interaction.py](../rehab-agent/app/interaction.py)、[context.py](../rehab-agent/app/context.py)、[disclosure.py](../rehab-agent/app/disclosure.py)。跨阶段保留有出处的记忆，不把学生猜测写成患者事实。 |
| 作业、提交和数据 | [server.go](../rehab-server/internal/httpapi/server.go)、[store.go](../rehab-server/internal/store/store.go)、[handlers_submissions.go](../rehab-server/internal/httpapi/handlers_submissions.go)、[迁移目录](../rehab-server/migrations)。已有 cases、assignments、submissions、inquiry_sessions 等表。 |
| 关联上次评定 | [Treatment.vue](../rehab-web/src/components/practice/Treatment.vue) 按病例、作业读取最近评定。全周期必须再限定学生实例和阶段，否则复评或重练可能串用记录。草稿键也要区分。 |
| 能力与成长 | [analytics.ts](../rehab-web/src/core/analytics.ts)、[learning.ts](../rehab-web/src/core/learning.ts)、[Ability.vue](../rehab-web/src/pages/teacher/Ability.vue)、[Growth.vue](../rehab-web/src/pages/teacher/Growth.vue)、[Progress.vue](../rehab-web/src/pages/student/Progress.vue)。同时检查班级分析、导出和专项训练取数。 |

### 数据设计建议，尚未建表

- 模板发布时冻结版本和各阶段快照。一次实训实例绑定学生、病例版本、作业和尝试次数。每个阶段保存开始时间、模拟日期、状态、学生已知事实和本次关联记录。
- 会话、提交、草稿分别关联实例与阶段。重练保留原稿和分支来源，区分练习记录和正式采用的提交。重复请求、网络重试不能重复推进或计分。
- 正式服务由 Go 校验所有权、阶段、截止时间和教师权限，持久化状态。附件只有浏览器本地记录，历史与记忆从客户端传入，没有正式鉴权，不能直接作为正式 API。
- 建议复用四类提交，给每条正式成绩留出来源、证据引用和评分规则版本。全程报告另存，支持回溯到消息、方案版本和调分理由。

## 5. 学生能力评估是必交付项

现有 `ability()` 按学生和可选病例取各模块最近有效成绩，`finalScore()` 优先教师调分。`studentResults()` 使用可配置的取分规则和权重，四项齐全才产生总分。默认问诊、评定、治疗、宣教分别为 30%、25%、25%、20%。**能力页与成绩汇总的取数方式不同**，修改一处不能让另一处自动正确。

| 全周期证据 | 映射方向 |
| --- | --- |
| 病史采集、生活困难追问、回应患者反问 | 康复问诊 |
| 初评选择依据、正确解读、同条件复评 | 康复评定 |
| 目标依据、原方案与调整理由 | 康复治疗 |
| 出院沟通、家属理解、随访核实 | 康复宣教 |

建议另列临床推理、沟通关怀、动态调整、风险识别和持续管理等跨阶段证据。是否增加雷达图维度、怎样合并多次复评、何时入账、未完成和重练如何处理均待确认。之前的“单项 40% + 全周期 60%”只是举例，不得写成固定规则。

第一版可先把每个已完成实例归并为四项有效结果，每项只进入对应能力一次，全程总评用于报告。若以后批准按来源加权，必须把两类成绩分开汇总，避免把同一份阶段成绩和全程总分重复加权。无有效记录与真实 0 分必须区分。只看过提示、模型失败或未完成的记录不能被误记为 0 分。

**验收**：完成一例后，教师能力页、学生成长记录、班级对比和导出都能追溯到同一组有效结果。重复结束不增加次数。教师调分后关联视图一致更新。只有原普通实训数据的学生，升级前后结果一致。

## 6. 开发和验证顺序

1. 独立附件跑测试，统一病例事实，配置真实模型，用第 2 节脚本检查指代、反问、情绪修复。模型失败保留原对话并允许重试。不要继续靠扩大关键词表充当正式对话。
2. 在独立环境验证第 3 节的三阶段切片。准备一份固定的教师审核样例，验证同病例多人隔离、刷新续接、跨阶段记忆和隐藏事实边界。
3. 正式接入前确认分支基线及授权。交接时远端只有应用分支 `main` 和独立文档附件，缺少 `prod`、`test`。按用户分支约定，功能从最新 `prod` 建独立业务分支，不用 `codex/` 前缀，不把 test/dev 合入业务分支。集成测试必须另建同名加 `-test` 的临时分支。附件不是业务分支。个人台账不在仓库内。
4. 正式开发先完成模板版本、教师审核发布、实例权限及阶段推进，再接问诊、四模块数据和评分。最后增加 AI 全病程草稿、教师预演和更多分支情境。教师上传与 AI 生成最终都要能发布到同一训练流程。
5. 正式项目测试参考 [README](../README.md)。覆盖前端 test/build、Go 单测、专用 PostgreSQL 测试库集成测试和 Agent 单测。另测越权、重试、教师更新版本、重练回滚、调分与统计。交接时未跑正式项目全栈测试。

### 可复制给下一次 Codex 的开场指令

> 请先读 kangfu 的 docs/rehab-journey-handoff.md。当前只在独立目录继续橘子病房对话原型，不修改正式平台。先跑 test_context，确认是规则模式还是模型模式。统一两种模式的患者事实，用“扶杯子”和“扣扣子”验证连续追问、情绪变化和反问反馈。然后实现问诊、初评、复评三阶段最小闭环，保留同一患者记忆和学生决策证据，为四项能力映射准备记录。明确哪些已实测，哪些还需模型或正式平台联调。
