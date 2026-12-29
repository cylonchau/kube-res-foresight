# kube-res-foresight 实施计划与执行进度

更新日期：2026-12-29。本轮校正单 Pod Limits 观测口径，补充保护触发原因和历史曲线乘数，快照执行与准入记录改为按需分页。此前统一 Operator 执行记录、Pod 规格和准入记录的资源单位，并兼容历史字节数。此前区分长期副本需求与保护采样下限，修复旧下限触发扩容的问题，统一资源 Requests 用语。此前压缩资源分析推荐表和历史趋势，扩缩容列表过滤平稳记录并保留阻止原因。此前统一模块需求与推荐快照依据，补齐连续采样展示，精简集群大盘，调整资源变化明细、任务中心及首页。此前为资源大盘 AI 建议增加单位换算和分组表格，保留原始数值。此前调整扩缩容记录、资源大盘、历史趋势图例和运行详情，单模块使用率与综合目标可以查看计算依据，任务中心拆分标签和类型并显示短期作业的系统窗口。此前统一控制台的 Naive UI 明暗主题、表格、表单与大盘面板，沿用现有导航与业务接口。此前在推荐与执行的历史趋势中支持悬停识别、同步高亮和点击固定重合推荐曲线。此前让推荐模式的有效短期窗口参与缩容下限计算，平台可配置额外缩容稳定期，默认 0 分钟。此前统一推荐大盘、规则作业、短期保护、平台快照与 Operator 的计算口径和单步调整，分开展示分析值与快照值。此前在模块分析中明确副本基准、来源时间、长期目标与步长试算，补齐短期 Limits 的均值与占比。此前修复历史趋势页推荐模式提示、指标筛选、实测配置与推荐曲线显示。此前将模块分析 Dashboard 的短期均值与保护调度分开，直接读取 Prometheus，列表改用级联筛选，推荐模式常显短期保护指标。此前补齐任务中心类型和调度状态。此前把近期计算依据融入原有调整表，费用页面改为单屏并使用表内滚动，模块表单改用保护指标选择。此前将推荐模式的计算方式与运行方式分开，长期历史、长短期双 MAX 和附加紧急保护可单独选择。此前将资源变化与预估费用移至资源分析独立页面，在模块资源分析补齐三路计算详情和单次试算。Operator 新增仅上报开关。此前已完成集群指标分区、登录名大小写处理、推荐说明与扩缩容指标。推荐模式三路副本保护已实现并通过本地测试，默认关闭，真实负载待验证。全站性能优化仍在进行，详见末尾验证记录。

此前基线：2026-11-25（本轮口径调整：P6 完整需求已验证；产品闭环的告警联动暂缓；PostgreSQL 已完成兼容、本地验证只用 SQLite，兼容与验证分开写；页面性能优化进行中；设计收敛改称 P01～P04 并补定义；副本执行、闭环与运维回填、排行榜、指标导出、算法质量补任务定义，见第 1.1 节、第 3 节、第 4.1 节）。此前的状态写于 2026-11-20（P10 的 A1、A2、A3、A4 已做，见末尾“P10 A1、A3、A4”；当前阶段改为 P10 资源超配分析与可观测大盘，只有计划、未开始；另整理了 P11 AI 与性能（异步计算、502/504）的计划，未开始；P9 成本闭环暂缓，其 C1～C4 在暂缓前已实现，只读，只在合成数据上验证；见第 4 节 P9、P10 行与末尾记录）。当前里程碑：P1～P6 的非真实环境部分与「预测系统优化」8 项需求（M1～M7）与「预测系统功能与页面优化」6 部分（R1～R10）均已实现并通过自动化测试与浏览器验收；真实环境验证仍缺。P7 算法质量：A0 基线测量、A1 回测公平、A2 低估敏感评分、A3 保形分位数、A4 Holt-Winters 补强与 Theta、A5 直接多步、A6 KNN 互斥区与时刻约束、A7 MSTL、A9 基础模型离线评估已完成，A8 未开始。官网已调整为项目首页与分层文档中心，中英文各有 33 篇独立指南（含 15 篇算法与模型参数手册），保留明暗主题、语言切换及 GitHub Pages 流程。

| 本次工作包 | 状态 | 范围 |
|---|---|---|
| 大盘、登录与扩缩容记录（2026-12-28） | 已实现，本地验证 | P10 资源大盘、P12 集群大盘、用户管理、推荐快照和平台 Metrics，未变更执行规则 |
| [推荐模式三路副本计算](recommendation-replica-protection.md) | 本地验证通过，默认关闭 | 推荐模式保留长期结果，短期与紧急保护支持旁路试算或参与推荐，真实集群待验证 |
| 页面性能优化 | 进行中 | 扩缩容统计、用户会话批查与大盘渲染已做。 处理页面卡顿、响应慢和加载慢：静态文件压缩与缓存、构建拆包已做；交互卡顿的根因、图表／卡片墙／模块列表的渲染耗时、重复请求的排查还没做，见第 4.1 节 |
| 进度口径调整（2026-11-25） | 已完成 | P6 需求已验证；告警联动暂缓；PostgreSQL 已兼容、SQLite 为本地验证环境；设计收敛编号统一为 P01～P04 并补定义；副本执行、闭环与运维回填、排行榜、指标导出、算法质量补任务定义 |
| 前端与平台自动 Release | 已完成 | 标签触发前端构建、独立前端包、嵌入控制台的六平台组合二进制与校验和；手动分支运行仅产出 Artifacts |
| 官网文案与 Helm 部署指南 | 已完成 | 架构标题统一，移除创作来源和重复导读；补齐平台/Operator Helm 安装、数据库、密钥、监控、升级与卸载 |
| 官网功能架构与运行逻辑 | 已完成 | 新增两篇双语指南、四类原创架构图；支持缩放、全屏、原始 SVG、亮暗主题与移动端 |
| 项目改名为 kube-res-foresight | 已完成 | Go、前端、官网、部署与技能统一命名；保留旧环境变量与数据库兼容；远端与官网链接均使用 cylonchau/kube-res-foresight |
| 官网近期功能同步 | 已完成 | AI 助手、LLM/Skill 配置、定时任务与邮件、首页概览四篇双语指南；更新效果报告与 Operator 恢复、补报、准入关联和 Limit 比例；清理退役演示入口 |
| 官网算法参数手册 | 已完成 | 14 种内置算法与模型服务的 15 篇双语手册，覆盖 150 个参数条目、历史要求、JSON 示例、调参与使用流程；本地提交，不推送或发布 |
| 官网 Logo 更新 | 已完成 | 七边形、七辐舵轮与趋势预测图形；导航、页脚和 favicon 共用 SVG；本地提交，不推送或发布 |
| 官网与文档中心更新 | 已完成 | 首页、4 组文档、12 篇双语指南；同步预测模式、短期修正、扩容及时性、OOM 与断连保护；保留搜索、主题、语言和旧链接兼容；只作本地提交，不推送或发布 |

## 1. 进度口径与当前结论

状态统一为：已完成、部分完成、待实施、待验证；另有三个不同的意思，不混用：**已兼容**（代码和迁移按这个环境写成、可以在其上运行，不等于验证过）、**已验证**（在写明的环境里验证过）、**暂缓**（有规划，当前不做）；做到一半的写**进行中**。设计或示例完成不等于功能完成；本文件不以文件数估算软件完成百分比。没有真实数据回测、集群演练或对应数据库验证的能力，不能标记已验收。

已实现 P1～P6 中不依赖真实集群的全部功能（数据采集、预测算法、回测、决策、实测回填与排行榜、指标、准入接口、operator、LDAP）及管理页面，并有单元/集成测试与一次浏览器验收（真实 Chromium、全新 SQLite 库、模拟 Prometheus）。以下均**未经真实环境验证**：真实 Prometheus、真实集群（operator 扩缩容、CRD/RBAC 安装）、Kyverno、MySQL（兼容与验证状态见第 1.1 节）、真实 LDAP 服务（尤其 StartTLS）、真实负载上的预测准确率。P02、P03、P04 仍待收敛；admission 与 auto 模式由系统设置默认关闭。

| 能力 | 状态 | 已有证据 / 余项 |
|---|---|---|
| 系统、授权、任务管理模块 | 已有实现 | 复用现有代码；工作流引擎与 Telegram 已删除（见末尾 M4 记录） |
| 系统设置、用户、角色、权限、菜单、操作日志 | 已有实现 | 沿用现有模型/DAO/API/UI/Casbin，禁止重复建设 |
| GORM 数据访问及三种驱动 | 已有实现 | SQLite、PostgreSQL、MySQL 驱动都在；兼容状态与验证状态分开写，见第 1.1 节 |
| 项目技能、算法筛选和参数研究 | 已完成设计整理 | 金融指标已排除；不是模型可运行证明 |
| 前后端编译修复 | 已完成 | 三个页面补充共享表格导入；Go build/test、Vue 类型检查、生产构建、2 项前端单元测试通过 |
| 优化 M1 指标预设与演示 | 已实现 | pkg/preset 12 条预设（cAdvisor/kube-state-metrics/ingress-nginx/Istio/OOM，含来源、标签、限制、中英文，全部标「未验证」）；pkg/demo 合成数据源（type=demo）；一键创建/刷新/删除演示（重放 12 个预测周期后跑 Collect→Predict→Backtest→Evaluate→Recommend）；映射保留 preset_id；单测证明每条预设通过 ValidateMetricMapping、渲染后无残留变量、演示生成器返回单序列；浏览器验收：一键演示后各页有数据。未在真实 Prometheus 上跑过任何预设 |
| 优化 M2 算法中心 | 已实现 | 目录（类别/版本/复杂度/最小样本）、参数模板（schema 校验、被引用不可删、同步或仅新绑定、同步后晋升失效提示）、使用情况与表现、绑定→任务→预测→回测→评估追溯；模块绑定可选模板；API 集成测试与浏览器验收 |
| 优化 M3 页面规范 | 已实现 | 预测 4 页、新增页（预设、算法、指标、登录日志）、LDAP 页按标准列表结构重做（搜索卡片经 list-search 插件自动提交、TableHeaderOperation、ExpandableDataTable、自适应分页、列配置入库、说明改问号提示、无常驻警告横幅）；浏览器验收在 1440/1024/390 宽度检查无横向溢出、1280×640 小窗口表格仍有行；服务端排序仅登录日志支持，其余列表沿用默认序 |
| 优化 M4 删除工作流与 Telegram，补登录日志 | 已实现 | 前后端、模型、任务、配置、菜单、文档语义已删除（git rm，可恢复）；退役表仅在 --upgrade 时先打印清单（表名与行数）再删除，已用旧库结构副本实跑；登录日志页（用户名/IP/结果/原因/方式/时间检索、服务端分页排序）、锁定阈值/窗口与保留天数可在系统设置修改并即时生效，保留任务按设置清理；首页改为 forecast_modules |
| 优化 M5 Operator 与 Metrics | 已实现 | operator 业务指标 kubeforecast_operator_*（fake client 下校对数值与标签基数）、Prometheus 决策来源（多序列/NaN/负值/陈旧/401/403 均走冻结或 fallback，httptest 覆盖）、Adapter 来源有意不做；平台指标补采集/预测/回测/评估计数与耗时、数据源状态与延迟；Service+ServiceMonitor 示例。真实集群未验证 |
| 优化 M6 历史与统一指标 | 已实现 | 指标目录（pkg/forecastsvc/catalog.go）为唯一来源，/metrics 导出、GET /forecast-metrics/query 与目录由测试对账（每个导出值等于查询最后一点）；查询按步长对齐、点数上限 5000、源行上限 20 万；指标页（预测 vs 实测、各算法 WAPE 随时间、导出 CSV、目录与保留期）；存储位置与保留见 deploy/README.md |
| 优化 M7 动态最优实例数 | 已实现 | pkg/decision/solver.go 多约束（吞吐/CPU/内存）求解、各算法按自身实测峰值低估修正、平滑防抖、边界；单 Pod 容量可手填或从历史估计（样本不足拒绝并说明）；每个算法单独给出实例数与决定性约束；推荐详情与页面可解释；fixed 模式结果不变（回归测试）。**估计容量与动态结果未与真实压测对照** |
| 重构 R1 菜单拆分与页面规范 | 已实现 | 菜单拆为 预测管理 / 预测结果 / 推荐与执行 / 监控指标（见 [规格](../.agents/skills/requirements/references/forecast-redesign-spec.md) 第 2 节）：回测、评估、排行榜、趋势、快照、执行、降级记录、审计导出各自独立页面，旧菜单码经 menuSuccessors 把授权映射到新码后退役（迁移测试覆盖）；列表页统一用 ListSearchCard + ListTablePanel + usePagedList，服务端分页、筛选与白名单排序；指标页查询区一张卡片（≤2 行控件，浏览器在 1440 下量过），预设按钮移到趋势对比页 |
| 重构 R2 算法参数与多指标输入 | 已实现 | EWMA 增加 span/bias_correction，新增 macd_trend（单变量、结果下限 0、有上限）；岭回归/GBDT 读取协变量（滞后特征，预测步沿用最后观测值）；输入指标集（目标+协变量+历史天数 1–180+缺失处理 drop/degrade）进入模型版本签名，回测在每个截止点同样切片协变量，单测断言无泄漏；绑定与回测记录保存 input_set_id |
| 重构 R3 OOM / JVM / Kubernetes 指标 | 已实现 | 指标种类 oom_working_set、jvm_heap_used/max、jvm_nonheap_used、jvm_gc_pause、jvm_threads、k8s_cpu/mem_requests/limits、k8s_cpu_throttle；11 条预设（均标未验证）、演示生成器与目录用量指标；模块 extra_mappings 绑定 |
| 重构 R4/R5 推荐计算 | 已实现 | OOM 地板（max(OOM 前工作集, 内存 Limit)×uplift，对除 bypass 外所有来源生效，受模块上限约束并标注）、JVM 堆压力约束并入动态副本求解；推荐详情记录 OOM、堆压力、各字段来源与降级原因；页面可解释 |
| 重构 R6 模块与 Fallback | 已实现 | Fallback 默认值与降级阈值（覆盖率下限、允许缺样率、恢复周期数）为模块页独立块；模块列表带关联摘要与运行状态标签；克隆（含算法绑定与固定周期） |
| 重构 R7 降级链与审计 | 已实现 | 降级按字段独立（bypass > 固定周期 > 算法 > 模块 Fallback > 保持原值），原因码 no_data / stale_data / insufficient_history / predictor_failed / no_prediction / stale_prediction / no_eligible_model / recovering；恢复需 recover_cycles 个连续健康周期（module_run_state）；降级与回退记录页含持续时长与恢复时间；审计导出 5 类，每次导出写操作日志；kubeforecast_fallback_total{reason,field} |
| 问题修复 R10 历史曲线、资源与副本职责、推荐快照、降级与回退 | 已实现 | 见本文末 2026-10-28 R10 记录与 [规格第 16 节](../.agents/skills/requirements/references/algorithm-framework-spec.md)：图表刷新/图例/断点（含视野覆盖运行周期）、数据源并发不设上限、算法运行状态、时间选择器 3h/12h 与表格列宽、Pod 规格与副本分开（取整、保持、规格版本）、资源推荐与推荐快照（状态、保留）、降级与回退两类记录 |
| 重构 R8 LDAP 并入系统参数 | 已实现 | LDAP 存为 ldap.* 系统参数（不出现在通用接口），系统参数页新增 LDAP 分类（连接、用户/组、组到角色映射、测试、同步）；旧 ldap_setting/ldap_group_mapping 在 --migration/--upgrade 迁入并退役，登录行为不变 |
| Windows 可执行产物 | 已生成 | target/bin 下主程序、server、job；不代表预测功能上线 |
| Platform 指标与探针（P5-02） | 已实现 | pkg/metrics 提供 /metrics、/healthz、/readyz（metrics.listen）；forecastsvc.Collector 在抓取时读库导出模块启用/旁路、推荐值/来源/年龄/有效性、样本与预测年龄、实测 WAPE/峰值低估、晋升状态，标签仅 module/metric/algorithm/resource/source；已在浏览器验收的服务上取得真实抓取输出 |
| 数据源与指标映射（P1-01） | 已实现 | 后端、连接测试、菜单与两个页面（含密码/Token 加密、留空保持不变、变更后重置检测状态）；类型检查、构建与浏览器验收通过；未连接真实 Prometheus |
| Prometheus 历史查询、质量与特征（P1-02～03） | 已实现 | pkg/collector、promclient.QueryRange、metric_series/metric_sample、Collect/History（长窗口服务端分桶平均，质量按全量样本计算）；浏览器验收中对模拟源采集 72 小时并显示缺口；Retry-After 解析与响应缓存未做 |
| Go 算法插件、模型与回测（P2） | 已实现 | 六个算法、注册表与 schema 驱动的参数编辑页、滚动回测与晋升；合成数据下 GBDT（5000 行×100 棵）约 0.19s、Holt-Winters（30 天、日周期）约 18ms、岭回归（30 天）约 0.13s（本机基准）；无真实负载的准确率/优劣结论；模型产物不持久化 |
| 模块绑定、推荐快照、固定周期、fallback（P3） | 已实现 | 模型/API/页面/定时任务；admission 与 auto 模式受系统设置控制，开关在每次准入/决策回答时检查 |
| Kyverno 资源准入与 kubeforecast-operator（P4A/P4B） | 部分完成 | 准入接口、operator（CRD、MakePlan、Reconciler、PlatformAPI 决策与上报、HPA/KEDA/重复 scaler 冲突检测）、`kubeforecast operator` 命令、CRD/RBAC/manager 清单已实现，用 fake client 与 httptest 测试；Kyverno 策略仅为未验证的参考草稿；无 envtest、无集群演练，CRD 组名 autoscaling.kubeforecast.io 为暂定 |
| LDAP/LDAPS（P6-01） | 已实现 | LDAPS 或 ldap+StartTLS（明文被拒绝）、CA、用户/组查询与组到角色映射、禁用同步（目录不可达不改任何账号）、本地账号永不走目录（应急管理员）、连接测试、LDAP 页面；go-ldap 客户端对本地 TLS 测试服务器验证了转义、空密码、证书校验；StartTLS 与真实 AD/OpenLDAP 未验证 |
| 成本与浪费（P9 C1～C4，**暂缓**，产品面已移出，代码保留） | 已实现，部分验证 | 价格规则（手填，按全部节点/标签/节点名匹配）、从 kube-state-metrics 读集群、节点价格按 requests 分摊（Σ工作负载 + 闲置 = 节点价格，单测守恒）、每个工作负载请求对用量与安全值的比较、激进/平衡/保守三档候选（不低于安全值、不高于现在）、节点装箱模拟（估计）；一个页面「预测结果 → 成本与浪费」。**页面没在浏览器里看过；kube-state-metrics 的指标名没对着真实环境验证；金额是估计，不是账单；没有节省台账和回滚（C5、C6）** |

### 1.1 数据库兼容与验证状态（2026-11-25）

兼容和验证是两件事：兼容是代码、迁移和读写按这个库写成、能在其上运行；验证是在写明的环境里实际跑过。本地没有跑过，不等于不兼容。

| 数据库 | 兼容状态 | 验证状态 | 验证环境与说明 |
|---|---|---|---|
| SQLite | 已兼容 | 已验证（本地） | 本地开发使用的库：全部自动化测试、浏览器验收、临时库验证都在 SQLite 上做；这是**本地验证环境**，结果只代表 SQLite |
| PostgreSQL | **已完成兼容**（2026-11-25 用户确认） | 未在本地验证 | 用户的环境运行在 PostgreSQL 上（见 P11 G0 的反馈）；本地没有 PostgreSQL 验证环境，自动化测试没有在其上运行。验证做完前，不写“已验证”，也不能写成“未兼容” |
| MySQL | 待确认 | 未验证 | 驱动存在，迁移按三库写法；兼容没有确认，也没有验证 |

验收规则不变（第 7 节）：新增迁移和核心读写要在每个库上验证；只测 SQLite 不算三库验收。

## 2. 实施设计基线

以 [功能需求](01-功能需求.md)、[新版架构](02-系统架构.md)、[数据契约](03-数据与接口契约.md)、[验收标准](04-验收标准与实施阶段.md)、[算法目录](05-算法目录与参数.md) 为输入，实施前同步对应技能。源码入口见 [代码地图](../.agents/skills/requirements/references/repository-map.md)。

平台分 Platform、Operator 两个逻辑模块（Metrics 暴露内置于 Platform）。采集、特征、算法、回测和决策归 Platform；算法以纯 Go 在进程内实现，不依赖 Python，也不为每个算法另建独立服务。Operator 负责 Kubernetes 执行和对账；Platform 内置 Metrics，复用现有指标基础设施。

业务链路：Prometheus → 采样质量/特征 → 多模型预测 → 安全决策/固定周期/fallback → 版本化快照 → 资源准入或副本执行 → 审计/实测回填/评估。Platform Metrics 观察各环节，不参与执行。

拟定边界：按新版文档采用 Kyverno 处理创建时资源变更，Platform 供给资源推荐；kubeforecast-operator 通过 PredictiveScaler CRD 声明式完成扩缩容，替代 HPA/KEDA，独占目标工作负载的副本控制（内部经 Kubernetes scale 子资源写入，属实现细节）。Kyverno 不写目标工作负载 replicas，原生 HPA/KEDA 也不能与本 Operator 双写。实际策略/API/TLS/旁路机制须经过 P0 核实，不能将需求描述当 Kyverno 已具备的接口。

数据层统一复用现有 GORM 与部署配置，面向 SQLite/MySQL/PostgreSQL 三库（兼容与验证状态见第 1.1 节）。基础系统配置写现有 SysConfig，新领域模型按现有注册、DAO 和显式迁移接入，不能另建一套用户/权限/菜单。

## 3. 开始实现前的设计收敛（P01～P04）

设计收敛是四项任务，编号写 **P01、P02、P03、P04**（原写法 P0-01～P0-04 已统一）。它们不是阶段 P1～P4（数据基础、算法与 Observe、决策与 Recommend、准入与副本执行）：P01～P04 解决“开始做之前要先定下来什么”，阶段 P1～P4 是之后的开发工作。

| 编号 | 任务 | 范围 | 交付 | 完成条件 | 依赖 | 状态 |
|---|---|---|---|---|---|---|
| P01 | 同步两模块架构与技能 | Platform 与 Operator 两个逻辑模块的边界和所有权：副本只由 Operator 写，准入只改新 Pod 的资源；涉及 docs/02、03，control-plane、admission-safety、requirements 等技能的参考，AGENTS.md | 技能、AGENTS.md 与文档对两模块的表述一致，不再有独立准入服务、八服务拆分、CRD 的冲突说法 | 逐篇核对后没有冲突表述，并留下核对清单 | 无 | 部分完成：技能、AGENTS.md、代码地图已按两模块、没有 CRD 同步（见 2026-10-31 记录）；docs/01～05 只在开头加了说明、没有改写，也没有逐篇核对清单 |
| P02 | 确认 Kyverno 接入契约 | Kyverno 调平台推荐接口的方式（apiCall、请求头、caBundle）、调用超时、缓存与 TTL、推荐无效或平台不可达时的旁路、命名空间选择、审计字段（`request_uid`、`operation`）、与 LimitRange／ResourceQuota 的交互；准入不得改 replicas | 在目标 Kubernetes／Kyverno 版本上验证过的策略和说明 | 目标版本上创建 Pod 的准入跑通，失败时旁路、不阻塞发布 | 目标集群与 Kyverno 版本 | 待实施：策略只是未验证的草稿 |
| P03 | 冻结控制参数与所有权 | 管理员不可突破的硬边界（最小／最大副本、资源上下限）与模型给出的动态建议分开；决策的有效期、单位、版本、冲突和失败语义；一个工作负载只有一个副本控制者 | 一份参数与所有权表：模块边界、调整节奏、系统参数 `operator.*`（决策缓存、保持期、降级冷却、恢复条件）等，代码与文档一致 | 表经你确认后冻结，变更走版本 | P01 | 部分完成：边界、节奏、断连保持／降级／恢复的参数已是系统参数或模块字段，决策来源只剩平台 API；没有经确认冻结，副本换算仍只在配置了已验证的单 Pod 容量时产生 |
| P04 | 固化数据与验收输入 | 首个目标工作负载（命名空间、Kind、名称、容器）、指标映射、历史可用区间（30 天以上）、脱敏样本、时区、权限、测试环境、保留期与数据量预算 | 一份验收输入清单和脱敏样本 | 能用真实数据跑通 Collect→Backtest→Evaluate→Recommend | 真实集群与 Prometheus | 待实施：目前所有验证都用模拟数据 |

P0 的结果应落入技能与 schema；P1 数据接入可在边界明确的部分推进，准入与 Auto 不得跳过上述收敛。没有真实集群或 30 天历史时标记待验证，不用模拟结果代替。

## 4. 执行阶段与工作包

| 阶段 | 工作包 | 主要交付 | 进入条件 | 阶段验收 / 状态 |
|---|---|---|---|---|
| P1 数据基础 | P1-01 数据源与指标映射；P1-02 分段历史查询；P1-03 质量/特征；P1-04 页面与权限 | Prometheus TLS/凭据/连接测试；CPU/Memory/RPS 粒度、采样、限流、缓存；历史查询和缺样可视化 | P04 输入明确 | 状态：P1-01～04 已实现并浏览器验收（含历史/缺样页）；真实 Prometheus 30 天数据未验证，阶段验收未满足 |
| P2 算法与 Observe | P2-01 插件 schema；P2-02 Go 算法接口与模型存储；P2-03 基线/岭回归/GBDT；P2-04 滚动回测/UI | Naive/SeasonalNaive、EWMA/Holt-Winters、岭回归/GBDT（纯 Go）可运行对照；版本化参数、产物和预测 | P1 有可回放数据 | 状态：P2-01～04 已实现（含参数编辑页与回测/排行榜页）；无真实负载对照，阶段验收未满足 |
| P3 决策与 Recommend | P3-01 模块多算法绑定；P3-02 安全推荐；P3-03 周期/fallback；P3-04 快照/审计 | 硬边界、资源与副本建议分离；模型选择、TTL、固定周期、UTC/IANA；可解释推荐页面 | P03、P2 通过 | 状态：P3-01～04 已实现（模块、绑定、固定周期、旁路、推荐与解释页）；P03 未收敛，副本换算只在配置了已验证单 Pod 容量时产生；阶段验收未满足 |
| P4A 创建时准入 | P4A-01 推荐 API/快照；P4A-02 Kyverno 策略与部署；P4A-03 故障演练 | 仅改变授权范围内新 Pod requests/limits，原/建议/应用资源完整审计 | P02、P3 通过 | 状态：P4A-01 推荐 API 已实现；P4A-02 Kyverno 策略为未验证草稿；P4A-03 故障演练未做；阶段验收未满足 |
| P4B 副本执行 | P4B-01 部署清单与 RBAC（CRD 已于 2026-10-31 删除）；P4B-02 决策来源；P4B-03 reconcile 与上报；P4B-04 扩缩容演练 | kube-res-foresight-operator 读取平台模块并按平台决策执行扩缩容（没有 CRD），动态参数在硬边界内执行，冷却/限幅/Ready/恢复对账 | P03、P3 通过 | 状态：P4B-01～03 已实现（fake client 测试）；P4B-04 扩缩容演练未做；决策来源只剩平台 API（Static、Prometheus 来源随 CRD 在 2026-10-31 删除，Adapter 有意不做）；阶段验收未满足 |
| P5 闭环与运维 | P5-01 实测回填/排行榜；P5-02 Platform Metrics；P5-03 审计导出；P5-04 发布验证 | 关联预测/推荐/准入/执行/Ready；业务指标、健康诊断、部署与回滚文档 | P2 起持续建设，执行评估依赖 P4 | 状态：P5-01 实测回填与排行榜、P5-02 指标与 /readyz、P5-03 CSV 审计导出、数据保留清理已实现；P5-04 部署说明见 deploy/README.md，灰度与故障演练报告未做；执行效果评估（Pod-hours、SLO）未实现 |
| P6 完整需求与增强 | P6-01 LDAP；P6-02 增强算法；P6-03 其他决策来源 | LDAP/禁用同步/应急管理员；其他 Go 实现的 challenger 算法；其余决策适配器 | 基础闭环稳定，数据和预算具备 | 状态：**P6 完整需求已验证**（2026-11-25 用户确认；这是需求的验证状态，不是实现状态）。实现按子项：P6-01 LDAP 已实现（没有对真实 LDAP 验证）；P6-02 增强算法未做；P6-03 其他决策来源：Prometheus 来源曾实现、已随 CRD 删除，Adapter 有意不做 |
| P7 算法质量 | A0 基线测量；A1 回测公平；A2 低估敏感评分；A3 保形分位数；A4 Holt-Winters 补强与 Theta；A5 直接多步；A6 KNN 修正；A7 MSTL；A8 全局模型设计；A9 小型时序基础模型离线评估；A10 周期画像分位数；A11 峰值包络趋势；A12 组合预测；A13 变点后重置 | 先量化现状，再修评估，再补算法；每个包有单测与无泄漏回测；四类主力算法（季节朴素+分位数基线、ETS/Holt-Winters、Theta、GBDT 直接多步分位数）的现状与缺口逐项对应工作包，见改进计划 2.1 | P2 回测与评分已存在 | 状态：A0～A7、A10～A13 已完成（A6 KNN 互斥区与时刻约束、A7 MSTL、A10 周期画像分位数、A11 峰值包络趋势、A12 组合预测、A13 变点后重置，见 [改进计划](../.agents/skills/algorithm-library/references/improvement-plan.md) 第 4 节与 [A0 基线](../.agents/skills/algorithm-library/references/baseline-a0.md)）；A8、A9 未开始；准确率结论只来自测试环境约 2.9 小时的数据，不是生产结论 |
| P8 产品闭环 | B1 预测效果报告；B2 变更影响预览；B3 告警联动 | B1：按模块汇总准确、及时、浪费、稳定性与算法采用情况，一个主视图、不含数据列表；B2：用历史回放预览配置变更的影响，只读不写预测与推荐；B3：预测变差、延迟验收不达标、模型服务不可用、持续降级时经现有通知通道告警，去重、冷却、恢复通知，默认关闭。范围、验收和顺序见 [product-closure-p8.md](../.agents/skills/requirements/references/product-closure-p8.md) | P7 指标与延迟验收、预测回填评估、现有通知通道 | 状态：B1、B2 已实现并部分验证（见 2026-10-30 条目与 product-closure-p8.md 的“实际实现”），B3 告警联动**暂缓**（2026-11-25 用户决定，规划保留不变；“版本闭环”按产品闭环理解）；建议顺序 B3 紧接 B1 的指标 |
| P9 成本闭环 | C0 设计收敛（D1–D7 待用户决定）；C1 价格与成本数据层；C2 浪费诊断；C3 候选方案与风险等级；C4 节点装箱模拟器；C5 节省台账与效果验证；C6 SLO 保护与自动回滚；C7 成本总览页；C8 成本与预算预测 | 把平台从“预测 CPU、内存”扩展到“可证明地少花钱而不伤稳定”：先看见成本、浪费和机会（C0–C2），再给候选方案并模拟节点能否释放（C3–C4），再用台账验证实际节省并能回滚（C5–C6）。四个财务口径（资源释放量、预计节省、成本避免量、实际节省）不混用，“已实现”必须有节点小时或账单依据。范围、七项待决、验收和顺序见 [cost-closure-p9.md](../.agents/skills/requirements/references/cost-closure-p9.md) | P8 的效果报告与容量 SLO 已有；C1 起需要 D1–D2 的决定；C6、C8 依赖 B3 | 状态：**暂缓（2026-11-19 用户决定移出当前阶段，需求见 [cost-module-requirements.md](../.agents/skills/requirements/references/cost-module-requirements.md)）**。暂缓前 C1～C4 已实现（只读，合成数据验证，页面没在浏览器里看过，kube-state-metrics 指标名没对着真实环境验证）；C5～C8 未开始；代码没删；产品面（菜单、页面、接口、系统参数、数据表）已于 2026-11-19 移出（P10 A6） |
| P10 资源超配分析与可观测大盘 | A0 设计收敛（E2、E3、E10 已答复，E1、E4～E9 待确认）；A1 数据采集与持久化（Controller 只读上报、集群与工作负载配置、JVM、本地存储）；A2 超配分析引擎（多窗口分位数、MA、CPU/内存/JVM、公式、可信度、历史）；A3 系统内大盘与详情；A4 Grafana Dashboard 与深链；A5 LLM 周期建议；A6 移出成本（已完成 2026-11-19）| 当前阶段：先建一个只依据真实历史指标、可解释、可追溯的资源超配分析系统，再考虑预测、自动优化和成本。本阶段超配判断**不用预测模型**，**不做成本**，以 Observe/Recommend 为主、不自动改资源。范围、现状对照、公式提议、待确认、验收见 [overprovision-p10.md](../.agents/skills/requirements/references/overprovision-p10.md) | operator 新增只读权限已确认（E2：节点；Pod 与工作负载只统计已配置的模块，不自动发现全部）；A2 依赖 A1；A3、A4、A5 依赖 A2 | 状态：**A1、A2、A3、A4、A6 已做（2026-11-19、2026-11-20）；A0 的 E1、E4～E9 仍未答复，按默认值做、全部可改；A5 已做（2026-11-25，和 P11 的 C6 一起）**；只用假客户端、合成数据、假 Prometheus 验证：没在真集群、PostgreSQL、MySQL、真实 Prometheus、真实 Grafana 上跑过 |
| P11 AI 资源智能分析与对话、异步计算与 502/504 治理 | T1 性能与异步：B0 定位 502/504；B1 异步任务框架；B2 进度与结果反馈；B3 结果缓存与复用；B4 历史结果持久化与查询；B5 前端体验；B6 超时配置治理。T2 AI：C1 会话持久化；C2 独立对话页面；C3 Tool Registry；C4 AI 权限与审计；C5 对话流式输出；C6 分析、推荐、洞察、报告引擎；C7 动态上下文注入；C8 连接能力探测与工具模式；C9 文本协议与规则路由；C10 业务对象关联与指标；C11 两种接入方式的验证 | AI 只分析、评估、推荐，**不执行任何资源修改**，数字由规则引擎给、LLM 只解释，不重复做预测；独立对话页面与悬浮窗共享入库的会话；异步任务有任务 ID、进度、缓存、持久化、断线恢复；502/504 先定位再治理。范围、现状证据、状态生命周期、AI 权限与审计、验收指标、待确认见 [ai-and-performance-p11.md](../.agents/skills/requirements/references/ai-and-performance-p11.md) | T1 不依赖 P10，建议先做；B0 要用户提供出问题的接口和网关日志（G0）；C3～C6 的分析工具依赖 P10 A1、A2；C1 会改变“对话不入库”的现有设计，要用户确认（G1） | 状态：**B0～B6 已全部做完（2026-11-20，见规格第十一部分）；B0、B5、B6 的第一部分（2026-11-19：诊断手段、可配置的超时、同步操作的预算压在网关超时之内、浏览器报错与重试与取消）；G0 已答复（历史数据页、预测结果、扩缩容记录慢，PostgreSQL 预测数据太多），已加目标时间索引、历史页分批并行读取、列表计数上限、预测清理分批，主因待用你的数据确认；C1、C2、C3、C4、C7、C8、C9 已做（2026-11-19：C2 独立对话页面；C4 审计记录与页面、审计保留期默认 15 天、被拒绝的工具记录在案、脱敏开关没做；C1 会话入库、只有本人可见、保留期是系统参数 assistant.conversation_retention_days；能力注册表、按用户权限过滤工具、连接的取数方式 native/text/router 与探测、页面上下文、JSON 计划校验与规则路由，只在假的语言模型服务上验证）；B1 的任务框架已接上 AI 提问和模块的长步骤（评分页已用），B2 只有 AI 提问有进度；B0 有了数据库诊断页、发现存活探针会查数据库（已改）并按“预测结果、推荐和执行的列表查询太慢”做了治理（读请求时限、搜索与汇总窗口、翻页深度、9 个复合索引，见第七部分，未在 PostgreSQL 上验证），B6 修了连接池配置不生效的问题（见第六部分）（C5 因此做了，换成排队加轮询，不是 SSE）；B3、B4 已做（2026-11-20）；C6 已做完（2026-11-25：`analyze_resources` 读资源大盘的同一套分析，每日 AI 建议任务，报告入库并显示在大盘上，没有在真实语言模型上验证）；C10 只做了一部分，C11 未开始**（C7～C11 是 2026-11-19 补充的 AI 业务感知能力）；只能用合成数据和故障注入验证，没有对着真实网关验证 |
| P12 Cluster Agent 与集群大盘 | D0 设计收敛与样本；D1 集群绑定与隔离；D2 采集底座；D5 Node、Pod、工作负载、HPA 的状态变化与追因；D3 扩缩容过程上报；D4 Pod 生命周期与异常（分类与展示）；D6 集群资源大盘；D7 节点标签日报（暂缓）；D8 验证、压测与文档 | 把 Operator 扩成只读的集群 Agent：启动绑定集群（现有副本调整不受影响），全集群 Node/Pod/Metrics API 采集（连接后可配置过滤 Namespace，只有主 Operator 操作），扩缩容过程与非本 operator 的副本变化，Node/Pod/工作负载/HPA 的状态变化追因（原因取自 Event，支持多云扩展，不特指 Karpenter；对象间有证据才连因果；变化当时的使用量从 Prometheus 取），Pod 生命周期异常，Requests/Limits/Used 大盘；保留默认 3 天、系统配置可改；**除授权工作负载的 scale 外一切只读**。范围、E1～E8 的决定、目标 RBAC、验收对照见 [cluster-agent-p12.md](../.agents/skills/requirements/references/cluster-agent-p12.md) | E1～E8 已答复（2026-11-25）；节点、Pod、HPA 的事件样本有就给，没有也能开始（D5 认不出你环境里的原因字符串）；与 P10 的 E2、E3（只读已配置模块）冲突，已按 P12 的 E2 改为全集群加 Namespace 过滤；D2 依赖 D1，D3～D6 依赖 D2 | 状态：**E1～E8 已做（2026-11-25：D1 集群绑定与隔离全部；D5 的核心：Node、Pod、工作负载、HPA 的状态变化与因果、变化时的配置、变化前后的 Prometheus 用量；D2 只做了事件与变化的采集；选主沿用 Kubernetes lease，只有主 Operator 操作）；D0、D3 的本 Operator 扩缩过程、D4、D6、D8 未开始**；D7 日报**暂缓**（用户决定）；顺序 D0→D1→D2→D5→D3→D4→D6→D8；已用 Go 测试、fake client 和真浏览器（脚本模拟 Operator）验证，**没对着真实集群、Karpenter、Cluster Autoscaler、PostgreSQL、MySQL、Helm 渲染验证过** |

P4A 与 P4B 在 P3 后可独立推进，但新工作负载先 Observe，再 Recommend，分别验证 Admission/Auto 才开放相应写入。P5 的模型评估和审计从 P2/P3 起建设，不能拖到执行上线后补证据。

P6 的编号不表示 LDAP 必须最后开发：它不阻塞内部本地账号验证的预测 MVP，可在 P1 后独立接入；平台完整验收前必须完成。正式日程需基于可用人力、集群与数据排期，本计划不承诺未经估算的日期。

### 4.1 任务的具体定义（2026-11-25）

阶段表里这些名称太短，这里写清每一项指什么、范围、已完成和待完成。状态词的意思见第 1 节。

**副本执行（P4B）**
- **指什么**：kube-res-foresight-operator 把平台给出的副本数决策写到真实工作负载上，并且是这个工作负载副本的唯一控制者（替代 HPA／KEDA）。没有 CRD：Operator 每轮从平台读模块，用 controller-runtime 实现，不手写 informer。
- **范围**：①读目标 Deployment／StatefulSet 的 scale；②向平台要决策（平台 API，带本地决策缓存）；③`MakePlan` 在模块边界、单次步长、冷却、就绪（Ready）条件内算出本次动作；④经 scale 子资源写 replicas；⑤动作上报平台（失联时先放发件箱，恢复后补报）；⑥HPA／KEDA／重复 scaler 的冲突检测；⑦平台失联时的保持、降级和恢复；⑧只读上报集群与工作负载清单（节点、Pod 模板、Pod 列表）。
- **已完成**：上述各项的代码和 fake client 测试；部署清单与 Helm；Operator 业务指标。
- **待完成**：P4B-04 在测试集群上的扩缩容演练（Observe→Auto、重启恢复、陈旧决策冻结、HPA 冲突）；通过后才把 `forecast.allow_auto_mode` 设为 true。Adapter 决策来源有意不做。
- **关联**：依赖 P03（参数与所有权）；执行记录进入“闭环与运维回填”。

**闭环与运维回填（P5-01 及相关）**
- **指什么**：把预测、推荐、准入、执行、Ready 串成一条能对账的链，并在预测的目标时间到达后，把实测值回填，算出预测准不准、扩容赶不赶得上。
- **范围**：①实测回填任务：预测目标时间到达后，向 Prometheus 取实际值，对齐预测时间，写入实测评估记录（WAPE、峰值低估、覆盖率等）；②关联字段：准入询问带 `request_uid`、`operation`，执行记录带 `record_id`，平台按它去重和归档；③扩容及时性：结合 Ready 延迟与后续实际负载，区分及时、偏晚、负载未到来；④预测效果报告（P8 B1）按模块汇总准确、及时、浪费、稳定性；⑤数据保留清理。
- **已完成**：①～⑤的实现与测试；实测评估记录页、效果报告页。
- **待完成**：执行效果评估（Pod-hours、SLO）未实现；灰度与故障演练报告（P5-04）未做；全链路没有在真实集群上对账。
- **关联**：回填结果是排行榜、效果报告和算法质量的数据来源；执行记录来自副本执行。

**排行榜（P5-01）**
- **指什么**：用实测回填的结果给每个预测指标下的算法排名，决定平台跟随哪个算法，也让人看出哪个算法在这个模块上更准。
- **范围**：实测排行榜（预测结果菜单）：按低估加权误差（RiskWAPE）排名，显示得分条、各部分准确度、名次变化（`previous_rank`）；样本不足、训练失败或没有结果的算法列出状态与原因，不参与排名；算法实时排行榜；排名分数导出为指标 `kube_res_foresight_algorithm_score`、`algorithm_selected`。
- **已完成**：以上全部（合成数据与浏览器验收）。
- **待完成**：真实负载上排名是否稳定、是否与业务感受一致没有验证；按执行效果（Pod-hours、SLO）排名未实现。

**指标导出（P5-02，另含 P5-03 审计导出）**
- **指什么**：平台和 Operator 把运行状态导出成 Prometheus 指标，并支持审计记录的 CSV 导出。
- **范围**：①Platform：`/metrics`、`/healthz`、`/readyz`（`metrics.listen`），指标前缀 `kube_res_foresight_`：模块启用／旁路、推荐值／来源／年龄／有效性、样本与预测年龄、实测 WAPE／峰值低估、晋升状态、采集／预测／回测／评估的次数与耗时、数据源可用与延迟、任务数、降级次数、扩缩容动作与副本、降级状态、最近上报年龄；②Operator：前缀 `kube_res_foresight_operator_`：期望／当前／就绪副本、决策有效性与年龄与来源、对账次数与耗时、扩缩容动作、冲突、平台请求、发件箱积压与丢弃；③指标目录（`catalog.go`）是唯一来源，导出值与查询接口由测试对账；标签基数有限制；④Helm 的 ServiceMonitor、10 条告警和 Grafana 看板（33 个面板）；⑤审计与执行记录的 CSV 导出。
- **已完成**：①～⑤的实现；Grafana 看板的全部查询在 Prometheus 2.55 与 Grafana 11.3 容器里执行过。
- **待完成**：告警阈值和颜色没有在真实负载下看过；只在事件发生时才有数据的面板（备份、回测、回退、冲突、发件箱、决策来源）只验证了查询能执行；没有对真实集群的 Operator 指标做抓取。

**算法质量（P7）**
- **指什么**：用可复现的回测和实测，衡量预测算法的好坏，让“更好”有证据，并让不好的算法不被采用。
- **范围**：A0 基线测量；A1 回测公平（共享起点、无泄漏）；A2 低估敏感评分（低估按 3 倍计，晋升多一条“低估加权误差不得更差”）；A3 保形分位数；A4 Holt-Winters 补强与 Theta；A5 直接多步；A6 KNN 互斥区与时刻约束；A7 MSTL；A10 周期画像分位数；A11 峰值包络趋势；A12 组合预测；A13 变点后重置；A8 全局模型设计；A9 小型时序基础模型的离线评估。评估内容：WAPE、MAE、偏差、峰值低估、风险加权误差、覆盖率、训练耗时；晋升必须优于基线，内存峰值保护单独检查。
- **已完成**：A0～A7、A10～A13；回测、评分、晋升、排行榜的实现与测试。
- **待完成**：A8、A9 未开始；准确率结论只来自测试环境约 2.9 小时的数据，真实 30 天以上历史的回测没做；默认参数和晋升阈值要用真实数据定。

**页面性能优化（进行中）**
- **指什么**：处理页面卡顿、响应慢和加载慢，目标是切换模块、查看图表、操作参数时没有明显卡顿，并且不改变业务逻辑。
- **已完成**：静态文件按 gzip 发送并带缓存头（内容哈希的文件缓存一年，页面本身 304 校验）；构建把 naive-ui 和 vue 库拆成独立文件（主脚本 3.08 MB → 2.54 MB）；P11 的 502／504 治理第一部分（诊断页、可配置的超时、读请求时限、翻页深度、复合索引、浏览器报错与重试）。
- **待完成**：①在真浏览器里做性能分析，找出交互卡顿的根因；②图表、卡片墙、模块列表的渲染耗时；③重复请求与重复数据加载的排查；④主脚本仍有 2.5 MB（图标整库内置、中英文语言包同时打包），评估按需加载；⑤改完后在同一环境对比。
- **验证状态**：目前只量了构建产物的大小，没有量过交互耗时。

## 5. 最小闭环与实现顺序

首个闭环选择一个明确 Namespace/Deployment/container 和一个可用 Prometheus 数据源：先采集 RPS/CPU/Memory 并生成真实滚动回测，再展示未来需求与资源/副本建议，最后分别开启准入和 operator 扩缩容执行。不依赖全部高级模型、全部决策来源或全部看板先完成。

下一批按以下顺序实施（功能已齐，缺口是真实环境的验证）：

1. 取得 P04 的输入（首个目标工作负载、指标映射、30 天以上历史、测试环境），用真实数据跑 Collect→Backtest→Evaluate→Recommend，记录各算法的 WAPE、峰值低估和训练耗时，据此决定默认参数与晋升阈值。
2. 在测试集群安装 CRD/RBAC/operator，用 Observe 观察、再用 Auto 在非关键工作负载上演练扩缩容、重启恢复、陈旧决策冻结和 HPA 冲突；通过后才把 forecast.allow_auto_mode 设为 true。
3. 核实目标 Kyverno 版本对 apiCall、header、caBundle 的支持（P02），验证草稿策略与 LimitRange/ResourceQuota 的交互，再开放 admission。
4. 在 PostgreSQL（已完成兼容）和 MySQL（兼容待确认）上验证全部新增迁移和读写；对真实 LDAP 验证 StartTLS 与 AD 的 userAccountControl。
5. 完成 P01～P03 的契约收敛，并把 CRD 的 API group 定为项目域名。

算法首期以统计基线与树模型比较，不先建设大模型服务。第一版 Operator 决策接入顺序建议 Static → PlatformAPI，再追加 Prometheus/Adapter；保留四来源完整需求，每种来源单独验收，不能把两个来源完成写成全部完成。

## 6. 代码接入与交付要求

| 内容 | 复用入口 | 增量约束 |
|---|---|---|
| 管理 API | pkg/apis、pkg/app/server/api、pkg/app/router/router.go | DTO/权限/错误码/分页一致，handler 注入 DAO |
| 数据模型 | pkg/model、pkg/dao/rdb、pkg/migration | 三库兼容、唯一键、索引、版本和显式迁移；保留现有用户数据 |
| 调度与通知 | pkg/job、pkg/job/tasks/registry.go、pkg/notify | 复用幂等/重试/心跳；新训练/预测/回填任务分开注册 |
| UI 与导航 | web/src/views、service/api、typings/api | 公共表格、用户列配置、宽屏 schema 弹窗、中英文；同步后端菜单白名单与种子 |
| 运行生命周期 | pkg/cmd、pkg/config | Platform 复用现有入口；Operator 入口按两模块边界增量接入，不虚构当前已有命令 |
| 指标 | pkg/metrics | 复用 Registry，统一前缀、HELP/TYPE/单位，限制标签基数 |

新业务包、Go 算法包和部署文件的具体路径在 P0 设计时确定，本表只列真实已有位置。root 与 web 是独立 Git 仓库，跨端变更分别检查；未经指令不推送或重写远端。

每个工作包交付对应代码、schema/API、界面/权限（涉及时）、迁移/部署（涉及时）、相关测试及失败回退证据。预测性能结论记录样本、时间范围、horizon、对照模型和运行预算；不能仅凭演示图表完成验收。

## 7. 验收检查点

- 数据：真实历史窗口、单位与聚合层级明确；不伪造单 Pod RPS；保留缺样/重启/OOM 标记。
- 算法：滚动切分不泄漏；未来未知协变量不能作为已知输入；未优于基线不晋升，内存峰值保护单独检查。
- 数据库：兼容状态与验证状态分开记录（第 1.1 节）：PostgreSQL 已完成兼容但没有在本地验证，不写成未兼容，也不写成已验证；SQLite 是本地验证环境。
- 策略：全局 bypass、禁用、固定周期、有效模型、合法 fallback、原始配置顺序可测试；配置变更有操作者与版本。
- 准入：调用失败与数值校验分别覆盖；保留完整原/应用资源；不在同步链路等待模型或 Kafka。
- Operator：按 PredictiveScaler CRD 真实扩缩容、所有权冲突、动态参数失效、冷却/限幅、重启恢复和 Ready 延迟有证据。
- 数据库：新增迁移及核心读写分别在 SQLite、MySQL、PostgreSQL 验证；只测 SQLite 不算三库验收。
- 运维：预测/建议/执行/Ready/指标能关联对账；可旁路、可回滚，敏感数据不入日志。

## 8. 进度维护规则与本轮记录

2026-10-24（多指标优化）：按 [规格](../.agents/skills/requirements/references/multi-metric-forecast-spec.md) 实现「预测扩缩容系统需求优化」：模块管理独立一级菜单（模块列表、指标来源）；动态指标来源（CPU/内存/GPU/请求量/网络/自定义 Prometheus/OOM/JVM，各有优先级、权重、统计方式、阈值，同资源多来源可配合并方式）；固定算法目录 + 创建时直接填参数的算法实例（删除参数模板与输入指标集，旧数据在迁移中转换），新增 hist_percentile、random_forest、knn、naive_bayes、rnn、gru、lstm（纯 Go）；多指标加权综合计算与逐来源计算依据；回放评分（副本/CPU/内存/GPU 准确度、OOM 扣分、完整度）、排名与历史、自动选择与切换滞后；低分/历史不足/预测超时等兜底原因码；最大副本数固定或动态扩展并受独立硬上限；operator 校验硬下限与硬上限，准入回答含 GPU 并全部落库；平台指标增加分数、在用算法、有效上限。验证：go vet/test 全绿（含 pkg/multimetric、scoring、迁移、decision、forecastsvc 多来源/评分/兜底/动态上限用例）、vue-tsc、locales 测试、浏览器验收 multimetric/optimization/platform 三个脚本全部通过（SQLite、模拟 Prometheus）。**未验证**：真实 Prometheus/集群/Kyverno（GPU 准入）、MySQL/PostgreSQL（`rank` 列已改名避开 MySQL 保留字）、真实负载上各算法与评分的准确性；动态上限不做集群容量检查。

每次完成工作包，同时更新第 1 节当前基线和第 4 节对应状态，再追加实际改动/验证/余项。测试通过只针对执行时的代码和环境；未执行项明确标记，不能继承为新功能已通过。

2026-10-23：完成 P0～P6 工作包拆解、依赖与验收设计，记录 Kyverno/独立 Webhook、两模块/旧参考、动态来源/硬边界的待对齐事项。下一执行项为 P0 收敛及 P1 数据源闭环。本轮没有新增预测、准入或控制代码，没有新增模型准确率或集群演练结论。

## 9. 历史记录：平台精简与品牌调整

以下保留早期记录，含当时的目录、数据库及 Git 状态；这些描述不是当前环境复验结果，当前基线以第 1 节为准。

### Platform simplification — 2026-10-23

Scope: Workflow Engine, System Management, Authorization Management, Task Center.
Removed pages, runtime wiring, APIs, collectors, strategies, data models, SDK dependencies
and locale groups for the retired business. Shared framework and UI conventions remain.
Default landing route: workflow_pipelines. The profile route stays hidden.

Existing database cleanup is explicit via --upgrade, with an inventory of retired tables.
Custom generic tasks, settings and permissions remain. No production database is upgraded automatically.
Validation: go test ./... passed; admin typecheck, locale tests and production build
passed. A scratch database initialized from all 131 existing table schemas upgraded
successfully to 49 tables with no retired business tables remaining. Playwright
verified all ten retained pages and the four visible menu roots without page errors;
removed business API endpoints returned 404. Screenshots were inspected.

The backend and existing nested admin Git repositories retain their original
layout. Each contains one main branch and one new initial commit, with old refs
and unreachable objects removed using Git's own history management commands.
No remote rewrite.

Directory cleanup: removed retired CLI, SSL deployment/provider, plugin and browser
exchange-client empty directories, 43 obsolete design/reference/progress documents,
and four retired trading executables. The original database and backups remain.
Recursive removal was rejected by the execution policy, so the remaining nested Git
metadata under refer/coredns_mysql and four old browser-profile cache directories
could not be removed. Source/document files were removed individually and empty
directories were removed without recursion.

Command cleanup: removed both standalone messaging-agent commands and their command
implementations, tests and binary entrypoint. The CLI exposes only all, platform,
server, job, notify and version (plus Cobra help/completion). Internal workflow
delivery adapters remain. The command-list regression test checks the complete
supported command set. Workflow persistence and internal delivery assembly now live
in pkg/app; cmd and pkg/cmd contain no messaging-provider names or dependencies.

Product identity: KubeForecast, focused on Kubernetes resource forecasting,
Pod scaling orchestration and capacity planning. Replaced the product name, SVG
logo, favicon, loading screen, login copy, CLI, Go module namespace, configuration
prefix, request headers, WebSocket protocol and deployment/build identifiers.
The four management modules remain the foundation; forecasting models, cluster
metrics ingestion and automatic Pod scaling are not implemented by this change.
Runtime databases and cryptographic key values are not changed by the rename.
Validation: Go tests, admin type checking, locale tests and production build passed.
Browser checks covered Chinese/English login, a 390px viewport, favicon delivery,
all ten management pages and the shared product title. Screenshots were inspected.

2026-10-23（P1-01 数据源与指标映射）：
- 后端新增：pkg/model（Datasource、MetricMapping，表 datasource、metric_mapping，硬删除，Enabled 不用 GORM default 以免 false 被改写）、pkg/promclient（官方 client_golang 封装，Basic/Bearer、CA、可选跳过校验，不外泄凭据）、pkg/dao/rdb（DatasourceDAO、MetricMappingDAO，删除前检查引用）、pkg/apis/datasource.go、handle_datasource.go、handle_metric_mapping.go；路由 /datasources（含 /options、/:id/test、batch-delete）、/metric-mappings、/metrics/catalog；密码/Token 经现有 EncryptValue 加密保存，DTO 只返回 has_* 标记，留空保持不变，更换地址或凭据会重置检测状态；column meta 注册 datasource_manage、metric_mapping_manage。
- 菜单：新增 datasource 目录及 datasource_connections、datasource_metric-mappings，已加入 IsPlatformRoute 白名单和显式种子；既有菜单测试由 4 个根目录改为 5 个。
- 映射校验：指标与单位固定配对（cpu→cores、memory→bytes、rps→rps、latency→seconds、oom→count）；层级决定必需模板变量；只允许 namespace/workload/service/pod/container/range；步长 15～3600 秒。仅做静态校验，未对真实 Prometheus 执行模板查询。
- 前端（web 独立仓库，未提交）：src/service/api/datasource.ts、src/typings/api/datasource.d.ts、views/datasource/connections 与 metric-mappings 两个页面、中英文文案；elegant-router 因 `sa gen-route` 在当前 node_modules 无法运行，路由文件按生成格式手工补全。
- 验证：go build ./...、go vet ./pkg/...、go test ./pkg/model ./pkg/promclient ./pkg/dao/... ./pkg/app/... ./pkg/migration 通过（SQLite；Prometheus 为 httptest 模拟）。go mod tidy 将 prometheus/common 提升为直接依赖。
- 未完成/未验证：前端 vue-tsc、单元测试、构建和浏览器检查均未执行——web/node_modules 的链接损坏（pnpm 链接无法被 Node 解析，vue-tsc 找不到 @volar/typescript），修复需要重新 pnpm install；MySQL/PostgreSQL 迁移与读写；真实 Prometheus 连接；“可用时间范围”留待 P1-02 通过真实查询得出；权限仅继承 ADMIN 通配，细分读写/凭据编辑权限未做。

2026-10-23（P1～P3 后端）：
- 采集（P1-02/03）：pkg/collector——Render 对变量做白名单校验（拒绝引号、反斜杠、花括号），pod 级映射不允许用于工作负载；Segments 按步长网格分段且不重叠不留洞；Fetch 受点数/并发预算约束，瞬时错误指数退避加抖动并限次，格式错误/多序列结果为永久错误不重试；Analyze 报告缺口、NaN、错位或重复样本、跳变、最新样本延迟；ToInput 只插值不超过 max_fill_steps 的缺口，更长缺口截断训练段，不外推陈旧尾部。promclient.QueryRange 对多序列结果报错，避免混入其他工作负载。
- 存储：metric_series（模块+指标唯一，映射或步长变化时清空旧样本，避免不同查询/分辨率混存）、metric_sample（series_id+ts 主键，upsert 幂等，按 lookback 清理）。
- 算法与回测（P2）：pkg/forecast 六个算法与参数 schema（未知参数、类型、范围、枚举、必填均校验）；pkg/backtest 滚动起点，哨兵值测试证明测试窗口数据不进训练窗口；晋升规则默认最严（WAPE 严格更优且峰值低估不更差），阈值由模块策略显式配置。
- 决策（P3）：pkg/decision 为纯函数；forecastsvc 串联 collect→predict→backtest→recommend；recommendation 为不可变版本并保存各字段来源、被考虑/被拒绝算法及原因、生效固定周期；predictions 只追加。
- 接口：/algorithms、/modules（含 algorithms、overrides、history、collect、predict、backtest、backtests、recommend）、/recommendations、/predictions、/controls/:id/bypass|resume（原因必填，经操作日志中间件审计）。任务：forecast.run（@every 5m）、forecast.backtest（@every 6h）由迁移种子创建，管理员改动不会被覆盖；单个模块配置或数据问题只记录日志，不使整个任务失败重试。
- 验证：go build ./...、go vet ./pkg/...、go test ./... 通过（SQLite；Prometheus 为 httptest/合成数据；Go race 检测器因本环境无 cgo 未运行）。
- 未完成/未验证：前端——模块、绑定、固定周期、历史与缺样、回测、推荐页面均未做，web/node_modules 链接损坏导致无法做类型检查和构建，已有数据源页面同样未验证；真实 Prometheus 与 30 天历史；MySQL/PostgreSQL；GBDT 与 Holt-Winters 在真实数据量下的耗时和准确率；模型产物持久化；预测业务指标（P5）；P02/03/04 仍待收敛。

2026-10-24（P4～P6 与页面，及随后的缺陷修复）：
- 新增：operator（pkg/operator、pkg/cmd/operator、deploy/operator）、准入与 operator 的平台接口（handle_runtime.go）、实测回填/排行榜/指标/审计导出/数据保留、LDAP（pkg/ldapauth、handle_ldap.go、ldaptask）、前端预测四页与 LDAP 页及参数编辑组件、scripts/e2e/forecast.mjs 与模拟 Prometheus、deploy/README.md。
- 浏览器验收（真实 Chromium，全新 SQLite 库，模拟 Prometheus）：17 项检查全部通过且浏览器零错误——菜单与图标、模块与绑定参数编辑、界面创建固定周期、运行流水线、历史图含缺口、回测列表、推荐解释、operator 上报列表、CSV 导出、LDAP 页、数据源页。同一服务上还验证了：开发者凭据只能访问被授权的 operator 路由（其余 403），job 进程按 5 秒调度时 forecast.run/forecast.evaluate 连续成功，/metrics 与 /readyz 输出。
- 验收中发现并修复的缺陷：(1) 模拟 Prometheus 暴露了客户端以 POST 表单发送 query_range，验收用的假服务因此需要读取表单；(2) 前端 CSV 导出把 "/" 与 "/api" 拼成协议相对 URL（//api/...），在生产构建中指向主机 "api"，已改为去掉基础地址的尾部斜杠；(3) 历史页的 30 天窗口在 1 分钟步长下超过点数上限而报错，改为服务端按桶平均并在响应中给出 bucket_seconds，质量仍按全量样本；(4) 采集 Fetch 在上下文已取消时可能因信号量选择随机而继续请求（测试偶发失败），现在入口与每次重试前都检查上下文；(5) 预测/评估/回测/推荐表无保留策略，新增按 DefaultRetention 的清理（预测 30 天，其余 180 天，各模块最新推荐永远保留，且避开 MySQL 不允许自引用子查询的写法）；(6) admission/auto 开关原先只在创建模块时检查，已改为每次回答都检查，关闭即刻停止；(7) 发现重复出现的缺口会使训练段被截断：模块默认 max_fill_steps=3 时，每天一段 30 分钟的监控缺口会让一天周期的季节模型因历史不足被跳过——这是有意的安全规则，已在 e2e 说明和页面提示中写明，需要时调大 max_fill_steps。
- 验证：go build ./...、go vet ./pkg/...、go test ./... 通过（SQLite；LDAP 客户端对本地 TLS 测试服务器；Kubernetes 用 fake client）；前端 vue-tsc、locales 单元测试、生产构建通过；Go race 检测器因无 cgo 未运行。web 仓库的 simple-git-hooks 因依赖重装被安装（pre-commit 会执行 typecheck/lint/fmt）。
- 仍未验证/未做：见本文件开头；另有：同一模块同一指标下同一算法只能绑定一组参数；operator 的 Prometheus/Adapter 决策来源；执行效果评估；web 仓库有用户原有未提交改动，本轮没有提交。

2026-10-24（优化需求拆分）：收到 8 条优化需求（预设与 Demo、算法中心、页面规范、删除工作流与 Telegram、Operator/Metrics 补齐、算法机制说明、模块管理与动态实例数、统一指标体系）。已核对现状并写出交付范围、验收标准和删除影响范围，见 .agents/skills/requirements/references/optimization-acceptance.md。本轮没有改动任何代码；删除类变更等待该文件第 0 节三项确认。

2026-10-24（优化需求落地：M4→M7→M1→M6→M5→M2→M3）：
- 范围与验收：见 [优化验收文档](../.agents/skills/requirements/references/optimization-acceptance.md)。假设 A（Telegram 整体删除）、B（登录日志页此前不存在，现补）、C（退役表仅显式 --upgrade 清理并先打印清单）按文档执行。
- 删除（M4）：pkg/workflow、telegram*、agentauth、message、notify 模板、相关 API/DAO/模型/迁移、前端页面与路由/文案/类型全部用 git rm 删除；仓库内 grep "workflow|工作流|telegram" 只剩迁移里带注释的退役表清单与测试、AGENTS 说明、旧 CHANGELOG 中无关的 GitHub Actions 条目。TelegramBinding 等用户模型字段、用户列表与个人中心 Telegram 项一并移除。
- 新增后端：pkg/preset、pkg/demo、forecastsvc/{demo,catalog,query,replicas,telemetry}.go、pkg/decision/solver.go、pkg/operator/controller/{prometheus,metrics}.go、handle_{preset,algorithm_center,forecast_metrics,login_log}.go、model.AlgorithmTemplate、ForecastModule 的 replica_mode/capacity_mode/pod requests/target_utilization/replicas_mapping_id、MetricMapping.preset_id、LoginAuditLog 的 method/reason/user_agent；CRD 增加 Prometheus 来源，用 controller-gen v0.19.0 重新生成 deepcopy/CRD/RBAC。
- 新增前端：datasource/presets、forecast/{algorithms,metrics}、system/login-log、components/business/replica-explain.vue；重做 forecast/{history,evaluation,recommendations} 与 authorization/ldap；模块页增加副本求解配置与模板选择。
- 验证：go build、go vet、gofmt 干净，go test ./... 全部通过（SQLite；Prometheus/LDAP/Kubernetes 为 httptest、本地 TLS 测试服务器、fake client）；前端 vue-tsc、locales 单元测试、oxfmt、新增文件的 oxlint 通过，生产构建成功。浏览器验收（真实 Chromium，全新 SQLite 库）：optimization.mjs 65/65 项、platform.mjs 全部页面、forecast.mjs（修正两处因页面重做而失效的选择器后）通过且浏览器零错误；--upgrade 在旧库结构副本上实跑，打印并删除 15 张退役表。
- 过程中发现并处理：①web/node_modules 的链接被 Git Bash 改成 Node 不可解析的符号链接，改用 PowerShell 下 pnpm install --offline 重建；②测试夹具的行时间戳来自真实时钟，与夹具时钟不一致会让窗口查询漏行，夹具改为让 GORM NowFunc 跟随夹具时钟；③查询接口在按步长对齐时可能多出一个桶，最小步长按 maxPoints-1 计算。
- 仍未验证/未做：真实 Prometheus（每条预设仍标未验证，至少要有一条 cAdvisor 预设在真实环境返回数据）、真实集群（operator 扩缩容、CRD/RBAC 安装、ServiceMonitor、Prometheus 来源）、Kyverno、MySQL/PostgreSQL（新增 algorithm_template、login_audit_log 新列、查询 SQL 只在 SQLite 上测过）、真实 LDAP StartTLS、估计出的单 Pod 容量与动态实例数对照压测、预测准确率；服务端排序目前只有登录日志；web 与根仓库的 Git 状态未提交。

2026-10-24（预测系统功能与页面重构，规格见 [forecast-redesign-spec.md](../.agents/skills/requirements/references/forecast-redesign-spec.md)）：
- 范围与假设：按规格第 0 节假设 A–E 实施（MACD 以单变量 macd_trend 形态进入；多指标=目标+协变量；LDAP 并入系统参数；JVM/K8s 指标均标未验证）。与规格第 5 节的偏差见规格末尾「实施结果与偏差」。
- 新增后端：pkg/ldapauth/store.go、pkg/forecast/{macd,features}.go、pkg/model/{input_set,ldap}.go、dao/rdb/{input_set,forecast_audit}.go、forecastsvc/{inputs,protect}.go、decision 的 OOM 地板与 jvm_heap 约束、handle_input_set.go；/input-sets、/fallbacks、/backtests，/recommendations、/scaling-decisions、/evaluations 的筛选与排序，模块列表 summary，导出写操作日志。
- 新增前端：forecast/{algorithm-templates,input-sets}、forecast-results/*、forecast-actions/*、monitoring/metrics，共享件 list-search-card / list-table-panel / metric-series-chart / recommendation-explain / ldap-settings-panel；系统参数页的 LDAP 分类；模块页的辅助指标映射、Fallback 与保护块、克隆。
- 验证：go build、go vet、gofmt 干净，go test ./... 全部通过（SQLite；含 decision/floor_test、forecastsvc/protect_test、api 的 input_set / fallback 测试）；前端 vue-tsc、locales 单元测试、oxfmt、生产构建通过。浏览器验收（真实 Chromium，全新 SQLite 库，模拟 Prometheus，scripts/e2e）：redesign.mjs 99 项、forecast.mjs 17 项、optimization.mjs 64 项全部通过且浏览器零错误，platform.mjs 十个页面通过；redesign.mjs 覆盖菜单、各新页面、OOM 地板（模拟源给出 1 次 OOM、堆 95%）出现在快照与说明中、降级记录与恢复、导出下载并进入操作日志、输入指标集界面创建与被引用不可删、模块克隆、LDAP 分类、1440/1024/390 三种宽度无横向溢出。
- 验收中发现并修复：①模拟源的每日缺口吞掉了唯一一次 OOM 事件（OOM 序列不再带缺口）；②历史页对尚未采集的指标返回 400 并在控制台报错，改为 200 + not_collected 并显示空状态；③候选算法判定晋升用的是不含输入指标集的模型版本，带输入集的绑定永远不合格，改为同一版本函数；④执行记录里的推荐版本列不在默认列内，链接移到操作列。
- 仍未验证/未做：真实 Prometheus（新增的 11 条预设与 JVM/OOM/Kubernetes 查询均未在真实环境运行）、真实集群、MySQL/PostgreSQL（新增 input_set、module_run_state、forecast_module 与 recommendation 新列、模块摘要里的 SUM(CASE WHEN) 聚合均只在 SQLite 验证）；手动「生成推荐」不更新模块运行状态，恢复滞后只由定时流水线推进；预测任务超过 2×TTL 未成功按 stale_prediction 记录，未单设 prediction_system_error；前端只有浏览器脚本验收，没有组件单测。

2026-10-25（模块管理与算法管理优化：模块 / 算法目录 / 算法实例 / 绑定关系拆分——**已被下一条取代**，算法实例与绑定关系已移除，其规格文件已删除）：
- 范围：模块只是一个 Kubernetes 工作负载（命名空间 + Deployment/StatefulSet/DaemonSet + 名称，一个工作负载一个模块），不再有容器、Service、指标映射、历史窗口与预测范围；算法实例独立创建、配置、采集、预测、回测、评估、追溯，拥有自己的指标来源，不依赖模块；模块与实例通过绑定关系（优先级、权重、启用）关联。移除“统一资源合并方式”（固定为加权平均）、评分窗口/切换阈值（内部常量）、最短历史、预测超时等含义不清的参数，保留的参数在页面上有说明。
- 后端：pkg/model/{forecast,algorithm_instance,metric_source}.go、dao/rdb/algorithm_instance.go、forecastsvc/{bound,recommend,collect,predict,backtest,evaluate,score,...}.go、handle_{instance,forecast,algorithm_center,runtime}.go、迁移 pkg/migration/forecast_sources.go；预测、回测、评估、历史按 instance_id 存储；定时任务 forecast.run 先实例后模块。
- 前端：模块管理 = 模块列表 + 绑定关系；预测管理 = 算法目录（只读）、算法实例、指标来源（按实例）、算法评分与排名；预测结果页按算法实例选择；监控指标按 scope 选择所有者；旧的 forecast-modules/sources 页面删除。
- 验证：go build、go vet、gofmt 干净，go test ./... 全部通过（SQLite）；前端 vue-tsc、locales 单元测试、oxfmt、生产构建通过（oxlint 仍报 8 条既有文件的问题，非本次引入）；浏览器验收（真实 Chromium，全新 SQLite 库，模拟 Prometheus）：scripts/e2e/modules-instances.mjs 41/41、platform.mjs 全部页面通过。
- 验收中发现并修复：无绑定的实例追溯接口返回 bindings:null，前端追溯弹窗会因此报错，改为空数组并加测试；监控指标查询接口只认 module_id，实例级指标无法查询，改为按指标 scope 接受 instance_id 或 module_id。
- 删除：旧的 scripts/e2e/multimetric.mjs、optimization.mjs（依赖“来源与实例属于模块”的旧接口与页面，由 modules-instances.mjs 取代）；其余历史记录里提到它们的段落描述的是当时的验证，不代表现状。
- 迁移行为：旧库的数据按规格第 6 节转换，旧的按模块归档的历史/预测/回测数据被删除并打印清单、由新实例重新采集；同一工作负载的重复模块被停用并标 DUPLICATE。该转换只在构造的旧库结构副本上测试过，未在真实旧库、MySQL、PostgreSQL 上运行。
- 仍未验证/未做：真实 Prometheus、真实集群（Kyverno 策略已改为按 Deployment/StatefulSet/DaemonSet 推导并传 kind，仍是未在集群验证的参考草案；operator 的 DaemonSet 无副本路径未在集群验证）、MySQL/PostgreSQL。

2026-10-25（算法管理与模块优化，规格见 [module-algorithm-spec.md](../.agents/skills/requirements/references/module-algorithm-spec.md)；**取代**上一条“模块 / 算法实例 / 绑定关系”的设计）：
- 需求：算法统一配置、统一应用于所有模块，不再创建算法实例、不再手动绑定；模块创建后自动关联所有已启用算法，新增或启用算法自动应用到现有模块；算法目录改为算法管理（分页、搜索、编辑，参数带问号提示）；曲线从指标查询页拆成独立页面；授权管理为一级菜单；预测结果与推荐执行页统一模板。
- 后端：新增 `algorithm_config`（每个目录算法一行，系统创建，基线中无必填参数者默认启用）；指标来源、历史窗口、预测周期回到模块；历史序列、预测、回测、评估按 `module_id` 存储；`AlgorithmRun` 只是内存视图；`/algorithms` 分页/搜索/过滤并可 `PUT` 修改设置；移除 `/algorithm-instances`、`/bindings`；一个算法跑不起来只在自己的结果里报错，不影响其他算法与任务。
- 前端：模块管理 = 模块列表 + 指标来源；预测管理 = 算法管理 + 算法评分与排名；监控指标 = 指标目录 + 指标曲线（新独立页）；结果与动作页统一时间窗口选项（6 小时/24 小时/7 天/30 天）、模块选择可搜索、操作列与按钮尺寸；算法编辑页每个参数有含义/计算作用/配置依据提示（`paramHelp` 文案）。
- 菜单：种子每次重置父级，旧库里挂在别处的菜单（含授权管理）回到一级；`forecast_catalog`、`forecast_sources`、`forecast-modules_bindings` 退役，授权由 `menuSuccessors` 带到 `forecast_algorithms` 与 `forecast-modules_sources`，`monitoring_metrics` 的授权带到 `monitoring_curves`。
- 迁移：从实例形态升级时历史按实例归档的数据删除并打印清单，模块取第一个已启用绑定实例的来源与窗口，已启用实例的算法在平台设置里启用并带上参数；`algorithm_instance`、`module_binding` 由退役清理删除；转换只在构造的旧库副本上测过。
- 验证：go build、go vet、gofmt 干净，go test ./... 全部通过（SQLite）；前端 vue-tsc、locales 单元测试、oxfmt、生产构建通过；浏览器验收（真实 Chromium，全新 SQLite 库，模拟 Prometheus）：scripts/e2e/modules-algorithms.mjs 41/41、platform.mjs 全部页面通过。
- 验收中发现并修复：①创建时默认启用的 `seasonal_naive` 缺必填周期参数，使整个模块的回测失败——默认只启用不需要参数的基线，且一个算法回测失败不再中断其他算法；②无参数算法的列表返回缺少 `params`，前端 `row.params.length` 会崩溃，改为总是返回数组；③用 PowerShell 的 Set-Content 改文件把 en-us.ts 的非 ASCII 字符弄成乱码，按 GBK 往返恢复并核对了仅有的 6 处无法往返的行（此后改文件用 Python/Edit，不用 Set-Content）。
- 删除：旧的 scripts/e2e/modules-instances.mjs（上一版）。
- 仍未验证/未做：真实 Prometheus、真实集群（Kyverno 策略仍是参考草案）、MySQL/PostgreSQL；平台级参数按步数计，要求各模块指标映射步长一致（已在页面与规格里说明，未做自动换算）。

2026-10-25（算法框架、Prometheus 指标数据集、数据周期、评分页面，规格见 [algorithm-framework-spec.md](../.agents/skills/requirements/references/algorithm-framework-spec.md)）：
- 算法框架：算法只经 `forecast.Register` 进入注册表（内置算法逐个注册、校验与构造不再有第二处算法名）；新增**公式算法**——管理员给出参数 Schema 与公式，由平台自带的解释器真实执行（无循环/赋值，节点与运算预算，结果非负且有限），保存前在合成序列上试算，编辑公式即换实现版本；算法管理页可新增、编辑、启用/停用、删除自定义算法，编辑器带函数/变量提示、参数 Schema 编辑与试算曲线。不上传代码；新增 Go 实现走同一个注册接口。
- 训练记录：不保存模型权重（每次在历史窗口上重新拟合、固定种子），改为每次运行一条 `forecast_training_run`（窗口、样本数、参数、公式、模型版本、耗时、状态与原因，保留 30 天）和「预测与训练记录」页；同一版本、参数与窗口可复现预测。
- 数据集：指标来源增加换算系数、精度、聚合方式、缺失处理；指标分 CPU/内存/GPU/网络/其他并补充利用率、显存容量、连接数、错误率类型；创建来源时可直接写 PromQL（同时创建映射）；模块采样粒度（5m/15m/1h/1d）把查询点聚合到统一栅格（桶标在结束时刻，不看未来，只留完整桶）；形态变化会重建序列，升级前的序列不被清空。监控指标菜单新增「Prometheus 指标数据集」页（取代模块下的指标来源页），含数据周期弹窗、算法需求、立即采集。
- 周期：模块新增采样粒度、训练窗口长度、最少数据量、执行频率（调度按最近训练记录判断是否到期），保存时校验粒度、历史范围、预测跨度、执行频率与查询步长彼此自洽；`GET /modules/:id/requirements` 按算法当前参数与栅格算出需要的历史并报告是否放得下。页面有 5m/15m/1h/1d/30d 预设与自定义输入。
- 评分页面：拆为算法评分（记录与各部分的准确度/误差/权重/贡献）、当前排名（综合排名 + 指标评分：预测值对比 Prometheus 实际值的每指标误差/准确度/权重与综合）、历史排名（每次评估的排名与曲线）；回测、实测评估、准入决策补充详情弹窗。
- 菜单与迁移：新增 5 个页面；`forecast_scores`、`forecast-modules_sources` 退役并把授权带到新页面；升级测试（上一版结构的库）覆盖新增列默认值、新表与授权。
- 验证：go build、go vet、gofmt 干净，go test ./... 全部通过（SQLite）；前端 vue-tsc、locales 单元测试、oxfmt、生产构建通过；浏览器验收（真实 Chromium，全新 SQLite 库，模拟 Prometheus）：scripts/e2e/modules-algorithms.mjs 92/92、platform.mjs 全部页面通过。
- 验收中发现并修复：①新增页面的默认可见列只有 5 个，数据集页把聚合方式放在第 6 列而不可见，调整列顺序；②数据集页顶部的周期摘要用 NDescriptions 竖排标签挤在一起，且「历史窗口(小时)」下显示「2d」，改为独立标签；③locales 单元测试不允许消息里出现 `{{…}}`，PromQL 示例移到代码里、提示用 `{'{{namespace}}'}` 写法。
- 仍未验证/未做：真实 Prometheus（自定义 PromQL 与新增类型）、真实集群、MySQL/PostgreSQL（新增列与历史排名的分组查询只在 SQLite 跑过）、真实负载上的准确率；浏览器里没有可对比的实测数据（预测目标时间尚未到来），指标评分的数据路径由「预测→推进时钟→采集→评估→评分」的服务测试与接口测试验证；公式算法只读数值/布尔参数；算法需求只报告不足，不自动延长历史范围。

2026-10-25（本地 kubeadm 测试床：operator 扩缩容与 Kyverno 准入，见 deploy/testbed/README.md）：
- operator：在 Docker Desktop 集群上部署，`PredictiveScaler` Auto 模式下按平台决策真实改了 Deployment 副本（8→3、3→9、9→7，受 maxStep 与冷却限制）；压力用 `load-web`（总需求由 ConfigMap 旋钮设定，Pod 均分）模拟。
- 准入：修复两处——`auto` 模式的模块被准入接口拒绝（auto 本应包含 admission）；准入从不返回 limits。模块新增 `limit_cpu_ratio`/`limit_memory_ratio`（0＝不管 limit），接口返回 `limits`；Kyverno 策略重写（一个 Pod 只调一次平台、凭据读自 Secret、平台不可用/无模块/凭据错都放行不报错）并在 Kyverno 1.19.1 上验证：有模块的新 Pod request 与 limit 被改写，无模块的原样，平台宕机时原样。
- 发现的环境问题：本集群的 cAdvisor 序列没有 container 标签，预设里的 `container!=""` 会过滤掉全部数据（测试床映射去掉该过滤）；测试负载最初用的 `date +%s%N` 在该镜像上无效，Pod 一直满载，已改用 /proc/uptime。
- 仍未验证：只改新 Pod（运行中的 Pod 要等滚动）；limits 比例在真实负载上的 OOM 行为；多节点集群、真实 Prometheus 规模；Kyverno 其他版本。


2026-10-26（预测扩缩容系统问题整理：模块/算法/排名/结果/导出/指标/前端规范，规格见 [algorithm-framework-spec.md](../.agents/skills/requirements/references/algorithm-framework-spec.md) 第 8 节）：
- 模块与 CRD：平台本来就不生成 CRD；operator 新增 `--platform-url` 模式（`GET /operator/modules`），直接按模块配置经 scale 子资源调副本，模块新增扩/缩容步长与冷却；模块操作列收为 编辑/数据集/运行/更多（固定在右侧，不再溢出）。Helm/清单/README 补了该模式。
- 算法：新增「基于内置算法」的派生算法（参数随所选算法变化，Naive 无参数、Seasonal Naive 季节周期、EWMA 平滑系数），公式算法保留；`macd_trend` 归入技术指标。
- 排名：当前排名/指标评分/历史排名明细改为排行榜（得分条、各部分准确度、名次变化 `previous_rank`），不再用表格。
- 结果页：趋势对比与指标曲线拆成图表/摘要卡片/分页数据点；训练记录页加运行概览（`/training-runs/summary`）并改名「训练记录」；审计导出改为弹窗。
- 指标：指标目录统一列出数据映射（可新增/编辑/删除）、内置模板、平台导出；映射表单与内置映射库共用，PromQL 可由模板生成并手改。
- 前端：各列表页操作按钮统一（small、编辑 primary ghost、删除 error ghost、居中）。
- 发现并修复：审计导出的帮助文案含 `@`，vue-i18n 编译失败使该页整页空白（已存在的 bug）；locales 测试现在对每条消息跑编译。
- 验证：go build/vet/gofmt 干净，go test 通过（全量并行跑时 api 包编译被内存挤掉，单独 -p 1 通过）；vue-tsc、locales 测试通过，生产构建通过；浏览器 modules-algorithms.mjs 141/141（全新 SQLite 库，模拟 Prometheus；指标评分的排行榜用拦截的 API 应答验证，因为浏览器里没有可对比的实测值）；Docker Desktop 集群上 module 驱动的 operator 真实 2→4、改 max 后 4→3。
- 未验证：Helm chart 未渲染（本机无 helm）；MySQL/PostgreSQL（新列、`PreviousScores` 的 SQL）；运行中 operator 的重启后冷却重新计时；其余旧页（权限/系统/任务中心）只统一了操作按钮，没有迁到新的列表组件。

2026-10-26（问题修复版：列表规范、真实历史、K 线对比、指标查询测试，规格与验收见 [algorithm-framework-spec.md](../.agents/skills/requirements/references/algorithm-framework-spec.md) 第 9 节）：
- 全局：各列表统一 ListSearchCard + ListTablePanel（排名用 RankList），复选框与批量操作（模块/算法启用停用删除，记录类批量删除，排名/历史类导出所选），起止时间选择器替代“最近 N 小时”，三位小数与单位换算（`utils/format.ts`），操作列统一；模块列表删除“运行”，数据集/克隆/固定周期/旁路收进“数据集”按钮与“更多”。
- 模块：最小/最大/默认及故障回退副本数与恢复周期在同一个“副本”配置段，“安全边界”不再有副本上下限。
- 算法：列表复选框、批量与删除；详情显示实际保存的参数值，并按模块列出关联的数据集（含 PromQL）、评分与各指标表现。
- 排名：当前排名的综合结果与标准指标排名是两个独立的、可滚动分页勾选的列表，覆盖所有已启用且有结果的算法；历史排名有复选框、导出所选与起止时间。
- 历史数据：改名“历史数据”；新增 `GET /modules/:id/compare`，实际值与实际副本数在请求时从 Prometheus 查询（含模块创建前的历史），只有整个区间没有样本才判定缺失；K 线、多算法预测对比、预测副本数、逐时间点提示（9.2 数据口径与时间对齐）。趋势对比同一组件，删除预测摘要；指标曲线改为真实 Prometheus K 线，删除序列摘要。
- 回测/实测/训练：起止时间、复选框与批量删除（`POST /records/batch-delete`）；实测详情可选精度/WAPE/MAE/RMSE/偏差/峰值低估/覆盖率并说明计算；训练记录增加数据集列与命中率及状态含义，统计全部来自训练记录。
- 准入记录：补 limits、模式、算法、工作负载类型（新列），详情给出请求值的前后变化。
- Metrics 数据集：改名；新增 `POST /metric-queries/test` 与查询测试弹窗（模板校验、Prometheus 语法/执行错误、曲线预览、单位/精度/换算），新增自定义 PromQL 必须先测试；指标目录支持批量删除映射与测试查询。
- 发现并修复：SQLite 以文本存时间且带各自偏移，起止时间筛选在跨时区时比较错误（结束时间筛不出刚产生的记录）——SQLite 统一以 UTC 写入，筛选边界转 UTC。
- 验证：go build/vet/gofmt，go test -p 1 ./... 全部通过（pkg/app/server/api 新增 compare、批量、查询测试用例）；vue-tsc、lint（0 错误）、locales 编译测试；浏览器 e2e `modules-algorithms.mjs`（全新 SQLite 库 + 模拟 Prometheus）168/168。指标评分排行榜的有数据路径用拦截的 API 应答验证。
- 未验证/未做：真实 Prometheus 上的 K 线对比与查询测试（只在模拟 Prometheus 上跑）；MySQL/PostgreSQL（新增列与 SQL）；SQLite 中旧行仍是本地时区偏移，旧数据上的起止筛选在跨时区时可能不准，新写入的行是 UTC；资源推荐快照与降级回退按要求未改，仍用原来的“最近 N 小时”筛选。

2026-10-26（问题修复 R3：真实数据链路、合并排名、算法覆盖、记录链路，规格与验收见 [algorithm-framework-spec.md](../.agents/skills/requirements/references/algorithm-framework-spec.md) 第 10 节）：
- 根因（在用户真实库的副本上复现）：① SQLite 旧行带 `+08:00`，起止时间筛选按文本比较把它们全部筛掉——回测 537、扩缩容 122、实测评估 5662 行都在库里，页面是空的；新增迁移 `normalizeSQLiteTimes` 把所有 datetime 列重写为 UTC。② 评分回放没有可用窗口时仍存一行 0 分并按名称排名（库里 435 行评分有 355 行是这种）：现在不产生评分行，排名查询只读 `windows > 0`。③ random_forest 启用时没有必填参数 `lags`，715 次训练全部失败：启用（单个与批量）前按参数 schema 校验。④ 准入记录为 0：系统设置 `forecast.allow_admission_mode=false` 时旧代码在查模块之前就拒绝、不落记录；现在先查模块，拒绝也记录。⑤ 历史数据「两个列表没有数据却有大量分页」：容器 `h-460px` 在可滚动页面里被 flex 压缩到只剩表头与分页，容器改 `flex-shrink-0`，`ListTablePanel` 对空列表不显示分页。
- 全部已启用算法都出现：`compare` 的 `statuses`、排行榜的 `status/reason`、指标评分的 `unranked`、排名的 `status/reason`；状态取自训练记录（ready / skipped / failed / not_run / no_result）。真实库副本上 10 个已启用算法：排行榜 7 个有名次，3 个（holt_winters、knn 跳过：历史质量不足；random_forest 失败：缺 lags）列出原因。
- 页面：当前排名与历史排名与两个独立列表合为一页「排名」（时间范围区分当前与历史，可打开某次评估，历史评估列表服务端分页）；删除 `ranking-history` 页与菜单；历史数据 = 真实历史 + 预测记录，趋势对比 = 各算法预测对实际 + 误差汇总 + 逐点误差；训练记录概览只留四个数，成功/跳过/失败与原因在详情里；新增「算法运行情况」页（每算法运行次数/成败/命中率/平均耗时/最近一次/常见原因，来自训练记录）；删除审计导出（接口、页面、菜单、权限 `forecast:audit:export`，迁移清理已有授权，操作日志不再特判）；图表工具栏与图例分行、范围滑块 44px、图高 480–500；下拉滚动条留槽；Logo 换为 `site/assets/favicon.svg`；模块编辑页新增「指标预览」，用与 Metrics 数据集页相同的 `PromqlTester`。
- 验证：`go vet`、`gofmt`、`go test -p 1 ./...`（43 个包全部通过，新增时间迁移、状态/启用校验、准入拒绝记录用例）；`vue-tsc`、lint（0 错误）、locales 编译测试；浏览器 e2e `modules-algorithms.mjs`（全新 SQLite + 模拟 Prometheus）177/177。另在真实库副本（`target/ui-real`，端口 20141，不动 20001 的实例）上逐页核对：回测、扩缩容执行、历史排名、10 个算法的状态都有数据或明确原因；对副本发一次准入请求，确认记录落库并在准入记录页显示（该行只在副本里）。
- 未验证/未做：真实 Kyverno 调用准入接口（用户环境里没有请求到达平台，也没有部署验证）；真实 Prometheus 的 K 线对比与查询测试；MySQL/PostgreSQL（时间迁移只对 SQLite，新 SQL 只在 SQLite 跑过）；用户库里已存在的 355 行 0 窗口评分仍在「算法评分」记录页里（该页按要求不改），只是不再进入排名；`forecast-results_algorithm-runs` 菜单对已有自定义角色不会自动授权，需要在授权管理里加；用户的 20001 实例需要用新二进制并执行 `--migration` 才会有时间迁移与菜单变更。

2026-10-27（问题修复 R4：排名页分页、历史数据与趋势合并、训练数据，规格见 [algorithm-framework-spec.md](../.agents/skills/requirements/references/algorithm-framework-spec.md) 第 11 节）：
- 排名页分页不可用的根因：卡片内 `NSpin` 无高度，列表撑到 1122px，分页条被 `overflow: hidden` 裁在卡片外（浏览器探针量得分页条 y=1294，视口 900）。`RankList` 改为列布局并约束高度；排名页拆成当前排名 / 按指标排名 / 历史变化三个标签，一次一个视图。
- 历史数据与预测趋势对比是同一个组件同一个接口，合并为「历史数据」（曲线、各算法误差、预测记录、数据缺口四个视图）；删除趋势对比页、路由、菜单（迁移 `forecast-results_trends` → 历史数据）。
- 新增 `GET /training-runs/{id}/data` 与训练记录详情的「训练数据」标签：该次训练读取的窗口样本与它写出的预测。
- 验证：见下一条的实测结果。

2026-10-27（问题修复 R5：去掉所有标签页，预测领先于实际）：
- 用户多次要求不要标签页，R4 仍用了分段标签（排名页 3 个、历史数据 4 个、训练记录详情 2 个）——违反已有约束，现已全部去掉，并把规则写成硬约束进 `constraint/frontend.md`。排名页改为一个列表（「评估时间」筛选选历史评估，指标排名在详情里）；历史数据页改为一个图表 + 一个预测记录列表；训练记录详情纵向排列运行信息与训练数据。
- 图表增加「现在」竖线与「预测（尚未发生）」着色区，默认窗口最近 3 小时再向后一个预测时长，让预测领先于实际值。
- 验证见本轮最终报告。

2026-10-27（问题修复 R6：全局界面规范、模块/记录/系统/用户整理，规格见 [algorithm-framework-spec.md](../.agents/skills/requirements/references/algorithm-framework-spec.md) 第 13 节：优先级、页面名称、删除后的数据处理、验收标准）：
- 已实现：Logo 亮暗两版；统一的 Kibana 风格时间组件（相对窗口/固定范围，每页一个）；关键列独立复制图标；评分类列与表单字段的“?”说明（`help-title.ts`、`help-label.vue`，文案在 `page.formHelp.*`）；Naive 默认“请输入/请选择”全局置空并给搜索条件补字段名；模式与状态名称中文化；模块页去掉固定周期、数据集入口与底部指标块，改为按需「指标预览」；数据集页去掉周期/算法需求/采集行；删除滚动回测、运行概况、指标目录页（菜单随迁移退役）；资源推荐只列最新版（每模块保留 20 版）；「扩缩容记录」与准入记录各保留 30 天；历史数据去掉概览，图表按 Grafana 风格重写，预测在前，线条类型下拉；训练一直“跳过”的根因是 `window_steps` 截断训练历史，已修；用户有本地/LDAP 类型、联系方式 EAV（`user_contact`，可存任意类型，首个邮箱/电话镜像回旧列）、角色与用户批量启用/停用/删除；集群接入凭据有用途与复制；个人中心去掉标签页，联系方式改为同一套 EAV。
- 本轮顺带发现并修复的既有缺陷：SQLite 连接池只有 1 个连接，casbin 的 `Enforcer.SavePolicy` 在事务内再走连接池，创建/修改用户或角色会永久卡住整个服务；`SyncPolicies` 改为事务内重写 `casbin_rule`。预测列表同一秒内排序不稳（新旧两次运行的预测值顺序不定），排序末位改为 `id DESC`。
- 验证（本轮最终代码）：`go vet`、`gofmt`、`go test -p 1 -count=1 ./...` 全部通过；web `vue-tsc`、`oxlint`、`oxfmt --check`、locales 单测（4 项）、`vite build` 通过；全新 SQLite + 假 Prometheus 上 `scripts/e2e/modules-algorithms.mjs` 201/201；逐页清扫脚本（占位文案、英文单词、标签页）无遗留。e2e 需要 `fake-prometheus.mjs` 的每日空洞离当前时间远一点：在回看窗口内会让连续历史低于 80% 而被正确拒绝，用 `HOLE_MINUTE` 调整。
- 未完成或只做了一部分：中文化与搜索框宽度按清扫脚本和抽查页面为准，未做逐像素审计；性能只统计了请求次数并去掉重复请求，没有大数据量渲染实测；指标目录的有效功能只并入了数据集表单；任务定义里的两个轮询周期字段当前调度器没有读取（说明已写进“?”提示）；用户中心的密码/OTP 表单没有逐项“?”；Kyverno 策略未在集群安装；平台 20001 需重新编译并执行 `--migration` 后才生效；自定义角色不会自动获得 `forecast-results_algorithm-runs` 菜单。

2026-10-27（问题修复 R7：固定周期、统一预测/实际表述、查询单一入口、启用/禁用，规格见 [algorithm-framework-spec.md](../.agents/skills/requirements/references/algorithm-framework-spec.md) 第 14 节：优先级、固定周期冲突规则、决策可追溯、验收标准）：
- 固定周期恢复为模块表单里的分区（`period-editor.vue`）：名称、启用/禁用、起止时间、固定副本/CPU/内存、优先级，随模块保存（新增、更新、删除）；后端决策一直是“旁路 > 固定周期 > 算法 > 兜底 > 原值”，本轮加了服务级测试（窗口内固定、窗口后恢复、禁用不生效）。每周重复的周期只列出、不改动。
- 决策详情新增 `periods`（每个周期是否启用/生效）与 `sources`（数据源、查询、层级、单位、步长、统计、取值依据），解释弹窗按“字段 → 生效顺序一句话 → 固定周期 → 指标来源 → 计算过程”展示。
- 模块：行内正好四个按钮（编辑、删除、克隆、旁路/解除旁路），去掉“更多”；表单新增“参与计算的指标”分区（逐条启用/禁用、预览，查询在数据集页添加）；指标预览打开即执行。
- 数据集：只有“直接写查询”一种模式，“执行查询”在同一表单内显示结果，删除“自定义/选择映射”二选一和第二个对话框；可套用内置模板（只填充表单）；编辑时查询不变则保持原映射，改了则写新映射并在无人使用时删除旧映射（`PUT /modules/:id/sources/:sid` 新增 `custom`）；删除“指标映射”页和菜单（授权迁到 Metrics 数据集），模板页只读。
- 历史数据：算法选择与状态标签条并入图表图例（名称 · 最新预测值 · WAPE，点击显示/隐藏，无预测的灰显并提示原因），预测线画在实际线之上。
- 启用/禁用统一用 `status-select.vue`，用词统一为“启用/禁用”（原有“停用”全部替换）；集群接入凭据列名改为 Access Key（AK）/ Secret Key（SK，已隐藏），页内说明它不是 Kubernetes Secret 也不是盐值；LDAP 认证配置成为系统参数页的按钮（带启用/禁用状态）+ 抽屉；操作列宽按按钮数量收紧。
- 顺带修复：SQLite 连接池只有 1 个连接时，casbin `SavePolicy` 会让用户/角色创建永久卡住；登录不再读联系方式表（未迁移的库也能登录）。
- 验证：`go vet`、`gofmt`、`go test -p 1 -count=1 ./...` 通过；web `vue-tsc`、`oxlint`、`oxfmt`、locales 单测、`vite build` 通过；全新 SQLite + 假 Prometheus 的 e2e（含在模块表单里真实添加固定周期并用接口核对、窗口内/禁用后的推荐来源）。
- 未完成或只做了一部分：操作列里按钮已按数量收紧，但表格会把总宽度按比例拉伸，列宽仍比按钮宽约 90px（没找到不影响其它列的办法）；图例里的文字只能靠截图核对（ECharts 画在 canvas 上，e2e 读不到）；指标映射页已删但 `metric_mapping` 表、接口和模板页保留；固定周期只在界面里支持绝对时间段；新建模块时还不能在表单里直接绑定指标（保存后到数据集页添加，表单里已写明）；用户中心密码/OTP 表单没有逐项“?”；你的 20001 实例需要重新编译并执行 `--migration`。

2026-10-27（问题修复 R8：指标模板、状态标签、时间选择器、操作列，规格见 [algorithm-framework-spec.md](../.agents/skills/requirements/references/algorithm-framework-spec.md) 第 15 节）：
- 指标模板：恢复「指标模板」页（菜单 `datasource_metric-mappings`，表 `metric_mapping`，名字不再叫“映射”）：写一次 PromQL（带 `{{namespace}}`、`{{workload}}` 变量），可套用内置模板，表单里选一个模块就把变量换成该模块的参数并执行，结果在同一表单里显示；模块表单的“参与计算的指标”改成和固定周期一样的动态多行（模板 + 权重 + 启用/禁用 + 预览），保存时增删改对应的模块指标；数据集页只选模板、设作用，不再写查询。模块里不再内置任何指标。删除被模块指标使用的模板返回 409（此前会留下指向不存在模板的指标，已补 DAO `UsedBy` 与测试）。
- 列表里的启用/禁用改为状态标签（算法列表原来的选择框已去掉），状态改在编辑表单或批量菜单里。
- 时间选择器：触发按钮改为普通按钮样式（背景/边框随亮暗主题，高度与同行一致），历史数据、当前排名、曲线三页把它移到筛选区最后；e2e 检查每页它都是最后一个字段、只有一个。
- 操作列：表格多出的宽度改由最宽的文字列吸收，操作列只占按钮宽度（数据源、模块、集群凭据、指标模板实测列宽与按钮宽度之差 ≤ 60px）。模块表单里“参与计算的指标”与“固定周期”之间加了分隔线和间距。
- 另外：operator 已用新凭据重新部署并确认可用（镜像改用数字用户 `10001`，`runAsNonRoot` 才能通过；`forecast-test/kubeforecast-platform` 的 Secret 已换成新的 AK:SK，四个 PredictiveScaler 都是 Ready，决策有效）。
- 验证：`go vet`、`gofmt`、`go test -p 1 -count=1 ./...`；web `vue-tsc`、`oxlint`、`oxfmt`、locales 单测、`vite build`；全新 SQLite + 假 Prometheus 的 e2e（含模块表单里添加指标模板并核对权重、指标模板页新增并在表单内测试、时间选择器位置与主题、算法状态标签、操作列宽度）。
- 未完成或只做了一部分：历史数据页按要求没动；暗色主题下时间选择器只用截图核对（亮色由 e2e 检查）；`metric_mapping` 的 API 路径仍叫 `/metric-mappings`（只改了界面和文案名）；新建模块时可以直接在表单里添加指标模板（保存模块后一并写入），但预览要等保存后才能按该模块的参数渲染；你的 20001 平台要重新编译并 `--migration` 才会有“指标模板”菜单。

2026-10-28（问题修复 R9：LDAP 回到系统参数列表、行内按钮、时长输入）：
- 模块保存报 `cannot unmarshal number 0.1666…`：时长输入组件在“分钟”字段里仍提供秒单位，选 10 秒发出小数。现在单位只提供不小于字段单位的选项，发出的值一律取整。
- LDAP：删除抽屉和单独表单（`ldap-settings-panel.vue`），`ldap.*` 作为普通系统参数出现在列表（分类“LDAP 认证”），逐项编辑；`ldap.bind_password`、`ldap.ca_cert` 列表只显示遮盖，回传遮盖表示不改。保存时按整体校验：未启用时只检查各项格式，启用时校验完整并连通目录，失败不保存。迁移 `EnsureDefaultConfigs` 写入默认的 ldap.* 行（默认关闭）。`/ldap/settings`、`/ldap/test`、`/ldap/sync` 接口保留，页面不再使用测试与同步按钮（启用时自动检查连接，同步仍由每小时任务执行）。测试：`TestLDAPParametersAreEditedLikeAnyOtherSystemParameter`。
- 行内操作按钮统一 `tiny`，主题同任务列表：编辑实心 primary，启用/禁用/重置 warning/success ghost，删除 error ghost。技能 `constraint/frontend.md`（两侧）已更新。
- 验证：`go test ./pkg/...` 通过；eslint 对改动文件无错误（顺带清掉 compare-view、数据集页的未使用变量）；oxfmt 已格式化。`vue-tsc` 仍有 2 个旧错误（`forecast.d.ts` 的 `CombineMode` 未定义、`naive-ui.d.ts` 的 `SelectBaseOption`），不是本次改动，尚未处理，会挡住预提交的 typecheck。浏览器 e2e 未重跑（脚本里旧的 LDAP 抽屉检查已改成列表检查）。

2026-10-28（算法评审与改进计划，P7）：评审 `pkg/forecast`（Naive、SeasonalNaive、EWMA、Holt-Winters、岭回归、KNN、随机森林、MACD、百分位）、`pkg/backtest`、`forecastsvc/backtest.go`；GBDT、神经网络、朴素贝叶斯、公式算法只看了注释与参数。发现 9 项（递归多步收敛、WAPE 对低估不敏感、回测起点少、候选与基线起点可能不同、KNN 重复计数等），选型取舍与工作包 A0～A8 写入 [improvement-plan.md](../.agents/skills/algorithm-library/references/improvement-plan.md)，并在 algorithm-library、model-evaluation 技能里加了指引（两侧已同步）。**本轮没有改任何代码**，没有跑回测，所以文中的“业界依据”不是本项目结论；A0 会用测试平台数据给出第一份实测基线。下一步：A0 → A1 → A2。

2026-10-28（P7 A0/A1/A2：实测基线、回测公平、低估敏感评分）：
- **A0**：新增 `scripts/baseline`（`go run ./scripts/baseline -db <库>`，在数据库副本上跑平台自己的回测路径并输出 markdown 表，不碰原库）。在测试平台数据（load-api、load-batch 各 CPU/内存，约 2.9 小时、步长 60 秒、视野 10 步；load-web 只有 6 分钟历史多数被跳过，load-cache 快照时数据过期未计入）上用同一份快照对比旧、新代码，结果和读数注意事项见 [baseline-a0.md](../.agents/skills/algorithm-library/references/baseline-a0.md)。
- **A1**：`backtest.Origins` 与 `Config.Spread/SeasonSteps/Origins`：起点铺开在整段历史上、避开日周期整数倍，默认起点 5→10；`forecastsvc.compareWithBaselines`：候选与每个基线在共同起点上比较（候选需要时在基线的窗口上重跑），须胜过所有可用基线，共同窗口少于 3 个的基线不用；`Evaluate` 拒绝点数/起点数不同的比较；`forecast.MinSamplesFor` 修了 KNN 在铺开起点上因视野不足整体被跳过。
- **A2**：回测结果新增 `bias`、`risk_wape`、`under_weight`（低估按 3 倍计）；晋升多一条“低估加权误差不得更差”（沿用 PeakTolerance，旧结果不比较）；实测排行榜按 RiskWAPE 排名（由已存的 WAPE/MAE/偏差还原，无需迁移），WAPE 并列显示；排行榜新增「低估加权误差」列（默认可见、有说明、中英文），回测详情新增「低估加权误差」「评分窗口」卡片。模块评分（回放准确度）未改。
- **同时处理的界面项**：行内按钮 tiny 后，e2e 量出操作列过宽，已按按钮数收窄各页操作列宽，并把表格组件操作列的最小宽度 120→72。
- **验证**：`go vet ./...`、`go test ./pkg/...` 通过（新增 `pkg/backtest/shared_origins_test.go`、`pkg/forecastsvc/shared_windows_test.go`、排行榜排名测试）；浏览器 e2e `scripts/e2e/modules-algorithms.mjs` 全新 SQLite 库上 242/242 通过（新增：回测结果带低估加权误差与权重、候选与基线点数/起点数相同、排行榜出现「低估加权误差」、行内按钮 tiny）；eslint 对改动文件无错误。`vue-tsc` 仍有 2 个旧错误（`CombineMode`、`SelectBaseOption`），不是本轮改动，未处理。
- **在这份数据上的结果**：66 个结果里 12 个晋升状态变化（晋升 20→22），原因是起点与窗口变化（A1）；A2 的低估规则没有成为任何一次拒绝的原因；CPU 上新版没有非基线算法被晋升（naive 最好），内存上多数算法胜过 naive。**这是 2.9 小时合成负载上的结果，不能当算法优劣或生产准确率结论。**
- **余项/已知后果**：旧回测记录与新记录的 WAPE 因窗口不同不可直接比较，已存的晋升要重跑回测才按新规则更新；运行中的平台（20001）需用新二进制重启才有这些变化，没有动用户的实例；昨日同一时刻基线在不足一天的历史上不参与比较；下一步 A3（保形分位数）、A4（Holt-Winters 补强与 Theta）。

2026-10-28（P7 A4/A3：Holt-Winters 补强与 Theta、保形分位数）：
- **A4**：`HoltWinters` 增加 `seasonal_mode`（additive/multiplicative；乘性要求历史严格大于 0，触到 0 的序列被拒绝而不是悄悄改成加性）、`damping_phi`（0.8–1）、`non_negative`（默认开，预测不低于 0）；非季节趋势初值改用前 10 点的最小二乘斜率；`ImplVersion` 升到 2，所以旧的 Holt-Winters 晋升会失效（预期，需重跑回测）。新增 `Theta`（SES 加斜率一半的漂移，自动选 alpha，可选季节分解，预测不低于 0），注册在算法目录，默认不启用。新参数在默认值时不进规范化存储，旧设置与版本签名不变。
- **A3**：`forecast.Conformal` 包装任意模型：用历史里几个更早的截止点测它自己的误差，按预测步取 ceil((K+1)·level) 位的误差加到预测上。做成**每个非基线算法的参数** `quantile_level`（0=点预测，默认）和 `calibration_windows`（默认 8），沿用算法管理与模型版本机制（和计划里“模块参数”不同，已在改进计划里说明）；`forecast.Quantiled` 让回测按该分位算 pinball 与覆盖率、预测按 level×1000 存；分位预测的晋升改走分位规则（`backtest.evaluateQuantile`：覆盖率不低于 level−0.1、pinball 胜过同分位下的基线、峰值低估不更差），基线也按候选的分位评分。
- **测试与证据**：新增 `pkg/forecast/theta_hw_conformal_test.go`（乘性季节随水平增长、拒绝触零历史、非负、阻尼、初值、参数不影响旧存储；Theta 的常数/直线/公式/季节形状；保形覆盖率在合成噪声上约 0.9±0.06、无泄漏与确定性、历史不足、顺序统计量、基线不提供分位参数）、回测包的分位晋升测试、`TestAQuantileForecastIsStoredAndScoredAtItsLevel`（服务层端到端：存 900‰、按 0.9 评分）。`go vet ./...`、`go test ./pkg/...` 通过；浏览器 e2e 在全新 SQLite 库上 247/247 通过（新增：Theta 在目录里、Holt-Winters 新参数、每个非基线算法有分位参数而基线没有、分位低于 0.5 被拒、算法编辑页出现 quantile_level/calibration_windows 并截图）。
- **在测试平台数据上的读数**（同一份 2.9 小时快照，详见 [baseline-a0.md](../.agents/skills/algorithm-library/references/baseline-a0.md) 的“A3/A4 补充”）：Theta 的低估加权误差 6 个来源平均最低（0.260 对 random_forest 0.269、naive 0.326），差距很小，不足以排出先后；P90 线覆盖率从约 0.5–0.65 升到 0.83–0.89（略低于名义 0.9），WAPE 变成两倍多（故意偏高），6 个来源里 5～6 个按分位规则被晋升。**这是 2.9 小时合成负载上的结果，不是生产结论；要不要把某个算法设成 P90 取决于业务对“扛不住”和“浪费”的权衡，没有替用户决定，默认仍是点预测。**
- `scripts/baseline` 新增 `-enable`、`-set 算法={JSON}`，并把时钟固定在副本里最新样本之后（旧快照也能测）。
- **余项/已知后果**：乘性季节没有在真实日周期数据上验证（快照只有 2.9 小时，装不下一个日周期）；Conformal 每个窗口多跑一次预测，慢算法（GBDT、神经网络）要放宽训练时间预算；校准只用 8 个窗口时覆盖率偏低一些；运行中的平台需用新二进制重启；所有改动未提交。下一步 A6（KNN 修正）、A5（直接多步）。

2026-10-28（P7 A5：直接多步）：
- 岭回归 AR 与 GBDT 增加 `multi_step`（recursive 默认｜direct）和 `direct_anchors`（默认 8）。direct：每个锚点步长各训练一个模型，特征是起点之前的已观测值（含协变量），目标是起点之后第 h 步，日历特征取目标时刻，不把自己的预测当输入；锚点均匀取点、中间线性插值；第 1 步与递归相同。`featureSpec.trainingDirect`、`directSteps`、`interpolateSteps`；拟合抽成 `fitRidge`、`GBDT.fit`，递归路径行为不变。参数在默认值时不进规范化存储，旧设置与模型版本不变。
- 历史要求加上 horizon−1：新增 `forecast.HorizonMinimum`/`MinSamplesFor` 的实现（岭回归、GBDT），回测起点与「模块数据需求」页都按它算（顺带让 KNN、保形分位数的需求显示也包含视野）。
- 测试：`pkg/forecast/direct_test.go`（锚点与插值、h=1 的训练矩阵与原矩阵相同且 h>1 向前看、第 1 步与递归相同且确定、噪声正弦上 40 步误差直接比递归低 10% 以上、历史要求、参数不影响旧存储）；`go vet ./...`、`go test ./pkg/...` 通过；浏览器 e2e 新增两项检查（岭回归与 GBDT 有 multi_step，ewma 没有；未知模式被拒）。
- **在测试平台数据上的读数**（见 baseline-a0.md「A5 补充」）：10 步视野下直接与递归没有明显胜负（GBDT WAPE 0.143→0.144、低估加权 0.288→0.257；岭回归 0.146→0.154）；长视野（40 步）的噪声正弦合成测试里直接比递归误差低约 22%（岭回归）和 37%（GBDT）。因此直接多步是选项，默认仍递归，预测视野长时再试。**2.9 小时合成负载，不是生产结论。**
- 余项：直接多步的训练成本约为锚点数倍，慢模型要放宽训练时间预算；随机森林、朴素贝叶斯、神经网络没有直接多步；运行中的平台需用新二进制重启；所有改动未提交。下一步 A6（KNN 互斥区）、A7（MSTL）、A8（全局模型设计）。

2026-10-28（问题修复 R10：历史曲线、数据源并发、算法管理、时间选择器与表格、资源与副本职责、推荐快照、降级与回退；规格见 [algorithm-framework-spec.md](../.agents/skills/requirements/references/algorithm-framework-spec.md) 第 16 节）：
- **预测断点（先查真实库）**：在测试平台库上量出两个原因。load-web 的视野只有 1 分钟而预测任务每 5 分钟一次，每次只预测一步，目标时间每 5 分钟才有一个；其余模块的断点是平台没运行的几个小时。修复：`AlgorithmRun.CoverMinutes()`（视野不短于运行间隔，默认 5 分钟任务周期，预测/回测/数据需求都用）；`PredictionDAO.ForCompare` 在库里取每个目标时间最新的点预测（原来读全部重叠运行再截 30 万行，长窗口会从新的一端截掉）；图上断开处线也断开并标出每个算法的中断处数，稀疏的点显示圆点。
- **图表**：折线图自带刷新按钮（历史数据与指标曲线），图例只写名字并自动换行（不滚动、不分页、细节在悬浮提示），序列顺序预测在前、实际在后（`data-series` 给 e2e 核对）。
- **数据源并发**：去掉固定上限 16（前端 `:max`、后端校验都去掉，只要求 ≥ 1），采集不会同时发起比分段数更多的请求；测试覆盖 64、500、负数、更新到 40。
- **算法管理**：列表与详情新增 `runtime`（未启用/参数无效/等待首次预测/运行中/已跳过/运行失败），「运行状态」列写明；检查结果：注册、加载、启用的校验原本就有，缺的是「启用后要等下一个预测周期才第一次运行」没有说，现在页面写出来；「算法运行情况」算法列宽 170 → 130。
- **时间选择器与表格**：所有时间筛选加「最近 3 小时」「最近 12 小时」；`ExpandableDataTable` 改为内容列同比例放大（最多 1.35 倍）、余下留在右侧，不再把多出的宽度倒进一个列，操作列最小宽度 120 → 72，各页模块/算法/数据集列统一 130；`scripts/e2e/table-fit.mjs` 量出「列宽 − 内容宽」：留白超过 150px 的列从 32 个降到 6 个（剩下的是内容本来就空的列）。
- **资源与副本职责**：operator 决策接口只回副本；Pod CPU/内存规格（`forecastsvc/resourcespec.go`）取整（CPU 10m/50m，内存 10Mi/64Mi 并向上）、生效后保持（变化不超过 `forecast.resource_change_ratio`=20% 不改，降低等 `forecast.resource_hold_hours`=24 小时，增加/固定周期/旁路/OOM 立即生效）、带规格版本；这两个参数在系统参数里新增「预测与资源」分类。单位展示：420m、1.5 核、320Mi、2Gi。
- **资源推荐与推荐快照**：「资源推荐」页 = 各模块当前推荐；新菜单「推荐快照」= 历史：第一个、每个变化、至少每小时一个（`recommendation.snapshot`），状态 待执行/已执行/执行失败/已过期（以及仅建议），由 operator 执行报告与准入记录得出；保留 = 最近 20 条推荐 + 每个模块最多 `forecast.snapshot_max_per_module`（200）个快照，最新的永远保留；升级补记快照，拥有旧页面权限的角色自动获得新菜单。接口 `GET /snapshots`、`/snapshots/:id`；扩缩容记录的结果名统一。
- **降级与回退**：重新定义并分开（降级 = 改用安全配置，回退 = 变更没落地、保持此前有效配置；平台没有「撤销已应用的变更」的机制，不说成有）；`GET /fallbacks` 新增 `kind`，记录有触发原因、原配置、目标配置、实际执行结果、发生时间、是否进行中；降级按事件（从第一个降级快照到下一个正常快照）合并，不再每个周期一行；页面默认可见五列恰好是这五项。
- **验证**：`go vet ./...`、`go test ./pkg/...` 通过（新增 `for_compare_test`、`coverage_test`、`resourcespec_test`、`snapshot_test`、`handle_snapshot_test`、降级与回退测试、数据源并发测试、算法运行状态测试、菜单拆分迁移测试）；web `pnpm run typecheck`（已无报错，顺带修了 `CombineMode`）、eslint、oxfmt、单测通过；浏览器 e2e 在全新 SQLite 库上 273/273 通过（含 R10 的 21 项：数据源并发、历史页刷新并真的重读、图例预测在前、时间快捷项、算法运行状态、取整与规格版本不变、快照只含快照且有状态、快照可打开、降级与回退五项、新菜单）。
- **未验证/余项**：真实集群上规格保持与滚动更新的关系（规格更新只到新 Pod，运行中的 Pod 要等滚动）；operator 重启与租约丢失（上一轮发现，未处理）；`forecasttask` 里 `TestRunJobHonoursTheRunIntervalOfAModule` 在 HEAD 上就有约 20% 的偶发失败，未处理；所有改动未提交。

### 修复轮（历史图、列表宽度、算法评分）

- **历史页**：去掉搜索栏与图表之间的提示卡片；图表无数据时在图内说明原因（Prometheus 无数据或读取错误）；图默认只画前 6 条预测线，其余在图例点选，刷新保留选择。load-web 无数据的根因未能确认（无法实时查 Prometheus；库副本显示其历史点只有约 10 个、多次运行因历史不足被跳过）。
- **列表宽度**：`ExpandableDataTable` 去掉 1.35 倍上限，内容列同比例放大到铺满容器（此前只占约 2/3）。
- **资源推荐操作列**：`columnMinWidths: { operate: 150 }`，保存过的窄列宽不再遮按钮（按代码推断，未在浏览器看到原遮挡）。
- **降级回退**：时间列标题改「创建时间」（该列本来就在默认第一位）。
- **算法评分**：当前排名页只保留一个排名，去掉评估选择器与历史快照模式；算法详情新增「历史排名对比」；评分记录页「使用中」改为「当时使用」并移出默认列（每条历史记录都带当时状态，才会出现多个）。评分记录页保留。
- **验证**：`vue-tsc` 类型检查、改动文件 eslint、`pnpm run build` 通过。**未验证**：浏览器 e2e（临时 QA 环境与 Playwright 在会话中丢失，未重建），e2e 脚本已改但未运行；operator 新镜像已构建但因 Kyverno webhook 不可用未能滚动更新。

### R11：算法评分、历史数据、资源推荐、快照历史（2026-10-28）

- **算法评分**：准确度改为只针对资源（CPU、内存、GPU），副本数由资源推出、不再是独立准确度（只有模块没有任何资源来源时才退回副本数）；每个资源有自己的分与排名（`scoring.Result.Metrics`、接口 `breakdown[].score`）；当前排名页加「指标」选择（综合/CPU/内存/GPU），汇总行显示使用中算法及各资源准确度；评分记录的模块名称修复（列 key 与字段不一致，没有渲染）；「使用中」在记录里改称「当时使用」；新系统参数 `forecast.score_max_per_module`（默认 300）与 `PruneScores`，评分后和定时清理时按“评估次数”保留。公式与例子见规格第 17.1 节。
- **历史数据**：缺口处同色虚线连接两端并用灰色底纹标出，图下说明未补值，虚线不进提示框；没有副本轴时右侧不留空；无数据原因写在图里。数据量少的原因：load-web 的 `lookback_hours` 是 1 小时（样本被清理）、Prometheus 本身只有约 2 小时数据并有 17 分钟与 6 分钟的空洞——是配置与数据源，没有改。
- **算法实时排行榜**：列收窄，表头补问号说明（排名、状态、次数、点数、胜过基线、已晋升）。
- **训练记录**：独立页面与菜单 `forecast-results_runs` 删除（授权带到算法运行情况）；在算法运行情况里点「训练记录」开弹窗，详情在弹窗内切换。
- **资源推荐**：列表里零散的 9、3、2、1、4 是已删除模块（ID 1、2、3、4、9）留下的旧推荐；列表只含现存模块，删除模块时级联删除它的推荐/预测/评估/回测/训练记录，升级时清掉已有孤儿行。
- **快照历史**：独立菜单「推荐快照」与页面删除（授权带到资源推荐）；资源推荐页「快照历史」按钮开弹窗，版本名「模块名 快照 V300」，详情分模块与版本、推荐结果、产生原因、配置内容四块。
- **降级回退**：时间列标题改「创建时间」。
- **验证**：`go vet ./...`、`go test ./pkg/... ./cmd/...` 全部通过（新增评分资源口径、评分保留、孤儿推荐、模块删除级联、菜单退役测试）；前端 `vue-tsc`、eslint（0 错误）、`pnpm run build`、`node --test` 通过。**未验证**：浏览器 e2e（`modules-algorithms.mjs` 已按新页面改写并通过语法检查，但本会话的临时 QA 环境丢失、没有运行）；上面的页面行为（虚线缺口、全宽图、操作列不挡按钮、弹窗层级）没有在浏览器里看过。operator 新镜像已构建但因 Kyverno webhook 不可用未部署。

### R12：评分最新值与依据、WAPE 说明、算法清单、操作日志、乱码、字段名（2026-10-28）

- **算法评分**：`GET /algorithm-scores/latest` 每个模块×算法×资源只有最新一行（带资源排名、是否使用中），资源筛选（CPU/内存/GPU/综合）；评分把每个窗口的预测需要、实际需要、误差、使用的指标存进 `scoring.Result.details/sources`，详情分「评分结果 / 计算依据 / 历史评分」，依据里写公式与代入的数字。
- **WAPE**：说明改成含义、公式、四步过程与例子、用途与局限；实测评估、实测排行榜、回测指标卡、评估详情、算法管理里的回测/实测 WAPE 都有问号（`MetricLabel`/`helpTitle`）；历史图例的 WAPE 文字后写出公式（图例里放不了图标）。
- **算法清单**：内置 15 个算法已注册并由测试固定清单（含 theta；formula 是自写公式算法的基础）；A0–A5 已完成，A6 KNN 互斥区、A7 MSTL、A8 全局模型设计、A9 小型时序基础模型评估**未实现**。线上看不到 theta 是因为平台还是旧二进制，重启升级后出现。基线与统计类算法新增 `Definition.Method`（计算过程、公式、意义），naive 的说明写明它是最低对照。
- **操作日志**：来源增加 Operator（operator 请求带 `X-kube-res-foresight-Client: operator` 与 Pod 名），新增操作识别码 `request_id`（也在响应头）和 `client_name` 两列；列定义键 `createdAt`≠`created_at` 导致的原始字段名已改，其余未定义的列由 `fieldTitle()` 给中文名。
- **乱码根因**：线上 `secret_key` 的 `operator` 备注与对应日志是非 UTF-8（GBK）请求体被解码成 U+FFFD 后入库，原文无法恢复。新增 `UTF8BodyMiddleware` 拒绝这类请求，截断改为字符边界，升级把已损坏的备注换成「请重新填写」的说明。
- **用户管理**：用户接口补 email/phone/language，列表增加头像、更新时间、邮箱、手机、语言，昵称为空显示用户名。
- **验证**：`go vet`、`go test ./pkg/... ./cmd/...` 通过（新增窗口明细、latest 端点、UTF-8 中间件、操作识别码、乱码修复、算法清单测试）；前端 `vue-tsc`、eslint（0 错误）、build、`node --test` 通过。**未验证**：浏览器 e2e（已改写、未运行）；operator 新头在集群里的实际效果（operator 镜像需重建部署）。

### R13：历史样本不足的根治（2026-10-28）

- **根因**（线上库副本核对）：load-web 在页面上保存为回看 1 小时、训练窗口 10 步（操作日志 10-27 19:31 起，窗口先 30 后 10），库里最多 60 条样本，算法只看到最近 10 条；训练记录写着 `holt_winters needs 60 samples, got 10`、`knn needs 54 samples, got 10`。其余三个模块是 180 条样本、窗口 0，不受影响。样本没有被删（load-web 60 条连续、最新 1 分钟前）。模块保存只检查数值范围，不检查「启用的算法需要多少步」，`/requirements` 只是诊断，不拦也不补。
- **修复**：回看范围与训练窗口不再能饿死算法。`pkg/forecastsvc/history_need.go`：算法需要的步数（含预测步长）乘 1.5 留余量，范围 = max(模块回看, 该算法需要)，窗口 = max(模块窗口, 需要)；采集、训练、回测、评分、清理都按这个范围（`collectLookback`/`lookbackFor`/`windowFor`），范围被延长时补采更早的一段（`SampleDAO.Earliest`）。需要超过 30 天的算法不延长，照旧跳过并写明需要多少步。`/requirements` 增加 `effective_lookback_hours`，并按延长后的范围判断。
- **没有改的**：模块自己存的 lookback_hours / window_steps 不被改写（页面上仍是用户填的值）；真正年轻的模块（采集不足以满足）仍会被跳过并写明「需要 N，只有 M」；连续可用比例（fallback_min_history_ratio）判断未动。
- **验证**：`go test ./pkg/...` 新增 `TestAnAlgorithmIsNotSkippedForAShortLookbackOrWindow`（不加修复时算法被跳过，加了通过）、`TestTheLookbackAndTheWindowNeverStarveAnAlgorithm`；两个旧测试按新行为改写。**未验证**：线上平台需用新二进制重启后，load-web 才会补采并让这些算法出结果（采集在下一次任务运行时进行）；浏览器未验证。

### R14：P7 A6 KNN 互斥区与时刻约束、A7 MSTL（2026-10-28）

- **A6**：`knn` 选中的 K 段两两至少相隔一个窗口长度，不再把同一次事件错开几步的副本算成 K 次（参数 `exclusion`：`window` 默认，`none` 是旧行为）；可选 `same_time_of_day` + `time_tolerance_minutes` 只比较同一时刻（UTC 时分，跨零点环形）结束的窗口。所需历史随之变成约 K×窗口（默认 5×48+1 = 241 步，原来 54），数据需求页、回测起点和 R13 的范围自动延长都按它算。`ImplVersion` 升到 2，**旧的 KNN 晋升失效（预期）**，新参数默认值不进规范化存储。
- **A7**：新算法 `mstl`（统计类，默认不启用，`daily_season_steps` 必填）：趋势 + 日、周两个季节分量，去季节后的序列用 Theta 预测再加回季节，预测不低于 0。**与论文不同：季节分量是固定形状（各位置均值，反复三轮），不是 LOESS 缓慢变化的形状。** 历史至少两个完整的最长周期（周季节需两周）。内置算法由 15 个变成 16 个，清单测试已更新；算法管理页读注册表，前端无需改。
- **验证**：`go vet`、`go test ./pkg/... ./cmd/...` 通过。新增单测：互斥区选中窗口间隔、平滑负载上 K 段来自不同周期（关掉互斥区则是副本）、历史要求、时刻约束、注册表参数；MSTL 在合成日+周信号的周末边界上 MAE 不到只看日周期的 seasonal_naive 的四分之一、不到只做日季节的 MSTL 的一半，无泄漏、确定性、非负、历史要求；一个月 1 分钟步（43200 点、日 1440 + 周 10080）一次预测约 10 ms。
- **没有验证**：真实或测试平台数据上的准确率——测试平台只有约 2.9 小时的历史，满足不了 MSTL 的两周要求、也满足不了新 KNN 的 241 步（1 分钟步约 4 小时）以外的评估，所以这两个包的效果只在合成信号上证实，不是生产结论；线上要用新二进制重启并升级后才会出现 mstl。

### R15：模块当前配置、降级与回退按资源拆行、算法清理、全局规范（2026-10-28）

- **模块列表**：新增副本数、CPU、内存、GPU 四列（后端 `ModuleSummary` 带最新快照的值，没设置为 null 显示为空，实际副本数取 operator 最近一次上报）；运行状态不再为空（运行正常／尚无推荐／已停用）；操作列 168px，且不再被保存过的旧宽度撑宽。
- **降级与回退**：一个资源一行，创建时间、模块、类型、资源、触发原因（只出现一次）、原配置、目标配置、结果各一列；恢复时间和持续时长改为可选列；「决策说明」直接打开依据。
- **快照**：执行记录的「第 N 版推荐」在当前页弹出快照详情（`GET /snapshots?module_id=&covers_version=`），不再跳转；版本名改为「模块名 第 N 版推荐」。
- **算法**：移除 macd_trend 与公式里的 macd/macdsig；升级迁移删除它的设置和数据，未注册的内置设置不会被运行。算法评分页算法名不再带资源，资源是单独一列。
- **全局**：表格只固定操作列（列设置里去掉固定图钉）；行内按钮统一配色；提示框限宽 360px 自动换行；评分与百分比两位小数；资源值统一写法；曲线点位更小、工具栏间距、监控指标曲线区域可折叠；个人中心增加账户信息卡。
- **验证**：`go vet`、`go test ./pkg/... ./cmd/...` 通过（新增：模块摘要当前配置、覆盖版本的快照、迁移删除退役算法、未注册设置不被运行）；前端 `vue-tsc`、eslint（0 错误）、locale 测试通过。**未验证**：浏览器里的任何页面效果（QA 环境未重建）；没有逐页审计全部中文化和精度。优先级与验收见规格第 19 节。

### R15 补充：移除意义不大的算法类型（2026-10-28）

- **移除**：naive_bayes（分桶后预测一个桶，分辨率受桶宽限制）、rnn、gru、lstm（每次运行在单个工作负载的几千个点上现训练网络，受时间预算限制，A0 的基线表里没有它们，没有任何测量显示它们胜过统计算法），加上之前的 macd_trend。内置算法 11 个：naive、seasonal_naive、ewma、hist_percentile、holt_winters、theta、mstl、ridge_ar、knn、random_forest、gbdt。保留的机器学习算法都有 A0 测量。
- **类别**：「技术指标」「深度学习」两个类别没有算法了，前端分类选项与语言包里已去掉；公式算法的基础类别改为 custom，新建自定义算法默认类别是 statistical。
- **升级**：迁移删除这五个算法的设置、预测、评估、回测、训练、评分数据，以及以它们为基础的自定义算法；推荐记录里的算法名保留。注意：已把它们设为「启用」的模块在升级前不会再运行这些算法（未注册的内置设置不被运行）。
- **验证**：`go vet`、`go test ./pkg/... ./cmd/...` 通过（清单测试 11 个；删除了只测这些算法的单测）；前端 `vue-tsc`、locale 测试通过。**未验证**：浏览器里的算法管理页。

### R16：P7 A10～A13 四个新算法（2026-10-28）

- **A10 `seasonal_profile` 周期画像分位数**：按「周几 + 几点」分桶，每桶带时间衰减的 P90/P95 作为该时刻的预测；桶样本少退到每天同一时刻、再退到整段历史的百分位。补的缺口：hist_percentile 是平线、seasonal_naive 会把一次异常的一天原样复制。
- **A11 `peak_envelope` 峰值包络趋势**：滚动最大值作包络，Theil-Sen 稳健外推，默认不低于当前包络、不为负；`TimeToLimit` 算包络到上限的时间（**只是函数，页面和 OOM 说明里还没有显示**）。补的缺口：内存工作集是锯齿叠加缓慢上涨，均值类算法会低估。
- **A12 `combination` 组合预测**：成员各自预测，取中位数或按近期误差倒数加权。**与你给的计划不同**：成员用各自的默认参数运行（只能选不需要必填参数的算法），权重来自这份历史自己的滚动误差，不读平台的晋升状态和算法页给成员设置的参数；组合和别的算法一样被回测、评分、晋升。要按晋升状态配权重，得把组合做进预测流水线，没有做。
- **A13 变点后重置**：做成每个非基线算法的参数 `reset_on_change`（默认关）、`change_threshold`、`change_min_shift`，与 A3 保形分位数同样的做法，所以 holt_winters、theta、mstl 等都能用；不是一个单独的算法条目。平稳上升不算突变，突变后至少 6 步才确认，永远给算法够它所需的历史。
- **前端**：算法参数编辑器支持文本参数（组合的 `members`）；其余算法页读注册表，不用改。
- **验证**：`go vet`、`go test ./pkg/... ./cmd/...` 通过；新增单测见 `profile_envelope_combination_regime_test.go`、`new_cost_test.go`（一个月 1 分钟步 43200 点一次预测：组合约 53 ms、变点重置约 16 ms、周期画像约 14 ms、峰值包络约 10 ms）。**没有验证**：真实数据上的准确率——测试平台只有约 2.9 小时历史，周期画像区分周几要两周、变点要足够长的历史，所以这四个只在合成信号上证实，效果要用 A0 的方法在更长的历史上重测；浏览器里的算法管理页没看过。内置算法由 11 个变成 14 个；线上要用新二进制重启后才会出现。

### R17：动态副本数被实测不确定度放大 10 倍（2026-10-29）

- **现象**：`stress.sh --mode ramp` 峰值需求 700m，余量系数 1.1、目标利用率 0.9、每 Pod 请求 100m，应是 ceil(700×1.1÷90)＝9 个，平台给了 10（被最大值截住），计划写着 `ceil(0.3973 x (1 + 9) / 0.09)`＝45。
- **根因**（线上库副本核对）：动态副本用「实测不确定度」代替余量系数：取该算法最近 30 次评估里峰值被低估比例的 P90，换成放大倍数 1/(1−s)。使用中的 seasonal_naive 在压测的几次需求突变里 5 次低估了约 95%，P90 取到 0.95，被截断到上限 0.9，倍数 1+9＝10。几次压测或发布的突变就能让倍数永久变成 10，并且盖过模块设置的余量系数。
- **修复**：实测低估比例的上限从 0.9 降到 0.5，预测最多放大 2 倍（`maxShortfall`）；超过上限时计划的说明里多一句话（「某算法的峰值低估 P90 为 95%，超过 50% 的上限：它的预测最多放大 x2.0，而不是 x20」）。低估超过一半的算法不是靠更大的倍数变安全的，是选错了算法。
- **没改的**：选哪个算法（这次选了 seasonal_naive）没动；没有改余量系数的语义（没有实测数据时仍用它）。同样的需求现在是 ceil(0.3973×2÷0.09)＝9。
- **验证**：新增 `TestAMeasuredShortfallIsCutAtTheCapAndThePlanSaysSo`（修复前算出 9 倍并失败，修复后通过），`go test ./pkg/forecastsvc/` 通过。**未验证**：线上重跑一次压测；需要用新二进制重启平台后才生效。
- **补充（对所有算法）**：上限不只在 `forecastsvc` 里：求解器 `decision.factorOf` 对每个算法、每个约束（吞吐、CPU、内存、GPU）也把不确定度限制在 `MaxUncertainty`（1.0，即最多 2 倍），不管测量来自评估还是回测、是哪个调用方给的。新增测试 `TestNoAlgorithmIsScaledByMoreThanTwoWhateverItsMeasuredShortfall` 对目录里的每个算法 id 用最坏的测量值验证（并复现这次的 9 个）。
- **还没解决的相关问题**：这次选中 seasonal_naive 的原因是它的回放评分最高（92.78，对 ewma 74.22），而它的预测峰值只有 0.397 核，ewma 和 naive 是 0.65，实际需求 0.7 核。回放评分用的是历史窗口，历史较平稳时抄一个周期前的值也能得高分，遇到需求突变就低估很多。选算法的规则（评分×权重）没有改。


### R18：决策先于动作、识别落后的算法（2026-10-29）

- **现象**（00:20 的截图和事件）：负载在 00:15 前后从 600+ mCPU 掉到 71 mCPU，实际副本一直停在 10，事件里「ScaleDown from 10 to 9」间隔很久；图上 holt_winters 已预测 51 mCPU（1 个副本），而 top1 的 seasonal_naive 预测 658 mCPU（9 个）。
- **根因**：①operator 每 30 秒问一次决策，但决策只由 5 分钟一次的 `forecast.run` 任务产生，所以它拿到的是最长 5 分钟前存的那版（库里 16:20 的第 523 版还写着 10）；②选算法只看回放评分，评分每 6 小时才重算一次（92.78 一直没变），还要领先 2 轮才切换，算法的预测已经落后很多这件事没有被用上。③（配置，没改）测试台的缩容档位每次最多减 1 个、间隔 2 分钟，从 10 减到 1 至少要 18 分钟。
- **决策先于动作**：`GET /operator/decisions` 在存着的推荐比 `forecast.decision_max_age_seconds`（系统参数，默认 60 秒，0 = 关闭）老时，先由平台重新采集新样本、用每个算法预测、再决策（`Service.FreshRecommendation`，和任务同一条流水线），再回答；响应多一个 `refreshed`。每个模块同一时刻只刷新一次（并发请求读同一个新版本），刷新失败或超时（15 秒）读存着的那版，刷新后 `max_age` 内不再重试，自己设了 `run_interval_minutes` 的模块和 observe 模块不刷新；任务和刷新用同一把模块锁，不会同时写同一模块的预测和推荐版本。
- **识别落后的算法**：对每个可用的算法，取最近 10 步里「平台在该时刻之前最后一次的预测」与「该时刻测到的值」比（`Tracking`：WAPE、偏差、步数）。至少 3 步且 WAPE 超过 50% 就是落后，只要还有别的算法没有落后，落后的这一轮不参与选择（`dropLagging`），不管它的评分多高，也不需要等切换轮数；全部都落后时不动，仍按评分。决策说明的选算法表多一列「最近跟踪误差」，落后的标红，原因写「落后：最近 N 步的预测与实际值相差 X%（上限 50%），预测高于/低于实际值，本轮不参与选择」。
- **验证**：`go vet`、`go test ./pkg/... ./cmd/...` 通过（新增：落后的 top1 不被选、步数太少或全部落后时不动、推荐过期就重做、新鲜不重做、0 关闭、间隔模块与 observe 模块不刷新、并发请求只做一次）；前端类型检查、locale 与单测通过。**未验证**：线上重跑 `stress.sh --mode ramp`，需用新二进制重启平台。
- **没改**：缩容档位（模块或 PredictiveScaler 的 `scaleDown` maxStep 与 cooldown）和 `forecast.run` 的 5 分钟周期；落后的判定阈值是常数（50%、10 步、至少 3 步），没有做成设置项。刷新会让每次轮询（超过 60 秒）多跑一遍这个模块的全部算法，算法很重的模块应把 `forecast.decision_max_age_seconds` 调大。

### R19：前瞻性副本决策：提前量、多算法投票、实时兜底、扩容及时性（2026-10-29）

- **问题**：决策跟着排名第一的算法走；负载变化时 top1 可能还没反应，别的算法即使对了也进不了决策；副本被要求到真正可用要一段时间，决策却没算这段时间；预测失效时没有实时兜底；没有记录扩容是否赶在负载之前。
- **提前量**（`decision.ComputeLead`）：Pod 就绪时间＋节点扩容＋决策等待（`forecast.decision_max_age_seconds`＋30 秒轮询）＋近期偏晚扩容的 P90 余量，取整到步长、至少两步、不超过预测范围。就绪时间用本模块已评价扩容的实测 P90（至少 3 次，已含节点扩容），不足时用系统参数 `forecast.lead_pod_ready_seconds`（60）＋`forecast.lead_node_provision_seconds`（0）。
- **前瞻窗口**：每个算法按提前量、5、10、15……分钟（预测的前 n 步）各算一遍所需副本数（`truncatedCalc` 重算多指标，`windowNeeds` 复用副本求解器）；决策说明页「前瞻决策」列出。
- **多算法并行与冲突处理**：所有可用算法在提前量窗口上投票，权重＝评分／100 × (1−最近跟踪误差)；用可信度加权分位数取共识（`decision.Reconcile`，扩容 0.75、缩容 0.9，系统参数可调）。可信的算法一致就不被低可信的高要求拖动，可信的算法看到上涨就跟随；不是取最大或最小。
- **动态风险控制**（`decision.Settle`）：扩容看提前量窗口的共识；缩容需要整个预测范围在更严分位上一致，且当前实测负载放得进更少的副本；仍受原有的最少确认步数、最大/最小副本、动态上限约束。
- **实时兜底**：实测负载（CPU/内存/请求量，最近两个样本的较低者）需要的副本数超过预测与现有，则直接要求该数并标 `urgent`；operator 对 urgent 的扩容跳过冷却和单步限制，缩容不变。`forecast.emergency_scale_up` 可关。
- **效果评估**：新表 `scale_outcome`（升级时自动建）；每次向上的决策记一条，之后用就绪副本数序列和实测负载判定及时／偏晚／负载没来，结果回到提前量；`GET /scale-outcomes`，扩缩容记录页「扩容及时性」弹窗。
- **改了什么文件**：`pkg/decision/ahead.go`、`pkg/forecastsvc/ahead.go`、`recommend.go`、`replicas.go`（不确定度缓存、返回求解配置）、`pkg/model/scale_outcome.go`、`Recommendation.Urgent`、`pkg/dao/rdb/scale_outcome.go`、`handle_runtime.go`、`pkg/operator/controller/{plan,decider}.go`、迁移种子 5 个系统参数；前端 `ahead-explain.vue`、`scale-outcome-modal.vue`、执行记录页、类型与中英文语言包。
- **验证**：`go vet`、`go test ./pkg/... ./cmd/...` 通过（新增：提前量实测／配置／偏晚变长／封顶、可信度加权共识、结算扩缩与实时兜底、效果判定、窗口与步数；forecastsvc 里窗口与提前量、实测负载触发紧急、重复决策只记一条、效果评价及时、偏晚影响下一次提前量；operator 对 urgent 跳过冷却与单步限制）；前端 `vue-tsc`、oxlint、eslint、`node --test` 通过。
- **没有验证**：真实集群上的就绪时间、节点扩容时间与及时率；浏览器页面；新参数默认值（60 秒、0.75、0.9）只是起点，需要用真实扩容的实测结果调。operator 镜像需重建才认识 `urgent`；平台用新二进制重启后建表和写入参数。
- **没做**：缩容档位（operator 每次最多减几个、冷却多久）仍是模块配置；效果评估只记向上的决策，向下的不评；模块级（而非全局）的 Pod 就绪时间设置没有做，靠实测覆盖。

### R20：历史保留配置、准入记录只留真实的部署／更新、界面精简（2026-10-29）

- **准入记录的排查结论**（用户库副本，148 条，最新到 10-28 19:36 UTC）：写 `admission_decision` 的只有 `GET /admission/recommendations` 一处，预测、周期计算、副本决策都不会写。逐条对时间：02:58（18:58 UTC）、03:03、03:06、03:07 的记录，和 operator 同一秒的 `ScaleUp` 执行记录完全对得上——是 operator 扩容建出新 Pod，Kyverno 对每个新 Pod 都问了平台。它们是真实的 Pod 准入，但不是「部署／更新」，扩缩容一多就把准入页铺满。另外，一次新版本发布的多个 Pod 会写多条。
- **修复**：Kyverno 策略多传 `revision`（Deployment 的 pod-template-hash，StatefulSet/DaemonSet 的 controller-revision-hash）。平台对一个模块：创建工作负载时的询问（`container=-`）记为「创建」；某个版本的第一个 Pod 记为「部署／更新」；同一版本其余的 Pod（扩容、被替换）照常回答但默认不记录，系统参数 `forecast.admission_record_scaling=true` 才记，记成「扩容／替换」。判断与写入在一把锁里，同时到达的同一次发布只记一条。没传 `revision` 的旧策略仍是每个请求一条。新增列 `revision`、`origin`；页面加「来源」列与筛选，帮助文字改了。
- **历史保留**：`forecast.history_retention_days`（默认 0＝沿用内置：预测、训练、扫描报告、记录 30 天，回测、评估、推荐 180 天；填 N 则预测、训练、回测、实测评估、推荐、operator 报告、准入记录、扩容记录都保留 N 天）；`forecast.evaluation_max_per_module`（默认 20000，至少 100，每个模块只留最新的 N 条实测评估）。每小时的评估任务清理，快照、算法评分仍由各自的参数限制。
- **界面**：排行榜去掉「#」（改「排名」）并收窄各列；决策说明里的「#」同样改了；资源推荐的「决策说明」「快照历史」两个按钮同为主题色次要按钮；扩缩容记录的操作列只写「决策说明」，版本列是普通文字，不再是按钮；降级与回退记录的创建时间列和后端列元数据的 `created_at` 合成一个键，不再出现两列。
- **验证**：`go vet`、`go test ./pkg/... ./cmd/...` 通过（新增：只记创建与每版本第一个 Pod、打开开关后记扩容 Pod、无 revision 保持旧行为；实测评估按模块保留最新）；前端 `vue-tsc`、oxlint、`node --test` 通过。
- **没验证**：浏览器页面；Kyverno 策略在真实集群里取到 `revision`（JMESPath 对带连字符标签的写法没有在 Kyverno 上试过，请先在测试环境应用后看一条记录的「来源」）。**没做**：已在库里的旧准入记录没有被清理或回填来源（它们的「来源」为空）；若要删，可用页面的批量删除。

### R21：预测模式与 OOM 配置、operator 本地缓存、预测滞后（提前量/短期修正/组合预测/验收指标）、指标页整合、统一 UTC+8（2026-10-29）

- **核对用户库副本（只读拷贝）的结论**：① `load-web` 配置预测期 1 分钟，实际预测只到约 285 秒，而它的提前量是 300 秒（Pod 就绪 P90 84 s＋决策等待 90 s＋偏晚余量 102 s），前瞻窗口与预测期重合，没有富余；② 这个模块的负载是不可预测的突发（0.01→0.7 核，15 分钟内上去，每天几次，不按钟点），长记忆算法（hist_percentile、seasonal_profile、peak_envelope）对已经开始的突发几乎不响应；③ Combination 的成员（ewma、holt_winters、theta、hist_percentile）等权的是平滑，排名在 6 个里第 4、12 个里第 10；④ OOM 的扣分乘在综合分上，CPU 也被扣，且 CPU 欠配的窗口也会计入 OOM。
- **预测模式**：`predict_enabled`（默认关）＋`predict_mode`（none／fixed／dynamic）＋`predict_algorithm`；关闭或 none 时不运行算法、用兜底值且不记降级；fixed 只跑一个算法（仍受回测晋升约束）；升级时已存在的模块沿用 `enabled` 保持预测（迁移只在列刚新增时执行一次）。字段表见 `docs/02-系统架构.md` 三（附二）。
- **OOM**：配置独立成一节（追溯天数、内存系数、保护压力、评分权重开关与权重），OOM 指标单独的编辑器（`ModuleMetrics scope=oom`）；评分里 OOM 只扣内存得分、只计内存给少了的窗口、开关默认关。清理了模块表单里 `clone` 会把复制来的指标源删掉的缺陷（编辑器只删自己加载过的源）。
- **Operator 缓存**：`pkg/operator/controller/cache.go`——最后一次决策顶替不可达的平台至多 `--decision-cache-ttl`（10 分钟）、只上调不下调、不沿用 urgent；模块列表缓存 `--module-cache-ttl`（1 小时）；平台恢复后前 `--decision-recover-answers`−1 次只上调不下调；平台回答「无决策」不被缓存顶替。规则表见架构文档。
- **预测滞后**：预测范围延长到提前量的 2 倍（`forecast.lead_cover_factor`）、评分窗口随之；短期修正（5 个长记忆算法）；组合预测改按「少给更贵」的误差、误差倒数平方、剔除最差成员、计入最新几步。**在 `load-web` 的真实历史上回放**（884 个点，14 个突发起点；起点之后 10 步里预测低于实际的部分占实际的比例）：hist_percentile 0.43→0.11、seasonal_profile 0.66→0.14、peak_envelope 0.34→0.16，全程 WAPE 基本不变；holt_winters 本来就响应（0.08）不受影响。组合预测在 `load-web` 上 WAPE 0.255→0.207、突发起点的低估 0.141→0.102，在平稳的 `load-cache` 上全程低估由 0.035 升到 0.043（WAPE 0.106→0.110）——**有小幅代价**。回放只用了一个模块的一天数据，不是准确率结论。
- **验收指标**：`GET /modules/{id}/delay-report`（六项，目标见架构文档）；页面在「扩容及时性」对话框。
- **指标管理整合**：「内置指标预设库」页面与菜单删除（预设只读，唯一的用途是给指标模板表单挑选）：预设的场景、用法、限制、来源组件、读取的指标与标签现在显示在指标模板表单的挑选框下；演示数据的创建／刷新／删除移到模块列表工具栏；`datasource_presets` 菜单的授权随升级转给指标模板与模块列表。指标模板（定义）→监控指标（模块上的关联）→数据集（采集后的结果）三层各自的职责没有合并：这次没有把「指标模板」搬到「监控指标」目录下（需要迁移路由与授权，没有浏览器验证的条件下不做）。
- **界面**：模块列表只显示当前实际副本数并新增「预测」列；历史页的曲线占满宽度，缺数据的说明收进问号提示（历史页**不要**数据列表：用户说过多次，需求文字里写了也不加）；当前排名的行高、字号、徽章、进度条缩小。
- **UTC+8**：见架构文档；时间显示 `formatDateTime` 固定 UTC+8（单测在 UTC、Asia/Shanghai、America/New_York、Asia/Kolkata、Pacific/Auckland 下通过）；图表坐标轴与提示、日志页查询时间、周期编辑与时间范围选择器都按 UTC+8。
- **验证**：`go vet`、`go test ./pkg/... ./cmd/...` 通过；新增测试覆盖评分只扣内存、预测模式与迁移、operator 缓存全过程（含断线→降级→恢复）、短期修正、组合权重、验收指标、时区；前端 `vue-tsc`、oxlint、eslint、oxfmt、`node --test`、`pnpm run build` 通过。
- **浏览器冒烟**（Playwright + Chromium，临时库＋演示数据，浏览器时区设成 America/New_York）：模块列表有「预测」列、副本数里没有「推荐 N」；编辑表单有「启用预测」「OOM 保护」「OOM 监控指标」且 OOM 指标是独立的一份列表；历史页曲线、折叠的数据列表（展开 235 行，时间按 UTC+8 显示，坐标轴 05:00～08:00 也是 UTC+8）；当前排名行高 54 px；菜单里没有预设库；扩容及时性对话框在选了模块、并往临时库里补了 12 条扩容记录后显示六项验收；页面没有脚本错误（控制台只有被拒绝的外部资源请求）。**没覆盖**：保存表单（含固定算法的选择）、克隆、缺数据的问号提示（演示数据没有缺口）、时间选择器的交互、英文界面、1024／390 px 宽度。
- **没验证**：真实集群里 operator 的缓存行为；Kyverno 之外的 MySQL／PostgreSQL 连接串（只测了字符串）；短期修正与组合预测在其他工作负载上的效果；已有的 MySQL 数据若按 UTC 写入，改成 UTC+8 的连接会读出差 8 小时（SQLite 不受影响）。
- **升级要点**：平台用新二进制重启并带 `--migration`（新列与系统参数）；长记忆算法和组合预测的模型版本变了，**需要重新回测晋升**（`forecast.backtest` 任务每 6 小时一次，或手动触发），在此之前它们不被采用；operator 需重新构建以带上缓存与新参数；已有模块的时区和已存的算法参数不变。

2026-10-29：官网与文档中心参考 gocrane.io 重排
- 首页采用项目介绍、功能入口与反馈闭环，使用原创 SVG；文档按入门、概念、指南和运维组织，中英文各 12 篇独立文章。
- 支持文档搜索、文章目录与翻页、命令复制、移动导航、浏览器语言适配、系统/亮/暗主题及旧文档链接兼容。通过 website/ 源码与 scripts/build-site.py 生成 site/，Pages 流程在部署作业中重新生成。
- 验证：31 个 HTML 页面资源与锚点检查通过；Chromium 覆盖双语、亮暗主题和 5 种宽度的 80 次布局检查，搜索、复制、语言/主题偏好与旧链接检查通过；未推送或发布。

2026-10-29：官网同步模型预测与运行保护能力
- 对照最新 requirements、algorithm-library、control-plane 技能、系统架构和源码，补充预测总开关、不预测/固定算法/动态算法、非基线回测晋升及预测与执行授权的区别。
- 中英文指南补充短期修正、组合预测、提前量覆盖、扩容及时性、OOM 独立配置与内存评分、Operator 断连缓存与恢复、准入记录和历史保留。首页功能入口同步调整；修正旧文档“模块默认使用全部启用算法”的描述。
- 修复上一条官网重排记录的文字编码；公开页面不引入内部进度、验证说明或效果承诺。保留 12 篇双语指南、浏览器语言适配、系统/亮/暗主题和既有 Pages 工作流。
- 验证：站点生成与 31 页资源/锚点/双语目录检查通过；Chromium 对 6 篇更新指南完成双语、亮暗、桌面/手机的 48 次检查，模型表格、目录锚点、全文搜索、语言切换和片段保留通过，无页面或资源错误。生成器固定 LF 换行以保证 Windows 与 Pages 构建一致；未运行平台业务测试，未推送或发布。

2026-10-29：官网 Logo 更新
- 重新绘制 SVG：蓝色七边形与七辐舵轮体现 Kubernetes 视觉特征，中心以白色实线趋势、青色虚线及预测点表达预测。导航、页脚、浏览器图标统一使用同一资源。
- 验证：重新生成站点，31 页资源与锚点检查通过；浏览器检查亮暗主题、1440/390px 布局及图片加载，检查 16/24/32/64/128px 图形，源文件与生成文件一致。预览保存在忽略目录 target/site-review/，未推送或发布。

2026-10-29：P7 A9 小型时序基础模型离线评估
- 用现成的第三方镜像 `kingfs/unitshub`（Chronos-2、TimesFM 2.5，各一个容器，REST 调用，仅 CPU）而不是自己封装；新增 `scripts/tsfm-eval`，读平台库副本，用平台自己的回测在同一批起点上给基础模型和统计算法打分。开始时我自建了服务与镜像，构建 47 分钟仍在下载 CUDA 依赖，已中止并删除，没有留下结果。
- 结果（8 条序列、各 7 个起点，视野 10 步）：Chronos-2 的 WAPE 0.145（统计算法最好 0.163），低估加权误差 0.324（theta 0.298、combination 0.308、ewma 0.313），差距不足以排先后；Chronos P90 覆盖率 0.90、峰值低估 0.059；TimesFM 在该镜像里输出异常（光滑正弦上就跳变），覆盖率 0.33。每次预测 Chronos 约 0.1 秒、TimesFM 约 1 秒。结论：暂不接入，详见 [foundation-models-a9.md](../.agents/skills/algorithm-library/references/foundation-models-a9.md)。
- **没做、没验证**：两个现成镜像都只有预测接口，没有训练/微调接口，“周期提交数据训练”没有评估（需自己封装 Granite TTM 或 AutoGluon，另列）；数据只有约 5 小时合成负载；ridge_ar、gbdt 因必填参数没有参与对比，knn 在 load-web 上历史不足；没有查 TimesFM 异常的原因；镜像未做安全审查；没有接入平台算法注册表。

2026-10-29：A9 补充，Chronos-2 微调服务与前后对比
- 新增 `scripts/tsfm-eval/finetune/app.py`：挂载进现成的 unitshub chronos 镜像运行（该镜像的 chronos 包自带 Chronos-2 微调，Bolt 没有；无 peft，所以是全参数微调），提供提交序列微调和预测两个接口；评估程序支持 `ft` / `ft:N` 比较预训练与微调。
- 机制验证（`load-web` 两条序列、各 4 个起点、微调 30 步）：微调后 WAPE 0.171 对预训练 0.173，低估加权误差 0.424 对 0.408，每次预测约 40 秒。**样本太少，不是结论**。
- **没做**：几天以上真实历史上的正式对比（现有每条序列约 16 小时，集群中途停过一段）；微调超参和 LoRA；微调后模型的保存与复用；TimesFM 异常原因。

2026-10-30：A9 模型服务算法 `model_service` 接入平台
- **做了什么**：新增算法 `model_service`（类别“模型服务”，默认不启用）。平台把历史序列通过 HTTP 发给外部时序基础模型取预测；协议 `finetune`（本仓库 `scripts/tsfm-eval/finetune`，Chronos-2）还支持微调，`unitshub_chronos`、`unitshub_timesfm` 是现成只读容器。**微调参数由平台定义**（间隔、方式、步数、学习率、批大小、上下文长度、最少点数），保存在算法参数里，后台微调时随请求原样传给服务；预测不等微调，服务没有副本就用预训练模型；每次微调写训练记录。
- **边界**：回测与重放评分不带序列名，只用预训练模型，所以不会用到在截止点之后的数据上微调出的模型；微调效果看预测的实际回填。密钥不存参数，用 `api_key_env` 指向环境变量。LoRA 需要服务端装 peft，没有时服务直接拒绝（库本身会悄悄退回全参数，已在服务里挡掉）。
- **验证**：`go vet` 与 `go test ./pkg/... ./cmd/...` 通过（含新增的协议、微调参数、新鲜度、失败不影响预测、回测不带序列名等单测）；web 类型检查、oxlint、语言包测试通过；本机 Chronos-2 微调容器 + 临时平台实例：保存参数后平台自动为 5 个指标提交微调，服务收到的参数与保存的一致，训练记录齐全；Playwright 在算法管理页确认类别筛选、编辑表单与保存值，无页面错误。
- **没做、没验证**：微调是否让预测更准（缺几天以上真实历史）；微调副本只在服务内存里，重启即丢；没有在生产或真实集群部署；`model_service` 在动态模式下如何被评分晋升，只验证了流程，没有用真实数据看排名。

2026-10-30：规划 P8 产品闭环（只更新文档与技能，没有改代码）
- 回看平台后补三个把现有指标串起来的功能：B1 预测效果报告、B2 变更影响预览、B3 告警联动。范围、验收、顺序和“不做什么”写在 [product-closure-p8.md](../.agents/skills/requirements/references/product-closure-p8.md)，并在 requirements 与 model-evaluation 技能里加了指引（两侧已同步）；上面的工作包表新增 P8 一行。
- **状态：三个包都未开始，没有任何实现、没有验证。** 顺序建议 B1 → B3，B2 独立；页面沿用既有规则（不用页签、不加数据列表、字段带“?”说明）。

2026-10-30：实现 P8 B1 预测效果报告与 B2 变更影响预览
- **做了什么**
  - B1：`GET /modules/:id/effect-report?since_hours=`（1～720）把在用算法的回填准确度（WAPE、峰值低估、偏差、覆盖率，按预测点数加权）、延迟验收（复用 `DelayReport`）、副本超配与不足（推荐的副本数对比同期实测负载的最大需要副本数）、扩缩容反复与降级原因、算法采用占比、`model_service` 的微调状态汇成一份报告；每个部分带样本数与“够不够”，样本不足写“样本不足”而不是 0。页面：预测结果 → 预测效果报告（菜单码 `forecast-results_effect`），一个主视图，不用页签，没有数据列表，字段带“?”说明，中英文。
  - B2：`POST /modules/:id/change-preview` 用最近一段历史回放两遍（保存的设置、拟改设置），比较每个窗口要求的副本数、风险误差、副本·小时、变动次数；拟改项为算法与参数、安全余量、单 Pod 容量、副本上下限、短期修正四个值。页面是效果报告页上的弹窗。只读：不写预测、推荐、训练记录，不改模块与算法。
- **与原计划的差别（没做的）**：效果报告的准确度没有“低估加权误差”（回填评估表没存分项，只给峰值低估）；预览不重放 `MakePlan` 与平台决策（冷却、步长、前瞻、保护），不支持预测模式、`lead_cover_factor`、目标利用率；`model_service` 在预览里只用预训练模型。详见 [product-closure-p8.md](../.agents/skills/requirements/references/product-closure-p8.md)。
- **验证**：`go test ./pkg/...` 相关包通过——`pkg/decision/effect_test.go`（超配、不足、反复口径）、`pkg/forecastsvc/effect_test.go`（加权准确度、窗口外与非在用算法不计入、稳定与采用、浪费、微调状态）、`preview_test.go`（加余量不会少要副本、七张表行数前后不变、模块保存值不变、同输入同结果、非法变更被拒绝、过长窗口被拒绝）、`handle_forecast_test.go`（接口、非法窗口 400、未知模块 404）、`pkg/migration`（菜单种子）；web 类型检查、语言包测试、构建通过；临时实例（端口 20111，演示数据）上 Playwright 看了中英文与 390 像素窄屏，无页面报错、无页签、无数据列表、无横向滚动，预览填入余量 1.5 后得到两边的数字与图。
- **没验证**：演示数据只有 12 个预测周期、2 条推荐，所以浪费、稳定、谁在起作用三项在浏览器里只看到“样本不足”，有数字的情况只靠单测；没有真实 Prometheus、真实集群、MySQL/PostgreSQL；没看暗色主题；60 秒预览上限对慢算法（如 gbdt）的实际表现没测；所有数字是测试环境数据，不是生产结论。
- **已知问题**：延迟验收总评在“扩容及时率”等样本不足时，只要能测的几项达标就显示“达标”（既有规则，未改），容易误解。
- **没做**：B3 告警联动。提交：根仓库 `733ee09`、`809552d`、`0cc79ab`，web `6cdbe85`。

2026-10-30：修复 favicon、删除演示、拆出模型管理、模型服务保存校验、基线说明、`context canceled` 日志
- **favicon**：根因有两个——`index.html` 只在 `prefers-color-scheme` 的 `media` 条件下引用新 logo；浏览器默认请求的 `/favicon.ico` 被 SPA 兜底成了 `index.html`（文本，且被浏览器长期缓存）。现在提供 `favicon.svg`、真正的 `favicon.ico`（16/32/48 的 PNG）、`apple-touch-icon.png`，链接带 `?v=2` 破缓存，服务端补了 `.ico` 的 Content-Type。已在临时实例上确认三个文件返回正确的类型；**没有**在真实浏览器标签页里肉眼看（无头浏览器看不到标签页图标），已打开过的标签页可能要强制刷新。
- **删除演示**：去掉模块列表上的“创建/刷新/删除演示”、接口 `/forecast-demo`、`forecastsvc/demo.go` 及测试。`--migration`/`--upgrade` 现在会删除遗留的 demo-shop 模块（名称、命名空间、工作负载都匹配才算）、demo-synthetic 数据源（类型也要是 demo）及其映射和数据，同名的真实模块或数据源不动（单测覆盖，并在带演示数据的临时库上跑过）。**这会删掉那份演示数据，用户自己的 20001 实例下次执行迁移时也会。**
- **模型管理**：预测管理下新增“模型管理”（菜单码 `forecast_models`），算法管理里不再列模型服务；`GET /algorithms` 新增 `scope`（algorithms｜models｜不带则两者都列，模块选算法等页面要用）。两页共用 `components/business/algorithm-center.vue`。模型管理没有“新建”：目前只有内置的 model_service 一个，要接多个服务需要另做派生入口（未做）。
- **模型服务保存**：根因是编辑表单把整份参数（从未填过端点时是空）一起发给服务端，服务端对它做了完整校验，所以只切换启用/禁用也报“端点为必填项”；列表里仍显示“启用”是因为保存失败了。现在表单只发送改过的字段，服务端对“参数没变”也不再校验；改参数或启用时仍校验（启用没有端点会被拒绝）。浏览器里按“禁用→保存、无端点启用被拒、填端点启用、再禁用且端点保留”走通。
- **基线与候选**：Seasonal（seasonal_naive）是基线是有意的——回测本来就把“最后一个值”和“前一天同一时刻”作为两个隐式基线，候选要胜过它们才晋升；基线不需要晋升、永远有资格。分类与实际运行逻辑一致，没有改。说明写进了算法管理页“类别”列的“?”和 algorithm-library 技能。
- **`context canceled` 日志**：operator 的请求 10 秒超时，而平台为它重算推荐的预算是 15 秒，operator 先挂断，请求上下文取消，重算被拦腰截断，每个算法的训练记录都因取消而写不进去并逐条打日志，最后还把 500 记成错误。现在重算在自己的上下文里跑完（上限 5 分钟，同一模块只跑一个），请求最多等 8 秒就读已存的推荐，下次轮询读到新结果；被取消的请求不再记成错误，训练记录写入因取消失败也不再刷日志。单测覆盖：请求放弃等待后重算仍完成并写入推荐和训练记录。
- **没验证、没解决**：算法重算本身慢（日志里 module 5 有 knn、mstl、random_forest 等十几个算法同时在跑）这件事没变，只是不再被截断；是否要减少同时启用的算法或把重算挪到后台定时，需要你决定。没有 MySQL/PostgreSQL；没有在用户自己的实例上验证。

2026-10-30：时间限制改为系统参数（数据库），operator 经平台接口取得并缓存、定期刷新
- **要求**：超时、间隔、缓存时长这类参数不能写死在代码里，要放到数据库，operator 通过平台接口取得，缓存并定期刷新。
- **做了什么**：新增 `pkg/timing`（表驱动，每个限制有 key、默认值、允许范围和说明；种子、读取、校验共用一份定义）。12 个限制现在是 `sys_config` 的行，系统参数页可改：平台用的 6 个（`forecast.decision_refresh_wait_seconds` 8、`refresh_budget_seconds` 300、`pipeline_timeout_seconds` 300、`preview_budget_seconds` 60、`fine_tune_budget_seconds` 1800、`train_budget_seconds` 120）由 `forecastsvc.Service.Timing` 读，改了最多 10 秒（参数缓存）生效，不用重启；operator 用的 6 个（`operator.request_timeout_seconds` 10、`sync_interval_seconds` 30、`decision_cache_ttl_seconds` 600、`module_cache_ttl_seconds` 3600、`recover_answers` 2、`settings_refresh_seconds` 60）由新接口 `GET /api/v1/operator/settings` 下发（开发者凭据权限 `forecast:operator:use` 加了这一条，需要执行一次 `--migration` 才会进已有的库）。系统参数页新增“Operator 参数”分类。
- **operator 侧**：`SettingsStore` 保存当前值，`SettingsRefresher` 启动时取一次、之后按 `settings_refresh_seconds` 刷新；取不到就保留最后一次的值；平台没发的字段（旧平台）保持原值，不变成 0；值不在范围内取最近的端点。每个请求用平台设置的超时，HTTP 客户端只带 120 秒的上限；模块同步的间隔和缓存时长每次使用时读当前值，改了不用重启。命令行 `--platform-sync-interval`、`--decision-cache-ttl`、`--module-cache-ttl`、`--decision-recover-answers` 现在只是平台第一次回答之前的启动值。
- **一致性**：请求等重算的时间（`RefreshWait`）始终比 operator 的请求超时至少短 1 秒，否则 operator 先挂断，这就是上一条日志问题的根因。
- **验证**：`pkg/timing`、`forecastsvc/timing_test.go`、`handle_forecast_test.go`（接口）、`operator/controller/settings_test.go`（取到并采用、平台不可用时保留最后一次、越界取端点、缺字段保持原值、按设置的间隔再取、请求被设置的超时截断、缓存策略与同步间隔随设置变化、operator 默认值等于参数默认值）通过；临时实例上用配置接口把请求超时改成 25、同步间隔改成 1（越界），接口在缓存过期后返回 25 和 5；系统参数页中英文都能搜到并带分类标签，无页面报错。
- **没验证**：没有在真实集群里运行 operator（需要集群和凭据），operator 侧只用假平台的单测验证；没有看 helm 部署里把新参数下发的完整链路；不在这套里的超时：CRD 里每个 PredictiveScaler 自己的 `timeoutSeconds`（没设时才用平台的请求超时）、Prometheus 决策源的超时、调度器认领/心跳、LDAP 与通知的超时、`executionFreshness` 等业务窗口——它们是否也要进数据库需要你决定。
- **已知的既有问题**：`TestLDAPParametersAreEditedLikeAnyOtherSystemParameter` 偶发失败（在不含本次改动的 HEAD 上 25 次里失败 3 次，本次改动后 25 次里 1 次），与本次无关，没有修。

2026-10-31：按需重算只重算决策；标题 logo 与文字对齐
- **按需重算**：operator 来取决策而库里的推荐太旧时，平台现在先 `RunCollect` 采集最新样本（实测负载、在用副本），再在**已存的预测**上重新求副本数，不再把所有算法重跑一遍。只有最新一条训练记录比新参数 `forecast.decision_forecast_max_age_seconds`（默认 600 秒，60–86400）还旧——例如定时任务没在跑——才用 `RunData` 全部重算。它不写训练记录，所以不影响 `Due`。原因：定时重算 5 分钟一次而推荐只允许 60 秒的年龄，operator 每 30 秒来一次，几乎每次都会在 API 进程里把十几个算法重复跑一遍。
- **验证**：单测覆盖——重算时不新增预测与训练记录，但采集了新样本，负载突增后副本立刻升到 15 并标为紧急；预测比参数旧时才重新预测；参数改成最低值后同样的重算会重新预测；原有的“重算不被 operator 挂断截断”测试改成在预测过期的前提下运行。`go test ./pkg/...` 通过（`TestLDAPParametersAreEditedLikeAnyOtherSystemParameter` 是既有的偶发失败，重跑通过）。
- **没验证**：没有在真实集群或真实 Prometheus 上看这条路径；我没有测量一个模块一次完整重算和“只重算决策”各要多久，所以“省了多少”没有数字；部署是 `all` 还是分开部署 `server` 加 `job` 我不知道，这条路径仍在 API 进程里运行（只是不再跑算法）。
- **logo**：量了你的截图：logo 与文字彼此只差 0.5 像素，但整体比容器中心高约 2 像素。原因是 svg 的图形在 64 高的画布里偏上（图形纵向 2 到 59.1，中心 30.55，不是 32），再加上组件里为此补的 `translate-y-1px`。把 svg 的 viewBox 改成 `0 -1.45 64 64`（图形居中），去掉 `translate-y-1px`；同步了 web 的 6 个 svg、文档站的 `website/assets` 与 `site/assets` 的 favicon.svg，并重新生成了 favicon.ico 与 apple-touch-icon。实测：logo 的纵向中心正好是头部中心，文字差 0.25 像素。没有在你自己的浏览器里看。

2026-10-31：LDAP 偶发失败的根因、延迟验收总评、准入记录、历史页曲线与记忆、Pod·小时与容量 SLO、logo 两侧留白
- **LDAP 测试偶发失败（根因）**：`ldapauth.WithValue` 在绑定 DN 为空时会把绑定密码静默清空；测试用 map 随机顺序保存参数，先存密码再存 DN 就丢密码，接口还返回成功。这是产品上的静默丢数据：现在先存密码而没有绑定 DN 会返回 400（“需要先设置绑定 DN”），测试顺序固定并断言这个拒绝；连续运行 40 次通过（之前 25 次里失败 1–3 次）。
- **延迟验收总评**：四项证据（扩容及时率、迟到 P90、实时兜底占比、峰值低估 P90）全部能判断且达标才“达标”，任何一项不达标就“未达标”，其余“样本不足”；副本预测期与决策等待只能让它失败，不能单独让它通过。单测与 forecastsvc 的延迟报告测试已按新规则改。
- **准入记录**：同一版本其余 Pod（扩容、被替换产生的）不是准入操作，现在永远不记录，删除了 `forecast.admission_record_scaling` 开关和“扩容／替换”来源（过滤项、文案、技能、Kyverno 策略注释）；`--migration` 会删除这个参数和已有的 origin=scale 记录（单测覆盖，会打印删除条数）。**没做到的**：`kubectl rollout restart` 在 Kyverno 看来和更新一样是新版本的第一个 Pod，无法区分，仍记为“部署／更新”；调用方不传 `revision`（旧策略）时仍每个请求记一条。
- **历史页曲线**：对比接口 `/modules/:id/compare` 原来返回库里所有有过预测的算法（包括已停用的 knn，它的旧预测还在），现在只返回当前为该模块运行的算法；请求里点名一个已停用的算法也不会把它带回来（单测，并在临时实例上启用→停用 knn 验证）。**记住选择**：模块、指标、线型、相对时间窗口、图表里关掉的曲线记在浏览器里（`localStg` 的 `compareView`，即 localStorage，不是 cookie，避免每个请求都带上），下次进入还原；固定起止时间不记，免得页面打开就是旧窗口；已不存在的指标、曲线会被丢弃。临时实例上用 Playwright 选指标、线型、关一条曲线、离开再回来，三项都还原。
- **Pod·小时与容量 SLO**：见 product-closure-p8.md“执行与容量”一节；口径、参数 `forecast.slo_capacity_target_percent` 和不下“节省”结论的原因都写在那里。单测覆盖（多占、不足、数据缺口不算、没有副本数序列时说明原因、SLO 不达标）；页面在效果报告里，每个字段带“?”，中英文齐全。临时实例用假 Prometheus 跑了一个模块，页面显示了数字。
- **logo**：整体居中，左右各一份相同内边距，并扣掉图形自带的 1 像素左侧空白；实测标题两侧留白差在 1 像素以内。
- **没验证**：以上都只在临时实例、SQLite、假 Prometheus 上验证；没有在你自己的浏览器里看 logo；Pod·小时和 SLO 没有真实数据；没有 MySQL/PostgreSQL。
- **待你定**：“现在没有 CRD 了”——代码里 PredictiveScaler CRD、控制器、清单和 `--predictivescaler-crd`（默认开）还在，我没有动，先确认要怎么处理。

2026-10-31：删除 CRD（PredictiveScaler）
- **背景**：用户说“现在没有 CRD 了”，并选择“彻底删除 CRD 支持”。PredictiveScaler 只是把模块里已有的内容再写一遍，两处会不同步；operator 早就能只读平台模块（R21），CRD 路径成了第二套要同步维护的配置。
- **删掉了什么**：`pkg/operator/api/v1alpha1`（类型、deepcopy、API group）；`reconciler.go` 的 CRD 控制器（状态条件、事件、`SetupWithManager`）；Static 与 Prometheus 两个决策来源（`prometheus.go`、`kube_res_foresight_operator_prometheus_*` 指标）；Observe 模式；命令行 `--predictivescaler-crd`；每个 CRD 自带的平台地址、Secret 引用与超时；`deploy/operator/crd`、三个示例、Helm 的 `crds/`、`deploy/testbed/load-scalers.yaml`；RBAC 里对 `predictivescalers`、`secrets`、`events` 的权限；operator 冲突检测里“更早的 PredictiveScaler”。
- **现在是什么**：`controller.Scaler`（内存里的普通结构，`PlatformModule.Scaler` 每轮从平台模块构造）→ `Applier.Evaluate`（读目标、`CachingDecider`/`PlatformDecider` 问平台、`MakePlan`、经 scale 子资源写副本、上报）；`ModuleSync` 按平台设置的间隔逐轮评估；`--platform-url` 必填，没有它 operator 拒绝启动。`MakePlan` 和缓存、恢复、紧急扩容、设置刷新的行为不变（原单测按新类型移植，规则的用例全部保留）。HPA、KEDA 冲突检测保留。
- **清单与文档**：Helm 的 `platform.url` 变为必填（`required`），去掉 `predictiveScalerCRD`；纯清单 `manager.yaml` 带上平台参数和凭据 Secret 的挂载；README、NOTES、deploy/README、testbed 脚本与说明、AGENTS.md、control-plane 技能、代码地图都改成没有 CRD；较早的规格和需求文档（docs/0x、requirements 的几份）没有改写，只在开头加了一条 2026-10-31 的说明。官网 scaling 页同步并重新生成了 `site/`。
- **数据与迁移**：operator 不在集群里存任何东西，所以没有数据要迁移。集群里已有的 CRD 和 PredictiveScaler 对象没有任何东西再读它们，由部署者自己删除（Helm README 里写了命令，没有替你执行）。
- **验证**：`go build ./...`、`go vet`、`go test ./pkg/...` 通过（operator 的 applier、规则、缓存、设置、模块同步、指标、命令行都有用例；新增“没有任何自定义资源类型”“不给平台地址拒绝启动”“没有 `--predictivescaler-crd` 参数”）。**没有验证**：没有在真实集群里跑；没有用 Helm 渲染过 chart（本机没有 helm），`manager.yaml` 和 chart 模板是手改的；`controller-gen` 没有重新生成 `deploy/operator/rbac/role.yaml`，是照 `rbac.go` 的标记手改的。
- **没处理的既有问题**：`scripts/check-site.py` 报文档站“算法数量与 builtinBuilders 不一致”，在我动手前就是这样（A9 加了 model_service 之后没更新官网的“14 种算法”）。

2026-10-31：官网算法参数与配置手册
- 新增 14 种内置算法与模型服务的 15 篇双语参考页，覆盖 150 个参数条目；按实际注册 schema 写明参数类型、默认值、范围、单位、用途、历史要求、协变量、JSON 配置、调参与采用流程。模型服务额外给出后台微调示例，说明预测与微调、原生分位与保形校准的区别。
- 总览增加逐算法入口、步长与周期换算、平台级运行设置和外部模型说明；侧栏新增算法参数手册组，文章目录、翻页、搜索、复制与语言切换沿用原交互。每种语言共 27 篇文章，产物共 61 页；移动端长参数表横向阅读，参数名不拆行。
- 新增 `go run ./scripts/check-algorithm-docs`：对照实时注册目录检查参数覆盖，并用实际参数校验器构建所有双语 JSON 示例，不调用外部模型服务。站点检查区分 14 种内置算法与模型服务，新增各算法手册和总览链接检查。
- 验证：参数覆盖与所有示例校验通过；站点生成、61 页本地资源/锚点/双语目录检查通过；Chromium 覆盖新手册 30 个响应及 48 次双语、亮暗、桌面/手机布局，参数搜索、两份模型配置复制与语言/锚点保留通过，无页面或资源错误。技能同步检查通过。未执行平台业务测试，未推送或发布。

2026-10-31：首页 dashboard
- **做了什么**：新增首页（菜单码 `dashboard`，有这个菜单时登录后落在它上面）：一排数字（已启用/全部模块、四种运行模式各几个、需要关注几个、窗口内扩容/缩容次数、失败运行）、一张堆叠柱图（operator 已执行的扩缩容，按时间段累计，没有执行的时间段显示 0）、一个分页列表（需要关注的模块：异常标签、算法、推荐副本和时间、最近失败，操作“效果报告”跳到该模块的效果页，效果页读 `?module=`）。时间范围沿用统一的时间控件。
- **后端**：`GET /api/v1/dashboard?since_hours=`（默认 24，最大 720）；固定条数的查询，与模块数无关；只读。异常旗标：连续失败 ≥3 次、结果降级、推荐已过期、应有推荐却从未产生、已旁路；观察模式和不预测的模块不因没有推荐被标记。
- **验证**：`go test ./pkg/...`（`dashboard_test.go`、接口、落地页、菜单种子）、`vue-tsc`、语言包测试通过；在临时库（端口 20111）用 Chromium 看了中/英文 1440 宽和中文 800 宽，落地页是首页、数字/图/列表显示、无横向滚动、无控制台错误；把演示模块切到旁路后列表出现该行，点“效果报告”跳到效果页；之后已改回。没有真实集群，没有在 MySQL/PostgreSQL 上跑，也没有在用户自己的浏览器里看过。

2026-10-31：平台失联与恢复、离线记录、准入记录来源、Limit 系数
- **问题**：平台不可达且没有可用缓存时，operator 立即套兜底副本并扩容；平台恢复后只按“回答次数”判断，立刻缩容；上报失败的记录直接丢；准入记录没有能证明来源的字段；OOM 系数与 Limit 系数在模块设了 Limit 比例时会叠加。
- **失联与恢复（`pkg/operator/controller/cache.go`、`plan.go`）**：每个模块一个状态：`normal`→`cached`（缓存决策不到 TTL，只上调）→`holding`（无可用记忆：**当前副本原样保持，不套兜底**，`operator.degrade_hold_seconds` 默认 300 秒）→`degraded`（保持期满：兜底只上调、单步、两次至少隔 `operator.degrade_cooldown_seconds`）；平台回答后 `recovering`：下调要等连续 `operator.recover_answers` 次回答**并且**过了 `operator.recover_stable_seconds`（默认 300 秒）。三个新时间是系统参数，经 `/operator/settings` 下发。测试顺带抓到一个真缺口：缓存决策恰好满 TTL 时缓存判有效、`MakePlan` 判过期，会不经保持期直接套兜底，已改为严格小于 TTL。
- **离线记录不丢（`outbox.go`）**：上报先进发件箱再发送，平台不可达时留在队列（内存，`--report-spool-file` 可落到 emptyDir 文件，容器重启也在），恢复后按发生顺序补报，上限 10000 条，超出丢最老并计数；平台明确拒绝（400/404/409/413/422）的丢弃并计数，不堵后面的。Helm 与纯清单已加 emptyDir 和参数。
- **唯一关联字段**：执行记录 `record_id`（operator 生成，唯一索引，重发只存一条）＋`occurred_at`（动作时间，入库为 `created_at`）、`reported_at`、`decision_source`、`degrade_state`、`operator`；准入记录 `request_uid`（Kyverno 的 `request.uid`，唯一索引）＋`operation`，**没有 `request_uid` 的询问只回答、不记录**（Kyverno 策略两个文件已带上 `request_uid`、`operation`）。页面：执行记录页和准入记录页的列设置里可选这些列。
- **职责与边界**：operator 不连数据库（`TestTheOperatorHasNoPathToTheDatabase` 检查整棵依赖树：自己只能用 5 个包，不得出现 ORM、驱动）；只写 scale 子资源，不改 requests/limits（`TestScalingNeverChangesTheRequestsOrLimitsOfTheWorkload`）；准入记录只由 Kyverno 的询问产生。规则表和职责表在 `docs/02-系统架构.md` 三（附二）。
- **Limit 与 OOM 系数**：模块仍只配 request、比例和冷却；`limit = 最终 request × limit 比例`（10 GiB × 1.2 = 12 GiB）。OOM 系数只抬 request 的地板；模块设了 limit 比例时，地板基数取“工作负载上的 limit ÷ 比例”，不再把比例算进地板，也不会再乘到 limit 上。表单提示写明顺序。
- **验证**：`go vet`、`go test ./pkg/...` 通过（新增：状态机三个单测、`MakePlan` 保持/降级/步进、整段断线的端到端、发件箱的顺序/重启/拒绝/溢出、依赖树、不改 requests/limits、平台去重与动作时间、准入 uid、Limit/OOM 不叠加）；`vue-tsc`、语言包测试通过；临时库（20111）真 HTTP：设置下发、同一 `record_id` 发三次只存一条且按动作时间入库、无 `request_uid` 不记录、同 uid 只记一次，两个页面无控制台错误。
- **没验证**：真实集群和真实断线（operator 只用 fake client 与模拟平台验证）、Kyverno 真实的 `request.uid` 渲染、MySQL/PostgreSQL 上的唯一索引迁移、Helm 渲染（没有 helm）。旧行没有 `record_id`/`request_uid`（可空唯一索引）。已知取舍：任何一次连不上平台，之后都要过稳定期才能缩容（短暂抖动也会推迟缩容 5 分钟）。

2026-10-31：顶部 logo 视觉居中、登录页重排、OTP 切换不闪
- **logo**：左右不对称来自文字：末字母 `t` 在字形右侧留的空和图标自己的透明边都不在盒模型里，盒子居中不等于看得见的墨迹居中，且随字体变。现在运行时按实际字体（canvas 量最后一个字的右侧留白）和图标（量透明边）算出两边差的一半，整体平移，字体换了也成立；去掉了负字距和 `-1px` 的手工偏移。实测墨迹左右留白 10.5px / 10.5px（之前 8.75 / 9.25，在用户的字体回退下更大），亮暗两个主题一致。
- **登录页**：品牌（logo 56px、名称 28px、一行副标题）放到卡片上方居中，取代左上角的 26px/16px 小标识和 18px 口号；卡片标题 20px 中性色（原来是 18px 主色，和口号同级）；表单字号 14px、按钮 15px（全局 12px 是为密集列表设的，登录页是要读的）；卡片内边距原来写在一个不存在的类名上没生效，现为 28/32px。窄屏 390px 同样成立。
- **OTP 闪烁**：根因是路由 key 用路径，`/login/pwd-login` 到 `/login/otp-login` 被当成两个页面，整页带淡入淡出重新挂载。现在登录页的 key 固定，切换只换卡片内的标题和表单（0.14s 淡入），品牌区固定在顶部、不随卡片高度上下顶动。实测：切换后外壳还是同一个元素、整个过程不透明度最低 1、品牌区位移 0 次。
- **没验证**：用户自己的浏览器与字体（用上面的运行时测量兜底）；真实触发 OTP 的登录（用路由跳转模拟了同一个切换）。

2026-11-02：AI 助手（聊天，只读，可导出服务运行状态）
- **是什么**：新菜单「AI 助手」（权限码 `assistant`）和顶部栏右上角的机器人按钮：点开是浮在页面上的对话窗口（窄屏占满宽度），也可「整页打开」到菜单页。两处是同一个对话（`store/modules/assistant`，存在浏览器标签页里，平台不存，换人登录即清空）。用户用自然语言问，语言模型通过只读工具读平台已记录的数据后回答；让它「导出服务运行状态」，答复下面出现下载按钮，下载 Markdown 或 JSON；菜单页上方也有这两个导出按钮，不经过语言模型。
- **后端**：`pkg/assistant`（连接参数与校验、官方 `openai-go/v3` 客户端、6 个只读工具、状态快照与 Markdown 导出、工具循环）；`POST /api/v1/assistant/chat`、`GET /assistant/status`、`GET /assistant/export`。语言模型可换：任何兼容 OpenAI chat completions 协议的服务（改 `assistant.endpoint`），没做 Anthropic 原生协议。
- **配置**：四个普通系统参数（`assistant.enabled/endpoint/model/api_key`，默认关闭，系统参数页多了「AI 助手」分类），不另建页面。密钥 AES-256-GCM 加密入库、列表遮盖、回传掩码保持不变、清空即关闭助手；启用前三项必须填好。三个限额在 `timing`：请求超时 60 秒、一次提问最多读 6 次、回复 1500 token。顺带：系统参数页把 `sys.auth.access_token_minutes`、`assistant.max_reply_tokens` 这类名字里带 token/key 的非密钥也遮盖成圆点的老毛病改了（按名字结尾 password/secret/api_key 判断）；`/configs/:key` 现在允许 LDAP 参数、`assistant.model`、`assistant.api_key` 的值为空。
- **安全**：只有读；客户端只能发 user/assistant 消息（system/tool 被拒，防止从外面改规则）；工具返回当数据不当指令；工具结果超 16 KB 截断；回答在页面里先转义再渲染（不支持原始 HTML 与链接）；同时最多 4 个提问；密钥参数和对话的请求体不进操作日志（这也补上了 `ldap.bind_password` 以前经 `/configs/:key` 以明文进操作日志的洞）；导出文件不含密钥和语言模型地址。
- **验证**：`go vet`、`go test ./pkg/...` 通过（新增：真实 SDK 对假的 OpenAI 服务的协议测试、对话循环、工具失败回灌、读取次数上限、导出、历史校验、429/502、状态快照、密钥掩码与加密、操作日志）；`vue-tsc`、语言包与 Markdown 渲染测试通过；临时库真浏览器 27 项检查（假的兼容服务，要求密钥并做工具调用）：未启用时窗口说明原因，启用后提问→工具→回答，表格渲染成表格、`<script>` 显示成文字不执行，下载文件名与内容、无密钥，整页与窗口同一对话，慢回答显示「正在查询」，错误密钥在对话里说明且不含密钥，刷新保留、清空，系统参数页显示分类且密钥遮盖，窄屏 390px 窗口不溢出，无控制台错误。
- **没验证**：真实的语言模型（只用了假的兼容服务，真实模型的工具调用质量、费用没测）；Anthropic、Azure 等非 OpenAI 协议的服务；多副本部署下「最近读取」只代表本副本；MySQL/PostgreSQL。助手能看到全平台数据，没有按用户做数据范围（平台本来也没有）：谁有菜单谁就能问。

2026-11-02：AI 助手改版：连接放进菜单、开关管右上角、去掉整页、加技能（斜杠命令）
- **按反馈改了什么**：① 语言模型的地址、模型、密钥和三个限额不再是系统参数，改成菜单「AI 助手」里的**连接**（列表＋弹窗，样式同数据源连接，密钥加密不返回，同时只启用一个，弹窗里「测试连接」测的是表单当前内容）；系统参数只剩总开关 `assistant.enabled`。② 开关关闭时右上角的按钮和窗口都不出现（回到标签页时重读，打开着的窗口随之关闭；接口返回 409）。③ 整页版聊天去掉了，菜单页只管连接，对话只在右上角窗口里。④ 加了**技能**：输入框键入 `/` 弹出命令列表（↑↓、Enter、Tab、Esc），欢迎页是一键按钮。
- **技能**：不要语言模型的 `/report`（使用情况报告，近 24 小时，写进对话并带文档和 JSON 下载）、`/export`（导出运行状态文件），模型没配好也能用；要模型的 `/attention`（需要关注的模块及原因与建议）、`/outage`（operator 与平台失联、补报、降级检查）、`/actions [模块]`、`/effect <模块>`、`/admission`；`/help` 本地列出。参数清掉换行和控制字符、最长 100 字。
- **权限**：菜单 `assistant` 只管连接配置；聊天、技能、导出是按钮权限 `assistant:chat`（右上角按钮按它显示，ADMIN 角色自动有）。
- **升级**：旧的 `assistant.endpoint/model/api_key` 和限额参数在 `server --migration` 时搬进名为 `default` 的连接（密钥原样搬），再删参数。已在临时库上真走了一遍。
- **同时改的**：连接表单的 `api_key` 字段进操作日志前被遮盖（字段名规则加了 `api_key`）；系统参数更新接口不再给助手留特例。
- **验证**：`go vet`、`go test ./pkg/...`（新增：开关是唯一参数、连接校验与加密与不返回、同时只启用一个、测试用表单内容并用已存密钥、技能的直接与问模型两类、参数清洗、旧参数搬迁、权限种子、日志遮盖）、`vue-tsc`、语言包与渲染测试通过；临时库真浏览器 31 项（含：开关关/开按钮出现消失、/report 不问模型、命令列表与键盘、/effect 缺参数、/help、未知命令、/attention 由模型作答、连接页新增与测试（错误密钥报错、正确通过）、保存后只有一个启用、没有模型时命令分可用与不可用并给出配置入口、日志无密钥无对话、无控制台错误）。
- **没验证**：真实语言模型（只用假的兼容服务）；技能 `/attention` 等的措辞对真实模型的效果；多副本下开关的最多 10 秒延迟（系统参数缓存）。

2026-11-02：LLM 管理与 Skill 管理按参考图做（菜单「AI 配置」）
- **按参考图补的**：原来的单个菜单「AI 助手」改成目录「AI 配置」，下面两个页面：**LLM 管理**和**Skill 管理**（列表＋右侧抽屉，抽屉按参考图排布）。LLM 配置补上了提供商类型、启用和**默认**两个开关、描述，以及高级设置：超时时间（默认 90 秒）、跳过 TLS 验证、代理地址、自定义请求头（值加密、不返回）、自定义参数 JSON（不能覆盖 model、messages、tools、stream 等）、Temperature、最大 Tokens、上下文长度（对话超长时从最旧的消息开始丢）；多个 LLM 可同时启用，默认的那个答没有指定模型的提问和技能。Skill 管理：内置技能每个一行，可禁用、可指定用哪个模型（提示词只读）；管理员可以自己写技能（命令、标题、描述、参数不带／必填／可选、模型、提示词里用 `{{args}}`），写好后聊天窗口的 `/` 列表里就有，用它指定的模型作答。
- **没有照做的**：参考图的提供商下拉里有哪些我不知道，这里只有「OpenAI 兼容」一种（OpenAI、OpenRouter、网关、vLLM、Ollama、DeepSeek、通义兼容模式都走它）；Anthropic、Gemini 等原生协议没做，做的话是在提供商类型里再加一项和一个客户端。抽屉里启用和默认用开关（照图），列表里仍是状态标签。
- **权限与升级**：菜单 `ai-config_llm`、`ai-config_skill` 各管自己的接口，聊天仍是 `assistant:chat`；旧菜单 `assistant` 的授权带到两个新菜单，旧菜单删除；上一版的单个连接补上默认标记（没有默认时用最早启用的）。已在临时库上走过升级。
- **验证**：`go vet`、`go test ./pkg/...`（新增：高级设置各项校验与加密与掩码回传、请求头和自定义字段真的到达请求体、不被信任的证书只在跳过时通过、代理、历史裁剪、默认模型与技能指定模型、删除模型后技能回到默认、内置技能启停与不可删、自定义技能校验与参数清洗）、`vue-tsc`、语言包测试通过；临时库真浏览器 42 项：菜单结构、两个抽屉的全部字段、错误的自定义参数被拦下、错误密钥测试报错、测试用的是表单当前内容且请求里带了表单的模型、请求头、自定义字段、Temperature 和 Tokens、保存后默认标记移动且密钥与请求头值不外露、编辑时已存的显示为已存并自动展开设过的高级设置、七个内置技能、内置技能只读且不用模型、禁用后聊天里不再有、自定义技能用所选模型并把输入替换进提示词、普通提问走默认模型带它的 Temperature 和 Tokens、删除模型后技能回到默认、旧的整页地址已是 404、无控制台错误。
- **没验证**：真实的语言模型和 OpenRouter 等真实服务（只用了假的兼容服务）；SOCKS5 代理和真实的自签证书服务（代理和跳过证书用单元测试里的本地服务验证）；MySQL/PostgreSQL 上新增的列和表。

2026-11-02：AI 定时任务（框架：提示词＋计划，系统到点去问 LLM，回答发到邮箱）
- **是什么**：不是某个具体报告的功能，而是框架。任务＝提示词＋计划（cron，UTC+8，最短 1 小时）＋收件人＋语言＋可选模型。到点平台把提示词原样问 LLM（和聊天一样的只读工具），回答存成一次运行，再通过通知框架新增的邮件渠道发出。用户可以直接对聊天说「每周一早上 9 点把所有模块的使用状态发到我的邮箱」，助手用 `create_scheduled_task` 建好并说明下次运行时间；`/tasks` 看自己的任务；菜单「AI 配置 > 定时任务」（`ai-config_task`）给管理员看全部、增改、立即运行、读每次运行的回答。
- **怎么调度**：任务中心里播种了一个定时任务 `ai.schedule`（`@every 1m`），找出到点的任务，每个建一个作业 `ai.run`（幂等键＝任务＋计划时间）；运行是普通作业，有重试（2 次，60 秒起退避）和审计。**作业重试接着同一次运行**：已有回答不再问模型，发过的人不再重复发。平台停机错过的时间不补跑；上一次还没结束就跳过这一次。
- **邮件渠道**：`pkg/notify/email`，系统参数「通知」分类 `notify.email.*`（host、port、security＝starttls｜tls｜none、username、password、from、skip_verify、timeout_seconds）；密码加密入库、掩码展示；密码只在加密连接或本机上发出；头注入已防；未配置时运行失败并写明原因。
- **安全边界**：聊天里创建的任务只发到创建人自己的邮箱（模型写的收件人被忽略）；定时运行里没有任务工具，任务不能创建任务；每人最多 20 个、提示词 2000 字、最短间隔 1 小时；工具返回的收件人是掩码。
- **验证**：`go vet`、`go test ./pkg/...` 通过（新增：邮件渠道对本地假 SMTP 服务器的 none/TLS、证书校验、拒绝登录、明文不发密码、地址与头注入；任务的页面增改删与校验、聊天创建只发本人、没有身份或没有邮箱不创建、只能列出和删除自己的、到点才排且只排一次不补跑、运行成功发邮件、作业重试不重复问不重复发、模型失败可重试而未配置不重试；迁移里的菜单与 `ai.schedule`）、`vue-tsc`、语言包测试；临时库真浏览器 20 项：SMTP 参数与密码掩码、菜单、聊天创建任务（模型想发给别人也只发给本人）、`/tasks`、列表、计划太频繁被拦并说明原因、好的计划显示接下来的时间、非法邮箱被表单拦下、页面创建、立即运行经任务中心真的发出一封邮件（只一封，内容是模型用工具后的回答）、运行记录里读到回答和收件人、逾期三天的任务由 `ai.schedule` 在约 30 秒内排上并发出、下次时间跳到明天而不补跑、无控制台错误。
- **没验证**：真实的语言模型和真实的 SMTP 服务（只用了假的）；MySQL/PostgreSQL 上新增的表；多个作业进程同时跑时靠幂等键避免重复，没有压测过；邮件只有纯文本（Markdown 原样），没有 HTML 渲染。

2026-11-02：官网与 README 同步近期功能
- 新增 AI 助手与 Skill、LLM 连接配置、AI 定时任务与邮件、首页与运行概览四篇双语指南；说明聊天入口与权限、无需模型的技能、默认/指定模型、高级设置、自定义提示词、任务计划与时区、收件人范围、SMTP、运行记录和重试。明确资源查询与个人任务管理的操作范围，语言模型与时序模型分别管理。
- 更新效果报告、Pod·小时与容量 SLO、变更预览范围；将 Operator 说明更新为缓存→保持→降级→恢复状态机，补充离线记录和 emptyDir 持久范围、请求 UID 与执行去重、Limit 与 OOM 系数。同步首页功能入口和 README，移除退役演示流程。每种语言 31 篇文章，产物 69 页。
- 验证：站点生成与 69 页资源/锚点/双语目录检查、15 类算法及模型服务的参数示例校验、Pages 工作流检查、技能同步检查通过。Chromium 检查 62 个文章响应、56 次双语亮暗桌面/手机布局、SMTP 搜索、Skill 提示词复制、语言与锚点切换、首页新入口和无脚本阅读，无页面或资源错误。没有连接真实 LLM/SMTP，没有运行平台业务测试；本地提交，不推送或发布。

2026-11-02：本地项目统一改名为 kube-res-foresight
- 品牌、Go 模块与导入、命令、环境变量、HTTP/WS 协议标识、指标、前端与 SVG 文件名、官网、部署路径及两侧技能同步改为新名称。命名约定为 `kube-res-foresight`、`KUBE_RES_FORESIGHT_*`、`kube_res_foresight_*`。
- 升级兼容：新环境变量优先，保留 `KUBE_RESOURCE_FCST_*` 和更早的 `KUBEFORECAST_*`；默认 SQLite 新文件不存在时优先读旧项目文件，不搬动数据；保留 JWT、加密密钥和时区的值。新增参数优先级、凭据解密、旧数据库和时区兼容测试。API/WS 客户端和监控查询需按 docs/renaming.md 同步切换新标识。
- 验证：`go test -p 2 ./pkg/... ./cmd/... ./scripts/check-algorithm-docs`、`go build ./cmd/...`、`go vet ./pkg/... ./cmd/...` 通过，CLI help 显示新名称；前端类型检查、21 项单测与生产构建通过；69 页官网与算法参数检查、技能同步检查通过。Windows 文件保留原换行方式，diff 检查允许 CRLF。
- 提交按改名拆分：原有和并行产生的业务修改保留在工作区，前后端只暂存名称变更；未提交的平台 Helm/Grafana 工作没有纳入本次提交。未操作集群，未推送。
- GitHub 仓库已改名，本地 origin 与官网仓库链接统一为 cylonchau/kube-res-foresight；仓库与 Pages 配置见 docs/renaming.md。

2026-11-02：聊天窗口可调大小与放大、邮件参数补全与测试邮件、Grafana 看板与指标补充、平台 Helm Chart
- **聊天窗口**：右上角窗口可以拖左边、下边或左下角改大小（最小 360×360，记在浏览器里），标题栏「放大／还原」在占满右侧（从顶栏下到页底）和原来的小窗口之间切换，放大状态也记住；窄屏不变（占满宽度）。
- **邮件参数**：`notify.email.*` 八项一直在系统参数里，但分散在多页里不好找。现在：搜索 `notify.email` 一页看全；安全方式是下拉（STARTTLS／TLS／不加密）；端口是数字框；密码是掩码；列表上方新增「发送测试邮件」（`POST /configs/notify-email/test`），用刚保存的参数给指定地址发一封，失败时原样显示邮件服务器的回答（保存后最多 10 秒生效）。
- **指标补充**：平台新增 `scaling_actions_24h`（模块、动作、结果）、`scaling_last_report_age_seconds`、`scaling_degrade_state`（降级状态）、`jobs`（任务中心近 24 小时按类型和状态）。
- **Grafana**：`deploy/grafana/kube-res-foresight-dashboard.json`，33 个面板：总览、历史与趋势（每个预测指标一个面板：采集值与预测峰值）、算法排行（得分、WAPE、峰值低估、使用中的算法、回测）、算法运行（预测／采集／回测次数与耗时、任务中心）、扩缩容记录与 operator 状态（期望／当前／就绪副本、动作、24 小时记录、降级状态、决策年龄、对平台的请求）。说明见 `deploy/grafana/README.md`。
- **Helm**：`deploy/helm/kube-res-foresight`（平台：Deployment、配置、密钥（自动生成并在升级时保留）、迁移（钩子 Job 或 init 容器）、Service、Ingress、PVC、ServiceMonitor、10 条告警、Grafana 看板 ConfigMap、`helm test`），文档在该目录 README（参数、安装、升级、卸载）。
- **验证**：`go vet`、`go test ./pkg/...` 通过（新增：抓取里的扩缩容记录与任务计数、测试邮件接口对本地假 SMTP）、`vue-tsc`、语言包测试；临时库真浏览器 16 项（拖动改大小、放大／还原与记忆、八项邮件参数同页、安全下拉、测试邮件成功与失败）；Prometheus 2.55 + Grafana 11.3 容器里 33 个面板的全部查询都能执行，有数据的面板能画出来；Helm 3.16 在本机 Docker Desktop 集群真实安装：PostgreSQL（钩子 Job 迁移）和 sqlite（init 容器、PVC、重启保留数据）都跑通，`helm test`、`helm upgrade`（密钥保持不变）、`helm uninstall`、集群自带的 Prometheus 抓到了 ServiceMonitor、告警规则过 `promtool`；用仓库自己的 Dockerfile 构建了镜像。
- **没验证**：MySQL 只渲染未安装；多个副本；真实 Ingress 控制器；公共镜像仓库（没有）；告警阈值和排行条的颜色没有在真实负载下看过；Grafana 里「备份、回测、回退、冲突、发件箱、决策来源」这类只在事件发生时才有数据的面板只验证了查询能执行。

2026-11-02：官网功能架构与运行逻辑
- 新增系统架构与运行逻辑两篇中英文指南，覆盖系统总览、功能模块、准入与副本执行边界、预测/评估/执行刷新循环，说明存储、可选模型与观测反馈。
- 四类原创 SVG 图按功能职责组织，支持缩放、适宽、全屏与打开原图，适配亮暗主题、移动端和无脚本阅读；接入侧栏、搜索、首页入口与 Pages 源文件触发。
- 验证：站点生成、73 页资源/锚点/双语目录检查、算法参数文档校验、JavaScript 语法和 Pages 工作流检查通过；Chromium 检查中英文、亮暗主题与 1440/1024/390/320 宽度共 32 种布局，以及图形交互、搜索、语言/锚点切换、无脚本阅读，无文字溢出及页面/资源错误。未更改平台业务逻辑，未推送或发布。

2026-11-02：分位数全部可配置（不再写死 P50/P90/P95/P99）
- **指标来源的统计方式和合并方式**：以前只能选 avg、p50、p90、p95、p99、max、sum、last（后端校验和前端下拉都是固定的）。现在除 avg、max、sum、last 外，写成 `p` 加数字即可，任意数值：p40、p41、p42、p95、p99.9（大于 0 小于 100，最长 8 个字符，因为库里是 8 个字符的列）。数据集页的两个下拉可以直接输入后回车；填错时接口和页面都说明原因。采集时同一步长内样本的合并方式（aggregation）同样支持。
- **决策里原来写死的 P90 变成三个系统参数**（整数百分数，1–99，默认 90，系统参数页立即生效）：`forecast.lead_percentile`（提前量：实测 Pod 就绪时间和迟到余量）、`forecast.judge_percentile`（效果报告里「迟到时长」「峰值低估」两个指标）、`forecast.uncertainty_percentile`（动态副本计算里用多高的低估分位数放大预测峰值）。指标的 `key` 还叫 `late_p90_seconds`、`peak_under_p90`（接口约定不变），但响应里带 `percentile`，页面和说明文字按实际数值显示（例如 P41）。
- **外部预测服务的 `service_quantile`**：以前只能填 0 或 0.5–0.99，现在 0.01–0.99 都可以（0.4 也行）。服务要能按这个数值回答；平台把数值原样发给它。`hist_percentile`、季节档案的 `percentile` 参数本来就是 1–100 的自由数值。
- **这些都不是 Prometheus 函数**：历史分位数、`hist_percentile`、指标来源的统计和合并都是平台用 Go 对已存的样本自己计算；只有写在查询里的 PromQL（`histogram_quantile`、`quantile_over_time`）才由 Prometheus 计算。
- **验证**：`go vet`、`go test ./pkg/...` 通过（新增：任意分位数及单调性与非法写法、合并方式、模型校验、提前量与延迟指标按给定分位数计算、系统参数读取与钳位）、`vue-tsc`、语言包测试；临时库真浏览器与接口 17 项：p40/p41/p42/p99.9 存取、p0/p100/p/ninety/过长被拒并说明原因、下拉里输入 p43 成为选项、把 `forecast.judge_percentile` 设成 41 后延迟报告的指标带 `percentile: 0.41`、说明里是 P41。
- **没做／没验证**：只支持整数百分数的系统参数（没有 P99.9 这样的小数；来源的统计方式支持小数）；决策里的目标值（例如「迟到 P90 不超过 60 秒」的 60 秒）仍是常量；外部预测服务是否支持某个具体分位数没有真实服务可测；`kube_res_foresight_*` 导出的是最新值，不是分位数。

2026-11-02：官网文案清理与 Helm 部署说明
- 中英文架构标题统一为“系统架构 / System architecture”，移除设计来源、绘制说明和重复导读，保留产品能力与必要的使用限制。
- 安装文档补齐平台与 Operator 的 Helm 命令、SQLite 与外部数据库配置、已有 Secret、监控开关、升级和卸载行为；参数与路径核对仓库 Chart。
- 验证：站点生成和 73 页检查、Pages 工作流、算法参数文档检查通过；Chromium 检查双语/亮暗/1440、390、320 宽度共 12 种布局，标题、Helm 目录锚点与页面资源正常；20 个 shell 代码块通过 bash -n，双语 YAML 示例解析通过。本次未执行集群安装，未推送或发布。

2026-11-02：统一仓库链接与旧名称清理
- 官网配置、双语部署源文档和生成页面的仓库地址统一为 cylonchau/kube-res-foresight；更新改名说明与当前状态，品牌校验脚本直接断言当前名称。
- 验证：版本管理文件中旧名称匹配为零；站点生成与 73 页检查、Pages 工作流检查、相关 JavaScript 语法与技能同步检查通过。未运行平台端到端测试，未推送或发布。

2026-11-02：前端与平台自动 Release 工作流
- 新增 .github/workflows/release.yml，v* 标签自动拉取独立前端仓库并执行类型检查、单元测试和生产编译；前端产物一次构建，供平台各目标统一嵌入。输出独立前端 tar.gz，以及 Linux/macOS/Windows × amd64/arm64 的平台与 Operator 包，汇总 SHA256SUMS 发布到 GitHub Release。
- 手动分支运行仅上传 Actions Artifacts，标签运行发布对应 Release；前端提交可由输入或 FRONTEND_REF 指定，私有仓库使用只读 FRONTEND_READ_TOKEN，build-info.json 保留实际前后端提交。仅发布任务具有 contents:write。README 增加使用与独立前端部署说明。
- 验证：actionlint、工作流 YAML/依赖/权限/六目标与 shell 语法检查通过；前端类型检查、21 项单元测试与生产构建通过；真实前端归档及版本信息验证通过；Linux amd64 平台与 Operator 编译通过，并确认平台二进制嵌入首页和版本信息。云端矩阵与实际 GitHub Release 上传尚未运行；未推送或创建标签。

2026-11-05：固定算法、评分看上升窗口、需求对比与估算（A1–A4、B1–B4）、HTML 邮件
- **A1 固定算法**：模块固定到某个算法时，所有已启用的算法加上指定的那个都运行、评分、出图，只有指定的决定推荐（`ForecastModule.AlgorithmDecides`；其他在选择表里不可选，原因写“模块固定为 X”）。指定的算法不再要求回测晋升，也不因「落后」被剔除，不套最低综合分。
- **A2 不立刻回退**：固定算法暂时没有可用预测时，沿用上一次由算法给出的值（降级码 `held_last`，说明写到几点），期限是它自己最新预测之后 3 倍 TTL（`FixedGraceFactor`），之后才走兜底；预测过期的判定对它也放宽到 3 倍 TTL。只沿用上一次由算法给出的字段，不沿用固定时段、兜底或旁路的值。
- **A3/A4 评分**：评分除了最近 6 个窗口，再从历史里选至多 6 个「峰值比前一个窗口高出至少 15%」的窗口回放评分（`eventWindows`，`DefaultEventWindows`、`EventMinRise`），评分明细标 `event`/`rise`，评分页显示其中几个是上升窗口。目的是让能预见日高峰的算法不被平稳时段里「沿用最后值」的 Naive 压住。合成日高峰负载的单测：只看最近窗口时 Naive 不输，加上上升窗口后季节算法胜。
- **B1–B4 需求**：推荐详情带 `need`：副本数、单 Pod CPU、单 Pod 内存各有算法需求（套模块上下限之前）/推荐/当前/上下限，总 CPU、总内存，被下限抬高或被上限压低时给出 `lower_min`/`raise_max` 建议，近 24 小时 CPU 预测反推的建议上下限；前端 `need-compare.vue`，建议的上下限可一键写回模块。`GET /modules/:id/need`（`Service.Estimate`）只读、不存推荐，模块停用或只观察也能答，模块列表有「需求」按钮，所以配置前就能看需求。
- **D1 HTML 邮件**：AI 任务的报告如果是 HTML 页面（含被 Markdown 代码块包着的），按 multipart/alternative 发出：纯文本在前、HTML 在后，保留标题、表格、颜色；`<script>`、`<iframe>` 等被丢掉。
- **顺带**：删除指标时一并删除按它的 key 存放的预测、评估、回测、训练记录（key 会被下一个同类型指标重用，以前新指标会继承旧指标的预测）；折线图请求等待上限从 60 秒放宽到 6 分钟；推荐详情里的降级原因译成中文；历史页说明没有算法曲线的原因，副本数曲线缺失也给出原因。
- **验证**：`go test ./pkg/...` 全部通过（新增：固定模式跟随与沿用上次结果、事件窗口选择与 Naive/季节算法对比、需求在上下限之前读取与观察模式估算、邮件 multipart 与 HTML 转换、删除指标清理）；前端 `vue-tsc`、lint 通过。**没有在浏览器里看过**需求对比表、模块「需求」按钮和评分页的新文字；没有用真实负载验证新评分是否改变你的 Naive 排名；没有真实发过 HTML 邮件。
- **没做（本条之后补了的见下一条）**：C1–C3 多集群（模块名全局唯一、没有集群维度，Operator 按命名空间加工作负载找模块，要改数据库和 Operator，需先定集群是一个标签还是独立记录）；需求里的建议上下限只有动态副本且写了 Pod CPU 请求的模块才有，且只按 CPU 预测反推（不含内存和吞吐约束）；评分的上升窗口权重与普通窗口相同，切换裕度未改；这些提交都没有推送，需要重新构建并部署。

2026-11-05（续）：周期覆盖门槛、需求三项分开、短窗口趋势加阻尼
- **起因**：一段关于「缓慢爬升、夹杂突然下降的内存」的建议：当前用量、预测、安全余量要分开；季节画像只有覆盖多个独立周期、且回测优于基线才参与决策；P90 画像不能当「接下来实际会用多少」；加短窗口趋势加阻尼。对照代码：EWMA、快升慢降（Pod 规格下降要等 24 小时，副本下降要多步确认，短期修正默认不跟随下降）早就有；缺的是这三项。
- **周期覆盖门槛（R23）**：学周期的算法（seasonal_naive、seasonal_profile、MSTL、带季节项的 Holt-Winters 和 Theta，包括被短期修正包着的）只有历史覆盖至少 `forecast.min_seasons`（系统参数，默认 3，1–30）个它学的最长周期才有决策资格；不够就写「周期是 x，历史只有 y 个，需要 z 个」。基线的 seasonal_naive 也受约束，固定模式指定的算法不受限。这也挡住了我上一条加的「上升窗口」评分的一个风险：只见过一两天的季节算法凭那几天的高峰赢得回测。
- **三项分开（R23）**：`need.parts` 给出当前用量（实测）、预测（写明算法；百分位类、峰值包络、分位目标的算法标「偏保守（P90）」，说明它不是预期用量，也不表示内存 limit 已安全）、安全余量（系数、来源、多出几个副本）和单 Pod 承载；图例里偏保守的算法也标出。
- **短窗口趋势加阻尼（damped_trend）**：EWMA 水平＋最近 `window_steps` 步的 Theil-Sen 中位数斜率，斜率乘 φ 逐步衰减，最远到 `水平 + 斜率·φ/(1−φ)`；下降斜率默认不跟随（`down_share`=0），预测不超过窗口最高值的 `cap_ratio`（1.5）倍，不低于 0。几十个样本就能用，不认周期。它是候选算法，要回测胜过基线才被采用，不是默认依据：我没有照建议把「短期跟踪」设成默认，因为它预见不了上涨开始之前的突发，也认不出每天的高峰，平台靠提前量、实时负载兜底和紧急扩容处理突发。中英文参数手册页、总览表和站点已更新（站点检查 77 页通过，算法文档检查 16 项通过）。
- **验证**：`go test ./pkg/...` 全部通过（新增：周期覆盖门槛与固定算法豁免、需求三项的拆分与相加、百分位说明偏保守、damped_trend 的斜率收敛与封顶、孤立尖峰和骤降不带偏斜率、下降不跟随、参数校验）；前端 `vue-tsc`、lint 通过。**没有在浏览器里看过**新的三项区块和图例标记，没有用真实负载看 damped_trend 在回测里能不能胜过 Naive，也不知道你的内存曲线那些孤立高峰是什么。
- **没做／限制**：孤立高峰要先排查（要你那条曲线的原始数据，判断是真实负载、采集问题还是指标口径）；`forecast.min_seasons` 对 combination 不生效（它的成员用默认参数，成员里的季节算法没有单独检查）；damped_trend 的窗口按步数算，换步长要重新调；新算法默认不启用，要在算法管理页启用。提交没有推送，需要重新构建并部署。

2026-11-06：单 Pod 的 CPU 和内存按工作负载总量摊到 Pod 上，历史图的预测副本数支持内存
- **Bug**：指标映射层级是 workload（总量）时，决策把预测总量当成单个 Pod 的 CPU/内存，再被模块上限夹住：需求对比里出现「单 Pod CPU 需求 53 核、总 CPU 1007 核」，推荐被压在 6 核上限（总 53 核的负载）。副本数一直按总量算，不受影响；以前推荐的单 Pod CPU/内存对 workload 层级的来源都是错的（模块只推荐、没执行时没有造成影响）。
- **修复**：`recommend.go` 里，每种来源全是 workload 层级的资源，把候选值除以它摊到的副本数（刚决定的副本数，没有就用在跑的）再决定单 Pod 的值；未夹的需求按需要的副本数摊。来源是 pod/container 层级或混合层级的不变。三条旧测试把总量当单 Pod 值，改成显式声明 container 层级；新测试用 24 核总量验证单 Pod = 总量÷副本数、不被 8 核上限夹。
- **顺带**：历史图的「预测副本数」以前只有 CPU 预测有，现在内存预测在模块是动态副本并填了单 Pod 内存请求时也有；缺什么会在图的工具栏用 ⚠ 说明。
- **验证**：`go test ./pkg/...` 全部通过；没有在你的真实数据上看新的单 Pod 值。预期：CPU 总需求约 53 核、19 个副本时，单 Pod 约 2.8 核，内存约 3 GiB（受上下限和 24 小时规格保持影响，实际推荐值可能暂时不变）。
- **没做**：来源混合层级（有的是总量有的是单 Pod）的资源仍按原逻辑；没有告警提示「你的 CPU/内存指标是总量层级」。

2026-11-06 续：需求对比里「当前用量」和「预测」要是同一种资源，规格保持要写出来
- **Bug 1**：需求拆开看里，「当前用量」取的是需要副本最多的那一种资源（内存 50099Mi），「预测」取的却是决定副本的约束（CPU 39 核），两项是不同资源，放在一起没法比。现在 `LiveDetail.Resources` 记每种资源的实测，`partsOf` 取与预测同一种资源的那一项；没有同一资源的实测才退回另一种，并带 `other_resource` 提示。
- **Bug 2**：推荐的单 Pod CPU 6 核、内存 6442Mi 远高于算法需求 2.34 核、2999Mi，看起来是错的。原因是 Pod 规格保持（变化不超过 20% 保持；降低要等规格稳定 24 小时）把上一版错误值留住了。现在 `NeedField.Held/HeldLimit` 记「规格保持」，需求表的推荐列带「规格保持（降低要等 24 小时）」标签。这个保持的是修复前算出的旧值，规格稳定期满后才会降下来。
- **没改**：「+8」本身。12→20 是 CPU 预测峰值 39 核（单独要 14 个）× 余量 1.40（来源是 seasonal_profile 近期实测低估，多 6 个）；每次最多加几个由模块的 `scale_up_max_step` 限制，默认 0 = 不限。seasonal_profile 取的是同一时刻各天的 P90 绝对值，对内存这种随发布漂移的负载，曲线会有孤立的尖峰和凹坑，这是算法的性质，没有改。
- **验证**：`go test ./pkg/forecastsvc/` 通过（新增两条：当前用量与预测同一资源、规格保持的说明）；前端没有在浏览器里看，没有跑构建。

2026-11-06 续：时间段扩缩容（定值 / 至少 / 至多）与模块固定副本数
- **现状发现**：模块里已有固定时段，后端能处理每周重复（跨午夜）和一次性，但页面只能建一次性的，重复的只能走接口；副本数只有「定值」一种，生效时完全盖过算法。
- **做了**：① 时间段加 `replica_mode`：`fixed`（原行为）、`min`（至少）、`max`（至多），后两种让算法照常算，只是把副本数抬高/压低到时间段的数（`decision.ApplyReplicaWindows`，在上限处理之后、模块上下限之前；多个至少取最大、多个至多取最小、至少高于至多以至少为准；定值时间段和旁路不被改）。② 模块加 `fixed_replicas`（>0 时副本固定为它，来源 `fixed_count`，不由算法决定，度量压力不抬高；定值时间段更优先，至少/至多时间段仍在它之上生效）。③ 前端时间段编辑器重写：每周重复（选星期 + 每天起止时间）或一次，每段选方式、副本数、CPU、内存；模块表单加「固定副本数」；决策说明的时间段表带方式；`reason.ts` 翻译新原因，并能翻译用「; 」连起来的复合原因里的已知句子。新增列 `module_period.replica_mode`、`forecast_module.fixed_replicas` 由 AutoMigrate 补。
- **验证**：`go test ./pkg/...` 全部通过，新增 `pkg/decision/replica_windows_test.go`（至少/至多/定值/跨午夜/多时间段/模块上下限/固定副本数优先级）和 `forecastsvc/replica_windows_test.go`（算法、时间段、固定副本数一起用的整条推荐）；前端 `vue-tsc` 只剩一个 node_modules 的已有错误，没有在浏览器里看，没有跑构建。
- **没做/注意**：已有的每周重复时间段在页面上之前是「只列出」，现在可以编辑，保存会按页面上的值整条覆盖；页面上的「一次」用浏览器时区、「每周重复」用模块时区；时间段的 min/max 目前不影响 operator 的冷却和步长限制（那是执行层，还是按 `scale_up_max_step`）；预览（`preview.go`）和评分回放没有套用时间段。

2026-11-06 续：单 Pod 的 CPU/内存按目标利用率定大小，OOM 保护写进需求表
- **Bug**：副本数是按「模块填的 Pod 规格 × 目标利用率（如 4 核 × 0.7）」算的，可单 Pod 的 CPU/内存却是「总量 ÷ 副本数」，没有除利用率，所以出现「单 Pod 2.89 核、总 CPU 46 核，都比现在（4 核、48 核）小」却「副本 12→16 扩容」，读起来像该缩容。两个数用的不是同一个假设。
- **修复**：副本数是动态求解的（目标利用率在 0~1 之间）时，每个 workload 总量来源的单 Pod 值 = 它分到的负载 ÷ 目标利用率，并取代余量系数（一个值不叠两层余量）；没有目标利用率或不是动态副本时仍按余量系数。`perPodInputs` 多了 `util` 参数。按这个口径，40 核总量、16 个副本、利用率 0.7 的单 Pod 约 3.6 核，与副本数是按 4 核 Pod 算的一致。
- **需求表**：内存被 OOM 保护抬高时，推荐列带「OOM 保护」标签（`NeedField.Floored`）。上一版加的「规格保持」标签也在同一列。
- **没查清**：截图里推荐 6 核 / 6442Mi（都是模块上限）、需求 2.89 核 / 3774Mi。原因要么是规格保持（降低要等规格稳定 24 小时），要么是内存的 OOM 保护；没有这次推荐的详情我无法确定，部署带标签的版本后需求表会直接写出来。
- **验证**：`go test ./pkg/forecastsvc` 通过（新增 `TestAPodIsSizedForTheTargetUtilizationOfTheReplicaCount`）；没有在真实数据上看新的单 Pod 值；前端 `vue-tsc` 只剩 node_modules 的已有错误，没有在浏览器里看。

2026-11-06 续：仅推荐模式下，规格保持不留比在跑的还高的值
- **Bug**：需求表里单 Pod CPU 当前 4 核、算法需求 2.55 核，推荐却是 6 核（「规格保持：降低要等 24 小时」），总 CPU 因此 +88%。保持的是上一次**推荐**的 6 核（更早的错误推荐留下的），可在「仅推荐」模式下推荐从来没有被应用，在跑的是 4 核。保持一个比在跑的还高、比需求高得多的值，等于在预测要缩的时候推荐加。
- **修复**：`resourcespec.go` 的 `inForce`：仅推荐模式下，保持的值不超过模块里填的 Pod 请求（在跑的规格，0 = 不知道则不限）；准入、自动模式下上一次推荐就是被应用的，不变。按这个口径，这个例子在保持期内推荐 4 核（= 当前），24 小时期满后降到 3 核（模块下限，算法需求 2.55 低于它）。规格有变化时保持计时重新开始，所以到 3 核最多还要再等 24 小时。
- **内存那一行**：需求 5432Mi、推荐保持 6442Mi（变化 15.7%，在 20% 内），是对的；总内存 +25% 是副本 12→15 带来的，副本数由内存约束决定（当前用量 58567Mi、预测 57035Mi，按 4509Mi 一个 Pod 要 13 个，加余量 2 个）。
- **顺带**：需求表下面「近 24 小时 CPU 预测需要几个副本」的说明翻成中文。
- **验证**：`go test ./pkg/forecastsvc` 通过（新增 `TestARecommendationNeverKeepsAValueAboveWhatRuns`）；前端 `vue-tsc` 只剩 node_modules 的已有错误，没有在浏览器里看。没有在真实数据上验证这条推荐会变成 4 核。

2026-11-06 续：历史图的悬浮提示、30 天的坐标轴、「15 个副本怎么来的」
- **悬浮提示**：ECharts 的 axis 提示只列「在鼠标位置正好有点」的曲线，实际值每分钟一个点、预测几分钟一个点，网格不一致，所以鼠标落在实际值的点上时，别的算法就掉出去了，只剩实际值和实际副本数（固定算法时尤其明显）。改成自己找：每条曲线在鼠标时刻前后找最近的点（容差 = 2 个桶或 1.5 倍该曲线的点间隔），都列出来；实际副本数取该时刻生效的那一档。蜡烛图模式不变。
- **坐标轴**：最近 30 天时刻度每天一个，标签却只有时钟（「06:00」「07:00」重复）。现在 `axisTimeLabelFor`：显示的跨度超过 3 天只写日期，1.2~3 天写日期加时钟，一天内和以前一样；跨度取数据范围乘当前缩放比例，缩放后会跟着变。
- **15 个副本**：需求拆开看里加一行「现在 12 个副本的 Pod 已用到 X%，目标利用率是 Y%」（`NeedParts.CurrentUtil/TargetUtil`，用与预测同一种资源）；单 Pod 承载以前显示原始字节数（4728000000），现在带单位并写明是 Pod 规格乘目标利用率。历史图工具栏加 ⓘ，写明图上「预测副本数」的公式，并说明它和决策不是同一个公式（图里只乘模块余量系数，决策用该算法近期实测低估的余量）。
- **一致性**：模块没填目标利用率（0）时，求解器按 100% 算一个 Pod，而历史图和建议的上下限按 70%；现在图和上下限也按 100%，与推荐一致。填了的模块不受影响。
- **验证**：`go test ./pkg/forecastsvc` 通过；前端 `vue-tsc` 只剩 node_modules 的已有错误；悬浮提示和坐标轴没有在浏览器里看。

2026-11-06 续：「规格保持」写清楚
- 需求表的「规格保持（降低要等 24 小时）」只说了一半。现在标签带上「规格从 X 起没变」（`NeedField.HeldSince`，取规格上次变化的时间，24 小时从它起算），表下加一段说明：为什么规格不来回变、增加立即、降低要稳定满设定小时数、变化在设定比例内不动、仅推荐模式下保持的值不超过在跑的规格。
- 截图里第 418 版仍是推荐 6 核（需求 1.78 核、当前 4 核）：它是 `inForce` 修复（`2527cd8`）部署前生成的快照，快照存下来不会重算；要等部署后的下一轮推荐才会按「不高于在跑规格」重算。没有在部署后的版本上验证过；如果部署后新的快照仍是 6 核，先看模块的模式是不是「仅推荐」（修复只对仅推荐模式生效）。

2026-11-06 续：官网算法页补原理、示例与引用，新增 SMTP 配置页，LDAP 补完整示例
- **算法页**：16 个算法（含 model_service、combination）的中英文页都加了三节：「原理与公式」（公式、每个参数怎样进入公式、为什么这样设计、局限）、「计算示例」（数据、参数、逐步代入、结果）、「来源与引用」（论文、书、VPA/Autopilot、arXiv 等，以及本实现与原方法的差别）。model_service 没有公式，写请求、答复和平台怎么读。
- **示例的数字是真算的**：`pkg/forecast/docs_examples_test.go` 用真实代码跑每个示例并断言页面上的数（还核对了几处手算：Theta、岭回归、EWMA 偏差修正、组合权重、KNN 权重），model_service 对着一个替身 HTTP 服务验证请求体、鉴权头、分位读取和负值截断。改算法后示例不再吻合会让测试失败。示例里的参数 JSON 也被 `scripts/check-algorithm-docs` 按真实校验器构建（160 个参数项、32 页通过）。
- **新增页面**：`smtp`（邮件（SMTP）配置）：参数表（默认值、范围）、加密与密码何时发送、按常见邮件服务填写的示例、邮件长什么样、测试邮件按钮、逐条错误的原因。内容对着 `pkg/notify/email` 的实现写，不是凭印象。`ldap` 页加了 OpenLDAP 与 AD 的完整配置示例和「alice 登录时发生了什么」的逐步说明。`ai-tasks` 里「邮件为纯文本」已过时（HTML 邮件做过），改成准确的说法并链到 SMTP 页；`administration` 也链到 SMTP 页。
- **验证**：`go test ./pkg/forecast`、`go run ./scripts/check-algorithm-docs`、`python scripts/build-site.py`、`python scripts/check-site.py`（79 页）通过。没有在浏览器里看页面的排版（表格、公式块、移动端），也没有人对论文引用逐条核对出版信息：作者、期刊、卷期页码是凭记忆写的，arXiv 编号和 FPP3 链接是常用的已知地址；发布前建议抽查几条。
- **不是**：没有新做任何算法，也没有改 SMTP/LDAP 的行为。

2026-11-19：P9 成本闭环的执行计划（只有计划，没有任何代码）
- **起因**：用户给了一份方案，要把平台定位从“预测 CPU、内存”升级为“Kubernetes 资源成本优化与容量决策”（FinOps + 资源优化 + 容量规划），核心 KPI 是“在不损害业务性能的前提下节省多少钱”。我把方案对照现有代码和规则整理成 P9（C0～C8），写进 [cost-closure-p9.md](../.agents/skills/requirements/references/cost-closure-p9.md)。
- **对照现有实现的结论**：方案的七个模块里，智能资源决策、自动执行与安全控制、资源诊断的一部分已经有（副本求解、单 Pod 规格与保持、OOM 地板、准入、operator 冷却与降级、容量 SLO 与 Pod·小时）；**成本中心、节点与容量优化完全没有**（平台没有价格、成本或节点概念），效果验证缺基线与成本，预算预测缺节点规模与费用（还依赖没开始的 B3 告警）。
- **没有照搬的**：①“HPA 控制副本”：副本只由 operator 写，不把 HPA 当执行后端；②“跨集群优化、规格选择”：项目是单集群，不在 P9 内；③方案里的金额和百分比是界面示意，不当作产品数据；④“已实现节省”不接受预计值，必须有节点小时或账单依据，还加了“预计节省”这个口径，避免把情景说成账单。
- **要你决定（D1–D7，未决不开发）**：价格来源（建议手填节点价格表 + 可选 OpenCost，账单只做手工录入核对）、节点数据来源（建议先用 kube-state-metrics，亲和性/PDB 需要 operator 只读上报，要动 RBAC）、基线窗口、首页是否替换、模拟器保真度（结果标乐观上界）、自动执行与回滚、币种。详见规格“待你决定”表。
- **改了的文档与技能（两边已同步）**：新增 `requirements/references/cost-closure-p9.md`；`requirements/SKILL.md` 与 `acceptance.md` 加 P9 入口和验收口径；`integration-decisions.md` 记规划扩展与七项待决；`official-sources.md` 加 OpenCost、Karpenter、Kubernetes 资源管理三条（均标“按目标版本核实”）；`control-plane` 写节点与成本的边界；`admission-safety` 写成本方案不越过安全底线；`model-evaluation` 写四个财务口径与基线；`AGENTS.md` 加一段规划说明。本文第 4 节新增 P9 行。
- **没做**：没有写任何 Go 或前端代码，没有新增表、接口、菜单或页面；OpenCost 的指标名、Karpenter 的行为都没有核实，只是列为待核实的资料；P02～04 和真实环境验证仍是更靠前的缺口（P9 的所有包也只能用合成数据验证）。没有提交。

2026-11-19 续：P9 C1～C4（价格与成本、浪费诊断、候选方案、节点装箱模拟）
- **起因**：用户要求把 C1～C4 做完；D1–D7 没有逐项答复，所以按计划里的建议默认值做（手填价格规则、节点数据来自 kube-state-metrics、不做 operator 只读上报）。
- **做了**：`pkg/cost`（价格规则、成本分摊、用量分位、浪费诊断、候选、节点装箱模拟、从 kube-state-metrics 读集群，都是纯函数）；`promclient.QueryVector`；价格规则表 `cost_price_rule` 和四个系统参数（`cost.datasource_id`、`cost.cpu_share_percent`、`cost.candidate_margin_percent`、`cost.idle_percent`）；`forecastsvc` 的 `CostOverview`、`CostModules`、`Simulate`；接口 `/api/v1/cost/{prices,overview,modules,simulate}`；菜单 `forecast-results_cost`；前端页面「预测结果 → 成本与浪费」（一个视图，价格规则、详情、模拟是弹窗，没有页签）。口径、与原计划的差别、没验证的见 `cost-closure-p9.md` 末尾「C1～C4 实际实现」。
- **有意不同于原计划**：候选档位不含规格保持时间；候选证据没有 OOM、节流次数；模拟结果标「估计」而不是「乐观上界」（贪心装箱不保证上界，我上一版的措辞是错的，已改）；没有做 OpenCost 来源和 operator 只读上报。
- **验证**：`go test ./pkg/...` 通过，新增 `pkg/cost`（价格匹配与优先级、守恒、分位、候选属性、模拟、快照读取）、`forecastsvc/cost_test.go`（金额、没有价格或集群时只给资源量、没有推荐/请求/样本、外部控制器、模拟、不写任何表）、`handle_cost_test.go`、`promclient.QueryVector`、菜单种子；`GOOS=linux` 构建通过；前端 `vue-tsc`、eslint、`pnpm run build`、locale 与单元测试通过。
- **没验证／限制**：**页面没有在浏览器里看过**（没渲染过，没点过任何弹窗）；kube-state-metrics 的指标名和标签是按 v2 的资料写的，没有对着真实环境验证，集群快照只用假的查询答案测过；没有 MySQL/PostgreSQL；没有真实用量和真实账单；模拟没有亲和性、拓扑分布、PDB、真实 tolerations，ReplicaSet 到 Deployment 靠去掉哈希；金额按 730 小时一个月、CPU/内存各占节点价格的 50%（可调）估算，是假设不是测量。
- **没做**：C5 节省台账、C6 SLO 保护与回滚、C7 的完整成本总览、C8 预算预测；operator 只读上报节点；OpenCost 来源；官网没有写成本页。没有提交。

2026-11-19 续：阶段调整，P10 资源超配分析与可观测大盘（只有计划，没有代码），P9 成本暂缓
- **起因**：用户给了新阶段需求（资源超配分析与可观测性系统升级）和一组参考大盘截图：系统内大盘、Grafana Dashboard、Controller 上报集群与工作负载配置、本地持久化、多周期 CPU/内存/JVM 真实超配分析、LLM 周期建议；明确**本阶段不引入预测模型**，**成本相关内容暂时移除并重新规划**，只出独立成本模块需求表。
- **做了（文档，没有代码）**：新增 [overprovision-p10.md](../.agents/skills/requirements/references/overprovision-p10.md)（现状对照、参考截图到我们做法、A0～A6 工作包、A2 的公式和阈值提议、待确认的 E1～E10、验收与验证方式）和 [cost-module-requirements.md](../.agents/skills/requirements/references/cost-module-requirements.md)（独立成本模块需求表：数据来源、字段、计算依据、实现方式、待确认的 F1～F7、P9 已有代码对应）；cost-closure-p9.md、AGENTS.md、`requirements`/`control-plane`/`admission-safety`/`model-evaluation` 技能、验收参考、融合约定、代码地图和本文第 4 节都改成“当前是 P10，P9 暂缓”。
- **对照现有代码的发现**：operator 的 RBAC 只有 deployments、statefulsets、HPA、KEDA、leases，没有 nodes、pods、daemonsets，所以 Controller 上报要新增只读权限；现有 Grafana 看板只覆盖平台和 operator 自己的 45 个查询；JVM 指标种类有 Heap Used/Max、Non-Heap Used、GC 暂停、线程数，没有 Committed 和 GC 次数；平台没有集群级的持久化。
- **与已做工作的冲突**：P9 的 C2、C3 把“平台的推荐值”当安全值，那是预测算法的结果，违背“本阶段不用预测”，要用 A2 的公式重做；`pkg/cost` 里的 kube-state-metrics 快照读取和分位数 `UsageOf` 与成本无关，A2 会复用，需要从成本包里拆出。
- **参考截图里没照搬的**：顶部“负载分析 / 资源大屏”和“Top 10 / 命名空间占比”“单 Pod / 全副本”的切换（用户的页面规则禁止页签含分段切换，改成下拉）；所有金额口径和“降本”字样；平台预测副本的显示。
- **用户的答复（同日）**：E10：成本代码从产品面拿掉、代码保留；E2：operator 只读，**产品只做节点相关的配置，Pod 信息只统计已配置的模块**（所以 E3 也定了：工作负载只统计模块，不自动发现全部）。其余 E1、E4～E9 还没答复。
- **A6 已做（移出成本产品面）**：去掉菜单种子并把 `forecast-results_cost` 放进已退役菜单（旧库升级时删掉）；不再注册 `/api/v1/cost/*`；`CostPriceRule` 不再进迁移（新库没有 `cost_price_rule` 表）；四个 `cost.*` 不再播种；页面从 `views` 移到 `web/src/parked/cost`，去掉路由和菜单标题；`pkg/cost` 等代码都留着，测试照跑。验证：`go test` 通过 migration、timing、model、forecastsvc、app/...、cost；前端 `vue-tsc`、eslint、locale 测试、`pnpm run build` 通过，重新构建没有把路由生成回来。**没有跑实例确认菜单确实消失**；已经跑过带成本菜单迁移的库要再跑一次 `--migration` 才会删掉菜单行。
- **没做**：任何 P10 的 A1～A5 代码；Grafana 的 JSON 没写；没有提交。

2026-11-19 续：整理 P11（AI 资源智能分析与对话、异步计算与 502/504 治理），只有计划，没有代码
- **起因**：用户给了两份需求：AI 重新规划为“Kubernetes 资源智能分析与决策引擎”（8 个能力、P0 到 P2 优先级、核心原则：不直接执行资源修改、不重复开发预测）；AI 对话页面与性能优化（独立页面、悬浮窗共享会话、Tool Calling、持久化；502/504 全链路、异步任务、进度、缓存、前端体验、超时治理、可靠性），并补充要求 AI 权限与审计、异步任务状态与生命周期、502/504 验收指标。让我按现在的内容和进度整理。
- **做了（文档）**：新增 [ai-and-performance-p11.md](../.agents/skills/requirements/references/ai-and-performance-p11.md)：把两份需求合并去重成 AI-1～14、PF-1～11 并逐项对照现状；现状证据表；502/504 全链路检查清单（8 层，每层写了现象、线索、验证办法）；异步任务状态、转换和字段；AI 权限与审计表；AI 八个模块的落地方式与依赖；T1、T2 两条轨道的 B0～B6、C1～C6；与 P10 合并的总体顺序；验收指标；待确认的 G0～G9。AGENTS.md、`requirements` 技能、验收参考、融合约定和本文第 4 节同步；P10 的 A5 并入 P11 的 C6。
- **对照代码的发现**：对话只存浏览器 `sessionStorage`，不入库，操作日志也明确不记它（与“持久化”“审计”直接冲突）；前端请求统一 60 秒超时；Helm 的 `ingress.annotations`、`gateway.timeouts` 都是空的，用网关默认值；主服务没有设 Read/Write 超时；手动流水线步骤（上限默认 300 秒）、变更预览（60 秒）、AI 对话（一次提问最长 90 秒 × 7 = 630 秒）都是同步请求，大于 60 秒就会被前端或网关先断；助手包里没有按角色过滤数据的代码；任务中心的 `Job` 有认领、心跳、重试，没有进度、取消、去重；算法结果、评分、评估、回测已入库；实时推送是 WebSocket。
- **要先说清楚**：“同步长请求最可能是 504 的来源”是我从代码和配置推出的假设，**没有看到你的网关日志，也不知道出问题的是哪几个接口**；验收指标的数值是提议，现在没有任何基线测量。
- **和 P10 的关系**：T1（性能与异步）不依赖 P10，502/504 是线上问题，建议先做；T2 的对话部分（C1、C2）用现有工具就能做；分析类工具和引擎（C3～C6）依赖 P10 的 A1、A2。
- **要你确认**：G0～G9；最先要的是 G0（出问题的接口路径、时间、网关日志、Pod 重启记录），其次是 G1（会话入库、只有本人可见，会改变“对话不入库”的现有设计）。
- **没做**：任何 P11 代码；没有测任何耗时基线；没有提交。

2026-11-19 续：P11 的 B0、B5、B6 第一部分（504 的诊断与配置、前端体验），根因未定位
- **起因**：用户要求先完成“1（504）”和“7（前端体验）”，并且 1 的配置要在系统设置里配置；同时要求系统参数页的“参数名称”一列只留标签。
- **做了（后端）**：新增系统参数 `http.gateway_timeout_seconds`（60）、`http.slow_request_seconds`（3，0 关闭）、`ui.request_timeout_seconds`（60）、`ui.request_retries`（1）；慢请求日志的阈值改读系统参数，并单独记“客户端或网关在回答之前断开”的请求（带请求号、路由、耗时）；每个响应带 `X-Request-Id`；任何 `context deadline exceeded` 回 504、说明和 `X-Timeout-Source: platform`，不再是 500；手动流水线步骤、变更预览、评分、AI 提问的预算压在“网关超时 − 5 秒”之内；登录用户可读 `http.*`。
- **做了（前端）**：请求层读这些参数（超时、网关、重试），已知长操作用“网关超时 + 10 秒”；超时、断网、网关错误各一句说明并带请求号；GET 在 502/503/断网时按参数自动重试（超时和 504 永不重试）；变更预览和评分显示已等待秒数并可取消（取消断开请求，平台随之停止，离开页面也取消）；系统参数页新增“接口与超时”分类，“参数名称”一列只留分类标签；Helm values 在 ingress 与 gateway 旁写明要把同一个数填进 `http.gateway_timeout_seconds`。
- **验证**：`go test ./pkg/...`、`GOOS=linux` 构建；前端 `vue-tsc`、locale 测试、24 个单元测试、`pnpm run build` 通过。详见 [ai-and-performance-p11.md](../.agents/skills/requirements/references/ai-and-performance-p11.md) 末尾“已做的第一部分”。
- **没验证／没做**：**没有在你的网关后面试过，根因没有定位**（G0：出问题的接口、时间、网关日志仍待你提供）；前端新行为没在浏览器里看过，没有注入 502 试过重试；手动流水线步骤被压到 55 秒是“先于网关停下并说明原因”，不是“能跑完”，能跑完要靠 B1（异步任务）；AI 提问仍是同步请求（C5 才是解决）；分批加载与逐步展示、聊天可停止没做；数据库连接池、Prometheus 并发、平台资源限制没核对；没有提交。

2026-11-19 续：P11 增加“AI 业务感知能力”（C3 调整、C7～C11），只有计划，没有代码
- **起因**：用户补充“AI 业务感知能力修复”：系统能力注册、按权限与当前页面注入上下文、Codex CLI 反代兼容检查、统一 AI 适配层（反代不支持 Tool Calling 时由后端走受控的结构化任务路由）、业务数据真实关联、会话上下文持久化、能力验证。目标是无论走反代还是标准 API，AI 都理解系统功能并真的调用已有业务分析能力，而不是只能普通聊天。
- **查了什么**：平台这边读了 `pkg/assistant`（用 openai-go 的 Chat Completions，工具是手写的一组只读工具，系统提示是静态的一段话，前端只送消息和语言，没有页面、对象、权限，连接测试带一个 `ping` 工具）；反代那边读了 `openwebui-codex/codex-api/server.mjs`（仓库之外，只读代码，没运行，没登录）。
- **关键发现**：Codex 反代只有 `/v1/chat/completions`、`/v1/models`、`/v1/usage`，**忽略 `tools`、不返回 `tool_calls`**，回答只有文本且 `finish_reason` 恒为 `stop`，没看到对 `tool` 角色消息的处理。所以平台的工具对这条连接完全不可用，这就是“AI 只能普通聊天、不知道系统功能”的直接原因。平台现有的连接测试只验证“服务接受 `tools` 参数”，不验证会返回 `tool_calls`，“测试通过”是误导的。反代是带自己工具的代理（`codex exec`，有沙箱设置），能在容器里执行命令，要核对沙箱只读、容器里没有凭据（G10）。多轮靠“聊天 → codex 线程”的对应关系续线程，条件含系统消息的哈希（我从代码推断），所以对这类反代，动态内容要放进用户消息，系统消息保持不变。
- **做了（文档）**：[ai-and-performance-p11.md](../.agents/skills/requirements/references/ai-and-performance-p11.md) 新增“AI 业务感知能力”一节：需求对照 AW-1～7、Codex 反代检查结果表、三种工具模式（`native`、`text` 文本协议、`router` 规则路由）和 `tool_mode` 探测、能力注册表与覆盖检查测试、上下文注入（功能清单、当前对象、不能做的事，有 token 预算）、业务对象与指标（不让模型写任意 PromQL）、验收矩阵、C3 调整与 C7～C11、G10～G15；总体顺序改成先做 C3、C8、C7、C9。AGENTS.md、`requirements` 技能、验收参考和本文同步。
- **没做**：任何代码；没有运行 Codex 反代，没有登录，所以“它不支持工具调用”是读代码的结论，**没有实测**；没有核对反代的沙箱设置；真实反代的验证只能你在自己的环境里手动走一遍；没有提交。

2026-11-19 续：G0 的答复与 B0 的处理（历史数据页、预测结果、扩缩容记录的 502/504，预测表太大）
- **G0 的答复**：历史数据页（dashboard）、预测结果、扩缩容记录等出现 502/504，用户判断是 PostgreSQL 里的预测数据太多。
- **读代码的发现**：`forecast_prediction` 每次运行每个算法每个点每个分位数一行，估算每模块每天十几万行（假设数字，不是实际值）；历史页的 `compare` 在一个同步请求里依次读 Prometheus 实际值、副本数、PostgreSQL 预测，耗时是三者之和；预测查询按目标时间范围取数，但三个索引都不能按目标时间走，所以不管窗口多短都要读完该模块该指标的全部预测再过滤，还读两遍；`/predictions` 精确 `COUNT(*)` 加混合方向排序（网页没调用）；每小时清理是一条几亿行上的 `DELETE`，大事务和死元组会拖慢同库所有页面；扩缩容记录表应该比预测表小得多，更可能是被连累（推断）；`compare` 处理器把超时当成 400 报给前端。
- **改了**：新索引 `idx_prediction_target`（PostgreSQL 用 `CREATE INDEX CONCURRENTLY` 在迁移前建，不阻塞写入，中断留下的无效索引会重建）；`compare` 的三项读取并行，支持 `predictions=false` 与 `actual=false`+`bucket_seconds`，响应带 `timings_ms`，慢阶段写日志；前端历史页先画实际值、再单独加预测，预测失败有提示和“重试预测”，删除写死的 6 分钟超时；`BadRequest` 里的超时统一回 504+原因；`/predictions` 和扩缩容记录的总数最多数到 10 万行（`total_capped`）；预测清理改成每批 1 万行、不超过新系统参数 `forecast.prune_budget_seconds`（120 秒）。
- **验证**：`go test`（新增：索引列顺序、受限计数、分批删除与预算、forecasts-only 模式与网格对齐、`BadRequest` 超时）、Linux 构建；前端 `vue-tsc`、locale 测试、24 个单元测试、`pnpm run build`。**全部只在 SQLite 上**；PostgreSQL 的并发建索引、查询计划、清理分批没跑过；前端两步加载没在浏览器里看过。
- **还要你决定／提供**：预测数据本身太多怎么办（缩短保留期、疏化旧数据、少存、分区、长窗口实际值改读本地样本），见 P11 文档 B0 一节；请在 PostgreSQL 上跑文档里的 5 条只读查询并贴出历史页 `compare` 响应里的 `timings_ms`，部署后先在低峰期跑 `--migration` 建索引。
- **没做**：疏化旧数据、分区、改读本地样本；扩缩容记录的关键字 `LIKE` 查询没改；其他列表的计数没加上限；没有提交。

2026-11-19 续：P11 的 C3、C8、C7、C9（AI 业务感知）
- **起因**：用户要求先做“AI 业务感知”四个包，更新技能与进度，并提交。目标：让 Codex 反代这类忽略 `tools` 的服务也能读到平台数据，而不是只能普通聊天。
- **做了**：能力注册表（每个工具的说明、读的接口、相关页面；能力清单与 `describe_capabilities` 由它生成，新增 `list_algorithms`、`get_module_recommendation`）；工具按用户权限过滤（同一套 Casbin 策略，管理员放行，开发者凭据按所给权限，未知状态拒绝；模型点名无权工具与不存在一样，规则路由也读不到）；连接新增 `tool_mode`（auto/native/text/router）和探测（先给工具看是否返回 `tool_calls`，再看是否能按提示里的 JSON 协议写计划，结果入库，改地址/模型/所选方式重新问），测试连接返回并显示模式；文本模式的计划经校验后才执行（只读白名单、参数须为对象、一次 3 个、轮数上限、格式错纠正一次），结果作为数据放在用户消息；路由模式按中英关键词和页面读至多 2 个工具；聊天请求带页面上下文，平台确认用户能看对象后告诉模型，并注入功能清单（约 800 token）、不能做的事和去哪里做；文本与路由模式的系统提示不含时间和页面，保持同一个会话。前端：LLM 表单增加“取数方式”，聊天带当前页面和地址里的模块。
- **验证**：`go test -p 1 ./pkg/...` 全部通过（`pkg/app` 单独跑过，整体并行时因本机内存不足编译失败，不是代码问题）、`GOOS=linux go build ./pkg/... ./cmd/...`；前端 `vue-tsc`、28 个单元测试（含新增的页面上下文）、oxfmt。新增测试覆盖：模式探测与保存、计划校验、权限过滤（原生/文本/路由三种）、页面上下文与注入文本的清理、授权器、注册表覆盖检查。**没跑 `pnpm run build`**，没在浏览器里看过新的表单与聊天。
- **没验证／没做**：**没有接真实的 Codex 反代，也没连真实模型**，反代能否按 JSON 计划回答只能你在 LLM 管理里点“测试连接”看结果；Casbin 只用内存策略测过，没用真实数据库里的策略；定时任务运行没有用户，不做权限过滤；规则路由只是关键词；LLM 列表没有“取数方式”列；C10（业务对象与 P10 分析工具）、C11（真实服务验证清单）、C1（会话持久化）没做；G10（反代沙箱）用户答复：反代是另一个项目，不在这里，这里只管 LLM 管理里的 API，所以已从待办里去掉。

2026-11-19 续：G10、G1、G2 的答复
- **G10**：Codex 反代的沙箱与凭据属于另一个项目，不在这里；这里只有 LLM 管理里配置的 API。纯 API 能工作，经反代的 API 不能工作，对应 C8 的取数方式，不处理反代那一侧。
- **G1、G2**：会话入库；保留期存到系统管理（系统参数）里。C1 可以开始，只是还没做；正文只有本人可见、管理员只看审计元数据，是文档里的建议，用户没有单独确认。

2026-11-19 续：P11 的 C1（会话持久化）
- **起因**：用户答复 G1、G2（会话入库；保留期存到系统管理），要求先完成 C1。
- **做了**：会话与消息两张表；只有本人能读写（别人的 id 是 404，开发者凭据和定时任务没有会话）；接口列/建/读/改名/删/批量删，聊天与命令带 `conversation_id` 时模型的历史由平台从库里读，问题与回答（或失败原因）一起存，没问出去的请求不留痕；每人 200 个会话、每个 400 条消息；系统参数 `assistant.conversation_retention_days`（默认 90，1～3650）由 `ai.schedule` 作业每小时清理；窗口里“新对话”和“历史会话”（列出、打开、重命名、删除）；权限加进 `assistant:chat` 按钮的接口列表。
- **验证**：`go test -p 1 ./pkg/...` 全部通过；前端 `vue-tsc`、28 个单元测试、oxfmt。**没跑 `pnpm run build`，没在浏览器里看过，只在 SQLite 与假语言模型上测过。**
- **没做**：C2 独立对话页面；C4 管理员只看审计元数据；窗口里没有搜索框；默认 90 天没有依据，只是起点。

2026-11-19 续：P11 的 C2、C4（独立对话页面、权限与审计），C5、C6 因依赖未做而没做
- **起因**：用户答复审计保留期默认 15 天，要求 C2、C4、C5、C6 先完成依赖再做本体。
- **做了**：C2 对话页面（菜单 AI 配置 > 对话，会话列表加对话，和悬浮窗共用一个 store）；C4 审计表、每个发给模型的问题一条记录（谁、来源、页面、模型与取数方式、耗时、token、读了哪些工具、被拒绝的工具，（之后改为含问题与回答，见 2026-11-19 末尾条目））、审计页面（菜单 AI 配置 > 审计，多条件过滤）、系统参数 `assistant.audit_retention_days` 默认 15 天，每小时与会话一起清理；`Completion` 带上服务返回的 token 数。
- **验证**：`go test -p 1 ./pkg/...` 见下一条总验证；新增 6 个审计接口测试（记录内容与不含正文、被拒绝工具、失败与未发出的问题、命令来源、过滤、保留期）；前端 `vue-tsc`、28 个单元测试、oxfmt、eslint。**没在浏览器里看过两个新页面，没跑 `pnpm run build`。**
- **没做**：C5（依赖 B1 异步任务框架，未开始）、C6（依赖 P10 的 A1、A2，未开始，而 P10 的 E1、E4～E9 还没答复）；G8 的脱敏开关；审计的定时任务来源只有代码路径、没有单独的测试。

2026-11-19 续：P11 的 B1、B2（第一部分）与 C5；C6 的依赖（P10 A1、A2）没做
- **起因**：用户要求 C5、C6 先完成依赖再做本体。C5 依赖 B1，已做；C6 依赖 P10 的 A1（数据采集与持久化）、A2（超配分析引擎），它们又在等 A0（E1、E4～E9 未答复），没做。
- **做了**：异步任务框架（任务表与事件表；建在现有任务中心上，有认领、心跳、过期恢复；排队、取消、重试、去重，每人最多 5 个未结束；只有本人可见；保留期系统参数 `assistant.async_retention_hours` 默认 72 小时）；AI 提问改成排队加轮询（`POST /assistant/chat/async`，页面每秒读进度，显示正在读哪个工具，可停止，刷新后接着读），任务里用提问者的权限并写审计。
- **验证**：`go test -p 1 ./pkg/...` 全部通过（新增异步接口测试）；前端 `vue-tsc`、28 个单元测试。**测试直接调用作业执行函数，没有走真实调度器的认领与恢复；没在浏览器里看过；没跑 `pnpm run build`。**
- **没做**：SSE 与逐字输出；手动流水线、变更预览等接到异步框架；B3 缓存、B4 持久化；P10 A1、A2；C6；G8 脱敏开关。

2026-11-19 续：P11 的 B0～B6 剩余部分
- **起因**：用户要求把 B0～B6 的部分完成项做完。
- **做了**：数据库诊断页与接口（连接池等待数、大表大小与行数、索引用量、正在执行的语句、谁写得最多）；**修了连接池配置不生效**（配置文件的 `max_open_connection`、`max_idle_connection` 原来没被读到，PostgreSQL 的 Helm 也没传，现在都生效，并新增 `postgresMaxOpenConnection` 等值）；模块的长步骤可作为后台任务（评分页已改用）；大表列表的总数最多数到 100000。
- **注意**：升级后 MySQL 的连接池从 25／10 变成 Helm 里写的 100／50；请确认数据库的最大连接数。
- **验证**：`go test -p 1 ./pkg/...` 全部通过、Linux 构建；前端 `vue-tsc`、oxlint、28 个单元测试。**诊断的 PostgreSQL／MySQL 语句没跑过，Helm 模板没验证，页面没在浏览器里看过。**
- **没做**：B0 根因（要你的数据）、B3 缓存、B2 的 WebSocket、B5 其他页面的分批加载、扩缩容记录关键字查询、Prometheus 并发与资源限制核对。

2026-11-19 续：B0 按用户给的线索治理（预测结果、推荐和执行里查询数据库时间太长就大量 504）
- **起因**：用户答复：不能测就按他说的做——这两个菜单下的页面，数据库查询时间一长就 504。
- **做了**：读请求时限（`http.list_query_seconds` 默认 30，小于网关超时；到点取消数据库语句并由平台回 504 说明原因，不再让语句在网关切断后继续占连接）；没给时间范围的文本搜索只读最近 7 天（`http.list_search_days`）；算法运行状态的汇总默认只读最近 24 小时（`http.summary_window_hours`）；翻页深度上限 20000 行；9 个复合索引（PostgreSQL 上并发建）；训练记录总数有上限；页面提示读了多久。
- **验证**：`go test -p 1 ./pkg/...` 全部通过、Linux 构建；前端 `vue-tsc`、oxlint、28 个单元测试。**没有在 PostgreSQL 上用 EXPLAIN 验证索引和查询的效果，没在浏览器里看过提示。**
- **注意**：升级后第一次 `--migration` 在大表上建索引（不锁写入，占 I/O，低峰期做）；文本搜索默认只读 7 天，要搜更早的需给时间范围。
- **没做**：效果报告与排行的聚合查询；PostgreSQL 上的实际效果要靠你部署后看“数据库诊断”页和 504 是否还在。

2026-11-19 续：P11 的 C1 扩展、C6、C10、C11、G8，和代理模式的会话窗口
- **起因**：用户要求 C1、C6、C10、C11、G8 都做，并把会话窗口做成功能多的代理（agent）模式。
- **做了**：G8 脱敏（系统参数 `assistant.redact_names`，把模块名、命名空间、工作负载名换成别名再发给模型、回答里换回来，审计带标记）；C1 扩展（存提问时的页面与对象、工具结果预览）；C6 模块资源分析工具（复用成本诊断代码，不含金额，判定界限是系统参数）；C10 指标目录工具与两个接口；C11 手动清单；窗口改成代理模式（实时步骤、可展开的步骤、上下文条、起手问题、复制、重新回答）。AI 仍只读。
- **验证**：`go test -p 1 ./pkg/...` 全部通过、Linux 构建；前端 `vue-tsc`、oxlint、eslint、30 个单元测试。**没在浏览器里看过代理窗口；没接真实模型；脱敏只用假服务验证过。**
- **没做**：P10 的 A1（节点与集群采集）、A2 的公式（E4）、A3 大盘、A4 Grafana；C6 的周期报告落库与展示；C10 的节点与未配置模块；这些在等 P10 的 E1、E4～E9 答复。

2026-11-19 续：审计里看对话、业务角色 BIZ、实时输出（流式），和一个权限写法的错误
- **起因**：用户要求审计里可以看到用户对话（去掉“看不到用户说了什么”那句）、生成只有模块管理／预测结果／执行与推荐／AI 对话的业务角色、对话要像 Codex 一样实时输出。
- **做了**：审计记录存问题、回答和步骤预览，审计页点“查看”看全文，可按问题搜索；迁移创建角色 `BIZ`，每个菜单带自己页面用的接口，测试逐条核对；**发现并修了权限里 `x*` 写法不匹配 `x/5` 的问题**（原有的模型、技能、任务种子和新加的接口都改成 `x` 加 `x/*`）；回答流式输出（后台任务存已写的文字，页面 0.4 秒读一次，服务不支持流式时回退）。
- **验证**：`go test -p 1 ./pkg/...` 全部通过；前端检查通过。**没有用 BIZ 账号在浏览器里走过；没对着真实模型或反代试过流式；没在浏览器里看过打字效果。**
- **注意**：持有审计菜单的人能读到所有用户的问答；升级后 `--migration` 会创建 BIZ 角色并刷新菜单接口。

2026-11-19 续：角色不能编辑、用户不能授权，和所有列表页的操作列检查
- **原因**：用户页、角色页、操作日志页的行按钮和表头按钮，要在菜单下面有对应的 BUTTON 权限（`authorization:user:edit`、`authorization:role:edit`、`system:operation-log:clear` 等）才会出现；**迁移从来没有播种过这些权限**（只能在菜单管理里手建），数据库里没有它们，所以角色页没有编辑／设置权限／删除，用户页没有编辑／重置验证码／删除，只剩下不依赖权限码的“禁用”。
- **做了**：迁移现在在对应菜单下播种这 10 个按钮权限（位置 header 或 row、按钮类型、各自需要的接口），管理员角色拿到全部；有测试（挂在哪个菜单下、位置、接口、管理员持有、重复迁移不重复）。**升级后要跑 `--migration`，并重新登录，路由里的按钮才会更新。**
- **列表页检查**（按页扫了 21 个有操作列的页面）：操作列都固定在右侧、宽度由按钮文字算出、按钮都是 tiny、编辑是实心主色、删除是红色；发现并改了：角色页和用户页的操作列按钮会换行（缺 `wrap: false`）、选择列宽度是 48（其他页是 42）、审计页的操作列宽度是写死的 90（改成按文字算）。**没有在浏览器里逐页量过列宽，只检查了代码；其他页的 ID 列宽有 70 和 80 两种，没有改。**

2026-11-19 续：B0、B6 的剩余部分
- **发现**：存活探针 `/healthz` 和就绪探针 `/readyz` 原来是同一个函数，都查数据库；数据库慢时存活探针失败，kubelet 重启 Pod，在途请求全部 502。已拆开：存活只回答进程在不在，就绪和启动才查数据库（3 秒内）；探针超时 5 秒。
- **做了**：Prometheus 整个平台的并发闸门（`forecast.prometheus_total_concurrency` 默认 8）；HTTP 服务器的请求头与空闲超时、停机等待 40 秒；Helm 的 `terminationGracePeriodSeconds` 和 `goMemLimit`；效果报告各部分并行读取并带耗时；超时、并发与资源限制总表（../.agents/skills/requirements/references/timeouts-and-limits.md）。
- **验证**：`go test -p 1 ./pkg/...` 通过；**没有在真实集群和网关后面验证，Helm 没渲染过**。
- **B0 根因仍未确认**：要你在 504 发生时贴诊断页、`timings_ms`，并看 Pod 的重启和 OOM。

2026-11-19 续：P10 A2 超配分析引擎和 A3 资源大盘
- **起因**：用户要求完成 A2、A3。A2 的依赖 A1（operator 只读上报）没做，E1、E4～E9 也没答复，所以只补了 A2 需要的一小部分：用平台已存的样本和模块上记录的请求，不读集群；E4、E6、E7 按建议值做，全部做成系统参数。
- **做了**：`pkg/overprovision` 纯函数（七个窗口、分位数、CPU 与内存的建议值公式、限流与 OOM 保护、分级、可信度、风险、移动平均 `MA5@5m` 这样的标签带步长、公式和代入的数）；表 `overprovision_analysis`（每次分析每个窗口每个资源一行，保留 90 天）；12 个系统参数；定时任务 `forecast.overprovision`（每 6 小时）；接口 `GET /overprovision`、`POST /overprovision/run`、`GET /modules/:id/overprovision`；页面“预测结果 > 资源大盘”（汇总卡、可回收资源排行图、筛选、工作负载表、详情窗口：图、分位数、公式、依据、JVM、历史）；业务角色 BIZ 的种子带上这个菜单。
- **验证**：`go test -p 1 ./pkg/...`；前端 `vue-tsc`、oxlint、eslint、30 个单元测试；在真浏览器里（临时库、5 个合成模块）打开页面、立即分析、看汇总与排行与表、打开详情并滚动。**发现并修了**：国际化文字里的 `@` 被当成链接语法，详情窗口整个不显示；图的移动平均标签被抽稀改成了 `MA5@35m`（现在先按窗口步长算再抽稀）；图上的请求线和建议线画不出来（图表钩子没有注册标线组件）。
- **没做**：A1 的 operator 上报、集群与节点表和卡片；A4 Grafana 与深链；公式和阈值没有真实数据验证；没在 PostgreSQL、MySQL 上跑；没用 BIZ 账号走过页面。
- **注意**：升级后要跑 `--migration`（建表、播种菜单和任务）；已有的 BIZ 角色不会自动加这个菜单；列表页默认只显示系统参数 `ui.table.default_visible_columns` 指定的列数，其余在“列设置”里勾选。

2026-11-19 续：资源需求估算总是“数据过旧”“没有可用的预测”，和覆盖率长期不够
- **你给的截图其实是“数据过旧”，不是覆盖率**：“newest cpu sample is 3m30s old”。原因：判定过旧的限度是 5 个步长，步长 30 秒就是 2.5 分钟，而历史每个周期（定时任务默认 5 分钟）才采集一次，所以每个周期里一半以上的时间读到的都是“过旧”，需求估算页（只读，不采集）几乎总是撞上；它一过旧就没有算法可以决定，于是下面那句 “no algorithm decided, so there is no range to suggest”。**改了**：限度取“5 个步长”和“两个采集周期”（周期是 5 分钟，或模块自己的运行间隔，取大的）中大的那个；采集停了两个周期以上才算过旧。
- **覆盖率长期不够的原因**：覆盖率是“最近一段连续可用的数据 ÷ 从第一条样本到最后一条的整个跨度”。历史里某处（Prometheus 当时没数据、请求失败、平台停过）有个洞，洞之后的连续段只能每步长一步地变长，要等到它占整个回看期的 80%，几周都满足不了；而首次采集会分段补满回看期，之后只从最新样本往后续采，**洞里的数据从来没有再向 Prometheus 要过**。
- **改了两处**：① 覆盖率和缺失率只按“算法需要的最近这段步数”算（需要的最小历史乘 1.5，或训练窗口，最少一天），很久以前的洞不再拖住它；窗口里有洞仍然拒绝；需要的步数不知道时仍按整个跨度。② 采集每小时对每个序列找一次历史里的洞，向数据源按分段重新取（最多 3 个，最大的先取；取不到的洞 24 小时内不再取，防止每次采集都白查 Prometheus），取到的写回；采集结果里有 `repaired` 条数。
- **验证**：`go test -p 1 ./pkg/...` 相关包通过；新增：过旧限度、窗口内外的洞、找洞、补洞（一小时内不重复、取不到的一天内不重复）。**没有对着真实 Prometheus 试过；补洞每小时对每个序列读一次它存着的范围（回看 30 天、步长 30 秒约 8.6 万行），模块和序列多时没量过。**
- **仍然不会好的情况**：窗口内（最近一两天）真有大洞，或 Prometheus 里本来就没有这段数据，覆盖率仍然不够，这时拒绝是对的；原因里会写洞多长、离现在多远。

2026-11-19 续：预测表太大（诊断页：`forecast_prediction` 约 1.27 亿行、表 16.2 GiB、索引 29.4 GiB）
- **从截图读到的**：行数是 1.27 亿（估计值），不是十几亿；**索引比表还大（29.4 GiB 对 16.2 GiB）**。这张表有 5 个索引（主键、`created_at`、唯一索引、`idx_prediction_lookup`、`idx_prediction_target`），其中 `idx_prediction_lookup`（模块、指标、预测时间）是唯一索引的前三列，**完全多余**，白占空间、白拖每次写入。
- **为什么这么多行**：每次运行、每个算法实例、每个来源写“预测期 ÷ 步长”行。预测期 15 分钟、步长 30 秒就是 30 行；运行周期 5 分钟，所以**每个目标时刻有 3 份预测**，而所有读取（历史图、跟踪与延迟报告、指标查询）只取“目标之前最新的那一份”。被新运行盖掉的那 2/3 除了评估（每小时一次，整次运行打分）之外没有人读。
- **做了**：① **疏化**：新系统参数 `forecast.prediction_thin_after_hours`（默认 24 小时，1 到 720），每小时的清理在删除过期预测之后，按创建时间每 15 分钟一片、一批 1 万行，删除“已有更新的运行为同一目标、同一算法在目标之前做了预测”的旧行；预算沿用 `forecast.prune_budget_seconds`，进度（水位）存在系统参数表里，重启不重来；之后的行数约为原来的“运行周期 ÷ 预测期”（这里约 1/3）。② **去掉多余索引** `idx_prediction_lookup`：模型不再声明，`--migration` 在 PostgreSQL 上用 `DROP INDEX CONCURRENTLY` 删除，不锁写入。
- **验证**：新增测试：两个小时的重叠运行疏化后每个目标只剩一份、更新的不动、别的算法不互相覆盖、目标之后才做的预测不动、预算用完下次接着做；**疏化前后历史图读到的预测完全一致**；索引迁移。**没有在 PostgreSQL 上跑过**：疏化的 SQL 是通用的 `EXISTS` 子查询，靠 `idx_prediction_target` 找“更新的那份”，大表上每片要多久没量过。
- **已有的 1.27 亿行**：升级后每小时的清理在预算（默认 120 秒）内从最老的开始疏化，**追平要很多个小时，甚至一两天**；要快就临时把 `forecast.prune_budget_seconds` 调大（上限 3600）。**磁盘不会变小**：PostgreSQL 删行后空间留给新行复用，文件不缩；要真正还给磁盘得用 `pg_repack` 或 `VACUUM FULL`（后者锁表），这不是平台能代做的。
- **没做**：按时间分区（清理变成直接删分区，最快，但要改表结构，迁移风险大）；减少每次存的点数；只存启用的算法。要继续降，下一步最有效的是缩短 `forecast.history_retention_days`（现在预测保留 30 天），疏化之后 30 天大约只占原来的 1/3。

2026-11-19 续：资源大盘改版（你给的“资源大盘与模块分析页面优化需求”）
- **页面改成“选模块”**：一条紧凑的工具栏（命名空间、模块、分析窗口 15m～30d 加自定义范围、计算口径、立即分析、一键 AI 分析），窗口用按钮组，**不再有被截断的“分析窗口: …”下拉**。**选了模块，页面只显示这个模块**；**不选就是总览**（汇总小卡、可回收排行图、一张紧凑的模块列表，点“分析”进入模块）。列表**去掉了分页**（模块数有限，高度内滚动）；搜索大卡去掉。
- **模块页（小卡片）**：配置 CPU Requests、CPU Limits、内存 Requests、内存 Limits、副本数；已使用（P95）、可用（请求 − 已使用）、使用率、建议值；**P50、P90、P95、P99、Max 的表（单 Pod 与全副本总和各一行）**，P90、P95、P99 加粗，**后端新增 P90**（分析、存储、历史都带）；两张图（使用量、MA 线、请求、上限、建议、P90/P95/P99 的虚线）；依据与算法（折叠）；**只显示模块配置了的其他指标**：Container 级（映射的层级是 container）、JVM（有 `jvm_*` 来源才出现）、CPU 限流、OOM、其他，每个一张小卡（最新值与 P90/P95/P99）；历史分析（同一窗口每次分析的 P90、P95、P99、请求、建议随时间的图）；集群（见下）。
- **上限的来源**：读不到上限指标时，用模块里设置的“上限系数”乘以请求（准入给新 Pod 的上限），**并标明“来自模块的上限系数，不是实测”**；都没有就是未知。
- **集群**：新接口 `GET /overprovision/cluster`，向模块数据源（Prometheus）**现查**模块数据源所在集群的节点数、可分配 CPU 与内存、运行中 Pod 的请求总和，不存库；读不到时在原处写原因（不弹窗）。**没有对着真实 kube-state-metrics 试过**，查询名按 v2 写的，没有验证。
- **一键 AI 分析**：把页面上的数字（P90/P95/P99、请求与上限及来源、平台的判定与公式、其他指标、最近几次分析）写成一个问题，交给助手的后台任务，**用系统现有的语言模型、你的权限和审计**，边写边显示，结果按模块存在浏览器里，下次进这个模块还能看到；提示里要求“只根据数据回答、不自己算数字、不执行改动”。助手没打开或没配模型时按钮不可用并说明原因。
- **“指标直接来自 Prometheus”**：分位数是平台从 Prometheus 采集后存下的样本上算的（和之前一样），**没有对 Prometheus 实时发 `quantile_over_time`**：模块的指标映射是区间查询模板，不能通用地改写成分位数查询。要实时的话要按指标另写查询，需要你定。
- **验证**：Go 测试（P90、限制来源、其他指标列表、集群容量、BIZ 角色接口）和前端类型检查、lint、33 个单元测试通过；**在真浏览器里**（临时库、5 个合成模块；一个假的语言模型服务）看了总览、选模块、AI 分析（问题到了假模型、答案显示出来）、有 JVM 与 OOM 的模块、页面滚动。**没有对着真实模型试过 AI；集群部分只用假数据测过；Grafana 参考图里的节点表、HPA 趋势没做。**

2026-11-19 续：用户指出“数据来源是 Prometheus，说过很多次”——把分位数和集群改成向 Prometheus 现查
- **我错在哪**：需求写了“指标数据直接来源于 Prometheus”，我回答“分位数是平台存下的样本算的，要不要实时查要你定”，又把集群部分写成“读 kube-state-metrics，查询名按 v2 写的”。前一句把一条明确的需求变成了问题，后一句把数据源说成了别的东西。已写进备忘（`feedback-data-from-prometheus`）：数据就是用户的 Prometheus 数据源，PromQL 是用户在指标映射里写的；需求说来源于 Prometheus 就按现查做，不当成问题抛回去；回复和页面里不再把 kube-state-metrics 或别的导出器说成来源。
- **做了**：① `GET /modules/:id/overprovision/prometheus`：对模块的 CPU、内存和其他已配置指标，取**模块指标映射里的 PromQL**（按模块渲染），向**该映射的 Prometheus 数据源**发 `quantile_over_time(0.5/0.9/0.95/0.99, (PromQL)[窗口:步长])` 和 `max_over_time`；全副本总和是原查询，单 Pod 是同一个查询除以同一时刻的就绪副本数（`/ scalar(副本数的 PromQL)`），映射是 container 层级时就是单个容器的值；源上的“缩放系数”照用；步长取映射的步长，窗口太长时调粗到最多 1500 个点；经过全平台的 Prometheus 并发闸门；**返回并在页面上显示实际发出的 PromQL**，可以拿去 Grafana 核对；一个指标查不出来只影响它自己，写原因（例如映射返回多条序列，要求映射里 `sum(...)` 成一条）。② 页面的分位数表、使用小卡、图上的 P90/P95/P99 线、其他指标小卡都用 Prometheus 的数；Prometheus 没答复时退回平台存下的样本，并在表上方标明“来源”；一键 AI 分析的问题里也带上 Prometheus 的分位数。③ 集群：节点数、可分配、已请求、**正在使用（容器的 CPU 与内存）**，全部是向模块数据源现查，**页面上列出发出的查询**，不再说成来自 kube-state-metrics。
- **仍然是平台存下的样本算的**：平台的判定（建议值、超配比例、可信度、风险、历史）。它们要在历史里留下记录、要随定时任务重算，不能每次打开页面现查；所以页面上“已使用（P95）”等和判定里的数可能有一点差别，表上方的“来源”说明了各自从哪来。
- **验证**：Go 测试（假 Prometheus 记录收到的查询：形状、窗口与步长、单 Pod 的除法、一条查询返回多条序列时报原因、自定义范围、集群查询列出）；在真浏览器里用一个假的 Prometheus 服务（返回固定数）和假的语言模型看了整页。**没有对着真实 Prometheus 试过**：子查询在真实实例上的耗时（30 天窗口）没量过；集群查询里的指标名（`kube_node_status_allocatable`、`kube_pod_container_resource_requests`、`container_cpu_usage_seconds_total`、`container_memory_working_set_bytes`）是通用的默认名，**你的 Prometheus 里不同就会查不到**，页面会写原因，要改成可配置请告诉我你们的名字。

2026-11-20 续：B0～B5 做完，不再有“部分”（性能与异步，P11）
- **B0**：平台自己测出“哪个接口、哪一层、为什么”：每个接口每小时一个耗时直方图（含被平台时限停掉的、被浏览器或网关断开的、5xx）并存库 14 天，数据库语句和 Prometheus 查询把用时加到请求上，所以每条路由写“时间主要在数据库／Prometheus／平台自身”；进程每次启动、心跳（内存与容器限制）、正常停止都有记录，**没写停止就没了 = 被杀**；诊断结论由规则写出，带依据的数字。页面：系统管理 > 系统诊断（原“数据库诊断”）。**根因取决于你的环境：部署后让它跑一阵，出现 504 时看这一页。** 顺手修了慢请求日志把每个 GET 都记成“被断开”和操作日志列表不随请求取消的两个错。
- **B1、B2**：任务多了“停止中”和“已过期”；超时、数据源不通等可再试的失败自动等 10 秒、20 秒……再试，次数用完才失败；工作进程 60 秒没有心跳由巡检放回队列（误判时旧进程自己退让，什么也不写）；结果过期后只留记录，30 天后删；记录请求号、尝试次数；进度写入折成每秒最多 4 次，已完成的部分结果失败或取消后还在；变更预览也走后台任务；任务变化推到 WebSocket 的 `async` 主题。
- **B3**：预测复用——同样的输入（历史、参数、模型版本、数据末时间）30 分钟内不重算、不重复写预测行（只补一条训练记录，说明哪次运行代表它）；结果缓存——效果报告、资源分析、变更预览、Prometheus 分位数按数据版本保存，数据变了立刻不给旧的，同时来的相同请求只算一次，命中率在系统诊断页。新系统参数 `forecast.reuse_minutes`、`cache.result_minutes`。**诚实说明**：步长 1 分钟、运行间隔 5 分钟的模块每次输入都不同，预测复用不到；它省的是同一步长格内的重复调用和步长较大的模块。
- **B4**：所有大表列表的总数最多数到 10 万，到了回答带 `total_capped`、页面写“超过”；操作日志、登录日志、任务审计的文本搜索没给范围时只读最近 7 天；按时间的列表都有时间索引（有测试）。
- **B5**：变更预览和评分走后台任务，显示阶段、等待重试、请求号，可停止、可再试，**关页面再回来接着看**；顶栏“后台任务”托盘；效果报告分四部分各自加载、各自重试；排名页三个读取各自画。
- **验证**：`go test -p 1 ./pkg/...` 全部通过（新增：直方图与结论规则、进程记录、任务的各个状态转换与失联恢复、预测复用、缓存、总数标记、日志窗口、效果报告分部分）；前端类型检查、oxlint、eslint、42 个单元测试；**在真浏览器里**（临时库、假语言模型、假 Prometheus）看了系统诊断页（杀掉进程后写出“严重：进程没有正常停止”）、效果报告四个请求与掐断一部分后的占位和重试、变更预览的进度与失败、关掉窗口后重新打开接着看、托盘、取消后巡检判已取消、评分进度。
- **没验证**：PostgreSQL 与 MySQL、真实网关、多个副本同时跑、真实 Prometheus 与真实语言模型、真任务引擎里的重启恢复；缓存与复用在真实数据上省了多少。部署后要跑 `--migration`（新表 `request_stat`、`process_boot`，新列，`job.created_at` 索引——PostgreSQL 上任务表很大时请在低峰做）。详见 [P11 文档第十一部分](../.agents/skills/requirements/references/ai-and-performance-p11.md)。

2026-11-20 续：P10 A1、A3、A4 做完（用户：“A1 A3 A4 完成下，不要部分完成，要完成，自检，交付”）
- **A1**：operator 只读上报节点、模块的工作负载（Deployment、StatefulSet、DaemonSet）、Pod、容器的请求与上限、HPA 与 KEDA；用 `GetAPIReader`（不建缓存）；默认每 5 分钟读、配置变了就报、至少每小时一次，只有 leader 报；沿用发件箱（唯一记录号、落盘、至多 48 份、平台按记录号幂等、永久拒收的丢弃）；operator 仍到不了数据库（隔离测试的白名单加了纯包 `pkg/inventory`）。平台：表 `inventory_report`、`cluster_node_snapshot`、`workload_config`、`workload_config_change`、`workload_snapshot`；迟到的报告不覆盖较新的配置；第一次读到也记一条历史；保留期 `inventory.snapshot_retention_days`（30）、`inventory.change_retention_days`（180），定时任务 `inventory.prune`；`cluster.name`、`cluster.datasource_id` 系统参数。**节点和集群的实际使用向 Prometheus 现查**，查询是系统参数 `query.*`（页面和 Grafana 共用，`pkg/resourcequery`）。JVM 新增已申请（committed）、非堆已申请、非堆上限、GC 次数四个指标种类，committed 不当作容器内存。
- **A3**：总览最上面是可折叠的“集群与节点”（集群卡片、Ready 节点趋势、节点表含实时用量）；模块页多了“工作负载（operator 上报）”（副本、HPA/KEDA、容器的请求与上限、副本与 HPA 趋势、Pod、配置变更历史）；每处有“在 Grafana 打开”，带 `var-*` 和页面窗口，**没配 Grafana 地址就不画**；Grafana 打开本页时认 `namespace`、`workload`、`module`、`window`，`.*` 与多选忽略。
- **A4**：看板由 `pkg/grafana` 用与页面同一套查询生成（`go run ./pkg/grafana/gen`），行 Cluster、Nodes、Workload、Pods、Containers、JVM，变量 datasource、cluster、namespace、workload、pod、node、container；JSON 在 `deploy/grafana` 和 Helm 的 `files`；系统参数 `grafana.base_url`、`grafana.dashboard_uid`、`platform.public_url`；接口 `GET /grafana/settings`、`GET /grafana/dashboard`（按当前改过的查询生成并下载）。
- **验证**：`go test -p 1 ./pkg/...`、`go vet`、`gofmt` 通过；前端 `vue-tsc`、oxlint、locales 测试、47 个单元测试；**真浏览器**（临时库、假 Prometheus）看了总览、模块页、Pod 与变更历史展开、从 Grafana 链接进入的选中、`.*` 与多选被忽略，并用新建的 BIZ 角色走了一遍（读接口 200，operator 接口和系统参数写 403）。这一轮在浏览器里发现并修了：节点行的字段名写错（名字与实时用量一栏空）、总览被新卡片挤得看不见列表。
- **没验证**：**真实集群**（operator 只用假客户端测过，RBAC 够不够没验证）；PostgreSQL、MySQL；**真实 Grafana（看板只校验了 JSON 结构，没导入过）**；真实 Prometheus（默认查询的指标名是可编辑参数的默认值，你的不同就改 `query.*`）；多副本 operator 的选主；大集群的量（上限 5000 节点、2000 工作负载、每个 500 个 Pod）。可重启的 init 容器（sidecar）在“Pod 的有效请求”里没有按特殊规则处理。
- **注意**：已经存在的 BIZ 角色不会被迁移加上新菜单（管理员改过的权限不收回也不补），要在授权管理里手动给；系统参数有 10 秒的读取缓存；部署后要跑 `--migration`（新表、新系统参数、新定时任务），operator 要更新 RBAC（nodes、pods、daemonsets 只读）并重新部署。
- **提交**：根仓库 a19839e（后端、operator、部署、看板），`web` 仓库 da68365（页面）；文档与技能另一个提交；**没有推送**。

2026-11-20 续：资源大盘优化（15 条，用户给的“资源大盘优化需求”）
- **做了什么**：时间选择框代替七个窗口按钮；命名空间和实例两个独立下拉；PromQL 统一成 Prometheus 风格的列表并标来源；504 改成限时内给部分答案；单 Pod 图加高并把数字移出绘图区；OOM 卡片放到模块页和总览最前面；历史结果并入同一张图（CPU、内存左右两个面板）；新增全副本合计图；集群与节点的指标改成“指标模板”里的普通模板（16 个预设），读不到时说原因和去哪设置；AI 分析改成右下角悬浮按钮和可收起的窗口；筛选栏同高同向并在窄屏换行。每一条对应的文件见 `.agents/skills/requirements/references/overprovision-p10.md` 的“资源大盘优化”一节。
- **我的理解（请纠正）**：需求是语音转写。第 3 条“查询 Circle、From Microsoft Circle”理解为 Cluster 的查询和“From Prometheus Cluster”的来源标注；“OM”理解为 OOM；第 10 条“数据源指标”理解为菜单里的“指标模板”页。
- **验证**：`go test -p 1 ./pkg/...`、`go vet`、`gofmt` 通过；前端 `vue-tsc`、oxlint、oxfmt、51 个单元测试；真浏览器（临时库、假 Prometheus、假语言模型）走了筛选、窗口、OOM 卡片、合并图、集群卡片两种来源、504 场景（JVM 查询 15 秒、读限时 3 秒：2.3 秒给出部分答案）、AI 悬浮窗全流程、窄屏、指标模板页。
- **没验证**：真实 Prometheus、真实网关、PostgreSQL、MySQL；没有副本数来源的模块没有全副本图。
- **注意**：本次没有新表和新种子，不需要重新迁移；集群大盘要先在“指标模板”页给集群数据源建 `cluster.*`、`node.*` 预设（也可以不建，用默认查询或系统参数里改过的查询）；`/overprovision/cluster` 和 `/inventory/nodes/usage` 在读不到时回 200 加 `reason`，不再回 4xx 或 502（调用方要看 `reason`）。

2026-11-23：资源大盘需求调整与优化（12 条，只读 Prometheus）
- **做了什么**：删可回收排行、回收资源、集群与节点、工作负载面板和模块详情里的集群卡片；总览只留模块列表和集群大盘；模块大盘上面一行“OOM 数量：N”；图里去掉 MA5／15／25；分位数表的点数写成“样本数 / 应有样本数”并加问号；AI 悬浮按钮只在模块大盘出现、只在用户点击后发问，提示词改成只输出 HTML 表格；卡片墙一个尺寸一个间距、没有空位、颜色按等级；模块大盘所有数字都向 Prometheus 现查（`pkg/forecastsvc/oplive.go`），不再读存下的样本和分析结果。每一条对应的文件见 `.agents/skills/requirements/references/overprovision-p10.md` 的“资源大盘调整”一节。
- **我的理解（请纠正）**：“OM”是 OOM；“评估是否需要保留独立模块列表”评估为保留（它是选实例的入口，只留标识列）；“集群大盘保留现状”指总览页的集群卡片，“集群与节点”指 operator 上报的面板。
- **验证**：Go 测试、`go vet`、`gofmt`；前端 `vue-tsc`、oxlint、oxfmt、单元测试；真浏览器（临时库、假 Prometheus 含 query_range、假语言模型）走了总览、模块大盘、卡片墙每一行是否满、AI 按钮先不发问点了才发、答案里的脚本和图片被清掉、窄屏、中英文、慢 Prometheus 时的部分答案。
- **没验证**：真实 Prometheus（映射里的 PromQL 对着真实指标名）、真实网关、PostgreSQL、MySQL。
- **注意**：详情接口不再有 `history`，`ma5`／`ma15`／`ma25`／`ma_labels` 没有了；`GET /overprovision` 等大盘接口还在，只是页面不用；定时任务仍在存分析结果（AI 助手的 `analyze_resources` 工具读它）。没有新表，不需要重新迁移。

2026-11-23 续：资源大盘需求修正（两级页面、集群大盘独立、指标类型、Requests／Limits 只读 Prometheus）
- **做了什么**：资源大盘首页是模块列表（含 CPU／内存的 Requests／Limits），选模块进独立的二级页“模块资源分析”，可返回且保留列表的筛选；集群大盘从资源大盘里移出，成为独立菜单页（管理的集群数、集群列表、所选集群的指标）；指标模板新增“指标类型”（模块指标／集群指标），集群大盘只读已声明的集群指标；Requests／Limits 只取 Prometheus 的 k8s_*_requests／limits 指标，不再用模块自己的设置补；AI 悬浮按钮只在二级页，点按钮不发问、点窗口里的“分析”才发，答案必须有当前配置与推荐配置的四行对比表。细节、页面边界和返回规则见 `.agents/skills/requirements/references/overprovision-p10.md` 的“资源大盘需求修正（2026-11-23 第二次……）”。
- **我的理解（请纠正）**：“资源表格”＝模块列表和详情里的分位数表；“集群数量”＝有集群指标模板的 Prometheus 数据源的个数（加系统参数指的那个）。
- **验证**：Go 测试、`go vet`、`gofmt`；前端 `vue-tsc`、oxlint、oxfmt、单元测试；真浏览器（临时库、假 Prometheus、假语言模型）走了列表、筛选、进二级页、返回、AI 点按钮不发问／点分析才发、集群大盘、指标模板的类型。
- **没验证**：真实 Prometheus、真实网关、PostgreSQL、MySQL；只试过一个集群；固定窗口范围不写进地址。
- **注意**：新增两个菜单权限（二级页隐藏、集群大盘可见），旧库要跑一次 `--migration`；BIZ 角色不再有 `/overprovision`（旧大盘）和 `POST /overprovision/run`，有 `/overprovision/resources`、`/overprovision/clusters`；集群大盘只读已声明的集群指标模板：没声明的不会再用默认查询顶替，先在“指标模板”里用预设建好；模块没配 k8s_*_requests／limits 指标时那一格是“-”。

2026-11-23 续：资源大盘问题修复与需求调整（大盘指标与历史指标分开、模块列表、推荐值）
- **做了什么**：模块的指标来源多了“用途”（只大盘／只历史／两者）和“查询结果为”（单 Pod／全副本总和），模块表单多一栏“大盘指标（Requests / Limits）”，Requests／Limits 不再写进历史采集；资源大盘模块列表一行一个、分页（上一页／下一页）、列出模块管理里的所有模块（原来只列 20 个启用的）；指标名统一 CPU Requests／CPU Limits／Memory Requests／Memory Limits；没有 Requests 时照样给推荐值，详情上方是“当前、单 Pod 推荐、全副本总和推荐”的四行表；OOM 数量和 OOM 时工作集恢复成卡片，使用率超过 200% 显示“> 200%”，表格在自己的框里滚动。细节见 `.agents/skills/requirements/references/overprovision-p10.md` 的“资源大盘问题修复与需求调整（2026-11-23 第三次……）”。
- **我的理解（请纠正）**：“OM”＝OOM；“查询区域”＝大盘里的 PromQL 查询折叠区；“全副本总和”＝所有副本加起来；用户同时粘贴了一份考勤脚本和截图，那是伪造考勤记录的脚本，我没有处理它。
- **验证**：Go 测试、`go vet`、`gofmt`；前端 `vue-tsc`、oxlint、oxfmt、单元测试；真浏览器（临时库、假 Prometheus）走了列表（31 个模块 3 页）、详情的推荐表（有／没有 Requests 指标）、模块表单的大盘指标栏并保存。
- **没验证**：真实 Prometheus、真实网关、PostgreSQL、MySQL；AI 窗口没重新点过。读不到数据的真实原因（指标名、标签）在用户的环境里，这里只修了代码里查得到的三处。
- **注意**：`metric_source` 多两列（`purpose` 默认 both、`per` 默认空），`--migration` 会加；在模块表单里保存时，旧的 Requests／Limits 来源会变成“仅大盘”，从此不再进历史采集（内存 Limits 默认两边都用，OOM 防护读它的历史）。

2026-11-23 续：资源大盘问题修复与调整（监控展示指标与算法计算指标、按模板动态读取、推荐表取整）
- **做了什么**：看用户真实环境的截图找到原因——Requests／Limits 模板的指标种类选成了 CPU／内存，成了第二、第三个同种类来源，大盘每种只读第一条，所以读不到；现在来源分“监控展示指标”（Requests／Limits，没有权重和算法开关，进大盘、历史、图表，不进算法）和“算法计算指标”（有权重和启用开关，算法只读它们），展示指标可以用任何同单位的 CPU／内存模板；大盘读模块的每一个来源，查询区动态列出；当前值与推荐值表简化、取整、说明“推荐值”（Requests 是预留、Limits 是上限）、没有推荐时只剩当前值和总和；AI 的推荐值由平台算好逐字写进提示词并核对；分析按钮统一样式；P90／P95／P99 三色。细节见 `overprovision-p10.md` 的“资源大盘问题修复与调整（2026-11-23 第四次……）”。
- **我的理解（请纠正）**：“推荐值”＝建议写进 Pod 的 Requests／Limits（Requests 即 Reserved 预留）；“取整”＝整数 mCPU／核、整数 MiB／GiB，推荐向上取整；展示指标仍会被采集进历史（历史数据展示要求），所以不是“不进历史”。
- **验证**：Go 测试、`go vet`、`gofmt`；前端 `vue-tsc`、oxlint、oxfmt、单元测试；真浏览器（临时库、假 Prometheus、假语言模型，按用户的做法造了模块）。
- **没验证**：真实 Prometheus；用户 Limits 模板里 Grafana 的 `$cluster`、`$namespace` 要自己改掉；PostgreSQL、MySQL；历史数据页没在浏览器里点。
- **注意**：`purpose` 的值改成 `display`／`algorithm`，旧值 `dashboard`／`both`／`history` 仍读得懂（读作 display／algorithm），不用迁移；用户已有的四个 Requests／Limits 来源要在模块表单里手动删掉（算法计算指标里会标黄）再在监控展示指标里绑定，不会自动搬；展示指标不再算权重，也不进预测。

2026-11-24：资源大盘与模块管理优化（推荐规则第二版、独立分析周期、动态图表、AI 发邮件、当前值不取整）
- **做了什么**：①当前值和用户配置不一致（4、9 核、7、17 GiB 对 4、8 核、6、16 GiB）：查出是总和除以就绪副本数（11）而不是汇总的 Pod 数（12），又被上一版取整放大；现在当前值不取整，单 Pod 用 `podsOfTotal` 取规格能写的 Pod 数，全副本总和用 Prometheus 汇总的值。②推荐规则第二版：P90／P95／P99 各有目标比例和合理区间（系统参数，“资源分析与推荐”分类里改），推荐 Requests＝各分位数使用量÷目标比例的最大者，最大值不参与；状态看分位数落在区间的位置，偶发高峰不判超配；表里写超配／欠配的数量和比例，合理的也写可优化的量。③推荐用独立的分析周期（`analysis.baseline_window_days`，默认 7 天），不随图表窗口变；详情多一个 `recommend`。④图表按模块绑的指标动态生成，一行两张、落单的占满整行；图和表统一写 Requests／Limits。⑤AI：点按钮直接放大并分析，提示词带调整量，加“发送到邮箱”（`POST /assistant/mail-me`，只发给当前用户）。⑥模块管理去掉“服务”，运行模式／启用／状态标签统一。细节见 `overprovision-p10.md` 的“资源大盘与模块管理优化（2026-11-24 第五次……）”。
- **我的理解（请纠正）**：“推荐值不受图表窗口影响”＝单独的分析周期（默认 7 天）；“P95 不到 80% 判超配、80%–90% 合理”＝各分位数的合理区间默认值；“偶发高峰”＝平时低而 P99 超出区间，不判超配；图表“一行一张占满、两张均分”＝两列网格、落单的跨整行。
- **验证**：`go test -p 1 ./pkg/...`、`go vet`、`gofmt`；前端 `vue-tsc`、单元测试；真浏览器（临时库、假 Prometheus 12 个 Pod 就绪 11 个、假语言模型）。
- **没验证**：真实 Prometheus 和 Pod 数的取法是按“规格能写的数”猜的（Requests／Limits 的查询最好选“单 Pod”）；真实 SMTP 发信；默认带没有真实数据验证；PostgreSQL、MySQL。
- **注意**：迁移会删掉 `analysis.cpu_margin_percent`、`memory_margin_percent`、`memory_peak_percent`、`grade_mild_percent` 四个系统参数，新增 10 个 `analysis.rec_*`；`analysis.baseline_window_days` 的含义变成“推荐分析周期”。

2026-11-24（第二次）：副本数推荐、当前副本数、独立 AI 分析、邮件表格
- **做了什么**：①“当前与推荐”新增副本数：`PlanReplicas`（pkg/overprovision/replicas.go）按全副本使用量总和算 Pod 配置不变时需要几个副本，和“副本数不变、改单 Pod 配置”两种办法分开列，优先副本数；副本数方案遵守模块管理里这个模块配置的约束（最少、最多副本数，扩缩容每次最多增减的副本数，固定副本数），平台没有另设系统参数；OOM／限流时不减，另有 Limits 保护。②当前副本数优先取 operator 从 Kubernetes API 读到的 spec.replicas（几分钟内），再是 Prometheus 副本数指标（就绪的），再是平台保存的最近实测采样，不用预测、推荐值代替；带来源、测量时间、就绪数和推荐周期内的最少与最多；Requests 总和除以的 Pod 数也以它为起点。③表格与卡片的颜色统一（绿合理、橙多于需要、红少于需要、蓝仅提示），每个“调整”后面加“?”写含义、算式、单位和数据来源。④AI 改为独立分析（平台推荐仅供对照、两种方案、安全边界、与平台差异表）。⑤邮件：平台自己的表格加内联样式一起发，AI 答案里的表格也带样式。细节见 `overprovision-p10.md` 末尾“副本数推荐、独立 AI 分析、邮件表格”。
- **我的理解（请纠正）**：“超配 300CM”读作“超配 300 mCPU”这类带单位的量（代码里没有 CM 这个单位）；“当前副本数继承 Kubernetes 实际值”＝只用集群实测，不用预测；“大盘副本数和实际副本数不一样”的原因是副本数指标是就绪的、实际是 Kubernetes 的 spec.replicas，改为优先取后者；“卡片墙 8 个、别处 22 个”没有复现，用来源、时间、周期内最少与最多让差异可见；邮件版式等截图。
- **验证**：`go test -p 1 ./pkg/...`、`go vet`、`gofmt`；前端 `vue-tsc`、`oxlint`、单元测试 83 个；真浏览器（临时库、假 Prometheus、假语言模型）；邮件 HTML 渲染成图。
- **没验证**：真实 Prometheus 和副本数指标；真实模型是否照提示词答；JVM 堆等每个 Pod 都要付一份的内存不随副本数变化（页面只写明）；真发邮件；PostgreSQL、MySQL。
- **注意**：`PlanReplicas` 的结果在详情的 `recommend.replica_plan`；没有新增系统参数。上一版曾加过 `analysis.rec_min_replicas`、`analysis.rec_max_scale_in_percent`，用户指出模块管理里已经配了，已删除（迁移时一并清掉）。

2026-11-24（第三次）：AI 交互、模块管理分区与计算系数、容量保留系数卡片
- **做了什么**：①AI：点窗口外收起；不自动分析（进页面、点按钮打开窗口都不问，只有窗口里的“AI 分析”才问）；公式排版（页面用 formula-view，AI 答案用 fx 类，邮件写成标签样式），提示词给出模块的计算系数并写明“除以系数”。②模块管理：表单按主题分成 12 个带说明的区块，字段并排；容量与副本里写明 RPS（每秒请求数），并现算四张卡片（单 Pod 请求利用率、单 Pod 安全容量、最小／最大安全总容量）；最小、最大副本数及其方式归入降级（Fallback）；节奏、算法指标、监控绑定、周期、推荐边界原样保留。③计算系数独立成区、按模块设置：容量保留系数（CPU、内存推荐值改为除以它）、推荐值系数、看板 P90／P95／P99 目标占比和 Limits 余量（覆盖系统设置）、OOM 保护系数、三种 OOM 计算系数、保底系数、预测偏差上限（原来写死的 0.5），公式预览随填写变化。④资源大盘卡片墙新增“容量保留系数”卡片，值取自模块管理。⑤迁移：把旧表单隐藏写入的 0.7（非动态副本模块）清成 0。细节见 `overprovision-p10.md` 末尾“系统功能调整与优化（第七次）”。
- **我的理解（请纠正）**：“容量保留系数（0.8）”＝模块的 `target_utilization`；“推荐值 ＝ 计算结果 ÷ 系数”落在 CPU、内存推荐值上（代码里原本没有找到 ×0.8，原来是 峰值 × 余量系数；副本数本来就是除以“Pod 规格 × 系数”）；“OM”＝OOM；“保底系数”＝推荐不低于“声明的 Pod 请求量 × 系数”（新规则，默认关）；“OM 计算系数按类型”＝OOM 地板的三种底数；“卡片墙下方 4 个卡片”＝资源大盘的卡片墙；“调整节奏应用于完整运行周期”＝节奏限制在整个周期内都生效，不分时间段。
- **验证**：`go test -p 1 ./pkg/...`、`go vet`、`gofmt`；前端 `vue-tsc`、`oxlint`、单元测试；真浏览器（临时库、假 Prometheus、假语言模型）：12 个区块、无横向溢出、改容量保留系数后公式和大盘卡片同步、进页面和打开窗口都不分析、点窗口外收起、“AI 分析”才分析、“?”里的公式一步一行。
- **没验证**：真实环境里推荐值除以容量保留系数后的数；真实模型是否照提示词排版公式；保底系数的真实效果。

2026-11-24（第四次）：参数解释、配置分组、OOM 与 JVM 拆分、模块策略、副本数依据、曲线筛选
- **做了什么**：①模块管理表单按基础配置、计算参数、安全边界、模块策略四组分成十七个区块；容量与副本的四张卡片各有含义、数据来源、公式、统计周期，没有依据时写“未设置、无历史数据、数据不足、计算异常”，不显示默认的数（新接口 `GET /modules/:id/capacity`）。②副本边界（最小、最大、方式、硬上限、上限扩展速度）独立成节并写明与降级、节奏的分工；降级只留默认值和恢复。③每个计算系数的“?”有定义、作用、公式、示例（随表单值变）、适用范围；新增 Requests 余量（CPU、内存各一）、Limits 余量改成 CPU、内存各一、Limits 峰值占比上限（原来写死的 0.9，现在是系统参数加模块覆盖）；去掉“看板余量”之类的说法。④OOM 保护与 JVM 压力拆成两节，监控指标有类型标签，大盘只展示 OOM 的次数、时间点、评分和 JVM 的堆占用率与压力评分。⑤模块策略：新增指标触发策略（`module_trigger`，`/modules/:id/triggers`，`decision.ApplyTriggers`）和多策略合并规则，时间周期与预测模式并入这一组，推荐的依据里有每条触发策略的状态和合并过程。⑥资源大盘：期望副本数与就绪副本数分开、两个推荐方案各自成块、副本数的计算依据改成弹窗（公式一步一行、系数、安全边界是否生效）、曲线按分组筛选并区分重合的线。
- **我的理解（请纠正）**：“OM 计算系数里的预测偏差上限”读作 `max_shortfall`（预测偏差上限）并单独解释；“GVM”是笔误，读作 JVM；“指标或系数达到阈值”里的“系数”读作平台算出的指标，目前只有 JVM 堆占用率（`jvm_heap_pressure`）一个，其他指标用模块自己的指标；“保底值”读作每个 Pod 的 CPU（m）、内存（MiB）下限；触发策略的缩容“不与扩容、设定、OOM、JVM 压力、预测要更多副本相冲”是我定的规则，用户给的需求没有写冲突怎么处理。
- **验证**：`go test -p 1 ./pkg/...`、`go vet`、`gofmt`；前端 `vue-tsc`、`oxlint`、单元测试；真浏览器（临时库、假 Prometheus）：四组十七个区块无横向溢出、容量卡片的状态、“?”的内容、副本边界一句话、添加并保存触发策略后再打开还在、大盘两个方案块、计算依据弹窗、曲线筛选与保存。
- **没验证**：真实 Prometheus 与真实集群里触发策略的效果（只有假数据和 fake client）；operator 对 `trigger` 来源的副本数没有改动；真实环境里除以容量保留系数后的推荐值；PostgreSQL、MySQL。
- **注意**：新增表 `module_trigger`；`forecast_module` 新增 `rec_cpu_request_headroom`、`rec_memory_request_headroom`、`rec_cpu_limit_headroom`、`rec_memory_limit_headroom`、`rec_limit_guard`，旧列 `rec_limit_headroom` 的值迁移到两个新的 Limits 余量后清零；新增系统参数 `analysis.rec_limit_guard_percent`（默认 90）和标记行 `migration.capacity_reserve_cleared`（“清掉隐藏的 0.7”改成只跑一次）；系统参数个数 61。

2026-11-24（第五次）：当前副本数、推荐方案上下排与三个口径、依据按方案独立、曲线重合
- **做了什么**：①当前副本数 22 对 12：按截图读是发布期间新旧 Pod 并存（Requests 总和是 24 个 Pod × 4 核，使用量总和只是 12 个 Pod 的），Prometheus 数的是存在的 Pod。现在当前副本数只取 Kubernetes 的期望副本数（operator 上报），就绪、异常（不就绪的 Pod）、存在的 Pod 数、是否发布中分开显示（三张卡片）；Requests 总和按存在的 Pod 数除；没有上报时，Prometheus 最新值比平时高出 2 个且超过 25% 就不当副本数，按平时的数“估算”并写出原因。②推荐方案改成上下两块，原来的“Requests／Limits 当前与推荐”并入第二块；每块有 P90、P95、P99、综合四列（后端 `ReplicaPlan.by_caliber`、`Result.candidates`），“计算口径”单选决定“调整”和依据。③计算依据按方案独立：输入数据表（单 Pod、全副本、使用量、Requests、Limits、副本数）、系数表（值、单位、来源）、一步一行的公式（单位分开：核、百分比、个副本）、边界是否生效或为什么调／不调。④Requests、推荐 Requests 等同值的线画成条纹，不再相互遮住。⑤“GVM”是笔误，统一叫 JVM。
- **我的理解（请纠正）**：22 的来源是读截图推出来的（11 就绪 × 2、Requests 总和 24 个 Pod），没有在你的环境里查证；“综合”读作“三个口径里需求最大的一个，再经过模块的边界和保护”，也就是平台原来的推荐值；调整副本数的“推荐副本数”在 OOM 或限流保护下会保持现在的副本数（所以三个口径可能都等于当前值），依据里写明。
- **验证**：`go test -p 1 ./pkg/...`、`go vet`、`gofmt`；前端 `vue-tsc`、`oxlint`、单元测试；真浏览器（临时库、假 Prometheus）：两块上下排、四列、口径单选后“调整”更新、两个方案的依据弹窗、条纹曲线。
- **没验证**：真实 operator 的上报与真实 Prometheus（发布期间的 22 只在测试里用假数据重现）；PostgreSQL、MySQL。

2026-11-25：当前配置的来源、推荐副本数与计算一致、持续使用量、OOM 与 Limits 依据
- **做了什么**：①当前 CPU Requests 5.82 核、Memory Limits 23 GiB：原来是“最新的总和 ÷ 猜出来的 Pod 数”，发布期间总和是 32 个 Pod 的、副本数指标是 22，猜错了（5.82＝128 ÷ 22）。现在单 Pod 的 Requests／Limits 先用 operator 上报的 Pod 模板（Kubernetes），没有上报就用最近 6 小时总和的中位数 ÷ 同期副本数的中位数推算并标“推算”。②推荐副本数＝max(CPU 所需, 内存所需)，就是计算结果（9 就是 9），“副本调整节奏”限制的一次动作另起一行（`this_round`，11、要 3 次到位），依据里说明。③副本方案的表里 CPU、内存各一行并带当前单 Pod Requests（不再是空），口径写“单 Pod”。④P90／P95／P99 改按“持续使用量”取（系统参数 `analysis.rec_sustain_minutes` 默认 30，模块可覆盖），Limits 仍按原始峰值；依据里写出使用量超过推荐值的时间占比、段数、最长连续分钟。⑤OOM：评分只影响预测算法的内存评分，改推荐的是“OOM 保护下限”（新增卡片和依据说明）。⑥依据弹窗新增“参数来源”表、取整规则、max 规则、Limits／Requests 倍数、百分位怎么影响推荐的说明。
- **我的理解（请纠正）**：“持续使用量”读作滑动平均，窗口 30 分钟是我定的默认值；“推荐副本数”读作计算结果（只经过最小、最大副本数和 OOM、限流、Limits 保护），不含副本调整节奏；OOM 评分的“生效”读作：它只影响预测算法的选择，不进大盘的推荐值（大盘用的是 OOM 保护下限），如果你希望评分也影响大盘，需要另定规则。
- **验证**：`go test -p 1 ./pkg/...`、`go vet`、`gofmt`；前端 `vue-tsc`、`oxlint`、单元测试；真浏览器（临时库、假 Prometheus）：副本方案的 CPU／内存／推荐／本次动作行、依据里的输入与来源表、OOM 保护卡片与说明。
- **没验证**：真实 operator 的 Pod 模板上报；真实 Prometheus；30 分钟窗口是否合适要按模块调；PostgreSQL、MySQL。
- **注意**：`forecast_module` 新增 `rec_sustain_minutes`；新增系统参数 `analysis.rec_sustain_minutes`（默认 30），系统参数个数 62；`ReplicaPlan.needed` 的含义变了（不再含节奏限制），节奏在 `this_round`。

2026-11-25（第二次）：Limits 系数、全副本总量、AI 分析不预生成、列头术语与线宽
- **做了什么**：①推荐 Limits ＝ max(推荐 Requests, P99 × Limits 系数)：原来的“再加余量”在填 110 时成了 P99 × 2.1（7.75 核），改为系数（120 即 ×1.2）；系统参数 `analysis.rec_limit_factor_percent`（默认 120，100–500），模块字段 `rec_cpu_limit_factor`／`rec_memory_limit_factor`（0 跟随系统，否则 1–5）；迁移把旧余量转成 1＋余量、旧参数行转成 100＋旧值，一次性。②全副本 Requests／Limits ＝ 单 Pod × 工作负载现在的副本数（12 × 16 GiB ＝ 192 GiB），不再用 Prometheus 求和（24 个 Pod 的量，384 GiB）。③AI 分析：进入页面不请求也不显示上次的结果（原来存在浏览器里，进入页面就出现），只有点“AI 分析”才请求。④配置方案和副本方案的列头“按 P90 推荐”等，图例说明列是推荐值、实测 P90／P95／P99 不随配置变。⑤折线图 Requests 与 Limits 同宽 3.9（原压在推荐线下的 5.6 的 70%）。
- **我的理解（请纠正）**：“110%”读作 ×1.1；“全副本”读作单 Pod × 工作负载现在的副本数；内存推荐 12 个副本是计算结果（内存总量不随副本缩小），没有改规则。
- **验证**：`go test -p 1 ./pkg/...`、`go vet`、`gofmt`；前端 `vue-tsc`、单元测试；迁移用临时库测试（旧列、旧参数行、重复运行）。
- **没验证**：真浏览器里的新线宽、列头和 Limits 公式显示；真实环境的迁移；真实 operator 的上报。
- **注意**：`forecast_module` 新列 `rec_cpu_limit_factor`、`rec_memory_limit_factor`，旧的 headroom 列保留在库里但不再读；系统参数键改名（旧行迁移时删除）。

2026-11-25（第三次）：低使用量依据、常态与高负载时段、方案②口径、参数查看、策略合并说明、页面传输
- **做了什么**：①副本依据新增“现在 N 个副本时每个 Pod 的使用量占 Requests 的 X%（目标 Y%）”：内存 P95 85.2% 就在 85% 目标上，所以 12 个副本是算出来的；②方案②：85% 是目标占比、6.01 GiB 按规格取整到 6.06 GiB，取整后只差一个规格按“没有调整”；Limits 与“可降低”的依据；百分位由平台对 Prometheus 原始点计算，来源表写采样步长；③新增“常态与高负载时段”（`BuildLoadProfile`，按小时的 P95 需要副本数、常态、最忙、高峰时段、超过常态承载的时间、按时段调整可省的副本小时）；④模块管理操作栏“参数”：只读列出全部参数的生效值、单位、来源、含义；⑤固定副本数与策略合并：说明改写，三种模式不变；⑥页面传输：静态文件 gzip＋缓存头＋304，构建拆出 naive-ui、vue 库。
- **我的理解（请纠正）**：“按小时”读作一天里的 24 个小时（模块时区），常态读作居中的那个小时；高峰时段的扩容只估算省多少，不自动生成时间周期；“参数”读作只读查看，只有系统设置的参数模块里还不能单独改。
- **验证**：`go test -p 1 ./pkg/...`、`go vet`、`gofmt`；前端 `vue-tsc`、单元测试；真浏览器（临时库、假 Prometheus）：列头、常态与高负载时段块、依据里的新行、参数窗口。
- **没验证**：有真实日周期的数据时的柱图（假数据是平的，只有单元测试覆盖）；页面交互卡顿的根因和渲染耗时；真实 operator 上报。

2026-11-25（第四次）：实际负载的 24 小时分布、综合标签、邮件带模块身份
- **做了什么**：①“常态与高负载时段”分为“副本数时段分布”和“实际资源负载时段分布”：最近 24 小时 24 个大方块，每个按 5／10 分钟分格，CPU、内存各一行，按常态副本数能承载的量区分常态和高负载（`AddRecent`）；②“综合（取最大）”改“综合”，副本方案行名改 CPU Requests／Memory Requests，表头加“?”说明单 Pod 口径；③邮件新增模块与工作负载、Pod 明细、近期运行情况三张表，主题带集群和命名空间；详情新增 `identity`（operator 上报的集群和 Pod）。
- **我的理解（请纠正）**：“集群”读作 operator 上报的集群名，没有上报时用数据源名并注明；“Pod 名称”来自 operator 上报，不从 Prometheus 查；“高负载”读作超过常态副本数能承载的量；方块的 5／10 分钟受使用量查询的步长限制。
- **验证**：`go test -p 1 ./pkg/...`、`go vet`、`gofmt`；前端 `vue-tsc`、单元测试；真浏览器（临时库、假 Prometheus）：新区域的 48 个大方块、288 个小格、提示文字和“?”。
- **没验证**：有真实日周期数据时的颜色分布；邮件的实际发送和邮箱里的显示（只测了表格内容）；有 operator 上报时的集群名和 Pod 明细（后端测试覆盖，浏览器里没有上报数据）。

2026-11-25（第五次）：官网补资源大盘、模块配置、模块策略、集群大盘与 Operator 上报
- **做了什么**：官网新增一组“资源大盘与模块配置”（中英文各 4 篇，共 40 篇）：①资源大盘与推荐依据（数据来源、P90/P95/P99 与持续使用量、方案①②的算法、使用量低为何副本多、OOM 与限流、常态与高负载时段、依据窗口、AI 分析与邮件、使用边界）；②模块配置说明（四组配置逐项的含义、默认值、怎么填，Limits 系数与准入 limit 系数的区别，一次完整配置的示例）；③模块策略与合并顺序（预测模式、时间周期、指标触发、固定副本数）；④集群大盘与 Operator 上报（集群指标声明、模块指标与集群指标、上报内容、cluster.name）。新增 6 张图（`scripts/site_diagrams.py`）：数据流、Requests／Limits 算法、副本数算法、常态与高负载时段（示意）、策略合并顺序、模块配置与控制内容；首页加两张入口卡，常见问题、概念、AI 助手、准入与伸缩补链接和问答；生成脚本里图的占位符支持带连字符的名字。
- **约束**：不写没有实现或没有验证的能力；Operator 只用模拟客户端验证、没有真实集群，写在使用边界里；准入与自动默认关闭；图里的数字标明示意或来自代码里的示例；不复制需求原话。
- **验证**：`python scripts/build-site.py`、`python scripts/check-site.py`（87 页、资源、锚点、双语目录）、`node --check`；Chrome 里看了 6 张图的亮色、暗色和中英文、文档页版式、手机宽度无横向溢出。
- **没验证**：页面里的数字是代码与测试里的默认值和示例，没有在真实负载下看过；没有推送或发布 Pages。

2026-11-25（第六次）：官网部署：产物在、deploy-pages 却列不到
- **现象**：`deploy-pages` 报 “Found 0 artifact(s) … No artifacts named github-pages”，换成 v5 也一样。
- **查到的**（仓库公开，用 GitHub REST 读了运行记录，没有登录）：失败的运行里 `upload-pages-artifact` 步骤成功，运行的产物接口列出一个 `github-pages` 产物（495 KB，未过期）；`deploy-pages` 通过产物服务（Twirp `ListArtifacts`）列这次运行的产物却是 0 个。2026-11-06 的运行用同样的工作流成功，GitHub 状态页没有相关故障。根因（为什么产物服务列不到）没有查到。
- **做了什么**：`.github/workflows/pages.yml`：①`configure-pages`、`upload-pages-artifact`、`deploy-pages` 升到 v6、v5、v5（Node 24 动作）；②上传后打印 `artifact_id` 与归档大小；③`deploy-pages` 设为 `continue-on-error`，它失败时用上传步骤返回的 `artifact_id` 调用 Pages 接口（`POST /repos/{owner}/{repo}/pages/deployments`，带 OIDC 令牌和 `GITHUB_SHA`）创建部署，每 5 秒轮询到 `succeed`，最长 10 分钟；环境地址取两者之一的 `page_url`。
- **没验证**：回退路径只做了脚本语法检查，没有在 GitHub 上运行。

2026-11-25（第七次）：官网换成功能页面截图
- **做了什么**：上一次官网新增的六张架构风格示意图不要了（`scripts/site_diagrams.py` 和 `site/assets/diagrams/` 回到加图之前），换成程序真实页面的截图：官网正文用 `<div data-screenshot="名称">说明</div>` 引用 `website/screens/{zh,en}/名称.png`，生成时复制到 `site/assets/screens/`，点图打开原图。中英文各 19～20 张：资源大盘的模块列表、模块资源分析（方案表、折线图、常态与高负载时段两种情形、OOM 卡片）、两个计算依据窗口、模块列表与“参数”窗口、模块编辑页的各组配置（指标来源、容量、计算系数、OOM 保护、副本边界与节奏、时间周期、指标触发、固定副本数与合并顺序）。
- **怎么拍的**：新建一个临时库，三个模块加一个（共四个）、一个按模块出数据的模拟 Prometheus 和模拟的 Operator 上报（Pod 模板、Pod 列表、集群名 demo），浏览器宽 1200，中英文各拍一遍；页面里写明图片取自模拟数据，数字只用来说明界面。
- **顺手改的程序**：拍图时看到计算依据里两处写的和算的不一致：①单 Pod 配置的 Limits 一行写的是“max(候选 Requests, 持续 P99 × 系数)”，实际是“max(最终 Requests, 原始 P99 × 系数)，向上取整”，Requests 被“合理”保持时差一截（6.31 对 6.25）：现在写最终 Requests、原始 P99 并标上取整；②副本数的 Limits 保护一行用的是持续 P99 总量，实际用原始 P99 总量：现在显示原始值。（web 仓库，含单元测试。）
- **发现没修**：英文界面的模块列表，操作列比六个按钮窄，“编辑”被“启用”列盖住、“旁路”被截；中文界面没有这个问题。所以英文页面没有放模块列表的图。
- **没验证**：截图是模拟数据下的界面，没有在真实集群和真实 Prometheus 上拍；英文模块列表的问题没有找到原因；没有推送或发布 Pages。

2026-11-25（第八次）：进度口径调整
- **你的要求与我的读法**：①P6 完整需求标“已验证”——读作需求已验证（不是实现已验证）：P6-01 LDAP 已实现、P6-02 增强算法未做、P6-03 Adapter 有意不做，分开写；②“版本闭环”暂缓——读作产品闭环（P8）里还没做的 B3 告警联动暂缓，B1、B2 保持已实现（成本闭环 P9 本来就是暂缓）；③PostgreSQL 已完成兼容、SQLite 是本地验证环境，三库的兼容和验证分开写（第 1.1 节），PostgreSQL 不写成未兼容、也不写成已验证，MySQL 保持待确认；④页面性能优化进行中（第 4.1 节）；⑤“设计收敛 P0 到 P01 和 P04”读作 P0-01～P0-04：改称 P01～P04，补范围、交付、完成条件、依赖和状态，并写明它们不是阶段 P1～P4；⑥副本执行、闭环与运维回填、排行榜、指标导出、算法质量补了任务定义（第 4.1 节）。
- **顺手改的**：副本执行一行还写着 PredictiveScaler CRD 和 Prometheus 决策来源，这两个在 2026-10-31 已删除，已按现状改写。
- **没做**：没有改代码，没有在 PostgreSQL 上验证任何东西；P6 的“已验证”和 PostgreSQL 的“已兼容”依据是你的确认，不是我跑出来的结果。

2026-11-25（第九次）：A5、B5、B6——每日 AI 建议，超时总表入库

- **你的要求**：“A5 B5 B6 先完成下”。读作 P10 的 A5（LLM 周期建议）、P11 的 B5（前端体验）和 B6（超时配置治理）。
- **对账**：B5、B6 在规格里 2026-11-19、2026-11-20 已做完（第一部分、第十一部分），进度表没有同步，这一次改了；B3、B4 同样已做。**这一次 B5、B6 的新增只有两处**：B6 的总表（`timeouts-and-limits.md`）原来在被 Git 忽略的 `docs/` 里，现在放进技能的 references（[timeouts-and-limits.md](../.agents/skills/requirements/references/timeouts-and-limits.md)），补了新增的几行；`analyze_resources` 一次读多个模块，超时单独定为 100 秒（其余工具 20 秒）。
- **A5 做了（并入 P11 的 C6）**：工具 `analyze_resources` 改为读资源大盘的同一套分析（`forecastsvc.ResourceAdvice`，最多读 40 个启用模块、一次回答最多 20 个，一次 4 个、每个 45 秒；读不到的列入 `skipped` 并写原因）；一个每日 AI 任务（来源 `advice`，每天 8 点，固定问题：只调一次工具、数字都来自工具、可信度低的写成不确定、只写报告不改任何东西）；报告随任务运行记录入库；资源大盘的模块列表上方显示最近一份报告、下次生成时间，最近一次运行失败时写出原因并保留之前的报告。接口 `GET /overprovision/advice`、`GET /overprovision/ai-advice`、`POST /overprovision/ai-advice/enable`、`POST /overprovision/ai-advice/run`；看报告跟资源大盘的权限，开启和现在生成跟 AI 任务的权限。
- **验证**：Go 测试（新的建议与大盘同一模块的数字逐项相等、排序、任务状态与失败显示、权限迁移、工具的新结果）；前端类型检查与单元测试；**在真浏览器里**（临时库、假 Prometheus、假的会调工具的语言模型）：开启 → 任务引擎运行 → 假模型调工具 → 报告出现在大盘；关掉语言模型后“现在生成”失败，块里写出原因并保留之前的报告。
- **没验证**：真实语言模型是否按提示词写报告、会不会改数字；真实 Prometheus 下读 40 个模块的耗时；PostgreSQL、MySQL；多个副本同时到点时只生成一份（靠任务引擎的唯一键，没单独试）。**没做**：节点与集群级的建议（C10）、C11。

2026-11-25（第十次）：P12 Cluster Agent 与集群大盘的执行计划

- **你的要求**：Controller 扩缩容过程上报、Karpenter 节点变更根因、Pod 生命周期异常、集群资源大盘、节点标签日报，外加启动时绑定集群，保留“除授权工作负载的 scale 外一切只读”。
- **做了**：新增 [cluster-agent-p12.md](../.agents/skills/requirements/references/cluster-agent-p12.md)：现状对照（逐项写缺口）、待确认 E1～E7、工作包 D0～D8 与顺序、设计要点、目标 RBAC、对应需求第十一部分的验收表、无法验证的部分；进度表加了 P12 一行，技能入口加了说明。
- **发现与你要决定的**：①现在的集群名是平台的一个系统参数，operator 没有集群参数、模块没有所属集群，所以“启动绑定集群”要连登记、密钥绑定、模块归属和迁移一起做（D1）；②需求要读全集群的 Pod，与 P10 已经定下的“只统计已配置的模块、不自动发现全部”（E2、E3）冲突，D0 要重新决定，代价是 Agent 内存随 Pod 数增长；③选主要写 `leases`，不是“只读”，计划里把它作为唯一的写例外并限定命名空间（E6）；④（2026-11-25 按你的两次纠正改）这一块**不特指 Karpenter，也不只是节点**：D5 对 Node、Pod 等记状态变化并追因，原因取 Kubernetes 自己给的（Node 条件与污点、容器状态、Pod 条件、Events），原样保留，认不出来的写“原因未知”；对象之间只在有证据时才连成因果（节点 NotReady → Pod 被驱逐），时间相邻的只标“相关”；Karpenter、Cluster Autoscaler 只是装了才读的可选来源。事件的原因字符串各版本不同，要等你给的真实样本。
- **没做**：没有写代码，没有改 RBAC，没有验证任何东西。

2026-11-25（第十一次）：P12 的 E1～E8 已答复，计划按答复重写

- **你的答复**：E1 同意，现有的 Pod 副本调整功能不要受影响；E2 连接后用户可以配置过滤哪些 Namespace；E3 要支持多云扩展，原因从 Event 获取，手动、自动（如 Karpenter）都有；E4 默认 3 天，系统配置可设，过期清理；E5 日报先保留不做；E6 用 Kubernetes 的 lease，和其他 controller 一致，主 Operator 操作、其他不操作；E7 还是之前的，发生了对应的事件，可以从 Prometheus 获取；E8 先 Pod、Node、工作负载、HPA（HPA 指 Kubernetes API 提供的扩缩，不是自己的）。
- **计划的变化**：①原因来源只用 Event（加对象自己的状态字段，因为 OOMKilled 的退出原因只在容器状态里），**不再读 Karpenter 的 NodePool/NodeClaim**，目标 RBAC 里去掉；多云扩展靠一个事件解释器注册表，“自动”按来源组件认，“手动”只在有证据时才标，不把没有自动事件当成手动；②变化当时与之前的使用量由平台按事件时间查 Prometheus，Agent 不再滚动保留每个节点和 Pod 的采样，省内存；每个集群要绑定一个 Prometheus 数据源；③Namespace 过滤是平台上每个集群的设置，经现有的 `operator/settings` 下发，没配置之前读全部（这是我的读法）；④保留期一个系统参数，默认 3 天，清理走任务引擎；⑤D7 日报暂缓，节点标签仍读（大盘筛选用）；⑥选主沿用现有的 `--leader-elect`，新增的采集和现有的 `InventoryRunner`、`ModuleSync` 一样只在当选副本上跑；⑦追因对象是 Node、Pod、工作负载、HPA，HPA 的记录也是判断“这次副本变化是不是 HPA 做的”的证据；⑧“不影响现有副本调整”写成硬性约束：采集独立的协程和错误域、有总开关、上报字段只增不改、旧 Operator 照常工作、现有测试全部通过、采集故障注入下扩缩容不变。
- **没做**：没有写代码，没有改 RBAC，没有验证任何东西。

2026-11-25（第十二次）：P12 的 E1～E4 做完

- **你的要求**：“E1 - E4 先完成下”。做的是这四项决定本身：集群标识与隔离（E1，现有的副本调整没有改动）、连接后配置 Namespace 过滤（E2）、原因从 Event 取并支持多云扩展（E3）、保留 3 天可设并清理（E4）。
- **做了**：集群登记与密钥绑定，`--cluster`，平台按密钥绑定的集群核对，模块与 Operator 只读写本集群的；集群页（登记、绑定密钥、命名空间过滤、事件抽屉）；Operator 在当选副本上只读采集 Event 并发给平台；事件解释器（内置规则 + 系统参数 `cluster.event_rules`，认不出的写“未归类”，不猜）；`cluster.retention_days`（默认 3）与任务 `cluster.prune`；RBAC 加 `events` 只读；新增 RBAC 测试，除 scale 与选主外有写动词就失败。细节与验证见规格末尾 [cluster-agent-p12.md](../.agents/skills/requirements/references/cluster-agent-p12.md) 的“已做的第一部分”。
- **在浏览器里查出来的**：同一个工作负载在第二个集群建模块被“已有模块管理这个工作负载”挡住（唯一索引已带集群，DAO 的检查没带），已修并加测试。
- **要你知道的**：①“除 scale 外只读”实际有两个原来就有的例外：选主的 `leases` 和 Helm 角色里给选主记事件的 `events` create／patch，没有收窄；②资源大盘、集群大盘的页面还没有集群选择，仍看默认集群；③准入（Kyverno）按工作负载找模块不分集群；④命名空间过滤现在只作用于事件。
- **没验证**：真实 Kubernetes 里 Operator 的 informer 与 RBAC、真实 Karpenter／Cluster Autoscaler／各云的事件格式（内置规则按名字片段匹配，没对过真实事件）、PostgreSQL 与 MySQL 的新表与索引重建、Helm 渲染、多副本选主切换、`cluster.prune` 到点运行。

2026-11-25（第十三次）：P12 的 E6～E8 做完

- **你的要求**：“E6 - E8 也完成下”。E6 用 Kubernetes 的 lease、只有主 Operator 操作；E7 变化时的资源从 Prometheus 取；E8 追因对象是 Node、Pod、工作负载、HPA（Kubernetes 的）。
- **做了**：①E6：新增的事件采集和变化采集都只在当选副本上跑，变化采集在自己的 cache 里，只在平台说采集时才建、关掉就停，备用副本不占内存；用测试钉住“只有当选副本操作或读取集群”；②E8：Node、Pod、工作负载（副本数，带 `managedFields` 里最新的写入者）、HPA 的状态变化检测，原因取对象自己给出的；③E7：每条变化带变化时的配置，用量由平台的任务在“后”的时间过去后向 Prometheus 查变化前、时、后，没有就写“未取到”，不写 0；④因果在读的时候算：只有三种证据才写“原因”（Pod 的原因或事件里写了节点名；StatefulSet 缩容与它的 Pod 终止；HPA 决定的副本数与工作负载的副本一致），位置和时间相近的只写“相关，不一定是原因”；⑤集群页的“变化”抽屉与“详情”弹窗。细节与验证见规格末尾“已做的第二部分”。
- **要你知道的**：leases 的权限没收窄；Operator 对着真实集群、真实 Prometheus 的默认查询、PostgreSQL 与 MySQL 都没验证；Pod 到工作负载的名字是推出来的，推错了查不到序列，写“未取到”；ReplicaSet 属主没有跟踪，所以 Deployment 的 Pod 终止只能写“相关”。
- **没做**：本 Operator 自己的扩缩过程（耗时、执行后实际副本）、D4、D6、Metrics API 与全集群存量采集、D8 压测；官网这一页。

2026-11-25（第十四次）：模块资源大盘——方案二的排列与依据、时段分布的口径与比例

- **你的要求**：只改模块资源大盘：方案二的 Limits 不该按 Requests 的百分比推；CPU Requests 与 Memory Requests 一组、CPU Limits 与 Memory Limits 一组；时段分布要写明是 Requests 还是 Limits、常态承载怎么算；颜色与长度比例要和数值一致；写明 P75／P90 的算法。
- **先说发现**：引擎里 Limits **本来就不是** Requests 的比例，而是 `max(推荐 Requests, 单 Pod 的 P99 使用量 × Limits 系数)`（系数默认 1.2，模块可单设）；四个口径下的 Limits 数相同，是因为 P99 使用量不随口径变，页面又没写依据，所以看起来像按 Requests 推的。所以**数没有改**，改的是让依据看得见。平台只算 P50、P90、P95、P99、Max，**没有 P75**，分位数用最近邻秩法（排序后取第 ⌈p×n⌉ 个，不插值）。
- **做了**（只动模块资源大盘的两个组件、文案和一个工具函数）：①方案二按“Requests（CPU、内存）”“Limits（CPU、内存）”两组排列，加组标题；②每一行写依据：Requests 行写各百分位 ÷ 目标占比取最大（选了口径就写那一个口径的算式）；Limits 行写“P99 使用量 X × 系数 Y，且不低于推荐的 Requests，不随口径变化，也不是 Requests 的固定比例”；卡片末尾写分位数怎么算；③时段分布：条形高度从 0 起按副本数的比例画（不再有最小高度的垫高），最忙的小时满格，数字写在条形上方，常态小时绿色、高于常态的小时橙色并更长；写明副本数是按 Requests 算的、常态是 24 小时的中位数；④实际负载的格子：绿色（常态承载以内，越深越接近）到橙红（超过），每行写出“常态承载 = 常态 N 个副本 × 单 Pod Requests × 目标占比 = 值”，格子的提示写“全副本实际使用 X，占常态承载（Y）的 Z%”。条形比例和颜色由 `utils/load-profile.ts` 的单元测试把关（更大的数一定更长）。
- **验证**：前端 `vue-tsc`、113 个单元测试；真浏览器（临时库、假 Prometheus、编造名字的模块）中英文；量过条形：数值大的一定更长，满格的是最忙的小时，单个条形与期望比例差在 1.5% 内（边框与像素取整）。
- **没做／要你知道**：你说的“样式图”“文档示例图”**这次没有收到**（只收到当前页面的两张截图），所以颜色按你文字里的约定（绿小橙大）做、布局按你写的分组排，没有逐像素对照；你的需求里要求“CPU Requests、Limits 结合 P75、P90 分别计算”，引擎没有 P75，Limits 也不该按 P90 算（Limits 是防峰值的上限），所以我没有改计算，只把依据写明；如果要让 Limits 随口径变，需要你定规则。需求里的“7.75 核”“4.3 核”等是你环境的数字，我没有照抄。

2026-11-25（第十五次）：集群名可以改，Operator 日志写出被拒的原因

- **你的反馈**：集群名必须能改，默认集群叫 default 没有意义；启动参数应该按集群名自动生成。
- **做了**：集群页的集群名可以编辑（默认集群也可以），“Operator 启动参数”随输入的名字自动变；改名时按这个名字关联的**模块、访问密钥的绑定、事件、变化、节点与工作负载记录**在一个事务里一起改，默认集群改名还同步系统参数 `cluster.name`；改成已有的名字或不合法的名字会被拒绝；页面在改名时提示“已经用旧名字启动的 Operator 要改成新名字”。没带集群名的 Operator 仍然属于默认集群，不受改名影响；Operator 的日志现在写出平台拒绝的原因（例如“凭据绑定的是集群 X，而这个 Operator 是为 Y 启动的”），不再只有 `platform answered 403`。
- **验证**：Go 测试（改名带走所有关联行、别的集群不受影响、默认集群改名后无集群名的 Operator 仍是它、旧名字被拒）；`go test -p 1 ./pkg/...` 通过；真浏览器里改默认集群名：访问密钥的绑定、`cluster.name`、新名字 200、旧名字 403、没带名字 200。
- **要你知道的**：改名不会通知已经在跑的 Operator：用旧名字启动的要改参数并重启；这次遇到的 403 就是“密钥绑定的集群名”和“Operator 带的集群名”不一致。**没验证**：PostgreSQL、MySQL 上的改名事务。

2026-11-25（第十六次）：大请求体被截断成 unexpected EOF（平台的操作日志中间件）

- **现象**：Operator 能连上之后，平台对事件批次（500 条、128 条）和清单报告都回 `400: unexpected EOF`，Operator 把它们当作“平台永远不会收的”丢掉了。
- **根因**：`pkg/app/middleware/operation_log.go` 的 `captureBody` 为了记日志先读请求体的前 32KiB，然后**只把这 32KiB 当作请求体还给后面的处理函数**，超过 32KiB 的 POST 到了处理函数就被截断，JSON 读到一半就是 `unexpected EOF`。这是平台里原来就有的问题，不是 Operator 或新功能引入的：任何超过 32KiB 的 POST／PUT 都会这样（清单报告在节点多的集群上早就会超）；这次事件与变化的批次更大，一下子暴露了。
- **修了**：读完日志要的部分后，把已读的和剩下的拼回去，处理函数拿到完整的请求体；日志仍然最多留 32KiB。单元测试覆盖 10 字节到 2MiB 的请求体，旧代码下测试失败（32776 字节到了处理函数是 32769 字节）。真服务器上：500 条事件（410KB）、400 个节点的清单报告（148KB）、300 条变化（196KB）都 200，操作日志各留 32768 字节。
- **要你知道的**：升级平台后，Operator 下一次上报就会成功；这次被丢掉的 128 条与 500 条事件和那份清单报告**不会补发**（Operator 按“平台永远拒绝”丢掉了），清单每隔一段时间会再报一次，事件之后新发生的会正常上报，已经丢掉的老事件不会回来。没验证：Operator 前面还有反向代理时的行为。


2026-11-26（第十七次）：前端卡顿与动画不流畅

- **量法**：真 Chrome + CPU 降速 4 倍，量页面切换、列表页、折叠侧栏的帧、长任务、样式与布局耗时（headless、软件渲染，绝对数值只作相对比较）。
- **根因（按影响）**：① 列表每个单元格都是带提示框和尺寸观察器的 `NEllipsis`：100 行的页面 4 倍降速下卡一帧 11.5 秒，200 行 13.9 秒，页面有 5000～8000 个 DOM 节点；② 外壳（头部、标签、侧栏、内容、页脚）都用 `transition: all 0.3s`，折叠侧栏的 0.3 秒里内容区的左边距每帧变化，整页（含大表格）每帧重排，表格还因容器宽度每帧变化而每帧重算列并重渲染；③ 页面切换 `out-in` 两段各 0.3 秒、`transition: all`，新页面要 0.6 秒才出现；④ 图表在容器每帧变化时每帧重画整张画布；⑤ 侧栏菜单每次路由变化都重渲染 10 个分组；菜单对象被深层响应式代理。
- **改了**：`expandable-data-table.vue` 的单元格改用 Naive 自带的 `performant-ellipsis`（鼠标移上去才创建提示框，提示内容不变），列要填的宽度等容器宽度稳定 120 毫秒后才使用（第一次测量立即使用）；`admin-layout` 的公共过渡改为只动侧栏宽度和颜色（侧栏本来就是叠在内容上的，折叠只重排一次，内容区的左边距立即变化）；页面过渡各半段缩到 0.15 秒，只动透明度和位移（合成器处理，不引起布局）；`useEcharts` 的缩放在容器稳定 100 毫秒后才执行；侧栏菜单展开键没变时不再赋值；菜单列表改 `shallowRef`。
- **效果（同一台机器、同样 4 倍降速，前后对比）**：100 行页面最差一帧 11.5 秒 → 2.3 秒，200 行 13.9 秒 → 3.0 秒，主线程总耗时约 13 秒 → 3.6 秒；折叠侧栏一秒内的帧数 7～35 → 27～56，布局耗时约减半。
- **验证**：类型检查与 113 个单元测试通过；真浏览器里：被截断的单元格悬停仍显示完整文字提示，折叠后表格和图表按新宽度重排（1266 → 1400），页面切换后新页面正常显示，无控制台错误。
- **没做到／没验证**：切换到普通页面（十几行）的耗时基本没变，剩下的是 Naive UI 自己的组件挂载和外壳（面包屑、标签、菜单）的重渲染，需要更大的改动（例如拆分外壳的响应式依赖）才能再降；200 行的表格仍然偏慢（约 3 秒/4 倍降速），要再降需要虚拟滚动，但它与展开行不兼容；没有在真实低配机器上测；首屏主包仍约 2.5MB（含整套 carbon 图标与两套语言包），本次没动。

2026-11-26（第十八次）：变化状态与 AI 诊断、资源大盘方案二与真实副本数、集群指标与 Operator 上报的关系

- **集群变化**：「从 → 到」改为「变化状态」列：有前后两个状态时写 `Running to ErrImagePull`，只有一个就写那一个（`3 to 5`、`CrashLoopBackOff`），都没有写 `-`；ErrImagePull、ImagePullBackOff、CrashLoopBackOff、OOMKilled、Failed、NotReady 等故障状态用红色标出。详情里的「变化状态」和关联变化的标题同样改了。
- **一键 AI 诊断**：变化详情里「这个对象前后几分钟的事件」旁有按钮，调 `POST /api/v1/clusters/:id/changes/:change/diagnose`。平台把自己已有的事实（变化、对象给出的原因、容器状态、Requests/Limits、前后使用量、前后 5 分钟的事件、可能的原因与影响及其证据）整理成 JSON（至多 24 KiB）交给默认语言模型；回答固定四段：异常原因（区分“已确认”和“推断”）、修复方法（带 kubectl 的具体步骤）、验证方法、未知信息。只读，不改任何东西；集群名和 Operator 名不发给模型。界面有“正在分析（已 N 秒）”、失败原因、重新诊断、复制；换了变化再打开，旧答案不会串过来。助手没开或没配模型时，失败原因就是原来的提示（409）。
- **资源大盘方案二**：Requests（CPU、内存）排在一起，Limits（CPU、内存）排在一起，仍是一张表；去掉了分组行和每行下面的小字，两组之间改成一条较粗的分隔线；P90、P95、P99 各自的「使用量 ÷ 目标占比 = 需要、余量、推荐」和 Limits 的计算过程收进每行的「?」提示里（目标占比不低于 100% 时写明不留余量）。
- **常态与高负载时段用真实副本数**：条形长度、条上的数字和「实际副本数」一行都是模块副本数指标（Prometheus）逐小时的中位数（`LoadProfile.Hours[].Actual`，另有最少、最多和采样数；最近 24 小时每小时一格）；按使用量估算需要的副本数改成蓝色短横线，图例和文字都写明“估算值，不是实际副本数”。模块没有副本数指标或没返回数据时不画条形，提示原因，也不拿估算值顶替。条形颜色只表示该小时用量是否高于常态，提示里写了数据来源（指标名、采样数）和估算公式。
- **突出色与边框重叠**：能确认的重叠在「最近 24 小时」的大方块：高负载小时的橙色边框和里面橙到红的小格同色，贴在一起分不开。现在边框 2px，小格与边框之间有一圈中性色，底色不再用小格的颜色。方案二表格里“综合”列的蓝底没有改。
- **集群指标与 Operator 上报的关系（检查结论，没有改数据流）**：Operator 上报的是配置和状态（节点清单含 Ready 与可分配资源、工作负载副本与 Pod 规格、事件、变化），存库；它不报使用量，数 Pod、Requests 也只数模块的 Pod。集群大盘的 16 项集群指标是向 Prometheus 现查（不存库）。其中 9 项只有 Prometheus 有（4 项使用量、4 项全集群 Requests、Pod 数），必须声明；7 项（节点数、Ready 节点数、可分配 CPU 与内存、节点 Ready）Operator 也在报，两边各取一份且互不核对，指标模板里要再声明一遍，属于重复配置，不是重复存储。集群大盘页加了「数据从哪来」折叠说明（表格列出这 16 项各自的原因）。要不要让这 7 项在没声明模板时改用 Operator 的上报，是产品决定（它会让这几个数不再是一条可核对的 PromQL），没有做。
- **验证**：Go：`overprovision`、`clustersvc`、`assistant`、`forecastsvc`、`app/...` 的测试通过（新增变化事实、实际副本数两组测试）；前端类型检查与 113 个单元测试通过；真浏览器（假的模型和假的 Prometheus，管理员账号）：变化状态列、详情、诊断（进行中、答案、重新诊断、模型出错）和模型收到的内容（含事件，不含集群名和 Operator 名）、方案二表格与「?」、实际副本数与估算横线、集群大盘说明，无控制台错误。
- **没验证**：真实语言模型的诊断质量；真实集群上报的事件；非管理员角色能否调用诊断接口（权限沿用 `POST /api/v1/clusters/*`，只试了管理员）；有明显高负载小时的模块里橙色边框的新样式（演示数据各小时用量接近）；模块没有副本数指标时的提示页面（只有后端单测覆盖）。

2026-11-26（第十九次）：工作负载自动注册、注册后的配置与一键复制

- **评估**：
  - **标识用标签，不用注解**：注册开关是标签 `kube-res-foresight.io/register=true`。标签由 API 服务器直接筛选，Operator 只读带标签的 Deployment、StatefulSet、DaemonSet，不用读集群里所有的工作负载；注解不能筛选，只能全量读再过滤。值固定为 `true`，写错就不注册。随开关带的选项是注解 `kube-res-foresight.io/copy-from=<模块名>`（自由文本，没人按它筛选）。
  - **开关**：每个集群一个「自动注册工作负载」（集群页，默认关）。决定在平台，不在 Operator：Operator 只上报带标签的工作负载，平台按集群开关决定注册与否；开关关着，Operator 连列表都不做（先向平台问设置）。Operator 另有启动参数 `--register-workloads`（默认开，Helm `clusterAgent.registerWorkloads`）可以在它那一侧整个关掉。
  - **自动获取**：命名空间、类型、名称、唯一的容器名（有多个就留空）、Pod 模板里各容器 Requests 的合计（写入模块的单 Pod CPU/内存 Requests），以及目前的副本数（只用于上报，不变成上下限）。
  - **必须手填，不猜**：副本数上限（不能为 0，0 会把工作负载夹到零个副本）、读哪些指标（至少一个打开的 CPU 或内存来源）、下限不能高于上限；其余用默认值。
  - **复制**：副本数上下限与调整节奏；数据与预测周期；资源边界、系数与 OOM 保护；预测方式；指标来源（同一个指标模板，查询里写了 `{{namespace}}` 或 `{{workload}}` 的才复制，写死了某个工作负载的跳过并说明）；时间周期。不复制：名称、描述、集群、命名空间、工作负载、服务、容器、启用状态、模式、旁路、Operator 读到的 Pod 规格、预测是否开启。目标模块要先禁用；同名的来源和周期保持原样。
  - **安全状态**：注册出来的模块是禁用的、观察模式、不开预测、不旁路，上下限都是 0；`MissingToEnable` 在表单、批量启用和复制之后都挡着，缺什么按条说出来；手工建的模块和已有模块不受影响。
- **做了**：
  - **接口：** `POST /operator/registrations`（Operator 上报）；`POST /modules/:id/copy-config`（`from_id`、`groups`）；模块带 `auto_registered`、`enable_blockers`；集群带 `auto_register`。
  - **平台：** `clustersvc.Register`（名称 `命名空间-名称`，被占用依次加类型、集群名、序号；同一工作负载只会有一个模块，已存在的不动；`copy-from` 指名的模块在注册时就把参数带上，仍是禁用的）；新包 `modulecopy`。
  - **Operator：** `WorkloadRegistrar`，在选主的副本上独立运行，不拖慢扩缩容。
  - **前端：** 集群表单的开关和说明；模块列表“待配置/可启用”；编辑窗口的提示和「从其他模块复制配置」（选模块、选参数组、复制后表单刷新，没复制的项和原因列在按钮下）。
- **验证**：
  - **测试：** Go 的 `clustersvc`、`modulecopy`、`model`、接口层、Operator（fake client）测试通过。
  - **浏览器：** 假 Prometheus 的演示库，管理员账号。
  - **开关：** 开关关着上报不注册；在集群页打开后注册出 3 个禁用模块，再报一次不重复。
  - **启用：** 太早启用被拒并说明缺什么；复制后只剩指标来源的提示，补上通用来源后启用成功；带 `copy-from` 的模块注册时就有参数和来源。
  - **缺陷：** 浏览器里找到一个：集群的 `Update` 没写 `auto_register`，开关保存不上（已修并加测试）。
- **没验证／没做**：
  - 没有在真实 Kubernetes 里让 Operator 列出带标签的工作负载（只有 fake client 测试）；Helm 的 DaemonSet 读权限已随 `registerWorkloads` 一起给。
  - 用户删掉自动注册的模块后，只要标签还在，换一批带标签的工作负载或重启 Operator 时会再注册一次（Operator 只在上报内容变化、或开关刚打开时上报）；要彻底不再注册，去掉标签。没有做“墓碑”记录。
  - 复制只能在编辑窗口里做（一次一个模块），没有批量复制。

2026-11-26（第十九次补）：一键 AI 诊断 504、页面上的说明文字

- **504**：诊断原来在一个请求里等模型，真实模型比网关等得久，页面收到 504。现在诊断先排成一个后台任务（`cluster.diagnose`，沿用聊天的后台任务：排队、读进度、边写边显示），请求几秒内返回任务，页面读到结束为止；助手没开或没配模型时仍在排队前就被拒。验证：假模型延迟 8 秒，页面显示等待秒数，结束后显示四段答案，无控制台错误；没有用真实模型和真实网关复现 504。
- **页面文字**：集群变化列表上方原来的一大段说明（把“只有证据才写原因”等规则写成了文字）、详情里使用量下面和页尾的两句规则说明删掉了；列表上方只留一行“节点、Pod、工作负载和 HPA 的状态变化，保留 N 天”。

2026-11-26（第二十次）：百分位查询的点数改成系统参数

- **做了什么**：资源大盘算 P50/P90/P95/P99/Max 时，子查询的步长由“窗口 ÷ 点数”取整得到，点数原来是代码里的常量 1500。现在是系统参数 `forecast.prometheus_subquery_points`（默认 1500，范围 100–11000），系统参数页可改，修改后下一次分析就生效。步长仍取指标映射步长的整数倍，且不会比映射步长更细：7 天 ÷ 1500 = 403 秒，取整为 420 秒；1 小时只需要 2.4 秒，所以仍是映射步长 60 秒（60 个点）。
- **验证**：`subqueryStep` 的单测覆盖 7 天、1 小时、30 天、点数调大调小、不低于映射步长、未设点数取默认；参数清单测试（总数 66）和迁移测试通过。没有在页面上改参数后重新分析。

2026-11-26（第二十一次）：模块管理的参数说明、固定副本数开关、降级与恢复流程、集群大盘

- **核对的结果**：这份需求里有一部分在代码里本来就是对的，只是页面没说清，另一部分确实缺。
  - **降级不会把副本缩下去**（本来就有，补了测试和说明）：Operator 在平台失联、决策过期、没有决策时一律不缩容；降级默认副本数比当前小就保持当前（`MakePlan`）。失联先沿用记住的决策（只增不减），记忆过期后冻结当前副本一段时间，仍然失联才按降级默认值只增不减、按步、隔一段时间；平台恢复后扩容立刻跟，缩容要等平台连续回答几次并稳定一段时间。时间取自系统参数 `operator.*`。新增 `TestAFallbackOf4NeverTakesARunningWorkloadOf20Down` 把“降级默认 4、现在 20”在各状态下的结果固定下来。
  - **固定副本数没有开关**（缺，已做）：新增 `fixed_replicas_enabled`。开关开启且数大于 0 才保持副本，关闭时数只保存、不参与计算（`ActiveFixedReplicas`）。升级时原来填了固定副本数的模块自动开启一次（`migration.fixed_replicas_switch` 标记，之后手动关掉的不会被再打开）；复制模块、创建、更新都带这个字段；开启而没有填数，保存被拒绝。
  - **保底系数**（说不清，已改）：它一直是比例（0 到 1，0 关闭），推荐值 = max(计算结果, 声明的 Pod 请求量 × 保底系数)，不是乘在推荐值上，原来“?”里的例子在系数为 0 时写成“× 0 = 0 m”，容易读成推荐值归零。现在是“按声明请求量保底”开关加一个系数（开启才出现，默认 0.5，关掉再开恢复上次的值），并从“计算系数”搬到和保底值、封顶值放在一起的“推荐值的保底与封顶”；没填声明的 Pod 请求量时页面说这条保底不起作用。
  - **预测偏差上限**（说不清，已改）：它限制的是对预测的修正，不是最终推荐值：偏低比例取最近评估的 P90（不足 5 次用最近一次回测，都没有就用推荐值系数），预测按 1 ÷ (1 − 偏低比例) 放大，偏低比例超过上限就按上限，所以最多放大 1 ÷ (1 − 上限) 倍。文字里写了触发条件、公式和例子（偏低 70%、上限 0.5 只放大 2 倍，不是 3.33 倍），并写明只用于动态副本的副本数。
  - **余量保留系数（容量保留系数）与推荐值系数**：两者只属于“预测推荐”（输入是预测峰值），不对应资源大盘的任何推荐。计算系数里的四组各写了输入和结果，另有一张表把 CPU Requests、内存 Requests、CPU Limits、内存 Limits、副本数在预测推荐和资源大盘里用哪些系数写在一起。资源大盘的 CPU 与内存 Requests 余量、Limits 系数本来就是分开的。
  - **名称统一**：参数表里“容量预留系数”“最大低估修正”“推荐下限”与表单里的叫法不一致，统一为容量保留系数、预测偏差上限、保底系数。
  - **硬上限与最大副本数没有合并**：两者不是同一个量。最大副本数是日常上限；硬上限只在“动态扩展”下存在，是上限抬高后绝对不能越过的数，上限每个周期最多抬到 ⌈当前上限 × (1 + 上限扩展速度)⌉。上限扩展速度管“最多能到多高”，单次最大步长管“一次动作实际增减几个”，也不重复。页面加了“副本数的生效顺序”六步（目标 → 最小/最大 → 动态扩展 → 平台硬下限/硬上限 → Ready 与冷却 → 步长，紧急扩容不受冷却和步长限制），以及随填写值变化的“每次最多几个、两次至少隔几秒、最快每小时几个”。
  - **推荐有效期与最低评分**：写明过期后准入不再改写 Pod 的资源、Operator 当作没有新决策（不缩容、只按降级默认值增加）；评分低于最低评分的算法不被采用，也不能抬高副本上限。
- **集群大盘**：“数据从哪来”移到页面最下面；顶部的大数字卡片换成和其他列表页一样的列表面板（工具栏里有数量和 Grafana 链接）。
- **验证**：Go 全部测试通过；前端类型检查和单元测试通过；在浏览器里用演示库走了一遍表单（开关、保存、重开、关闭后数保留、开启不填数被拒绝、保底系数开关）和集群大盘无集群时的页面，无控制台错误。
- **没验证／没做**：
  - 集群大盘里有集群时的页面没有在浏览器里重看（演示库没有集群），只改了顶部和说明的位置。
  - 预测推荐里 CPU 与内存共用一个推荐值系数（副本数也用它），没有拆成 CPU、内存各一个；拆开要改模型、决策和迁移，这次没做。资源大盘里 CPU、内存本来就各有自己的余量和 Limits 系数。
  - 降级与恢复的整个过程在 fake client 和假平台上测过，没有在真实集群里验证。

2026-11-26（第二十二次）：预测表（forecast_prediction）的体量

- **问题**：一个模块不到一个月，预测表估计 1190 万行、表 17.5 GiB、索引 31.1 GiB。每个算法对每个指标的每一步都存一行，保留 30 天；留下的行数约等于 每天的步数 × 算法数 × 指标数 × 保留天数，每个模块一个月就是千万行，100 个模块就是十亿行。表和索引的体积比行数该有的大得多（约 1.5 KB 一行，索引 2.7 KB 一行），是以前行数更多时删除留下的空间：删除只把空间留给新行，不还给磁盘，索引更不会缩。
- **改了什么**：
  - 预测保留 7 天（原来 30 天），系统参数 `forecast.prediction_retention_days`（1-365）；`forecast.history_retention_days` 设了而且更短时，预测也按它。
  - 超过一天（`forecast.prediction_coarsen_after_hours`，默认 24）的预测，每个模块的每个算法、每个指标只留每 15 分钟目标时间里的一行（`forecast.prediction_coarsen_minutes`，默认 15，0 关闭）。按创建时间一小时一片，用水位（`forecast.prediction_coarsened_until`）记着做到哪，每次清理限时 `forecast.prune_budget_seconds`，重启不从头开始，和原来的“被新一轮取代的预测”清理（`forecast.prediction_thin_after_hours`）接在一起。评估在一小时内就给整轮打分，图表看一天以前的预测用不到每一步。
  - 估计：一个模块从 30 天每步一行，变成 1 天每步加 6 天每 15 分钟一行，行数约为原来的二十分之一到十分之一（步长 1 分钟时）。
- **没有做、需要你在库上做**：已经占着的磁盘不会自己缩。PostgreSQL 里要用 `VACUUM FULL forecast_prediction`（会锁表）或 pg_repack 缩表，用 `REINDEX TABLE CONCURRENTLY forecast_prediction` 重建索引，要在清理跑过几轮、行数降下来以后做。预测是可以重算的派生数据，但评估和图表依赖它，所以没有自动清空。
- **没有做**：按时间分区（删分区代替删行，没有膨胀）改动大，没有做；每个模块仍然是全部算法 × 全部指标都预测并存储，行数随模块数线性增长，100 个模块在新默认下约为千万到亿的量级。
- **验证**：新增的单测覆盖按 15 分钟目标时间只留一行、不动一天内的行、算法之间不互相吃掉、水位让第二次不再删、关闭和空表不做事、整个清理一起走；Go 全部测试通过。没有在 PostgreSQL 上跑真实大表（只有 SQLite 单测），清理一次要多久要看你的库。

2026-11-26（第二十三次）：模块列表的副本数为什么是空的

- **原因**：列表的“副本数”只读 operator 的“扩缩容上报”（`scaling_execution`）。“仅推荐”的模块从不被扩缩，所以永远没有这条上报，副本数就是空的；只有动过的模块（图里 12 的那个）才有。operator 其实一直在上报它读到的工作负载状态（期望、就绪副本数，`workload_config`），列表没用它。
- **改法**：模块摘要取两者里较新的一个，并带上来源（`actual_from`：`execution` 或 `inventory`）和时间；operator 没找到工作负载、读不了，或还没读到时仍然是空。表头的说明改成了这个意思。
- **仍然会空的情况**：没有部署 operator、模块的集群和 operator 对不上、工作负载不存在或读不了、operator 还没来得及读（刚添加的模块要等 operator 的下一轮，默认几十秒）。
- **验证**：单测覆盖工作负载报告较新、只有工作负载报告、工作负载不存在、读取出错、扩缩容上报较新、两者都没有六种情况；Go 全部测试通过。没有在浏览器里看。

2026-11-26（第二十四次）：预测保留回到 30 天

- 需求是预测要保留 30 天，所以 `forecast.prediction_retention_days` 的默认值回到 30（上一次改成了 7）。体量靠“超过一天只留每 15 分钟一行”降下来：30 天约等于每步都留的 3.6 天，不是原来的 30 天。
- 不想改默认值的库不用动：系统参数里 `forecast.prediction_retention_days` 随时可以改，`forecast.prediction_coarsen_after_hours`（默认 24）和 `forecast.prediction_coarsen_minutes`（默认 15）决定细到什么程度。

2026-11-27（第二十五次）：预测表在 PostgreSQL 上按天分区

- **分区是谁做的**：分区由 PostgreSQL 自己路由和裁剪（插入落到当天的分区，按时间读只读到涉及的天）；代码做的只有三件事：建好今天和之后 3 天的分区（每次写入前确认当天分区在，清理任务里也会补），到期整天 `DROP TABLE`（先等锁 10 秒，拿不到下一轮再来，不阻塞写入），以及升级时把旧表转成分区表。只有 PostgreSQL 分区；MySQL、SQLite 仍然是普通表，行为和以前一样。
- **分区方式**：按 `prediction_time` 的 UTC 日期，表名 `forecast_prediction_pYYYYMMDD`。分区键必须在主键和唯一索引里：主键改为 `(id, prediction_time)`，唯一索引 `idx_prediction` 本来就含 `prediction_time`。
- **升级怎么转**（`server --migration` 的最后一步，一个事务，失败就整体回滚、保持原表继续用）：
  1. 锁住旧表，改名 `forecast_prediction_legacy`（索引一起改名）。
  2. 建同样列的分区表，id 仍用同一个序列；建主键和三个索引。
  3. 建从最早一天到之后 3 天的分区。
  4. 逐天把保留期内的行复制进来；超过一天的只复制每 15 分钟目标时间的那一行（同上一次的粗化）；超过保留期的不复制。
  5. 旧表不删，留着让你确认；新装的库里它是空的，会直接删掉。
- **保留**：到期按整天丢分区，比原来按行删除精确到天（保留 30 天时，最多多留不到 1 天）；每小时的清理里粗化和被新一轮取代的清理仍然在做，只是读写都限制在相关几天的分区里。
- **诊断页**：“会增长的表”把分区加起来显示成 forecast_prediction，旧表另列为 forecast_prediction_legacy，能看到还没释放的空间。
- **验证**：命名、分区语句、SQLite 路径的单测通过，Go 全部测试通过。**没有在真实的 PostgreSQL 上跑过。**本机没有 PostgreSQL，Docker 没有启动，下载的便携版 PostgreSQL 被安全策略拦下没有运行。写了一个需要 `TEST_POSTGRES_DSN` 才运行的集成测试（`pkg/migration/prediction_partition_test.go`，在一个临时 schema 里转换、插入、重复插入、按需建分区、清理、丢分区、再次迁移），在一个临时库里跑过它再升级生产库。

2026-11-27（第二十六次）：Prometheus 读得久时的 504

- **原因**：资源分析、资源大盘的表、集群数字这几个读都是“一个请求里一直等 Prometheus”，请求的时限是读请求时限（默认 30 秒，在网关 60 秒之内）。Prometheus 查长窗口（7 天、30 天）慢的时候，到时限就停下，给出一部分结果（或 504），而且部分结果不留；页面或网关断开时，已经查了一半的活被取消，下一次再从头查。所以越慢越频繁地 504，同样的慢活一遍遍重做。
- **改法**：这几个读改成“活自己做，请求只等一会儿”（`resultcache.Within`）：
  - 活在自己的上下文里做，带请求里的值但不带请求的结束，预算是系统参数 `http.background_read_seconds`（默认 300 秒），请求断开、网关切断都不会取消它。
  - 请求最多等到读请求时限前 2 秒；等不到就回 202 加 `{pending: true, retry_after_seconds: 3}`，活继续做，做完留在缓存里；这期间别的请求来问，加入同一件活，不重做；做出来的失败原因也留 5 秒，不会一个接一个地重做。
  - 到预算还没读完的部分结果只留 1 分钟（原来不留），之后再读没读到的。
  - 页面收到 202 就每 3 秒再问一次，直到有答案（最多等 5 分半）；资源分析页在工具栏写“Prometheus 读取较慢，平台在后台继续读，已等待 N 秒”；换页或换模块时不再问。
  - 用到的接口：模块资源分析（`/modules/:id/overprovision`）、资源大盘的表（`/overprovision/resources`）、集群数字（`/overprovision/cluster`，新增缓存，5 分钟）、模块分位数（`/modules/:id/overprovision/prometheus`，页面目前没有调用）。
- **验证**：缓存层的单测（准时的活、请求走了活继续、同时来的请求只做一件活、预算到了停下、版本变了重做、部分结果的保留时间、缓存关闭）、202 的接口单测、前端轮询的单测通过，Go 全部相关测试和前端类型检查通过。
- **没做**：AI 诊断以外的写操作和手动步骤（手动运行流水线、变更预览）仍然是原来的同步加提示；Prometheus 本身慢到 5 分钟也读不完的话，页面最后会说“仍在读，稍后再试”，要靠缩小窗口、减少指标或调大 `http.background_read_seconds`。

2026-11-27（第二十七次）：分区转换不再长时间锁表

- **事故**：升级的迁移 Job 在 PostgreSQL 上转换预测表时，一开始就对表加了独占锁，然后在同一个事务里逐天复制。旧表按 `module_id` 开头的索引没法按时间一天一天地找，每一天都是一次整表扫描（17 GiB），一个月份就是几十次整表扫描，磁盘 I/O 等待高，复制一直做不完；Job 到了 900 秒的时限被杀，数据库里那条语句还在跑，独占锁一直持着，平台对这张表的读写（包括 `\d`）全被堵住。
- **改法**：
  - 复制改成一条语句，只读一遍旧表，由 PostgreSQL 把行分到各天的分区里。
  - 新的分区表先用另一个名字建好、填好，旧表在这期间照常读写，不加锁；最后一步才在一个很短的事务里（锁等待最多 30 秒，等不到就失败、什么都不改）锁表、补上复制期间新写的行、改名换位。
  - 迁移 Job 不再转换大表：表超过 512 MiB 时只打印提示，转换由命令 `kube-res-foresight server --partition-predictions` 做，在合适的时候单独运行；小表和新装的库仍然在迁移里自动转换。
- **验证**：Go 测试通过，集成测试（需要 `TEST_POSTGRES_DSN`）不变；**仍然没有在真实的 PostgreSQL 上跑过**。

2026-11-27（第二十八次）：自动注册的墓碑、批量复制配置、AI 诊断的请求立刻返回

- **墓碑**：自动注册的模块被人删除后，工作负载上的注册标签还在，operator 在内容变化或重启时会再报一次，模块就又被注册回来。现在删除一个自动注册的模块时，同一个事务里记下它的集群、命名空间、类型、名称（`registration_tombstone`，同一工作负载唯一），之后的注册看到墓碑就不再生成，计入注册结果的 `declined`。手工建的模块不留墓碑。模块列表的“已删除的自动注册”里列出这些，点“允许再次注册”删掉墓碑，下一次 operator 上报它时才重新生成。接口：`GET /modules/tombstones`、`DELETE /modules/tombstones/:id`。没有这张表的库（没迁移）删除和注册照旧。
- **批量复制配置**：`POST /modules/batch-copy-config`（来源模块、目标模块最多 200 个、参数组），每个目标单独处理：已启用的模块、来源自己、不存在的模块各自返回原因，其余照常复制；同一个模块写两次只做一次；请求先校验（目标为空、组名不对、来源不存在）。模块列表勾选后在“批量操作”里选“复制配置到所选模块”，窗口显示每个模块复制了哪些组、有哪些没复制（原因在悬停里）。窗口打开后固定目标列表，复制完刷新列表时不会变成 0 个。
- **AI 诊断**：原来请求里先做 `Explain`（要查事件和相关变化），才排任务；库慢或事件表大时这一步本身会超时。现在请求只确认这条变化存在，然后立刻排任务；事实（事件、前后相关的变化）由任务自己做，任务里读不到变化会写清原因（“read the change: …”）。旧版本排的任务（带着事实文本）仍然能跑。
- **验证**：Go 相关测试通过（墓碑的删除、注册、允许、没有表的库；批量复制的各种目标；诊断任务做事实和说原因）；浏览器里用演示库走了：勾选两个自动注册的模块批量复制，删除一个后 operator 再报也不再生成（`declined` 为 1），在“已删除的自动注册”里允许后再报就重新生成。AI 诊断没有用真实模型验证，只有任务里的逻辑和之前的假模型验证。

2026-11-27（第二十九次）：集群能删、资源大盘的推荐能直接用到模块

- **集群删除**：集群下有模块时，页面仍弹出普通的确认框，点了只收到“先移走或删除它们”的报错，所以删不掉。现在有模块的集群点“删除”会弹出说明（几个模块、已启用的会先停用、集群的事件、变化和 Operator 上报的节点、工作负载数据一起删、不能恢复），确认“连同模块一起删除”后调用 `DELETE /clusters/:id?modules=delete`：已启用的模块先停用再删，模块的墓碑、节点快照、工作负载配置和它的改动历史按集群名一起清掉；默认集群仍然不能删。顺带修了 `ModuleCount` 里 `return n, q.Count(&n).Error` 取到计数前的值的写法。没有模块的集群仍然是原来的确认框。
- **资源大盘的推荐应用到模块**：模块资源分析页工具栏新增“应用到模块”，列出大盘当前推荐周期的推荐：CPU / 内存 Requests、两者 Limits 与 Requests 的比值（写成 limit 系数）、推荐副本数、常态时段和高负载时段的副本数。每一项可以选放进模块的哪个参数（声明的 Pod 请求量、保底值、封顶值、降级默认值；副本数可放进降级默认、最小、最大或固定副本数，固定副本数同时开启），勾选后只改选中的字段；单位在这里换算（核 → 毫核，字节取整到 MiB，比值保留两位）。
- **模块表单按资源大盘推荐填写**：编辑已有模块时，表单顶部新增“按资源大盘的推荐填写”：读取该模块在大盘上的推荐（慢的 Prometheus 同样等后台读完），勾选后“填入表单”，值落在表单里你正在编辑的字段上，保存后才生效，可以再改。
- **验证**：映射的单测（单位、比值、没有推荐时不给、固定副本数同时开启）、集群连同模块删除的单测通过；浏览器里在演示库验证：大盘页应用 7 项后模块里的值变了；表单读取、填入（没保存时库里不变）、保存后落库；有模块的集群点删除，说明里写了数量，确认后集群和它的模块都没了。
- **没做**：推荐里“时间周期”（某些时段固定的副本数）没有生成成模块的时间周期；资源大盘表格每一行旁边没有单独的“应用”按钮，只有工具栏这一处；对已启用的模块，应用后立即参与计算，页面上只写了提示，没有再做二次确认。

## 第三十次：B2 补上后台读取的进度、C6 补上“数字必须来自工具”的检查

- **B2：后台读取有了阶段和已完成数**：Prometheus 读得慢时平台在后台继续读、页面轮询（202）；以前页面只能写“已等待 N 秒”。现在后台读取按“指标查询（模块分析、模块指标）”或“模块（资源大盘表格）”计数，`resultcache.Expect/Finished` 把已完成数记在这次读取上，202 的 `data.progress` 带 `stage / done / total`（还没数过就不带）。页面（模块资源分析、模块表单里的大盘推荐）显示“指标查询 已完成 3/7，已等待 12 秒”。进度更新间隔、断开重连后接着看、`async` WebSocket 主题、步骤进度本来就有（第十一部分），这次没有改。
- **C6：回答里的数字要来自工具**：以前只靠提示词。现在每个问题里工具返回的内容都记作证据，回答出来后，把回答里带单位或小数点的数字（GiB/MiB、核/millicores、%、倍数、小数）逐个在证据里找，按单位换算后取到回答里写的位数相同；找不到的数字列在回答下面（“未经测量：数字 … 不在工具返回的结果里……”），并放进回复的 `unverified`。纯整数（个数、年份、日期、P95 这种名字、版本号、代码和链接里的）不查。没调用过工具的回答不查。
- **C6：低可信度不被说成确定的**：`analyze_resources` 的每个资源多了 `certain`（可信度不低、判定不是 unknown、模块的数据读全了）、`can_lower`（判定为 over、确定、推荐值低于现在的 Requests 才为真）和 `caution`（原因）；每日建议的提示词改成：只有 `can_lower` 为真才能说可以调低，各类判定的个数直接引用工具给的 `counts`，不让模型自己数。
- **验证**：缓存的进度（累计、不超总数、没有进度时无动作）、202 带进度、服务层慢读取时进度的单测；数字核对的单测（单位换算、取整、编造的数字、不该查的内容）、通过 `runTool` 记证据的端到端单测、`certain/can_lower` 的单测；前端进度字段与文字的单测、类型检查通过。
- **没验证 / 没做**：没有接真实语言模型，数字核对在真实模型的回答上会不会误报（模型换了写法）没有数据；个位数的小数（如 2.0）容易碰巧和证据里的某个数相同，查不出来；没有在浏览器里用慢的 Prometheus 看进度文字；节点和集群层面的建议（C10）、洞察类的专门工具还是没有。

## 第三十一次：资源分析菜单、固定公式作为第二个决策来源、调度详情

- **菜单**：新增一级菜单“资源分析”（`resource-analysis`），资源大盘、模块资源分析（二级页）、集群大盘移进去，新增“固定公式结果”；原“预测结果”目录改名“算法预测”。旧菜单编码（`forecast-results_overprovision`、`…_overprovision-detail`、`…_cluster-dashboard`）退役，升级时把它们的授权带到新编码和新目录，业务角色也拿到新目录；页面文件夹和路由随之搬到 `views/resource-analysis/`。
- **两个互相独立的决策来源**：模块新增 `decision_source`（`algorithm` 默认 / `rule`），在模块表单“基本”里选；只跟随一个，另一个照常算、照常显示，但不参与决策。算法预测的结果仍在“算法预测”目录，固定公式的结果在“资源分析 → 固定公式结果”，不混在一起。
- **固定公式（规则计算）**：用资源大盘同一套分析（P90、P95、P99 的实际使用量，Kubernetes 的 Pod 配置，不含预测）算出副本数（现在、需要、差额、由 CPU 还是内存决定、公式写全）和单个 Pod 的 CPU、内存 Requests（现在、推荐、Limits），存成 `rule_decision`（一次计算一行；结果没变就只刷新 `checked_at`，不重复写）。定时任务 `forecast.rule` 每 10 分钟给“跟随公式”的模块算一次，其他模块 6 小时算一次作对照；也可以在页面“立即计算”。保留 14 天，每个模块至少留最新一条。
- **怎么参与扩缩容决策**：跟随公式的模块，推荐在同样的位置取代算法给的副本数和 Pod 的 CPU、内存，来源记为 `rule`；之后的限制照常生效：旁路、时间周期里的“固定”、固定副本数优先于公式；最小 / 最大副本数、时间周期的“至少 / 至多”、指标触发、副本调整节奏和 Pod 配置的取整与小幅保持（20%）和对算法的结果一样。计算不确定（可信度低、判定未知、数据没读全）、已经超过 30 分钟没有刷新或根本没有，就不跟随，由算法预测决定，推荐的详情里写明原因。
- **运行模式与调度执行**：推荐里记下它考虑的是哪一次计算（`rule_decision_id`），Operator 的执行记录本来就带它执行的推荐版本，所以“计算 → 推荐 → Operator 的动作”是连起来的。仅观察：只算只显示，不产生推荐；仅推荐：只显示，不写集群；准入：Pod 的 CPU、内存在准入时写入，副本数不由平台扩缩；自动：Operator 按推荐调副本数。
- **调度详情**：“固定公式结果”页每个模块一行（来源、模式、决策进度、副本数现在 → 需要、CPU 和内存现在 → 需要、可信度、最近计算时间），“调度详情”里分三块：来源与模式（含这个模式能做到什么）、两个来源各自的结果对照（现在 / 算法预测 / 固定公式 / 差额）和依据的 P90、P95、P99 与公式、从计算到执行的四步（公式算出、推荐采用、模式写入集群、Operator 执行）加最新推荐和 Operator 的执行记录；可以在里面“立即计算”，也可以一键改为跟随另一个来源（有确认）。副本数被更高优先级的来源（固定副本数等）决定时会写明。接口：`GET /rule-decisions`、`GET /modules/:id/dispatch`、`GET /modules/:id/rule-decisions`、`POST /modules/:id/rule-decisions/run`。
- **验证**：后端单测——计算的存储与复查、跟随公式时取代算法的副本数和 Pod 配置、过期或不确定时不跟随、固定副本数等更高优先级的不被覆盖、调度进度的各个状态、调度详情把计算和 Operator 的执行记录连起来、接口的来源校验、菜单升级（授权带到新编码、旧编码删除）；前端单测和类型检查通过。浏览器里（演示库、模拟的 Prometheus）：菜单、列表、立即计算、详情、模块表单里选来源并保存、推荐采用后“已推荐”和“等待 Operator”两个状态都看过。
- **没验证 / 没做**：没有在真实集群上看 Operator 按公式的副本数执行（只用执行记录的表模拟，Operator 本来就只读推荐的副本数和来源字符串）；公式本身的参数（P90、P95、P99 的目标利用率等）沿用资源大盘的系统参数，这次没有改；固定公式没有单独的时间周期和“只在某些时段生效”；“立即计算”是在一次请求的时间内同步算完，Prometheus 很慢时会算不完，等定时任务；没有给每个模块单独选 P90 / P95 / P99 中的某一个口径（计算里有这三个口径各自的结果，决策用三者合起来的）。

## 第三十二次：账号与 LDAP、资源大盘（504、MAX、应用拆分）、模块策略（一个最大副本数、固定副本数、指标权重、容量与 JVM 说明）、资源评估

只在 SQLite、合成数据、模拟的 Prometheus 和浏览器里验证；真实 Operator、真实集群和真实 LDAP 没有验证。

- **账号**：LDAP 的“组 → 角色”映射只在账号还没有任何角色时（首次登录）授权，之后的角色由管理员在用户管理里改，登录和目录同步都不再覆盖；账号有角色就不会因为映射为空被目录同步停用，没有任何角色的账号仍然被拒绝。删除用户从数据库里真正删掉（角色关联、联系方式、会话、列设置一起），用户名可以马上再用；升级时 `--migration` 会清掉旧版本只做了“已删除”标记的用户。BIZ 角色本来就带“资源分析”目录和三个页面，这次补上“立即计算”（`POST /modules/:id/rule-decisions/run`）。
- **资源大盘**：①504：重读 Prometheus 的接口（模块分析、大盘表、集群）每次请求最多等系统参数 `http.heavy_read_wait_seconds`（默认 15 秒，3～120），读不完就答“正在算”和进度，平台在后台继续，页面每隔几秒再问；页面把网关自己切断的 502/503/504（没有平台的说明）也当作“还在算”重问，而不是报错；平台自己的超时说明仍是错误。②“综合”改叫 MAX，写明是 P90、P95、P99 各自算出的需求里取最大的（副本数取最大的副本数，CPU、内存取最大的 Requests）。③“应用到模块”从页面顶部移到两个方案各自的“计算依据”旁边：调整副本数、调整单 Pod 配置分别应用，数字取页面上选的口径（MAX 或某个百分位）。④模块分析页顶部多一行“后台资源评估”：库里最近一次后台计算（副本、CPU、内存的现在 → 需要、时间），后台计算和页面里现读的分析互相独立。
- **资源评估（固定公式）页**：副本数两列（当前副本、需要副本，差额在需要副本旁），CPU、内存和依据都在“调度详情”里；菜单名改为“资源评估（固定公式）”（英文 Resource Assessment），定时任务 `forecast.rule` 的说明同名。每次计算只在结果变化时存一行，没变化只刷新检查时间（“保存每次计算的时间”是这个检查时间，不是每次一行）。
- **模块：最大副本数只有一个**：删除“硬上限”“最大副本数方式”“上限扩展速度”和会自己抬高上限的动态扩展；最大副本数是允许扩容的唯一上限，Operator 和平台两边的边界、指标、模块复制、接口、表单和参数目录同步改。旧库升级：动态扩展的模块其最大副本数提高到原来的硬上限，一次（标记行 `migration.hard_maximum_folded`），其余保持；旧列留在表里不再读。旧推荐快照里的“扩展”字样仍能显示。
- **模块：策略与模式**：编辑页“模块策略”一组顶部是“当前生效的副本策略”：旁路、固定副本数、预测（或固定公式、降级默认值）、指标触发、时间周期各是生效 / 未启用 / 被覆盖，再写运行模式能让决策做到哪一步，随表单随时更新。固定副本数是精确的：预测、指标触发、时间周期的“至少 / 至多”都不改变它（只有旁路和“固定”方式的时间周期比它优先，最小、最大副本数照样限制），开启时指标触发不再被计算，对应的两节在页面里变淡并说明。预测没有开启时，预测数据（历史范围、预测周期、步长……）、容量与副本计算、最低评分这些只给预测用的设置不显示，也不参与计算：不预测的模块只保留 24 小时历史（给指标触发的窗口用）。新建模块没有“按资源大盘推荐填写”，改成顶部“先填这几项”（命名空间和工作负载、单 Pod 的 CPU 和内存 Requests、最小和最大副本数）。“决策来源”旁的说明移出了下拉框所在的行（它挤在选择框旁边，遮住和挤乱了布局）。
- **指标触发的权重**：每条触发有权重（默认 1，0.1～100）。扩容和缩容的触发同时命中时，每条按“权重 × 超过阈值的程度（1～2 倍）”计分，合计大的一方决定方向，相同按扩容；OOM、JVM 堆压力保护期间、有设定副本数的触发或预测要求更多副本时，缩容退出比较，不会让扩容丢票。推荐详情里写出两边的分数和每条触发的得分。容器内存满（权重大、扩容）和 JVM 已用堆很低（缩容）同时命中时，信哪个就给哪个大权重；JVM Committed 高但 Used 低只是 JVM 预留，不要拿它单独触发扩容。多了一个触发指标“资源评估的副本数差”（需要的副本数 − 现在运行的），读库里最近一次有效的评估，让触发条件和固定公式结合。
- **容量、RPS、JVM**：单 Pod 容量只用填写并验证过的数字（`capacity_mode=estimate` 取消，旧值存成手填）；从历史推断的数字只在卡片里作参考，不再参与副本数计算（它不是 Pod 真正能承载的上限）。表单里新增“副本数怎么算”：按填的值列出固定容量公式或吞吐、CPU、内存、JVM 堆哪几项参与、哪几项缺什么，取最大再放进最小、最大之内；RPS 来自类型为 RPS 的指标来源（Prometheus 的预测峰值），没有或没填容量就不参与。JVM 一节写明配置和不配置的区别：看堆已用 ÷ 堆上限（不看 Committed），超过阈值时动态约束多一项、触发的缩容退出比较、也可以直接作触发指标；没有 jvm_heap_used 和 jvm_heap_max 两个指标或阈值是 0 时不起作用。
- **按钮**：新增 `web/src/utils/operate-button.ts`，行内按钮的颜色只由动作类型给（编辑 primary 实心、详情 primary 浅底、查看关联记录 info 浅底、克隆 info、立即执行 success 浅底、启用 success、停用 / 旁路 / 重置 warning、删除 error 实心），约定写进前端约束；本次把原来不一致的（详情有的实心有的浅底、查看类按钮没有颜色或用警告色、立即执行用信息色）改成统一，其余本来就符合的没有改。
- **文档**：官网的模块参数、策略与合并顺序（固定副本数、权重、最大副本数、容量、JVM）和推荐页同步，技能的旧规格加了“已取消”标注。
- **验证**：后端单测——一个最大副本数（Operator 的决策、边界、旧字段）、固定副本数不被任何策略改变、权重投票（容器与 JVM 的例子、深度、平局、保护让缩容退出）、触发读资源评估的副本数差、容量只认填写的数字、用户硬删除及清理、LDAP 角色只在无角色时授予；前端单测和类型检查；浏览器里（演示库）：模块表单（策略框、JVM 说明、没有硬上限和容量来源）、大盘的两个“应用到模块”、MAX、列表、用户创建后删除、决策来源下拉框。
- **没验证 / 没做**：504 只改了等待方式并用模拟网关切断的单测覆盖，没有在用户的网关后面复现；没有在真实 Operator 上验证最大副本数的新语义和固定副本数的精确保持；权重的数值（深度的 1～2 倍）是一个选择，没有用真实负载校准；“资源评估”没有保存每一次计算（只在结果变化时存一行并更新检查时间）；按钮颜色只统一了行内操作按钮，页内的其他按钮没有全部清点；官网只更新了中文文档的相关行，英文页没有这几项的对应说明；“角色来源”这个说法在代码里找不到对应界面，按它最像“决策来源”的下拉框处理，如果指的是别处请告诉我。

## 第三十三次：决策方式互斥、节点池、指标触发的统计与按比例、运行模式说明、取消旁路与资源评估页

只在 SQLite、合成数据、fake client 和浏览器里验证；真实 Operator、真实集群、Kyverno 策略和真实网关没有验证。

- **决策方式**：模块的副本数和资源由一种方式决定：算法预测、推荐模式（固定公式，`decision_source=rule`）、时间周期策略（`periods_enabled`）、指标触发策略（`triggers_enabled`）、固定副本数策略（`fixed_replicas_enabled`）。三种策略最多启用一种；算法预测和推荐模式只能在三种策略全部停用时启用，两者也不同时启用；策略的优先级高于预测和推荐（存储里有冲突时先执行策略，`ForecastModule.Predicts()` / `FollowsRule()` 在有策略时为否）。`ValidateDecisionMode` 在保存模块和复制参数时检查，表单里冲突的方式的“启用”按钮变灰并写出要先停用哪一种，每种方式只显示自己的参数（预测的数据与容量、推荐的系数、策略各自的编辑器；固定副本数和都不启用时没有调整节奏）。推荐详情有 `decision_mode`。
- **升级整理（一次，标记行 `migration.decision_modes_exclusive`）**：有启用的时间周期或指标触发的模块打开对应策略的开关；同时有几种时固定副本数优先，再是时间周期，再是指标触发；有策略启用的模块，算法预测和推荐模式关闭（**升级后原来同时配了触发或周期和预测的模块不再预测**）；旁路的模块停用。旁路取消：接口、表单、列表按钮和官网说明都删了，引擎里的字段不再有人设置。
- **策略下没有预测**：时间周期和指标触发策略下，副本数的基数是现在运行的副本数（不再是降级默认值），没有周期生效、没有触发时副本数不变；周期的“至少 / 至多”和触发都作用在它上面；没有预测算法的模块也能读自己的 JVM、OOM 和副本指标（`dataSet`：原来只有预测的模块读得到，策略下的触发读 JVM 堆会失败）。
- **指标触发**：统计方式加 P90、P95、P99；数量加“按指标比例”（当前副本数 × 指标值 ÷ 阈值，一次最多变动设定的个数，阈值必须大于 0）；连续触发的规则写在触发策略一节里：每个周期按当时运行的副本数重算，边界是最大副本数、单次最大步长和冷却时间。
- **节点池**：新模型 `node_pool`（名称、集群、类型 cpu / memory / gpu / general、Node Selector 标签、单个节点的 CPU、内存和 GPU、优先级、启用）和一级菜单“节点池管理”（页面、接口 `/api/v1/node-pools`、菜单权限，不在 BIZ 角色里）。模块的“推荐节点池”打开后，每次推荐按这次的单个 Pod 的 CPU、内存算每个启用的池子的利用率（一个节点放几个 Pod，CPU 和内存各用多少，取平均），选最高的，平局看优先级再看小节点；GPU 的 Pod 只进 GPU 池。结果在推荐里（`node_pool_id`、`node_pool` 和详情里的 `node_pool`：原因与其他池子）和推荐列表、推荐详情里展示。准入的回答带 `node_pool` 和 `node_selector`（池子的标签每次现读）。
- **Operator 调 Pod 规格（可选，默认关）**：auto 模块的决策里带 `pod_spec`（Requests、模块管理的 Limits、节点池的 Node Selector 和要去掉的别的池子的标签，都经过模块的边界）；Operator 以 `--adjust-pod-spec` 启动才写，写在 Pod 模板上（会滚动更新），只从平台当次的新鲜回答写，不用缓存的或刚恢复的回答；Request 超过容器现有 Limit 时跳过并写明。默认的 Operator 角色仍然没有改工作负载的权限（标记、`role.yaml` 不变，测试守着）；Helm 的 `adjustPodSpec.enabled` 和 `deploy/operator/rbac/role-pod-spec.yaml` 额外给 `patch`。**这和“自动扩缩容只调副本、Requests 只在准入时设”的旧规则不一样，是按新需求做的，默认关。**
- **运行模式说明**：模块表单里每种运行模式旁有问号，写明对推荐、Requests / Limits 和节点池、副本数各做什么。
- **资源评估页取消**：菜单 `resource-analysis_rules` 和页面删除（升级时权限搬到资源推荐），固定公式是推荐模式，结果在资源推荐和大盘顶部那一行里；官网的“模块策略与合并顺序”改成“决策方式与策略”（中英文），新增“节点池管理”两页，图是用演示环境（made-up 名称）新拍的。
- **验证**：后端单测——决策方式互斥（模型、升级、复制）、策略下的基数和触发、按比例与百分位、节点池挑选与校验、推荐带池子、准入和 Operator 决策带池子、Operator 的 Pod 规格（默认不写、写、缓存回答不写、Node Selector 迁移、Request 高于 Limit 跳过）、默认角色没有写工作负载；前端类型检查、单测；浏览器里（演示库）：五种方式的互斥和动态参数、运行模式的问号、节点池页的新增、列表的决策方式一列、资源推荐的节点池、大盘顶部的一行。
- **没验证 / 没做**：真实 Operator 写 Pod 模板（滚动更新的影响、与 GitOps 工具打架）没有在集群里试；Kyverno 策略要自己把回答里的 `node_selector` 加到 Pod 上，平台没有提供现成的策略；节点池的“GPU 卡数”只用在 GPU 池和要 GPU 的 Pod 上；推荐模式的后台计算周期仍是任务中心的 `forecast.rule`（10 分钟），没有按模块单独设；表单里“能不能启用”的检查只在前端写了互斥，必填项的检查沿用原来的；“上限扩展速度”（上一次取消的）还在等答复，没有改。

## 第三十四次：推荐模式补齐（计算口径、结果展示、执行状态）、系数按模式分开、大盘列表逐个模块读取、节点类型推荐

只在 SQLite、合成数据、假 Prometheus 和浏览器里验证；真实环境、真实 Operator 和 Kyverno 没有验证。

- **大盘列表的请求与限制**：原来整张表是一个回答（读不完就整张表“正在算”，页面一直是“-”，慢数据源下容易一直没有）。现在逐个模块读、逐个回答：`GET /overprovision/resources` 总是 200，读过的行带数，没读完的行标 `pending`，页面每 3 秒再取；读到的保留几分钟（带错误的 1 分钟后重读），模块或指标改了立即重读；单元格写“读取中 / 未配置指标 / 读取失败”。**没有在报告问题的环境里复现原因**：本地数据齐全时接口一直返回正确的数，结论是按代码推断的（唯一在上一版本前后变过的是这个读取方式）。
- **推荐模式的默认值问题**：原因是计算结果不确定时回落到模块的降级默认值，且推荐详情里没有任何计算内容。现在推荐模式只从最近一次计算取数：不确定时照样显示、推荐标 `advisory`（Operator 和准入拒绝）；一次可用的计算都没有时保持现状，不用默认值；模块运行和手动推荐时缺少或过旧的计算会先算一次；仅推荐模式下 Pod 规格不再被“保持”在旧值（准入和自动仍保持）。
- **计算口径**：模块字段 `rec_caliber`（空=MAX，P90 / P95 / P99），Requests、Limits、副本数用同一口径；改口径后旧计算不再采用。MAX 指 P90、P95、P99 三个需求里最大的一个（与大盘上已有的 MAX 一致），不是使用量的最大值。计算里保存和展示的百分位改为公式实际用的那组（设了持续时间窗口时是持续使用量）。
- **推荐与执行**：推荐记录加 `decision_mode`、`advisory`；列表在模块名旁标决策方式，推荐模式的行有“执行状态”（调度详情，原来页面删掉后没有入口）；决策说明按字段列当前值、推荐值、口径与公式；需求估算按计算结果；推荐模式的扩容也记入扩容效果记录；首页的“降级 / 过期 / 没有推荐”标记包含推荐模式模块。
- **系数分开**：表单里“预测模式计算系数”和“推荐模式计算系数”各自只在对应方式启用时出现，原来混在一起的对照表删除。
- **模块详情**：去掉顶部“推荐模式（后台计算）”那一行；打开时默认选本模块口径；方案②表格最后一行是节点类型（按推荐单 Pod 每核内存，阈值是系统参数 `analysis.node_memory_heavy_gib_per_core`，默认 4）和节点池。
- **顺带**：英文界面缺 8 个资源推荐的文案（显示成键名），补上并加了中英文键一致的单测。
- **验证**：后端全部单测（新增：慢模块不挡其他模块、口径、不确定与无计算、节点类型）；前端类型检查、lint、单测；浏览器里（演示库、假 Prometheus）看了列表、模块详情、表单、资源推荐、决策说明、执行状态、需求估算，没有页面错误和裸键名。
- **没有对齐 / 没做**：预测曲线、回测、准确率、算法排行只属于算法预测模式（推荐模式不预测），没有对应物；节点类型只分 CPU 密集和内存密集两类（GPU 走节点池）；阈值 4 GiB/核是默认选择，没有用真实负载校准；英文界面里列表的 CPU 单位仍显示“核”（原有问题）。

## 第三十五次：预测与推荐两套模式分开、推荐结果按周期存储、资源类型与节点池匹配、扩缩容时间窗口保护、大盘数据与卡片精简

只在 SQLite、合成数据、假 Prometheus、fake client 和浏览器里验证；真实环境、真实 Operator、真实集群和 Kyverno 没有验证。

- **大盘 Requests / Limits（现象：版本更新后列表四列全“-”）**：代码里确认的差异是模块详情优先取 Operator 上报的 Pod 模板、按范围查询 Prometheus，而列表只对 Prometheus 做瞬时查询，且模板归在 CPU / 内存类型下时读不到。现在两处走同一条读取：Pod 模板优先，否则近 1 小时范围查询（总量除以副本数），归在 CPU / 内存下、查询里含 `resource_requests` / `resource_limits` 的指标也认；格子写来源或“未设置 / 未配置指标 / 读取失败”。**没有在用户环境复现过原故障**。
- **预测模式与推荐模式**：菜单分为“预测模式”（原算法预测）和新增“推荐模式”（历史数据、推荐效果报告、实际评估记录、实际排行榜、推荐任务运行情况，权限含 BIZ）。推荐模式独立存储 `recommendation_result`（每周期四种口径，标采用口径、统计窗口、资源类型）、`recommendation_run`、`recommendation_evaluation`；原有 `recommendation` 表仍是两种模式共用的决策快照（所以新表没有用这个名字），预测的表不读推荐的表。
- **实际评估**：结果算出满 `recommendation.evaluation_hours`（默认 24）后用之后的实际用量核对（CPU：全副本 P99 ≤ 推荐副本 × Requests；内存：单 Pod 最大值 ≤ Limits），每模块每时段评一个周期；排行按覆盖率、再按闲置。历史保留 `recommendation.history_days`（默认 14），评估保留 180 天。
- **模块**：新增统计时间窗口 `rec_window_minutes`（跟随系统或 1/7/15/30 天，改动后旧计算不再采用）、资源类型 `resource_class`（自动 / CPU / 内存）。节点池推荐按资源类型匹配同类启用池子，同类都放不下时用通用池并写明；是否改工作负载仍由运行模式决定。
- **扩缩容保护**：模块新增时间窗口、窗口内最多增加 / 减少、单次最小调整量（默认 600 秒 / 10 / 2 / 1，**升级后已有模块即按此限制**，大模块需要调高）。**行为变化**：紧急扩容和调回上下限不再跳过冷却和步长，缩回最大值以内也受窗口限额（默认每 10 分钟 2 个）。已执行动作每次上报，平台把窗口已用量和最近动作时间随决策下发；Operator 加 `--state-file`（清单和 Helm 已带）。
- **大盘与卡片**：副本卡合并为“期望 / 就绪”一张；周期内副本范围按每半小时中位数取（发布时新旧 Pod 并存的瞬时值不再算作最大值，原文案“推荐周期内最少 / 最多”易被读成推荐值，已改）；按小时估算的副本数落在模块上下限内并注明；时段分布与 OOM 卡文案缩短；模块列表名称旁标资源类型。
- **模块管理**：标题改为“新增 / 编辑模块配置”；删掉旁路、硬上限、“紧急扩容不受限制”等过时说明。
- **验证**：后端 `go test ./pkg/...`；前端类型检查、lint、单测；演示库 + 假 Prometheus 在浏览器看推荐模式五页、大盘列表、模块详情卡片、模块表单并保存（中英文无页面错误和裸键名）；官网中英文更新并通过检查。历史与评估页面截图里的多天数据是在演示库里按真实周期结果复制、改时间造出来的，不是定时任务跑出来的。
- **没验证 / 没做**：真实 Operator 的时间窗口和状态文件没有在集群里试；实际评估只用单测和造数验证，没有跑满 24 小时的真实周期；默认限额与评估时长是选择值，没有用真实负载校准；MySQL / PostgreSQL 上的新表和聚合查询没有实跑；预测模式页面沿用原有内容，没有另加按 P90 / P95 / P99 / MAX 的评估列（这四个口径只属于推荐模式）。

## 第三十六次：推荐模式精简为一页、模块运行状态与决策依据、节点池精简、资源类型统一、BIZ 默认权限、LDAP 首次授权

只在 SQLite、合成数据、假 Prometheus、测试 LDAP、fake client 和浏览器里验证；真实 LDAP、真实集群与 Operator、Kyverno、MySQL / PostgreSQL 没有验证。**升级要先执行 `--migration`。**

- **推荐模式**：删除历史数据、效果报告、实际评估记录、实际排行榜及评估计算（表 `recommendation_evaluation`、参数 `recommendation.evaluation_hours` 一并退役）；“推荐任务运行情况”保留为页面里每个模块的“运行记录”。一页列出所有推荐模式模块（含没算过和禁用的），按名称（含命名空间、工作负载）和状态在服务端查找。**“搜不到模块”没有在报告问题的环境里复现**；原页面的下拉只取前 200 个模块再过滤、BIZ 缺接口权限，运行模式“仅推荐”又容易和推荐模式混淆，新页面三处都不再依赖。运行模式“仅推荐”改名“仅展示”，“算法预测”改名“预测模式”。
- **模块管理**：资源类型单独一列；决策方式、运行状态、副本（当前 → 目标）、目标 Requests；状态八种按固定顺序判断，降级写出项目；“运行详情”给原因、触发条件、当前使用值、解除条件，决策依据按实际方式列字段和计算示例。扩缩容保护的长说明收进标题旁“?”。“已删除的自动注册”列表和接口去掉（删除后不被自动注册回来的机制保留，手工新建同名模块时清除记录）。
- **误报降级（修复）**：策略或未启用决策的模块因为没有预测被标降级；现在只有预测决定的项目要求预测。可预测指标为零的预测模块如实降级，原因 `no_forecast_metric`（升级后这类模块会显示“降级中”）。
- **提示语言**：后端原因句在中文界面翻译（`reason-rules.ts`），非预测模块不再出现“没有可用预测”，中文页面的 cores 改为“核”。没有逐条穷尽：没有规则的句子仍显示英文。
- **节点池**：只剩名称、类型（CPU / 内存密集型）、Node Selector、节点标签、启用；去掉集群、优先级、备注、单节点规格；原通用型、GPU 型停用并显示“未分类”。Operator 上报节点标签，推荐按本集群匹配节点数选；**旧版 Operator 不上报时不按集群过滤**。GPU 的 Pod 不再推荐节点池。
- **资源类型不一致（修复）**：大盘列表按现在的 Requests 判断，详情按推荐的 Pod 判断。现在一个模块一个评估（指定值，否则实测 P95 每核内存），所有位置共用；没有计算结果的模块显示“未评估”。
- **BIZ 与权限**：默认权限按资源分析、模块管理可访问，预测模式、推荐模式、推荐与执行（需求里的“推荐指标”按此理解）、监控指标只读，保留 AI 对话；升级时已有 BIZ 角色重置一次。写操作拆成按钮权限，自定义角色需要单独授予。**原有问题（修复）**：接口权限表启动时不同步，升级或首次 LDAP 登录后菜单可见而接口 403（清空权限表启动后 212 条、BIZ 67 条，浏览器走查无 403）。
- **LDAP**：映射和默认角色只在首次登录创建账号时授予，之后登录和同步不改已有账号的角色（撤光也不补）；改角色编码时参数跟着改，被引用的角色不能删除。
- **顺带修复**：一次性迁移标记被移到 `system_marker` 后又按未执行处理，第二次 `--migration` 会把管理员关掉的策略开关重新打开（用探测确认），五个一次性迁移统一用 `firstRun` 判断。
- **验证**：`go test ./pkg/...`、gofmt、vet；前端 `vue-tsc`、147 个单元测试、构建；演示库 + 假 Prometheus 在浏览器看中英文各页（admin 与 BIZ 账号），无页面错误和裸键名；官网中英文更新、换图并通过检查。

## 第三十七次：预测与推荐分开成菜单、历史数据看板、预测跳过与评分修复、推荐模式补齐四页、四类资源类型

只在 SQLite、合成数据、假 Prometheus、fake client 和浏览器里验证；现象的原因用用户数据库的副本和任务记录确认，升级只在副本上跑过。真实集群与 Operator、Kyverno、真实 Prometheus 和 GPU 指标、LDAP、MySQL / PostgreSQL 没有验证。**升级要先执行 `--migration`。**

- **菜单与权限**：“预测模式”（预测效果报告、实际评估记录、算法排行榜、算法运行情况）、“推荐模式”（推荐效果报告、实际推荐评估记录、推荐排行榜、推荐任务运行情况）、“推荐与执行”（历史数据、资源推荐、扩缩容记录、准入决策记录、降级回退记录）、“节点池管理 > 节点池配置与推荐”。页面、接口和按钮权限一一对应，推荐模式的立即计算、立即评估、删除评估是按钮权限，BIZ 默认只读；升级时原来持有对应页面的角色得到拆分后的页面（只做一次）。
- **大量“跳过”（已确认的原因）**：任务记录和 `module_run_state` 显示指标读取从某一天起连续被拒绝连接（数据源地址不可达），之后每个周期都没有新数据而记为跳过，原因却写成“没有为此步骤配置”。不是开关或调度问题。现在原因写出历史过旧、最新采样时间和采集错误。**新的预测要在数据源恢复可达后才会产生。** 另一处是代码问题：KNN 的训练窗口等于它的最小点数时一直跳过，已修复并有单测。
- **历史、排行榜、立即评分**：Migration 没有删除预测与评估（在副本上对比行数确认）。看不到的原因：结果页和评分只读“当前正在预测”的模块，模块改了决策方式或开关就显示没有启用算法、排行榜为空；默认 7 天范围之外的评估不显示（预测保留 30 天、评估 180 天）；只有分位数输出的算法不画线；评分失败时原因被丢掉。现在按存量数据读取，停用的算法标“未启用”，范围内没有预测时给出最近一次时间并可跳转，评分逐个算法说明缺什么。
- **历史数据看板**：同一页面上下两张图——算法预测历史、固定公式推荐历史，同一组查询条件和时间轴，不带数据列表。
- **推荐模式**：恢复效果报告、实际评估记录、排行榜和评估计算（`recommendation_evaluation`、`/recommendation-mode/{effect,evaluations,leaderboard,history,evaluate}`）；`recommendation.evaluation_hours` 默认改为 1 小时，缺的时段从新到旧补算。上一版的升级删除过评估表：执行过那次 `--migration` 的库里旧评估记录已经没有，只能从保留期内（默认 14 天）的周期结果和 Prometheus 实测补算。
- **资源类型**：CPU 密集、内存密集、GPU 密集、均衡四类，按所选 P90 / P95 / P99 / MAX 比较单个 Pod 的每核内存（低于 2 GiB 为 CPU 密集，达到 6 为内存密集，两个系统参数），GPU 看 gpu 指标或模块的 GPU 设置；2.9 核、6.18 GiB 判为均衡型。原参数 `analysis.node_memory_heavy_gib_per_core` 退役。计算结果未变时保存的百分位不再停在旧值。
- **节点池**：通用型归为均衡型、GPU 型归 GPU 密集型（启用状态不变）；“模块推荐情况”列出每个模块的类型、口径和节点池，与决策方式无关。**“未启用决策方式”没有在用户数据里复现**；修掉了会产生旧说法的路径：运行详情按旧推荐的决策方式说明，现在按模块当前方式，并在保存模块后立即重新计算。
- **浏览器里发现并修掉**：算法运行情况默认列不含失败数和原因（默认只显示 5 个业务列）；实际评估记录分不出 CPU 与内存两行；推荐历史图只有一个周期时时间轴跑偏、缩放条盖住图例；节点池列的说明还是旧的挑选规则；若干原始键名和未翻译句子。
- **验证**：`go test ./pkg/...`、`go build ./...`、gofmt、vet；前端 `vue-tsc`、150 个单元测试、lint（0 错误）、构建；演示库 + 假 Prometheus 在浏览器看中英文各页（admin 与 BIZ），无页面错误和裸键名；官网中英文更新、换图并通过检查。截图里的多天历史和评估是在演示库里造数、改时间得到的，不是定时任务跑满得到的。

## 第三十八次：扩缩容保护精简、推荐记录与历史图、HPA 记录、降级条件、模块页 AI 助手

只在 SQLite、合成数据、假 Prometheus、假大模型、fake client 和浏览器（Chrome 118 与现行版本）里验证。真实集群与 Operator、HPA、Kyverno、真实 Prometheus / GPU / JVM 指标、真实大模型调用新工具、LDAP、MySQL / PostgreSQL 没有验证。**升级要先执行 `--migration`，Operator 要一起升级。**

- **扩缩容保护**：删除时间窗口、窗口内最多增加 / 减少、单次最小调整量，平台、API、模块复制、报告、Operator、清单一致移除；保留单次步长与扩缩冷却（需求里的“单次最大 / 最小补偿”按“步长”理解）。Kyverno 策略原本没有这些字段。旧 Operator 收不到这些字段时仍套用自己的默认窗口限额。
- **公式的两个数是两种办法（修正的缺陷）**：推荐副本数按现在的 Requests 算、推荐 Requests 按现在的副本数算，自动模式曾同时应用两者（可能严重配少），现在副本数要变时 Requests 保持。实际评估的 CPU 覆盖原来用“推荐 CPU × 推荐副本数”，容量被算大，改为“推荐 CPU × 实际运行副本数”，迁移用行里已有数字改算旧记录（占用为 0 处用单 Pod P95 近似闲置）。需求窗口总量和历史曲线同样只按现在运行的副本数换算。
- **降级**：推荐模式被错误降级的原因（缺 Requests、模块自选短窗口、无关指标未返回、等待计算、Operator 收到“只展示”后套兜底）已修；现在只有超过 30 分钟没有计算或取不到任何用量才降级。新增状态“数据不足·仅展示”“Operator 离线”；平台要求保持时下发 `hold`。降级回退记录写明开始原因和现在的原因。
- **页面**：实际评估 CPU / 内存 / JVM / GPU 的 P90、P95、P99、峰值分列；推荐运行情况用可搜索下拉框；推荐排行榜删除（预测模式算法排行榜保留）；历史数据合并为一张加大的图，实测默认 K 线，四个口径是同图曲线；资源推荐按模块 / CPU / 内存 / 副本 / 状态分列，决策说明开头是结果卡片；决策版本为 `V年月日-序号`（旧记录迁移时补齐）；准入记录提示缩短；扩缩容记录分 Operator / HPA 两种来源并带 HPA 字段（需要集群变更采集）；模块列表、编辑、运行详情、参数窗口有 AI 助手入口和两个只读工具。
- **浏览器里发现并修掉**：推荐公式结果被标成“算法”；组合方式显示裸键名；历史图高度没有生效、全部副本指标上的推荐曲线按单 Pod 画、单采样的 K 线是一排横线；降级记录读非快照推荐时 500、结果文字重复两遍；扩缩容记录按入库顺序而不是时间排列、HPA 记录被写成 Operator 最近一次动作；运行详情里执行结果显示英文原值；助手的长问题按钮超出窗口。
- **“118 版本”**：按 Chrome 118 理解。构建目标本来覆盖它，产物里没有 118 之后的接口；用 Chrome for Testing 118.0.5993.70 打开改动涉及的页面（中英文、admin 与 BIZ、1600 与 1280 宽），没有页面错误。
- **验证**：`go test ./pkg/...`、`go build ./...`、gofmt、vet；前端 `vue-tsc`、单元测试、lint（0 错误）、构建；官网中英文更新、换图并通过检查。演示数据是造的（含改时间的历史、模拟的 HPA 变更和假模型回答）。

## 第三十九次：中英文覆盖检查与补齐

用脚本在中文和英文界面逐页打开弹窗、下拉、问号提示并翻满每页行数，抓另一种语言的文字；只在 SQLite 演示数据、假 Prometheus、假大模型和浏览器里验证。

- **原来缺的**：语言包本身两种语言键齐全，缺口在语言包之外：系统参数约 170 个在中文页只有英文说明；算法说明、计算方法、参数说明在英文页只有中文；接口错误提示和一部分原因、结果在中文页是英文原句；菜单管理的节点名、预置任务与角色说明是英文；若干处写死中文标点；英文语言包三处乱码；勾选列数超限的接口错误只有中文。
- **补法**：`config-notes.ts`（全部系统参数中文名称与用途，新增集群与清单、资源查询与 Grafana 两个分类，原来这些参数被标成“登录与日志”）；`message-templates.ts` 按 Go 格式串收录约 730 条提示，`reasonText` 先按原有规则再按模板翻译，错误提示框也经过它；`pkg/forecast/english.go` 给内置算法补另一种语言，接口返回 `description_en / method_en / complexity_zh / min_history_zh`；`seeded-text.ts`、`permission-name.ts`、`algorithm-text.ts`、`punctuation.ts`；助手的模块设置名和定时任务的提问前言按提问语言给出。四个原来没有说明的参数补了英文备注，迁移时填到空备注的旧行。
- **防止再缺**：`pkg/migration`（参数、任务、角色）、`pkg/app/server/api`（接口错误）、`pkg/forecast`（算法两种语言）、`pkg/assistant`（设置名）的测试会指出缺的条目；前两个读 `web` 源码，未检出时跳过。
- **仍是原文的**：Kubernetes、Prometheus、LDAP、SMTP、大模型等外部系统返回的文字；用户自己填写的名称、说明、提问和大模型回答；指标名、PromQL、权限标识、接口路径；组件库内部的无障碍标签。以前版本写进数据库的旧提问前言和旧的变更诊断提问保持写入时的语言。
- **未覆盖**：接口错误之外的后端句子（任务、采集、通知、Operator 等）是按提取清单翻译的，没有逐条在页面上触发；通知渠道（语音、Webhook）的正文和 Grafana 仪表盘 JSON 的标题不在本次范围；没有逐页用业务账号复查。

## 第四十次：历史曲线、推荐来源与降级原因、准入链路、问 AI、资源大盘、列表与数值

只在 SQLite 演示数据、假 Prometheus、假大模型、fake client 和浏览器（中英文）里验证。**现在的 Kyverno 策略和 Operator 的改动没有在真实集群里跑过**（本机建临时集群的操作被运行环境的权限拦下，没有绕过）。本次没有表结构变化；上一次（中英文补齐）的升级仍要 `--migration`。**Operator 要一起升级，Kyverno 策略要重新应用；多容器的模块要填容器名；非默认集群的 Kyverno 凭据要绑定集群。**

- **历史曲线**：去掉 K 线和开高低收；实测值画折线或阶梯线，P90、P95、P99、MAX（固定公式推荐各口径）和算法预测值在同一张图。四条曲线来自固定公式推荐的计算结果，模块还没有时图上写明。指标曲线列表为均值、最大、最小。
- **推荐与降级**：资源推荐列出推荐来源、计算口径、统计时间窗口；决策说明写降级原因、触发条件、依据和采用值；模块默认值与降级默认值分开叫并写原因；展开行不再出现数据库字段名。
- **准入链路里修掉的缺陷**：准入不看集群；同一组数写给 Pod 的每个容器（策略和 `--adjust-pod-spec` 都是）；任何 ReplicaSet 都按去掉后缀的名字匹配；策略没有应用节点池选择器；策略不发声明的 limit，请求可能超过 limit 使 Pod 建不出来；没有启用决策方式的模块可能按兜底值被改。五种决策方式全部未启用时只展示。
- **运行详情**：列出五种决策方式各自是否启用、副本数的依据、Operator 实际状态，资源与资源类型写公式。
- **问 AI**：入口改名；模块列表、新增与编辑、运行详情、参数窗口、资源大盘支持问页面和问某一项（表单里未保存的内容随问题带上）；资源大盘有“问 AI”和“分析”两个按钮。
- **资源大盘**：资源类型与节点池移到两个方案之上，方案二表格去掉粗分隔线。
- **推荐效果报告**：列表只留核心列，“查看详情”看完整报告；推荐运行情况和计算结果按字段分列。
- **列表与数值**：名称、标识、配置参数、资源数值可一键复制；实测与推荐的 CPU、内存按大小取整（精确值悬停可见），配置值原样；原因句里的内存带单位；模块列表两列加宽；`table-fit.mjs` 增加被截断列的报告，只有备注、问题、对象名这类长文本列截断。
- **验证**：`go test ./pkg/...`、gofmt、vet；前端 `vue-tsc`、单元测试、lint（0 错误）、构建；用运行中的演示平台取了准入接口的真实请求与回答；浏览器中英文看了改动页面；官网中英文更新、换图、通过检查。演示数据是造的，大模型回答是模拟的。
- **没验证的**：真实集群里的 Kyverno 与 Operator；真实大模型对“问 AI”带上内容的回答质量；真实 Prometheus；MySQL / PostgreSQL。

## 第四十一次：问 AI 的图标、入口与提问、历史趋势图

只在 SQLite 演示数据、假 Prometheus（有意留了缺口）、假大模型和浏览器（中英文）里验证。没有表结构变化；上一次（中英文补齐）的升级仍要 `--migration`。

- **图标**：新组件 `ai-icon.vue`（一大一小两颗四角星；`orb` 在转动的彩色球上（球边光晕起伏），用于右上角入口、页面和窗口的“问 AI”、助手窗口标题、资源大盘的“分析”和悬浮按钮；`spark` 只有两颗彩色的星，跟在某一项旁，一直轻轻闪动、指到时更快；系统要求减少动态效果时球不转，只留小星渐隐和光晕起伏。图标尺寸 12～16 px，右上角胶囊里 16，助手窗口标题 14，浮动按钮 44）。右上角入口是带“问 AI”字样的胶囊，窄屏只留图标。菜单“AI 配置”和表格行里的文字按钮不换。参考图里别家产品的图标只借了“会动的球”这个想法，图形是自己画的。
- **提问**：`utils/ask-prompt.ts` 按内容类型（计算指标、策略状态、配置参数、运行数据）和现在的显示（没有值、未启用、沿用系统默认、副本数不一致、降级、Operator）选问法，并带上同一处的相关数据；不再是一句“是什么意思、依据是什么、修改有什么影响”。后端 `PageContext.kind` 只认四个已知类型，各给模型一条要讲清什么的要求。打开窗口时建议的问题也按窗口内容变（五种决策方式都没启用、降级、目标与就绪不一致、没有 Operator 上报）。
- **入口精简**：模块列表去掉所有“问 AI”（整页按钮和单元格里的图标）；表单只在系数、阈值、决策方式、资源类型这类项上有（55 项里 22 项）；运行详情、参数窗口、资源大盘只留在计算结果、策略状态和运行数据旁。右上角的入口一直在，带着页面上下文。
- **历史趋势图**：线型表示数据类型（实线实测、虚线推荐、点划线当时配置、点线预测），线宽 1～1.5；图例每条线一个，带线型样本、颜色、含义（悬停），名称带当前指标并随指标切换；四个口径的颜色用图表技能的校验脚本验过。曲线不完整的原因和修法：推荐值只画到各次计算的时刻（范围开始时仍在沿用的上一次结果没带、最后一次没画到现在，缺副本数的一次计算还会把线打断）→ 后端带上范围开始前 30 分钟的结果，前端按“沿用到下一次、最长 30 分钟”画阶梯线；Prometheus 分桶缺一个整点样本就丢掉整段 → `KeepOver`；缩放时线在边缘被截断 → `filterMode: none`；缺口一律用 2.5 个步长判断，数据间隔大时每个点都成了断点 → 按这条线自己的间隔判断，且 5 分钟以内的缺口连成一条线；Prometheus 往未来重复最后一个样本 → 不超过当前时间。断点处不再画琥珀色虚线（它像实际值画成了虚线却没有说明），改为灰色底纹加图例“无实际数据的区间”。公共图表封装原来没有注册 markArea，所以“预测（尚未发生）”和缺口底纹一直没画出来，现在补上。纵轴的断点空值被当成 0 算进刻度，已修；内存轴刻度落在整数上，切换指标时不留上一个指标的刻度。
- **验证**：`go test ./pkg/...`、gofmt、vet；前端 `vue-tsc`、170 个单元测试、lint（0 错误）、构建；浏览器中英文、深色、窄屏看了历史图（含 7 天、缩放、切换指标、缺口里的提示框）和各处“问 AI”，核对了真正发给模型的问题和要求；官网中英文更新、换图（history-data、ai-entry、module-*、dashboard-list 等）、通过检查。演示数据是造的，大模型回答是模拟的。
- **没验证的**：真实 Prometheus 里的缺口形态；真实大模型对各类问题的回答质量；真实集群里的 Kyverno 与 Operator（上一次的遗留）。

## 第四十二次：凭据删除与集群绑定

- **删除凭据没有真删**：`SecretKeyDAO.Delete` 是软删除，行还在，名字的唯一索引继续占着，再建同名凭据报 `uni_secret_key_name`。改为真删；创建和改名时顺手清掉以前版本留下的“已标记删除”的同名行，所以现有库里被占着的名字也释放了。名字真的重复时返回 400 和一句话（“已有名为……的凭据”），不再是数据库约束的原文 500。
- **凭据看不到、也选不了所属集群**：创建和编辑凭据的表单没有“所属集群”，接口返回里也没有 `cluster`，只能去集群页绑定，建完忘了绑就会得到 403“the credential is not bound to this cluster”。表单加了“所属集群”（登记过的集群，或不绑定），列表加了一列；接口收发 `cluster`，集群没登记过时拒绝。403 本身是对的：没绑定的凭据只能用于默认集群。
- **验证**：Go 测试、前端类型检查与 lint；演示平台上建集群、建凭据并绑定、删除后同名再建；未绑定的凭据带集群头请求 operator 接口得 403，绑定后 200，换另一个集群名 403。官网“接入新集群”一节中英文。真实集群里的 Operator 没跑过。

## 第四十三次：指标模板可克隆

- 指标模板列表每行加“克隆”（和模块管理一样的按钮）：打开新增表单，带着原模板的数据源、范围、指标、层级、查询、单位、步长和备注，名字加 `-copy`，保存即新建，原模板不变。范围和指标在克隆时仍可改。名字在同一数据源下要唯一、查询要带层级需要的变量，这些校验和新增一样，没改。
- 验证：演示平台上克隆 `cpu-generic` 得到 `cpu-generic-copy`；中英文标题；官网指标页补了说明。

## 第四十四次：资源大盘写明为什么没有推荐

- 某些模块的 P90、P95、P99 推荐全是“-”，页头只写“数据不足”：原因是推荐用的统计窗口（默认 7 天）里有使用量的点不到 50%（`coverage_mid`），平台不给建议。使用量确实来自 Prometheus，数据少是该模块在那里的历史不够长。逻辑没改。
- 页面现在在表上方写出数字：窗口应有多少点、读到多少、占比、约几天的数据、要求的比例，以及可以怎么处理（等数据、把模块参数“统计时间窗口”改短）。官网大盘页加了“为什么有的模块没有推荐”。
- 验证：演示平台上让假 Prometheus 缺掉 7 天窗口里的大部分，页面中英文都写出 40%、约 2.8 天。用户那个模块的真实数据没看到：从截图的“共 3 天”判断很可能只有约 3 天历史，这是推断。

## 第四十五次：资源大盘列表里“读取失败”分清原因

- 列表里某个数拿不到时，原来除“未设置”“未配置指标”外全部写“读取失败”，包括 Prometheus 最近 1 小时没有数据、缺副本数指标这种并不是读取失败的情况。现在分开写：最近 1 小时没有数据、缺副本数指标、读取超时，只有真正失败才写“读取失败”；悬停仍是完整原因。分类在 `utils/figure-why.ts`，有单测。读取逻辑和时间限制没改。
- 这个列表先用 Operator 上报的 Pod 模板（15 分钟内有效），没有或过期才去 Prometheus 读；所以一批模块同时“读取失败”，先看那个集群的 Operator 是否还在上报，再看 Prometheus 的耗时。失败的读取一分钟后重读。


## 第四十六次：推荐模式的计算周期与数据覆盖率、资源大盘两个来源、首页

只在 SQLite 演示数据、假 Prometheus（缺掉 7 天窗口里的大部分）、假大模型和浏览器（中英文）里验证；真实集群没有跑。升级要 `--migration`（模块表加 `rec_coverage_percent`，系统参数加 `analysis.resource_source_order`）。

- **计算周期与数据覆盖率**：计算周期早就有（模块的“统计时间窗口”，没选跟随系统参数 `analysis.baseline_window_days`，默认 7 天），这次改名“计算周期（统计时间窗口）”并说明模块优先。新增模块级“数据覆盖率”（`rec_coverage_percent`，0 跟随系统参数 `analysis.coverage_medium_percent`，默认 50%）：窗口里有数据的时间达到它就出结果，不必等满 7 天。它只属于推荐模式，不读也不影响预测模式的数据要求。没达到时写“只有 18% 有数据，要求 50%”。覆盖率每个计算周期重算，数据一到自动出结果。
- **暂定结果**：覆盖率低不等于可靠。达到模块要求、低于系统要求的结果是暂定的：CPU、内存的 Requests、Limits 和副本数只升不降（不低于现在运行的），说明写在 Caution 里，大盘和决策说明标“暂定：只升不降”。Operator、准入、Kyverno 读到的是同一份结果，所以同样只升不降。阈值没有写死：模块自己选，系统参数给默认。
- **资源大盘 Requests / Limits 读不到**：两个来源——Operator 上报的 Pod 模板与 Prometheus 的指标模板——逐项取、互为备用，先问谁由系统参数 `analysis.resource_source_order` 决定（默认 operator 在前）；两个都没有时用过期的上报并标“已过期”；仍没有就缺失，写两个来源各自的原因，不显示 0，不用推荐值代替。找到并修的旧集群原因：上报超过 15 分钟整体放弃、工作负载缩到 0 副本整体放弃、Pod 模板什么都没设被当成没上报而去查 Prometheus 并报“读取失败”。分类原因在前端分开写（没有数据、缺副本数指标、读取超时、两个来源都没有、读取失败）。
- **首页**：去掉时间范围搜索卡，窗口改成右上角“近 24 小时 / 7 天 / 30 天”；四张统计卡片（已启用模块、需要关注及原因、副本调整、失败运行）、扩缩容柱图、运行模式环图和需要关注列表；数据和含义没变。
- **验证**：Go 测试（覆盖率覆盖与暂定、规则行只升不降、两个来源与顺序、两个都没有）、gofmt、vet；前端类型检查、单元测试、lint、构建；浏览器里：模块表单与参数窗口的覆盖率、薄历史下模块覆盖率 0 无结果（40%、需要 50%）与 25% 出暂定结果且只升不降、拒绝 3% 与 100%、首页两种语言和窗口切换；官网更新、换图。
- **没验证的**：用户真实集群里为什么大盘读不到的具体一例（上面是读代码找到的几种原因，没看到那个库）；真实 Operator 对暂定结果的执行；MySQL / PostgreSQL。


## 第四十七次：问 AI 图标与窗口、资源大盘“应用到模块”写不进模块、节点池标签推荐

只在 SQLite 演示数据、假 Prometheus 和浏览器（中英文）里验证；真实集群没有跑。没有改后端，没有新的迁移。

- **问 AI 图标**：换成七边形（系统 Logo 的形状，Kubernetes）加七根舵轮辐条、一粒绕行的青色光点和 AI 星芒；颜色转动、舵轮慢转、星芒闪、光晕起伏，行内的小图标是同一组颜色的星芒。右上角入口、各页面和窗口上的“问 AI”、助手窗口标题、资源大盘的“分析”按钮和右下角悬浮按钮都用它；“分析”按钮和其他入口的动画一致。
- **窗口**：右下角悬浮窗口和侧边抽屉点外面的空白处收起（浏览器里量过：点空白后悬浮窗口不可见、抽屉已不在），右上角“问 AI”的窗口点空白处不收起；悬浮窗口默认 980×860、抽屉 680 宽、右上角窗口默认 520×700（用户拖过的大小仍然保留）。资源大盘模块列表每行的“问 AI”改成只有图标。
- **应用到模块写不进模块的原因**：模块编辑里“每个 Pod 的 CPU / 内存请求值”只在“预测模式且动态副本”时才显示，其余模块（推荐模式、固定副本）应用后值其实写进去了，但表单里看不到；现在它们不在“容量与副本”里时，单独成一节“单个 Pod 的请求值”，任何模块都看得到。
- **应用的映射**：Requests 一次写进“每个 Pod 的请求值”和“降级默认”，保底值、封顶值只在会拦住推荐值时才勾上；Limits 写 limit 系数（推荐 Limits ÷ 推荐 Requests，四位小数，1 到 10，之前两位小数会让 Limits 差一点）；推荐值很小时 CPU 至少写 1 毫核（0 是“没设”）。对话框在每一项下面算出“应用后模块实际按多少生效”：保底值、封顶值、保底系数乘以 Pod 请求值都会拦住推荐值，拦住时用橙色写出被什么拦住；点应用后读回模块逐项核对，保存成别的数就列出来，不提示成功。
- **节点池与节点标签**：资源大盘的节点池行写出节点标签（Node Selector）；“应用到模块”多一行“推荐节点池与节点标签”，勾上就开启模块的“节点池推荐”（`node_pool_enabled`）；没有可推荐的池时写原因，不能勾。节点池仍由资源类型（CPU 密集、内存密集、GPU 密集、均衡）和节点池管理里已启用的池决定。
- **验证**：web 单元测试（Requests 多字段、保底/封顶/系数、Limits 生效值、很小的推荐值、比例范围、节点池一项、读回核对）、类型检查、lint；浏览器里：应用后模块表里 pod/fallback/limit 系数/节点池开关的值、保底值高于推荐值时自动勾上并写入、取消勾选时的提示、表单里的“单个 Pod 的请求值”、各 AI 入口的收起行为和尺寸；官网中英文与三张图。
- **没验证的**：真实集群里准入或自动模式按这些参数和节点池实际写 Pod；模块被应用后下一轮推荐的数值（只看了参数写入）；MySQL / PostgreSQL。

- **回访修正（同一次）**：图标是正圆，颜色取自主题色（不再写死蓝紫青），随主题色和深浅色变；分析页顶部的“问 AI”和“分析”按钮去掉（用右下角悬浮按钮）；右上角“问 AI”的窗口也点空白处收起，不再是例外。


## 第四十八次：保底系数、应用到模块窗口

只在 SQLite 演示数据、假 Prometheus 和浏览器（中英文）里验证；真实集群没有跑。升级要 `--migration`（模块表加 `floor_cpu_factor`、`floor_memory_factor`，默认 0 = 保底值照原样，旧模块行为不变）。

- **保底系数**：CPU、内存各一个（0.05 到 1，0 = 不用）。有效保底值＝原始保底值×系数，最终推荐值＝MIN(MAX(原始推荐值, 有效保底值), 封顶值)。原始保底值只由用户改，推荐和“应用到模块”都不写它；有效保底值每次都从原始保底值算一次，所以重复应用不会 500m、250m、125m 地降（Go 测试连续 5 轮、浏览器里连续应用 3 次，保底值一直是 4000m、8 GiB）。保存时要求有效保底值不高于封顶值（保底值本身可以高于封顶值）。
- **一套规则用在各处**：推荐模式的计算（`ruleRowOf` 以前不按保底、封顶取，只在准入时把越界的值放弃；现在先取，公式里写明“raised to the effective floor”）、预测模式的推荐（`floorOf` 的基数改成有效保底值）、资源大盘的应用、准入的回答、给 Operator 的 `pod_spec`（以前按原始保底值判断，系数小于 1 时会把有效保底值以上的数也拒掉）、模块复制、AI 助手的参数表；Kyverno 读到的就是准入的回答，所以一致。
- **应用到模块**：Requests 只写进“每个 Pod 的请求值”和“降级默认”，写的是取过的最终推荐值；保底值、封顶值不再是可选的写入目标（以前自动勾上它们会把保底值冲成推荐值，正是保底值被冲掉的来源）。
- **窗口**：宽 min(1240px, 94vw)、高随内容（浏览器里 1240×553，在 1600×1000 里居中不顶格）；说明收进标题的“?”；顶部的橙色提示分“会修改／不会修改／生效时间”三行，副本数和单 Pod 两个窗口各写各的影响；CPU、内存左右并排，每张卡片写明“推荐 1400m，低于有效保底值 2000m（保底值 4000m × 保底系数 0.5），按 2000m 应用”。
- **验证**：Go 测试（保底×系数的算例、重复不衰减、封顶、校验范围、推荐模式取到有效保底值和封顶值且 Limits 不低于 Requests、Operator 的 pod_spec 按有效保底值）、模块/助手/迁移/准入/Operator 包的测试；web 单元测试、类型检查、lint；浏览器里：应用三次后模块表里保底值不变、两个窗口的尺寸与提示、表单里的系数与有效保底值说明、封顶低于有效保底值和系数 2 被拒绝、推荐模式出的数是有效保底值。官网中英文新增“保底值、封顶值与保底系数”一节和两张图。
- **没验证的**：真实集群里准入（Kyverno）和 Operator 按有效保底值写 Pod；原有的“按声明请求量保底”（`floor_ratio`，基数是每个 Pod 的请求值，只用于预测模式）在每次应用后仍会跟着请求值变，它本来就是相对现在运行值的保底，没有改；MySQL / PostgreSQL。

## 第四十九次：集群区分、实际覆盖说明、历史曲线、口径与频繁扩缩容、副本计算说明、首页

只在 SQLite 演示数据、假 Prometheus 和浏览器（中英文）里验证；真实集群没有跑。升级要 `--migration`：去掉模块名单独唯一的索引（改为集群+名称唯一），规则结果表加 `replicas_plan`，新系统参数 `analysis.replica_scale_in_tolerance_percent`（默认 10）。

- **同名模块分集群**：模块名只要求在自己的集群里唯一（`idx_module_cluster_name`；旧库的 `idx_forecast_module_name` 由升级去掉）。Operator 的决策和上报按“名称 + 它所在的集群”取模块（`ByNameIn`）；库存上报、复制来源、助手的工具同样（助手遇到同名要写 cluster/name）。模块列表、资源大盘、历史数据和各记录页（扩缩容记录、准入、降级、推荐、评估、推荐模式的评估/运行/效果）多出“所属集群”筛选，后端 `cluster` 参数，选了集群就只剩它的模块；多于一个集群时模块写成“名称 · 集群”。
- **实际覆盖**：只加“?”说明（来源是推荐评估记录；已覆盖 ÷ 评估次数；CPU 用全部 Pod 的 P99 ÷（推荐 CPU × 副本数），内存用单 Pod 峰值 ÷ 上限），计算没改。
- **历史趋势图**：四条推荐线按口径各有宽度、透明度、线型和层次（MAX 最宽最淡在下，P90 最细在上），数值相同时嵌套可见；图例和提示用同一套样式。
- **口径**：副本数公式以前把 P90、P95、P99 三项都写进公式（只算所选的，但文字像取最大），Limits 保护还永远用 P99。现在所选口径只用它自己的使用量和峰值，公式只写参与的那一项；MAX 才取三者最大。
- **频繁扩缩容**：副本数在 1 与 2 之间的边界上没有任何缓冲，使用量小幅波动就来回切；冷却默认是 0（没设置就不等）。缩容加了容差（缩到 N 个要求需求不超过 N×(1−10%)），扩容立即；决策说明在没设置缩容冷却时提醒。没有真实数据，不能断定他们的那几条记录就是这个原因，只能说这是代码里确实存在的两个缺口。
- **决策说明**：卡片里的公式不再截断；新增“副本数是怎么算出来的”（口径、当前→需求→决策三个数、每个资源的公式和数值、原因、影响决策的配置），规则结果保存 `replicas_plan`。
- **首页**：列表改为“近期扩缩容模块”（只来自已执行的 operator 记录，每个模块一行，含集群）；“需要关注”保留为卡片，写明判断依据，点开看是哪些模块和原因。
- **没验证的**：真实集群里 Operator 对同名模块的取用；MySQL/PostgreSQL 上索引的升级（SQLite 与单测验证了）；用户那几条频繁扩缩容记录的真实原因。

## 2026-12-28 大盘、用户名、决策说明与模块 Metrics

- 资源大盘沿用 1、7、30 天和浏览器本地单机月费。每个模块按扩容增加、缩容减少的 Pod 数分别折算。单 Pod 折合节点数取其 CPU 和内存 Requests 占所属集群平均单机可分配量的较大比例。金额等于变动 Pod 数 × 该比例 × 单机月费 × 天数 ÷ 30。按整周期估算，未对每次变动按剩余时长计费，不能用来确认账单节省。单价、容量或请求不足时不把未知金额算成零。P9 成本闭环继续暂缓。
- 集群大盘分开显示无需模板的注册集群上报和依赖模板的 Prometheus 现查。GET /api/v1/overprovision/impact 接受 days、cluster 和可选 summary=true，汇总模式跳过容器配置、节点趋势及模块明细。完整结果的 modules 增加 node_share_per_pod。近 24 小时按已应用且副本数发生变化的 Operator 记录计次，排除 HPA，另列 Pod 增减数。成功写入不代表 Pod Ready。
- 模块 Metrics 增加 cluster，保留 module。kube_res_foresight_scaling_actions_24h 是滚动 24 小时的 Gauge，按 action 和 result 细分，ScaleUp、ScaleDown 的 applied 无记录时也输出 0。Grafana 与 Helm 看板同步。按时间窗口流式读取，取消大盘的两万行截断和抓取时按模块分次查执行记录。用户列表批查活动会话。前端对大盘大对象采用浅响应，忽略过时响应，统一表格数字宽度，简化时间格式化。
- 本地创建和 LDAP 首登统一小写，查找兼容存量大小写。已有大小写重名的账号拒绝歧义登录，保留角色、审计和原始账号，需管理员核实归属。此次不自动合并或删除用户。
- 新推荐记录 rule_decision.resource_steps 存储当时的候选使用量、目标、需求与建议，随快照解释，CPU 和内存分列。历史无该字段时显示原公式。升级需运行现有 --upgrade 显式迁移，更新表结构与菜单接口授权。
- 推荐模式默认统计 7 天，模块可覆盖。analysis.rec_sustain_minutes 默认 30 分钟，范围 0～720，模块 0 跟随系统，系统 0 关闭。窗口小于两倍采样间隔中位数时沿用原始点。每个点取左开右闭窗口的算术平均，再用最近秩法取百分位。没有按涨幅触发的阈值。副本按所选口径的平滑总量除以单 Pod Requests 与目标利用率的乘积，Limits 保护按同口径原始总量除以单 Pod Limits 与保护比例的乘积，两者取大并向上取整。P95 默认目标 85%，保护比例默认 90%，模块可覆盖。预测算法 hist_percentile 的指数权重另算，默认半衰期 24 小时。
- 合成验证每分钟一个点，60 分钟内前 55 分钟为 1，末 5 分钟为 4。平滑前后 P95 分别为 4 和 1.2。Requests 为 2、Limits 为 8 时，平滑后需要 1 个副本，关闭平滑为 3 个。Limits 改为 3 后原始 P95 保护使平滑方案需要 2 个。相同末尾突发放进 7 天窗口，原始 P99 仍为 1。未改变平滑、选取口径或执行保护。
- 本地通过 Go 包测试、前端 187 项单测、类型检查、生产构建与技能同步检查。覆盖异步节点快照、同名模块、不同方向、大小写冲突、历史窗口边界。未做真实集群、真实 LDAP、MySQL、PostgreSQL、Grafana 联调、浏览器验收或全站性能压测。

### 2026-12-28 推荐模式三路副本保护

- 新增每分钟任务 forecast.replica_guard。长期统计口径和采样预算不变，短期与紧急计算共用高精度序列。合成比较副本需求，保留原控制边界和唯一执行端。资源大盘、规则详情和推荐快照分开展示长期依据、短期需求及保护状态。
- 运行前需显式 --upgrade 并同步升级 Operator 与 Web。默认关闭，允许模块覆盖与旁路试算。参数、失效回退和上线条件见[三路副本计算](recommendation-replica-protection.md)。
- 本地通过 Go 全量测试、前端 187 项测试、vue-tsc 和生产构建。SQLite 与模拟数据覆盖试算不改变目标、长期 4 与短期 6 合成后长期复算仍为 6、证据过期、缺点、回落、配置切换和 Operator 缓存期限。未进行真实 Prometheus 负载回放、真实集群扩缩容或 MySQL/PostgreSQL 迁移验证。
- 模块编辑的副本保护标题和各字段已补中英文问号提示，以长期建议 4 个、保护需求 6 个说明旁路试算与参与推荐的区别。通过 vue-tsc 与组件 ESLint，未做浏览器验收。
- 副本保护表单改用扩容后单副本内存是否下降来引导选择。补齐采样、目标、紧急阈值和回落的示例，修正系统参数说明，限制采样间隔为后端支持的四个值。前端 187 项测试、类型检查、静态检查与 TestSeededWordsHaveChinese 通过，未做浏览器验收。

### 2026-12-28 资源分析页面拆分与 Operator 仅上报

- 资源大盘保留模块列表和分析入口。集群大盘按周期展示主机、可分配资源和扩缩容统计。新增“资源变化与预估费用”菜单，独立筛选周期和集群，按模块展示副本、净释放资源和双向预估费用。采用现有 Operator 成功执行记录，未计入外部 HPA 操作。升级执行 `--upgrade`，原资源大盘角色一次性继承拆出的页面。
- 模块资源分析单独读取作业结果和已发布版本的回执，显示长期原始值与采用值、短窗确认、紧急阈值、合成依据和不可用原因。新增只读单次试算。使用说明见[副本计算与控制权](recommendation-replica-protection.md)。
- Operator 增加 `--report-only=true`，默认关闭。仅上报跳过整个工作负载写入控制器，保留原采集开关。Helm 的 `reportOnly: true` 同步去掉工作负载写权限。独立部署需另行收紧自管 RBAC。
- 前端 187 项测试、类型检查、静态检查和生产构建通过。本地通过 Go 全量测试，覆盖角色迁移、一次性试算隔离、原始和平滑用量及跳过控制器。用 Go 模板对两种开关值检查部署参数与授权分支，辅助函数用占位实现。未运行完整 Helm 渲染、浏览器交互测试或真实 HPA 交接。

### 2026-12-28 长短期推荐计算分离

- 以 .claude/skills 为准核对 .agents/skills，检查时已同步。新增系统参数 analysis.guard_profile，沿用模块 JSON 覆盖机制和原有两个计算任务。计算配置在调度、合成和 Operator 取数时统一解析。显式长期模式跳过短期查询，双 MAX 排除紧急阈值，附加紧急保护时复用短期采样。运行方式独立控制关闭、旁路试算和正式参与。取值与升级兼容见[推荐模式说明](recommendation-replica-protection.md)。
- 对工作区根目录旧 SQLite 只读检查，在隔离副本中调用现有 Upgrade 两次。完整性检查通过，保留 4 个模块，保护采样唯一索引为 module_id 与 at，三类调度定义无重复。原库未升级。部署时按原流程显式执行 --upgrade。
- Go 全量测试、前端 187 项测试、静态检查、类型检查和生产构建通过。模块新增、编辑、读取和非法组合校验，以及切换计算方式后 Operator 拒绝旧目标的 API 测试通过。未对真实集群、真实负载及 MySQL/PostgreSQL 实例验证。

### 2026-12-28 模块分析与资源变化页面调整

- 模块资源分析移除单独的副本依据大卡片，原有两张调整表根据保护设置显示短期均值及连续采样。所选长期口径参与页面试算，已发布目标独立展示。单 Pod 近期用量按采样副本数折算，短期保护不改写 Pod 规格。
- 资源变化与预估费用固定筛选、汇总和表头，全部模块使用表内虚拟滚动。保护指标可选仅 CPU 或 CPU 和内存。项目 skill 已同步更新，每次完成后按涉及的仓库主动提交。
- 前端 190 项测试、类型检查、静态检查和生产构建通过。Firefox 隔离组件测试使用模拟数据，费用页在 550 像素高容器内加载 100 行，页面未溢出，表内可滚动到末行，无分页控件。模拟模块的两张调整表列数一致，P95 试算由 4 提高到 7，切换 P99 后为 8，作业仍显示 P95 基础值 4。未接入真实 Prometheus 或 Kubernetes 验证。

### 2026-12-28 资源大盘窗口与任务中心可见性

已完成。资源大盘呈现模块生效的副本计算方式及窗口，两张调整表保留窗口列并解释缺数原因。任务中心合并内置目录、调度定义，区分待升级、停用和已启用。任务记录筛选同时包含尚未执行的任务类型，不生成虚假记录。未改变计算、调度频率或副本写入权限。

验证通过 Go 全量测试、前端 191 项测试、类型检查和生产构建。Firefox 模拟数据核对短期关闭时两张表仍显示 5、15、30 分钟列。未连接真实集群，未升级现有数据库。

### 2026-12-29 模块分析 Dashboard 的独立短期观测

已完成。列表移除保护配置及对应查询，筛选按集群、命名空间、工作负载联动。分析 Dashboard 独立查询模块的 Prometheus 指标，按窗口展示 CPU 和内存均值。无长期建议的指标也可查看。模块管理推荐模式提供短期保护指标选择，继承系统设置时展示实际选项。保护调度、发布及副本控制权不变。

验证通过 Go 全量测试、前端 192 项测试、类型检查、生产构建和技能同步检查。模拟 Prometheus 验证仅长期、模块停用、保护关闭、无上报时的窗口均值、零值和副本数变化。Firefox 模拟验证两张调整表显示真实测试值、无长期建议的内存均值、长期模式下的保护指标入口。未连接真实 Prometheus 或 Kubernetes 集群。

### 2026-12-29 历史趋势的用量、配置和推荐曲线

已完成。推荐模式不再读取旧算法预测或显示旧预测提示。历史趋势优先列出 CPU 和内存用量，过滤停用、无映射、Requests 和 Limits 配置项。保留 OOM 次数等其他观测指标，各自按原单位展示。

历史趋势请求 `GET /api/v1/modules/{id}/compare?metric=...&config=true` 时，CPU 和内存附带模块对应的 Prometheus Requests 和 Limits 历史。可选字段 `requests` 和 `limits` 分别包含 `per`、`series` 或查询错误。按所选指标口径换算配置和推荐，推荐总量优先使用当轮实际副本数，缺失时只接受时间相近且不晚于该轮的 Prometheus 副本样本。没有 Requests 指标时可展示历史作业记录的 Requests。缺失的 Limits 或推荐值不按当前值回填。

P90、P95、P99、MAX 的资源和副本推荐从推荐历史读取，默认同时显示。图例标注每条曲线在时段内最后一个有效值，悬停核对同一时刻。没有修改推荐算法、任务调度或执行行为。

验证通过 Go 全量测试、前端 194 项测试、类型检查与生产构建。Firefox 使用模拟内存数据验证 ECharts 实际绘制 12 条曲线，包含两个实测值、两条配置线、四条资源推荐和四条副本推荐。未接入用户所在集群和真实 Prometheus。

### 2026-12-29 模块分析副本依据与窗口上限

已完成。调整副本表按资源展示单 Pod 请求量、需求及相对分析基准的差额。综合目标取各项需求最大值后应用模块约束，单步试算只在步长确实限制调整且基准一致时展示。基准取数逻辑不变，增加近期 Prometheus 副本读数及时间，修复存储回退的采样时间。分开展示作业基准、发布目标和执行回执。配置表按所选口径和总量或单 Pod 基准计算调整。

验证通过 Go 全量测试和前端 196 项测试。Firefox 模拟验证基准 8、目标 5、步长 1 时显示 8 − 1 = 7，最新指标 5 或期望与就绪不符时隐藏试算。验证切换百分位和窗口上限占比。未核验现场工作负载，未更改调度或执行逻辑。

### 2026-12-29 推荐模式跨组件数值核对（已实现）

模块分析按作业推荐周期独立取样，复用规则计算的资源边界和样本不足保护。近期观测与保护任务共用窗口统计，按作业总量解释需求。缓存随工作负载基准更新。作业去重考虑步长试算结果。平台下发和分析共用快照资源换算与保护有效期检查，Operator 和分析共用单次调整公式。调整后的摘要、计算依据和快照说明见 [推荐副本保护](recommendation-replica-protection.md)。

用 SQLite、模拟 Prometheus 与控制器计划函数核验基准 8、目标 5、步长 1 得到 7，步长改 2 后得到 6。覆盖四种口径、历史不足、资源下限、短期保护把 4 提至 6、窗口均值与快照目标。Go 全量测试、前端 197 项测试和 Vite 生产构建通过，提交检查无错误，保留 13 条已有警告。Firefox 模拟验证试算目标与发布目标不同时隐藏单步，展示快照资源和回执状态。未连接真实 Prometheus 或 Kubernetes，未执行真实扩缩容。

### 2026-12-29 短期窗口参与缩容下限，额外等待可关闭（已实现）

启用短期保护并参与推荐时，需求不高于当前副本数的有效窗口直接提供缩容下限。需求超过当前副本数时仍需连续确认，确认前禁止缩容。原有就绪、异常、紧急保护、步长和冷却约束保留。系统参数和模块编辑支持 0～240 分钟，0 表示无额外等待，模块清空后跟随系统。显式升级仅重置可识别的未编辑旧默认值，识别条件见[推荐副本保护](recommendation-replica-protection.md)。分析页面展示生效下限和等待设置。

使用模拟 Prometheus 和 SQLite 验证持续高负载保持副本，回落后根据滑动窗口逐步降低下限。长期目标为 4，短期需要 7 时作业发布 7，短期低于 4 时发布 4。验证非零稳定期、双资源取大、参数边界、旧默认升级和用户设置保留。Go 全量测试和前端 198 项测试通过，提交检查有 13 条已有警告、无错误。Firefox 模拟验证额外稳定期字段、缩容无额外等待和短期下限 7。未连接生产数据库、真实 Prometheus 或 Kubernetes。

### 2026-12-29 历史趋势重合推荐线识别（已实现）

历史趋势按左右轴实际像素位置查找鼠标附近的推荐阶梯线。悬停提示按时刻列出重合线的名称、线型、颜色和值，高亮对应图例。点击固定，按 Esc 或点击关闭按钮解除。切换曲线、缩放或调整尺寸时清除旧提示。保留原始数据、坐标和实测点详情。

前端 201 项测试通过。Firefox 模拟验证 CPU 推荐值同为 24 核、推荐副本同为 5 时各显示四条，隐藏一条后剩余三条，重新开启后恢复。核验点击固定、移开鼠标、Esc、缩放、切回实测提示及双轴同位置显示八条。未接入现场历史数据。

### 2026-12-29 控制台主题与可观测大盘（已实现）

在 Naive UI 主题和已有样式层统一中性色、细边框、焦点提示、数字对齐与字号。调整首页、集群指标、资源分析、资源变化和历史趋势的面板层次，保留既有导航、权限和扩缩容逻辑。资源列表按筛选结果统计模块、已启用模块、命名空间与工作负载，按集群区分命名空间，工作负载另按类型和名称去重。单条用量曲线显示所选时段的最后有效值与采样峰值，忽略缺失点和参考线。统计来自已加载数据，不增加接口请求。

前端 203 项测试通过，覆盖跨集群与同名工作负载去重、缺失样本、零值和乱序时间。Vite 生产构建和类型检查通过，提交检查保留 13 条已有警告。Firefox 隔离环境用中英文模拟数据检查浅色、深色、360px 和 1000px 容器的指标卡、表格及资源图表，复测历史趋势重合曲线、固定、取消与缩放。未连接生产服务，未逐页验证全部权限和用户自定义主题组合。

### 2026-12-29 资源分析、运行详情与短期任务展示（已实现）

扩缩容记录的模块名称去掉集群后缀，当前和期望数值不再自动复制。资源大盘移除匹配统计和搜索区问 AI，搜索与 AI 建议可折叠。历史趋势宽屏右侧分组列出各曲线末值，窄屏移至下方。规格保持移入悬停提示。单模块保留 CPU 和内存的 Requests、Limits，使用率和综合目标可查看各分位数的计算依据。运行详情分开显示运行策略、最近动作与结果、资源生效值和计算来源。

任务中心分列展示任务标签和类型，根据任务列表返回的系统配置展示短期窗口及运行方式。未改变调度、推荐和执行逻辑。本地 SQLite 原库只有 4 个 forecast 任务，缺少 forecast.rule 和 forecast.replica_guard。对原库副本执行升级后确认长期每 10 分钟、短期每分钟，均启用。短期保护默认关闭，模块可覆盖。同一短期作业计算默认 5、15、30 分钟均值，首个窗口可改为 3 分钟。原库未执行升级。

验证通过 Go 全量测试、前端 203 项测试、类型检查、Vite 生产构建和技能同步检查。Firefox 隔离环境使用模拟数据检查宽屏和 360px 历史趋势重合线的悬停、固定、隐藏、缩放，检查使用率、综合目标提示、快照及运行详情资源分列。未连接生产数据库、真实 Prometheus 或集群验证作业执行。

### 2026-12-29 资源大盘 AI 建议单位与排版（已实现）

默认资源建议任务统一请求表格输出，保留工具原值、自定义任务和审计。资源大盘对可识别的历史表格和新报告按当前 Requests / Limits、P95 使用量和推荐 Requests / Limits 分行，CPU 显示核或 mCPU，内存按二进制单位显示，原值可悬停查看。报告时间按 UTC+8 展示。无法识别的资源格式保留原文，不改已保存的报告或扩缩容计算。

助手和 API 包测试、前端 205 项测试、类型检查和生产构建通过。Firefox 使用截图数据复测了 AI 建议展开、单位、原值提示与时间转换，检查 360px 暗色布局下表格在卡片内滚动。未连接真实模型验证输出格式。

### 2026-12-29 推荐依据、连续采样和大盘列表（已实现）

需求优先读取有效推荐版本，运行详情和快照共用副本依据展示，独立试算单独标识。历史执行解释保留当时版本。配置表项目及图标同排，均值说明移入提示，连续采样独立于保护开关。集群大盘改为平台汇总和模块列表，首页顶部保持单行。资源变化页搜索可折叠，与集群大盘复用标准列表、分页及列设置，在已返回的模块集合中筛选和排序。任务定义和执行记录分列显示标签与类型，对象备注保留在执行结果详情。

Go 全量测试、前端 206 项测试、类型检查、生产构建和技能同步检查通过。Firefox 隔离验证覆盖连续采样、Requests 行标签、上限比例提示和搜索折叠。使用 100 个模拟模块检查两份列配置，测试中替换了列表外壳，未在真实账号验证列配置跨会话保存。未对接真实集群、Prometheus 或线上执行回执。

### 2026-12-29 紧凑推荐表、历史趋势与扩缩容阻止原因（已实现）

两张推荐表按容器宽度排版。分位列简写为 P90、P95、P99、MAX，副本数直接展示数字，CPU 使用核及毫核（m）。计算依据合并资源与口径，保留单 Pod 和总量标识。历史趋势降低最低高度，宽屏图例按约六分之一宽度排版，保留重合线识别和固定交互。

扩缩容列表调用 `GET /api/v1/scaling-decisions?changes_only=true`，计数和分页前排除动作为空或 None、当前和期望相同且结果为 observed 或 applied 的记录。保留实际变化、暂缓、冲突和错误，未传参的审计查询不变。Operator 将明确要求变更但被保护、恢复期或上下限挡回原副本数的情况上报为 held，冲突附带控制器信息。未改变写副本的判断和目标。已有记录未删除，历史缺失原因不推测。

Go 全量测试、前端 207 项测试与生产构建通过。Firefox 隔离环境使用模拟数据验证 380、640、880、941、960、1100、1500px 宽度下两张推荐表无横向溢出，模拟图标占位。验证 960px 历史图的 12 条曲线、重合识别、固定和缩放。未对真实集群、生产数据库或所有浏览器字体组合验证。

### 2026-12-29 推荐副本与暂缓缩容（已实现）

- 决策卡片读取参与推荐的保护采样期望副本数，保留长期计算时点的原始读数。展示长期、短期、紧急和暂缓下限的合成公式及快照中的触发依据。资源配置统一使用 Requests，保留吞吐量与网络请求语义。
- 平台返回保护前需求，Operator 按执行时副本数暂缓缩容，避免旧下限单独触发扩容。原始快照保持不变。接口与升级要求见 [副本保护](recommendation-replica-protection.md)。
- 验证通过 `go test -p 4 ./...`、前端 208 个单测、Vite 生产构建、技能同步检查。Firefox 模拟快照验证长期 2、保护下限 3 和内存 P90 取整过程。未访问线上快照，未对真实 Kubernetes 集群执行扩缩容。

### 2026-12-29 Pod 资源单位（已实现）

- Operator 在 Pod 模板变更和 Requests 超过 Limits 的说明中使用可读的内存单位。平台按资源类型格式化规格保持、固定公式及单 Pod 容量依据。仅转换显示文本，保留原始数值用于计算、比较、API、存储和 Kubernetes 写入。
- 前端统一准入记录、集群变更和推荐详情的规格单位，历史执行说明按字段转换原始字节数。CPU 使用毫核 m 或核，内存使用二进制单位并最多保留两位小数。示例为 800m 和 3.26 GiB（3498861554 字节）。
- Go 全量测试、前端 210 个单测、类型检查、生产构建和技能同步检查通过。测试覆盖新旧记录、保留原配置、精确写入和重复应用，使用模拟工作负载，未对真实集群执行变更。

### 2026-12-29 单 Pod 窗口、短期保护与执行记录（已实现）

- 单 Pod 表固定使用单 Pod 用量和配置。对预置 kube-state-metrics Limits 的简单 sum 查询，另查匹配 Pod 的容器上限之和再求 Pod 均值，避免滚动期间将就绪副本数当作求和的 Pod 数。额外查询失败时单 Pod 列留空。自定义表达式仍按指标配置的单 Pod 或总量口径读取。仅影响大盘观测。
- 计算项目使用“决定”标签。无有效保护需求时合并窗口提示。历史图填充剩余高度，查看总推荐值时展示单 Pod Requests 与该次副本数。保护下限来自 Operator 读取的工作负载期望副本数。暂缓原因随执行记录留存，决策说明展示选中回执。
- 快照详情支持 include_executions=false。沿用原扩缩容、准入列表及权限，按模块和版本区间分页，保留等副本数下发生的 Pod 配置写入。准入版本可查看覆盖该版本的快照。
- 验证通过 Go 全量测试、前端 212 项单测、生产构建、技能同步检查。模拟 Prometheus 验证单 Pod 3.02 与总计 9.06 分离，测试版本过滤与 103 条准入记录分页，Firefox 模拟历史曲线验证 24 核分解和重合线检查。未连接线上 Prometheus 或真实集群。
