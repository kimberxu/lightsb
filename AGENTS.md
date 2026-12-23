# lightsb 约束（必须遵从）

本仓库是 [SagerNet/sing-box](https://github.com/SagerNet/sing-box) 的 **stable fork**（GitHub 原生 fork：`kimberxu/lightsb`），
唯一功能改动：恢复「嗅探到的域名覆写连接目标地址」，通过 `action: sniff` 的 `override_destination` 字段实现。

本文件只放**必须遵从的约束、禁止事项、许可边界**。执行计划、命令、步骤、上游事实基线、当前进度在
`PLAN.md`（同目录），两者不重复。

## C1 身份与范围
- 非官方修改版：与 SagerNet 无关；公开分发规则见 C3。
- 只跟随上游发行版；基线锚定 `PLAN.md` §1 指定的 tag（当前试升级基线 `v1.15.0-beta.4`，**预发布 tag，仅试升级分支**；正式发布仍以最新稳定 tag 为准），**不用** `stable` 分支 HEAD。
- 改动前先复核 `PLAN.md` §1 表中的行号是否漂移（那些行号按基线 tag 记录）。
- 不新增第二个功能；不"顺手"改其它文件。
- 不把 upstream `testing`/`unstable` 合入 fork。
- 不恢复 legacy `inbound.sniff_override_destination` 字段。
- 不向上游提 issue/PR 索要该功能（维护者已明确拒绝，历史见 `PLAN.md` §1）。
- 不触碰 fork 网络关系：不向 `SagerNet/sing-box` 推任何 ref；`upstream` remote **只读**（仅 fetch / rebase 锚点）。

## C2 改动范围白名单
只允许改动下列文件（新增文件同样算改动）：

| 文件 | 允许的改动 |
|---|---|
| `option/rule_action.go` | 加 `OverrideDestination bool` JSON 字段 |
| `route/rule/rule_action.go` | `RuleActionSniff` 加回 `OverrideDestination bool` 字段（上游自 `v1.14.5` 起删除）+ `NewRuleAction` 接线 |
| `route/route.go` | **仅限** 3 处 `if action.OverrideDestination && M.IsDomainName(metadata.Domain) {…}` 覆写块（`PreMatch`、`actionSniff` stream 分支、`actionSniff` `finally`）：6 行覆写块逐字同构于上游 `5e613f94f` 删除的代码，另加 2 行 stale 解析地址清理（`DestinationAddresses = nil`；`v1.15+` 另 `DestinationAddressesRouteOnly = false`），每块共 8 行；除此之外零 diff，上游若再次改动该文件不得顺手跟随 |
| `docs/schema.json` | 由 `make schema` 重新生成，**禁止手工编辑** |
| `test/sniff_override_test.go` | 新增回归测试（用例见 `PLAN.md` §5.2，含 resolve → sniff override 场景） |
| `.github/workflows/*` | fork 自己的 CI：新增 `build-lightsb.yml`；上游 workflow 按 `PLAN.md` §4.2 处置 |
| `AGENTS.md`、`PLAN.md`、`.gitignore` | fork 基础设施 |

- 上游自 `v1.15` 起删除 `docs/configuration/`（`977ca22da` 将文档迁至 `sing-box.sagernet.org`）；本 fork **不恢复**该目录，`override_destination` 的说明以 `PLAN.md` §3/§5 为唯一真源。
- 补丁内容以 `PLAN.md` §3 为唯一真源；验收标准以 `PLAN.md` §5 为唯一真源。
- `route/route.go` 的 3 处覆写块只在**上游已删除**该逻辑时才由本 fork 自带（`PLAN.md` §6）；上游若恢复，优先回到零 diff。
- **禁止改动**：`route/route.go` 的覆写块之外的任何内容、`option/inbound.go` 的 legacy 字段、
  `release/*`、`constant/*`，以及白名单外任何其它源码/CI/文档（不"顺手清理"上游文件）。

## C3 许可、分发与环境
- 上游 `LICENSE` 为 GPLv3+，附加条款：`no derivative work may use the name or imply association with this application without prior consent`（原文见仓根 `README.md`）。
- **公开**发布二进制/Release：必须改名（如 `sing-box-1.15.0-beta.4-lightsb-linux-amd64.tar.gz`，不得使用上游命名与上游 Release 页面）、
  显式声明"非官方修改版，与 SagerNet 无关"、随包附 `LICENSE`。自用/内网分发可保持官方式文件命名。
- 不推送上游 tag；出包只用自有 tag `v<基线版本>-lightsb.N`（当前试升级 `v1.15.0-beta.4-lightsb.N`）。工作分支 `lightsb` 与 fork 上继承自上游的 tag 是两回事，
  不得用上游 tag（如 `v1.15.0-beta.4`）在本 fork 创建 Release。
- 改动/rebase 后**必须**重跑 `PLAN.md` §5 验收门（GitHub Actions 不是调试环境）。
- 低内存纪律：重编译/全量测试前先记录可用内存，重任务加内存上限并**串行**执行、不与 dev server 并行。
  Linux 宿主机（实测 ≈5 GiB，cgroup `memory.max = max`，见 `PLAN.md` §5.3）用 `systemd-run --user --scope -p MemoryMax=1G -- <cmd>` 包裹；
  无 `systemd-run` 的环境（如 Linux 容器/测试机 `vibe`、Windows 工作区）按 `PLAN.md` §5.3 的等价做法执行并如实记录。
  本机不是部署环境，任何"跑通"结论以实际命令输出为准。
