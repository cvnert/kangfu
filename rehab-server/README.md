# 康复临床实训平台服务端

PostgreSQL + Go `net/http` 服务，为 `rehab-web` 中的学生端、教师端及可选设备端提供 API。

## 启动 PostgreSQL

```powershell
docker compose up -d postgres
```

默认连接串：`postgresql://rehab_app:rehab_dev@127.0.0.1:5432/rehab_platform`。也可以通过 `REHAB_DATABASE_URL` 覆盖。首次启动会自动建表并写入演示账号、分类、病例和评分维度。

## 启动服务

```powershell
.\run.ps1
```

服务地址：`http://127.0.0.1:8100`。接口路径与原型对接说明保持一致，教师端前缀为 `/v1/teacher`，学生端为 `/v1/student`，登录接口为 `/v1/auth/login`。

演示账号：教师 `teacher / 123456`，管理员 `admin / 123456`，学生学号 `20260001 / 123456`。

响应统一为 `{ "data": ... }`，错误为 `{ "error": { "code", "message" } }`。

原来的 Python 实现已保存在 `legacy-python/`，当前启动入口只使用 Go。

内置 `case_demo` 是明确标注的教学虚拟病例，其固定背景保存在 `internal/store/demo-case.json`。生活动作和照护事实由病例提供，Agent 按这些事实回答；它们不是实际患者资料，也不是接口的 mock 响应。

启动时仅补齐仍与最初三项简略内容完全一致的内置病例。已编辑病例及其他病例不受影响；原记录保存在 `audit_logs`，动作名为 `expand_builtin_teaching_case`。需要回滚时可执行 `migrations/004_demo_case_rollback.sql`；后续启动不会再次覆盖回滚结果。
