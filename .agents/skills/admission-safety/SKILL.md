---
name: admission-safety
description: 用于 kube-res-foresight Pod 资源准入、固定周期、默认配置、bypass、推荐快照及运行中资源调整的实现和审查，检查数值安全与发布故障旁路。
---

# 资源准入与故障回退

先读 [代码地图](../requirements/references/repository-map.md)、[架构职责](../control-plane/references/architecture.md) 和 [安全决策表](references/safety-policy.md)。现有管理 HTTP handler 不是 Admission Webhook。

## 准入记录只留真实的部署／更新（R20）

`admission_decision` 只由 `GET /admission/recommendations` 写，预测、周期计算、副本决策从不写。策略传 `revision`（pod-template-hash 或 controller-revision-hash）：创建工作负载的询问（`container=-`）记「创建」，一个版本的第一个 Pod 记「部署／更新」，同版本其余 Pod（扩容、替换）不是准入操作：照常回答但**不记录，也没有开关**（2026-10-31 删除了 `forecast.admission_record_scaling` 与「扩容／替换」来源；`--migration` 会删掉已有的这类记录）。`rollout restart` 在 Kyverno 看来和更新一样是新版本的第一个 Pod，无法区分，仍记为「部署／更新」。判断与写入在 `RuntimeRouter.admissionMu` 下完成。改这里要同步 `TestOnlyARolloutAndTheCreationOfAWorkloadAreKeptAsAdmissionRecords` 和 `deploy/kyverno/kube-res-foresight-requests.yaml`。

**成本方案不越过安全底线（P9 暂缓；候选 C3 暂缓前已实现，台账与回滚 C5、C6 未实现；P10 的超配建议值同样不得低于 OOM 与节流保护算出的下限）**：成本最优的 requests 不得低于现有推荐（含 OOM 地板、规格保持、目标利用率口径），不在其上再叠第二层余量或再下调；CPU limit 过低会节流、内存 limit 不合理会 OOM，所以 limits 不按 requests 的百分比统一缩减，内存 limit 仍按模块 `limit_memory_ratio` 且不自动调低。节省台账用推荐 ID、规格版本和准入记录的 `record_id` **关联**准入记录，从不写 `admission_decision`；成本回滚（退回上一规格版本）同样只对新建的 Pod 生效。详见 [cost-closure-p9.md](../requirements/references/cost-closure-p9.md)。

## 实施流程

1. 实现 API Server 调用的 Mutating Admission Webhook，不改 kubelet。明确处理范围、AdmissionReview 版本、TLS、超时、对象选择、JSON Patch 和幂等。
2. 同步路径只读已验证、有版本、未过期快照，不等待 Kafka、Prometheus 或推理。读取异常保留原值；审计用非阻塞 outbox/有界缓冲并观察丢失。
3. 先判 bypass/禁止修改，再选固定覆盖、有效模型、合法模块 fallback、原始值。failurePolicy Ignore 只处理调用故障，不能代替 TTL 和数值安全校验。
4. 按容器保存完整原资源、建议资源及应用资源，记录推荐 ID、快照时间、策略/模型版本、操作者或服务身份、规则、原因和请求关联；不能只存 patch。
5. CREATE 改实际 Pod 不等于 Deployment template 已更新；模板管理需防漂移和无限滚动。运行中 resize 独立开关，按目标版本核实；未经回测、安全检查和授权不得自动调低 Memory limits。

固定周期的时区、端点、优先级方向、冲突排序、未填 requests、到期恢复都需显式定义。只覆盖指定字段，不让模型覆盖固定字段。复用管理配置/鉴权/审计，但不能把浏览器 JWT 流程当 Webhook 身份验证。

验证超时、服务断开、过期快照、非法 fallback、重复准入、配额/LimitRange、周期边界与时区；对照 [阶段验收](../requirements/references/acceptance.md)。

## 已实现的准入侧（未在集群验证）

- 平台接口 `GET /api/v1/admission/recommendations?namespace=&kind=&workload=&containers=名~CPU请求~内存请求~CPU上限~内存上限,…[&revision=&request_uid=&operation=]`（pkg/app/server/api/handle_runtime.go；旧的 `container=` 与 `cpu_milli`、`limit_*` 参数仍可用，`container=-` 是创建工作负载的询问）：按凭据绑定的集群找模块（同名工作负载在别的集群是另一个）；回 `container`（改哪个容器：模块指定的，否则唯一的那个；多个容器而模块没指定、或指定的容器不在 Pod 里，apply=false）、requests、模块配置了 limit 系数时的 limits（超过声明 limit 的字段丢弃）、节点池的 `node_selector`；从不回副本。只有 enabled、admission 或 auto、有决策方式（`DecisionModeNone` 的推荐记为 no_mode、只展示）、推荐未过期未标“只展示”的模块 apply=true；没有模块返回 managed=false、不记录。每次回答检查 forecast.allow_admission_mode（缓存约 10 秒）。凭据权限 `Admission Recommendations (read)`。
- Kyverno 策略 deploy/kyverno/kube-res-foresight-requests.yaml：一个 Pod 只调一次平台；发 `containers`，只改回答指明的那个容器，节点池选择器加到 Pod；没有 pod-template-hash 的 ReplicaSet 不匹配；凭据读自 Secret `kyverno/kube-res-foresight-admission`；failurePolicy=Ignore、超时 5 秒。require-module 策略是可选的严格策略（拒绝没有模块的工作负载），不属于资源准入。安装、请求与回答示例见 deploy/kyverno/README.md；`kyverno_policy_test.go` 守着参数和字段。**现在的规则没有在集群里跑过**（改前的版本在 Kyverno 1.19.1 上跑过）；ReplicaSet 之外的拥有者、LimitRange/ResourceQuota 交互未验证。
- 决策优先级（bypass > 固定周期 > 算法建议 > 模块 fallback > 原值）、硬边界裁剪、TTL 与 UTC/IANA 周期在 pkg/decision，推荐快照 recommendation.detail 保存每个字段的来源/原因。

**旁路已取消**：模块没有旁路了（接口、表单、官网都删了），要让模块什么都不做就停用它；升级时旁路的模块被停用。下面提到旁路的旧规则只对引擎里的字段（不再有人设置）有意义。

**资源规格与副本分开（R10）**：Pod 的 CPU/内存 requests 是准入阶段的事，副本数是扩缩容阶段的事。规格生效后保持不变（预测与它相差不超过 forecast.resource_change_ratio 不改，降低要等 forecast.resource_hold_hours；增加、固定周期、旁路、OOM 保护立即生效），取整成可执行的规格（CPU 10m/50m，内存 Mi 级 10Mi/64Mi），带规格版本；准入接口回的就是这个生效规格，所以扩容产生的新 Pod 与旧 Pod 一致。算法预测以副本数为主要输出。详见 [算法框架规格](../requirements/references/algorithm-framework-spec.md) 第 16 节。

**副本数的三种来源与时间段（R24）**：副本数可以由算法、模块的「固定副本数」（`fixed_replicas` > 0，来源 `fixed_count`，不由算法决定，度量压力也不抬高）、时间段三种方式给出，可以一起用。时间段（`module_period`）有 `replica_mode`：`fixed`（默认，原来的固定周期，定值盖过一切算法）、`min`（至少，算法照常算，不低于它）、`max`（至多，不高于它）。每周重复（星期 + 每天起止分钟，结束早于开始跨午夜，按模块时区）和一次性（绝对起止）两种都在页面上编辑。优先级：bypass > 定值时间段 > 模块固定副本数 > 算法 > 降级默认；`min`/`max` 时间段在算法或固定副本数之上用 `decision.ApplyReplicaWindows` 抬高或压低，最后才是模块的上下限（模块的下限、上限是最后一句）；多个 `min` 取最大、多个 `max` 取最小、至少高于至多时以至少为准。CPU、内存的时间段值仍是固定值，与 `replica_mode` 无关。

数据不足的推荐：推荐模式的模块可以把“数据覆盖率”调到比系统要求低，达到模块要求而低于系统要求的结果是暂定的，Requests、Limits 和副本数只升不降（`ruleRowOf`），Operator 和准入读到的是同一份结果，所以也只升不降；不要为了“出结果”绕过这一条。

保底与封顶：准入的回答和给 Operator 的 `pod_spec` 里，CPU、内存的 Requests 要不低于有效保底值（`FloorCPUMilli`、`FloorMemoryBytes`，保底值×保底系数）、不高于封顶值，越界的不写；推荐模式的计算在 `ruleRowOf` 里先按 `BoundResource` 取过。用到保底的地方不要直接读 `MinCPUMilli`。
