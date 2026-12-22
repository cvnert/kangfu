# HTML → Vue 功能迁移核对

验收范围：原教师端、学生端的可操作功能；原来写死的示例评分、假患者资料不进入新系统。所有名单、病例、作业、提交和评分继续使用 Go / PostgreSQL。参考库和练习题属于教学内容，与真实评分分开。

| 旧页面 | Vue 页面 | 本轮核对范围 |
|---|---|---|
| login | /login | 图片布局、统一登录、角色鉴权、记住账号、帮助 |
| dashboard | /teacher/dashboard | 学期统计、班级入口、账号统计明细 |
| classes / class-students | /teacher/classes / :id | 班级增改删、学生增改删、详情、批量启停/重置、筛选排序分页、导出 |
| import | /teacher/import | TXT/CSV、映射、预览、重复处理、导入结果、模板 |
| qbank / qbank-new | /teacher/cases / new / :id | 手动/批量/AI、筛选分页、多选发布/下架/删除、复制、预览、布置作业 |
| qbank-taxonomy | /teacher/taxonomy | 类型/病种增改删、排序、启停、引用保护 |
| assignments / assignment / assignment-class | /teacher/assignments / :id / classes/:classID | 筛选、布置编辑、结束重开、班级对比、学生完成分布、查看作答、导出 |
| grades | /teacher/grades | 提交筛选/分组/分页、详情调分、完成进度、成绩总表、规则维度、导出 |
| analysis | /teacher/analysis | 四环节、维度、覆盖要点、掌握/薄弱、分层、教学建议、导出 |
| ability | /teacher/ability | 班级→学生、能力雷达、维度、记录、改进建议 |
| growth | /teacher/growth | 班级/个人、首次/最新对比、趋势、各环节成长、薄弱项、排名、作答、导出 |
| history | /teacher/history | 学期生命周期、学期/班级/学生树、历史作答、只读、导出 |
| choose-type / case-list | /student/types / cases | 分类入口、病例筛选、任务/自主实训入口 |
| practice / result / inquiry-records | /student/practice/:id/inquiry / records/:id | 实时患者对话、引导、参考提纲、语音、重问、结束评分、报告、历史 |
| assessment / result / records | /student/practice/:id/assessment | ICF 四维、完整参考库、增删行、校验、草稿、真实评分 |
| treatment / result / records | /student/practice/:id/treatment | 同任务评定、技术参考、SMART、问题/依据/操作、校验、草稿、真实评分 |
| education / result / records | /student/practice/:id/education | 患者/家属逐轮提问、类别覆盖、回答进度、结束/重练、草稿、真实评分 |
| records / progress | /student/records / progress | 全模块记录筛选、排序分页导出、作答报告、再次练习、成长比较 |

本轮实现已通过真实业务链路与生产浏览器复查，证据：

- `artifacts/migration-parity-validation.json`：真实 Go / PostgreSQL / Agent 的四环节完整流程；另存 `parity-structured-grading.json` 验证修正后的结构化评定解释。
- `artifacts/parity-management-validation.json`：批量管理、分类引用保护、调分、下载与归档。
- `artifacts/parity-final-local-validation.json`：最终代码的页面、移动布局和角色权限复查。
- `artifacts/parity-production-validation.json`、`artifacts/parity-public-validation.json`：服务器页面及公网构建资源一致性。
- `artifacts/parity-local-data-validation.json`：临时验证数据已清理，原始提交和评分保留。

语音输入依赖浏览器语音识别能力及麦克风权限；不可用时保留文字输入。参考方法、宣教提问属于教学内容；病例和成绩均从服务端读取。历史记录未保存的信息点覆盖不会补造；统一登录不复制旧版仅在前端比对的验证码。旧 HTML 作为回滚资源保留，不参与 Vue 页面的运行。

## 2026-11-25 公共界面样式对齐

顶部与导航直接以旧版 `teacher-platform/assets/js/app.js`、`app.css`、`teacher.css` 为依据：保留原 SVG 路径，恢复日历学期胶囊、姓名与账号两行信息、用户/退出/品牌图标、228px 侧栏、62px 顶栏及底部历史归档。学期胶囊点击后打开原版结构的「切换当前学期」弹窗，支持键盘、Escape 关闭与焦点恢复。窄屏顶部换行，菜单支持遮罩与 Escape 关闭。

工作台恢复班级、学生、启用、今日新增、停用的语义图标与人数单位，以及账号启用比例条；今日新增从当前学期学生的真实创建时间计算。图标组件只包含编译时静态 SVG，不注入 HTML。图标映射与 320/390/768/1024/1440/2560px 验收见 `artifacts/verify-shell-style.cjs`。

迁移复盘补充：业务功能验收之外，还须直接核对旧版图标路径、顶部信息结构、布局尺寸、导航固定位置；不能用字形符号代替原图标，也不能以“页面可以打开”作为视觉一致性结论。

## 2026-11-25 学期切换交互对齐

学期弹窗恢复学期卡片、真实班级/学生/作业数量、当前学期高亮、改名、手动新建并切换、快捷名称以及底部新建/关闭入口。切换与改名通过现有 Go 状态接口保存到 PostgreSQL，刷新后保留。已归档学期只提示历史入口；空白、超长与重复名称阻止提交；保存失败保留输入并允许重试。

本地真实数据库已验证新建、改名、失败重试、切回与归档保护，验证用临时学期按登记 ID 清理。窄屏弹窗正文独立滚动，标题和底部按钮保持可见。验收脚本为 `artifacts/verify-semester-modal.cjs`，生产模式仅读取和登录，不创建测试学期。

## 2026-11-25 布置作业弹窗

作业管理的布置/编辑弹窗采用局部样式：统一字段间距、必填标记、选填说明与当前学期提示；班级使用原生复选框卡片，显示真实学生人数和选中状态。取消、保存操作及选中班级数固定在底部，窄屏改为单列、正文独立滚动。原创建/编辑接口、病例与班级筛选条件保持不变。

`artifacts/verify-assignment-style.cjs` 使用真实班级和病例检查展示、键盘选择、必填校验、390/320px 布局与关闭焦点。本地拦截提交请求校验原有字段及失败保留表单；生产仅打开和填写表单后取消，不创建验证作业。表单美化必须同时验证底部按钮仍正确关联原表单，并保留原生输入的键盘行为。

## 2026-11-25 Element Plus 截止时间

布置/编辑作业的截止时间改用 Element Plus 2.14.8 中文 DateTimePicker，按组件导入，并随作业路由加载。保留字符串 `YYYY-MM-DDTHH:mm` 作为表单值；原保存逻辑仍按浏览器本地时区转换为 ISO 时间，清空保存为 null。只打开面板不自动填入当前时间。

日期浮层挂在当前 Modal 的专属层，组件等待目标层挂载后再初始化，避免 Teleport 目标不存在；焦点范围同时覆盖表单和浮层，首次 Esc 只关日期面板。日期/时分弹层在 390/320px 下验证不溢出；`verify-deadline-picker.cjs` 验证日期点击、时分、确认、回显、清空、时区转换、关闭重开及焦点。本地提交校验在网络层拦截，生产不下发验证作业。

## 2026-11-25 能力雷达部分成绩连线

原 Radar 仅在四项成绩全部存在时绘制轮廓，导致已有两项相邻成绩仍只显示散点。现改为连接相邻有效成绩，缺失轴处断开；四项齐全才闭合并填色。真实 0 分保留，缺值、非有限值与缺少的数组项不补零。首次/班级对比数据遵循相同规则，以绿色虚线和空心点区分。网格对比度及主线粗细适度提高。

共享组件覆盖教师成长报告、学生能力分析及学生能力进阶。`tests/radar.test.ts` 回归部分成绩、跨首尾连接、缺项断开、完整闭合、真实零分、单点/空数据和对比系列；`artifacts/verify-radar-lines.cjs` 只读真实记录，验证三个页面及 390/320px 图表布局。图表缺项必须分别处理连线与闭合，不能以整体隐藏代替缺项处理。

## 2026-11-25 筛选栏下拉箭头间距

筛选栏单选下拉框用 CSS 静态箭头替代浏览器贴边箭头：距右侧 12px、图标 16px、文字右侧预留 40px。保留原生 select 的选项、键盘和筛选行为；系统高对比度模式恢复原生外观。作用域限于 `.toolbar` 中非多选、非列表框控件。桌面、390/320px、键盘及高对比度回归见 `artifacts/verify-select-spacing.cjs`。
