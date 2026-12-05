# MaskRiver

**安全、可验证、可恢复的数据脱敏工具。**

MaskRiver 是独立开发的 Go 数据脱敏与敏感信息治理项目，面向开发、测试与数据共享场景。它把敏感字段识别、只读预览、Ed25519 审批、执行脱敏、严格验证与本地故障恢复组织成一条可追踪的 CLI 工作流。

- **官网与演示：** https://haoyuehx.github.io/maskriver/
- **稳定版：** [v1.0.1](https://github.com/haoyuehx/maskriver/releases/tag/v1.0.1)（Linux amd64）
- **开发版本：** v1.1.0 候选（main，尚未发行；[验收记录](docs/releases/v1.1.0-acceptance.md)）
- **许可：** MIT

面向 **2026 开源行业解决方案创新赛 · 开源基础软件与解决方案赛道** 的参赛作品。当前发行包只构建 linux/amd64；其他 Linux 架构无发行包，仅部分目标在 CI 交叉编译，未运行测试。

## 官网与演示视频

产品展示网站提供可交互的产品介绍、五步流程、Streaming 与 Recovery 演示：

**https://haoyuehx.github.io/maskriver/**

网站集成了 4 分 20 秒的终版产品演示视频（1920×1080、H.264、中文配音、中文字幕）。

## 核心功能

- **敏感信息识别** —— 上下文与格式规则结合，覆盖 Email、URL、IP、UUID、中国身份证/手机号/银行卡/USCC/日期/城市/姓名/地址等 13 类规则；证据不足时保留 `UNKNOWN`，不当作安全结论。
- **安全审批** —— Ed25519 签名记录与精确 Plan 绑定；`--apply` 还需要 `--approved`、部署 trust file、历史目录和有效审批记录。
- **确定性脱敏** —— 支持格式约束替换与确定性 HMAC 策略，覆盖文本、数字、日期等多种字段类型。
- **严格验证** —— 全量无截断扫描、双向键集、行数、Schema、计划字段、计划外字段不变性与适配器完整性检查；失败即 fail-closed。
- **有界流式处理** —— SQLite-only 的分批读取、批次事务、资源预算与 Outbox 回执。
- **Checkpoint / Resume** —— Linux amd64 本地 SQLite 的中断恢复、只读 `status`、显式 `--resume` 与幂等重放。

## v1.1.0 新增成果（源码）

| 功能 | 说明 |
| --- | --- |
| 中文姓名识别 | 改进普通短文本误报与人员角色字段识别；固定 20 例评估 TP=8、FP=0、FN=0，非生产准确率 |
| SQLite UNIQUE 邮箱 | `mask --sqlite-unique-email` 显式启用，默认关闭；单表单列非空文本、fake_email@1、最多 1000 行及 512 KiB 初始数据库，整表单事务 |
| 严格验证 | 对计划表按主键对齐，检查未选字段不变，缺失或冲突失败 |
| JSON 报告 | `validate --strict --format json`，stdout 输出单个版本化对象，非通过返回非零退出码 |

UNIQUE 路径保留签名审批、原有约束、候选碰撞检测及整批回滚，不适用于 MySQL、Streaming 或 Resume。详见 [Quick Start](docs/guides/quickstart.md)。

## 工作流程

```text
Scan → Preview → Approve → Apply → Validate
```

1. **Scan** 抽取有界样本并分类字段。
2. **Preview** 只读生成计划，不写入目标副本。
3. **Approve** 由独立进程签发绑定计划的 Ed25519 审批记录。
4. **Apply** 仅在显式 `--apply` 和有效审批同时存在时写入计划字段。
5. **Validate** 重新核对 Schema、行数、键集、字段变化和完整性。

MaskRiver 提供 CLI 工作流，官网可交互展示其主要处理步骤。

## 技术亮点

- 冻结的 `pkg/contracts`（`APIRevision=m1a-v1`）与 SQLite/MySQL 适配器。
- SQLite 完整 M1 流程；MySQL 8.0.46 的 Scan/Preview/Approve/Apply/strict Validate 已在隔离 CI 中真实执行。
- MySQL 同一物理库拒绝基于 `@@server_uuid` + `DATABASE()`，而非仅比较 DSN 文本。
- SQLite `quick_check` + 数据库级 FK 检查；MySQL `CHECK TABLE ... QUICK` + 可见 FK orphan 检查。
- `m2-stream-v1` Outbox 与 `m2-recovery-v1` Checkpoint/Resume；批事务不等于整库原子性。
- 真实 SQLite/MySQL E2E、隔离 MySQL 8.0.46 CI、Ubuntu race、Windows/macOS 非流式 M1 测试。

## 支持范围与限制

| 能力 | 状态 |
| --- | --- |
| SQLite M1 CLI（多表、审批、验证） | 支持 |
| MySQL 8.0.46 M1 CLI | 支持（隔离 CI 验证） |
| SQLite Streaming / Outbox / Checkpoint / Resume | 支持（Linux amd64、rollback journal、`synchronous=FULL`） |
| MySQL Streaming / Recovery | 不支持 |
| Windows/macOS Streaming / Recovery | 不支持 |
| WAL Recovery | 不支持 |
| 持久映射 / 跨存储事务 | 不支持 |

- 本地 trust file + reviewer key 不是 RBAC；同时控制两者的操作者可自行批准。
- 历史目录整体回滚或撤销回滚不可检测。
- MySQL strict 不校验 CHECK 表达式、唯一重复或未触及表，也不是整库/复制一致性检查。
- 其他 MySQL 版本、Windows/macOS MySQL 运行时未验证。

## 安装与 Quick Start

从 [v1.0.1 Release](https://github.com/haoyuehx/maskriver/releases/tag/v1.0.1) 下载 Linux amd64 包，先验证归档 SHA-256：

```sh
curl -LO https://github.com/haoyuehx/maskriver/releases/download/v1.0.1/maskriver-v1.0.1-linux-amd64.tar.gz
curl -LO https://github.com/haoyuehx/maskriver/releases/download/v1.0.1/SHA256SUMS
sha256sum -c SHA256SUMS
tar -xzf maskriver-v1.0.1-linux-amd64.tar.gz
cd maskriver-v1.0.1-linux-amd64
./maskriver --version
./maskriver --help
```

从源码构建：

```sh
go build -o bin/maskriver ./cmd/maskriver
go test ./...
go vet ./...
```

SQLite 快速开始见 [Quick Start](docs/guides/quickstart.md)；MySQL 见 [MySQL 教程](docs/guides/mysql.md)。

## 验证与测试证据

- v1.1.0 候选：四项开题任务 #112–#115 均已完成，PR #122 完成分支集成，PR #123 的 7 项 CI 全部通过；[验收与发布门禁](docs/releases/v1.1.0-acceptance.md)。
- 历史 SQLite Runner 规模测试：42 次合成实验全部通过验证；单 Worker 1 万、10 万、100 万行完整流程分别为 2.121、15.180、145.856 秒（前两者为中位数，百万行为单次），最大采样 RSS 37.3 MiB。详见 [性能报告](docs/performance.md)，非 v1.1.0 新测结果。

- 历史及候选版本 CI 覆盖：Ubuntu/Windows/macOS 格式、测试、vet；Ubuntu race；隔离 MySQL 8.0.46 fixture/adapter/CLI；确定性发行包；bench 与 phase3-stress。
- M3-1：strict 完整性、Writer NULL 语义、审批时钟偏差；独立 Architecture/Security/QA PASS。
- M3-2：真实 MySQL CLI E2E；独立 Architecture/Security/QA PASS。
- M3-4：345 个生成式检测 case（210 正/135 负）与 5×100 脱敏不变量；仅合成评测，不是生产准确率。
- v1.0.1：WAL 目标拒绝修复；release binary 黑盒验证拒绝写入且主文件/行不变；发行资产公开下载后复核 SHA-256。
- v1.0.0 最终验收：独立 Review PASS，无未解决 P0/P1；发行资产在公开下载后复核 SHA-256。

证据入口：[Feature Matrix](docs/feature-matrix.md)、[测试计划](docs/test-plan.md)、[M3 验收](docs/m3/acceptance-matrix.md)、[v1.0.1 验收](docs/releases/v1.0.1-acceptance.md)。

## Contributors / 项目贡献者

感谢以下为项目提供代码与功能贡献的开发者：

| Contributor | Contribution Areas | Evidence |
| --- | --- | --- |
| [haoyuehx](https://github.com/haoyuehx) | 核心 CLI 与 Runner、数据库适配器集成、Streaming/Recovery、文档、发布与展示网站 | 主要 Git 提交与 PR；`cmd/`、`internal/`、`docs/`、`website/` |
| [emgps](https://github.com/emgps) | 脱敏策略与验证器提案 | PR #18、#32（已合并） |
| [whh-true](https://github.com/whh-true) | 确定性脱敏策略 | PR #26（已合并）；commit `498dd7f` |
| [HerrscherofSentience555](https://github.com/HerrscherofSentience555) | SQLite/MySQL 数据库适配器 | PR #16（已合并）；commit `b8c9c5f` |

## Development & Contribution

项目通过 GitHub Issue、Pull Request 和 CI 管理开发与验收。欢迎通过 Issue 和 PR 参与。

## 文档

- [产品展示网站](https://haoyuehx.github.io/maskriver/) / [网站源码](website/)
- [操作指南与教程](docs/guides/README.md)
- [架构设计](docs/architecture.md) / [共享契约](docs/contracts.md)
- [Feature Matrix](docs/feature-matrix.md) / [测试计划](docs/test-plan.md)
- [v1.0.1 发行说明](docs/releases/v1.0.1.md) / [验收记录](docs/releases/v1.0.1-acceptance.md)
- [v1.0.0 发行说明](docs/releases/v1.0.0.md) / [验收记录](docs/releases/v1.0.0-acceptance.md)
- [M3 进度](docs/m3/progress.md) / [验收矩阵](docs/m3/acceptance-matrix.md)
- [竞赛交付材料](docs/competition/project-overview.md)：[核心功能](docs/competition/core-features.md)、[技术亮点](docs/competition/technical-highlights.md)、[演示指南](docs/competition/demo-guide.md)、[提交清单](docs/competition/submission-checklist.md)、[最终验收](docs/competition/final-acceptance.md)
- [来源与许可](docs/attribution.md) / [安全边界](docs/guides/security-model.md)

## License

MaskRiver 采用 [MIT](LICENSE)。第三方依赖保留各自许可，详见 [来源与许可说明](docs/attribution.md)。
