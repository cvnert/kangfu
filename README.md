# 康复临床实训平台

面向康复教学的实训系统，支持教师管理病例、班级、作业和成绩，学生完成康复问诊、康复评定、康复治疗及康复宣教。线上入口为 [wangteacher.top](https://wangteacher.top/)。

## 项目目录

| 目录 | 内容 |
| --- | --- |
| `rehab-web` | Vue 3、TypeScript 前端，提供教师和学生界面 |
| `rehab-server` | Go API、PostgreSQL 数据结构、迁移与测试 |
| `rehab-agent` | Python Agent，负责患者对话、出题、评分和教学分析 |
| `rehab-device` | 可选设备端，包括电脑语音问诊、USB 屏幕桥接和 ESP32 固件 |
| `docs/updates` | 更新报告 |

## 最近更新

2026 年 12 月 24 日，`rehab-journey` 功能分支接入“康复全周期实训”侧边栏入口，支持教师发布阶段病例、学生连续完成问诊／初评／复评和教师复核能力成绩。已完成本地联调并部署到正式域名。详见[接入说明](docs/rehab-journey-integration.md)、[验收记录](docs/rehab-journey-acceptance.md)和[部署记录](docs/rehab-journey-deployment.md)。

2026 年 12 月 22 日新增了作答退回修改、独立重交期限、原记录保留与前后对照。专项训练支持题目和答题历史保存、错题复习、收藏及掌握标记，重练已保存题目无需重新调用 AI。顶部消息中心提供未读通知，教师可向指定班级发布公告。

详见 [更新报告（TXT）](docs/updates/2026-12-22.txt)。

## 本地运行

需要 Node.js 22.12 或以上版本、符合 `rehab-server/go.mod` 要求的 Go、Python，以及 PostgreSQL。按各服务的 `.env.example` 配置本地环境，真实密钥和数据库配置保存在本地 `.env`。

1. 在 `rehab-server` 中运行 `docker compose up -d postgres`，或使用已有 PostgreSQL。配置 `REHAB_DATABASE_URL` 与实际数据库一致。
2. 安装 Agent 依赖并配置兼容 OpenAI 的模型服务。

   ```powershell
   python -m pip install -r rehab-agent/requirements.txt
   powershell -ExecutionPolicy Bypass -File rehab-agent/run.ps1
   ```

3. 在另一终端启动 Go API。

   ```powershell
   powershell -ExecutionPolicy Bypass -File rehab-server/run.ps1
   ```

4. 在另一终端启动前端。

   ```powershell
   cd rehab-web
   npm ci
   npm run dev
   ```

浏览器打开 `http://127.0.0.1:5173/app/`。默认 API 端口为 8100，Agent 端口为 8101。Go 服务启动时创建所需表并应用内置迁移，空数据库会初始化教学演示数据。

## 检查与构建

```powershell
npm --prefix rehab-web test
npm --prefix rehab-web run build
go -C rehab-server test ./...
cd rehab-agent
python -c "import sys,unittest; sys.path.insert(0,'.'); r=unittest.TextTestRunner(verbosity=2).run(unittest.defaultTestLoader.discover('tests')); sys.exit(not r.wasSuccessful())"
```

Go 数据库集成测试需要设置 `REHAB_TEST_DATABASE_URL` 并初始化专用测试库。前端产物位于 `rehab-web/dist/`，生产环境默认部署在 `/app/`，通过同源 `/v1/` 访问 Go API。

设备端使用方法和硬件要求见 [设备端说明](rehab-device/README.md)。其硬件与语音运行环境独立配置。

## 源码范围

本仓库保存应用源码、测试、依赖清单和示例配置。旧 HTML 学生端与教师端留在本地。数据库备份、软著资料包、模型文件、运行密钥和本地构建缓存均不纳入版本控制。
