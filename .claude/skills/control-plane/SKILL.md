---
name: control-plane
description: 用于 kube-res-foresight Operator、副本执行和 Platform Prometheus Metrics 的设计实现及审查，检查副本唯一控制者和故障恢复。
---

# 控制面与副本执行

先读 [代码地图](../requirements/references/repository-map.md)、[架构职责](references/architecture.md) 和 [共享契约](../requirements/references/contracts.md)。Operator 已实现，没有 CRD（已于 2026-10-31 移除）。

## 实施流程

1. 按目标集群版本和能力发现选择 Kubernetes SDK/controller-runtime。operator 不在集群里创建任何自定义资源，不发布 API group。
2. 交付 RBAC、manifests 和兼容测试；不能把研究字段当 Kubernetes 原生字段。
3. Auto 前确认副本控制权（由 kube-res-foresight-operator 取代 HPA/KEDA）；存在 HPA/KEDA 或其他写入控制器时拒绝双写并告警。切换执行后端先释放原所有者。
4. 每一轮读平台的模块和决策，检查硬边界、冷却、限幅、最低 Ready 容量，再通过 scale 子资源修改目标副本。分别记录 API 结果与 current/desired/ready，写成功不等于 Pod Ready。PDB 不替代显式缩容保护。
5. 重复事件和重启保持幂等并恢复冷却/决策；过期或模型故障停止危险缩容并显示 fallback。固定周期和 bypass 遵循 [admission-safety](../admission-safety/SKILL.md)。
6. 推荐模式只从最近一次固定公式计算取数（口径 `rec_caliber`：空=MAX，P90/P95/P99），不确定的推荐标 `advisory`，Operator 和准入必须拒绝；没有计算时保持现状，不用降级默认值顶替。
6. 决策方式（`pkg/model/forecast.go` 的 `ValidateDecisionMode`）：预测模式、推荐模式和三种策略（时间周期、指标触发、固定副本数）一次只启用一种，策略高于预测和推荐；策略下没有预测，基数是现在运行的副本数。Operator 默认只写 scale 子资源；以 `--adjust-pod-spec` 启动才会按 auto 模块决策里的 `pod_spec` 写 Pod 模板（一个容器的 Requests 与模块管理的 Limits：`pod_spec.container` 指定的，否则唯一的那个，两者都对不上就不改资源；节点池的 Node Selector；滚动更新），只用平台当次的新鲜回答，默认角色没有这个写权限（Helm `adjustPodSpec.enabled`、`deploy/operator/rbac/role-pod-spec.yaml` 才有），`rbac_test.go` 守着。准入的回答也带节点池的 `node_selector`。
6. 提前量包含抓取、推理、控制循环、Pod P95 Ready 与必要 Node 启动时间；不能预测任意瞬时 burst，使用最低 Ready 容量保障。

## 复用与验证

管理 API 接既有 Gin/DAO/Vue，运行入口沿用 pkg/cmd 生命周期。研究中的服务名不要求拆成八个微服务，新业务包路径实施时确定。

复用 pkg/metrics Registry 和 HTTP 生命周期，已有 /metrics、/healthz、/readyz。Factory 自带 kube_res_foresight_ 前缀；研究 predictive_* 命名须先确定映射，避免重复前缀/注册。指标包含预测、年龄、fallback/override、误差、实际/目标副本及动作结果，明确 HELP/TYPE/单位和基数预算；run/request/Pod UID/时间戳放库内。Exporter 只供观测，控制/准入不等待 Prometheus 抓取回读。

验证 HPA 冲突、重启恢复、过期推荐、重复 reconcile、限幅、API 失败、Ready 延迟及指标审计对账。Observe→Recommend→Admission→Auto 逐阶段推进，使用隔离集群及实际验证证据。

## 集群快照上报（P10 A1 规划，未实现；需要用户确认 E2）与节点、成本的边界

P10 要求 Controller 上报 Kubernetes 的资源配置与元数据：operator 新增**只读** RBAC（nodes、pods、daemonsets、namespaces 的 get/list/watch），按周期和变化把快照上报到平台 API（带唯一 ID，离线进发件箱，沿用 R21），operator 仍不连数据库、不写任何集群资源。这一步要先得到用户确认才能改 RBAC。下面是成本相关的边界（暂缓的 P9，C4 当时只读 kube-state-metrics，没有 operator 上报）：

成本闭环（[cost-closure-p9.md](../requirements/references/cost-closure-p9.md)）不改变控制权：副本只由 operator 写，**不把 HPA 当成本方案的执行后端**，外部 HPA/KEDA 只报冲突并在成本模拟里标“不可优化”；Karpenter 与 Cluster Autoscaler 只管节点，平台和 operator **不创建集群资源、不 cordon、不 drain、不删节点**，只模拟和记录。节点与 Pod 快照若需要 Kubernetes API 才有的信息（亲和性、拓扑分布、PDB），由 operator **只读**上报到平台 API（新增的是 nodes、pods、poddisruptionbudgets 的 list/watch，不写任何东西），operator 仍不连数据库。这一项要用户确认（P9 的 D2）后才能动 RBAC。

## kube-res-foresight-operator：模块就是配置，没有 CRD

**2026-10-31 删除了 CRD**：`PredictiveScaler` 只是把模块里已有的内容（工作负载、上下界、fallback、节奏）再写一遍，两处会不同步，现在 operator 只读平台的模块，不在集群里创建任何资源，只写目标的副本。删掉的有：`pkg/operator/api/v1alpha1`、`deploy/operator/crd` 与示例、Helm 的 `crds/`、控制器与状态条件、Static 和 Prometheus 决策来源、Observe 模式、命令行 `--predictivescaler-crd`，RBAC 里对 `predictivescalers`、`secrets`、`events` 的权限，以及 `kube_res_foresight_operator_prometheus_*` 指标。集群里残留的 CRD 与对象由部署者自己删除（`kubectl delete crd predictivescalers.autoscaling.kube-res-foresight.io`），没有任何东西再读它们。

- 入口：`--platform-url`（必填）、`--platform-credential-file`、`--platform-ca-file`、`--platform-sync-interval`（与缓存、恢复相关的几个只是启动值，见下面“时间限制是系统参数”）。每个周期读 `GET /api/v1/operator/modules`（enabled、auto、非 bypass、有副本、Deployment/StatefulSet，且 `forecast.allow_auto_mode` 打开），为每个模块在内存里构造一个 `controller.Scaler`（`PlatformModule.Scaler`），交给 `Applier.Evaluate`：读目标、问平台要决策、套 `MakePlan`、经 scale 子资源写副本。模块上的 min/max（动态最大值取当前生效的）、fallback、`scale_up/down_max_step`、`scale_up/down_cooldown_seconds`、模式、bypass、启用状态下个周期生效。平台读不到时副本不动（见缓存）；`max_replicas<1` 或 min>max 的模块被跳过（否则会被夹到 0）；同一目标有 HPA 或 KEDA ScaledObject 时以它们为准并回报冲突。冷却时钟在 operator 内存里（重启后重新计时）。
- 规则全部在纯函数 `controller.MakePlan`：冲突则不动作；新鲜决策为目标，缺失/过期决策用 fallback 否则冻结且永不缩容；目标裁剪到 [min,max]，当前值越界时无视冷却和 Ready 强制纠正；未全部 Ready 时暂缓缩容；按方向冷却与 maxStep 限幅。改规则必须同步 plan_test.go。
- 决策来源只有平台：`GET /api/v1/operator/decisions`（开发者凭据，`POST /api/v1/operator/reports` 回传，响应含 `created_at` 供上报决策年龄）。Adapter（external metrics）来源**有意不做**：本 operator 取代 HPA/KEDA，不依赖它们。平台侧还检查 `forecast.allow_auto_mode`，关闭即回 `available=false`。向平台上报只在有动作/暂缓/冲突/错误且与上次不同时发生。
- 业务指标（pkg/operator/controller/metrics.go，kube_res_foresight_operator_ 前缀，注册在 controller-runtime metrics.Registry，随其 /metrics 端点导出）：reconciles_total{result}、reconcile_duration_seconds、scale_actions_total{direction,result}、conflicts_total{source}、desired/current/ready_replicas{module}、decision_valid / decision_expires_in_seconds / decision_age_seconds{module}、platform_requests_total{result}。标签只用 module/direction/result/source，module 为平台模块名（无则 scaler 名）；Metrics 为 nil 时全部空操作。metrics_test.go 用 fake client 校对一次对账后的数值与标签基数。清单 deploy/operator/monitoring（Service+ServiceMonitor）。
- 入口 `kube-res-foresight operator`（pkg/cmd/operator，默认开启 leader election）；清单 deploy/operator 与 Helm chart。验证只用 controller-runtime fake client 和假平台：未做 envtest 与真实集群，扩缩容、RBAC、leader election 切换、Helm 渲染都未验证。

**operator 只管副本（R10）**：operator 决策接口只回副本数与边界，不回 CPU/内存；Pod 资源由准入设置并保持不变，二者读同一个推荐快照里互不重叠的字段，不会冲突。操作记录里「执行失败」「冲突未执行」属于回退记录，「没有可用决策」属于降级记录（见规格第 16.7 节）。
- **前瞻决策与紧急扩容（R19）**：动态副本由 `pkg/forecastsvc/ahead.go` 在 `recommend` 里把各算法的副本需求并起来：提前量（实测就绪时间 P90＋节点＋决策等待＋偏晚余量）窗口上的可信度加权分位共识决定扩容，整个预测范围的更严分位共识加当前实测负载决定缩容；实测负载需要的副本数超过预测和现有就直接要求并标 `urgent`，`OperatorDecision.urgent` → `controller.Decision.Urgent`，只写进动作原因：2026-12-01 起紧急扩容同样受冷却和单次步长限制（见下面“扩缩容保护”）。改任何一环要同步 `ahead_test.go`、`plan_test.go`。未在真实集群验证。
- **决策先于动作（R18）**：operator 读决策时，平台先保证它不比 `forecast.decision_max_age_seconds`（默认 60 秒，0 = 关）老：过期就由平台重新采集、预测、决策再回答（`FreshRecommendation`，每个模块一次一个，失败读存着的那版，有自己运行间隔的模块不刷新）。operator 不自己判断决策新不新鲜，也不在平台之前动作。
- **时间限制是系统参数，不写死（2026-10-30）**：超时、间隔、缓存时长都是 `sys_config` 里的行，程序里只有默认值和允许范围（`pkg/timing`，表驱动：种子、读取、校验共用一份定义，不在范围内的值取最近的端点，缺失或不是整数取默认）。平台自己用的由 `forecastsvc.Service.Timing` 读（经 10 秒的参数缓存，改了不用重启）：`forecast.decision_refresh_wait_seconds`、`decision_forecast_max_age_seconds`、`refresh_budget_seconds`、`pipeline_timeout_seconds`、`preview_budget_seconds`、`fine_tune_budget_seconds`、`train_budget_seconds`。operator 用的由平台经 `GET /api/v1/operator/settings`（开发者凭据的权限 `forecast:operator:use` 里已加这一条）下发：`operator.request_timeout_seconds`、`sync_interval_seconds`、`decision_cache_ttl_seconds`、`module_cache_ttl_seconds`、`recover_answers`、`settings_refresh_seconds`、`degrade_hold_seconds`、`degrade_cooldown_seconds`、`recover_stable_seconds`。operator 里 `SettingsStore` 保存当前值，`SettingsRefresher` 启动时马上取一次、之后按 `settings_refresh_seconds` 刷新；取不到就保留最后一次的值，平台没发的字段（旧平台）保持原值而不是 0；命令行 `--platform-sync-interval`、`--decision-cache-ttl`、`--module-cache-ttl`、`--decision-recover-answers` 只是平台第一次回答之前的启动值。每个请求用 `context.WithTimeout(请求超时)`，HTTP 客户端只带 120 秒的上限。请求等重算的时间始终比 operator 的请求超时至少短 1 秒（`Service.RefreshWait`），否则 operator 先挂断。**不在这套里的**：调度器的认领/心跳、LDAP 与通知的超时（CRD 与 Prometheus 决策源已删除，它们的超时不存在了）。
- **扩缩容保护**：`MakePlan` 的限制对任何来源的任何动作都生效（决策、缓存、兜底、紧急、恢复中、调回上下限）：缩容要全部 Ready → 冷却（取本地与平台 `last_scaled_at` 较晚者）→ 单次步长。只有四项模块字段：`scale_up_max_step / scale_down_max_step / scale_up_cooldown_seconds / scale_down_cooldown_seconds`（0 = 不限制）。时间窗口限额与最小调整量已按需求删除（旧库里的列保留、不读），不要再加回类似的重复参数。平台要求副本数保持现状时在决策里带 `hold`（自动关闭、模块禁用、模式不对、只展示、保持原值、超出边界等），operator 照做：不套兜底、不记降级。已执行的动作每次都上报。`--state-file`（`statefile.go`）把模块列表、决策缓存和上次动作时间落盘，重启读回并按原时间判过期。旧版本 operator 收不到已删除的字段时仍会用它自己的默认窗口限额，也不认识 `hold`，须与平台一起升级。
- **推荐模式的记录**：`recommendation_result`（每周期 P90 / P95 / P99 / MAX 各一行，`adopted` 标采用口径）、`recommendation_run` 和 `recommendation_evaluation`（结果与之后实际用量的核对，`forecastsvc/rulecycle.go` 按 `recommendation.evaluation_hours` 计算并补算缺的时段；CPU、内存、JVM 堆、GPU 的 P90 / P95 / P99 / 峰值各一列）只由推荐模式模块写，与预测的表互不读取；决策仍取 `rule_decision`（采用口径、30 分钟内且口径与统计窗口一致才用，结果没变时用 `Recheck` 更新百分位与确认时间），推荐快照记 `rule_caliber / rule_cycle_at`，Operator 回答带 `calculation`。页面：效果报告、实际评估、任务运行情况（`rulereports.go`；排行榜已删除，只有预测模式有算法排行榜）。**公式给出的推荐副本数和推荐 Requests 是两种办法**（各自按另一项保持现状算出），任何地方都不能把两者相乘或同时应用：自动模式下副本数要变时 Requests 保持（`oneWayAtATime`），评估核对 CPU 用“推荐 CPU × 实际运行副本数”，需求窗口总量和历史曲线用现在运行的副本数。口径 `MAX` 指三个百分位各自需要量取最大，实际用量的最大值叫“峰值”。
- **运行状态与依据**：`model.ModuleStateOf` 按固定顺序给一个状态（禁用、仅观察、失败、等待、过期、降级、数据不足·仅展示、未启用决策、正常），自动模式的模块 Operator 超过 5 分钟没访问平台时为“Operator 离线”（`model.WithOperator`、`forecastsvc/operatorcontact.go`）。推荐模式只有两种降级：超过 `RuleMaxAge`（30 分钟）没有得出计算结果、或指标取不到任何用量（`RuleStatusOf(...).Fault()`，代码 `rule_unavailable / rule_no_data`）；等待首次或改动后的计算、数据不够都不是降级，取不到指标的周期记失败并保留上一份结果。只有预测决定的项目才算“缺预测”（`m.Predicts()`）。`GET /modules/:id/state`（`forecastsvc/modulereport.go`）给降级原因、触发条件、当前值和按决策方式的依据字段；新增决策方式或降级代码时这里、`handle_fallback.go` 的 `fallbackReasons`、`web/src/utils/module-report.ts` 和助手的 `assistant/moduletools.go` 一起改。降级回退记录一次降级按开始时的原因记，原因中途变化时带 `now_trigger`。非预测模块的说明句不得提“预测”。
- **扩缩容记录的来源**：`scaling_execution.source` 为 `operator` 或 `hpa`。HPA 记录由 `clustersvc/hpa.go` 从 operator 上报的 HPA 期望副本数变化生成（依赖集群变更采集），带 HPA 名称、上下限、当时副本数和指标；凡是表示“operator 做过什么”的读取（冷却、效果、仪表盘、指标导出、最近一次动作、服务状态）都要排除 `hpa`。列表按动作时间排序。
- **决策版本号**：`model.VersionLabelAfter` 生成 `V年月日-序号`（平台时区），`version` 数字仍是内部主键式递增号，界面、记录和说明一律显示标签。
- **资源类型与节点池**：只有一套计算（`forecastsvc/resourceclass.go` 的 `classAt`：模块指定值，否则按所选口径 P90 / P95 / P99 / MAX 比较单 Pod 每核内存得 CPU 密集、内存密集或均衡，GPU 用量达阈值或模块有 GPU 下限 / 默认值时为 GPU 密集；没有计算结果就是未评估），任何页面、记录和节点池推荐都读它，不要在别处另算，不要按 CPU、内存的绝对值或现在的 Requests 判断。`pkg/nodepool.Pick` 只在同类启用池子里按本集群带节点标签的节点数选（`cluster_node_label` 来自 operator 上报，集群没上报时不过滤）；节点池推荐与决策方式无关。
- **按需重算只重算决策（2026-10-31）**：operator 来取决策而库里的推荐比 `forecast.decision_max_age_seconds` 旧时，`FreshRecommendation` 起一次重算（同一模块同时只一次，在自己的上下文里跑，请求最多等 `RefreshWait`）。重算现在是：先 `RunCollect` 采集最新样本（实测负载、在用副本），再 `RunModule` 在**已存的预测**上重新求副本数；只有最新一条训练记录比 `forecast.decision_forecast_max_age_seconds`（默认 600 秒）还旧——例如定时任务没在跑——才像以前那样用 `RunData` 把所有算法重跑一遍。所以两次定时重算之间不会再重复跑算法，而最新样本照样推动决策（负载突增时紧急扩容立刻跟上，单测覆盖）。它不写训练记录，所以不影响 `Due`（带自己运行间隔的模块仍按间隔做预测）。参数应大于 `forecast.run` 的周期，否则两次定时之间会再跑一次算法。
- **平台失联与恢复（R21，2026-10-31 重做）**：每个模块在 operator 内存里有一个状态：`normal`→（连不上）`cached`（记住的决策不到 `operator.decision_cache_ttl_seconds`，默认 10 分钟：只上调不下调）→ `holding`（无可用记忆：**当前副本原样保持、不套兜底**，`operator.degrade_hold_seconds` 默认 5 分钟，从缓存用完算起，没有缓存从第一次失败算起）→ `degraded`（保持期满：才套兜底，只上调不低于当前，单步，两次之间至少 `operator.degrade_cooldown_seconds`）；平台回答后进 `recovering`（上调立即跟随，下调等**连续 `operator.recover_answers` 次回答并且距第一次回答过了 `operator.recover_stable_seconds`**，默认 2 次和 5 分钟）再回 `normal`。平台回答“无决策”是回答，不被顶替。缓存判有效用严格小于 TTL（等于 TTL 时 `MakePlan` 已判过期，否则会不经保持期直接套兜底）。实现 `controller/cache.go`（`CachingDecider` 状态机、`DegradedError`）、`plan.go`（`PlanInput.Degrade/FallbackCooldown`）。**离线记录不丢**：上报先进发件箱（`controller/outbox.go`：内存队列＋可选 `--report-spool-file` 文件，上限 10000，按发生顺序补报，平台拒绝的 400/404/409/413/422 丢弃并计数，凭据或网关错误继续重试）；每条带唯一的 `record_id`、`occurred_at`、`decision_source`、`state`、`operator`，平台按 `record_id` 唯一索引去重、以 `occurred_at` 入库。**operator 不连数据库**（`TestTheOperatorHasNoPathToTheDatabase` 看整棵依赖树）、**不改 requests/limits**（`TestScalingNeverChangesTheRequestsOrLimitsOfTheWorkload`）。规则表在 `docs/02-系统架构.md` 三（附二）。
