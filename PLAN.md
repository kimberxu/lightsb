# lightsb 执行计划

执行计划、命令、步骤、上游事实基线与进度。必须遵从的约束在 `AGENTS.md`。

## 1. 上游事实基线

全部条目均已实测（命令与结果附后），基线为 tag `v1.15.0-beta.4`（2026-12-23 复核；上一基线 `v1.14.7` 的摘要见 §1.1，完整记录在 `lightsb` 分支的 `62b86bcf4`）。

| 项 | 值 |
|---|---|
| 基线 tag | `v1.15.0-beta.4`（上游**预发布** tag，2026-12-19 22:12 +0800），commit `cabe4b2386ce26fac20e9309bc1e59d45e84170d`；这是**试升级分支** `trial/v1.15.0-beta.4` 的基线，正式分支 `lightsb` 仍锚 `v1.14.7` |
| 上游 `stable` HEAD | `9ec0aff35`（`Fix WebSocket client Host header fallback to TLS server name`），比 `v1.15.0-beta.4` 多 **2** 个未发布提交（`94d6bf110`、`9ec0aff35`）；**仍不用** `stable` HEAD 当基线 |
| 移除提交 | `8ae93a98`（"Remove overdue deprecated features"，最早出现于 `v1.13.1`）、`6913b11e`（"Reject removed legacy inbound fields…"，最早出现于 `v1.13.4`），二者仍是 `v1.15.0-beta.4` 祖先 |
| **上游删除覆写逻辑** | `5e613f94f`（"Remove unused sniff override destination"，最早出现于 `v1.14.5`）——`v1.15.0-beta.4` 的 `route/route.go` 与该字段仍不存在（`git grep OverrideDestination v1.15.0-beta.4 -- route/ option/` 仅命中 `option/inbound.go:73` 的 legacy `SniffOverrideDestination`），**故 3 处覆写块仍由本 fork 自带**（§3、§6） |
| 消费逻辑位置 | `route/route.go` 3 处（**本 fork 自带**，行号按 `v1.15.0-beta.4` + §3 补丁）：`405` / `779` / `907`，每块 8 行 = 6 行覆写（`metadata.Destination = M.Socksaddr{Fqdn: metadata.Domain, Port: …}`）+ `metadata.DestinationAddresses = nil` + `metadata.DestinationAddressesRouteOnly = false`。`M` = `common/metadata`，`route.go:28` import 别名 |
| 断点位置（上游 `v1.15.0-beta.4`） | `option/rule_action.go:317-321` `RouteActionSniff` 无该 JSON 字段（`Sniffer`/`Timeout` 在 `:318-319`）；`route/rule/rule_action.go:81-87`（`case C.RuleActionTypeSniff`）`NewRuleAction` 不赋值；`:462-470` `RuleActionSniff` 无 `OverrideDestination` 字段 |
| 字段定义（补丁后） | `option/rule_action.go:320` `OverrideDestination bool`（JSON `override_destination`）；`route/rule/rule_action.go:85` 接线、`:468` 字段（无 `Deprecated` 注释） |
| **1.15 解析地址相关变化（DestinationAddresses）** | 上游 `cabe4b238`（"Support route-only domain resolution"）为 resolve 增加 `RouteOnly`：`option/rule_action.go:324`、`adapter/inbound.go:90-91`（`DestinationAddresses`/`DestinationAddressesRouteOnly`）、`route/route.go:929` `actionResolve` 写入两字段、`:196` `resolveOutbound` 对 `RouteOnly && !outboundRequiresIP` 清空地址、`:471-475` `applyRouteOptionsOverride` 在 `override_address` 时清空两字段。`route/rule/rule_item_cidr.go:84-90` 在 Destination 为域名且 `DestinationAddresses` 非空时按旧地址匹配；`route/conn.go:116-125`（TCP parallel/serial）、`:209-218`（UDP）、`:239-241`（packet）在 `DestinationAddresses` 非空时优先拨旧地址 |
| 1.15 语义结论 | 嗅探覆写把 `Destination` 换成域名后，若遗留 `DestinationAddresses`，后续 `ip_cidr` 仍按旧解析 IP 匹配、出站仍拨旧 IP，与 `override_destination` 语义直接矛盾。故 fork 在 3 处覆写块内同步清空 `DestinationAddresses` 与 `DestinationAddressesRouteOnly`（与上游 `override_address` 路径一致，§3） |
| 上游立场 | Issue #2407 `closed/not_planned`、#2503 `closed/duplicate`、#2919 `closed/duplicate`、#3982 `closed/completed`、#4211 `closed/not_planned`（2026-12-03 实测）；PR #2505 同构、`closed` 未 `merged`。**不要向上游提 PR**；`5e613f94f` 是这一立场的后续动作 |
| 替代品不存在 | `route-options` 的 `override_address`/`override_port` 只接受**静态**地址（`option/rule_action.go:184` `OverrideAddress string`），无法表达运行期嗅探出的域名 |
| 依赖可用性 | 根 `go.mod` 的 sing 为 `v0.9.7-0.20261219001901-c2d2d0790875`，`M.IsDomainName` 仍存在；`route.go:28` 仍 import `M` |
| 上游 worktree 事实 | `v1.15.0-beta.4` 的 `docs/` 只剩 `docs/schema.json`（`docs/configuration/` 已由 `977ca22da` "Move documentation to sing-box.sagernet.org" 删除），其 `docs/schema.json` 中 `override_destination` 出现 **0** 次；`.gitignore:21-22` 仍是 `CLAUDE.md`/`AGENTS.md`（fork 文档必须 `git add -f`） |
| 构建/CI 事实（`v1.15.0-beta.4`） | `go.mod` `go 1.26.11`（无 `toolchain` 行）；上游 CI Go **`1.27.5`**（`build.yml:57,148`，`test.yml` matrix `~1.26`/`~1.27` × 3 OS）；`CRONET_GO_VERSION` = `29b0a1b87e3eef112ebb24164ec096418aeb139b`；`DEFAULT_BUILD_TAGS` **仍含** `with_naive_outbound`（去掉了 `with_gvisor`/`with_ccm`/`with_ocm`，新增 `with_ikev2`/`with_sstp`），`DEFAULT_BUILD_TAGS_OTHERS` 不含 naive；`test/go.mod` `go 1.26.11` 已与根同步；上游 `.github/workflows/` 为 5 个（`stale.yml` 已删）；`Makefile:33-34` schema 目标与 `TAGS=DEFAULT_BUILD_TAGS_OTHERS` 未变 |

复核命令（需要时重跑）：

```bash
git rev-list --count v1.15.0-beta.4..upstream/stable              # 2
git merge-base --is-ancestor 5e613f94f v1.15.0-beta.4 && echo YES # YES
git grep -n 'OverrideDestination' v1.15.0-beta.4 -- route/ option/  # 仅 option/inbound.go:73 legacy 字段
git grep -n 'OverrideDestination' -- route/route.go route/rule/rule_action.go
git merge-base --is-ancestor 6913b11e v1.15.0-beta.4 && echo YES
git ls-tree --name-only v1.15.0-beta.4 docs/                      # schema.json
git show v1.15.0-beta.4:docs/schema.json | grep -c override_destination  # 0
```

### 1.1 历史基线（`v1.14.7`，2026-12-03 复核，仍为 `lightsb` 分支基线）

- 基线 tag `v1.14.7`，commit `36c518d82febfc36a2ce65ab5557ab14948e9afa`；`stable` HEAD 与该 tag 同一提交；`go.mod` `go 1.26.0`；上游 CI Go `1.26.11`；`CRONET_GO_VERSION` = `ccefd17767e7b91299e0d54a6b1bb0468cf9173f`。
- 当时 `docs/configuration/route/rule_action{,.zh}.md` 仍在（fork 曾添加 `override_destination` 说明，自 `v1.15` 起随上游目录迁移删除）；覆写块行号 `387/765/887`（6 行/块）。
- 详细表格、冲突经过与验收记录在 `lightsb` 分支头 `62b86bcf4` 的 `PLAN.md`（`git show lightsb:PLAN.md`）；已发布 `v1.14.7-lightsb.1`。

## 2. 分支策略

**结论：`kimberxu/lightsb` 是 GitHub 原生 fork（继承上游全部 ref），fork 上只保留两个 ref——`stable`（rebase 锚点）与 `lightsb`（唯一工作分支，基线为 `v1.14.7`）；其余 39 个继承分支全部删除，默认分支设为 `lightsb`。另有已推送的试升级分支 `trial/v1.15.0-beta.4`（基线 `v1.15.0-beta.4`，见 §2.6）。**

### 2.1 仓库拓扑（实测）

```
upstream = https://github.com/SagerNet/sing-box.git   (default branch: testing, 只读)
origin   = https://github.com/kimberxu/lightsb.git    (GitHub fork: fork=true, parent=source=SagerNet/sing-box)

fork 分支  stable   ← 上游 stable 线镜像，仅 rebase 锚点/升级判断，**不在其上开发**
          lightsb  ← 唯一工作分支，基线 = tag v1.14.7，默认分支
  └─ 36c518d8  Bump version (= v1.14.7)                      ← 基线
     cabce340  docs: rewrite fork docs for lightsb            ← commit 0
     6a320ef6  docs: record fork branch pruning               ← commit 1
     4933d553  sniff: restore override_destination for sniff action  ← commit 2（§3 的 option/rule_action.go + route/rule + 文档 + schema + §5.2 测试）
     e6f707a1  ci: fork-owned build and test workflows        ← commit 3（§4.2）
     ce588276 / 70352899 / 87193341 / b6f4500f / 45f86ebd / fa58dd8a ← 2026-10-01 的进度与 CI 修正（rebase 后的新 sha）
     55b557c1  chore: ignore .workbuddy directory             ← 2026-12-03
     a8d3e204  ci: bump build baseline to v1.14.7 and Go 1.26.11
     20d353a1  route: restore sniff override destination consumption   ← §3 的 route.go 三块（上游 5e613f94f 已删）
     f726b4bf  ci: run the full PLAN section 5 acceptance gate in test.yml
     c435a175  docs: move the fork baseline to v1.14.7 and allow the route.go override blocks
     4f32adf0  ci: make the fail-before and pass-after regression controls non-vacuous   ← 有效验收 run 47111208630 的 head
     (docs)    §7 记录 CI 验收结果
fork tag   v1.14.7-lightsb.1  ← 已打（2026-12-03，annotated tag `2e6ccb52`，指向 `50a770074` = 验收通过的 `4f32adf0f` 之上一个纯文档提交）
本地备份    backup/lightsb-v1.14.2-pre-rebase → 053986f02（rebase 前的旧头，仅本地，用于回滚）
```

> 2026-10-01 各条目里的旧 sha（`2994aedb`/`9210529f`/`8fcd24c7`/`8dd73986`/`464c452d`/`9cef805a`/`27fa7c57`…）是 **rebase 前（v1.14.2 基线）的 sha**，
> 2026-12-03 rebase 后已改写为新 sha，内容不变。已发布的 `v1.14.2-lightsb.1` Release 指向旧提交 `27fa7c57`（origin 上该对象仍在），不受影响。

fork 现状（实测，2026-10-01）：**`heads = 2`（`lightsb` 默认分支 + `stable` 镜像）**、`tags = 632`（全部继承自上游、
非我方推送）、`fork=true`（parent/source = `SagerNet/sing-box`）、public、`has_issues=false`；
`git ls-remote --symref origin HEAD` → `ref: refs/heads/lightsb`。

工作副本（2026-12-03 起）：`D:\PyCharm_projects\lightsb`（**Windows**，完整克隆、非 shallow；`origin` = fork，无 `upstream` remote，本机**无 `gh`**，查询上游 Release 用 `https://api.github.com/repos/SagerNet/sing-box/releases/latest`）。
历史工作副本为 Linux 上的 `/root/workspace/lightsb/repo`（shallow clone，`--no-tags`）。
本机 PortableGit 的系统配置 `core.autocrlf=true`（工作区 CRLF、索引 LF，`git ls-files --eol` 为 `i/lf w/crlf`）；每次改动后用 `git diff --stat v<基线tag>` 与 `git diff --check` 核对无换行噪音。
需要比对上游时用只读方式拉 ref（**只拉到本地，任何上游 tag/ref 都不得推送**）：

```bash
git fetch --no-tags https://github.com/SagerNet/sing-box.git stable:refs/remotes/upstream/stable
git fetch --no-tags https://github.com/SagerNet/sing-box.git refs/tags/v1.14.7:refs/tags/v1.14.7
```

本机现有本地只读 ref：`upstream/stable`（`9ec0aff35`）、tag `v1.14.2`~`v1.15.0-beta.4`；工作副本当前检出 `trial/v1.15.0-beta.4`（2026-12-23 起）。

### 2.2 建分支与删分支（顺序不可颠倒）

```bash
# 1) 取全量 ref，建以 tag v1.14.2 为基线的工作分支
git -C repo fetch origin --prune
git -C repo switch -c lightsb v1.14.2
# 2) fork 文档改写（.gitignore:22 忽略 AGENTS.md，必须 -f）
git -C repo add -f AGENTS.md PLAN.md
git -C repo commit -m "docs: rewrite fork docs for lightsb"
git -C repo push -u origin lightsb

# 3) 先改默认分支，再删其余（默认分支被删会报错）
gh api -X PATCH repos/kimberxu/lightsb -f default_branch=lightsb

# 4) 保留 stable + lightsb，删除其余所有继承分支
#    注意：REST 的 ref 路径必须对 '/' 做完整百分号编码；gh api 只替换 '-' 不编码 '/'
#    （曾用 gh api -X DELETE .../heads/dependabot/go_modules/xxx 实测 422 Reference does not exist）
python3 - <<'PY'
import subprocess, urllib.parse
names = subprocess.run(["gh","api","repos/kimberxu/lightsb/branches","--paginate","--jq",".[].name"],
                       capture_output=True, text=True, check=True).stdout.split()
for b in [n for n in names if n not in ("lightsb","stable")]:
    gh = f"repos/kimberxu/lightsb/git/refs/heads/{urllib.parse.quote(b, safe='')}"
    r = subprocess.run(["gh","api","-X","DELETE",gh], capture_output=True, text=True)
    print("deleted" if r.returncode==0 else f"FAIL {b} {r.stderr.strip()[:80]}", b)
PY
# 另法（不改默认分支也能删，git 会原生编码 '/'）：git push origin --delete a b c
```

> 实测教训：整批 `git push origin --delete <40 个含 '/' 的分支>` 在本机跑了 900s 未返回；`gh api` 单条串行 38 个约 75s 完成。
> 批量删除前**必须**先确认默认分支不是待删分支，否则该条必失败。

`stable` 保持为上游镜像（fork 的 ref 不会自动跟随上游），升级判断前刷新：

```bash
git -C repo fetch upstream --prune
git -C repo merge-base --is-ancestor origin/stable upstream/stable && echo FF-able
git -C repo push origin upstream/stable:stable                       # 能快进就这样推
# 不能快进时（上游重写过 stable，见下）用带精确期望值的强制覆盖，只动这一个 ref：
git -C repo push --force-with-lease=stable:<origin/stable 当前 sha> origin upstream/stable:stable
git -C repo rev-list --count lightsb..upstream/stable   # 是否该换基线见 §2.4
```

**上游会重写 `stable`**（2026-12-03 实测）：fork 上 2026-10-01 的镜像 `777dec2b` 不是新 `stable` `36c518d8` 的祖先——
merge-base 为 `4537a1ac0`，旧镜像独有 19 个提交，其中 12 个已以新 sha 存在于新 stable（`git cherry upstream/stable origin/stable` 为 `-`），
另 7 个是上游自己丢弃的（`5bc47e64` systemd-resolved、`a8fbf4b0`、`7a9b35fb`、`7086db1a`、`a781ae65`、`f43d07fa`、`bcab12b1`，均非我方提交）。
所以"仅快进"不成立；镜像分支不含本 fork 的任何工作，强制覆盖是安全的，但必须 `--force-with-lease` 并核对被覆盖的提交全是上游的。
当前 fork `stable` = `36c518d82`（= `v1.14.7`）。

### 2.3 tag 与 Release 纪律

- fork 上现有 632 个 tag **全部是上游自己的 ref**（fork 继承，非我方推送）；**不要再推任何上游 tag**，也不要基于它们建 Release。
- 出包只用自有 tag `v<基线版本>-lightsb.N`（`lightsb` 分支当前 `v1.14.7-lightsb.N`；试升级分支对应 `v1.15.0-beta.4-lightsb.N`，匹配 §4.2 的 `v*-lightsb.*` 触发器）。
- 删除分支**不影响** tag 与 fork 关系；重置 fork 关系没必要，也不要做（会丢 `stable` 锚点）。

### 2.4 为什么基线用 **tag** 而不是 `stable` 分支 HEAD

`stable` HEAD 可能比最新 tag 多若干未发布提交（2026-10-01 实测：比 `v1.14.2` 多 20 个；2026-12-03 实测：与 `v1.14.7` 为同一提交，0 个）。若基于它构建，二进制会含发行版之后的修复却仍标旧版本号 —— **版本号说谎**，
与"只针对最新稳定发行版"矛盾，排查失去基准。因此**基线锚定最新稳定 tag（正式分支当前 `v1.14.7`），构建锚定同一 tag**；
`stable` 只用于判断"是否该升级基线"。（试升级分支按 §2.6 以 `v1.15.0-beta.4` 为基线验证，未替代该规则。）

### 2.5 升级到新稳定版的流程

```bash
git fetch upstream --tags
git checkout lightsb
git rebase --onto v1.14.8 v1.14.7 lightsb   # 把补丁搬到新 tag
git diff v1.14.8 --stat                     # 只允许 AGENTS.md §C2 白名单文件
git tag v1.14.8-lightsb.1
git push origin lightsb v1.14.8-lightsb.1   # rebase 改写历史，需 --force-with-lease，先征得同意
```

`VERSION` 输入同步改为新版本号（`build-lightsb.yml` 的 `default`、Release note 的基线 tag、注释），Go 版本对齐上游 `build.yml` 的 `go-version`。**§5 验收门必须在新基线重跑**，尤其 §5.2 的 fail-before/pass-after。

**先干跑**：在临时 worktree 里以游离 HEAD 跑一遍 rebase，摸清冲突点再动工作分支（2026-12-03 的做法：`git worktree add --detach <tmp> lightsb` → 在其中 `git rebase --onto v1.14.7 v1.14.2` → 完事 `git worktree remove`，不产生任何分支 ref）。

2026-12-03 从 `v1.14.2` 升到 `v1.14.7` 的实况（10 个 fork 提交，2 处冲突，其余干净）：

| 提交 | 冲突 | 解法 |
|---|---|---|
| 补丁提交 `sniff: restore override_destination …` | `route/rule/rule_action.go` 的 `RuleActionSniff` 字段块（上游已删字段） | 保留本 fork 的 `OverrideDestination bool` 字段；`option/rule_action.go`、`docs/schema.json`、两份文档均自动合并且结果正确 |
| CI 提交 `ci: fork-owned build and test workflows` | `build.yml`/`docker.yml`/`linux.yml` 为 modify/delete（上游改过、我方删） | `git rm` 三个文件 |
| 同上 | `test.yml` 内容冲突（上游只是去掉矩阵里的 `~1.25`） | 取 fork 版（`git checkout --theirs`） |

rebase 后 `route/route.go` 对 `v1.14.7` 零 diff —— 因上游已删消费逻辑，功能此时是**死代码**；必须紧接着按 §3 补回 3 块才能跑 §5。

### 2.6 试升级记录：`v1.15.0-beta.4`（2026-12-23，`trial/v1.15.0-beta.4`）

从 `lightsb` 头 `62b86bcf4` 建 `trial/v1.15.0-beta.4`，`git rebase --onto v1.15.0-beta.4 v1.14.7` 重放 fork 的 18 个提交。2026-12-23 已推送：`origin/lightsb` = `2f59d4eab`、`origin/trial/v1.15.0-beta.4` = `ff44eaa59`（推 `lightsb` 触发 Test workflow run `51259954351`，查询时 in_progress；trial 分支不在 `test.yml` 的 `push.branches` 内，需手动触发才跑）。

| 文件 | 情况 | 处置 |
|---|---|---|
| `docs/configuration/route/rule_action{,.zh}.md` | 上游 `977ca22da` 删除 / fork 修改 | 试升级分支中删除（1.15 仓库 docs 只剩 `schema.json`）；C2 移除这两项 |
| `option/rule_action.go` | `RouteActionSniff.Sniffer` 的 enum 行被上游改过 | 保留新 enum，加回 `OverrideDestination`（行 `320`） |
| `route/rule/rule_action.go` | — | 自动合并成功，无冲突（接线 `:85`、字段 `:468`） |
| `route/route.go` | — | 3 处覆写块干净应用，无冲突（`405`/`779`/`907`） |
| `.github/workflows/*` | 上游改了 `build`/`docker`/`linux`/`test`，fork 删除四个 | 保持 fork 删除；`test.yml` 取 fork 版 |

适配与后续提交：

- `635f5ef19 test: adapt ip_cidr rule option to Prefixable list for 1.15`：测试的 `ip_cidr` 选项在 1.15 改为 `badoption.Listable[*badoption.Prefixable]`。
- `417a63ab4 route: drop stale resolved addresses on sniff override`：3 处覆写块各加 2 行清理（`DestinationAddresses`/`DestinationAddressesRouteOnly`）+ §5.2 新增两个 resolve 回归用例（理由见 §1「1.15 语义结论」）。
- `5eba83318 ci: align workflows with the v1.15.0-beta.4 baseline`：两个 workflow 的 Go 改为上游 `build.yml` 的 `1.27.5`；`build-lightsb.yml` 默认版本改 `1.15.0-beta.4`、tag 解析正则支持预发布（`v1.15.0-beta.4-lightsb.N -> 1.15.0-beta.4`）、release note 基线改 `v1.15.0-beta.4`。
- `DEFAULT_BUILD_TAGS` 在 1.15 **仍含** `with_naive_outbound`，`build-lightsb.yml` 无需追加；`test.yml` 用 `DEFAULT_BUILD_TAGS_OTHERS`（不含 naive），与上游一致。
- 文档收尾：本文件、`AGENTS.md` 基线改为 `v1.15.0-beta.4`（C2 去除 docs 两项、放行清理行）。
- `lightsb` 分支同步（`2f59d4eab route: drop stale resolved addresses on sniff override`）：仅清 `DestinationAddresses`（1.14.7 无 `RouteOnly`），新增同两个 resolve 用例（`ip_cidr` 用 v1.14.7 的 `[]string`）；`vibe` 验收 build ./...、vet、3 用例 PASS，还原清理行后两个新用例 FAIL。
- **Linux 测试机 `vibe` 验收（2026-12-23，Go 1.26.11 自动工具链，`GOMAXPROCS=3`，串行）**：
  `go build -tags "$(cat release/DEFAULT_BUILD_TAGS_OTHERS)" -ldflags "$(cat release/LDFLAGS)" ./...` 通过；
  `go vet -tags ... ./option/... ./route/...` 通过；schema 重生成与 `docs/schema.json` `cmp` 字节一致；
  补丁反向 `git apply --check -R` 通过、`git diff --check` 干净；`sing-box check` 正对照 rc=0、负对照 rc=1
  （`json: unknown field "unknown_field_for_negative_control"`）；3 个回归用例全 PASS（0.27/0.32/0.28s）；
  反向对照：仅还原 6 行清理 → 两个新用例 FAIL、旧用例 PASS，接线改 `false` → 三个用例全 FAIL；
  `route.go` 6 行核心与 `5e613f94f` 删除内容 `diff` 无输出。Windows 本机只做 git/只读检查（§5.3）。

## 3. 补丁规范（唯一真源）

> `make schema` 会用 `TAGS = DEFAULT_BUILD_TAGS_OTHERS`（`Makefile:3` 默认值；**不含** `with_naive_outbound`）
> 执行 `go run -ldflags "$(LDFLAGS_SHARED)" --tags "$(TAGS)" ./cmd/sing-box schema -o docs/schema.json`（`Makefile:33-34`），
> 是一次完整 go run 编译，属重任务：在 Linux 测试机（`vibe`）或 CI 上执行，Windows 本机不跑（§5.3）。
> 生成后 diff 相对 `v1.15.0-beta.4` 应只多出 `override_destination` 一个布尔字段（1.15 基线中该词 0 次；补丁后 `+3` 行、出现 1 次，2026-12-23 实测）。

补丁内容（对 `v1.15.0-beta.4` 生效；2026-12-23 由 `git diff v1.15.0-beta.4 -- <三个文件>` 生成）。
与 `v1.14.7` 时代的区别：
- `route/route.go` 的 3 个 hunk 仍**必须由本 fork 自带**（上游 `5e613f94f` 已删，见 §1），每块 8 行 = 6 行覆写 + 2 行 stale 地址清理（共 24 行）；
- `option/rule_action.go` 的 `RouteActionSniff.Sniffer` enum 在 1.15 有变化，补丁按新行改写；
- 不再带 `//goland:noinspection GoDeprecation` 注释行（字段已不是 deprecated）。

```diff
diff --git a/option/rule_action.go b/option/rule_action.go
index f95eaef17..3f7480d23 100644
--- a/option/rule_action.go
+++ b/option/rule_action.go
@@ -315,8 +315,9 @@ func (r *RejectActionOptions) UnmarshalJSONContext(ctx context.Context, bytes []
 }
 
 type RouteActionSniff struct {
-	Sniffer badoption.Listable[string] `json:"sniffer,omitempty" enum:"tls,http,quic,dns,stun,wireguard,tailscale-disco,bittorrent,dtls,ssh,rdp,ntp"`
-	Timeout badoption.Duration         `json:"timeout,omitempty"`
+	Sniffer             badoption.Listable[string] `json:"sniffer,omitempty" enum:"tls,http,quic,dns,stun,wireguard,tailscale-disco,bittorrent,dtls,ssh,rdp,ntp"`
+	Timeout             badoption.Duration         `json:"timeout,omitempty"`
+	OverrideDestination bool                       `json:"override_destination,omitempty"`
 }
 
 type RouteActionResolve struct {
diff --git a/route/route.go b/route/route.go
index 754e3508f..74b37046a 100644
--- a/route/route.go
+++ b/route/route.go
@@ -402,6 +402,14 @@ func (r *Router) PreMatch(metadata adapter.InboundContext, firstPacket []byte) a
 				}
 				continue
 			}
+			if action.OverrideDestination && M.IsDomainName(metadata.Domain) {
+				metadata.Destination = M.Socksaddr{
+					Fqdn: metadata.Domain,
+					Port: metadata.Destination.Port,
+				}
+				metadata.DestinationAddresses = nil
+				metadata.DestinationAddressesRouteOnly = false
+			}
 			if metadata.Domain != "" && metadata.Client != "" {
 				r.logger.DebugContext(ctx, "sniffed packet protocol: ", metadata.Protocol, ", domain: ", metadata.Domain, ", client: ", metadata.Client)
 			} else if metadata.Domain != "" {
@@ -768,6 +776,14 @@ func (r *Router) actionSniff(
 		metadata.SnifferNames = action.SnifferNames
 		metadata.SniffError = err
 		if err == nil {
+			if action.OverrideDestination && M.IsDomainName(metadata.Domain) {
+				metadata.Destination = M.Socksaddr{
+					Fqdn: metadata.Domain,
+					Port: metadata.Destination.Port,
+				}
+				metadata.DestinationAddresses = nil
+				metadata.DestinationAddressesRouteOnly = false
+			}
 			if metadata.Domain != "" && metadata.Client != "" {
 				r.logger.DebugContext(ctx, "sniffed protocol: ", metadata.Protocol, ", domain: ", metadata.Domain, ", client: ", metadata.Client)
 			} else if metadata.Domain != "" {
@@ -888,6 +904,14 @@ func (r *Router) actionSniff(
 		}
 	finally:
 		if err == nil {
+			if action.OverrideDestination && M.IsDomainName(metadata.Domain) {
+				metadata.Destination = M.Socksaddr{
+					Fqdn: metadata.Domain,
+					Port: metadata.Destination.Port,
+				}
+				metadata.DestinationAddresses = nil
+				metadata.DestinationAddressesRouteOnly = false
+			}
 			if metadata.Domain != "" && metadata.Client != "" {
 				r.logger.DebugContext(ctx, "sniffed packet protocol: ", metadata.Protocol, ", domain: ", metadata.Domain, ", client: ", metadata.Client)
 			} else if metadata.Domain != "" {
diff --git a/route/rule/rule_action.go b/route/rule/rule_action.go
index 890e74dfe..8327d0b4d 100644
--- a/route/rule/rule_action.go
+++ b/route/rule/rule_action.go
@@ -80,8 +80,9 @@ func NewRuleAction(logger logger.ContextLogger, action option.RuleAction) (adapt
 		return &RuleActionHijackDNS{}, nil
 	case C.RuleActionTypeSniff:
 		sniffAction := &RuleActionSniff{
-			SnifferNames: action.SniffOptions.Sniffer,
-			Timeout:      time.Duration(action.SniffOptions.Timeout),
+			SnifferNames:        action.SniffOptions.Sniffer,
+			Timeout:             time.Duration(action.SniffOptions.Timeout),
+			OverrideDestination: action.SniffOptions.OverrideDestination,
 		}
 		return sniffAction, sniffAction.build()
 	case C.RuleActionTypeResolve:
@@ -463,6 +464,8 @@ type RuleActionSniff struct {
 	StreamSniffers []sniff.StreamSniffer
 	PacketSniffers []sniff.PacketSniffer
 	Timeout        time.Duration
+	// Override the connection destination with the sniffed domain name.
+	OverrideDestination bool
 }
 
 func (r *RuleActionSniff) Type() string {
```

**补丁是带上下文行的标准 unified diff，整块原样粘贴**（去掉 ```diff 围栏）；`diff --git` / `---` / `+++` 头都保留，不要删行、不要在 hunk 之间插空行。

验证（去围栏后粘贴整块）：

```bash
cd repo && git apply --check - <<'PATCH'   # 期望 rc=0、无输出
…（上面的 diff，去掉 ```diff 围栏）…
PATCH
```

配置形态（与上游 deprecated 字段语义一致：仅在嗅探成功且 `M.IsDomainName` 成立时把 `Destination` 换成域名，**端口不变**）：

```json
{ "action": "sniff", "override_destination": true }
```

语义边界（以代码事实为准）：
- 无 SNI/Host（如连字面 IP 且客户端不发 SNI）时嗅探失败，不覆写；`M.IsDomainName` 是 `//go:linkname` 到 `net.isDomainName`
  （`sing@v0.9.7-…/common/metadata/domain.go`；实现在 Go 运行时 `net/dnsclient.go`），**只做 RFC1035 语法校验**：
  字符集 `a-zA-Z0-9_-`、标签 ≤63、总长 ≤254、无前导/连续点、末段非空。**无后缀黑名单**——`foo.onion` 会通过，
  `.onion` 是被"前导点"语法拒绝而非因 `onion`。嗅探出的 `metadata.Domain` 只要语法合法即覆写。
- 覆写点 3 处（行号按 `v1.15.0-beta.4` + §3 补丁，本 fork 自带）：`route.go:405`（`PreMatch`，UDP 首包）、`:779`（`actionSniff` 的 stream/TCP 分支，`PeekStream` 成功后）、
  `:907`（`actionSniff` 的 packet/UDP-QUIC 分支 `finally`）。即 **stream 与 packet 两条嗅探路径都覆写**；
  UDP 除 `actionSniff` 外**额外**还有 pre-match 首包路径（不是"只在 pre-match 生效"）。
- **stale 解析地址清理（`v1.15+` 必须）**：前面的 `resolve` 动作会写 `metadata.DestinationAddresses`
  （`route/route.go:929` `actionResolve`；`RouteOnly` 同时写 `DestinationAddressesRouteOnly`）。`v1.15` 中：
  `IPCIDRItem.Match`（`route/rule/rule_item_cidr.go:84-90`）在 Destination 为域名且 `DestinationAddresses` 非空时按旧地址匹配；
  `route/conn.go` 在 `DestinationAddresses` 非空时优先拨旧地址（TCP `:116-125`、UDP `:209-218`、packet `:239-241`）。
  因此覆写块内同步 `DestinationAddresses = nil` 与 `DestinationAddressesRouteOnly = false`（与上游 `applyRouteOptionsOverride`
  的 `override_address` 路径 `route.go:471-475` 一致）；未发生过 resolve 时两字段为零值，清理无副作用。
- 覆写后 `metadata.Destination` 是域名：`IPCIDRItem.Match`（`route/rule/rule_item_cidr.go:84-90`）走
  「`Destination.IsIP()` 为假 → `len(DestinationAddresses)==0` → `return metadata.IPCIDRAcceptEmpty`」分支；
  `IPCIDRAcceptEmpty` 默认 `false`（`adapter/inbound.go` `ResetRuleCache` 清零）。即**同一条规则里 `ip_cidr` 不再匹配该连接**，
  这是功能语义而非 bug，必须在文档写明；依赖 IP 分流的用户应在 sniff 规则**之前**用 IP 规则完成分流。

## 4. 构建（GitHub Actions）

### 4.1 产物清单（对齐官方 `v1.15.0-beta.4` 的三个 linux/amd64 构建行，仅加 fork 标识；命名规则未变）

| 产物（`-lightsb-` 为 fork 标识，其余与上游逐字同构） | 对应上游矩阵行 | CGO | 额外 tag | 附加文件 |
|---|---|---|---|---|
| `sing-box-<ver>-lightsb-linux-amd64.tar.gz` | `{os: linux, arch: amd64, variant: purego, naive: true}` | 0 | `,with_purego` | `libcronet.so` |
| `sing-box-<ver>-lightsb-linux-amd64-glibc.tar.gz` | `{os: linux, arch: amd64, variant: glibc, naive: true}` | 1 | — | — |
| `sing-box-<ver>-lightsb-linux-amd64-musl.tar.gz` | `{os: linux, arch: amd64, variant: musl, naive: true}` | 1 | `,with_musl` | — |

**命名映射已实测核对**（`v1.14.2`：`gh api repos/SagerNet/sing-box/releases/tags/v1.14.2` + 下载解包；`v1.14.7`：releases/latest 的 asset 名单核对，`sing-box-1.14.7-linux-amd64{,-glibc,-musl}.tar.gz` 三件齐全）：上游**无 variant 后缀**的 `linux-amd64.tar.gz` 是 **purego** 包（内含 `libcronet.so`），`-glibc`/`-musl` 才有后缀。
因此本 fork 的规则是：**purego 不带后缀**，glibc/musl 带后缀 —— 与上游一致，三包互不冲突。

上游矩阵行号（`.github/workflows/build.yml:94-96`）在 `v1.15.0-beta.4` 未变；`runs-on: ubuntu-26.04`（`:87`）未变；`go-version` 为 **`1.27.5`**（`build.yml:57,148`；`v1.14.7` 时为 `1.26.11`，本 fork 的两个 workflow 已同步）。

### 4.2 Workflow 契约

新建**独立** workflow `.github/workflows/build-lightsb.yml`。

- **触发：只写 `workflow_dispatch`**（输入 `version`，默认 `1.15.0-beta.4`）+ `push: tags: ['v*-lightsb.*']`；
  tag 解析正则支持预发布段（`v1.15.0-beta.4-lightsb.N` → `1.15.0-beta.4`，同时兼容 `v1.14.7-lightsb.N`）。
- **禁止** `push: branches` —— 公开 fork 上任何有写权限者的分支推送都会烧 Actions 额度，本仓库的构建只认自有 tag 与手动触发。
- runner `ubuntu-26.04`（与上游一致，保证 Chromium 工具链可用）；Go `1.27.5`（对齐上游 `build.yml`；上游升 Go 时同步改 `build-lightsb.yml` 与 `test.yml`）。

上游 workflow 处置（`v1.15.0-beta.4` 为 **5 个**：`build.yml` `docker.yml` `lint.yml` `linux.yml` `test.yml`，`stale.yml` 已被上游删除；`v1.14.7` 时为 6 个。`v1.14.7`→`v1.15.0-beta.4` 上游改过 `build`/`docker`/`lint`/`linux`/`test`，故升级 rebase 时删除类提交会报 modify/delete，见 §2.6）：

| 上游文件 | 上游触发 | 处置 |
|---|---|---|
| `build.yml` | `push:[stable,testing,unstable]` 等 | **删除**（40+ 矩阵、跨平台打包，我们只出 3 个 amd64） |
| `linux.yml` | `release: published` | **删除**（会随我方 Release 触发） |
| `docker.yml` | `release: published` | **删除**（构建镜像推 ghcr） |
| `test.yml` | `push:[oldstable,stable,testing,unstable]` + `pull_request` 同分支 | **保留并改触发分支为 `lightsb`**；这是回归门。上游 matrix = 3 OS × 2 Go（`~1.26`/`~1.27`），fork 精简为 `ubuntu-latest` × 单一 Go（`1.27.5`） |
| `lint.yml` | 同上 | **删除**（10 平台 golangci-lint 很贵，`go vet` 代替） |

理由：上游 workflow 的 `push` 条件写的是上游分支名，我方分支叫 `lightsb` 本就不会命中；但 `release: published`
一类事件与分支无关，必须删。删除后我方只剩 `build-lightsb.yml` 与改写触发的 `test.yml`。

- tag 列表解析（真源是仓库内 `release/DEFAULT_BUILD_TAGS*`，照抄上游逻辑）：

```bash
# 三个产物都 naive: true → 都用 DEFAULT_BUILD_TAGS（含 with_naive_outbound）
TAGS=$(cat release/DEFAULT_BUILD_TAGS)
[ "$VARIANT" = purego ] && TAGS="$TAGS,with_purego"
[ "$VARIANT" = musl   ] && TAGS="$TAGS,with_musl"
LDFLAGS_SHARED=$(cat release/LDFLAGS)   # 必须原样使用，含 -checklinkname=0
```

- 编译命令（照抄上游形状，勿自创）：

```bash
go build -v -trimpath -o dist/sing-box -tags "$BUILD_TAGS" \
  -ldflags "-X 'github.com/sagernet/sing-box/constant.Version=${VERSION}' ${LDFLAGS_SHARED} -s -w -buildid=" \
  ./cmd/sing-box
```

- glibc/musl 行必须先准备 Chromium 工具链（否则 `with_naive_outbound` 的 CGO 链接失败）。**照抄上游
  `build.yml:180-216`**（`if: matrix.naive && matrix.variant != 'purego'`，`v1.15.0-beta.4` 行号；`v1.14.7` 时同为 180-216），版本固定用 `.github/CRONET_GO_VERSION`
  （`v1.15.0-beta.4` 时为 `29b0a1b87e3eef112ebb24164ec096418aeb139b`，`v1.14.7` 时为 `ccefd17767e7b91299e0d54a6b1bb0468cf9173f`；workflow 从文件读取，升级时自动跟随）：

```bash
CRONET_GO_VERSION=$(cat .github/CRONET_GO_VERSION)
git init ~/cronet-go && git -C ~/cronet-go remote add origin https://github.com/sagernet/cronet-go.git
git -C ~/cronet-go sparse-checkout set --no-cone '/*' '!/lib'
git -C ~/cronet-go fetch --depth=1 --filter=blob:none origin "$CRONET_GO_VERSION"
git -C ~/cronet-go checkout FETCH_HEAD
git -C ~/cronet-go submodule update --init --recursive --depth=1
rm -f ~/cronet-go/naiveproxy/src/build/linux/sysroot_scripts/keyring.gpg
(cd ~/cronet-go && GPG_TTY=/dev/null ./naiveproxy/src/build/linux/sysroot_scripts/generate_keyring.sh)
# musl 额外加 --libc=musl
(cd ~/cronet-go && go run ./cmd/build-naive --target=linux/amd64 download-toolchain)
(cd ~/cronet-go && go run ./cmd/build-naive --target=linux/amd64 env >> $GITHUB_ENV)
```

- purego 行必须从 cronet-go 稀疏检出 `lib/linux_amd64/libcronet.so` 一并打包（照抄 `build.yml:261` 起的 `Extract libcronet.so` 步骤（`v1.15.0-beta.4` 行号；`v1.14.7` 时为 258-269）：
  只 sparse-checkout `"/lib/linux_amd64/libcronet.so"`，源版本同为 `CRONET_GO_VERSION`，然后 `cp` 到 `dist/`）。
- 打包：目录 `sing-box-${VERSION}-lightsb-linux-amd64[-glibc|-musl]/`，内含 `sing-box` + `LICENSE`（+ purego 的 `libcronet.so`），`tar -czvf`。
- 自动建 Release：job 需 `permissions: contents: write`；Release note **必须**含"非官方修改版，与 SagerNet 无关"（`AGENTS.md` C3）。
- **不要推送上游 tag**（fork 继承上游全部 tag，无需再推；再推会污染 ref 命名空间）。

### 4.3 版本戳与命名（禁止依赖 `git describe`）

`make build` 默认走 `cmd/internal/read_tag`（`git describe --tags`），rebase 后会产生 `1.14.2-<shortsha>` 这类漂移版本号，
使产物名不可控。**本 fork 一律显式传版本**：`VERSION` 取 workflow 输入（当前默认 `1.15.0-beta.4`），
产物名 = `sing-box-${VERSION}-lightsb-linux-amd64[-glibc|-musl].tar.gz`。
判定来源只看 `sing-box version` 的 `Revision:`（= fork 提交）、`Tags:`、`CGO:`。

### 4.4 可选精简模式

若不需要 NaiveProxy：从 tag 列表去掉 `with_naive_outbound` 并跳过工具链步骤 → CI 时间与体积大幅下降（purego 包不再含 `libcronet.so`）。
**默认不开**（要求与官方产物对齐）；开时必须在 Release note 注明 tag 列表已裁剪。

### 4.5 CI 成本预期

3 个 job 并行：purego 最快（CGO=0）；glibc/musl 各行需下载 Chromium 工具链，单行约 10–25 分钟，产物 30MB 左右（与官方一致）。
`ubuntu-26.04` 属较新 runner 标签，若账号不可用退回 `ubuntu-latest` 并自测工具链能否下载。
公开仓库 Actions 免费，但**默认只手动触发**。

## 5. 验收门

### 5.1 配置解析

```bash
sing-box check -c config-with-override.json
```

参考事实：未打补丁的官方 v1.14.2 对该配置在解析层报未知字段错误（`json: unknown field "override_destination"`；准确文案以实际运行 `sing-box check` 为准），补丁后必须通过。

**已实测（2026-10-01，本机）**：用 `TAGS=DEFAULT_BUILD_TAGS_OTHERS` 编译的二进制（`/tmp/sing-box-lightsb`，117 MB）——
- 含 `override_destination` 的配置：`check` **rc=0**；
- 负对照（同位置塞一个未知字段）：`check` 报 `route.rules[0].unknown_field_for_negative_control: json: unknown field "…"` **rc=1**，证明该门不是空转。
- `sing-box version` 输出 `Tags:` 与 `release/DEFAULT_BUILD_TAGS_OTHERS` 一致、`Revision: 9210529f…`、`CGO: enabled`、版本号 `unknown`（未传 `-X …constant.Version`，见 §4.3）。

### 5.2 行为回归测试（`test/sniff_override_test.go`，hermetic，不依赖外网/DNS）

**放 `test/` 模块**（`test/go.mod` 有 `replace github.com/sagernet/sing-box => ../`，自动带上补丁；根目录 `go test ./...` 不覆盖该模块，必须单独跑）：

```bash
cd test && go test -mod=mod -count=1 -v -run TestSniffOverrideDestination .
# -mod=mod 是必需的：v1.14.2 仓内的 test/go.mod 未随根 go.mod 更新（缺 sing/quic-go 等升级），
# 不加会报 "updates to go.mod needed; to update it: go mod tidy"。
# 该开关会改写 test/go.mod、test/go.sum —— 属白名单外文件，跑完必须 git checkout 还原；
# 若在 CI 里跑，改为先跑一次 go mod tidy 并把结果提交，或固定 GOFLAGS=-mod=mod。
# v1.14.7 起 test/go.mod 已与根 go.mod 同步（上游修了）；-mod=mod 保留，仅为不依赖这一点继续成立。
```

**2026-12-03 起验收门的执行位置是 GitHub Actions 的 `test.yml`**（用户决定：本机 Windows 拉依赖编译过慢）。
每次 push 到 `lightsb`（非 `.md`/`.github` 改动）自动跑，等价于 §5.1 + §5.2 + schema 一致性：

| test.yml 步骤 | 对应验收门 |
|---|---|
| Build all packages（`DEFAULT_BUILD_TAGS_OTHERS`）/ Vet | §6 的 `go build` + `go vet` |
| Schema is up to date（`go run ./cmd/sing-box schema` 后 `git diff --exit-code docs/schema.json`） | §3 的"`make schema` 重生成、禁止手工编辑" |
| Config gate (positive) / (negative control) | §5.1 正负对照（配置内联在 workflow，不新增仓库文件） |
| Regression test (fail-before control)：把 `route/rule/rule_action.go` 的接线行改成 `OverrideDestination: false`（合法 Go），同用例必须输出 `--- FAIL: TestSniffOverrideDestination`；编译失败/`build failed` 不算数 | §5.2 fail-before |
| Run fork regression test：输出必须含 `--- PASS: TestSniffOverrideDestination`（拒绝 `[no tests to run]`） | §5.2 pass-after |

本机只做轻量检查（`git diff --check`、`git apply --check`、diff 范围核对）；`sing-box` 二进制层面的端到端对照（§5.2 末尾那种）仍属可选手工项。
试升级分支 `trial/v1.15.0-beta.4` 已推送，验收在本机（git）与 Linux 测试机 `vibe` 执行（§2.6/§7）；GitHub Actions `test.yml` 尚未在该基线运行（trial 不在触发分支内；推 `lightsb` 触发的 `51259954351` 是 v1.14.7 基线）。

**已实测（2026-10-01，本机，`go test -c` 后在无网络敏感路径下直跑二进制）**：

| 场景 | 结果 |
|---|---|
| 打过补丁（接线行存在） | `--- PASS: TestSniffOverrideDestination (0.38s)` |
| 注释掉 `route/rule/rule_action.go` 的 `OverrideDestination:` 接线行（字段/JSON 保留） | `--- FAIL … Received unexpected error: EOF`（握手被 `ip_cidr` reject 掐断） |
| 恢复接线行后重跑 | `--- PASS` |

即 fail-before → pass-after 双向对照成立（对照方式见下方判定）。
**端到端独立复核**（真实二进制 + JSON 配置，非 `option.Options` 程序化构造）：同机起 `openssl` 自签 `localhost` 证书的 TLS 服务 127.0.0.1:10002，
`mixed` 入口 10001 经 SOCKS5 连**字面 IP** 并对 SNI=`localhost` 握手，规则 `[sniff(tls), ip_cidr 127.0.0.1/32 → reject]`：

- `"override_destination": false` → 客户端 `SSLZeroReturnError`（TLS 被拒）；
- `"override_destination": true` → `OK b'pong'`（收到服务端返回字节）。

两个配置**仅这一个布尔不同**，因此覆盖链路的全部三层：JSON 解析 → `NewRuleAction` 接线 → `route.go` 覆写点。

⚠️ 实测踩坑：`reject` 在**程序化构造** `option.Options` 时 `Method` 为空串，而 `RuleActionReject.Error` 对空 `Method` 会 `panic: unknown reject method:`（默认值只在 `RejectActionOptions.UnmarshalJSON` 里填）。
测试里必须显式写 `RejectOptions: option.RejectActionOptions{Method: C.RuleActionRejectMethodDefault}`。

复用既有 helper（勿自造）：
- `startInstance(t, option.Options{...})`（`test/box_test.go:38`）
- `createSelfSignedCertificate(t, "localhost")`（`test/mkcert.go:22`）→ 返回三者的**文件路径**
  `(caPath, certPath, keyPath)` = `tempDir/ca.pem`、`tempDir/localhost.pem`、`tempDir/localhost.key.pem`；
  证书含 `DNSNames=["localhost"]`，用作 `InboundTLSOptions.CertificatePath`/`KeyPath`（**勿当 PEM 内容**）。
  测试自建 `tls.Listener` 时用 `tls.LoadX509KeyPair(certPath, keyPath)`。
- 端口常量（`test/shadowsocks_test.go:19-27`）：`serverPort/clientPort/testPort` = 10000/10001/10002。

用例结构：
1. 本地起 `tls.Listen("tcp", "127.0.0.1:testPort", ...)`，证书 DNSNames = `localhost`，握手成功后回写固定字节；
2. `startInstance`：`mixed` inbound（`clientPort`）→ outbound `direct`；
   规则顺序 `[{action:"sniff", override_destination:true}, {"ip_cidr":["127.0.0.1/32"], action:"reject"}]`（默认 direct）；
3. 客户端经 socks5 连 `127.0.0.1:testPort`（**字面 IP**）并对 SNI=`localhost` 握手。

判定：
- 补丁后：`override_destination:true` 生效 → `Destination` 变 `localhost:testPort` → `ip_cidr 127.0.0.1/32` 不再匹配（见 §3 语义边界）→ 不命中 reject → 落到默认 direct → TLS 握手成功。
- 可靠的 fail→pass 对照（同代码库内证明断言有效）：临时注释掉 §3 中 `route/rule/rule_action.go` 的
  `OverrideDestination: action.SniffOptions.OverrideDestination,` 赋值行（字段与 JSON 保留）重编译再跑本用例，应失败
  （`Destination` 仍 `127.0.0.1` → 命中 reject）；恢复该行后应通过。
- 旧 tag 上的"fail"表现为：`sing-box check`（§5.1）报未知字段；把本测试文件直接放到未打补丁的 v1.14.2 上则**编译失败**
  （`option.RouteActionSniff.OverrideDestination` 字段不存在），**不是**"连接被拒"。

**v1.15 新增用例（`417a63ab4`，覆盖 stale 解析地址）**：`resolve` 先写入旧解析地址，嗅探覆写后必须清掉，否则 `ip_cidr` 仍匹配旧地址、出站仍拨旧地址。
两用例共用 `hosts` DNS 服务器（`predefined`: `initial.test → 192.0.2.1`、`sniffed.test → 127.0.0.1`）与 `route.default_domain_resolver: "test-hosts"`，
不依赖系统 DNS（hermetic）：

- `TestSniffOverrideDestinationAfterResolve`：规则 `[resolve(server=test-hosts), sniff(tls, override_destination), ip_cidr("192.0.2.1/32")→reject]`；
  客户端经 SOCKS5 连域名 `initial.test:testPort` 并对 SNI=`sniffed.test` 握手。`resolve` 把 `192.0.2.1` 写入 `DestinationAddresses`，
  覆写后旧地址被清 → `ip_cidr` 不再匹配 → 默认 direct（默认域名解析器 `test-hosts` 把 `sniffed.test` 解析到 `127.0.0.1`）→ 收到 `pong`。
  不清时 `ip_cidr` 命中旧地址 → reject → 握手失败。
- `TestSniffOverrideDestinationAfterResolveDial`：同上但无 `ip_cidr` 规则，direct 出站 `connect_timeout: 2s`；
  验证出站拨的是 `sniffed.test`（→ `127.0.0.1`）而非残留的 `192.0.2.1`（不清时拨 `192.0.2.1` 失败）。
- 反向对照实测（`vibe`，2026-12-23）：仅还原 `route.go` 的 6 行清理 → 两个新用例 FAIL、旧用例仍 PASS；把接线行改 `OverrideDestination: false` → 三个用例全 FAIL。
  `test.yml` 的 `-run 'TestSniffOverrideDestination'` 与 `grep '--- FAIL: TestSniffOverrideDestination'` 对三个用例均有效，无需改动。

只跑 `-run` 单个用例，避免拖起全套（部分用例需 `-exec sudo`/外网/docker；本用例都不需要）。

### 5.3 冒烟与环境纪律

- **Linux 测试机 `vibe`（当前首选编译/测试环境，2026-12-23 实测）**：`ssh vibe`（免密 root），Debian 12 LXC 容器，x86_64，3 vCPU / 5 GiB 内存 / 40 GB 磁盘，
  无 `systemd-run`；系统 Go `1.26.1`，`go.mod` 要求 `go 1.26.11`，用 `GOTOOLCHAIN=auto GOPROXY=https://goproxy.cn,direct` 自动拉工具链（`proxy.golang.org` 不可达）。
  试升级工作副本 `/root/workspace/lightsb-trial`（由本地 `git bundle` 克隆，非部署环境）。本项目产物是 linux/amd64，**编译与测试优先在此执行**（`GOMAXPROCS=3`、串行）。
- **Windows 工作区（编辑/提交环境，2026-12-23 复核）**：`D:\PyCharm_projects\lightsb`，32 GiB 内存（可用 ≈8 GiB）、8 逻辑核、Go `1.26.4`、**无 `systemd-run`**。
  除非 `vibe` 不可用且用户明确同意，**不在本机编译/测试**；只做 git、`git diff --check`、只读检查等轻量操作。
- 两套环境都**不是部署环境**，任何"跑通"结论以实际命令输出为准。

## 6. 跟随上游的流程

见 §2.5、§2.6 的 rebase 命令与冲突实况。补充检查：

```bash
git diff <新tag> --stat                 # 只允许出现 AGENTS.md §C2 白名单文件
git diff <新tag> -- route/route.go      # 只允许 3 处覆写块（各 8 行，共 24 行），不得有其它内容
go build ./cmd/sing-box && go vet -tags "$(cat release/DEFAULT_BUILD_TAGS_OTHERS)" ./route/... ./option/...
```

核对 `route.go` 改动：6 行覆写核心应"逐字同构于上游删除的代码"，另 2 行/块为 fork 的 stale 地址清理（2026-12-23 实测核心 IDENTICAL）：

```bash
git show 5e613f94f -- route/route.go | grep '^-[^-]' | sed 's/^-//' | grep -v 'goland:noinspection' > /tmp/removed.txt
git diff v1.15.0-beta.4 -- route/route.go | grep '^+[^+]' | sed 's/^+//' \
  | grep -v 'metadata.DestinationAddresses = nil' | grep -v 'metadata.DestinationAddressesRouteOnly = false' > /tmp/added.txt
diff /tmp/removed.txt /tmp/added.txt    # 无输出 = 6 行核心一致；另 6 行清理见 §3
```

**长期风险已于 `v1.14.5` 兑现**：上游 `5e613f94f` 删掉了 `route.go` 的 3 处消费逻辑与 `RuleActionSniff.OverrideDestination`。
此后本 fork 的做法（已按此实施，`AGENTS.md` C2 同步修订）：

1. `route/rule/rule_action.go` 自带 `OverrideDestination bool` 字段，`NewRuleAction` 赋值（§3）。
2. `route/route.go` 在上游删掉的 3 个位置**补回同样的 6 行块**并加 2 行清理（`PreMatch`、`actionSniff` stream 分支、`actionSniff` `finally`；`v1.15+` 清 `DestinationAddresses` 与 `DestinationAddressesRouteOnly`，`v1.14.x` 只清 `DestinationAddresses`），除这 24 行外零 diff。
3. 上游若**恢复**该逻辑（`git grep OverrideDestination <新tag> -- route/`有命中），优先回到"`route.go` 零 diff"形态，删掉本 fork 的 3 块，只保留接线。
4. 上游若**重构** pre-match / `actionSniff`（位置漂移），仍以"嗅探成功（`err == nil` / `sniffErr == nil`）之后、日志之前"为锚点，在等价位置补 3 块，并用 §5.2 的 fail-before/pass-after 证明 3 条路径各自有效。

其它预期冲突点（按概率排序）：
1. `option/rule_action.go` 的 `RouteActionSniff` struct（上游可能新增字段）——2026-12-03 自动合并成功；
2. `route/rule/rule_action.go` 的 `RuleActionTypeSniff` 分支与 struct ——2026-12-03 仅 struct 字段块冲突，接线 hunk 自动合并；
3. 上游 workflow（`build.yml`/`docker.yml`/`linux.yml`/`test.yml`）被上游改动 → 我方删除它们的提交报 modify/delete，`git rm` 即可。

## 7. 当前状态

- [x] 已完成：fork 建仓（`kimberxu/lightsb`，`fork=true`、parent/source = `SagerNet/sing-box`、public、`has_issues=false`）；
  以 tag `v1.14.2` 复核全部基线事实（`route.go:367/754/878`、`option/rule_action.go:325`/`:180`、`rule/rule_action.go:107/510/516`、
  `.gitignore:21-22`、`schema.json` 0 命中、`Makefile` schema 目标、`release/DEFAULT_BUILD_TAGS*`/`LDFLAGS`、移除提交归属 v1.13.1/v1.13.4、
  上游 issue/PR 状态、`test.yml` 触发与 matrix、`build.yml` 工具链步骤与 `CRONET_GO_VERSION`、`ubuntu-26.04`/Go 1.26.8）；
  §3 补丁 `git apply --check` 通过（rc=0）；fork 文档改写为 lightsb（本文件 + `AGENTS.md`）。
- [x] 已完成（2026-10-01，实测）：建工作副本 `repo/`、以 `v1.14.2` 建分支 `lightsb`、提交并推送 `2994aedb docs: rewrite fork docs for lightsb`
  （remote blob 校验一致：`AGENTS.md 1a647e2e…`、`PLAN.md 10bc1b0b…`）；`PATCH default_branch=lightsb` 生效；
  删除继承的 39 个分支（`docs`、`dev-*`、`dependabot/*`、`renovate/*`、`copilot/*`、`testing`、`unstable`、`oldstable`、`archive`、
  `ccm-ocm-improvements`、`cloudflared`、`fix-acme-http-tls-challenge`、`draft-windows-auto-redirect`、`revert-4376-*`、`usbip`、`dev-ping` 等），
  现存 ref 仅 `lightsb`(2994aedb) + `stable`(777dec2b)，632 个上游 tag 保留未动。
- [x] 已完成（2026-10-01，实测）：落地 §3 补丁并提交 `8fcd24c7`——`option/rule_action.go`、`route/rule/rule_action.go`、
  `docs/configuration/route/rule_action{,.zh}.md`、`docs/schema.json`（`make schema` 重生成，diff 仅多 `override_destination: boolean`）、
  `test/sniff_override_test.go`。验证：`go build`/`go vet` 干净；`sing-box check` 含该字段 rc=0、负对照 rc=1；
  回归测试 PASS，且注释掉接线行后同用例 FAIL(EOF)——fail-before/pass-after 成立；另有真实二进制+JSON 的端到端对照（见 §5.2）。
- [x] 已完成（2026-10-01）：§4.2 CI 落地并提交 `8dd73986`——新增 `build-lightsb.yml`，删除上游 `build.yml`/`linux.yml`/`docker.yml`/
  `lint.yml`/`stale.yml`，`test.yml` 改为单 ubuntu job、触发分支 `lightsb`、并**补跑 `test/` 模块**（上游 `./...` 跨不过模块边界）。
  提交 `2994aedb`、`9210529f`、`8fcd24c7`、`8dd73986` 均已推送；`git diff v1.14.2 HEAD` 只落在 AGENTS.md §C2 白名单内，
  `route/route.go` 零 diff。
- [x] 已完成（2026-10-01，GitHub Actions 实测）：首次 CI 跑通并已发版。
  - `build-lightsb.yml` run `36800603882`（dispatch）**success**，三 job 全绿（purego/glibc/musl）。
  - 三产物下载核对：`sing-box version 1.14.2`、`Tags:` 与 `DEFAULT_BUILD_TAGS` 一致（purego/musl 各带 `with_purego`/`with_musl`）、
    `CGO` 分别 disabled/enabled/enabled、`Revision: 9cef805a`、`libcronet.so` 仅出现在 purego 包、每包含 `LICENSE`；
    `sing-box check` 含 `override_destination` 三产物均 rc=0，负对照均 rc=1。
  - 用**发布产物**重跑端到端：`override_destination=false` → TLS 被拒；`=true` → 收到 `pong`。
  - tag `v1.14.2-lightsb.1` → Release 已发布（非 draft/prerelease），release note 含"非官方修改版，与 SagerNet 无关"；
    `v*-lightsb.*` 触发器工作正常。
    **命名修正**：首次 tag 构建把无后缀给了 glibc（与上游相反，提交 `27fa7c57` 修正）。已删除该 release 与 tag 并用修正后的提交重打
    `v1.14.2-lightsb.1` → run `36804597144` **success**，重发后的 asset 与上游一一对应：
    无后缀 = purego（含 `libcronet.so`）、`-glibc`、`-musl`；三资产 `Revision: 27fa7c57`，`check` 分别 rc=0/负对照 rc=1，
    端到端 `override_destination` false→被拒 / true→`pong` 复验通过。
    注：更早 dispatch 产物为 `Revision: 9cef805a`，与 tag 版 sha256 不同属预期（独立构建）。
    发布资产二进制 sha256（本 fork Release，`Revision: 27fa7c57`）：purego `c1cc0de2…`、glibc `2779a7c9…`、musl `bde59acc…`；
    首轮 dispatch 批次（`Revision: 9cef805a`）分别为 `a9eaf8c9…`/`f2fe9b9c…`/`2ca1104a…`，两批不同属预期。
    `gh api .../actions/artifacts` 的 `digest` 字段是 **Actions zip 包装层**的 sha256，与 tar.gz 字节不同，勿相互追平。
  - `test.yml`（回归门）已由 `disabled_manually` 重新启用，run `36801368476` **success**。
- [x] 已完成（2026-10-01）：CI 首次运行暴露并修掉一个**真实缺陷**（提交 `464c452d`）——上游的 `test/` 模块其 `go.mod` 相对根 `go.mod` 已陈旧，
  带 `BUILD_TAGS`（`with_gvisor` 等）编译该模块会因 tailscale/gvisor API 不匹配直接失败；该模块上游从不测试（`go test ./...` 跨不过模块边界），
  故缺陷长期隐藏。回归用例不需要任何 tag，步骤已改为不带 tag 运行（`-mod=mod` 保留，理由见 §5.2）。
- [x] 已关闭（2026-12-03）：`test/` 模块 `go.mod` 陈旧的上游缺陷，上游在 `v1.14.7` 已自行修掉（`test/go.mod` 与根 `go.mod` 同步）；本 fork 仍不改 test 文件。
- [~] 进行中（2026-12-03）：基线 `v1.14.2` → **`v1.14.7`**（同步、验收、出包均已完成；仅剩"用 Linux 机器对发布产物本身跑一遍 `check`/端到端"的可选项）。
  - [x] 只读调查：上游最新稳定版 `v1.14.7`；`5e613f94f`（自 `v1.14.5`）删掉 `route.go` 3 处覆写块与 `RuleActionSniff.OverrideDestination`（§1）。
  - [x] 临时 worktree 干跑 rebase：10 提交、2 处冲突（§2.5 表）。
  - [x] `git rebase --onto v1.14.7 v1.14.2 lightsb`，按 §2.5 解冲突；旧头备份为本地 `backup/lightsb-v1.14.2-pre-rebase`（`053986f02`）。
  - [x] `20d353a1 route: restore sniff override destination consumption`：`route.go` 3 块 +18 行，与上游删除内容 `diff` 逐字一致（除 goland 注释行）。
  - [x] `55b557c1`（`.gitignore` 加 `/.workbuddy/`）、`a8d3e204`（workflow 基线 1.14.7 / Go 1.26.11）、`f726b4bf`（test.yml 承载完整 §5 验收门，见 §5.2 表）。
  - [x] `AGENTS.md` C2 放行 `route/route.go` 三块、C3 tag 规则改为 `v<基线>-lightsb.N`、低内存纪律补 Windows 等价做法；本文件 §1–§6 同步到 `v1.14.7`。
  - [x] 本地轻量核对：`git apply --check` 正反向 rc=0；`route.go` 改动 = 上游删除内容；`git diff --check` 无换行噪音；本机编译因依赖下载超时放弃（§5.3）。
  - [x] **CI 验收（`test.yml`）通过**（2026-12-03，GitHub API 查步骤结论；匿名拉不到日志，`actions/jobs/<id>/logs` 返回 403）：
    - run `47110558579`（head `c435a175`）12 步全 success —— 但其中 **fail-before 步是假通过**：当时用 sed 把接线行换成 `_ = …,`，
      这在结构体字面量里是语法错误，`go test` 因编译失败而非零退出，控制无效（本机无法读日志，由代码事实判定）。
    - 修正提交 `4f32adf0f ci: make the fail-before and pass-after regression controls non-vacuous`：接线改为 `OverrideDestination: false`（合法 Go），
      拒绝 `build failed`/`syntax error`，并要求输出含 `--- FAIL: TestSniffOverrideDestination`；pass-after 要求含 `--- PASS: …`（拒绝 `[no tests to run]`）。
    - **run `47111208630`（head `4f32adf0f`）12 步全 success，为有效验收**：Build all packages、Vet、Schema is up to date（`v1.14.7` 自动合并的
      `docs/schema.json` 与重生成结果零 diff）、Config gate positive / negative control、Regression fail-before / pass-after。
    - 教训：**"命令非零退出"不等于"断言失败"**，任何对照步骤都要 grep 断言行本身。
  - [x] 刷新 `stable` 镜像（2026-12-03）：上游重写过 `stable`，无法快进（见 §2.2），改用 `--force-with-lease=stable:777dec2b…` 覆盖，fork `stable` = `36c518d82`。
  - [x] 打 `v1.14.7-lightsb.1`（annotated `2e6ccb52` → `50a770074`）并推送；`build-lightsb.yml` run **`47112803606`**（tag push）**success**：
    Build purego / glibc / musl 与 Release 四个 job 全绿（13:09→13:18Z，约 9 分钟）。
    Release `467772417`：`sing-box v1.14.7-lightsb.1`，非 draft/prerelease，由 `github-actions[bot]` 发布，note 含
    "Unofficial modified build. Not affiliated with SagerNet or the sing-box project." 与 "Based on upstream stable tag v1.14.7"。
  - [x] 产物核对（2026-12-03，Windows 本机下载；`sing-box version`/`check`/端到端**未跑**——本机无法执行 linux 二进制，见下）：
    - sha256（本地 `sha256sum` 与 Release asset `digest` 字段**一致**；这次 asset `digest` 就是 tar.gz 的 sha256）：
      purego `409ec9c783db8dd288fbc2942375fe62652dceffa1d70fba288332a9ec426976`（32,008,586 B）、
      glibc `9d0058c96e823a4db356c514d7d5691f20697ffa1317332faa6b8026415ace4b`（32,864,361 B）、
      musl `83e368f8df6dfe0a6d93bbaf502720ce358b4b5a7c438c67965e0f9e27226f08`（32,890,324 B）。
    - 包内容：无后缀 = purego（`sing-box` 81.9 MB + `LICENSE` + `libcronet.so` 12.4 MB）；glibc/musl 只有 `sing-box` + `LICENSE`。命名与上游 1.14.7 一致。
    - `go version -m <binary>`（不执行即可读 buildinfo）：Go `1.26.11`；`GOOS=linux`；`CGO_ENABLED` 0/1/1；
      `-tags` = `DEFAULT_BUILD_TAGS` + `with_purego` / 无 / `with_musl`，逐项与 `release/DEFAULT_BUILD_TAGS` 一致；二进制内含 `override_destination` 字符串与 Revision `50a770074fae…`。
    - **待补**（需 Linux 机器）：`sing-box version` 的 `Tags:`/`Revision:`、`check` 含该字段 rc=0 / 负对照 rc=1、`override_destination` false→被拒 / true→`pong` 端到端。
      CI `test.yml` 已用 `DEFAULT_BUILD_TAGS_OTHERS` 构建的二进制覆盖 `check` 正负对照，但不是这三个发布产物本身。
- [~] 进行中（2026-12-23）：试升级 `trial/v1.15.0-beta.4`（已推送；`lightsb` 同步 `2f59d4eab` 并已推送，触发 Test run `51259954351`）
  - [x] 只读调查：`v1.15.0-beta.4` = `cabe4b238`；上游 `stable` HEAD 比它多 2 个提交；docs 只剩 `schema.json`；`RouteActionResolve` 新增 `RouteOnly`；`5e613f94f` 仍删着覆写逻辑（§1）。
  - [x] rebase 重放 18 提交与冲突处置（§2.6 表）+ `635f5ef19` 适配 `ip_cidr` 类型。
  - [x] `417a63ab4 route: drop stale resolved addresses on sniff override`：3 处覆写块各加 2 行清理，补 `DestinationAddresses` 语义修正（与上游 `override_address` 路径一致）。
  - [x] `5eba83318 ci: align workflows with the v1.15.0-beta.4 baseline`：Go `1.27.5`、预发布 tag 正则、默认版本与 release note 基线；确认 `DEFAULT_BUILD_TAGS` 仍含 `with_naive_outbound`，无需追加。
  - [x] `test/sniff_override_test.go` 新增 `TestSniffOverrideDestinationAfterResolve` 与 `TestSniffOverrideDestinationAfterResolveDial`（hosts DNS 预定义表 + `default_domain_resolver`，hermetic），覆盖规则匹配与出站拨号两条路径。
  - [x] `AGENTS.md` C2 去除 docs 两项、放行 `route.go` 清理行、C1/C3 标注试升级基线；本文件 §1–§6 更新到 `v1.15.0-beta.4`（`v1.14.7` 记录见 §1.1）。
  - [x] **`vibe` 验收通过**（2026-12-23，详见 §2.6）：build ./...、vet、schema `cmp` 一致、配置正/负对照 rc=0/1、3 用例 PASS、反向对照有效、反向 apply 通过、核心 diff 一致。
  - [x] `lightsb` 分支同步 `2f59d4eab`（只清 `DestinationAddresses`；`vibe` 上 build ./...、vet、3 用例 PASS，还原清理行后两个新用例 FAIL）。
  - [x] 推送（2026-12-23）：`lightsb` `62b86bcf4..2f59d4eab`、新增 `trial/v1.15.0-beta.4`（`ff44eaa59`）；`lightsb` 的 Test run `51259954351` 由 push 触发。
  - [ ] 待定（用户确认后才做）：`trial` 上手动触发 `test.yml`（1.15 基线 CI）、是否将 `lightsb` 切到 1.15 基线、是否发布 `v1.15.0-beta.4-lightsb.N`。
