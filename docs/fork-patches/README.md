# Fork 补丁记录

这个目录记录 `cpkt9762/engram` 相对上游 `Gentleman-Programming/engram` 的**全部**改动，
目的只有一个：**下次合并官方最新代码时，知道每一处改了什么、为什么改、冲突了该怎么办。**

| | |
|---|---|
| 上游基线 | `f575a0bb`（2026-12，v3.8.0 / pi-v0.9.0） |
| 补丁数 | 30（原14条，加DSH的0015–0018，加README说明0019，加项目命名与检索0020–0023，加死代码清理0024、CI/发布0025、默认搜索无果回退0026、Paseo适配器0027–0029、云端自动授权0030） |
| 分支 | `fork-rebuild`（DSH 开发的逐步历史另存在本地分支 `dsh-p1-history`；本轮之前的版本在 `fork-rebuild-backup-20261220`） |
| 登记日期 | 2026-12-20 |
| 改动面 | 229 个文件，+24260 / -2931 行（相对`f575a0bb`，不含本记录目录；删除主要是0022去掉的子目录扫描及其测试） |

**已验证**：全部30个补丁 `git am` 到纯净的 `f575a0bb` 上，产出的 tree 是
`092a3509396a145ea3ee7e7b538c6e81b69e2ac4` —— 与本分支**去掉 `docs/fork-patches/` 之后逐字节一致**
（用 `git diff --quiet` 确认）。这份记录不是事后描述，而是可重放的等价物。

---

## 本轮：`72e40df` → `f575a0bb`（v3.8.0）

2026-12-20 按路线 B 重放到上游 `v3.8.0`（`f575a0bb` / `pi-v0.9.0`），原有补丁收敛为 30 个干净提交：

- **上游已吸收（移除）**：旧 `0029`（`owned serve` 启动失败测试，上游 `b10056c5` 已修）与旧 `0036`（`autosync_e2e_test.go` 假存储锁内读长度，上游 `322bedb7` 已修）。
- **合并折回**：旧 `0024` 与旧 `0026` 的 README 说明并入 `0019`；旧 `0027`（无检索词查询回到 FTS 路径）并入 `0010`；旧 `0028`（刷新 `ci.yml` 基线哈希）并入 `0029`；旧 `0035`（`Close()` / `switch` lint 修复）分别并入 `0027` 和 `0030`。
- **补丁升级**：`0003` 将上游 `03ce03a9` 新增的 `JudgeRelation`（`internal/store/relations.go`）`reason` 与 `evidence` 字段纳入 `sanitizeForStorage`（凭据脱敏 + `<private>` 剥离），并新增 `internal/store/relations_redact_test.go` 回归测试。
- **关键冲突适配**：
  - `0007`：适配上游新的 `StartupListener` 接口，在 `internal/cloud/cloudserver/startup.go` 新增 `ListenDuringStartupTLS`，同步更新 `CloudServer.Start(startup)` 与 `cmd/engram/cloud.go`，移除未使用的旧包装函数，并补充真实 TLS 测试。
  - `0010` / `0021` / `0026`：适配上游新增的 `o.org` 列、`opts.Org` 过滤、`validateFTSQueryLength`/`validateShortTermFTSQuery`、`tokenize='trigram remove_diacritics 1'` 以及 `internal/agentops/reads.go`（`SearchPreviewsWithFallback`），移除未使用的 `SearchPreviews` 包装；重新生成 `docs/contracts/agent-contract-v1.json`。
  - `0012`：`isolated_session_test.go` 与 `import_lazy_history_test.go` 适配字段级密封与解封错误文案。
  - `0016` / `0025` / `0029`：`.github/workflows/fork-release.yml` 升级到 `go-version: "1.26.12"`，`ci.yml` 在 `push.branches` 中纳入 `fork-rebuild` 与 `'fork-rebuild-*'`（`fork-release` 仍限定 `refs/heads/fork-rebuild`），收紧 `ci-technical-contracts.test.mjs` 对 `plugin/pi` 的正则匹配并刷新 `ci.yml` 哈希。
  - `0022`：保留上游 `internal/mcp/mcp.go` 仍引用的 `AmbiguousGitChildProjectCollisions`、`IsProjectChildDirectory` 等兼容辅助函数；更新 `project_collision_test.go` 与 `prompt_workspace_test.go`，移除上游在 `72e40df` 后新增的 4 个单用途子仓库提升/歧义测试文件。
  - `0004` / `0009` / `0010` / `0030`：按 `golangci-lint --new-from-rev=f575a0bb` 清零 `errcheck` / `QF1001` 与测试签名适配。
  - `0004` / `0005` / `0013` / `0018` / `0023` / `0025`：修复首次 CI 中 `Windows Full Suite (Observational)` 暴露的 8 项问题 —— 在 `.gitattributes` 锁定 `plugin/dsh/**` 与 `internal/setup/plugins/dsh/**` 为 LF（避免 Windows 检出转 CRLF 导致 `TestEmbeddedDSHMatchesSource` 失败），跳过 Windows 上不适用的 POSIX 权限位断言（`os.Stat`），在 `HOME` 隔离测试里同步设置 `USERPROFILE`，以及 `scripts/fork_release_test.go` 使用 `filepath.ToSlash` 并加引号。

**本地验证**（`GOTOOLCHAIN=go1.26.12`，清除全部 `ENGRAM_*`、独立临时 `HOME`/`ENGRAM_DATA_DIR`、`TMPDIR=/private/tmp`、拒绝系统调用的 `security` shim 计数均为 0）：

- `go build ./...`、`golangci-lint run --new-from-rev=f575a0bb --max-same-issues=0 --max-issues-per-linter=0 ./...`（0 issues）、`actionlint`（0 issues）、`make deadcode-check`（no newly unreachable functions）。
- `go test -count=1 ./internal/store ./internal/sync ./internal/mcp ./internal/tui ./internal/version ./cmd/engram ./internal/agentops ./scripts/...` 全部通过；`go test -tags e2e -count=1 ./internal/server/...` 通过。
- `go test -race -count=1 ./internal/sync/... ./internal/cloud/... ./internal/agentops/... ./cmd/engram/` 全部通过。
- `node --test .github/scripts/*.test.mjs` 929/929 通过（6 skipped）；OpenCode 插件 286/286 通过；`plugin/dsh`、`plugin/paseo` 类型检查与测试全部通过，内嵌副本一致。

---

## 上一轮：`fc43849` → `72e40df`

2026-10-25 按路线 B 重放，原有12个补丁的目标和顺序全部保留。
0009经编排者裁决改为生成新upsert、保留ack历史，并折回第9提交；其余原提交信息不变。
`git am -3` 实际停 4 次，0009/0010 的测试文件没有连带冲突：

| 补丁 | 冲突解法 |
|---|---|
| #0003 | 上游拆出 `endSessionSummaryOperation`；只在 `endSessionOperation` 脱敏，再调用 nullable 入口；FinalizeSession 历史值原样保留，新正文走 prepareStoredContent |
| #0004 | EnsureInstanceIDContext 使用 dataDirPerm；ValidateDataDirectory 在 secureDataDir 前；ctx.Err 和 secureDBFiles 都保留 |
| #0006 | decoded 缓存 !ok 分支按 ReadChunk → openChunkFromCloud → Unmarshal → decoded 入缓存，保留上游复用机制 |
| #0007 | 同时保留 WithVersion/version 和 TLS/dashboard 开关；routes()+mountDashboard() 共31条显式路由，与上游逐条一致，Version: s.version 保留 |

本轮额外发现 macOS 测试隔离缺陷：cloudcrypto 创建测试密钥时通过 `security -U`
覆盖真实用户的钥匙串镜像。临时 HOME 无法隔离系统用户的登录钥匙串。
0013 修复镜像覆盖和测试调用；真实 cloud.key 没有改变，真实镜像恢复由编排者另行处理。
后续测试一律使用拒绝系统调用的 security shim，仅记录参数个数与子命令名，不记录密钥。

0009初次保真重放时，新增的 `TestExplicitMergeCanonicalization` 确定性失败：
上游5/5过，fork5/5失败。接受上游“已ack历史不可变”契约，
去掉原地重排，改为修复backfill的project去重条件；普通改名和MergeProjects都有回归测试。
0014补上0006分类缓存的加密覆盖：现有sync全包在删除该处解封后仍绿，
新测试则明确因密文落库而失败，恢复后通过。

**本轮实测用例级零回归**：上游与fork都是4包/5个父用例失败，新增/减少失败集合均为空。
两树在同机go1.27.1下重新完整运行，使用临时HOME/数据目录、物理TMPDIR=/private/tmp、
清除继承的全部ENGRAM_*、禁止自动更新检查，以及拒绝系统调用的security shim。
全量均exit1（基线失败），未超时；store和sync全包均通过，shim日志0行。
采用物理TMPDIR后，此前默认macOS临时路径下的23个基线失败不再适用。

| 包 | 本轮基线失败 | 关键输出/环境 |
|---|---|---|
| internal/cloud/chunkcodec | TestCompressedEnvelopeRoundTripDoesNotExposePayloadText | compressed envelope exposed observation text |
| internal/tui | TestDataLoadingCommands | 禁用更新检查后checkForUpdate的status为空 |
| internal/version | TestCheckLatest、TestUpdateInstructions | 禁用更新检查后status为空；更新指令为brew而非GitHub URL |
| plugin | TestCodexUnixSessionEndAdapter | slow分支出现unexpected POST /runtime-sessions/end请求 |

go build ./...通过；go vet ./...仅caller_binding_test.go的7条上游unkeyed fields。
0009修复后的显式合并测试和两个新增测试连续5次通过；未改上游断言。
0006两份上游新增测试文件import_chunk_reuse_test.go、missing_payload_recovery_test.go包含在sync全包内并通过。

| 本轮变异 | 实测 |
|---|---|
| 0006分类缓存前不解封，原有sync全包 | 仍绿，确认覆盖缺口，新增0014 |
| 0006分类缓存前不解封，新增0014 | 密文落库断言失败，恢复后通过 |
| openChunkFromCloud直通 | TestCloudRoundTripThroughSealedChunk失败 |
| 跳过chunkMutations | TestCloudExportSealsTheMutationJournalToo失败 |
| 0009去掉project去重条件 | 两个新测试均报新upsert为0（预期5） |
| 0009恢复原地改写已ack行 | 上游显式合并及两个新测试均报历史被改变 |
| 0009的project比较加上永不匹配的#后缀 | ack后幂等测试两条路径均失败，journal从12行增至18行；恢复后各5次通过 |
| 0013去掉testing.Testing判断 | 测试触及keychain的断言失败 |
| 0013加回-U | 精确参数断言失败 |

各组变异均已恢复并通过git diff --quiet。完整命令、uptime、退出码与合成库往返证据
交付在本轮P0报告中；真实钥匙串恢复由编排者另行授权处理，不属于本地重放验收。

### 新增：DSH 适配器（0015–0018）

2026-10-25 将已审查的开发、冒烟修正和 setup 实现整理为4个补丁，
不改业务内容。整理后先与原 `0881ef0` 全 tree 比较一致；此后只更新本登记目录。
原24步历史保留在 `dsh-p1-history`，没有改动其他 fork 分支。

新增目的：让 DeepSeek Harness 原生使用同一 Engram HTTP 服务与记忆库，
由每个 agent 的 session cwd 选择隐式项目，而不是由 MCP 子进程 cwd 猜测。
0015包含23个operation、捕获与压缩、串行队列、应答恢复、isolated satellite和真实宿主测试；
0016登记协议与CI；0017扩展fork的窄恢复例外；0018提供内嵌安装。

**依赖**：0015是0016和0018的前提；ledger恢复的fork授权须同时保留0017。
0018还承接0016的协议清单，源文件项在0016、嵌入副本项在0018，已按行拆开。
四个补丁均带Codex与Claude Opus 5.5署名；向上游投稿时按上游规则整理署名与审批。

本次在纯净72e40df用 `git am` 无冲突重放全部18个补丁；tree hash见头表。
新增功能已有隔离的HTTP、真实Cordis宿主和编排者真实DSH冒烟证据，
本次重排后还重新执行类型、Node全套、Go构建/vet/格式及安装/插件测试。
所有测试清除继承ENGRAM_*，使用临时HOME、物理TMPDIR和拒绝真实security的shim。
不连接真实数据、不安装profile、不推送；完整退出码与uptime见补丁登记报告。

本次验证：DSH typecheck、144/144 Node测试、Go构建、指定vet、gofmt、setup全包及CLI用例通过。
`go test -count=1 ./internal/setup/ ./plugin/` 返回exit1：
`TestCodexUnixSessionEndAdapter/bounds_an_unresponsive_HTTP_request` 超过2秒，
随后 `empty_input_makes_no_request` 收到前项遗留的 `POST /runtime-sessions/end slow`。
在原始 `0881ef0` 上用相同隔离环境定向重跑，复现同两项失败；不是本次提交重排新增的差异。
遵守业务tree不变的约束，未改生产代码或测试断言；两次security shim日志均为0行。

### 新增：项目命名与检索（0020–0024）

2026-10-26 追加，直接接在 0019 之后，没有改写已推送的历史。
起因是同一个仓库的记忆分裂成多个项目名：solana 套利仓库同时有 `solana-arb-bot`（clone 绑定名）、
`solana-arbitrage`（目录名，agent 显式传入后被 MCP 接受）和 `pi-solana-arbitrage`（旧 Pi 前缀）三个桶，
其他项目也有 `pi-*`、显式别名造成的同类分裂。

用户确定的命名策略：在 git 仓库里以 git 项目名为准，不在 git 里就用文件夹自己的名字；
`.engram/config.json` 仍是最高优先级；remote 改名后项目名不跟着变（首次绑定保持稳定）。

- 0020 提供清理工具 `engram projects rename`，带备份、预检和 autosync 守卫。
- 0022 和 0023 防止以后再分裂：前者去掉子目录提升，后者把当前目录的别名归一。
- 0021 改进 any 模式的短词排序。
- 0024 只更新 README 的说明。
- 历史数据不会自动迁移，需要逐台机器用 0020 清理，流程见 `DOCS.md` 的 projects rename 一节。

**验证**（集成分支，`GOTOOLCHAIN=go1.26.10` 与 CI 一致；清除全部 `ENGRAM_*`、临时 HOME/TMPDIR、拒绝真实 `security` 的 shim，shim 计数均为 0）：

- `go build ./...` 通过；`make lint` 0 issues；runtime-contract 与 agent-contract 检查通过，runtime digest 未变；
  DSH 嵌入副本与源一致；DSH 147/147。
- `go test -count=1 ./...`：33 包通过，失败只有 `internal/version` 的 `TestUpdateInstructions` 和 `plugin` 的
  `TestCodexUnixSessionEndAdapter`，两者在纯净 `72e40df` 同环境复现（macOS 上返回 brew 指令；前一子用例遗留的 slow 请求）。
- Pi 全套 642 项：失败集合与纯净 `72e40df` 完全相同（`waitUnref` 一项及其级联的 61 项取消，加 1 项 CLI 注册检查失败），新增用例全部通过。
- `go vet ./...` 仍只有上游 `caller_binding_test.go` 的 7 条 unkeyed fields；`make deadcode-check` 仍只有基线 3 条。
- 变异：0020 去掉守卫、宽限期改 0、把 quarantined 计入守卫；0022/0023 去掉别名归一、别名集合漏掉 worktree 名、恢复 git_child 提升 —— 均被测试捕获。

**工具链注意**：本机 Go 1.27.1 下 `chunkcodec` 的 `TestCompressedEnvelopeRoundTripDoesNotExposePayloadText`
会失败（新版 gzip 对很小的输入改用 stored block，明文可见），CI 固定的 1.26.10 下通过。
验证和发布构建都用 `GOTOOLCHAIN=go1.26.10`。上一轮表格里的这项失败也是同一原因。

### 新增：Paseo 适配器与云端自动授权（0031–0036）

2026-11-01。起因是两件事：

- Paseo（桌面和手机应用）里没有 engram 的插件。新项目要不要上云同步，只能靠命令行 `engram cloud enroll`，
  应用里看不到同步状态，也看不到哪个项目被云端拒绝；
- 云端对新项目有两道关：共用的旧 token 只看环境变量白名单 `ENGRAM_CLOUD_ALLOWED_PROJECTS`，
  按设备签发的 managed token 只看数据库里的 `cloud_project_grants`（精确匹配，没有通配）。
  本地「加入同步」不会问云端，所以每个新项目都要有人去云端手动放行；没放行的项目被 403 拒绝，
  客户端每分钟重试一次，一个项目一天大约多出 80 MB 上传。

六个补丁各做一件事：0031 是本机 HTTP 管理面，0032 是插件，0033 把插件接进 CI，0034 是云端自动授权，
0035 修首次 CI 暴露的 lint 问题，0036 修第二次 CI 暴露的上游测试竞争。
插件的设计过程（先做时间线卡片、后改成工作区右上角按钮）只保留在 `plans/2026-10-26-paseo-plugin.md`。

**依赖**：0031 → 0032 → 0033。0034 与前三个没有依赖，只是同样改了 `DOCS.md` 和 `cmd/engram/main.go`（不同位置，`git am` 不冲突）。
0035 修的是0031和0034里的新代码，下一轮并入它们。

**设计取舍（均由用户决定）**：
- 插件不注册 engram MCP，Claude、Codex、Pi、DSH 各自的工具不变；
- 新增的 HTTP 路由不进运行时契约（不绑定任何 operation，也不列入辅助路由），
  所以 Pi 和 DSH 内嵌的契约副本不变（摘要前缀 `0af9af17`，两边的契约测试通过）；
- 加入同步由插件在本机完成，**插件不持有云端管理员 token**；云端放行由 0034 的服务端开关解决；
- 自动授权默认关闭。开启后等于「服务端不再审核 managed 身份的项目名」，由本机的加入同步决定哪些项目上云。

**验证**（2026-11-01）：
- 集成后的完整树：插件 `npm ci`、类型检查、37 项测试；Go 构建；三个大包的失败集合与未改动基线逐条一致；
  工作流脚本测试 638/639（1 项跳过）。
  **lint 要用 CI 同版本的 golangci-lint 本地复现，不能用 staticcheck/errcheck 近似**：首次推送时 CI 的 Lint 报了 7 条
  （6 个未检查的 `rows.Close` / `response.Body.Close`、1 个该用 `switch` 的链式判断），因为 CI 用 `--new-from-patch`，
  只查新增的行，老代码里同类的 275 处不受追究。0035 修掉后，`golangci-lint run --new-from-rev=7f357c9
  --max-same-issues=0 --max-issues-per-linter=0 ./...` 报 0 条（默认每类信息最多显示 3 条，修完一批才会冒出下一批）。
- 0034 在生产所用的同一个 Postgres 里新建一次性数据库、起回环临时实例做验收，用完即删。
  开关开（上限 3）17 项全部通过：12 个并发首次请求只产生 1 条授权和 1 条审计；10 个并发请求争 3 个名额恰好 3 个成功，
  库里 3 条授权加 3 条审计；旧 token 不产生授权；已停用身份被拒；聚合拉取不产生授权。
  开关关时的 403 响应体与旧版二进制逐字节一致。随后在生产上用一个全新的临时项目做了端到端检查，并清理干净。
- 0032 已在两台 Paseo 0.14.0 的 daemon 上装载运行，应用日志无插件错误。按钮和面板的外观没有做自动化验证。

**已知限制**：
- 展示用打码不是密钥检测。英文 `password` 后面直接跟纯字母的值不会被遮（避免误伤 `password policy`、`token budget`），
  规则只保证遮住命中的值；
- 停止同步期间对已上传并确认的记录所做的修改，重新加入后不会补推（沿用0009对已 ack 历史的判断）；
- 自动授权是身份级的持久权限：关闭开关、撤销或轮换某个 token 都不会撤销已有授权；
  被盗的设备 token 在自动取得授权后可以向该项目写入和删除；上限计入手工授权，并发时靠身份行锁串行，
  没有速率限制和累计配额，授权事务本身也没有等待超时；
- 授权事务在锁等待、中途失败这类极端情况下的表现没有在真实库上做注入测试；
- 白名单写成 `*`（旧 token 通配）是部署配置，不属于补丁。开启后，用旧 token 的机器会拉取云端上所有项目的变更。

**工具链**：与0030一轮相同，本机 Go 1.27.1 下 `chunkcodec` 的压缩测试会失败，验证用 `GOTOOLCHAIN=go1.26.10`。

## 再往前一轮：`5c41718` → `fc43849`

上一轮基线 `5c41718` 后来被上游打成了 **v3.4.0**（标签在 2026-10-12 发布，
指向的正是这个提交）。所以 fork 当时构建出来的 `3.3.3-...` 伪版本，内容就是 v3.4.0 ——
客户端提示 "Update available → 3.4.0" 是假警报，不要跟着跑 brew upgrade。

本轮跟进的是 v3.4.0 之后的 **26 个提交**（尚未发版），主要为了 **#1765**：
Claude Code `--resume` 一个已结束的会话后，写入闸门会拒掉此后所有记忆写入
（`host session already ended`），#1765 让 resume 绑定到 `<id>:resume:N` 续接会话。
闸门逻辑在二进制的 `hook_claude.go` 里，只更新插件修不了。

`git rebase` 只停了 **1 次**：

| 停在 | 形态 | 处理 |
|---|---|---|
| `store.go` 搜索列清单 | 双方各自改动 | 上游给 FTS 查询加了 `o.superseded_by_sync_id` 列，fork 加了 `shortTerms` 参数，两个都要；顺带确认 fork 改过的 LIKE 路径也带上了新列 |

**但"干净应用"不等于不变式还成立。** 上游新增了 `ConsolidateObservations`
（#1782 / #1825，MCP 合并工具），它在**独立文件** `consolidate.go` 里有自己的
`INSERT INTO observations`，调用方传入的 title/content override 直接落库，
既没经过 fork 的凭据脱敏，也没经过上游自己的 `<private>` 剥离。只搜 `store.go`
找不到它 —— **审计写入路径要搜整个 `internal/store/` 包**。已在 0003 里补上，见那一节。

`sync.go` 这轮的 chunk 读写点没有增加（读 6 处、写 2 处），`Export` 被拆成
`Export` → `ExportWithOptions`，但云分支提前 return 仍在同一个函数里、仍排在
`exportedReviewState` 和主干 `WriteChunk` 之前。

**但部署时发现，上一轮放过的 `chunkForEntry` 其实是个真漏洞，而且已经在线上造成了损坏。**
部署后各机本地库里出现 `enc:v1:` 密文的 observation / prompt / session summary
（Mac 上：10-12 升级前 0 条，到 10-13 是 43 条 observation、61 条 prompt），而且每做一次
`sync --import --cloud` 就多一批。追下去：

1. 密文是**单层**的，用本机 `cloud.key` 解一次即得明文 —— 不是重复加密，是导入时没解开。
2. 它们所在的 chunk `created_by` 是 `LEGACY_SYNC`：服务端在**每次收到变更推送时**都会物化一个 chunk。
3. 导入这些 chunk 时，只要前面某个 chunk 里有 relation，就会触发 `importDependencyOracle`
   预分类后续所有 pending chunk。`chunkForEntry` 读的是未解封的字节、把结果放进缓存，
   而应用循环优先复用这份缓存（`dependencyOracle.cachedChunk`），于是密文直接被写入本地库。
4. v1 manifest 会走 legacy 预检，预检会解封并预填缓存，正好把问题盖住 —— 现有上游测试用的都是 v1。
   fork 自己写的 manifest 是 v2。

修复：`chunkForEntry` 先 `openChunkFromCloud` 再解析、入缓存（已并入 0006）。
回归测试 `TestCloudImportOpensChunksCachedByTheDependencyOracle`（fork 独有文件
`sealed_import_test.go`）用 v2 manifest + 加密 chunk 复现，修复前 `obs-oracle-b` 以密文落库。

**只有 chunk 导入会触发**（`engram sync --import --cloud` 等），每 30 秒的 autosync 变更拉取
走 `PullMutations` → `openPulled`，是会解封的。已经写坏的本地行需要单独修复，见部署记录。

## 再往前一轮：`9997a85` → `5c41718`

上一轮基线是 `9997a85`（2026-09-23），同样 12 个补丁。上游在 **18 天内推进了 188 个提交**
（119 fix / 17 feat / 18 test），版本从 v2.x 一路打到 **v3.3.2**，带两个 breaking change：

- `b08308a chore(module)!` 把 module path 改到 **`/v3`** —— 补丁里所有 import 都要改写，
  本轮有 2 个补丁共 20 处引用旧 `/v2` 路径。
- `e8c0ce3 fix(server)!` 要求 HTTP PATCH/DELETE 和 MCP `mem_update`/`mem_delete` 必须带
  `expected_project`。这不影响 fork 补丁，但会影响调用方。

**12 个补丁一个都没被上游实现**，逐条 grep 核实过（`splitSearchTerms` 0 处、
`MaxSearchResults` 仍是 20、`redactCredential` 0 处、`cloudcrypto` 包不存在、
`ENGRAM_CLOUD_TLS_CERT`/`WithoutDashboard` 0 处、`migrateProjectSyncIdentityTx` 仍全是
`acked_at IS NULL`）。只有 0008 被追上一半，见那一节。

**`git rebase` 仍然可行**，即使跨了 188 个提交和一次 module path 变更。全程停了 **6 次**：

| 停在 | 形态 | 处理 |
|---|---|---|
| `store.go` `EndSession` | 真冲突 | 上游重构出 `endSessionOperation`，而且**有两个调用方**（`EndSession` + runtime-session 路径）。把 `sanitizeForStorage` 放进 `endSessionOperation` 内部，比原补丁只盖 `EndSession` 更严 |
| `store.go` `newStore` | 真冲突 | 上游新增 `checkDataDirectoryFilesystem` 必须在建目录**之前**跑（它向上找已存在的祖先，目录一旦存在就短路）。顺序是 check → `secureDataDir` |
| `remote/transport.go` | 双方各自新增 | 上游加了 provenance 方法（session authority / prompt pair claim / source attestation），fork 加了封装方法。两边都留；注意分界线切在 `postProvenance` 中间，要手工补回它的收尾 |
| `cloudserver.go` `routes()` | **边界冲突** | 上游在被补丁搬走的那段里**新增了 4 条 `/sync` 路由**，必须一起挪到 dashboard 开关之外。详见 0007 |
| `autosync/manager.go` | **语义冲突** | 见 0008 的「上游追上了一半」 |
| 四个测试文件的 import 块 | 纯碰撞 | 取 fork 侧（= 上游那组 + `cloudcrypto`）并改写到 `/v3`，然后断言结果是上游那组的超集 |

**module path 变更的处理方式**：不要逐个手改。解冲突时取回 `/v3` 那侧，
最后全局 `grep -rl 'engram/v2' --include='*.go'` 验证为 0。重生成补丁后
再对 `.patch` 文件做一次同样的检查。

**审计 chunk 读写路径不能只按补丁里的处数。** 本轮 `ReadChunk` 有 6 个调用点
（上一轮 5 个），要逐个判断"能不能看到云端 chunk"：

| 调用点 | 是否需要解封 |
|---|---|
| `importEntriesDependencySafeWithProgress` | 要，已有 |
| `preflightLegacyChunkOwnership` | 要，已有 |
| `sessionIDsAvailableInChunks` | 要，已有 |
| `exportedChunkKeys` | 已有（实际是 no-op，见下） |
| `exportedReviewState`（上游新增） | **不需要** |
| `importDependencyOracle.chunkForEntry` | **要** —— 这一行当时判错了，`fc43849` 轮已补，见下 |
| `ExportWithOptions` 本地模式的 payload 存在性检查（72e40df 新增） | **不需要**，只检查 ReadChunk 错误，不解析正文；当前总计7个调用点 |

后两个都查证过，别重复踩：

- **`exportedReviewState` 不可达。** `Export` 在 `if sy.cloudMode` 分支里就 `return` 到
  `exportCloudMutationChunks` 了，而 `exportedChunkKeys`/`exportedReviewState` 在那之后。
  这两个函数**只在本地模式下运行**，永远见不到密文。`exportedChunkKeys` 里那处
  `openChunkFromCloud` 因此是 no-op（`!sy.cloudMode` 时直通）。本轮一度给
  `exportedReviewState` 也补了一处，变异测试证明去掉它整个包照样绿，才发现是不可达代码，已撤回。
- ~~**`chunkForEntry` 无害。**~~ **这条结论是错的，造成了线上数据问题，`fc43849` 轮已修。**
  当时的理由是"封装只盖 title/content/summary，oracle 只读 sync_id，两者不相交"。
  漏看的是：oracle 把读到的 chunk 放进缓存，**应用循环会直接复用这份缓存**，
  不再重新读取和解封。于是凡是被 oracle 预分类过的 chunk，都以密文应用进本地库。
  教训：判断"某处读密文无害"，要追到这份数据**最终流向哪里**，不能只看读的那个函数自己用了哪些字段。

**写入侧同理**：`Export` 主干那个 `WriteChunk` 在 cloudMode 下到不了，不该封装；
云分支的 seal 必须在 `CanonicalizeForProject`/`ChunkID` **之前**，
否则 chunk_id 覆盖的不是服务端实际收到的内容（服务端会校验这两者一致）。

**一处文本合并成功但语义错了**（上一轮的教训，仍然适用）：`sync.go` 的
`exportedChunkKeys` 上游从 4 个返回值改成 5 个，fork 插入的 `openChunkFromCloud`
错误分支仍写着 4 个 `nil`。git 没报冲突，`go vet` 才抓到。
**rebase 后必须跑 `go vet ./...`，不能只看有没有冲突标记。**

**死代码陷阱**：`hasShortFTSTerm` 在 fork 里已经没有调用方了（三个调用点都被
`splitSearchTerms` 换掉），但函数还留着，而且里面也有一个 `< 3` 的长度判断。
本轮做 rune/byte 变异测试时第一次就打在了它身上，测试毫无反应。
要改的是 `splitSearchTerms` 里的 `utf8.RuneCountInString(term) >= 3`。
（当时的 deadcode 检查没报它；`72e40df` 轮起 `make deadcode-check` 会报，0025 已删除这个函数。）

## 下次合并官方代码怎么做

### 先看上游推进了多少

```bash
git fetch upstream
git rev-list --count HEAD..upstream/main
```

**几十个提交量级 → 可以直接 `git rebase upstream/main`**，但仍要逐条检查语义变化。
**几百个提交、或 module path 变了 → 走下面的路线 B。**
不管走哪条，`git branch fork-rebuild-backup-<日期>` 先留个备份分支。

### 路线 B：重放补丁（上游推进过大时）

```bash
git fetch upstream
git switch -c fork-rebuild-next upstream/main
git am docs/fork-patches/*.patch
# 某个补丁挂了:
#   git am --show-current-patch=diff   看它想改什么
#   先去上游代码里确认问题是否仍在；72e40df轮原12个补丁全部仍需保留
#   手工改完 -> git add -A && git am --continue
#   已被上游实现 -> git am --skip
./docs/fork-patches/regenerate.sh
```

**关键纪律**：每个补丁应用前，先去上游代码里核实它要修的问题**还存在**。
早期一轮若不做这一步，会叠两份重复实现（旧0004的prompt幂等、旧0012的失败上限）。
72e40df轮还证明，补丁干净应用也可能撞上新契约：0009必须重写实现，不能直接跳过上游失败测试。

### 合并后必须验证

```bash
# 使用bash；shim目录需预先创建，只记录security参数个数和子命令后exit1
for name in $(env | cut -d= -f1); do
    case "$name" in ENGRAM_*) unset "$name" ;; esac
done
task_root=$(mktemp -d /tmp/engram-check.XXXXXX)
mkdir -p "$task_root/home" "$task_root/data"
HOME="$task_root/home" ENGRAM_DATA_DIR="$task_root/data" ENGRAM_NO_UPDATE_CHECK=1 \
    TMPDIR=/private/tmp PATH="$shim:$PATH" timeout 1800s go test -count=1 ./...
```

**基线不是「全绿」，而且这一栏每轮都在变，必须每次重新测，不能抄上一轮的。**
macOS必须隔离系统security调用：临时HOME不能隔离钥匙串。测试结束核对shim调用数为0，
保留uptime/退出码，并清理task_root。使用物理TMPDIR可避免/var与/private/var的别名差异。
ENGRAM_NO_UPDATE_CHECK=1会使TestCheckLatest的部分预期不同，两树必须保持同样环境。
本轮最新实测结果见开头“fc43849 → 72e40df”，下表保留为历史记录。
在纯净的 `fc43849` 上，这台机器是 **7 个包 / 23 个用例失败**
（`5c41718` 时是 22 个，多出的 `TestCodexRegisteredSessionHandoff` 见下面"不稳定用例"）：

| 包 | 原因 |
|---|---|
| `cmd/engram` | unix socket 路径超 `sun_path` 限制（macOS TMPDIR 太长） |
| `internal/server` | 同上 |
| `internal/mcp` | ambiguous-project 恢复流程依赖 git 身份 |
| `internal/store` | project history / git 检测依赖本机 git 配置 |
| `internal/setup` | locale 把 `mañana` 处理成乱码 |
| `internal/version` | `TestUpdateInstructions` 期望 GitHub Releases URL，实得 brew 串 |
| `plugin` | nudge + unix socket |

**正确做法是先在干净 worktree 上跑基线存下来，再比对 —— 而且要比到用例级，不是包级。**
`internal/store` 这轮在上游就挂，光看包状态分不清是不是 CJK 补丁弄坏的：

```bash
git worktree add /tmp/engram-pristine upstream/main
(cd /tmp/engram-pristine && env -u ENGRAM_CLOUD_TOKEN -u ENGRAM_CLOUD_CA_FILE \
    -u ENGRAM_CLOUD_AUTOSYNC go test -count=1 ./... 2>&1) > /tmp/baseline.txt
grep -E '^--- FAIL' /tmp/baseline.txt | sed 's/ (.*//' | sort -u > /tmp/base-tests.txt
# 改动后同样抽一份 /tmp/mine-tests.txt, 然后:
comm -23 /tmp/mine-tests.txt /tmp/base-tests.txt   # 我引入的回归
comm -13 /tmp/mine-tests.txt /tmp/base-tests.txt   # 我反而修好的
```

**`fc43849` 这轮结果：零回归。** 失败**包**集合逐包一致，唯一多出的是新增的
`cloudcrypto`（通过）。用例级只有一处差异：`TestCodexRegisteredSessionHandoff`
在基线上挂、在 fork 上过。fork 没碰 codex 相关代码，于是在两棵树上**各单独跑 5 次**，
都是 5/5 通过 —— 它是全量负载下的不稳定用例，那次基线失败是偶发，**不能记成"修好了"**。
单次全量跑出来的差异，先重复跑再下结论。

`go vet ./...` 会报 `internal/server/caller_binding_test.go` 的 7 条 "struct literal
uses unkeyed fields"。干净上游上一模一样，该文件 fork 没改，是上游自带的。

**关键改动都要做变异测试**，否则无从判断测试是否真的在保护它。两轮共 7 组（前 5 组在 `5c41718` 轮；`fc43849` 轮唯一起冲突的是 CJK 那条，已重跑第 1 组）：

| 变异 | 预期 | 实测 |
|---|---|---|
| `splitSearchTerms` 的 rune 计数换成 byte | CJK 短词召回归零 | 6 个用例 FAIL |
| `openChunkFromCloud` 改成直通 | 云往返读到密文 | `TestCloudRoundTripThroughSealedChunk` FAIL |
| dashboard 开关包住一条 `/sync` 路由 | 该路由随 dashboard 消失 | `TestWithoutDashboardDropsPreAuthRoutes` FAIL |
| `cycle()` 恢复 push 失败就 return | pull 被阻断 | 7 个用例 FAIL |
| 去掉 `exportedReviewState` 的解封 | （本轮用来**判定该不该加**） | 全包仍绿 → 证明不可达，改动已撤回 |
| 合并 override 不过 `sanitizeForStorage`（`fc43849` 轮） | 凭据落库 | 测试先于修复写，修复前在 plan 一步就 FAIL |
| `chunkForEntry` 不解封（`fc43849` 轮，部署时发现） | oracle 缓存的密文被应用进本地库 | 测试先于修复写，修复前 `obs-oracle-b` 以密文落库 |

最后一行是这套方法最有用的一次：它否掉了一个**看起来显然该加**的改动。

---

## 补丁清单

风险栏是**上游改动撞上来的概率**，不是补丁本身的质量。
括号里是实际撞上的轮次 —— `5c41718` 这轮 0003/0004/0006/0007/0008 都停了。

| # | 补丁 | 主要文件 | 冲突风险 | 可提上游 |
|---|---|---|---|---|
| 0001 | `MaxSearchResults` 20 → 100 | `internal/store/store.go` | 低 | 是 |
| 0002 | prompt import 幂等的回归测试 | `internal/store/store_test.go` | 低 | 是 |
| 0003 | 写入前脱敏凭据（含 `JudgeRelation` 的 `reason`/`evidence`） | `internal/store/store.go`, `relations.go`, `relations_redact_test.go` | 中 | 是 |
| 0004 | 数据目录仅属主可读 | `internal/store/store.go` | 低 | 是 |
| 0005 | 字段级加密包（新包） | `internal/cloud/cloudcrypto/` | **无** | 否（私有需求） |
| 0006 | 两条同步 rail 接入加密 | `internal/sync/sync.go`, `remote/transport.go` | **高** | 否 |
| 0007 | TLS 服务 + 可关 dashboard（含 `ListenDuringStartupTLS`） | `internal/cloud/cloudserver/`, `cmd/engram/cloud.go` | **高** | TLS 部分可以 |
| 0008 | push 失败不阻断 pull | `internal/cloud/autosync/manager.go` | **高**（连续两轮语义冲突） | **是（上游 bug）** |
| 0009 | 改名后生成新upsert，保留ack历史 | `internal/store/store.go` | 中 | **是（上游 bug）** |
| 0010 | CJK 检索 per-term 分流（含无检索词回到 FTS 路径） | `internal/store/store.go`, `search_termless_test.go` | **高** | 是 |
| 0011 | 测试信任测试 CA，不再换 `DefaultTransport` | `cmd/engram/autosync_e2e_test.go` | 中 | 否（依赖 0007） |
| 0012 | 断言明文前先解封 chunk | `internal/sync/sync_test.go`, `isolated_session_test.go`, `import_lazy_history_test.go` | 中 | 否（依赖 0006） |
| 0013 | 钥匙串镜像不覆盖、测试不访问系统钥匙串 | `internal/cloud/cloudcrypto/` | 低 | 否（依赖 0005） |
| 0014 | 分类缓存解封后的明文落库回归测试 | `internal/sync/sealed_import_test.go` | 低 | 否（依赖 0006） |
| 0015 | DeepSeek Harness HTTP适配器 | `plugin/dsh/**`, `.gitattributes` | 低（新目录） | 可以考虑 |
| 0016 | DSH共享协议清单与CI | `internal/setup/memory_protocol_test.go`, `plugin/delivery_guarantee_test.go`, `ci.yml`, `ci-technical-contracts.test.mjs` | 中（上游常改） | 可以，依赖0015 |
| 0017 | DSH原生save应答恢复窄例外 | `skills/plugin-thin/SKILL.md` | 中（规则需审查） | fork规则；需上游另行批准 |
| 0018 | `engram setup dsh`内嵌安装 | `internal/setup/**`, `cmd/engram/**`及安装文档 | 中（上游常改） | 可以考虑，依赖0015/0016 |
| 0019 | README 顶部的 fork 说明（含项目命名与发布说明） | `README.md` | 低（只在开头两行之后插入） | 否（fork 专有） |
| 0020 | `engram projects rename` 及 autosync 守卫 | `internal/store/project_rename.go`, `store.go` 的 `MigrateProject`, `cmd/engram/project_rename.go` | 中（`MigrateProject` 上游常改） | 可以考虑，依赖0009 |
| 0021 | any 模式短词按命中词数排序 | `internal/store/store.go` 的 `SearchContext` | **高**（与0010同一函数） | 是 |
| 0022 | 非 git 目录用自己的文件夹名（保留 `mcp.go` 兼容辅助函数） | `internal/project/detect.go`, `inspect.go` 及大量测试 | **高**（删除面大，测试文件上游常改） | 需上游讨论（改变既有语义） |
| 0023 | 显式传入当前目录别名时归一 | `internal/project/labels.go`, `internal/mcp/mcp.go`, `server.go`, `cmd/engram/main.go`, `plugin/dsh`, `plugin/pi` | 中 | 可以考虑，依赖0022/0015 |
| 0024 | 清理 fork 留下的死代码 | `cloudcrypto.go`, `cloudserver.go`, `store.go` | 低 | 否（清的是 fork 自己的代码） |
| 0025 | fork-rebuild 跑 CI，绿了自动发布 Release | `ci.yml`, `fork-release.yml`, `scripts/fork-release.sh`, `README.md` | 中（`ci.yml` 上游常改） | 否（fork 专有） |
| 0026 | 默认搜索无全词命中时回退任一词并标注 | `internal/store/search_fallback.go`, `store.go`, `internal/agentops/reads.go`, `internal/mcp/mcp.go`, `server.go`, `cmd/engram/main.go`, agent contract | **高**（`SearchContext`、mem_search 上游常改） | 否（与上游 #233 决定相反） |
| 0027 | 本机云同步管理面：加入/停止/扫描疑似密码/展示用打码/状态字段 | `internal/server/sync_admin.go`, `server.go`, `internal/store/sync_admin.go`, `store.go`, `internal/cloud/autosync/blocked_projects.go`, `remote/transport.go`, `cmd/engram/autosync_status.go`, `main.go` | 中（`server.go`、`store.go` 上游常改） | 可以考虑，接口形状需上游讨论 |
| 0028 | Paseo 适配器（右上角同步按钮、状态栏、记忆面板） | `plugin/paseo/**` | 低（新目录） | 否（面向 Paseo） |
| 0029 | CI 跑 Paseo 适配器的类型检查和测试，刷新 ci.yml 基线哈希 | `.github/workflows/ci.yml`, `.github/scripts/issue-refresh-router-workflow.test.mjs` | **高**（上游每改 `ci.yml` 都要重算哈希） | 否（fork 专有） |
| 0030 | 云端自动授权 managed 身份（默认关） | `internal/cloud/cloudserver/auto_grant.go`, `cloudstore/auto_grant.go`, `internal/cloud/config.go`, `cmd/engram/cloud.go`, `cloud_runtime_auth.go`, `DOCS.md` | 中（`authorizeProjectScope` 上游会动） | 需上游讨论（默认关的开关） |

### 依赖关系

- **0005 → 0006**：**0005 单独应用不是终态。** 0005 用随机 nonce，0006 改成
  HMAC 派生的确定性 nonce。只应用 0005 会得到一个 chunk_id 每次都变、
  服务端去重永不命中的版本。
- **0006 → 0007**：无强依赖，但 0007 的 TLS 是 0006 加密数据实际能安全传输的前提。
- **0006 → 0012**：加密 chunk 的明文断言必须先解封。
- **0007 → 0011**：独立 TLS transport 需要通过显式 CA 入口信任测试服务器。
- **0005 → 0013**：修复 cloudcrypto 创建密钥时的系统钥匙串副作用。
- **0006 → 0014**：保护session分类的decoded缓存，不让后续调用将密文应用进本地库。
- **0015 → 0016、0018**：适配器是协议清单/CI与内嵌安装的来源，不能只取setup。
- **0015 + 0017**：DSH ledger恢复必须保留窄例外，不能将重放权限扩到其他工具。
- **0016 → 0018**：协议清单的源文件项和嵌入项顺序承接。
- **0009 → 0020**：rename 依赖0009的backfill去重条件为已ack记录生成新upsert；守卫防止在途push把已迁移的行ack掉。
- **0010 → 0021**：两者都改 `SearchContext` 的 any 模式，重放时先落0010。
- **0022 → 0023**：别名集合基于不再扫描子目录的检测结果；0023同时改 `plugin/dsh`（0015）及其嵌入副本（0018）。
- **0019 → 0024**：0024改的是0019插入的那段说明。
- **0005/0007/0010 → 0025**：删除或改接的都是这三个补丁留下的函数，重放时它们必须先落。
- **0019 → 0026**：0026在0019的说明末尾加了 Releases 一段，下一轮和0024一起并入0019。
- **0010 → 0027**：0027修的是0010分流逻辑的回归，下一轮并入0010。
- **0021/0027 → 0030**：回退复用0021的命中词数排序（抽出 `searchLIKEScores`），并且必须保持0027对无检索词查询的处理。
- **0016/0026 → 0028**：哈希必须对应应用完所有改动 `ci.yml` 的补丁之后的文件；以后任何补丁再改 `ci.yml`，都要同步更新这个哈希。
- **0031 → 0032**：插件调用0031新增的路由和 `/sync/status` 字段，必须先落0031。
- **0032 → 0033**：CI 步骤运行插件的类型检查和测试。
- **0028 → 0033**：0033改了 `ci.yml`，哈希在同一个提交里刷新；以后再有补丁改 `ci.yml`，仍要同步刷新。
- **0034 独立**：与0031–0033无依赖，但同样改 `DOCS.md` 和 `cmd/engram/main.go`；重放时按编号顺序落即可。
- **0031/0034 → 0035**：0035只改这两个补丁里的新代码，重放时它们必须先落；下一轮并入它们，不再单列。
- **0036 独立**：只改上游自带的测试文件，与其他补丁无关；上游修掉同一处之后可直接 `git am --skip`。

---

## 曾被上游取代的两个补丁（`a2199d9` → `9997a85` 那轮）

### 旧 0004 — prompt import 幂等（实现已取代，测试保留）

上游 `Store.Import()` 的 prompt 分支现在用的是
`INSERT ... SELECT ... WHERE NOT EXISTS (sync_id)` + `RowsAffected`，
**和旧补丁一字不差**。实现丢弃，两个回归测试保留为新 0002 ——
它们在上游实现上直接通过，钉的是行为而非补丁。

### 旧 0012 — 失败上限改为限流

上游 `9428a21 fix(autosync): retry after failure ceiling (#882)` 做了同一件事，
思路和实现基本一致。整条丢弃。

`5c41718` 这轮**没有新增被取代的补丁** —— 12 条全部仍需保留。

---

## 每个补丁

### 0001 — `MaxSearchResults` 20 → 100

上游硬编码 20，`--limit 1000` 会被**静默截断**。默认值出现在
`DefaultConfig()` 和 `FallbackConfig()` **两处**，只改一处的话 fallback 路径仍是 20。

rebase 时注意：如果上游把这个值改成可配置，直接用上游的，丢掉本补丁。

---

### 0002 — prompt import 幂等的回归测试

见上文「被上游取代」。保留 `TestImportSkipsPromptWithExistingSyncID` 和
`TestImportGeneratesSyncIDForPromptWithoutOne`，防止将来重构把守卫弄丢——
那会让每次重试导入都把 prompt 语料翻倍。

---

### 0003 — 写入前脱敏凭据

**问题**：上游写入路径上唯一的过滤是 `stripPrivateTags()`，只是一个正则
`(?is)<private>.*?</private>` —— 要靠 agent **主动**用标签把密钥包起来才会被剥掉。
实测迁移进来的 18,160 条记忆里有 **11 个唯一凭据、43 处**，包括 2 个
GitHub PAT 和 7 个 `sk-` API key。

**上游结构变化（重要）**：`preparePromptContent` 没了，现在叫
`prepareStoredContent`，返回值多了 `TruncationMetadata`。而且
**AddObservation、两条 prompt 路径、UpdateObservation 四个内容写入点全都走它**，
所以正文只需要改这**一处**，不像旧补丁那样挂 9 个点。

剩下需要单独挂的是绕过它的路径：
- `AddObservation()` 的 title
- `UpdateObservation()` 的 title、空内容守卫、title 赋值
- `SuggestTopicKey()` 两处（topic key 会和 observation 一起持久化）
- `EndSession()` 的 summary —— **上游这里连 `<private>` 过滤都没有**

**`5c41718` 这轮 `EndSession` 又变了**：上游把它重构成 `endSessionOperation(id, summary)`，
返回一个 `func(*sql.Tx) error`，而且**有两个调用方** —— `EndSession` 和上面那个
runtime-session 创建路径。脱敏放进 `endSessionOperation` **内部**而不是 `EndSession`，
两个调用方一起覆盖，比原补丁更严。

**`72e40df` 轮**：上游又拆出 `endSessionSummaryOperation(id, summary any)`。
脱敏仍在 `endSessionOperation(id, summary string)`，再经 `nullableString` 传给新 helper；
不能放进新 helper，否则 FinalizeSession 保留的历史 summary 会被再次改写。
脱敏/裁剪后若为空，保存为 NULL；相对旧 fork 的空字符串，JSON 的 `summary:""`
会变成省略字段，这是可见行为变化。私密标签和凭据通常替换为 `[REDACTED]`，并不会变空；
纯空白会变空。FinalizeSession 对历史 NULL/空串的精确保留不变。

**`fc43849` 这轮多了一条绕开 `prepareStoredContent` 的写入路径**：
`ConsolidateObservations`（`internal/store/consolidate.go`）用自己的 INSERT 写合并后的
survivor，调用方给的 title/content override 原样落库。现在在构建 plan 时就对 override
套 `sanitizeForStorage`，所以返回给调用方的 plan 里也看不到原文。override 过滤后为空时
回落到源记录拼接，源记录在写入时已经过滤过。测试放在 fork 独有的
`consolidate_redact_test.go`，因为上游还在频繁改 `consolidate_test.go`。
测试先于修复写，修复前它在 plan 那一步就失败（原始凭据已出现在返回的 plan 里）。
这同时补上了上游自己在这条路径上缺的 `<private>` 剥离，值得提给上游。

还有一处仍然直接用 `stripPrivateTags` 而没换成 `sanitizeForStorage`：
`replaceObservationContent`（`mem_update` 的 find/replace 路径）。
这在 `9997a85` 上就是这样，**是原补丁本身漏的一处，不是 rebase 弄丢的**。
find/replace 写进去的替换文本因此只过 `<private>` 过滤、不过凭据脱敏。
修它要改行为、要配回归测试，本轮按保真重放处理，没动。

**误报防护**：专门测了「看着像密钥但不是」的文本必须原样保留——
`we use sk-learn for the model`、`AKIA is the prefix for AWS access key ids`。
一个会在这些上误伤的过滤器会持续损坏正常记忆。

**验证**：`TestAddObservationRedactsCredentials`、`TestPromptAndSessionSummaryAreRedacted`、
`TestRedactionLeavesOrdinaryProseAlone`、`TestSuggestTopicKeyDoesNotLeakCredentials`。
上游的 `TestContentTruncationMeasuresRedactedBytes` 也仍然通过——把脱敏放进
`prepareStoredContent` 让字节统计量的是真正落库的内容。

---

### 0004 — 数据目录仅属主可读

**范围在 `a2199d9` 那轮就缩小了。** 旧补丁声称三个缺口（目录 0755、`engram.db` 0644、
WAL 边车 0644），实测**只剩第一个**：

```
PROBE dir           = 0755   <- 唯一缺口
PROBE engram.db     = 0600
PROBE engram.db-wal = 0600
PROBE engram.db-shm = 0600
```

上游的 `ensureDatabaseFile` 已经用 0600 建主库，而 SQLite 让 WAL 边车
**继承主库权限**。目录才是那个还敞着的门。

`secureDBFiles()` 保留，但定位从「修复缺口」改成「升级路径」：
在 `ensureDatabaseFile` 改用 0600 之前建的库仍是旧权限，打开它不会重新改权限。

`EnsureInstanceID` 自带一个 `os.MkdirAll(dataDir, 0o755)`，它在 `newStore` 之后跑、
`MkdirAll` 不改已存在目录的权限，所以原本无害；但它是导出的，
`cmd/engram/main.go:690` 直接调用，所以也改成同一个常量。

**变异测试结论**：去掉 `secureDataDir` → 测试失败（目录断言）；
去掉 `secureDBFiles` → 测试**不失败**。正是这一点让本轮把说法收窄，
而不是照抄旧 commit message。

**`5c41718` 这轮多了一个顺序约束**：上游在 `newStore` 里新增了
`checkDataDirectoryFilesystem(cfg.DataDir)`，它会**向上找第一个已存在的祖先目录**
来判断是不是网络文件系统（注释写明"without creating the data directory"）。
所以它必须跑在建目录**之前** —— 顺序是 `checkDataDirectoryFilesystem` → `secureDataDir`。
反过来写，探测永远落在刚建好的空目录上，网络文件系统的拒绝逻辑就失效了。

**`72e40df` 轮**：上游将上述探测纳入 `ValidateDataDirectory`，顺序更新为
`ValidateDataDirectory` → `secureDataDir`。新的 `EnsureInstanceIDContext` 同样使用
dataDirPerm，并保留所有启动取消检查；连接预热后的 secureDBFiles 也保留。

---

### 0005 — 字段级加密包（新包）

`internal/cloud/cloudcrypto/`，AES-256-GCM。**全新目录，上游没有同名文件，冲突风险为零。**

**为什么是字段级而不是整体加密 payload**：服务端不是哑存储。
`InsertMutationBatch()` 会 `json.Unmarshal` 每条 entry 做 materialize，
`WriteChunk()` 要索引 session 和计数，两者都校验
`entries[i].project` / `sessions[i].id` / `observations[i].sync_id` 非空。
整体加密会在 push 时被直接 413/400 拒绝。

所以只封**服务端从不读的字段**：observation 的 title/content、prompt 的 content、
session 的 summary。JSON 结构和所有结构字段原样保留，**服务端一行都不用改**。

**明确不隐藏的**：项目名、sync_id、session_id、observation type、scope、topic_key、
时间戳、每项目条数。运营者仍能看到「你在哪些项目上、什么时候、做了多少」，但看不到内容。

**密钥**：`<dataDir>/cloud.key`，32 字节，`0600`。丢了云端数据永久不可读
（本地 SQLite 仍是明文）。默认开启，只有 `ENGRAM_CLOUD_ENCRYPT=0` 能关。

---

### 0006 — 两条同步 rail 接入加密

**这是整套改动里最容易出静默错误的一个补丁**，也是冲突风险最高的之一。

engram 有**两条**云同步通道，漏一条就是静默明文泄露：
- **chunks rail**：`internal/sync/sync.go` 的 `Export`/import 路径
- **mutations rail**：`internal/cloud/remote/transport.go` 的
  `MutationTransport.PushMutations`/`PullMutations`

**上游结构变化（本轮踩到的）**：

1. **云导出路径变了。** 现在是 `exportCloudMutationChunks`，会把一次导出
   切成大小受限的多片（#833）。封装要放在**分片循环内部**，且必须在
   `CanonicalizeForProject` 和 `chunkcodec.ChunkID` **之前**——
   服务端会校验 `chunk id does not match payload hash`。

2. **读 chunk 的地方会随上游增长：3 处 → 4 处（`a2199d9`）→ 6 处（`5c41718`）→ 7 处（`72e40df`）。**
   `preflightLegacyChunkOwnership` 是 `a2199d9` 那轮新增的，也会读 chunk body，
   漏掉它会让 legacy 导入在密文上报 JSON parse 错误。
   另外 `exportedRelationKeys` 改名成了 `exportedChunkKeys`。
   **每轮都要重新列调用点逐个判断，不能按处数对**；
   读点逐个判断时，**要追到数据最终流向**：`chunkForEntry` 只读 sync_id，但它的缓存会被
   应用循环复用，所以它必须解封（`fc43849` 轮修复，详见「本轮」一节）。

3. `internal/sync` 自己就是 `package sync`，导入标准库要用 `stdsync "sync"`。

**`72e40df` 的 decoded 缓存**：sessionIDsAvailableInChunks 新增缓存参数，
必须在 !ok 分支读取后先解封，再 Unmarshal 和写缓存。当前生产调用仅来自
importModeLocal 分类；正常本地 sync 的 cloudMode=false，解封是直通。
因此还要用开启 cloudMode 的测试直接覆盖该内部路径，不能假定普通云往返测试已经守护它。
新增的第7处 ReadChunk 是本地 ExportWithOptions 的存在性检查，不解析正文，无需解封。

**两个必须知道的坑**（都是实测踩出来的）：

1. **`ChunkData` 有第四个字段 `Mutations`。**
   只封 `sessions`/`observations`/`prompts` **等于没封**——
   `buildImportMutations()` 优先读这个 journal，每条 title 和正文都有一份完整明文副本。
   而且因为导入走 journal，**关掉解密往返测试照样通过**，表面上一切正常。

2. **nonce 必须是确定性的。** chunk_id 由内容哈希推导，随机 nonce 会让
   chunk_id 每次都变、服务端去重永不命中。所以用 HMAC 派生的合成 IV。

**rebase 要点**：上游一旦改 `Syncer.Export` 或增加 chunk section，就要重新确认
「所有含正文的字段都被封了」。**不要只看测试是否通过**——必须做变异测试：

```bash
# 关掉全部解封 -> 往返测试必须失败
# 跳过 chunkMutations -> TestCloudExportSealsTheMutationJournalToo 必须失败
```

本轮两条都实测过，分别报
`imported title "enc:v1:..." not present in source` 和
`mutations[1].payload.title went out in the clear: "project observation"`。

**两个上游测试需要改，不是修**（它们断言的正是封装刻意打破的东西）：
- `TestCloudSyncPreservesPiPromptIdentityUnderProjectScope` 跨 store 导入，
  需要 `shareCloudKey`
- cloudstore 的 prompt 删除传播测试按**明文**匹配 dashboard 行。
  dashboard 在本 fork 里永远看不到明文，按明文匹配会让正向断言**空过**。
  helper 改成封装后再比对（确定性 nonce 让它可复现），
  并在明文真的泄漏到 dashboard 时显式失败。#837 的删除传播契约本身没动。

---

### 0007 — TLS 服务 + 可关 dashboard

**`72e40df` 轮**：上游新增 WithVersion/version，与 TLS/dashboard 字段、选项全部保留。
routes()+mountDashboard() 的31条显式 HandleFunc 与上游排序比较一致，
dashboard.Mount 仍在开关内，配置中的 Version: s.version 仍在。

**上游把 dashboard 做大了**，这是本轮改动最多的一条。

**服务端**：
- `WithTLS(certFile, keyFile)` — 走 `http.ListenAndServeTLS`。
  半配置（只给 cert 不给 key）被忽略而不是崩掉。
- `WithoutDashboard()` / `WithDashboardFromEnv()`（`ENGRAM_CLOUD_DASHBOARD=0`）

**`routes()` 的边界是这条补丁最容易写错的地方。** dashboard 现在有 ~75 行，
横跨 `dashboard.Mount`、`/dashboard/bootstrap`（GET+POST，**预认证**）、
以及 8 条 `/dashboard/admin/*`。本轮把整块抽成 `mountDashboard()` 方法，
守卫包住**调用**。

**如果只把守卫包在 `dashboard.Mount` 之后那批 `HandleFunc` 上**——也就是旧补丁
较小的 diff 暗示的形状——`dashboard.Mount` 仍会注册 `/dashboard`、
`/dashboard/login` 和整个浏览器界面，而 `/dashboard/bootstrap` 返回 404，
**从外面看像是关掉了**。

旧版 `TestWithoutDashboardDropsPreAuthRoutes` 只探 `/dashboard/bootstrap`，
**抓不到这个错误形状**。本轮扩展成探 `/dashboard`、`/dashboard/`、
`/dashboard/login`、`/dashboard/health`、`/dashboard/browser/prompts`、
`/dashboard/admin/users/{id}`，并断言 `/sync/pull` 和 `/health` 必须存活。
变异测试：让守卫失效 → 测试在 `/dashboard` 上失败。

**`5c41718` 这轮又踩到同一个边界，方向相反。** 上游在被这条补丁**搬走**的那段路由里
新增了 4 条 `/sync` 路由：`session-authorities`、`prompt-pair-claims`、
`prompt-source-attestations`、`prompt-source-attestations/verify`。
`git rebase` 把那整段标成冲突（fork 侧是"已删除"），**直接取 fork 侧就会把这 4 条一起丢掉**，
服务端静默少 4 个端点。正确做法是把它们一起挪到开关之外，并且解完之后断言
上游那 19 条路由在 `routes()` 顶部**全部就位**（逐行 `in` 检查，不靠眼看）。

这 4 条也加进了存活探测（按各自的 method 探，POST 路由用 GET 探会得到 405 而不是 404，
断言会假过）。变异测试：把其中一条塞进 dashboard 开关里 →
`POST /sync/session-authorities disappeared along with the dashboard`。

**客户端**：上游新增了 `newRemoteHTTPClient`，带一个「不把 bearer token 带到
非 HTTPS 跳转」的重定向保护。本轮**把 CA 支持合并进它**而不是替换，两重保护都在。
构造函数改为向上传播它的 error —— 坏的 `ENGRAM_CLOUD_CA_FILE` 必须响亮失败，
不能静默退回系统信任库。

`ENGRAM_CLOUD_CA_FILE` **只信任这一张证书，不碰系统信任库**。
自签方案的常规做法是往 System keychain 装信任根：要 sudo、全机生效、
CA 私钥泄露等于对所有 HTTPS 流量的中间人许可证。

---

### 0008 — push 失败不再阻断 pull

> **2026-09-23 更新：上游追上了一半，本补丁的实现已经改成融合而非替换。**
> 上游现在会在 push 返回 `nonEnrolledPendingError` 时继续 pull，而且做得比 fork 细：
> 用 `pullPreservingSyncState` 避免 pull 顺手清掉 blocked 状态，
> 再用 `recordBlockedAfterSuccess` 把状态补回去（`recordBlocked` 会清空 `BackoffUntil`，
> 单用它就是 fork 当初描述的那个「永远重试不自愈」）。
> **但上游只覆盖 `nonEnrolledPendingError` 这一种 push 错误**，
> 其余 push 失败仍然 `return`、仍然带着 pull 一起停。
> 所以 fork 保留「任何 push 失败都继续 pull」的语义，但内部改用上游这两个新方法：
> blocked 走 `pullPreservingSyncState` + `recordBlockedAfterSuccess`，
> 其余走普通 `pull`。下次 rebase 时先确认上游是否已经把覆盖面扩到全部 push 错误，
> 如果扩了，这条补丁就只剩 `failedPhase` 参数那部分。
>
> 踩坑记录：合并时把「持久化 blocked 状态失败」的 phase 传成了 `PhasePushFailed`，
> 上游测试 `TestManagerCycleRecordsBlockedStatePersistenceFailureAfterSuccessfulPull`
> 期望 `PhasePullFailed`——那个失败发生在 pull **之后**，按 pull 阶段归类。

**上游原本的缺陷**：`cycle()` 里 push 一失败就 `return`，pull 根本不执行。
一个项目没 enroll，push 返回 `nonEnrolledPendingError`，
**整台机器所有项目的拉取一起停摆**。更糟的是 `recordBlocked` 把 `BackoffUntil`
设成 `nil`，于是每个 poll 周期重试一次、每次以同样理由失败，
**永远卡住不自愈**。

实测现场：WSL 因 8 条 `solana-arb-bot` 待推积压而 degraded，
`last_pulled_seq` 停在 27562 不动，直到 `engram cloud enroll` 解除阻塞才恢复。

`recordFailureWithReason` 改成显式接收失败阶段，不再从 `m.status.Phase` 推断——
pull 先跑之后，记录 push 错误时 phase 已经是 `PhasePulling`，
推断会把每个 push 失败都误标成 pull 失败。

**一个上游测试断言的正是本补丁移除的行为。**
`TestManagerCyclePartialPushFailureSkipsPullAndHealthyState` 捆了三条断言：
①失败被记录+backoff ②跳过 pull ③不标记 healthy。
①③照旧，只翻转 ②，并把测试改名为
`...StillPullsAndAvoidsHealthyState`，免得名字继续描述 fork 已经没有的行为。
**这是对上游的刻意分歧，不是合并事故。**

**`5c41718` 这轮上游又往前走了一点，而且多了两个同类测试。**
上游新增 `safeOutboundBlock(err)`，把"可以放行 pull"的判定从单一错误类型
扩成一棵错误树，涵盖 `nonEnrolledPendingError` 和 `promptPreflightError`
（后者报 `prompt_provenance_blocked` 这个新 reason code），
`errors.Join` 出来的多错误只有**全部**是这两类才放行。
**transport 失败仍然 `return`，仍然带着 pull 一起停。**

合并方式：保留上游的分类（包括那个新 reason code），只去掉它的提前 `return` ——
`isBlocked := pushErr != nil && safeOutboundBlock(pushErr)`，blocked 走
`pullPreservingSyncState` + `recordBlockedAfterSuccess`，其余走普通 `pull`，
最后才按 `PhasePushFailed` 记录 push 错误。

`recordFailureWithReason` 的函数体也变了：上游新增 `setCycleStatusLocked(phase, reasonCode, msg)`
（比 fork 原来的裸 `m.status.Phase = failedPhase` 多设 reason 字段、还尊重 `m.disabled`）。
取上游的 helper，相位仍用 fork 显式传入的那个。

两个新的上游测试断言跳过 pull，照同样手法处理：

| 上游测试 | 处理 |
|---|---|
| `...PromptBlockMixedWithTransportFailureSkipsPull` | 4 条断言里只翻转 pull 那条，改名 `...StillPulls` |
| `...KeyedPromptBlockAllowsInboundProgress` | uncertain-preflight 分支翻转。实测 fork 下 `pulls=1`、远端 Seq 7 的 mutation 成功到达，同时 `push_failed` + backoff + `ConsecutiveFailures=1` + 持久化失败消息全部保留 |

变异测试：恢复短路 → **7 个用例**失败（上一轮 5 个）。

---

### 0009 — 改名后以当前内容重新推送已同步记录

动机不变：827条observation的实体表已改名，journal仍在旧项目名下，手动同步只能推54条pending。
根因是backfill只按entity_key/source判定已入队，不看已ack行当初代表哪个project。
ack只设置acked_at，disposition仍是pending，旧历史因而一直压住新项目的backfill。

**`72e40df`轮接受上游契约**：`project_canonicalization_test.go` 要求已ack的journal整行不变。
旧实现 `requeueAckedProjectSyncMutationsTx` 改payload/project并清ack，确定性违反该契约，现已删除。
上游的 `migrateProjectSyncIdentityTx` 和其后的backfill保持原有顺序与职责。

新去重条件是 `sm.acked_at IS NULL OR sm.project = ?`：未ack的pending/quarantined继续覆盖实体，
因为上游会迁移它们；已ack行只有project等于当前所属项目才算覆盖。
否则从当前实体行构造一条新upsert，旧journal不动，也避免重放旧payload覆盖对端的新内容。
检测器projectSyncBackfillRequired、projectNeedsBackfill、enrolledProjectsNeedingBackfill与写入谓词同步。
所有外部project值都用绑定参数；批量发现查询按源行的有效project作静态SQL关联比较。
syncDeleteTombstoneNeedsBackfill未改。

project来源已核对：session用自身；空project的observation/prompt在journal边界从session推导；
relation使用源observation的有效project。session归属的observation正文payload可仍省略project，
journal.project记录有效归属，不需要改动上游payload语义。

`TestMigrateProjectRepushesAlreadySyncedRecords` 和 `TestMergeProjectsRepushesAlreadySyncedRecords`
覆盖五种实体样本、历史整行不变、当前内容、pending/quarantined去重与再次backfill幂等。
去掉新谓词：新upsert为0而失败；恢复原地UPDATE：新测试和上游显式合并测试都因历史改变而失败。

审查补充 `TestProjectRenameAckedBackfillStaysIdle`：MigrateProject与非explicit MergeProjects
都覆盖session、显式/空project observation、软删除observation的delete、prompt及relation。
用sync成功推送后的生产入口AckSyncMutationSeqs完成ack，再跑backfill，整个journal不变；
projectNeedsBackfill、projectSyncBackfillRequired和enrolledProjectsNeedingBackfill都报告无需处理。
project比较临时加#后缀后，两条路径都从12行涨到18行而失败，恢复后各5次通过；
store和cloudcrypto全包通过，security shim日志0行。生产代码未改。

---

### 0010 — CJK 检索 per-term 分流

**上游已经自己修了一大半。** `9fc7663 fix(store): support CJK FTS5 search (#924)`
把 FTS 表换成了 `tokenize='trigram'`（4 处全是上游的了），
而且 `hasShortFTSTerm` 用的是 `utf8.RuneCountInString` 而**不是** `len` ——
旧 README 里担心的 PR #537 那个「所有 term 都短才回退」的逻辑也不存在了，
现在是「任一 term 短就回退」，`反向代理 内存` 这类混合查询**不再返回 0**。

**剩下的问题是排序，不是召回。** 上游一旦发现短词就把**整条查询**
送进 `buildSearchLIKEQuery`：`rank` 硬编码 `0.0`，`ORDER BY updated_at`，
BM25、title/content 权重、以及新的 pinned/recency/stability 复合排序**全部丢弃**。
中文里长词配两字词是最常见的查法，所以实际上大多数真实查询都掉进这条路径。

per-term 分流让长词继续走 trigram MATCH，短词在基表上取交集，
结果保留真实相关性分数。`TestSearchCJK_MixedLengthQuery` 现在显式断言
`rank != 0`，改回整条降级就会失败。

**两处 fork 原始形状没能存活**：

1. **`"any"` 模式用不了这套。** OR 语义下短词必须能**增加** FTS 没命中的行，
   而挂在 FTS 联接上的谓词只能**减少**行。这个组合保留上游的 LIKE 扫描，
   正是 `TestShortTermFallbackEscapesAndPreservesFiltersAndMatchModes` 钉住的。
2. **全短词查询**也留在上游 LIKE 路径，不再另开私有路径；
   但 `termPredicate` 让那条路径按脚本区分：短拉丁词走 GLOB 词边界
   （`go` 不再命中 `golang`/`algorithm`），CJK 和 ≥3 rune 的词保持子串匹配。
   上游的列覆盖（含 `type`、`project`）和转义测试原样不动。

**最危险的细节仍然是 rune 而非 byte 计数**：2 字中文词是 6 字节，
用 `len()` 会误判成长词 → 送进 MATCH → trigram 索引不到 → **静默返回 0**。
变异测试：换成 `len()` → 4 个 CJK 用例失败，其中
`expected 2 rows containing 代理 inside a longer run, got 0`。

**代价**：trigram 索引膨胀约 5.3×（14.4MB 原文 → 76MB 索引）。

---

### 0011 — 测试信任测试 CA，不再换 `DefaultTransport`

0007 给云客户端装了自己的 `http.Transport` 和显式 root pool。
在那之前，测试靠 `http.DefaultTransport = srv.Client().Transport` 让自签证书被接受；
之后这个赋值**够不着**客户端了，于是 4 个测试常年报
`x509: certificate signed by unknown authority`。

这 4 个失败在 rebase 前的 fork 上就存在，不是本轮 rebase 造成的，
但既然 0007 是 fork 自己的补丁，这笔测试债也该 fork 还。

改法是让测试走 0007 自己提供的入口：把 `httptest` 服务器的证书写成 PEM，
`t.Setenv("ENGRAM_CLOUD_CA_FILE", path)`。这样测的是**真实的信任路径**，
而不是一个已经不存在的钩子。`cmd/engram` 里 5 个调用点共用 `trustTLSServer`
这一个 helper，改它一处即可；`internal/sync` 的契约测试单独加了个等价 helper。

涉及：`TestAutosyncPushPullRoundTrip`、`TestCmdMCPAutosyncPollTickerPullsDuringServe`、
`TestCmdMCPAutosyncPushesWriteDuringServe`、`TestRemoteTransportImplementsTransportContract`。

---

### 0012 — 断言明文前先解封 chunk

上游本轮新增的 `TestCloudExportPropagatesFindReplace` 把 chunk 从 transport 上取下来，
直接 `json.Unmarshal` 后断言 `Content == "new new"`。
0006 的字段级封装让那里是 `enc:v1:...`，断言必然失败。

这是**上游新测试撞上 fork 特性**的第三例（前两例见 0006 结尾），
处理方式一致：不改断言的意图，只在读之前 `sy.openChunkFromCloud(payload)`，
和真实的对端 pull 路径一样。

**下次 rebase 的预期**：上游每新增一个「直接读 chunk 正文」的测试，
就会多一例。判据很简单——失败信息里出现 `enc:v1:` 前缀，就是这一类，
加解封即可，不要去动 0006。

---

### 0013 — 钥匙串镜像不覆盖、测试不访问系统钥匙串

全量测试在临时 HOME 中生成密钥，却调用真实 `security add-generic-password -U`，
覆盖系统用户的 `engram-cloud-key` 镜像。登录钥匙串按系统用户划分，不受 HOME 隔离。

2026-10-25测试后的真实条目被随机测试key覆盖已由编排者核实；真实cloud.key文件未动。
本提交正文记录了该事故、生产恢复风险及修复方式，真实钥匙串恢复另行授权，worker不执行。

2026-10-25 后续冒烟又发现同步镜像无超时：开启 autosync 且数据目录全新时，
`serve` 在 `EnableSealing → LoadOrCreateKey → mirrorToKeychain` 中阻塞，尚未监听端口。
编排者实测 `security` 挂起超过一分钟，goroutine dump 指向 `runSecurity`。

镜像先校验 USER（空时用 engram），仅接受 `[A-Za-z0-9._-]+`；
base64 密钥仅接受 `[A-Za-z0-9+/=]+`。不合法时不执行任何命令。
先用 3 秒 context 查询 `find-generic-password -s <service> -a <account>`，不带 `-w`，
只查属性、不读取密钥。返回 0 就跳过；仅返回 44 才添加；其他错误或超时均跳过。
添加改用 `security -i`，通过 stdin 输入一行 add 命令，密钥不进入进程 argv，
不传 `-U`，使用 5 秒 context 超时杀进程。已有条目及查询后并发插入的条目都不覆盖。
整体最坏约 8 秒返回。文件仍是权威数据，镜像仍是 best effort。
LoadOrCreateKey 仅在 `!testing.Testing()` 时镜像，测试二进制完全不碰系统钥匙串。
KeyFromKeychain 的恢复行为不变。

runSecurity 测试缝传 context、stdin 并返回退出码；测试假实现覆盖已有/缺失条目、
查询异常、两个超时、非法输入、空账户默认值及测试二进制守卫，不运行真实 security。
三组变异（强制判为不存在、去掉添加超时、密钥放回 argv）均使对应回归失败，
逐组恢复后 `git diff --quiet` 通过。构建、cloudcrypto vet、三包定向测试及 cloudcrypto 全包通过。
`make lint` 因本机缺少 golangci-lint v2.13.2 未能执行检查，任务禁止联网安装。

合成场景的假 security 对 find 返回 44，对 `-i` 挂起 60 秒；修复后二进制
在 5.657 秒内 `/health` 返回 200，随后已停止。原定 `http://127.0.0.1:9` 被现有
HTTPS bearer 门禁拒绝，不能触发镜像；有效场景改用同一不可达地址的
`https://127.0.0.1:9`，没有改动门禁。全部运行使用临时 HOME、物理 TMPDIR、
清空继承的 ENGRAM_* 和拒绝真实 security 的 shim。普通 shim 日志 0 行，
有效合成 shim 日志 2 行，只记参数个数和子命令名，不记录密钥。
命令、uptime、退出码、变异和启动证据见本次 f8 报告。

---

### 0014 — 分类缓存解封后的明文落库回归测试

当前生产session分类仅用于本地模式，普通本地sync的cloudMode=false，解封是直通。
因此去掉该解封，原有sync全包仍通过。测试明确开启cloudMode后调用内部local分类流程，
用v2 chunk经过sessionIDsAvailableInChunks → decoded缓存 → apply，断言明文落库。
变异状态失败，修复状态通过。它守护内部缓存契约，不声称普通云Import当前会走这条分支。

---

### 0015 — DeepSeek Harness 原生 HTTP 适配器

新增 `plugin/dsh/**` 和 runtime-contract 的LF规则，复用Pi契约但不运行时import任何
`@deepseek-ai/*` 包；Node原生剥离可擦除TS，工具只通过宿主ctx注册。
23个operation、user prompt与工具结果捕获、压缩归档和按agent隔离的恢复提示共用串行写队列。
mem_save只有Go ledger的typed miss可授权一次字节相同重放；显式其他项目用isolated satellite。
默认项目仍来自session cwd，foreign/legacy服务不接管，只有确定拒绝才允许拉起。

已并入审查修正：serve停掉后下一次调用恢复；契约与身份检查每步执行；
配置故障error按原因去重；确认finalize后继续写入会续接；空可选字符串省略，
但有效find的空replace表示删除；工具结果先脱敏再检查长度，并保留真实工具source。

重放冲突风险低（新目录）；主要同步点是Pi生成契约副本与宿主DSH rc API。
上游Pi契约变动后应同步副本，不能删校验绕过失败。
验证在清ENGRAM_*、临时HOME/物理TMPDIR/security shim的环境中运行：

```bash
cd plugin/dsh
timeout 120s npm run typecheck
timeout 900s npm test
```

限制：Node至少22.18；只用 `link:`，真实拷贝进node_modules会导致剥类型失败；
peer精确钉DSH 0.2.0-rc.2。没有助手最终回答自动捕获；未知写入不声称已保存。
真实宿主测试在未安装该运行时时明确skip；源码测试通过不代替真实profile冒烟。

---

### 0016 — DSH 共享协议清单和 CI

在两份Go协议清单加入源 `plugin/dsh/lib/protocol.ts`，
在现有Plugin Tests中Pi之后依次npm ci/typecheck/test，未新增job或改变其他job。
目的是防止DSH协议绕开selective-memory/delivery契约，也防止仅本机有覆盖。

冲突点是 `internal/setup/memory_protocol_test.go` 的inventory、
`plugin/delivery_guarantee_test.go` 的路径表与 `.github/workflows/ci.yml` 的steps；
均属上游活跃文件，风险中。保留上游新项，并补回DSH项，不重排整个清单。
0018会在同一个Go inventory追加嵌入副本，二者已按行分组。

```bash
# 先配置隔离HOME/TMPDIR、清ENGRAM_*和拒绝真实security的shim
timeout 600s go test -count=1 ./internal/setup/ ./plugin/ -run 'MemoryProtocol|DeliveryGuarantee'
```

CI语法用本机actionlint检查；缺少时只能声明YAML解析检查。
限制：CI通常没有真实DSH安装，host-real整组skip是已声明行为，不是假通过。

---

### 0017 — 给 DSH 扩展 save acknowledgement 窄例外

这是fork专有规则调整：仅把 `skills/plugin-thin/SKILL.md` 的标题和适用对象
从Pi改为Pi与DSH；账本权威、typed miss、一次重放、取消/截止和UUID日志限制条款原样。
原因是0015实现同样的native mem_save应答恢复，不能让实现与仓库边界规则互相矛盾。

规则文件被上游修改时风险中，应逐条确认窄例外仍只授权这两个native mem_save，
不能通过合并扩大到其他路由、工具或本地业务判定。投稿上游需要独立政策批准。

```bash
cd plugin/dsh
timeout 30s node --test test/save-recovery.test.mjs
```

同时运行Go共享协议和读取skills的资产测试；只有最终库的positive committed lookup
能确认丢失应答，日志不得携带operation UUID。它不是通用retry框架。

---

### 0018 — `engram setup dsh` 内嵌安装

新增DSH注册与CLI用法，内嵌0015运行时文件，修补ENGRAM_BIN默认行，
把适配器解到固定integration目录，再用绝对路径link安装到已存在的目标profile。
检查不兼容插件/MCP行，幂等刷新；两层分发、注册表、源/嵌入一致性与安装流程均有测试。
文档更新README、DOCS、AGENT-SETUP、PLUGINS，来源协议和嵌入协议都受清单检查。

冲突风险中：`internal/setup/agents.go`、`generate.go`、`registry_test.go`、
`memory_protocol_test.go`（这里只加embedded行）、`cmd/engram`及上述文档是上游常改文件。
重放后核对注册表数量、usage列表与已有agent不丢失；嵌入副本必须重新从源生成，不能各改一份。

```bash
# 先配置隔离HOME/TMPDIR、清ENGRAM_*和拒绝真实security的shim
timeout 600s go test -count=1 ./internal/setup/ ./plugin/
timeout 600s go test -count=1 ./cmd/engram/ -run 'Usage|Setup'
```

限制：仍依赖Node22.18+和link安装。Darwin/Linux使用原子目录exchange；
Windows等其他平台不支持已有目录的原子刷新时，安全拒绝并保留旧安装。
本机验证不声称已经覆盖所有平台。实际安装/重启真实profile需另行授权；
二进制升级后要重跑setup刷新嵌入文件，已有DSH会话需重新启动才使用新插件。

---

### 0019 — README 顶部的 fork 说明

在 `README.md` 的 `<a id="top"></a>` 之后、横幅之前插入一段 `> [!NOTE]`，说明：
改动在 `fork-rebuild` 分支、基于上游哪个提交、以补丁序列维护；三类改动（云同步安全、同步与检索修复、DSH 适配器）；
详细记录在本目录，旧版本在 `fork-rebuild-backup-*` 分支。

- **为什么放在最前面两行之后**：上游很少改 README 开头的锚点行，插在这里重放时最不容易冲突。
- **重放时**：如果上游改了开头，把这段原样挪到 `<a id="top"></a>` 之后即可。补丁数、上游基线等数字随每轮更新。
- **验证**：`cmd/engram` 里读取 README 的测试（命令示例、local-first 关键词）全包通过；这段只新增内容，不删改上游原文。

### 0020 — `engram projects rename` 及 autosync 守卫

`engram projects rename --from A --to B (--dry-run|--apply)`：把 A 的当前归属整体并入 B，B 已存在时就是合并。

- **会迁移的**：observations、sessions、user_prompts、prompt_tombstones、`entity != 'project'` 的 sync_delete_tombstones、
  project_aliases、未 ack 的 sync_mutations（含 payload 里的 project），以及 enrollment。
- **保持不动的**：已 ack 的 journal、project 实体的删除证据、`local_creation_*` 和 provenance。
- **apply 流程**：先 `BackupSQLite`，再在一个事务里迁移；已 enroll 的项目按0009生成新 upsert。
  `MigrateProject` 改为在事务内计数，并返回逐表计数；它的另一个调用方 consolidate 的语义不变。
- **守卫**：专用入口 `RenameProject` 在同一个写事务里检查，源范围内有 `disposition='pending'` 的未 ack 行，
  并且任一 `sync_state` 的 lease 活跃（`lease_until` 晚于 now 减去 5 分钟宽限）时，拒绝执行。
  - 原因：autosync 先拿 lease 再读 pending；如果它读到的行被 rename 迁到 B、再以 A 推送并按 seq ack，
    这些行就会变成「已 ack 且 project=B」。0009 的条件会认为它们已覆盖，B 版本永远不会推送。
  - CLI 在备份之前先用 preview 判断一次，事务内的判断才是最终依据。
  - quarantined 行永远不会被发送，不参与守卫，只在输出里告警。
- **预检输出**：pending 和 quarantined 计数、各 target 的 lease 状态，以及 keyed prompt 数量。
  keyed prompt 的本地创建来源仍是 A，rename 后它们的云同步会停在 `prompt_provenance_blocked`。
- **云端和对端的行为**（读代码确认）：
  - cloud server 只追加，接受同一 sync_id 在 B 下重推，A 的历史不变；B 必须先在 `ENGRAM_CLOUD_ALLOWED_PROJECTS` 里，
    因为客户端的 pull cursor 是全局的，被过滤掉的 seq 以后不会补拉。
  - 对端拉取不看 enrollment，observation 和 prompt 会被移到 B，`project_owned` 的 session 留在 A，
    所以其他机器要先 pull 到最新，再在本机 rename。
- **验证**：store/CLI 全包通过；守卫拒绝时整库逐表比较不变；ack 测试改用生产入口 `AckSyncMutationSeqs`。

### 0021 — any 模式短词按命中词数排序

any 模式走 LIKE 路径（有短词）时，原来只按 `updated_at` 排序。现在 WHERE 条件仍是 6 列，
排序依次为：title+content+topic_key 命中的不同词数降序、title 命中数降序、`updated_at`、id。
只靠 type、tool_name 或 project 命中的记录仍然返回，得分为 0。`searchLIKERelevanceOrder` 复用 `termPredicate`
的转义和大小写规则，参数全部绑定。测试为 `TestSearchAnyShortTermRanking`、`TestSearchAnyShortTermMetadataRanking`。

### 0022 — 非 git 目录用自己的文件夹名

删除子目录扫描：不再把唯一的子仓库提升为项目（`git_child`），多个子仓库时也不再报 `ambiguous`，
非 git 目录一律用本目录名（非 git 的 HOME 也一样）。`noiseSet`、扫描超时和只服务扫描的函数一并删除。

- 保留的部分：`SourceGitChild`、`SourceAmbiguous` 和 `ErrAmbiguousProject` 常量保留，用于历史 provenance 校验和 hook 白名单；
  MCP 的 ambiguity recovery 与 OpenCode 的兼容逻辑也保留，现在不可达，留着是为了减少重放冲突。
- 测试：只验证扫描、ambiguity 的测试删除；借用 ambiguous 布局测别的东西的测试改写成普通父目录。
  被删的都是 `internal/project`、`internal/mcp`、`internal/server` 中只服务于扫描或 ambiguity 恢复的用例。
- **重放时**：上游改 detect 或 mcp 的测试最容易撞上。先确认上游有没有新增依赖子目录扫描的用例，再按同样原则删或改。

### 0023 — 显式传入当前目录别名时归一

- **别名集合**：`internal/project/labels.go` 的 `DirectoryLabels` 只读、不建绑定、不查历史。集合包括：
  检测结果、绑定名、origin 仓库名、主 checkout 目录名、当前 worktree 目录名、config 名。
  - `LabelKey` 按 NFC 加小写比较，并把连续的 `-_.` 和空白折叠成一个 `-`。
  - 只认 origin；submodule 用它自己的 checkout。
  - 严格检测失败（HOME 规则、配置无效）时不提供别名。
- **MCP 写入**（save、summary、finalize）：显式值不是 canonical、不是会话所属项目、又匹配当前目录别名时，
  改用严格检测结果，并在 Warning 里说明；严格检测失败时保持原来的显式语义，原因写进 Warning。
  provenance 仍记 `explicit_override`，`raw_project` 是原值；finalize 也补上了 provenance 记录。
- **MCP 读取**：显式项目在本地存在时照旧，只有不存在时才回退到当前项目。
- **CLI**：`engram save --project` 同样归一，并往 stderr 打一行提示。
- **HTTP 与插件**：`GET /project/current?aliases=true` 返回 `aliases`，不带参数时响应不变。
  DSH 和 Pi 插件据此不为别名建 satellite；旧服务端没有这个字段时，插件行为不变。
  Go 和 TS 的 `LabelKey` 共用 `internal/project/testdata` 里的向量。
- **已知边界**：worktree 或主目录名恰好等于另一个真实项目名时，从这个目录发出的写入会被归一到当前项目。
- **runtime contract**：只增加了查询参数和响应字段，digest 不变。

### 0024 — README fork 说明补充项目命名

在0019插入的说明里，加入项目命名、别名归一、`projects rename` 和短词排序，并把「以 19 个补丁维护」改成不写数字，
以后不用每轮更新。下一轮按路线 B 重放时，把它并入0019。

### 0025 — 清理 fork 留下的死代码

`make deadcode-check`（上游的 `scripts/deadcode-ratchet.sh`，对照 `.deadcode-baseline.txt`）报了三个 fork 自己的不可达函数。
没有放进基线，而是逐个处理：

- `WithoutDashboard`（0007）：只有测试在用，`WithDashboardFromEnv` 复制了同样的逻辑。
  现在环境变量那条路径直接应用 `WithoutDashboard()`，行为不变，`TestWithoutDashboardDropsPreAuthRoutes`
  和 `ENGRAM_CLOUD_DASHBOARD=0` 的用例都覆盖。
- `hasShortFTSTerm`：上游的三个调用点在0010改成 `splitSearchTerms` 分流后全部消失，函数删除。
- `KeyFromKeychain`（0005）：从来没有调用方，删除。钥匙串镜像本身不变（0013），丢了 `cloud.key` 时手工恢复：
  `(umask 077 && security find-generic-password -s engram-cloud-key -a "$USER" -w > ~/.engram/cloud.key)`，
  文件和镜像存的是同一份标准 base64 文本。

顺带把0007加进 `cloudserver.go` 的结构体字段 gofmt 了。`session_identity_repair_test.go`、`sync_session_recreate_test.go`
的 gofmt 差异是上游原样，未动。验证：`make deadcode-check` 输出 `no newly unreachable functions`；lint 0 issues；
`internal/cloud/...`、`internal/store`、`cmd/engram`、`scripts` 全包通过，security shim 0 次。

### 0026 — fork-rebuild 跑 CI，绿了自动发布 Release

- `ci.yml` 的 push 触发加上 `fork-rebuild`。末尾新增 `fork-release` job：只在 push 到 `fork-rebuild` 时运行，
  `needs` 除 `perf-ratchet`（只在 main push 上跑，在这里会被跳过）以外的全部 job，然后调用可复用的 `fork-release.yml`。
- `fork-release.yml` 做这几件事：
  1. 拉取上游 main，用来算基线；
  2. 用 `scripts/fork-release.sh` 生成 tag：`fork-YYYY.MM.DD.N`，日期按北京时间，同一天内从 1 递增；
  3. 交叉编译 darwin/arm64、darwin/amd64、linux/amd64、linux/arm64、windows/amd64，用 `CGO_ENABLED=0`，
     版本号 `-X main.version=<tag>-<sha7>`；
  4. 用 `npm pack` 打出 Pi 插件包，再生成 `checksums.txt`；
  5. 用 `gh release create` 发布。
- 并发和重跑：`concurrency: fork-release` 让发布串行。HEAD 已经带 fork tag 的提交会跳过，所以重跑不会重复发布。
- **发布说明**：
  - 「本次改动」：相对上一版 tag 的提交列表。按路线 B 重放到新上游后，旧 tag 不再可达，改为比较补丁标题，
    列出新增和去掉的补丁。
  - 「补丁序列」：完整列表，编号和中文标题取自本文的补丁清单表。所以**每次重新生成补丁时都要同步更新这张表**，
    否则新补丁只会显示英文提交信息。
- **为什么用 `fork-` 前缀**：上游的 `release.yml`（goreleaser 加 Homebrew tap）、`cloud-image.yml`（推送 GHCR 镜像）
  都由 `v*` tag 触发，`publish-pi.yml` 由 `pi-v*` 触发。fork 的 tag 不能匹配这些模式。
  另外，fork 仓库的设置里已经停用了这三个 workflow 和 `stale.yml`。这是仓库设置，不在 git 里，重建 fork 时要重新确认。
- **测试**：`scripts/fork_release_test.go` 用临时 git 仓库覆盖以下情况：
  - 首次发布、同日编号递增、已发布提交跳过；
  - 增量改动列表、重放到新上游后的补丁增减；
  - 缺少上游 ref 时报错；
  - 用替身 go/npm 检查 5 个平台的产物名、版本号注入和校验文件。
  
  macOS 的 bash 3.2 和 Homebrew bash 5 下都通过。
  两个变异（去掉找不到 tag 时的回退、不排除 `docs/fork-patches` 提交）都会让测试失败。actionlint v1.7.12 校验通过。

### 0027 — 无检索词的查询回到上游 FTS 路径

fork 第一次在 GitHub 上跑 CI，E2E Tests 就失败了：`TestObservationAndSessionErrorBranchesE2E` 期望 `/search?q="""` 返回 200，
实际是 500。这个用例需要 `-tags e2e`，本地以前的全量测试没带这个标签，所以没发现。
用 `git bisect` 定位到0010：它在「没有长词」时一律走 LIKE。只有引号的查询切不出任何词，LIKE 构造器就拼出空的 `AND ()`，SQL 报语法错。

现在只有确实带短词的查询才走 LIKE。一个词都没有时，回到上游原来的 FTS 路径，用原始查询文本：
默认模式的空短语匹配不到任何结果；any 模式保持上游 `TestSearchMatchMode_EmptyQueryAnyReturnsError` 规定的报错。
这一处理覆盖 `SearchContext`、`SearchPreviewsContext`、`SearchPrompts` 三个入口。

新测试 `TestSearchTermlessQueriesKeepUpstreamFTSPath` 先在修复前确认失败（`near ")": syntax error`），
原样放到纯净的 `72e40df` 上也通过，说明行为和上游一致。修复后，store、mcp 和带 e2e 标签的 server 全包都通过。

### 0028 — 刷新 ci.yml 的基线哈希

`.github/scripts/issue-refresh-router-workflow.test.mjs` 对 `ci.yml` 做全文件 sha256 比较。
0016 往 Plugin Tests 加 DSH 测试时就已经让它失败了，因为 fork 以前从没跑过 CI，所以一直没暴露。0026 又改了触发分支和发布 job。
0028 把哈希换成当前文件的值，并加注释说明 fork 的这两处改动。另外三个被固定哈希的 workflow 仍是上游原样。
**以后任何补丁改 `ci.yml`，都要重新计算这个哈希**：在 LF 换行下对文件算 sha256。

### 0029 — owned serve 启动失败测试保持 stdin 打开

fork 第一次跑 CI 时，Go Race Tests 里的 `TestServeOwnedStartupFailure` 失败了，报 `expected startup failure`，耗时约 1 秒。
上游 main 在 `62374d4` 上也出现过同样的失败，所以这是上游自己的不稳定测试。

根因：这个测试没给子进程设置 stdin，子进程的 stdin 是 `/dev/null`，一启动就读到 EOF。
`serve --session-owned` 把 stdin EOF 当作父进程已经退出，于是取消启动；`cmdServe` 遇到 `context.Canceled` 直接返回 nil，进程以 0 退出。
这个 EOF 和测试真正要验证的错误（数据目录是普通文件）在竞速，race 模式下程序变慢，EOF 更容易抢先。

修法只动测试：给子进程接一个管道当 stdin，运行期间一直不关。
验证：在 `store.NewWithContext` 开头临时注入 500ms 延迟后，旧测试每次都失败，失败信息和 CI 一致；新测试通过。
正常代码上，`TestServeOwned*` 普通模式跑 3 轮、`-race` 跑 3 轮，全部通过。可以提给上游。

### 0030 — 默认搜索无全词命中时回退任一词并标注

**问题**：新开的 Claude/Codex 窗口在 `mem_search` 里堆很多关键词。默认的 all 模式要求所有词同时命中，结果返回 0 条。
例如在 grok 项目搜「长测 soak test 稳定性 grok2api 并发 请求」：没有任何一条同时包含这 7 个词，最多的一条也只命中 5 个。

**上游的态度**：
- #352 / PR #475：保留 AND 作为默认，any 只作为可选参数；
- #752：提议用环境变量切换默认值，未采纳；
- #940：只在 Pi 的提示词里加了说明；
- #233：维护者于 2026-10-21 决定不做自动兜底。

Claude/Codex 的记忆协议完全没提 match_mode。用户选择由服务端自动回退，这是 fork 有意偏离上游的地方。

**行为**：
- **触发条件**：同时满足三条才回退——`match_mode` 未传或为空、all 查到 0 条、至少有 2 个不同的可检索词。
  回退改用「任一词命中」重查，强制走 LIKE，按命中的不同词数降序排序，其次是标题命中数，再按更新时间。
  这里复用0021的匹配语义。全是长词时也按命中词数排，不走 bm25。
- **结果标注**：
  - 文本输出第一行写 `No memory matched all N terms; showing memories that match at least one term, ranked by matched terms.`，每条结果标 `[k/N]`。
  - 结构化输出：每条结果加 `matched_terms`；compact 格式再加 `match_fallback`。
  - HTTP 加响应头 `X-Engram-Search-Fallback: any`。旧的数组结构不变。
- **不回退的情况**：显式传 `all` 或 `any`、只有一个词、没有可检索词、all 有结果、回退后仍然是 0 条。
  store 内部的冲突候选检测等调用方完全不受影响。
- **空字符串**：`match_mode` 传空字符串按「未传」处理，因为模型经常给可选参数填 `""`（DSH 冒烟时的 F6 就是这种情况）。
- **插件**：Pi 和 DSH 把 `/search` 的 JSON 原样交给模型，所以插件代码不用改，只补了「新字段对模型可见」的测试。
- **说明文档**：`mem_search` 的工具说明和 agent contract 已同步更新，新窗口的 agent 能从说明里知道回退和标注规则。

**验证**：
- 先写测试并确认失败；再做 3 个变异：去掉回退、不判断显式模式、改回按时间排序，测试都失败了。
- 全量 Go 测试只剩已知的两个 macOS 基线失败；e2e、lint、deadcode、两项契约检查、DSH 149 项、policy 561 项都通过。
- 在真实库的副本上用 CLI 查上面那个例子：第一条是 `#21835 [5/7]`，后面依次是命中 4 个词的记录。

### 0031 — 本机云同步管理面

**问题**：Paseo 插件（0032）要在应用里显示同步状态、加入或停止某个项目的同步、加入前扫描疑似密码，
现有 HTTP 面都没有；`/sync/status` 也没有积压数、最近成功时间、被云端拒绝的项目、暂停状态。

**新增（全部只在本机回环地址上提供，不进运行时契约）**：
- `GET /health` 的能力里增加 `sync-admin-v1`、`sync-admin-v2`（v2 才有停止同步）。
- `GET`、`POST`、`DELETE /sync/enrollment`：查询、加入、停止。POST 和 DELETE 经过 `requireAuth`，再要求回环 `Host`、
  不带 `Origin`、POST 必须是 JSON，并且绑定到本机实例（`instance_id` 对不上返回 409）。
- `GET /prompts/secret-scan`：分页扫描项目的 prompt，返回打码后的命中和一个扫描令牌。`POST /sync/enrollment`
  在加入事务里重算令牌，对不上返回 409 `scan_stale`，调用方必须重新扫描；`force` 表示用户明确选择「仍然加入」。
- `GET /prompts/recent`、`/prompts/search` 增加 `masked=1`。展示用打码把命中的整段值替换掉（含很短的值），
  规则包括：关键词加连接词、中文「密码/口令」后面紧跟的 ASCII 值、被问到凭据后单独回复的一行。
  **只影响显示，存储和落库前的 `redactSecrets` 不变。**
- `DELETE /prompts/{id}`、`DELETE /observations/{id}` 增加可选的 `instance_id`，prompt 另有 `expected_project`，都在删除事务里校验。
- `GET /sync/status` 增加 `target`、`pending_count`、`last_success_at`、`status_at`、`paused`、`cloud_configured`、
  `autosync_enabled`、`enrolled_count`、`blocked_projects`。被云端以 `project_not_allowed` 拒绝的项目会列在
  `blocked_projects`，直到下一轮成功或停止同步。没有状态提供者时保留原来的 `message` 字段；
  读取云端配置出错时在响应体里标明，不让整个接口失败。

**停止同步的语义**（用真实 Store 和 autosync 管理器实测）：只删除本地的加入记录。已排队、尚未上传的变更保留但不再上传；
别的机器对该项目的变更仍会拉取并应用；停止期间新写入的记忆在重新加入时会补推；
**对已上传并确认的记录所做的修改不会补推**。

**验证**：服务端和存储层的单元测试，加上对真实 `engram serve`（回环端口、临时数据目录）的往返测试，覆盖鉴权的每条拒绝路径、
扫描令牌过期、分页、实例和项目绑定的删除、虚构密钥不出现在任何响应里。契约测试（Pi 43、DSH 7）不变。

### 0032 — Paseo 适配器

**内容**：`plugin/paseo/`，一个 TypeScript 插件，用 `paseo plugin install <目录> --home <daemon home>` 安装，不发布。
- **每个工作区右上角一个同步按钮**：未加入的项目显示「加入同步」，先扫描 prompt 里疑似密码的内容，可逐条删除，
  再加入（或在明确选择后仍然加入）；已加入的显示「已同步」菜单：停止同步、打开记忆、查看状态。
  写请求超时按「结果待确认」处理，回查实际状态，不自动重发。手机上 Paseo 自动把按钮收进工作区的「···」菜单。
- **侧边栏底部的同步状态行和状态页**：红（鉴权失败、云端拒绝某项目、degraded、连续失败）、
  黄（有被放弃的远端变更、暂停、退避、状态过期、积压过久）、灰（不支持或没有项目加入同步）、绿。
  绿色只说明传输正常，不能证明内容没有被旧客户端覆盖。
- **工作区里的记忆面板**：搜索、最近记忆、最近 prompt（只请求打码版本），删除绑定到实例和项目。

**约束**：只连回环的 engram HTTP、拒绝重定向、5 秒超时、写请求不重试、用能力探测而不是靠 404 判断版本、
不把 `ENGRAM_HTTP_TOKEN` 交给应用；运行时依赖只有 Paseo 提供的 SDK、zod、react、react-native，不 import 插件目录之外的代码。

**踩过的坑（都已修）**：
- `workspaces.list` 带 `includeBackground` 时，主机没有声明 `features.backgroundWorkspaces` 就会在客户端本地抛错，
  按钮一个都出不来，而 daemon 日志里什么都没有；要看应用日志（macOS 在 `~/Library/Logs/Paseo/main.log`）。
- `workspaces.list` 的 `page.limit` 协议上限是 200。
- 服务端拿到的设置句柄是只读的，写设置只能在客户端用 `useSettings().save`，所以没有「忽略此项目」。
- Paseo 0.14 把生命周期钩子搬到了 `server.addHook`，本插件不使用钩子；清单里的版本范围是 `>=0.13.0`，不设上限
  （Paseo 的建议是确认某个版本不兼容之后才加上限；曾因 `<0.14.0` 在 0.14.0 上直接加载失败）。

**验证**：类型检查、37 项测试（含对真实 `engram serve` 的往返）、对真实协议 schema 校验的假 SDK、DOM 审计。
需要 Paseo 0.13 及以上（已在 0.14.0 上验证）和报告 `sync-admin-v2` 的 engram。

### 0033 — CI 跑 Paseo 适配器的检查

在 `plugin-tests` 任务里 DSH 的步骤之后增加三步：`npm ci --ignore-scripts`、`npm run typecheck`、`npm test`。
任务里已有 Node 和 Go，插件的真实服务测试自己构建 engram。
`ci.yml` 变了，所以同一个提交刷新 `issue-refresh-router-workflow.test.mjs` 里的基线哈希，注释里补上0033。

### 0034 — 云端自动授权 managed 身份

**问题**：见本轮开头。managed 身份每个新项目都要人工授权。

**行为**（`ENGRAM_CLOUD_AUTO_GRANT`，默认关；`ENGRAM_CLOUD_AUTO_GRANT_MAX`，默认 200，计入手工授权，
写成非法值时即使开关关闭也会让服务启动失败）：
- 只有服务端明确回答「没有这条授权」时才自动授权；读授权列表出错、项目名为空、`*`、保留的 inbox 名、身份已停用、
  名额用完，一律拒绝。
- 一个 READ COMMITTED 事务先锁住身份行，锁内重读授权、检查名额，再为每个缺的项目写一条 `grant.auto_create` 审计和授权，
  任何一步失败都整体回滚，所以不会有没有审计的授权；并发的首次请求只产生一条授权和一条审计，
  并发争最后一个名额时只有一个成功。
- 所有按项目的路径都生效（推送、按项目拉取、session authority、prompt 配对 claim）；prompt 配对 claim 的两个项目一起授权，全有或全无。
  没有项目名的聚合拉取不变。
- 拒绝时的 403 响应体不变（客户端靠这段文字识别「云端未放行」）。开关关闭时拒绝路径不新增任何日志；
  开启时，同一个原因、身份和项目每分钟最多记一条。
- 旧 token 路径不变（白名单写 `*` 本来就放行所有项目）。

**说明文档**：`DOCS.md` 写明授权是身份级的持久权限，撤销授权只在开关关闭时才会持续有效，
以及被盗设备 token 的风险。

**验证**：见本轮开头；另有顾问的独立只读审查，没有发现越权或绕过路径，提出的日志兼容和文档遗漏已在本补丁里修正。
本补丁和0031里新增的未检查的 `Close` 返回值、以及测试里该用 `switch` 的判断，由0035修正。

### 0035 — 修首次 CI 暴露的 lint 问题

首次推送0031–0034后，CI 里只有 Lint 一项失败，其余任务（含新增的 Paseo 插件步骤、Postgres 集成测试、竞态测试）全部通过，
发布任务因前置未全绿而被跳过。golangci-lint 报 7 条，全在新增的行里。同一条信息默认最多显示 3 条，所以实际要改的更多，一共改了 9 处 `Close` 和 1 处 `switch`：
- `defer rows.Close()`：`cloudstore/auto_grant.go` 一处、`store/sync_admin.go` 两处；
- `response.Body.Close()`：`server/sync_policy_test.go` 两处、`sync_unenrollment_test.go` 四处；
- `cloudserver/auto_grant_test.go` 里按 `tc.name` 的链式 `if`（QF1003）。

改成仓库惯用的 `defer func() { _ = x.Close() }()` 和 `switch`，不改行为。教训见本轮「验证」里关于本地复现 lint 的说明。

### 0036 — autosync 测试假存储在锁内读取长度

**问题**：第二次推送的 CI 里，Go Race Tests 在 `TestGoroutineIsolationConcurrentWrites` 报 `DATA RACE`：
`autosyncFakeStore.ListPendingSyncMutationsAfterSeq` 没加锁就读了 `len(s.mutations)`，而 `addMutation` 是在锁内追加的。

**不是我们引入的**：这段代码与上游 `72e40df` 逐字节相同。在**未改动的基线 `7f357c9`**上用
`go test -race -count=3000 -cpu 1,2,4 -run TestGoroutineIsolationConcurrentWrites ./cmd/engram/` 能复现一次；
改成在锁内取长度之后，同样的压力 9000 次全部通过。CI 只是偶尔撞上，因为竞态检测要求这次无锁读与写入方之间恰好没有 happens-before 关系。

**同一次 CI 里还见到的另一个上游偶发失败**：`tools/release-candidate` 的 `TestSourceEvidence/link_cannot_execute_source`
报 `.git/objects/maintenance.lock: no such file or directory`（临时 git 仓库被 git 后台维护和测试清理抢了）。
我们没改过这个包，重跑一次就通过了，暂时没有补丁；再出现时按0029的做法处理。

---

## 重新生成

```bash
./docs/fork-patches/regenerate.sh              # 对 upstream/main
./docs/fork-patches/regenerate.sh v2.0.0-rc.11 # 或对某个 tag
```

脚本会跳过只动 `docs/fork-patches/` 的提交，否则这个目录会自己记录自己、
编号每次都漂。
