# codeintel 字段级数据追溯（Field Trace）设计文档（v2.2 适配版）

**项目名称**：codeintel（module `github.com/schaepher/codeintel`）——Go 代码库智能索引系统
**能力**：字段级数据追溯（Field Trace）
**版本**：v2.2（由 go-cpg v1.0 设计文档适配，2026-08-13）
**状态**：适配完成，进入实现阶段
**变更说明**：原 go-cpg 设计（独立 CLI 工具 + SSA 构建器 + 自有 SQLite 存储 + 自有 CLI）整体适配为 codeintel 六边形架构下的**新增适配器**（IndexerPort 实现），复用现有 nodes/edges 存储、canonical ID、置信度与降级机制；接替 2026-08-13 已移除的 Joern 数据流适配器（docs/TD.md §12.7）。凡与 go-cpg 原设计冲突处，以本版为准。

---

## 目录

1. [项目背景与目标](#1-项目背景与目标)
2. [核心用户场景](#2-核心用户场景)
3. [总体架构](#3-总体架构)
4. [数据模型（节点/边/Canonical ID）](#4-数据模型节点边canonical-id)
5. [存储层：SQLite 设计](#5-存储层sqlite-设计)
6. [核心算法](#6-核心算法)
7. [外部依赖与摘要系统](#7-外部依赖与摘要系统)
8. [模块划分与目录结构](#8-模块划分与目录结构)
9. [性能与降级策略](#9-性能与降级策略)
10. [实现路线图](#10-实现路线图)
11. [测试策略](#11-测试策略)
12. [附录：决策记录](#12-附录决策记录)
13. [与 TD.md 的关系](#13-与-tdmd-的关系)
14. [实现补充记录（v2.3）](#14-实现补充记录v23)

15. [优化路线图（设计树决策 Q84–Q102，2026-08-14）](#15-优化路线图)
16. [未调用函数与孤立链分析（Q104–Q113，2026-08-14）](#16-未调用函数与孤立链分析)
17. [--since 标注推广与节点间路径查询（Q115–Q120，2026-08-14）](#17-since-标注推广与节点间路径查询)
18. [大仓模块间调用关系分析（Q121–Q128，2026-08-14）](#18-大仓模块间调用关系分析)
19. [路线调整（Q135，2026-08-15）](#19-路线调整)
20. [增量自动触发与性能基准（Q136–Q137，2026-08-15）](#20-增量自动触发与性能基准)
21. [P2：跨函数客户端、ServiceDesc、模块图前端（Q144–Q147，2026-08-15）](#21-p2-跨函数客户端-servicedesc-模块图前端)
22. [query table 表级数据流聚合（Q148，2026-08-15）](#22-query-table-表级数据流聚合)
23. [动态派发补 indirect_write 摘要（Q154，2026-08-16）](#23-动态派发补-indirect_write-摘要)
24. [value-trace 递归 CTE 按 (id, dir) 去重（Q155，2026-08-16）](#24-value-trace-递归-cte-按-去重)
25. [unused 大仓库性能：EXISTS 子查询 → 预聚合（go2o 实测，2026-08-16）](#25-unused-大仓库性能-exists-子查询-预聚合)
26. [通用接口摘要：动态 invoke 外部框架 ORM 映射（Q156，2026-08-16）](#26-通用接口摘要-动态-invoke-外部框架-orm-映射)
27. [间接写嵌套传播 + 调用点粒度 + value-trace 候选标注（Q157，2026-08-16）](#27-间接写嵌套传播-调用点粒度-value-trace-候选标注)
28. [gof 原生 SQL/ORM 映射 + pay_order 键关联贯通（Q158，2026-08-16）](#28-gof-原生-sql-orm-映射-pay_order-键关联贯通)
29. [ER 图外键语义过滤：丢弃主键互查噪音（Q159，2026-08-16）](#29-er-图外键语义过滤-丢弃主键互查噪音)
30. [全库关联单次查询：query relations --all + export relations（Q160，2026-08-16）](#30-全库关联单次查询-query-relations---all-export-relations)
31. [动态候选溯源：边级元数据 + value-trace 标注/过滤 + 摘要 origins（Q161，2026-08-16）](#31-动态候选溯源-边级元数据-value-trace-标注-过滤-摘要-origins)
32. [分析流程清单与内存检查（Q162，2026-08-17）](#32-分析流程清单与内存检查)
33. [摘要 origins 多字段遗漏 + value-trace 父容器越界修复（Q163，2026-08-17）](#33-摘要-origins-多字段遗漏-value-trace-父容器越界修复)
34. [构建管线进度日志与复杂度优化（Q164–Q171/Q174，2026-08-16/17）](#34-构建管线进度日志与复杂度优化)
35. [trace-backward --follow-indirect（Q172，2026-08-17）](#35-trace-backward---follow-indirect)
36. [XORM 支持（Q175，2026-08-17）](#36-xorm-支持)
37. [包级分析缓存（Q176，2026-08-17）](#37-包级分析缓存)
38. [relations 性能优化：内存图 BFS + 结果缓存 + CLI 过滤（Q177，2026-08-17）](#38-relations-性能优化-内存图-bfs-结果缓存-cli-过滤)
39. [go2o ER 键关联 21 条全量源码验证（2026-08-17）](#39-go2o-er-键关联-21-条全量源码验证)
40. [SelfContained 集成测试迁移为单元测试（2026-08-17）](#40-selfcontained-集成测试迁移为单元测试)
41. [relations 降噪体系（Q195–Q198，2026-08-18）](#41-relations-降噪体系)
42. [跨函数 write 精度链与缓存键版本化（Q199/Q200/Q202 系列，2026-08-18）](#42-跨函数-write-精度链与缓存键版本化)
43. [Query 回调闭包形态（Q201，2026-08-18）](#43-query-回调闭包形态)
44. [gof orm 字符串 where 形态（Q205 系列，2026-08-18）](#44-gof-orm-字符串-where-形态)
45. [ER 图前端交互与懒加载（Q203/Q204/Q209/Q210，2026-08-18）](#45-er-图前端交互与懒加载)
46. [可观测性（Q206/Q207，2026-08-18）](#46-可观测性)
47. [缓存语义修正与 write 跳数（Q208，2026-08-18）](#47-缓存语义修正与-write-跳数)
48. [参数节点统一与展示名恢复（Q178–Q180，2026-08-17）](#48-参数节点统一与展示名恢复)
49. [信息栏展示优化与收尾（Q184–Q193，2026-08-17）](#49-信息栏展示优化与收尾)
50. [待办事项与设计决策（Q211–Q216，2026-08-18）](#50-待办事项与设计决策)
51. [fk 类型：值流验证的真实键关联（Q218，2026-08-18）](#51-fk-类型值流验证的真实键关联)
52. [where 串解析、error 链阻断、用户连线规则（Q220，2026-08-19）](#52-where-串解析error-链阻断用户连线规则q2202026-08-19)
53. [构建期性能优化（Q221，2026-08-19）](#53-构建期性能优化q2212026-08-19)
54. [ORM 读路径 read→对象边缺失（Q222，2026-08-19）](#54-orm-读路径-read对象边缺失q2222026-08-19)
55. [闭包参数未落库与嵌套闭包丢失（Q223，2026-08-19）](#55-闭包参数未落库与嵌套闭包丢失q2232026-08-19)
56. [业务 id 同源双写识别（Q225，2026-08-19）](#56-业务-id-同源双写识别q2252026-08-19)
57. [ER 页面配置连线规则（Q226，2026-08-19）](#57-er-页面配置连线规则q2262026-08-19)
58. [全图画线开关不持久化（Q227，2026-08-19）](#58-全图画线开关不持久化q2272026-08-19)
59. [全量 relations 计算进度协议（Q228，2026-08-19）](#59-全量-relations-计算进度协议q2282026-08-19)
60. [ER 线点击聚焦（Q229，2026-08-19）](#60-er-线点击聚焦q2292026-08-19)
61. [ER 字段/表级 checkbox 控制连线（Q230，2026-08-19）](#61-er-字段表级-checkbox-控制连线q2302026-08-19)
62. [大文件拆分（Q231，2026-08-20）](#62-大文件拆分q2312026-08-20)
---

## 1. 项目背景与目标

### 1.1 动机

codeintel 已提供符号导航（SCIP）、调用图与影响分析（AST/go/packages）、Git 历史（TD.md），但缺少**字段级别的数据流向**能力：结构体字段的读取、修改、传递是代码审查、重构与故障排查的核心需求，跨函数追踪字段来源（产生点）与去向（使用点）正是当前缺失的一环。

此前数据流方案为 Joern（joern-parse gosrc2cpg + joern-slice），**已于 2026-08-13 移除**：外部 CLI 依赖重、仅产出方法内 REACHING_DEF（跨方法参数流无法覆盖）、验证仓库 全量耗时 8-10 分钟。本设计以纯 Go 实现（`go/ssa` + `go/pointer`，x/tools 已在依赖中）接替，与 codeintel 现有技术栈一致，无新增第三方依赖。

### 1.2 目标

- **核心能力**：
  ① 给定任意函数，列出其直接/间接读取和编辑的所有结构体字段（全路径 `a.b.c`，类型限定）；
  ② 给定任意字段，反向追溯其所有产生点（赋值来源），正向追溯其返回后所有使用点（消费位置）。
- **v1 非目标**：不提供漏洞扫描、安全规则匹配、污点传播、反射分析；channel 元素收发不追踪（map/slice/array 元素追踪见 §14.11）。
- **v2 计划**：增量更新、map/slice 等复合类型元素追踪（MCP serve 已取消
  ——AI 代理直接使用 CLI 查询命令，§19）。

### 1.3 适用规模

- 目标代码库：**10 万～50 万行 Go 代码**（中型项目，约 200～500 个包）。
- 分析入口：**单个 Go Module**（含 `go.mod`）；`go.work` 场景下报错并提示用户进入具体模块目录（与现状一致）。
- 与现有能力的关系：字段追溯是**独立分析维度**（`tool_source="ssa"`），与 SCIP 符号/AST 调用/Git 历史**视角互补、共存**（TD.md 5.3）。

---

## 2. 核心用户场景

| 场景 ID | 用户动作 | 期望结果 |
| :--- | :--- | :--- |
| S1 | `codeintel query fields --func symbol:go:github.com/x/payment:(Service).Process` | 列出该函数直接/间接读写的所有字段，按 `direct_read` / `direct_write` / `indirect_write` 分组，显示类型路径、实例路径、行号、代码片段。 |
| S2 | `codeintel query trace-backward --field github.com/x/payment.Request.Amount --func symbol:go:github.com/x/payment:(Service).Process` | 追溯该字段在 `Process` 函数中的来源（产生点），输出树形路径（缩进 + 边类型 + 节点名 + 行号）。 |
| S3 | `codeintel query trace-forward --field github.com/x/payment.Request.Amount --func symbol:go:github.com/x/payment:(Service).Process` | 以字段对象/引用为追踪目标，追溯该字段在 `Process` 返回后（调用方）的后续读写，输出调用链缩进树。 |
| S4 | `codeintel export --out=analysis.json` | 生成双层索引 JSON（函数→字段，字段→函数），用于 IDE 或脚本二次分析。 |
| S5 | ~~交互式 shell~~（**取消**） | 交互入口 = AI 代理直接使用 CLI 查询命令（MCP serve 已取消，§19）。 |

---

## 3. 总体架构

字段追溯实现为六边形架构中的**新增适配器**，挂载到 orchestrator 并行管道，与现有适配器共享存储与查询层：

```
┌───────────────────────────────────────────────────────────────────┐
│                          codeintel CLI                            │
│            init（全量构建）/ serve / query / export / clean        │
└───────────────────────────────┬───────────────────────────────────┘
                                ▼
┌───────────────────────────────────────────────────────────────────┐
│              Orchestrator（并行适配器管道，TD.md 5.2）              │
│   ┌─────────────┐ ┌─────────────┐ ┌─────────────┐ ┌─────────────┐ │
│   │ SCIP 适配器 │ │ AST 适配器   │ │ Git 适配器   │ │ SSA 适配器   │◀┼── 本次新增
│   │ 符号 conf1.0│ │ 调用 conf0.8│ │ 历史 conf1.0│ │ 字段追溯     │ │
│   └─────────────┘ └─────────────┘ └─────────────┘ └──────┬──────┘ │
└──────────────────────────────────────────────────────────┼────────┘
                                                           ▼
┌───────────────────────────────────────────────────────────────────┐
│                       Canonicalizer + SQLite                      │
│   nodes / edges / function_field_summary（新增）/ build_metadata   │
└───────────────────────────────┬───────────────────────────────────┘
                                ▼
┌───────────────────────────────────────────────────────────────────┐
│              Query（internal/cli + sqlite.Repo 递归 CTE）           │
│   fields / trace-backward / trace-forward / export                │
└───────────────────────────────────────────────────────────────────┘
```

**SSA 适配器内部流程**：
1. `go/packages` 加载 workspace（复用现有 AST 适配器的加载模式，`--skip-tests` 语义一致）。
2. `go/ssa` + `ssautil` 构建完整 SSA IR（Program/Packages/Functions），保留源映射（行号、文件路径）。
3. 遍历 SSA 指令提取 `Field` / `FieldAddr` / `Store`，生成 `field_access` 节点与 `data_flows_to` 边。
4. 轻量别名分析（§14.8，Q80）：过程内 may 传播 + 跨函数参数/返回直通，生成 `alias` 边与间接写排除集。
5. 跨过程 `argument` / `returns` 边、间接写分析与 `indirect_write` 边。
6. 内置/用户摘要应用（外部函数），生成虚拟字段节点。
7. 预计算 `function_field_summary` 表。
8. 流式 emit `Item{Node, Fact}`，由 orchestrator 分批（1000 条/事务）写入 SQLite。

失败时由 orchestrator 标记降级（degraded），不影响其他适配器数据（TD.md 9.2）。

---

## 4. 数据模型（节点/边/Canonical ID）

### 4.1 节点（Node）

复用现有 `nodes` 表（`id TEXT PRIMARY KEY` = Canonical ID，`kind`、`name`、`file_path`、`line_start/end`、`properties JSON`）。v2.2 新增节点类型：

| `kind` 值 | 说明 | 关键属性（properties JSON） |
| :--- | :--- | :--- |
| `field_access` | 结构体字段访问（实例槽） | `full_path`（类型限定路径，如 `github.com/x/payment.Request.Amount`）、`instance_path`（如 `req.Amount`）、`access_kind`（`read`/`write`）、`type_string`、`code_snippet`、`func_id`（所属函数 canonical id）、`is_external` |
| `ssa_value` | 所有 SSA 值（参数、接收者、局部、全局、字面量、Phi、Alloc、Call 返回值等） | `origin_kind`（`param`/`local`/`receiver`/`global`/`literal`/`phi`/`alloc`/`call_result` 等）、`ssa_op`、`type_string`、`func_id` |
| `external_summary` | 外部库摘要函数 | `summary_json`（声明读/写字段模式） |
| `parameter` | 函数/方法签名参数（含接收者） | `type_string`、`index`（接收者为 -1）、`receiver`、`func_id` |
| `result` | 函数/方法返回值（多返回按索引） | `type_string`、`index`、`func_id` |

**不新增、复用现有**：`FILE` / `PACKAGE` / `FUNCTION` / `METHOD` / `STRUCT`（原设计的 `TYPE` 由 struct 承担，字段列表已由 AST 适配器写入 `properties.fields`）。

**废弃原设计节点**：
- `CALL_SITE` → 调用点信息并入 `calls` 边 metadata（调用类型、行号、可能目标列表），不建独立节点。
- `TYPE` → 由现有 struct 节点承担。

**Canonical ID 规则（新增决策 Q68）**：
- 函数作用域内的实例节点（`field_access` / `ssa_value`）：`symbol:go:<import_path>:<func_name>#<slot>`
  - `field_access` 的 slot = 实例路径（如 `req.Amount`）
  - `ssa_value` 的 slot = SSA 名（如 `t0`）；展示名用 `instancePath` 还原源码变量链（Q73 补充）
  - `parameter` 的 slot = `param.<name>`（接收者 `param.recv.<name>` 防重名）
  - `result` 的 slot = `result`（多返回 `result.<idx>`）
  - `func_name` 与函数节点一致（方法统一 `(T).method`，值/指针接收者不区分）
  - 例：`symbol:go:github.com/x/payment:(Service).Process#req.Amount`
- `external_summary`：`symbol:go:<import_path>:<func_name>`（外部函数不建 FUNCTION 节点，同格式不同 kind，无冲突）。
- 实例节点在 `properties.func_id` 冗余记录所属函数 canonical id，查询定位用（替代原 `FUNCTION_CONTAINS` 边）。

**字段访问节点**：每个 SSA `Field` / `FieldAddr` 指令生成一个 `field_access` 节点；`access_kind` 根据指令性质确定（见 6.1）。同一源码位置的复合读写（如 `x.a = x.a + 1`）生成两个独立节点，分别标记 `read` 和 `write`。

### 4.2 边（Edge）

复用现有 `edges` 表（`source_id`/`target_id` TEXT、`kind`、`tool_source`、`confidence`、`metadata JSON`）。v2.2 新增边类型：

| `kind` 值 | 方向 | 含义 | 置信度 |
| :--- | :--- | :--- | :--- |
| `data_flows_to` | 定义 → 使用 | SSA Def-Use 链（直接值传递，含 extract 拆解）。**复用现有 kind**，`tool_source="ssa"` 与 Joern 时代的 conf 0.7 语义区分 | 1.0 |
| `argument` | 实参节点 → 形参节点 | 调用点实参 → 被调函数形参（跨过程） | 1.0 |
| `returns` | 被调函数返回值 → 调用点接收变量 | 跨函数返回赋值；多返回值返回 tuple `ssa_value`，extract 经 `data_flows_to` 拆解 | 1.0 |
| `alias` | 源变量 → 目标变量 | 指针分析结果（`property='may_alias'`），仅存储参与字段访问的变量 | 0.8 |
| `indirect_write` | 调用者函数 → 被调函数/虚拟字段节点 | 调用者通过被调函数间接修改字段；项目内函数指向被调函数，外部摘要指向虚拟字段节点 | 1.0 |
| `phi_operand` | Phi 节点 → 前驱值 | SSA Phi 的每个分支输入 | 1.0 |
| `summary_io` | 外部摘要函数 → 字段路径 | 声明该函数读/写某字段（摘要传播用） | 0.8 |
| `has_param` | 函数 → 签名参数节点 | 参数/返回在图内展开（接收者含在内） | 1.0 |
| `has_result` | 函数 → 返回值节点 | 同上 | 1.0 |

**复用现有、不新增**：
- `calls`：SSA 解析出的调用关系并入现有 calls 边（调用类型 `static`/`interface`/`function_value`/`closure`/`goroutine`/`defer` 标注于 metadata；动态调用可为多条可能目标边）。
- `FUNCTION_CONTAINS` **不实现**：节点 `properties.func_id` 直接关联所属函数，查询无需包含边。
- `FIELD_CONTAINS` **不实现**：struct 字段列表已由 AST 适配器写入 `properties.fields`（TD.md 12.4）。

**同义边合并**：SSA 适配器与 AST 适配器都产出 `calls` 边时，按现有 UNIQUE(source, target, kind) 保留最高置信度（TD.md 5.3）；SSA 的 `data_flows_to` 与 AST 的 `uses`/`passes_to` 是不同维度，共存不视为冲突。

---

## 5. 存储层：SQLite 设计

### 5.1 数据库与驱动

- 数据库：`.codeintel/codeintel.db`（现有，`--repo` 定位）。
- 驱动：`github.com/mattn/go-sqlite3`（现有；不引入 modernc.org/sqlite）。
- 已启用：WAL、外键、`_busy_timeout`（db.go 直连参数）。
- 全量构建语义与现状一致：`codeintel init` 清库重建（无 `--rebuild` 开关）。

### 5.2 表定义

现有 `nodes` / `edges` / `build_metadata` 表不动。新增：

```sql
-- 函数字段摘要表（构建时预计算，加速 S1 查询）
CREATE TABLE function_field_summary (
    function_id TEXT NOT NULL,       -- nodes.id（函数 canonical id）
    access_kind TEXT CHECK(access_kind IN ('direct_read','direct_write','indirect_write')),
    field_path TEXT NOT NULL,        -- 类型限定路径（同 field_access.full_path）
    instance_path TEXT,              -- 冗余列：加速 S1 输出（对齐原设计 6.2）
    line_start INTEGER,
    code_snippet TEXT,
    FOREIGN KEY(function_id) REFERENCES nodes(id) ON DELETE CASCADE
);
CREATE INDEX idx_summary_func_access ON function_field_summary(function_id, access_kind);
CREATE INDEX idx_summary_field ON function_field_summary(field_path);

-- 表达式索引：full_path / func_id 存于 properties JSON，为 S2/S3 起点定位建索引
CREATE INDEX idx_nodes_field_path ON nodes(json_extract(properties, '$.full_path'));
CREATE INDEX idx_nodes_func_id ON nodes(json_extract(properties, '$.func_id'));
```

**Schema 版本管理**：`PRAGMA user_version` 当前 4（1→2 摘要表；2→3 summary_origins；3→4 relation_candidates + 边复合索引 + counts 列）。无自动迁移（TD.md 10.2），版本不匹配时报错提示 `codeintel clean` 重建。

### 5.3 并发与事务

- 构建阶段批量插入（1000 条/事务），单写者——现有 orchestrator 机制不变。
- 查询阶段只读，递归 CTE 带深度限制。

---

## 6. 核心算法

### 6.1 SSA 指令到 FIELD_ACCESS 映射规则

构建器遍历 SSA 指令，按下述规则生成 `field_access` 节点和 `data_flows_to` 边（**与原 go-cpg 设计一致，保留**）：

| SSA 指令 | 生成节点 | access_kind | 边连接 |
| :--- | :--- | :--- | :--- |
| `FieldAddr`（取字段地址） | `field_access` 节点 | `write`（通常用于后续 Store） | `data_flows_to` 从基地址 `ssa_value` 连到该字段节点 |
| `Field`（读字段） | `field_access` 节点 | `read` | `data_flows_to` 从字段节点连到指令结果 `ssa_value` |
| `Store`（写入） | 不新建节点 | 若目标为已有 `field_access`（FieldAddr 生成）确保 `access_kind='write'`；目标非字段访问则忽略 | `data_flows_to` 从写入值 `ssa_value` 连到目标字段节点 |
| 复合读写（如 `x.a = x.a + 1`） | `Field` 与 `FieldAddr` 各生成一个节点 | `read` 和 `write` | 分别对应上述边 |

**实现注（2026-08-13，x/tools v0.26）**：当前 go/ssa 表示中字段读也经 `FieldAddr` 取址 + `UnOp(MUL)` 解引用（`Field` 指令仅出现在非可寻址值，如调用结果）。读写按 `FieldAddr` 的**使用方式**判定（被 `Store` 使用→write；被 `UnOp(MUL)` 解引用→read；两者同时→复合读写两个节点），与表中三指令映射等价。

- `full_path` 生成：基于 SSA 值/表达式的**静态类型**解析类型声明包路径和类型名，拼接字段链（如 `pkg.Request.Amount`）。嵌套字段递归解析中间结构体类型。静态类型解析失败时回退源码字面量路径并记录警告。
- `instance_path` 生成：基于源码变量名和字段链（如 `req.Amount`，或 `a.b.c`）。全局变量的 `full_path` 与 `instance_path` 均为 `pkg.VarName`。
- 嵌入字段：`full_path` 始终使用**声明字段的结构体类型路径**；`instance_path` 保留源码访问形式。
- 类型别名：`go/types.Unalias` 解析为原始类型后生成路径。
- 未导出字段：与导出字段同等对待。
- 生成代码：识别 `// Code generated ... DO NOT EDIT.` 标记，`properties.generated=true`，默认仍分析。

### 6.2 函数 → 字段读取/编辑（场景 S1）

**输入**：函数 canonical id（`--func`）。  
**输出**：按 `direct_read`、`direct_write`、`indirect_write` 分组的字段列表。

**实现**：直接查询构建期预计算的 `function_field_summary`，无需动态遍历调用图。查询步骤：

1. `function_field_summary WHERE function_id = ?`。
2. `access_kind` 映射为输出分组。
3. 冗余列（`instance_path`/`line_start`/`code_snippet`）直接输出，无需二次 join。

**间接写范围**：任意深度调用链——从调用者函数出发沿调用图可达的所有被调函数，若其内部存在 `write` 的字段访问节点，且该字段通过指针别名与调用者作用域内变量关联，标记为间接写。构建时预计算并写入摘要表。

**输出格式**（CLI 表格，对齐 Q18）：`GROUP / TYPE_PATH / INSTANCE_PATH / LINE / CODE`。

### 6.3 字段 → 产生点追溯（反向，场景 S2）

**输入**：字段全路径（`--field`），入口函数 canonical id（`--func`）。  
**输出**：从产生点到该字段的完整路径树（缩进格式，每条路径包含节点和边类型）。

**SQL 递归 CTE**（参数化模板，递归 `UNION` 去重 + 深度限制，风格对齐现有 repo.go 模板）：

```sql
WITH RECURSIVE def_trace(id, depth, path_nodes, edge_kinds) AS (
    -- 起点：入口函数内的目标字段节点
    SELECT n.id, 0, json_extract(n.properties, '$.instance_path'), ''
    FROM nodes n
    WHERE n.kind = 'field_access'
      AND json_extract(n.properties, '$.full_path') = ?
      AND json_extract(n.properties, '$.func_id') = ?
    UNION
    -- 反向遍历 data_flows_to / argument / returns / alias / phi_operand
    SELECT e.source_id, d.depth + 1,
           d.path_nodes || ' -> ' || n_prev.name,
           d.edge_kinds || ',' || e.kind
    FROM edges e
    JOIN def_trace d ON e.target_id = d.id
    JOIN nodes n_prev ON e.source_id = n_prev.id
    WHERE e.kind IN ('data_flows_to', 'argument', 'returns', 'alias', 'phi_operand')
      AND d.depth < ?   -- 默认 8，--max-depth 可调
)
SELECT id, depth, path_nodes, edge_kinds
FROM def_trace
ORDER BY depth DESC;
```

**输出格式化**：按深度渲染为缩进树，每行 `缩进 + 边类型前缀（如 ← data_flows_to）+ 节点名 + (行号)`。多条路径分行显示，路径间空行；不合并重复前缀。

### 6.4 字段 → 后续使用追踪（正向，场景 S3）

**追踪对象**：字段对象/引用（而非仅返回值）。从入口函数返回后，继续沿 `alias`/`data_flows_to`/`returns`/`calls` 正向，直到下一次 `field_access`（读或写）。

**输入**：字段全路径，入口函数 canonical id。  
**输出**：从函数返回后到调用链下游的使用路径（缩进树）。

**实现**：递归 CTE 正向遍历。起点为入口函数内匹配 `full_path` 的 `field_access` 节点（同 S2 起点）；沿 `data_flows_to`（正向 source→target）、`alias`、`returns`、`calls` 向外扩展，同时追踪承载该字段的变量/指针。路径中遇到 `field_access` 且 `full_path` 与目标匹配，作为使用点输出。深度默认 8（`--max-depth` 可调）。递归 `UNION` 去重防环。

---

## 7. 外部依赖与摘要系统

### 7.1 使用的库（均为现状已有或 x/tools 既有）

- `golang.org/x/tools v0.26.0`（已在 go.mod）：`go/packages`、`go/ssa`、`go/ssa/ssautil`、`go/callgraph`。
- `github.com/mattn/go-sqlite3`（已有）。
- **无新增第三方依赖**（不引入 modernc.org/sqlite）。
- **注意**：`go/pointer` 已于 x/tools v0.26 移除。Phase 3 的别名分析（Q5 的精确/快速模式）改为自研轻量方案：`callgraph.RTA`（仍在）+ 过程内 must-alias 近似，不降级 x/tools。

### 7.2 项目内外划分

以 `go.mod` 的 `module` 路径为前缀（复用现有 `isInModule` 逻辑）：以该前缀开头的包视为**项目内**，精确分析；其余视为**外部依赖**，仅使用摘要或跳过。

### 7.3 内置摘要（标准库常见模式）

对以下标准库函数提供手写摘要，声明它们会读/写传入结构体的哪些字段：

- `encoding/json.Unmarshal(data []byte, v any)`：写入 `v` 的所有字段（递归）。
- `fmt.Printf(format string, args ...any)`：读取所有 `args` 的字段（保守策略）。
- `net/http` 相关：`Request` 的 `Body`、`Header`、`Form` 等字段的读/写模式。
- `database/sql` 的 `Rows.Scan(dest ...any)`：写入 `dest` 的指向值。
- `context.Context`：视为透明传递，不分析内部。

### 7.4 用户自定义摘要

用户可在模块根目录放置 `field-summary.yaml`（原 go-cpg 的 `cpg-summary.yaml` 更名），格式不变：

```yaml
summaries:
  - func: "github.com/mycorp/internal/db.InsertUser"
    reads: ["user.ID", "user.Name"]        # 读取这些字段（类型限定路径）
    writes: ["user.CreatedAt"]             # 写入这些字段
    param_index: 1                         # 操作第几个参数（0 为接收者）
```

解析规则（修订 Q59）：
- 文件必须位于模块根目录，文件名固定为 `field-summary.yaml`。
- 若文件不存在，使用内置摘要。
- **若存在但 YAML 解析失败：跳过摘要并输出警告，构建降级（degraded），不中止**（对齐 TD.md 9.2 降级矩阵，替代原"退出码 1 中止"）。
- 同一函数重复定义视为错误（跳过该函数定义并警告）。
- 字段路径使用类型限定路径；与实际参数类型不匹配时输出警告并忽略该条摘要，不中断构建。

### 7.5 摘要应用机制

构建器遇到调用带摘要的外部函数（项目外）时：
1. 根据摘要 `param_index` 和实际参数类型，在调用点生成**虚拟 `field_access` 节点**（`is_external=1`，`access_kind` 按摘要声明为 `read`/`write`）。
2. 生成 `external_summary` 节点（若尚未存在）与 `summary_io` 边（摘要节点 → 虚拟字段节点）。
3. 摘要声明写入时生成 `indirect_write` 边（调用者函数 → 虚拟字段节点），保证间接写可查询。

项目内函数间接写**不生成虚拟节点**，通过 `indirect_write` 边从调用者函数指向被调函数（见 6.2），查询时沿该边收集被调函数内实际写入的字段节点。

---

## 8. 模块划分与目录结构

```
codeintel/
├── cmd/codeintel/
│   └── main.go                 # CLI 入口（现状）
├── internal/
│   ├── domain/                 # 现状 + 新增 EntityKind/FactKind/ToolSSA 常量
│   ├── orchestrator/           # 现状；适配器列表加入 ssa.Adapter
│   ├── infrastructure/
│   │   ├── scip/  ast/  git/   # 现状
│   │   ├── sqlite/             # 现状；repo.go 增加 S1/S2/S3 查询、summary 写入
│   │   └── ssa/                # ★ 新适配器（替代已删除的 joern/）
│   │       ├── adapter.go           # IndexerPort 实现：go/packages + go/ssa 构建，主流程
│   │       ├── field_extractor.go   # Field/FieldAddr/Store → field_access
│   │       ├── alias_builder.go     # go/pointer → alias 边
│   │       ├── indirect_writer.go   # 间接写分析与 indirect_write 边
│   │       ├── summary_applier.go   # 内置/用户摘要 → 虚拟节点
│   │       ├── function_summary.go  # function_field_summary 预计算
│   │       └── testdata/            # 测试用小型 Go 模块（对齐 ast 适配器测试方式）
│   ├── cli/                    # 现状；query 增加 fields/trace-backward/trace-forward
│   │   └── export.go           # 新增 S4 导出命令
│   └── server/                 # /api/expand 图探索 + /api/flows 字段数据流文本树
├── integration/                # 现状；扩展字段追溯端到端
├── docs/TD.md                  # v2.0 设计文档 + §12 补充记录（v2.2 追加本能力）
```

**不保留**：`pkg/cpg` 公共 API（原 go-cpg §8.1）——查询入口为 CLI（MCP 已取消，§19），无独立 pkg 导出层。

---

## 9. 性能与降级策略

| 问题 | 策略 |
| :--- | :--- |
| **别名分析成本** | 轻量自研（§14.8）：每函数 200 alloc 上限，超限跳过该函数；无 pointer/RTA 选项（go/pointer 已移除） |
| **节点数量膨胀**（SSA_VALUE 每指令一个） | 仅保留参与字段访问的 `ssa_value`（def-use 链两端），与 alias 粒度一致（Q53 同思路）；全量保留会图爆炸 |
| **SQLite 文件过大** | 全量构建后执行 `VACUUM`（cmdInit）；`code_snippet` 限长 500 字符；表达式索引而非冗余列（摘要表冗余列除外，其为查询加速设计） |
| **递归 CTE 深度爆炸** | 深度限制（默认 8，`--max-depth` 可调）；递归 `UNION` 去重防环 |
| **构建错误** | 适配器失败 → degraded（TD.md 9.2 矩阵 Joern 行替换为 SSA 行）；不中止其他适配器数据 |
| **SSA/指针缓存** | 不引入序列化缓存（现状无缓存机制；增量构建实现时再评估） |

---

## 10. 实现路线图（v2.2，约 4 周）

| 阶段 | 里程碑 | 主要工作 |
| :--- | :--- | :--- |
| **Phase 1** | 适配器骨架 | go/packages + go/ssa 加载，FUNCTION/`ssa_value` 节点（func_id 属性），orchestrator 挂载 |
| **Phase 2** | 字段提取 | Field/FieldAddr/Store → `field_access` + `data_flows_to` 边，full_path/instance_path 规则 |
| **Phase 3** | 跨过程 | `argument`/`returns`/`alias`/`phi_operand` 边、间接写分析、`function_field_summary` 预计算 |
| **Phase 4** | 查询 CLI | `query fields` / `trace-backward` / `trace-forward`（递归 CTE）、`export` 命令 |
| **Phase 5** | 摘要与收尾 | 内置摘要、`field-summary.yaml`、测试（单测 + 集成）、性能验证 |

### v2 计划（与 TD.md 对齐）
- ~~MCP serve~~（已取消，§19：AI 直接使用 CLI）
- 增量更新（`--update` / Git Hook）
- map/slice/array/channel 元素追踪
- 泛型实例化完整支持

---

## 11. 测试策略

- **单元测试**：`internal/infrastructure/ssa/` 用 `testdata/` 小型 Go 模块（对齐 ast 适配器：临时模块 + go/packages，不依赖外部工具），覆盖映射规则、full_path/instance_path、嵌入字段、跨过程、摘要应用。
- **集成测试**：integration 套件扩展——init 构建后执行 `query fields` / `trace-backward` / `trace-forward` / `export` 端到端断言（对齐现有 TestCLIFullFlow 模式）。
- **SQL 查询测试**：单独测试递归 CTE 在 go-sqlite3 上的正确性（深度、去重、环、深度上限）。
- **性能基准**：入口可达子图模式下的构建时间与 DB 大小记录于 TD.md §12 补充记录。
- **前端 e2e（playwright）**：`make e2e E2E_REPO=<仓库>`（默认 ../验证仓库）——参数/返回展开、节点配色、字段数据流文本树、定义顺序、所属函数显示、桥边跳转等 22 项断言（e2e/field-trace-e2e.mjs）。

---

## 12. 附录：决策记录

### 12.1 保留的原设计决策（go-cpg Q1–Q67，未修订）

SSA 语义与映射类决策全部保留：Q1（SSA_VALUE 统一建模）、Q2（函数作用域关联——以 func_id 属性实现）、Q3（full_path+instance_path）、Q4（access_kind）、Q5（pointer 默认/quick 回退）、Q6（S3 正向语义）、Q7（Go 版本与构建约束）、Q11–Q16、Q18（CLI 表格列）、Q21–Q26（泛型、嵌入字段、函数标识符）、Q28（树形输出）、Q29–Q32（读写分组、间接写深度、项目内判定）、Q34（全局变量路径）、Q35（摘要不匹配忽略）、Q36（间接写机制）、Q38（TYPE→struct 承担）、Q40（预计算摘要表）、Q41（缓存——见 Q33 修订）、Q42（schema 版本）、Q43–Q46、Q48–Q58、Q61–Q67（多返回值、defer、函数值、platform、Unalias 等）。

### 12.2 修订的决策（适配 codeintel 现状）

| 决策编号 | 原选择 | 修订为 | 理由 |
| :--- | :--- | :--- | :--- |
| Q8 | modernc.org/sqlite | `mattn/go-sqlite3`（现有） | 现状依赖 |
| Q9 | v1 仅 --rebuild | 对齐现状：`init` 清库重建 | 现有全量构建语义 |
| Q10 | `go-cpg analyze/trace/export` | `codeintel query fields/trace-backward/trace-forward` + `export` | 现有 CLI 形态 |
| Q17 | JSON 导出 | `codeintel export --out=analysis.json`，结构不变 | 命令入口调整 |
| Q33 | `.cpg-cache/` gob 缓存 | 不引入缓存 | 现状无缓存机制 |
| Q47 | 退出码 0/1/2/3/4 | 0/1/2（现状） | 对齐现有 CLI |
| Q59 | `cpg-summary.yaml`，解析失败中止 | `field-summary.yaml`，解析失败降级（degraded） | 对齐降级矩阵 |
| Q60 | testdata 五项目 | `ssa/testdata` 模块 + integration 扩展 | 对齐现有测试方式 |
| Q20 | 无 S5 | S5 取消，交互入口 = CLI 查询命令（MCP 已取消，§19） | 2026-08-15 修订 |

### 12.3 新增决策（Q68–Q73）

| 决策编号 | 决策 | 选择 | 理由/说明 |
| :--- | :--- | :--- | :--- |
| Q68 | 实例节点 canonical ID | `symbol:go:<pkg>:<func>#<slot>`；`properties.func_id` 冗余所属函数 | 字段访问/SSA 值非全局唯一符号，需函数限定 |
| Q69 | SSA 事实置信度 | def-use/argument/returns/phi/indirect_write = 1.0；alias/summary_io = 0.8；`tool_source="ssa"` | 确定性事实与 SCIP 同级权威；指针/摘要为推断 |
| Q70 | 边 kind 复用 | `data_flows_to` 复用（tool_source 区分语义）；`calls` 复用（metadata 标调用类型）；不建 `FUNCTION_CONTAINS`/`FIELD_CONTAINS` | 避免边类型膨胀；func_id 与 properties.fields 已覆盖 |
| Q71 | 实现形态 | IndexerPort 适配器（六边形），非独立 CLI | 适配器并行/降级/存储全复用 |
| Q72 | 节点精简 | 废弃 `CALL_SITE`/`TYPE`；调用信息入 calls metadata；类型导航用 struct properties.fields | 与现有模型对齐 |
| Q73 | SSA_VALUE 范围 | 参与字段访问**或跨过程数据流**的值（实参/形参/返回值/Phi 等管线值也保留） | 控制节点规模（全保留会图爆炸；仅 def-use 两端则跨过程链断裂，S2/S3 不可用） |

---

## 13. 与 TD.md 的关系

- 本设计作为 TD.md §12 实现补充记录的延续（v2.2 能力），Joern 已移除（§12.7），数据流由本适配器接替。
- 与 TD.md v2.0 正文冲突处，以 TD.md §12 与本文件为准。
- **文档源流**：本文由用户提供的 go-cpg v1.0 设计文档（2026-08-13 引入
  仓库，commit 63b8130）整体适配而来——SSA 语义与映射类决策（go-cpg
  Q1–Q67，§12.1）原样保留，形态重塑为 codeintel 六边形架构的 SSA
  适配器（§12.2/§12.3 修订与新增决策）。
- **项目开发时间线**（2026-08-12 起，TD.md 与本文各 § 逐项展开）：
  - **08-12**：按 TD.md 起步（仓库最初名 ana → codeintel）；AntV G6
    图探索前端 + roots 顶层入口（TD.md §12.2/§12.3）；Joern 曾接入
    后因慢/外置依赖弃用
  - **08-13**：field_trace.md 引入适配（v2.2）；Joern 完全移除；SSA
    适配器 MVP（Phase 1–4，§14 前段）；action 层抽象
  - **08-14**：实现补充记录 v2.3（Q74–Q83，§14）；优化路线图设计树
    （Q84–Q102，§15）；unused/孤立链（§16）；--since/path（§17）；
    模块间调用（§18）
  - **08-15**：路线调整（Q135，§19）；增量触发与基准（§20）；P2
    跨函数客户端/模块图前端（§21）；query table/relations 表分析
    三件套（§22，Q148–Q153）
  - **08-16**：Q154–Q161（§23–§31）；go2o 全库验证；构建性能分析
  - **08-17**：Q162–Q177（§32–§40）——进度日志、DP 优化、workers、
    包级缓存、XORM、relations 内存 BFS；Q178–Q193（§48–§49）——
    参数节点统一、展示名恢复、信息栏展示
  - **08-18**：Q195–Q210（§41–§47）——relations 降噪链、ER 图前端
    （双画法/绕障/懒加载三级）、可观测性、缓存语义修正；Q211–Q218
    （§50–§51）——orm.Mapping 表名映射、包级缓存失效、SQL 路径 taint
    同步、e2e 自包含、fk 类型（值流验证）；Q219（§45）——ER 双向合并
    relRank 补 fk
  - **08-19**：Q220（§52）——where 条件串解析（大小写/尾部子句/多
    操作符）、BFS 阻断 error 值链（元组假链）、用户连线规则
    （relation_rules，clean 保留）；Q221（§53）——构建期性能优化
    （包间并行、dispatchRegs 每函数全图扫描修复、默认 workers 自动）；
    Q222（§54）——ORM 读路径 read→对象边缺失（Q205 提前 return）
    Q223（§55）——闭包参数未落库（Parameter 分支假设签名节点已发射）
    + 嵌套闭包整块丢失（emitFunction 跳过）
    Q225（§56）——业务 id 同源双写识别（Q202 清空改求交、
    Q202c taintExact 豁免）
    Q226（§57）——ER 页面配置连线规则（/api/rules + 规则面板）

---

## 14. 实现补充记录（v2.3，2026-08-14）

实现阶段（Phase 1–4 + 前端增强）的需求增补。凡与正文冲突处，以本节为准。

### 14.1 签名结构节点（Q74）

前端需求：函数/方法节点在图内展开**入参与返回节点**。SSA 适配器按签名**静态发射**（不依赖 SSA 值裁剪）：

- `parameter`：每个签名参数一个节点（含接收者，`#param.recv.<name>`）；`types.Signature.Params()` **不含接收者**（接收者在 `Recv()`），接收者须单独发射。
- `result`：单返回 `#result`，多返回 `#result.<idx>`，节点名即类型。
- 边：`has_param` / `has_result`（函数 → 节点，conf 1.0），进 expand 白名单。
- 定义顺序：Expand 查询按 `properties.index` 排序（参数组 → 返回组 → 其他边），接收者（index -1）最前。

### 14.2 图内数据流展开（Q75）

- **字段数据流文本树**：`/api/flows?id=<函数>`（repo.GetFunctionFlows）——起点 = 函数内全部 `field_access`，双向递归 CTE（data_flows_to/phi_operand，func_id 限定函数内），Dir=0 产生链 / Dir=1 使用链；信息栏"字段数据流"按钮渲染缩进树。
- **参数节点展开数据流**：expand 对 `parameter` 节点**代理**到对应 `ssa_value`（`#param.[recv.]X → #X`），附加桥边 parameter→ssa_value（data_flows_to，不落库仅响应）；expand 白名单加入 `data_flows_to/argument/returns/phi_operand/alias`——参数 → 调用方实参（argument 上游）→ 函数内字段访问（data_flows_to 下游）逐级可展开。
- **链上参数回到所属函数**：expand 对参数类 `ssa_value`（origin_kind=param/receiver）附加桥边 函数→参数值（has_param，不落库）——追溯链上出现上游函数参数时，双击可回到所属函数继续探索。
- **节点展示**：字段访问节点标签显示所属函数（funcName）+ `[读]/[写]:行号`；信息栏显示所属函数与字段路径。

### 14.3 展示名还原（Q76）

`ssa_value` 节点 name 用 `instancePath` 还原源码变量链（局部变量 x、解引用、字段链 x.a）；仅纯临时值（Phi/Call/BinOp 结果）保留 SSA 名 tN。**ID 保持稳定**（slot 仍为 SSA 名，展示名存 name 字段）。CLI trace 输出与前端文本树均用展示名。

### 14.4 符号搜索隔离（Q77）

`GetSymbolByName`（CLI `query symbol` 与前端 `/api/search`）排除 `field_access` / `ssa_value` / `external_summary`——字段访问点与 SSA 临时值不是可搜索的代码符号。

### 14.5 前端配色与布局

- `field_access` 酸橙 `#7cb305`、`ssa_value` 浅灰 `#bfbfbf`、`parameter` 金 `#d48806`、`result` 粉 `#f759ab`；argument/returns/phi_operand/alias 线型与信息栏分组。
- 数据流边归三行布局 mid 类（layout.js default 分支，无需改行分类）。

### 14.7 摘要系统实现（Phase 5，Q79）

- 内置摘要：`encoding/json.Unmarshal`（写 v 全部字段，递归展开深度 ≤4）、
  `fmt.Printf`（从参数 1 起读全部实参字段）、`database/sql.(Rows).Scan`
  （写 dest 指向值）、`net/http.(Request).ParseForm`（写 Form）、
  `FormValue`（读 Form）；`context.Context` 透明无条目。
- 用户摘要：`field-summary.yaml`（模块根目录），解析失败/重复定义警告降级，
  **用户条目可覆盖同名内置**。
- 应用机制：外部调用点生成虚拟 `field_access`（`is_external=1`，func_id=调用者，
  ID `#ext.<path>.<access>@<line>`）+ `external_summary` 节点 +
  `summary_io` 边；写摘要另加 `INDIRECT_WRITE`（调用者→虚拟节点）、
  `data_flows_to`（实参→虚拟节点），并进入调用者的间接写摘要表；
  读摘要加 `data_flows_to`（虚拟节点→实参）。
- **SSA 表示坑**：`any` 形参实参被 `MakeInterface` 装箱（Type()=any）、
  `...any` 变参被包装成 `[]any` 的 Slice 指令（alloc→IndexAddr→Store 链）——
  应用前须解包取真实值/真实元素。
- 依赖：`gopkg.in/yaml.v3`（纯 Go，无 CGO）。

### 14.8 轻量别名分析（Q80，2026-08-14 设计树确认）

替代已移除的 go/pointer（x/tools v0.26 无此包），目标为**间接写精度**。
设计树 12 项决策（用户确认）：

| 决策 | 选择 |
| :--- | :--- |
| Q1 动机 | 间接写精度：修类型级误报（被调写自己内部对象却被算作调用者间接写） |
| Q2 范围 | 过程内 must + 跨函数参数/返回直通 |
| Q3 产出 | 落库 ALIAS 边（may，conf 0.8），仅 expand 可见（不进 value-trace/S3） |
| Q4 语义 | 分离：间接写判定用 must（消除误报）；落库边用 may（文档契约） |
| Q5 间接写 | 别名优先 + 类型级 fallback（分析不出时兜底，宁多不漏） |
| Q6 形态 | 锚点式：变量 → alloc 节点（非变量对 O(N²)，跨函数天然收敛） |
| Q7 锚点标识 | 复用 ssa_value（origin_kind=alloc），发射条件扩展为"参与字段访问或被别名引用" |
| Q8 must 粒度 | 按调用点实例化（funcData.calls 现成数据） |
| Q9 可见范围 | alias 仅 expand 白名单（已加入），前端图上按需展开 |
| Q10 上限 | 每函数 200 alloc，超限跳过该函数（fallback 类型级） |
| Q11 传播方向 | 参数 + 返回值双向（工厂函数返回对象被内部初始化算间接写） |
| Q12 置信度 | 不区分（function_field_summary 表结构不动） |

**算法概要**：
1. 过程内：变量（ssa.Value）→ 指向的 alloc 集合；must = 值传递链
   （Phi/UnOp/FieldAddr 无分叉汇聚单一 alloc），may = 可达性。
2. 跨函数：实参→形参、返回值→调用者，沿调用图传播（visited 去重防环）。
3. 间接写判定（emitSummaries 闭包迭代内）：调用点 f→g，g 写字段的
   base 变量 must 集 ∩ 该调用点实参 must 集 ≠ ∅ → 计入；空 → 类型级 fallback。
4. ALIAS 边：may 别名（变量→alloc）落库（conf 0.8，UNIQUE 去重）。

**构建流程**：emitFunction 单遍发射后，Index 末尾新增别名 pass
（computeAliases，产出 must 集 + may 边），emitSummaries 消费 must 集
并发射 alias 边——避免改动单遍流式结构。

### 14.6 测试与验证（Q78）

- 单元：ssa 适配器（映射/跨过程/签名/摘要）、sqlite（递归 CTE、expand 顺序、参数代理桥边）。
- 集成（make it）：fixture 含字段访问，覆盖 `query fields`/`trace-backward`/`trace-forward`/`export` 与 `/api/flows`、has_param/has_result 展开。
- 前端 e2e（make e2e，playwright，19 项断言）：见 §11。

### 14.9 数据值全链追踪（Q81，2026-08-14）

需求：追踪一个数据在整条链路上如何被处理（以函数为上下文）。

- repo.GetValueTrace：任意数据节点（field_access/ssa_value/parameter）
  为锚点，双向遍历 data_flows_to/argument/returns/phi_operand（跨函数
  无界），行带 func_id 供函数上下文分组。
- CLI：`query value-trace <节点ID>`——按【函数】分组输出（方向箭头 +
  边类型 + 节点 + [读/写] + 行号）。
- 前端：数据节点信息栏"追踪此数据"按钮 → 函数上下文分段文本树
  （/api/value-trace）。
- 展示名：ssa_value 节点 name 用 instancePath 还原源码变量链
  （局部变量/解引用/字段链），纯临时值保留 SSA 名 tN；ID 保持稳定
  （slot 仍为 SSA 名，展示名存 name 字段）。

### 14.11 map/slice/array 元素追踪（Q83，2026-08-14 设计树确认）

需求：v1 非目标取消，实现容器元素访问追踪。设计树决策：

| 决策 | 选择 |
| :--- | :--- |
| Q1 粒度 | 常量 key 敏感（`m["a"]` / `s[0]`）；变量 key 回退容器级（`[key]`）；Range 迭代 `[*]` |
| Q2 范围 | map + slice + array（channel 排除：收发非读写语义） |
| Q3 建模 | 复用 field_access 节点，full_path 用 `[...]` 记号（`pkg.T.M["a"]`）；字段路径 > named 容器类型 > 回退 instance |
| Q4 集成 | 提取 + 摘要（S1）+ 数据流链（trace/value-trace）；元素间接写只走别名命中（Q7a-②，无类型级 fallback）；外部摘要后置 |
| Q5 标识 | 字符串 key 带引号 `["a"]`、int 索引 `[0]`、变量 `[key]`、Range `[*]` |
| Q6 查询 | trace 精确匹配（现状），元素路径需完整输入 |
| Q7 间接写 | 被调写元素（MapUpdate/IndexAddr+Store）→ 容器 base may ∩ 实参 may → 调用者间接写条目（field_path 为元素路径） |

**指令映射**：`Lookup` / `Index` → read；`MapUpdate` / `IndexAddr`+Store → write；
`Range` → read（channel 跳过）；`v, ok := m[k]`（CommaOk）→ read。

**SSA 表示坑**：lifting 后 map 字面量是 `MakeMap` 寄存器、`make([]int, n)` 是
`Alloc+Slice` 包装——容器名从赋值语句反查（buildAssignTargets：表达式区间
→ 目标变量名，MakeMap.Pos 落在字面量内部须区间匹配）；别名锚点扩展为
对象创建点（alloc / MakeMap / MakeSlice，may 集泛化为 ssa.Value）。

验证仓库 实测：790 元素访问节点（`data["Active"]` 等）、736 行元素间接写。

### 14.10 已确认 backlog（非 v1 范围）

- 入口可达子图优化（§9：默认只分析入口可达，当前为全 module 构建）
  ——**最低优先级**（Q135，2026-08-15 降级：待性能基准 benchmarks/ 数据
  支撑后再评估；unused 分析 §16 已提供死代码量化手段作预判）
- 性能基准 benchmarks/（§11：pprof 构建时间/内存记录）
- v2 计划：泛型完整支持（channel 元素追踪 4f21ef3 已实现；
  增量更新 7dec073 已实现；MCP serve 已取消——§19）

---

## 15. 优化路线图（设计树决策 Q84–Q102，2026-08-14）

9 项优化方向经四轮设计树访谈确认（Q84–Q102，对应设计树 Round 1–4 的
Q1–Q19）。决策编号延续 §14 的 Q 体系。实现顺序见 15.7 里程碑。

### 15.1 顶层决策（Q84–Q87）

- **Q84 交付范围**：三阶段——阶段 A（分析内核）：跨函数可变参数回连、
  接口动态派发、路径条件标注、可解释不确定性；阶段 B（语义层）：持久化
  识别、全局/DI 建模；阶段 C（表达层）：生命周期图、跨层摘要、输出降噪。
  输出降噪（纯 CLI 基建）提前实施
- **Q85 实现层**：混合——候选集与动态派发落库（schema v3 一次变更），
  条件标注与持久化映射查询期计算（视图增强，不改变图结构）
- **Q86 输出通道**：CLI 主通道（--json/--compact 全命令通用、Mermaid/DOT
  导出子命令）；HTTP 仅透出落库的结构化数据；前端渲染留阶段 C 后评估
- **Q87 框架绑定**：框架无关启发式识别（不绑定 GORM/langchaingo 等），
  通用模式优先，特定框架适配器后续可加

### 15.2 阶段 A 分支（Q88–Q93）

- **Q88 日志文件**：日志（zap + OTel span）写入 `.codeintel/codeintel.log`
  （与 db 同目录），stdout 只承载查询结果。机制：logging.Setup 早期调用
  保持 stdout 兜底，新增 logging.ToFile(dir) 延迟切换（各命令解析 --repo
  后调用）；无轮转（MVP，serve 长期运行建议定期清理）
- **Q89 Mermaid/DOT 导出**：`export graph --type value-trace|callees
  [--format mermaid|dot]`——value-trace 默认 mermaid（flowchart 子图表达
  函数分组），callees 默认 dot；生命周期图（阶段 C）复用同一导出器
- **Q90 调用点级回连**：间接写摘要/边 metadata 补充调用点行号与实参
  变量名（`run:16 fillParam(c) → c.Key 被写`）——零 schema 变更
  （metadata JSON 列已有）；持久化识别（Q98）复用此粒度
- **Q91 动态派发候选集**：注册点识别（Register/Add/New 调用、全局变量
  持有、构造器参数）优先 + 全量实现枚举兜底；dispatch_to 边落库
- **Q92 路径条件标注**：三类条件——常量可传播分支（`if cfg.APIKey == ""`）、
  类型断言/switch 分支、env/flag 读取；标注在数据流边上（conditions 列表），
  查询期由 action 层计算；异常返回路径并入分支标注不单独建模
- **Q93 置信度与缺失**：三档置信度——静态注册命中 0.9、类型匹配枚举 0.7、
  启发式猜测 0.5；缺失信息枚举三类——dynamic_call_unresolved（动态调用
  未解析）、config_unknown（配置值无法静态确定）、generic_uninstantiated
  （泛型实例缺失）

### 15.3 schema v3 与查询契约（Q94–Q96）

- **Q94 dispatch_to 边**：source = 接口方法（与现有 calls 边链式组合：
  调用函数 →calls→ 接口方法 →dispatch_to→ 实现方法），target = 候选实现
  方法；metadata `{origin: register|enum|guess, confidence, register_site}`
  （register_site 仅注册点命中时）；Expand 边白名单加 dispatch_to；候选
  实现方法节点不存在（外部包）时跳过
- **Q95 查询契约**：条件叠加在 trace-backward/forward、value-trace 树形
  输出（`[条件: ...]`）与 --json 的 conditions 字段；symbol 接口方法详情
  列出候选实现（置信度 + 注册点）；--json 输出 candidates + missing；
  HTTP 仅 /api/expand 透出 dispatch_to 边（conditions 暂不进 HTTP）
- **Q96 CLI 参数**：--json/--compact 为 query 全部子命令通用 flag；
  导出为 `export graph` 子命令

### 15.4 阶段 B 分支（Q97–Q98）

- **Q97 持久化识别**（查询期计算）：`*sql.DB`/db.Exec/Query/Prepare 调用链
  → 参数数据流回连字段路径（复用 Q90 调用点回连）；SQL 字面量字符串启发
  提取表名与列名（`INSERT INTO users(key,..)`、`UPDATE users SET key=?`）；
  事务边界（Begin/Commit/Rollback）标注 `[事务内]`；状态前置（写前 if
  条件）复用 Q92 条件标注；不做复杂 SQL 解析（JOIN/子查询）与 ORM 反射
  映射（GORM 标签）
- **Q98 全局/DI 建模**：Go 原生模式——全局变量初始化点溯源（value-trace
  已有 origin_kind=global 节点）、init()/main 构造链（NewXxx 工厂返回接口
  与 Q91 派发候选连接）、配置驱动（os.Getenv/flag 读取影响分支，与 Q92
  条件标注连接）；不做 DI 容器框架（wire/fx/dig）

### 15.5 阶段 C 分支（Q99–Q100）

- **Q99 端到端生命周期图**：聚合 value-trace 全链 + persist_to（Q97 存储
  标注）+ conditions（Q92）→ 来源/转换/派生/存储/跨模块/外部调用一图展示；
  派生字段用既有 data_flows_to 链标注；观测指标识别纳入 v1（Inc/Observe/
  WithLabelValues 三模式启发）；交付 `export graph --type lifecycle --target
  <字段>`（mermaid）
- **Q100 跨层摘要**：`query summary <字段>`——入口 → 计算 → 写入 → 消费
  简洁链路，每步带 file:line；--json 输出结构化 steps；mermaid 同链路由
  图；主链算法 = value-trace 结果上的最高置信度最长链（复用 Q93 置信度），
  分支处取最高置信度路径、其余标注分支

### 15.6 里程碑（Q101）

- **M1（阶段 A）**：8 输出降噪（日志文件 + --json/--compact + export graph）
  → 2 调用点级回连 → 1+9 dispatch_to 边 + 置信度/缺失 → 3 条件标注
- **M2（阶段 B）**：4 持久化识别 → 7 全局/DI 建模
- **M3（阶段 C）**：5 生命周期图 → 6 跨层摘要
- 每项独立提交（可回滚可审查）；验收 = 单元测试 + 集成测试场景 + 验证仓库
  实测 + 测试矩阵全绿 + git push

### 15.7 实现记录（2026-08-14 全部交付，测试先行）

9 项优化按里程碑 M1→M3 全部实现并交付（提交 fcf8ddf 起，git log 可查）。
实现要点与 go/ssa 事实（避免回退踩坑）：

- **M1-1 输出降噪（6ce9cb9）**：日志入 `.codeintel/codeintel.log`（zap +
  OTel 从创建起写文件——main 粗解析 --repo 传 logging.Setup(logDir)，
  root span 才不泄漏 stdout）；query 全命令 --json/--compact；
  export graph（value-trace 默认 mermaid、callees 默认 dot）
- **M1-2 调用点回连（7e62838）**：callInfo/fieldEntry 带 callLine/argNames，
  INDIRECT_WRITE 边 metadata {call_line, call_args}（零 schema 变更）；
  元素间接写（别名分析）同步回连
- **M1-3 动态派发（7a3f840）**：dispatch_to 边 source=接口类型节点
  （接口方法无独立节点是 AST 既有决策，Q94 按此适配）、target=候选
  实现方法；注册点 = SSA MakeInterface（动态值字面量位置，Mi.Pos 为
  合成位置）；枚举兜底（types.Implements 须同时检查值与指针方法集、
  排除接口自身——Implements 自反）；置信度 register 0.9 / enum 0.7
- **M1-4 条件标注（753761f）**：查询期 AST 提取节点所在 if/类型 switch
  条件（嵌套取最内层），叠加追溯输出 [条件: ...] 与 --json conditions
- **M2-1 持久化（b9a97a1）**：database/sql 内置摘要（Exec/Query/QueryRow/
  Prepare + Begin/Commit/Rollback 事务边界）；SQL 字符串启发提取表列
  （INSERT INTO t(a,b)/UPDATE t SET a=?/DELETE|SELECT FROM）；值实参
  按 ? 映射列 → 虚拟节点表.列 + summary_io 边；trace 边类型加 summary_io。
  坑：CallCommon.Args 含接收者（SQL 字符串在 args[1]）；variadic 实参
  被 Slice 打包（variadicElems 解包）
- **M2-2 全局/DI（78f80c8）**：全局变量跨函数共享节点
  （symbol:go:<pkg>:var.<name>，emitValue 特判 *ssa.Global）；emitGlobalInit
  覆盖隐式 init（无 FuncDecl 不被 emitFunction 处理）。坑：var G = T{...}
  初始化是字段级 Store（&G.A）而非 Store→Global；v0.26 Global 无 Init
  字段；init$guard 等内部全局含 $ 需过滤
- **M3-1 生命周期图（8826d81）**：export graph --type lifecycle
  （value-trace 聚合 + 类型标注 [存储]/[观测]/[读]/[写] + 条件）；
  prometheus 观测内置摘要（Counter/Histogram/Gauge 等 ReadArgsAll）
- **M3-2 跨层摘要（fcf8ddf）**：query summary <节点>——SummaryChain
  双向最长链（每 depth 层取首个）+ 步骤类型 entry/compute/write/consume
  + file:line；--json steps / --format mermaid

**测试约定**：每项测试先行（先写单测+集成 → 实现 → 单测 → 集成 →
验证仓库 实测 → e2e 22/22 → push）；集成 fixture 覆盖全部场景
（TestCLIFullFlow 含派发/持久化/元素/别名/嵌套读链，TestIncrementalUpdate、
TestOutputNoiseFree、TestServerEndToEnd）。

---

## 16. 未调用函数与孤立链分析（Q104–Q113，2026-08-14）

### 16.1 需求与形态（Q104–Q105）

需求驱动（用户场景）：一次需求开发完后的两项检查——
① **流程衔接**：本次新增的函数是否都被调用（避免流程没衔接上）；
② **冗余代码**：是否写了没人用的代码（占用代码库空间）。

形态：**CLI 查询命令 `query unused`**（查询期计算，基于现有 DB 边，
零构建改动）。不裁剪不可达代码（裁剪会破坏现有查询语义，且收益需先
经分析确认——后续可独立立项）。

### 16.2 判定语义：两档报告（Q106–Q108）

| 档位 | 判定（入边为空即命中） | 对应需求 |
| :--- | :--- | :--- |
| `无调用` | calls ∪ passes_result 入边为空 | ① 流程衔接 |
| `无任何引用` | + passes_to（回调参数）+ dispatch_to（接口实现被派发）+ initializes（被 &T{} 实例化）+ var 初始化引用（data_flows_to → var.Global）入边为空 | ② 冗余代码 |

- **永不报告**：main() / init()（运行时入口）
- **exported 函数**（首字母大写）：报告但标注 `[exported]`（单模块分析看不到外部 caller，用户自行判断）
- **盲区（2026-08-15 P2 收敛后）**：
  - 函数值赋值（`f := g; f()`）——**已解决**（P2-1：AssignStmt 追踪
    varFuncs，f() 调用点解析到 g 建 calls 边；方法值 `fn := obj.M; fn()`
    同）；跨函数函数值传递仍盲区
  - 外部实参嵌套调用（`fmt.Errorf("%v", joinIDs(x))`）——**已解决**
    （P2-2：外层外部 callee 也建轻量节点 + passes_result，joinIDs 有
    入边不误报）
  - 嵌入提升方法（`db.Exec` → `(DB).Exec`）——**已解决**（Selection
    解析正确处理提升，calls 边直达声明方法；有测试固化）
- **嵌套调用**（`A(B(C()))`）：B/C 无 calls 边但有 passes_result 入边 → 不误报（纳入"被调用"）
- **接口实现**：实现方法无 calls 入边但有 dispatch_to 入边 → 不算孤立（有引用）
- **构建改动（Q108）**：AST 适配器补**包级 var 初始化调用边**——`var x = NewFoo()` 的 rhs 为模块内函数调用时建 calls 边（消除构造函数"写了没人调"的最大误报源；此前 AGENTS.md 已知限制"包级初始化中的调用不建 CALLS 边"）

### 16.3 孤立链（Q109–Q110）

- 链头：无 caller 的函数（calls ∪ passes_result 入边为空）
- 沿 callee 递归；遇**有链外 caller 的节点**在该节点断开（该节点及下游正常）
- 互调环（A→B→A 无外部 caller）整环孤立
- 无调用但有引用（回调/接口实现/被实例化）不视为孤立链，标"有引用"
- 输出：按链头分组，链内节点带行号

### 16.4 命令契约（Q111–Q112）

```
codeintel query unused [--since <ref>] [--json|--compact] [--fail-on unused|isolated] --repo <path>
```

- 默认表格：函数 / 包 / 文件:行 / 状态（无调用 / 无引用 / [exported] / [new] / [mod]）
- 孤立链单独分组（链头在最前，⚠ 标注新增函数在孤立链中——流程可能未衔接）
- `--json`：`{unused: [...], isolated_chains: [...], since: {ref, files, new_functions}}`
- `--fail-on <unused|isolated>`：存在未调用函数/孤立链时退出码 1（CI 拦截"需求没衔接"）；默认退出码 0

### 16.5 `--since` 函数级 [new]/[mod] 判定（Q113）

- 范围：`git diff --unified=0 <ref>`（ref 到当前工作区，含未提交；非 git 仓库报错）
- 解析：`new file mode` → 新增文件；`@@ -a,b +c,d @@` 累加 + 侧新增行号集合；rename 按修改处理
- 判定（对 DB 中 file_path ∈ 变更文件的 function/method 节点）：
  - 新增文件：全部函数 → `[new]`
  - 修改文件：函数**声明行**（LineStart）∈ 新增行号 → `[new]`；声明行不在但**行号区间**（LineStart..LineEnd）∩ 新增行 → `[mod]`；两者不中 → 不标注
- 行号一致性：diff 与索引都基于当前文件，直接对齐
- 无 --since：全量报告（冗余检查）；有 --since：报告只含 [new]/[mod] 函数（流程衔接检查）

### 16.6 报告对象（Q114）

function + method 参与报告；interface 方法不单独报（接口是契约不是实现）；
struct/package/file 节点不参与。

---

## 17. --since 标注推广与节点间路径查询（Q115–Q120，2026-08-14）

### 17.1 背景（Q115）

AGENT 检查新业务需求实现的工作流分析：`query unused --since` 已覆盖
"本次改动的函数调用情况"；另有三个高频检查——① 需求涉及的函数在
其他查询中无法一眼看出哪些是本次新增/修改；② "数据应从 A 到达 B"
（需求数据流断言）需人工判读 value-trace 输出。本节省此补两项：
**--since 标注推广** 与 **query path**。

### 17.2 --since 标注推广（Q116–Q117）

- `--since <ref>` 从 unused 推广到 `query symbol / fields / callers /
  callees / impact`：**输出标注而非过滤**（不改变查询语义，追溯链不
  因标注断链）
- 标注对象：输出中的**函数/方法节点**（symbol 详情头部、callers/callees/
  impact 的邻居列表、fields 的头部）——`[new]`（声明行命中 diff 新增行 /
  新增文件）/ `[mod]`（行号区间命中新增行）
- 实现：gitdiff 解析（§16.5）复用；标注判定 `MarkSince(file, start, end,
  since)` 为纯函数（UnusedFunc 与 CodeEntity 共用）
- trace/value-trace/summary（行级输出，节点是字段访问/ssa_value）不做
  标注——函数上下文标注价值低、侵入大

### 17.3 query path：节点间路径查询（Q118–Q120）

```
codeintel query path <from> <to> [--max-depth N] [--kind data|calls] [--json] --repo <path>
```

- 输入：两端节点（canonical ID / 符号名 / 字段路径——ResolveAnchor 解析）
- 语义：BFS 最短路径（有向 from→to）；防环（visited 天然）；深度上限
  --max-depth（默认 50）；不可达输出"无路径"（退出码 0，--json 空 paths）
- 边集：
  - `--kind data`（默认）：data_flows_to / argument / returns /
    phi_operand / summary_io——字段级数据流（"值是否真的到达"）
  - `--kind calls`：calls / passes_to / passes_result——函数调用关系
    （"调用链是否连通"）
- 输出：路径节点序列（节点 + 边类型 + 行号）与路径长度；--json
  `{path: [...], length: N, reachable: bool}`
- 用途：需求断言"X 的值应到达 Y"——AGENT 直接判定 reachable，替代
  人工判读 value-trace

---

## 18. 大仓模块间调用关系分析（Q121–Q128，2026-08-14）

### 18.1 需求与形态（Q121–Q122）

大仓（monorepo）中模块间通过 gRPC 跨进程调用（如服务 A 调服务 B 的
`Greeter.SayHello`）。目标：分析模块间调用关系——谁调用了谁、调用的
服务与方法、服务端实现归属。

- 模块边界：**仅配置驱动**（Q123）——仓库根 `modules.yaml` 定义
  前缀→模块名映射（无默认规则）：
  ```yaml
  modules:
    - prefix: "internal/svc_a"   # 包路径前缀（module 相对）
      name: "svc_a"
    - prefix: "pkg/common"
      name: "common"
  ```
  未匹配前缀的包归 `_root` 模块（查询期计算，改配置无需重建索引）
- 传输范围：仅 gRPC（Q124，protoc 生成惯例；HTTP/消息队列二期，
  设计预留框架无关启发式扩展位）

### 18.2 识别模式（Q125–Q126）

- **服务端**：`pb.RegisterXxxServer(s, impl)`（protoc 惯例，AST 适配器
  serves_grpc 已识别）→ 服务 `Xxx` 由 impl 类型实现
- **客户端**：`c := pb.NewXxxClient(conn)` → 客户端对象 c 记入 objVars
  （复用 `x := &T{}` 对象追踪机制，Q3）；函数内 `c.Method(ctx, req)`
  经 objVars 归属 → 客户端调用服务 `Xxx` 的 `Method`
- **ServiceDesc 动态注册**（grpc 反射服务）：标"未知实现"（缺失信息，
  Q93 精神）
- **跨函数客户端传递**（`handle(c)` 内 `c.Method()`）：一期盲区（仅
  函数内追踪），文档记录

### 18.3 数据模型（Q127）

- 新增节点 `grpc_service`：ID `symbol:go:<生成包>:svc.<Xxx>`（服务标识 =
  生成包路径 + protoc 服务名）；properties `{service_name}`
- 新增边：
  - `grpc_impl`：服务实现类型 → grpc_service 节点（服务端归属，
    conf 1.0）
  - `grpc_call`：客户端调用方函数 → grpc_service 节点（conf 1.0，
    metadata `{method, line_num}`——客户端调用服务 Xxx 的 Method）
- 匹配键（Q128）：服务名（生成包路径+服务名）+ 方法名双键；
  客户端调用无仓库内服务端实现 → 标"服务端未在仓库内"

### 18.4 产出（Q129）

```
codeintel query module-calls [--module <name>] [--json] --repo <path>
codeintel export graph --type modules [--format mermaid] --repo <path>
```

- `query module-calls`：模块级调用表——调用方模块 → 被调模块：
  服务.方法 + 行号 + 调用方函数；`--module` 过滤单模块；
  `--json` 结构化 `{calls: [{from_module, to_module, service, method,
  caller, line}]}`；服务端未在仓库内的调用标 `[外部服务]`、
  未知实现标 `[未知实现]`
- `export graph --type modules`：mermaid 模块调用图（模块节点 +
  grpc 边，边标注 服务.方法 计数）

### 18.5 一期/二期范围（Q130）

**一期已交付（bc51b5a）**：
- gRPC 客户端/服务端识别（NewXxxClient / RegisterXxxServer，protoc 惯例）
- modules.yaml 模块边界（查询期计算，改配置无需重建索引）
- grpc_service 节点 + grpc_call / grpc_impl 边
- query module-calls（含 --module / --json）+ export graph --type modules

**二期（backlog，设计已预留扩展位）**：
- **HTTP（REST）模块间调用**：http.Client 调用点识别 + 服务端路由
  （URL 字符串/配置驱动，模式杂）——Q124 传输范围扩展
- **消息队列**（kafka/rabbit 发布订阅）——Q124 同上
- **跨函数客户端传递**（`handle(c)` 内 `c.Method()`）：当前仅函数内
  追踪（grpcClients 为 processFile 局部 map）；需 AST 参数流扩展
  （实参→形参关联客户端对象）——Q125 盲区
- **ServiceDesc 动态注册**（grpc 反射服务）：当前标"未知实现"——
  需识别 `grpc.ServiceDesc` 注册表——Q127 盲区
- **多 go.mod 大仓（2026-08-15 P2-3 已实现）**：递归扫描仓库根下所有
  go.mod（跳过 .git/.codeintel/vendor/node_modules；module 目录内不再
  嵌套扫描）→ `Repository.Modules`/`ModuleDirs`（根在前）；orchestrator
  每 module 单独 packages.Load（按 PkgPath 去重合并）+ scip-go 每 module
  独立索引（index-N.scip）；isInModule 改多前缀判定（任一匹配即项目内）；
  action.ModuleOf 剥离所在 module 前缀（最长前缀匹配 modules.yaml）。
  发现方式：`orchestrator.DiscoverModules`（cli init/update/serve 经
  buildRepo 构造 Repository）。仍不支持：go.work 根（无根 go.mod 时报错
  提示进入模块目录）
- **模块图进前端图探索**（serve 页面模块视图）：当前仅 CLI/export
  输出，无 module 节点落库——Q129 备注

### 18.6 手写 client + gRPC 方法路径调用（Q131–Q134，2026-08-14）

一期（§18.2）识别 `NewXxxClient` 生成 client；另一种常见形态是**手写
client**——不经过生成代码，直接以 gRPC 方法路径发起调用：

```go
conn.Invoke(ctx, "/example.com.pb.Greeter/SayHello", req, resp)  // ClientConn.Invoke：路径在第 2 参
conn.NewStream(ctx, desc, "/example.com.pb.Greeter/SayHello")    // NewStream：路径在第 3 参
grpc.Invoke(ctx, target, "/example.com.pb.Greeter/SayHello", ...) // 旧版顶层：路径在第 3 参
```

- **识别范围（Q131）**：方法路径**字符串字面量**直接提取；**一层赋值链**
  常量传播（`const method = "/..."` / `method := "..."` 后传入）提取；
  更深/动态来源不产边（盲区标注）
- **调用形态（Q132）**：识别 `Invoke`（路径第 2 参）/ `NewStream`（路径
  第 3 参）/ 顶层 `grpc.Invoke`（路径第 3 参）调用点本身——与 conn 来源
  无关、与所在函数无关（自定义封装 client 方法内自动覆盖，零配置）；
  方法名 + 路径格式 `/.../...` 双条件判定（框架无关启发式，Q87）
- **服务标识（Q133）**：路径 `"/<proto包>.<服务名>/<方法>"` 中
  `<proto包>.<服务名>` 为服务标识（proto 包与 go 生成包路径可能不同）；
  grpc_service 节点 ID `symbol:proto:<proto包>:svc.<服务名>`（与一期的
  `symbol:go:<go包>:svc.<服务名>` 区分）；**服务端匹配按服务名末段**
  （路径末段 == RegisterXxxServer 的服务名，protoc 惯例服务名相同）
- **落库（Q134）**：复用 grpc_call 边（kind 不变）——metadata 加
  `method_path`（完整路径）+ `method`（末段方法名）+ line_num；
  `module-calls` 聚合对两种形态统一按 `服务名.方法名` 展示；impl 匹配
  子查询改为按 grpc_service 节点 name 相等（`svc.<服务名>`，跨 ID 前缀）

---

## 19. 路线调整（Q135，2026-08-15）

- **MCP serve 取消**：AI 代理直接使用 CLI 查询命令——全部 query 子命令
  的 `--json` 结构化输出即机器接口契约；TD.md §7 MCP 工具契约不再实现
- **入口可达子图优化降为最低优先级**：构建性能优化待性能基准
  （benchmarks/）数据支撑后再评估；`query unused`（§16）已提供死代码
  量化手段，可作为是否值得裁剪的预判依据

---

## 20. 增量自动触发与性能基准（Q136–Q137，2026-08-15）

### 20.1 增量构建自动触发（Q136）

CLI `update`（全量分析+增量写入）已有；补**自动触发闭环**（TD.md
§5.2/6.2 降级项推进）：

- `serve` 新增 `POST /incremental`：无负载（serve 已绑定 repo）→
  **202 Accepted** + 异步执行 IncrementalBuild（goroutine，变更检测
  复用 `update` 的 git 逻辑）；执行中再请求返回 409（busy）——
  单写者（SQLite）
- 构建结果：写 build_metadata（tool_name=incremental，已有 Save）+
  日志文件（.codeintel/codeintel.log）；不中断 serve
- **Git hook**：`scripts/install-git-hook.sh` 安装 **post-commit**
  hook（本地开发写完即更新索引——post-receive 是推送语义，本地
  主场景 post-commit 更实用）——`curl -s -X POST
  http://localhost:<addr>/incremental` 触发；serve 需先启动
- 索引未构建时（serve 启动校验）不响应 /incremental（404 提示先 init）

### 20.2 性能基准 benchmarks/（Q137）

- `benchmarks/bench_test.go`：对指定仓库（`-bench-repo`，默认 验证仓库）
  跑**进程内** orchestrator.FullBuild，记录：
  - 各适配器耗时（AdapterResult.Duration）+ 总耗时
  - 峰值内存（runtime.MemStats，构建前/后采样）
  - DB 大小（.codeintel/codeintel.db 字节）
- 输出：表格 + `-bench-json` 结构化（供入口可达优化等后续决策的
  基线数据）
- 与验证矩阵分离（`make bench`）；构建目标仓库索引为副作用
  （允许——基准即重建）

### 20.3 触发失败提示与陈旧检测（Q138–Q139，2026-08-15）

- **hook 失败提示（Q138）**：post-commit hook 触发失败不再静默——
  curl 模式连接失败（serve 未启动）在 `git commit` 输出提示
  "⚠ codeintel 索引未更新（serve 未启动？）"；`--direct` 模式
  （install-git-hook.sh --direct）post-commit 直接运行
  `codeintel update --repo <repo>`（不依赖 serve，确定性更新；
  代价 = 每次提交跑全量分析，大仓提交变慢——update 分析成本
  ≈ init，git commit 增量无法裁剪：类型检查/SCIP/SSA 构建均为
  全仓库粒度，文件级增量会破坏跨函数数据流完整性）
- **查询陈旧检测（Q139）**：query 命令启动时对比 build_metadata
  最新 timestamp 与 `git log -1 --format=%ct`——索引早于 HEAD →
  stderr 提示"⚠ 索引可能过期（构建于 X，HEAD 更新于 Y）；运行
  codeintel update"——无论 hook 是否触发都能发现陈旧（兜底）

### 18.7 HTTP（REST）模块间调用（Q140–Q143，2026-08-15）

- **服务端路由表 = 人工配置文件**（Q140）：仓库根 `routes.yaml`（与
  modules.yaml/field-summary.yaml 并列）——路由不靠代码注册调用识别，
  由人维护服务接口清单：
  ```yaml
  routes:
    - path: "/api/orders"
      handler: "internal/svc_orders:(Handler).ListOrders"  # 符号名，构建期解析
      method: "GET"                                        # 可选
  ```
  构建期读取 → 生成 `http_route` 节点（`symbol:go:<handler包>:route.<path>`，
  properties 带 handler 函数 ID + path + method）；handler 解析失败
  （符号不存在）→ 跳过并警告
- **客户端识别（Q141，P1-3 扩展 2026-08-15）**：`http.Get(url)`（URL 第 1 参）/
  `http.NewRequest(method, url, ...)`（URL 第 2 参）/ 
  `http.NewRequestWithContext(ctx, method, url, ...)`（URL 第 3 参——P1-3
  补，同签名此前完全漏识别）——URL 字面量 + 常量传播（复用 §18.6 的
  methodVars/const 机制）+ **常量字符串拼接**（`const base = "https://x"` +
  `base+"/y"`，P1-3 extractStringArg 加 BinaryExpr）；`client.Do(req)`：
  req 由本函数 `req := http.NewRequest(...)` 赋值时追踪（reqVars），
  Do 消费建边但 NewRequest 已建同 URL 边时跳过防重复——请求发出点
  语义仍以 NewRequest 行号为准；req 跨函数来源仍盲区。URL 解析出
  host + path（query 剥离）
- **目标模块判定（Q142）**：**仅路由表路径匹配**（无 hosts.yaml——
  host 由服务部署配置管理，代码不硬编码域名；host 仅记录于 metadata
  作展示）。路径匹配 = 精确 + 前缀（路由 path 以 `/` 结尾或含 `{id}`
  通配 → 前缀/通配匹配，Q143）；匹配成功 → `http_call` 边
  （调用方函数 → http_route 节点，metadata `{url, host, path, method,
  line_num}`）；匹配失败 → http_call 到外部虚拟节点
  （`symbol:http:<host>:route.<path>`，handler 空）→ module-calls
  标 `[外部服务]`（与 gRPC 对称）
- **module-calls 扩展**：查询合并 grpc_call + http_call，输出带
  transport 字段（grpc / http）

---

## 21. P2：跨函数客户端、ServiceDesc、模块图前端（Q144–Q147，2026-08-15）

**包级循环依赖检测不做**（Q147：其他工具职责，如 go list 自带）

### 21.1 跨函数 gRPC 客户端传递（Q144）

一期（§18.2）grpcClients 为函数内局部 map——`handle(c)` 内 `c.Method()`
不归属。扩展为**形参类型识别**（比值流简单可靠）：
- 函数形参类型是模块内 pb 包的 `XxxClient` 接口（类型名匹配
  `New<Xxx>Client` 同款服务名提取）→ 函数内该形参名记入
  grpcClients（服务 Xxx）→ 函数内 `c.Method()` 归属服务
- 实参侧（NewXxxClient 返回值）已有一期覆盖；两条路径合并

### 21.2 ServiceDesc 动态注册（Q145）

`grpc.RegisterService(s, &grpc.ServiceDesc{ServiceName: "pb.Greeter", ...})`
（反射服务/动态注册）不经过 RegisterXxxServer：
- 识别 `grpc.ServiceDesc{ServiceName: "..."}` 复合字面量（ServiceName
  为字符串字面量）→ 发射 grpc_service 节点——标识与手写 client
  合并（symbol:proto:<proto包>:svc.<服务名>，ServiceName 即 proto
  全名）
- module-calls 中该服务 impl 缺失 → 标 `[动态注册]`（与 `[外部服务]`
  区分——服务在本仓库声明但实现未静态识别）

### 21.3 模块图前端展示（Q146）

- serve 新增 `/api/module-calls`（HTTP JSON 透出 action.ModuleCalls）
- 前端新增**模块视图**（assets/web/modules.html + 轻量 G6 渲染：
  模块节点 + grpc/http 边，边标注服务.方法）；serve 首页导航进入

---

## 22. query table 表级数据流聚合（Q148，2026-08-15）

**动机**：理解项目时从"数据库表"反推数据流——表.列虚拟节点（Q97 持久化
映射 + GORM ②）已有，但无表级聚合查询。

**命令**：`codeintel query table <表名> [--json]`；`codeintel query relations <表名> [--json|--format mermaid]`（表间关联）

**表间关联（query relations，Q149）**：无外键时从代码使用方式推断——
该表列虚拟节点沿数据流边（data_flows_to/argument/returns/summary_io/
alias/phi_operand）BFS（上限 12 跳），收集命中其他表（type_string
sql/gorm）的列：A.x 读出 → Scan 写入变量 → 变量作为 B 查询的 WHERE
实参 → B.y 过滤列——数据流链贯通即关联。依赖三块底层：
- parseSQLStmt 提取 WHERE 过滤列（`列 = ?` 按 ? 顺序）
- SELECT 读路径产 filter 虚拟节点（值实参 → 过滤列）
- Scan 摘要（(Row)/(Rows).Scan：接收者值 → out 实参变量，variadic
  解包 + MakeInterface 解包；局部变量读取归一为变量名 ID）
- emitValue 的 Extract 归一到 tuple 值（row 与调用点返回值同 ID）

验证仓库 实测：sq_lite_atom ↔ sq_lite_knowledge_graph（140 条列关联，
6 跳——ingest 同源写入的原子与知识图谱）。

**精度分级（Q150）**：关联按终点虚拟节点 access_kind 分三级——
`query`（终点是 WHERE 过滤列：A 的值作为 B 的查询条件 = 键关联，高置信）、
`write`（同源/间接写入，中）、`read`（间接扩散，低）。GORM Where 摘要：
`(DB).Where("col = ?", v)` 字符串列名剥离 " = ?" 后缀产 filter 节点
（链式 Model 范围对象溯源）。输出排序 query 优先、跳数升序。
**--format mermaid**：列级图（表为子图、列节点、列间边，query 类型
粗线 ==\>）。
**盲区（Q151 已实现部分）**：GORM 读路径（Find/First/Take/Last）已
映射——对象读出产 表.列 read 虚拟节点 + 边（读出值 → 对象，与写反向）；
验证仓库 实测 ListSessions 的 session.id.read 节点产且 s.ID → filter 边
贯通。**查询关联落地（Q152）**：range 循环链已贯通——SSA 层 Field 值字段
读取补基值边 + UnOp MUL 归一放宽（IndexAddr/FieldAddr）+ Where
variadic 实参解包；sqlite 层循环读出桥（BFS 到 ssa_value 桥接同函数
同类型 read 字段节点）+ 同列多节点 Type 取最高。验证仓库 实测：
session.id → chat_message.session_id [查询关联 4 跳]（ListSessions
读出 → Where session_id = s.ID）。已知权衡：同函数同类型字段读被桥
接，session.title/created_at → session_id 也标查询关联（保守语义）。
- 数据源：`kind='field_access' AND is_external=true AND (name=表 OR name LIKE 表.%)`
  （Q97 字符串 SQL + GORM 结构体写路径共用形态）
- 输出：按列名**聚合**（同列多调用点合并一行），每列列出入写入方
  （summary_io 入边 source 值节点剥 slot → 函数 + 行号）
- 行号来源：summary_io 边 metadata line_num（Q148 补 emitEdgeKindLine；
  旧索引缺失时兜底虚拟节点 LineStart）
- 读取方（P0-2 已实现）：**SELECT 读路径解析**——parseSQLStmt 提取
  SELECT 列（去表前缀/AS 别名；`SELECT *` → 表级）；Query/QueryRow/
  Prepare 调用点产 read 虚拟节点（access_kind=read）+ 读边
  （**虚拟节点 → 返回的 rows/row 值**，与写边值→节点反向）；query
  table 输出每列读取方（读虚拟节点出边的目标函数 + 行号）
- 验证仓库 实测：sq_lite_atom 30 个写节点聚合为 10 列，写入方
  (sqliteAtomStore).Create:417 / DeleteOrphaned:492/499

**确认（Q148）**：GORM 结构体写映射（②⑦ applyORMWrite）此前已生效
（验证仓库 216 个 gorm 节点）——早前"验证仓库 无虚拟节点"结论是查询时用
kind 过滤排除了 field_access 的误判，非功能缺失。

**列名呼应收敛（Q153，2026-08-16 3714c98）**：用户对 radar 表关系图的
预期是"只有一条边，就是 session id 那条。其他边会干扰判断"——当时
title/created_at 也连到 filter。两个收敛手段叠加后 query 归 1：

1. **桥接精确化**：range 循环读出桥原为"同函数同类型字段读"全部桥接
   （session.title/created_at 也被桥），收敛为只桥**下游 2 跳可达
   filter 节点的字段读取**（字段节点 → 值 → filter，只有真正进 Where
   的字段）
2. **列名呼应规则**：title/created_at 经对象值共享（EnsureSession 写链）
   仍可达 filter——query 终点判定加列名呼应：外键列名须含主键列名
   （session_id 含 id ✓，title ✗）

结果：query=1，只剩 session.id → chat_message.session_id 一条查询关联。
已知权衡（勿当 bug 修）：列名不呼应的真键关联会被降级为 read（滤噪音
vs 漏真关联的取舍）。测试 fixture 同步改呼应列名（x→y 不呼应会误伤）。

---

## 23. 动态派发补 indirect_write 摘要（Q154，2026-08-16）

**动机**（用户 review 发现）：接口动态分派候选实现内的字段写不回传为
调用方摘要。`Process` 调用 `FeeCalculator.Calculate`（动态 invoke），
实现对 `Order.FinalFee` 的写入不出现在 `Process`（及上游调用方）的
indirect_write——字段写断在接口调用点。

**根因**：动态分支（crossflow.go ⑮）已建候选实现的 argument/returns
边，但**未追加 `funcData.calls`**；间接写闭包（emitSummaries）只消费
`fd.calls`（summary.go:29），因此动态调用的候选实现写无传播入口。
dispatch_to 边在摘要之后生成且不被摘要消费（adapter.go emitDispatches
晚于 emitSummaries）——即使时序反转也缺 callInfo 结构。

**修复**：提取 `recordCallInfo(cc, calleeID)`（原静态路径尾部内联逻辑，
含 argStructPaths/argNames/callLine），动态分支为**每个候选实现**追加
callInfo（calleeID = 候选实现 funcID；实参类型路径与静态路径同源——
动态 invoke 的 cc.Args 即接口方法形参，类型解析一致）。间接写闭包
迭代至稳定：实现 direct → wrapper indirect → 上游 indirect 逐层回传。
INDIRECT_WRITE 边 wrapper → 每个候选实现（动态派发语义：均可能被调用）。

**测试**：TestInterfaceDispatchIndirectWrite——接口 + 双实现（StdCalc/
ExpCalc 写 Order.FinalFee）+ wrapper（接口调用）+ 上游（静态调 wrapper）；
断言实现 direct_write、wrapper/上游 indirect_write、INDIRECT_WRITE 边
wrapper→双实现与上游→wrapper。验证矩阵全绿（12 包 + it + e2e 27 项）。

**权衡**：与 dispatch_to 边一致，所有候选实现都进摘要——真实分派是
运行时选择，摘要层面保守全列（Q93 候选集语义）。

---

## 24. value-trace 递归 CTE 按 (id, dir) 去重（Q155，2026-08-16）

**动机**（用户 review 建议 P1）：value-trace 递归 CTE 的递归行携带
depth/edge_kinds，同一节点每条到达路径产一行并各自展开——汇聚点与环使
行数随深度/路径数放大（同节点多深度行各展开一次，最坏指数）。

**SQLite 限制**：递归 SELECT 禁止子查询引用递归表（multiple recursive
references），无法在展开处按 (id,dir) 去重；UNION 按整行去重，含
depth 的行无法按节点唯一。

**修复（单递归 CTE，depth 入去重键）**：
- `vt(id, dir, depth, kind, seed)`：递归行带 depth，UNION 去重键
  (id, dir, depth)——每节点每深度一行（行数 ≤ 节点数×maxDepth 有界），
  `depth < maxDepth` 截断即递归终止（环安全：每圈 depth+1 直到上限）；
  锚点（seed）双向可展开，锚点输出保持 dir=0 一行；最短深度语义 =
  BFS 队列序首次到达
- go2o 实测修正：初版双 CTE（vt 去重集 + dp 深度）的 vt 无深度限制
  → 148K 节点图上全图扩散（热点 param 节点 2-4 分钟）不可行——深度
  必须留在递归行内限制扩散
- 外层 `GROUP BY dp.id, dp.dir` 取 MIN(depth)；edge_kinds 由
  "路径边序列" 弱化为 "入边类型集合（GROUP_CONCAT DISTINCT + Go 侧
  sortEdgeKinds 排序稳定——server LastIndex 取末段展示不受影响）"
- GetValueTraceMulti（跳板合并）同构改造（vt 全 dir=1 单方向）

**测试**：TestValueTraceConvergeDedup——汇聚图（v0→x 直接 + v0→a→x
绕行）断言 x/y 各一行 + 最短深度；TestValueTraceCycle 保持（环行数
从 ~16 收敛为 2）；既有链/多锚点测试不变。验证矩阵全绿。

**查询计划修正（go2o 实测）**：递归步的 `JOIN vt d ON e.target_id =
d.id` 被计划器选成 `idx_edges_kind`（kind IN 5 值命中 ~10 万行）而非
`idx_edges_target`——每轮 10 万×N 次比较，深度 3 即 2 分钟。加
`INDEXED BY idx_edges_source/target` 强制走端点索引 → 热点节点从
4 分钟降到 0.13 秒（1800×）。三个递归分支（GetValueTrace 反向/正向 +
Multi 正向）均加。

**go2o 实测（Q154/Q155 验证）**：init 27s（148K 节点/152K 边）；
`(profileManagerImpl).SaveProfile` indirect_write 22 个字段（动态
派发回传 ✓）；`(serviceUtil).errorV2#err`（207 入边）value-trace
1549 行、重复 (id,dir)=0、0.13s。go2o 无 go.sum（非 git 仓库）——
tidy 补齐后 init。顺带修复 ⑮ 存量 bug：多返回候选实现无 Return
指令（桩函数）时 `rets[0]` 越界 panic。

**权衡**：同节点多路径从多行变一行（最短深度）——展示更干净；
edge_kinds 无路径顺序（展示用途可接受）。

---

## 25. unused 大仓库性能：EXISTS 子查询 → 预聚合（go2o 实测，2026-08-16）

**动机**：go2o 验证（Q155 延续）发现 `query unused` 全量在 13K 函数
节点上 150 秒超时。瓶颈：GetUncalledFunctions/GetIsolatedChains 每行
4 个 EXISTS 子查询（calls/passes_result + passes_to/dispatch_to/
initializes + var 初始化 data_flows_to LIKE 前缀扫描）——13K 行 ×
子查询 = 5 万次索引查找。

**修复**：预聚合替代逐行 EXISTS——
- `edgeTargetKinds(kinds...)`：一次查询返回指定 kind 边的 target_id 集合
- `varInitFuncs()`：一次查询取 var.* 初始化引用的 func_id 集合
- 主查询只 SELECT 节点属性，Go 侧 map O(1) 标记 called/referenced

**实测**：go2o 全量 unused 从 150s+ 超时 → 0.23 秒（650×），输出
11061 未调用 + 0 孤立链。验证仓库 回归正常。验证矩阵全绿。

**go2o 验证汇总（Q154/Q155/§25）**：init 27s（148K 节点/152K 边）；
动态派发 indirect_write 回传 ✓（profileManagerImpl.SaveProfile 22 字段）；
value-trace 去重 ✓（errorV2#err 1549 行、0 重复、0.13s，索引选择
INDEXED BY 修复）；query table ✓（wallet_log 4 列 + 读取方定位）；
update 非 git 仓库正确拒绝；unused ✓（预聚合后 0.23s）。已知边界：
gof 框架自定义仓储不在 GORM 摘要覆盖内（表虚拟节点少，relations 无
关联输出）；alipay 等包自身编译错误降级跳过。

---

## 26. 通用接口摘要：动态 invoke 外部框架 ORM 映射（Q156，2026-08-16）

**动机**（go2o 验证发现）：go2o 用 gof 框架（github.com/ixre/gof/ext/fw
或模块内复制版 pkg/infra/fw）的 `Repository[M]` 泛型仓储——267 处
`repo.Save/FindBy/Update` 全是接口方法调用（动态 invoke），候选实现
`BaseRepository[M]` 在外部模块——动态派发枚举不到、摘要匹配不上 →
表分析（query table）为 0 张表。gof 的 Repository 底层就是 GORM
（`ORM = *gorm.DB`）。

**设计（用户确认：通用接口摘要机制 + 全方法）**：
- spec 新形态：`iface`（接口全路径）+ `method` + `kind`（write/read/
  filter）+ `where_arg`/`obj_arg`/`id_arg`；field-summary.yaml 可自定义
  （其他框架复制 gof 时开箱即用）
- 挂接：emitCall 动态分支候选为空（外部实现）→ applyInterfaceSummary
- 实体类型：泛型接口实例化（Repository[M]）TypeArgs[0]；非泛型接口
  fallback 对象实参/返回值类型
- 表名：实体 TableName() 方法 SSA Return 常量，fallback snake_case
- 方法映射：Save/Update/Delete=对象写；FindBy/Get/FindList=读出 +
  where/主键 filter（Get 主键列取 pk tag，fallback id）；Count/DeleteBy
  =filter（无读出）
- 内置注册 gof 原版 + go2o 复制版两个路径

**顺带修复**：
- `--verbose/--debug` 全局标志未被 main 从 args 移除 → 子命令 flag 解析
  报错（`flag provided but not defined: -verbose`）——已修（main.go）
- whereColsOf 占位符剥离通用化（= ?/=?/< ?/IN (?)/is null 等形态）

**go2o 实测**：表.列虚拟节点从 6 个 → 1489 个（21 张表：mch_bill/
mm_extra_field/mm_relation/pay_order/sys_log 等）；query table
mch_bill 27 列 + 写入方/读取方精确定位（(billDomainImpl).Generate:319
等）；mm_extra_field 14 列（TableName mm_extra_field 解析 ✓）。
relations 无关联为数据形态使然（filter 值多来自参数而非其他表读出）。

**测试**：TestInterfaceSummaryCustom（自定义 iface spec：write/read/
filter/id/AND 拆分/TableName）+ TestGofRepositoryInterfaceSelfContained
（真实 gof 依赖，tidy 后 init）。验证矩阵全绿。

---

## 27. 间接写嵌套传播 + 调用点粒度 + value-trace 候选标注（Q157，2026-08-16）

**review 三项**（用户给出建议优先级，检查后确认 2 项未修复 + 1 项部分）：

**P0-1 嵌套对象字段传播**（未修复 → 修复）：实现写 `Order.FinalFee`，
wrapper 实参 `*OrderModel`（含 Order 嵌套字段）时类型匹配只比较实参
结构体（OrderModel）与字段属主（Order）→ wrapper 间接写缺失。
修复：`ownerTypesOf` 展开实参类型的嵌套 struct 字段 owner 类型集合
（OrderModel → {OrderModel, Order}，深度上限 3，指针/切片解包，去重），
recordCallInfo 的 argStructPaths 用展开集合——嵌套字段写经外包裹传
匹配。

**P0-2 callLine/callArg 粒度**（未修复 → 修复）：indirect 按 fieldPath
去重后复用**首次**保存的调用点——同函数两处调用同一 callee 写同字段
时，两条 INDIRECT_WRITE 边都回连首处。修复：indirect 键改
`indirectKey{fieldPath, callLine}`（字段 × 调用点粒度）；摘要行仍按
字段去重取代表；INDIRECT_WRITE 边 meta 从该边调用点的条目取（边 ×
字段粒度）。

**P1 value-trace 性能/候选标注**（性能已修复）：Q155 的 (id,dir) 去重 +
INDEXED BY 后 go2o 热点写点 --max-depth 2 = 0.05s/27 行（review 观察
的 21s/13KB 为修复前）。**候选混入标注**（未做 → 实现）：GetDispatchTargets
查全部 dispatch_to 边 → action.ValueTrace 叠加标记行所属函数
DispatchCandidate/Origin/Confidence；CLI 文本 `[候选 register 0.9]`、
--json `dispatch` 字段。

**测试**：TestIndirectWriteNestedOwner（动态接口 + 实现写嵌套字段）、
TestIndirectWriteCallLinePerCall（双调用点边各带 call_line）、
TestValueTraceDispatchMark（dispatch 边 → 行标注）。验证矩阵全绿。

---

## 28. gof 原生 SQL/ORM 映射 + pay_order 键关联贯通（Q158，2026-08-16）

**动机**（用户问：pay_order 无关联——怎么找支付方/商家信息）：go2o
会员/商户仓储用 gof 原生形态——`m.Connector.ExecScalar/ExecNonQuery`
（SQL 字符串，PostgreSQL `$N` 占位符）+ `orm.Save(o, entity, pk)` /
`orm.Orm.Get(id, &e)`——均无摘要 → mm_member 等主表无虚拟节点 →
pay_order.buyer_id 链断。

**修复链**：
1. `whereColRe` 支持 `$N` 占位符（`= $1` 形态；go2o 用 pg）
2. **接口摘要 kind=sql**：gof db.Connector 接口（ExecScalar/Query/
   QueryRow 读 + ExecNonQuery 写）——SQL 在 Args[0]（无 receiver），
   applySQLSummary 参数化 sqlArg
3. 接口摘要**候选非空也触发**（embed 提升方法的候选无函数体不产边——
   go2o Connector impls=23 但全是提升方法）
4. `orm.Save` 包级函数（静态）spec：ORMWrite ParamIndex=1
5. **applyORMWrite/Read 表名 TableName() 优先**（payment.Order →
   pay_order，此前 snake 类型名 "order" 错）
6. read 分支支持 ObjArg 输出对象实参 + MakeInterface 解包（orm.Orm.Get）
7. **IDArg 值下标修正**（主键 filter 值 = id 实参，非 where+1）
8. whereColsOf：正则拆 AND/OR（多行条件）+ ORDER BY/字面量条件剥离
9. SELECT 列跳过聚合函数（COUNT(1) → 表级读）

**go2o 实测**：sql 表 0 → 40（mm_member/mm_account/mch_merchant 等）；
pay_order 从"无关联"→ 4000 条（含 query 键关联：id → mm_account.
member_id 10 跳）；mm_member 3 条 query（id → 其他表 id/member_id）。

**回答用户问题**：pay_order 的支付方/商家信息在代码里经
`memberRepo.GetMember(BuyerId)`（→ orm.Orm.Get → mm_member 主键读）
与 seller_id 对应商户查询——键关联链现在贯通（buyer_id 值流 →
GetMember 实参 → mm_member.id filter）。测试：TestWhereColDollar +
TestInterfaceSQLSummary（$N + 接口 SQL 形态）。验证矩阵全绿。

---

## 29. ER 图外键语义过滤：丢弃主键互查噪音（Q159，2026-08-16）

**动机**（用户 review）：ER 图（query 键关联）大量 `id→id` 边——业务
系统不自增主键互查（B 表不会拿自己的自增 id 去关联 A），`id→id` 是
BFS 对象值共享桥接噪音。

**根因**：BFS 从本表**每列**独立出发（id 与 buyer_id 都是起点）——各自
命中对端表 filter → 主键 id 起点与真实外键列起点并存。

**修复**（GetTableRelations 收集后统一过滤）：
- `FromCol == id && ToCol == id` 一律丢弃（主键互查不存在）
- 同目标列多起点时外键形态列（xxx_id）优先——主键 id 起点丢弃
- 保留形态：`A.xxx_id → B.xxx_id`（业务关联键：order_no/parent_id/
  member_id/item_id）、`A.id → B.xxx_id`（主键被外键引用查询：
  mm_member.id → mm_account.member_id）、`A.xxx_id → B.id`（外键查主键）

**go2o 实测**：query 键关联 122 条 → 21 条（20 表对）——会员域各表
member_id→mm_account.member_id、category.parent_id↔product_category
（自引用）、sale_sub_order.order_no→order_list.order_no（2 跳高置信）、
商品域 item_id→snapshot.item_id 等。ER 图脚本 tmp/er_diagram.py。

## 30. 全库关联单次查询：query relations --all + export relations（Q160，2026-08-16）

**动机**（用户）：ER 图验证后确认——AGENT 拿全库表间关联需遍历全部表
逐次 `query relations`（~40 次 CLI 调用），要求一次查询拿全库。

**实现**：
- `sqlite.Repo.GetTables()`——枚举外部 gorm/sql 虚拟节点表名（去重）
- `sqlite.Repo.GetAllTableRelations()`——遍历 GetTables 调
  GetTableRelations，合并去重（同 from/to 列对取 hops 最小 + Type 最高
  query>write>read），按 from/to 稳定排序
- CLI：`query relations --all [--json|--mermaid]`（无需表名参数，cmdQuery
  target 检查放行）、`export relations [--out x.json]`（{"relations": [...]}）
- action 透传：`RelationsAll()`

**性能**（go2o 148K 节点实测）：顺序遍历 2m34s（40 表 × 每表 BFS 12 跳）。
曾试 8 路并发 → 5m53s 反而劣化：SQLite 连接池锁竞争 + 3.5G 低内存 swap
（sys 时间 4 倍）。保持顺序。

**验证**：go2o 全库 42596 条关联（query 键关联 21 条，与 ER 图/源码验证
结果一致）；单元测试覆盖聚合去重（正向 query + 反向 read）。

**边界**：全库 read/write 关联量级大（4 万+），AGENT 建议按 type 过滤取
query 键关联；耗时 2.5 分钟级——适合批量分析而非交互。

## 31. 动态候选溯源：边级元数据 + value-trace 标注/过滤 + 摘要 origins（Q161，2026-08-16）

**动机**（用户 review 剩余问题）：
1. 摘要来源折叠——function_field_summary 对 (function_id, access_kind,
   field_path) 唯一，上游函数目标字段的 indirect_write 只显示一个来源行
   （"置零"分支），动态实现写入的来源丢失
2. 追踪精度保守——从 Payment 分支具体写点追踪仍出现 SppRefundMdr（不在
   PaymentMdrFee 的 dispatch_to 候选内）；动态 argument/returns 边未携带
   候选信息，value-trace 无法区分必达/候选路径

**设计**（用户确认：展示 + --min-conf 过滤都做；origins 独立表）：
- **A. 动态边候选元数据**（crossflow.go emitCall 动态分支）：fieldExtractor
  缓存 collectDispatchRegistrations（一次扫描）；argument/returns 边
  metadata 加 {interface, candidate_origin: register|enum, confidence:
  0.9|0.7}（注册点命中优先，逻辑同 emitDispatches）
- **B. value-trace 边级候选标注 + --min-conf**：GetValueTrace 递归 CTE
  WHERE 加剪枝（metadata.candidate_origin 存在且 confidence < N → 不展开）；
  SELECT 补到达行的候选边信息（EdgeIface/EdgeOrigin/EdgeConf）；CLI
  `--min-conf N` 默认 0。Q157 函数级标注保留，边级合并展示
- **C. 摘要 origins 独立表 summary_origins**（schema v3）：列
  (function_id, access_kind, field_path, call_line, callee_id) UNIQUE；
  origin/confidence 查询期从 dispatch_to 边 join（复用 Q157
  GetDispatchTargets——callee 是候选实现时自然带出）；emit 在
  INDIRECT_WRITE 边循环收集；query fields 展示多来源

**影响**：schema user_version 2→3——验证仓库（验证仓库/go2o）须
clean --force + init 重建；value-trace SQL 每步加 json_extract 判断
（metadata 多 NULL，实测确认开销）。

**场景树检查**（举一反三）：
- A 动态边：Call/Go/Defer 三形态共用动态分支（Go/Defer 单测确认）；
  单/多返回 + Extract 拆解均带元数据；多候选各自判定 origin
- B value-trace：dir=0 标注到达端（argument 入边 target / returns 到达
  调用点结果）；dir=1 出边场景与 edge_kinds 语义一致（链首不标注）；
  minConf 剪枝两方向 + seed 双向 + NULL/无候选 metadata 恒放行；
  性能无感知（go2o 44ms，json_extract 开销可忽略）
- C origins：多候选实现写同一字段保留全部来源（每条 callInfo 一条——
  用户"置零分支折叠"场景确认解决，ssa 单测断言两候选）；外部摘要
  无调用点不产 origins；deleteFiles 级联删 origins（FK CASCADE）
- 已知边界（与既有行为一致，勿当 bug）：增量更新陈旧 summary/origins
  行残留（INSERT OR IGNORE 语义，全量重建才彻底清理）；GetValueTraceMulti
  （生命周期跳板）无候选标注/剪枝；export graph mermaid/dot 不展示候选

## 32. 分析流程清单与内存检查（Q162，2026-08-17）

**全部分析流程**（go2o 148K 节点实测，heap 打点）：

| 流程 | 阶段 | 内存特征（go2o） | 优化状态 |
|---|---|---|---|
| 全量构建 init/reindex | 1. ResetGraphTables（SQLite DROP+CREATE） | 无 | — |
| | 2. loadPackages（go/packages：模块内包 AST+types 全量） | **1.26G（live 主体）** | 必需（SSA/标识符/字段提取依赖），不可释放 |
| | 3. ssautil.Packages + 模块内 sp.Build（SSA IR） | 并入 2 后 ~1.3G | 需保留到 emitDispatches |
| | 4. 释放非模块包 AST/TypesInfo | 防御性（./... 加载集均模块内） | 已实施 |
| | 5. buildIdentIndex（标识符 map）+ buildAssignTargets | +39MB | computeAliases 后置 nil（已实施） |
| | 6. loadSummaries（yaml） | 小 | — |
| | 7. emitFunction 循环（逐函数字段提取/跨过程/动态边） | +285MB（dispatchRegs 提升后；此前每函数全 prog 扫描 → 2697MB） | **dispatchRegs Index 级共享（已实施，-1G）** |
| | 8. computeAliases → emitSummaries（indirect 闭包） | a.fd/aliasRes 消费后置 nil（已实施） | — |
| | 9. emitGlobalInit + emitDispatches | +110MB | — |
| 增量构建 update | 与全量相同分析 + keep 过滤写入 | 同全量（分析全跑） | — |
| 查询 value-trace | 单递归 CTE（SQLite 侧） | 44ms，内存有界 | — |
| 查询 relations 单表 | 每表 BFS visited map | 小 | — |
| 查询 relations --all | 顺序 40 表 BFS 聚合 | 时间 2.5min，内存复用 | — |
| 查询 unused/summary/export | 预聚合 SQL / AllSummaries 读入 | 小 | — |
| serve | HTTP + 前端静态 | 小 | — |

**峰值构成**（go2o init）：Load+SSA ~1.3G（live 主体）→ 分析阶段 +0.4G → live ~1.7G；
RSS 峰值 = GC 目标（默认 GOGC=100 → 2×live）≈ 3.2G。

**已实施优化**（累计 -29%，3.37G→2.39G；耗时 -6%）：
1. **dispatchRegs Index 级共享**：Q161 缓存误放 extractor（每函数新建）
   → 每函数全 prog 扫描注册点（map 分配+扫描）；提升到 Adapter 级一次
2. **释放时机**：idents/assignTargets 在 computeAliases 后、a.fd/aliasRes
   在 emitSummaries 后置 nil（GC 回收）
3. **构建命令 SetGCPercent(40)**（init/reindex/update）：2×live → 1.4×live；
   查询命令不受影响
4. 非模块包 AST/TypesInfo 释放（防御性：多 go.mod 场景的依赖包）

**不优化项**（理由）：Load 的 AST/types 为分析必需；SSA IR 保留至
emitDispatches；CLI 单进程生命周期（Index 返回即退出）；查询流程
CTE/BFS 有界（value-trace 44ms）。

## 33. 摘要 origins 多字段遗漏 + value-trace 父容器越界修复（Q163，2026-08-17）

**问题一：来源遗漏**（review）——emitSummaries 的 INDIRECT_WRITE 循环
命中第一个匹配字段即 break：ApplyPaymentFee 写 Fee/SettledFee/Tax 时
ProcessInvoice 的间接写 origins 只保留首个字段，其余字段来源为空。
修复：不 break，每个匹配字段都记 origins（表 UNIQUE 四键已去重）；
meta 调用点信息只设一次。回归：fill 写三字段、process 调 fill，断言
三字段均有 origins。

**问题二：追踪越界**（review）——从 Invoice.SettledFee.write 追踪
可进入 RefundSource 相关实现。根因链：
1. valueTraceFilter 双向 instance_path 前缀匹配（叶子回退父容器）
2. "当前节点是值节点时邻居字段无条件放行"（值节点邻居字段无 ctx 限制）
修复后的过滤语义（valueTraceFilter）：
- 字段访问邻居：full_path == anchorCtx（精确）；--include-container
  显式开启双向 instance_path 前缀扩展
- 值跳板：反向放行任意 read（值来源——跨函数链 cfg 容器读/phi 合并）、
  正向放行任意 write（值使用——拷贝链 src.ID→dst.ID）
- 对象锚点（ctx=''）放行全部字段；is_external（表列）恒放行
- **越界拦截靠候选边默认剪枝**：CLI value-trace 默认 minConf=1.0
  （候选边不展开——RefundSource 接口调用路径不可达）；显式
  --min-conf N 开启候选（Q161 语义保留）
- **候选标记路径累计**：递归 CTE 带 (c_iface, c_origin, c_conf) 状态
  列——经过候选边时更新、否则继承父状态（候选标记不被后续普通边
  覆盖）；锚点 seed 行自身为起点不累计

**验证**：默认从 SettledFee.write 不出现 RefundSource（go2o 实测
候选 param 反向 ctx 不可达/--min-conf 0 可达）；--include-container
时容器读放行且标候选；跨函数链/拷贝链/对象锚点回归全绿
（TestCLIFullFlow/TestFieldPrecisionSelfContained）；12 包 + it +
e2e 27 项。

**补充测试**：集成 TestValueTraceContainerBoundarySelfContained
（Payment/Refund 双接口端到端：默认 RefundImpl 不可达、--min-conf 0
可达且标注）；CLI 单测 TestValueTraceIncludeContainerCLI（flag 解析 +
默认剪枝/显式开启）；ssa 单测 TestDispatchOriginsMultiField（三字段
origins 全保留）。

## 34. 构建管线进度日志与复杂度优化（Q164–Q171/Q174，2026-08-16/17）

**Q164–Q167 阶段进度日志**（背景：用户在大仓库 reindex 实测 **14G 内存 +
20 分钟未结束**——定位需要先能看到执行到哪一步）：

- **Q164/Q165（e3d8bdc/2a34f75）**：构建阶段打点（begin/end，每阶段
  耗时 + 内存），写入 `.codeintel/codeintel.log`（stdout/stderr 保持
  干净，用户明确"不用输出到 stderr，写到日志文件就够了"）。教训：
  begin 日志必须**在调用前**打印（初版放调用后，"→ X..." 打出时 X
  已完成，进度误导）
- **Q166 细粒度（c1d6804）**：黑盒阶段拆细——emitFunction 按包打点、
  emitSummaries 按迭代轮次、computeAliases 按函数计数（AllFunctions
  只接受 Program，需全量遍历后按包分组）
- **Q167 总量进度（752fef4）**：build progress done/total/percent——
  一开始就输出总函数数，逐包百分比

**Q168 动态规划/增量传播思想的三处优化 + 一个关键写库 bug 修复**：

1. **emitSummaries worklist 化**（O(D×V×E) → O(E×W)）：原"迭代至稳定"
   每轮全图遍历（D=传播深度，调用图深/环多时轮数爆炸）；改为反向
   调用索引 + pending 增量队列——callee 新增写只传播给调用者一次，
   单调性保证收敛到相同不动点（语义等价，全部间接写测试通过）
2. **dispatchOriginOf O(1) 判定**：注册命中按 (iface, candidateKey)
   预处理 map（原逐调用点线性扫描注册点）
3. **细粒度进度日志**：按包/按轮次/按函数计数 + 总量百分比
4. **★ 关键 bug：flush 后 batch 未重置**——batch 一旦某维度 ≥1000，
   后续每个 item 都触发一次 flush（每 item 一个事务）——13000 条 →
   35s 写库事务风暴；**这大概率就是用户大仓库 20 分钟 + 14G 内存的
   主因**（go2o 4:40 里写库占大头）。修复：flush 后 batch = newBatch()
   ——500 函数 fixture 39.5s → 122ms（320 倍）；5000 函数 × 10 字段
   1.34s

验证：12 包 + it + e2e 27 项全绿；自建 fixture（深链/宽×深）对比。

**Q169 按包并发**：emitFunction 循环按包并行（并发上限 min(核数,8)，
GOMAXPROCS=1 可退串行）——包间无共享可变状态：a.fd 由互斥锁保护
（读写 funcData）、fallbackTotal 改 atomic、emit 走 channel 并发安全、
dispatchRegs/idents/specs 只读共享。自建 20 包 × 1000 函数 fixture：
并发 187ms vs 串行 322ms（1.7 倍），符号数一致。

**Q170 --workers 并发参数（5aabff3）**：并发度命令行可配（默认 1 =
串行）。CLI `--workers N` → orchestrator SetWorkers → ssa.Adapter 字段，
统一走 sem 并发路径（workers=1 即串行效果）。go2o 实测 **workers 4
最优**（2.65 倍），8 在低内存机器（3.5G）反慢——内存压力。

**Q171 写库双缓冲（1e53bbe）**：用户问 orchestrator:348（写库消费循环）
能否并发——答：**SQLite 单连接写锁串行，写端并发无收益**（多写协程
只会互斥排队）；改为**双缓冲解耦**（flush 独立协程，消费不阻塞主流程）
+ BatchSize 1000 → 10000。

**Q174 按函数分块 worker pool（922bb5a）**：背景：用户 `--workers 10`
实测"跑不了"——复现结论是 **/tmp 磁盘满**（`Disk quota exceeded` 写
丢弃）导致的符号数不一致，非并发 bug；但暴露单慢包长尾（68 函数
2m53s = 2.5s/函数）与 Amdahl 串行段。实施：按函数分块（**每块 200 不
跨包**）+ **大包倒序**（慢包先调度）+ **backpressure 采集**（producer
阻塞时间）。go2o 实测 emitFunction 5m19s → 2m0s（workers 4），总
5m25s → 2m5s。

## 35. trace-backward --follow-indirect（Q172，2026-08-17）

**根因**（review）：trace-backward 反向起点限定当前函数内真实 field_access
节点——对只有 indirect_write（无本函数字段访问）的函数起点为空，结果必空；
indirect_write 是函数级 caller→callee 摘要，不能直接进 CTE。

**实现**（按 review 方案，不改变默认语义）：
- `trace-backward <field> --func <f> --follow-indirect`：先沿
  summary_origins 递归解析调用链（outer → inner → 真实写者，BFS 集合），
  收集链上函数的 field_access 写节点作起点，再执行反向 data_flows_to
  遍历（赋值来源）
- 默认（无 flag）：行为不变（当前函数内产生链）
- 链解析在 Go 侧（summary_origins 查询），多起点反向 CTE 一次遍历

**验证**：outer(t)→inner(t)→fill(t.A=100)：默认空、--follow-indirect
返回 fill 写点 t.A (9) + 赋值来源 100:int；sqlite/CLI 单测 + 12 包 +
it + e2e 27 项全绿。

## 36. XORM 支持（Q175，2026-08-17）

**正确性**（review）：Settlement Service 用 XORM——表/列虚拟节点过滤
限定 type_string IN ('gorm','sql') → relations 为空。实现：
- **XORM 链式形态**：Engine.Table(name) 记录链式表名（extractor
  chainTables map[ssa.Value]string）→ Session.Where/Find/Get/Update/
  Insert/Delete 表名查链（spec.ChainTable）
- **iface spec 扩展**：kind=table（整表节点）、type（type_string
  gorm/xorm）、chain_table（链式表名）——内置 xorm.io/xorm 路径 +
  用户 yaml 可自定义
- **entityTypeOf 解 slice**：Find(&list) 输出切片取元素类型
- **repo 过滤加 'xorm'**：relations/table 枚举识别 XORM 节点

调试教训：临时调试打印需补 import（crossflow.go 缺 fmt/os 导致
编译失败——测试从未执行）；spec 匹配成功的假象来自"测试二进制
没编译"。验证：TestXORMSummarySelfContained（链式表名/filter/read
节点 type=xorm）+ 12 包 + it + e2e 全绿。

## 37. 包级分析缓存（Q176，2026-08-17）

**目标**：init/update 时跳过未变更包的分析（emitFunction 是大头），
从缓存文件加载产物直接写库。

**缓存内容**（每包一个文件 `.codeintel/cache/<sha256(pkgPath)>.json`）：
- 节点/边（emitFunction 产物——CodeEntity/Fact）
- 函数摘要 fd（funcData——emitSummaries/computeAliases 的全局输入，
  未变更包不分析时必须缓存才能保持全局闭包完整）
- 元数据：格式版本 + 包源码 hash（CompiledGoFiles 内容 sha256）

**失效键**（Q181 确定机制，三层自动失效，无需手动清理）：
1. 本包源码内容 hash（CompiledGoFiles sha256）
2. **分析器版本**：缓存文件记录 analyzer 字段 = 分析逻辑源码内容 hash
   （internal/infrastructure/ssa/ 生产文件 go:embed 编译时快照，
   进程内 once；Q183 取代 Q181 的二进制 hash）——只有影响索引产物
   的分析逻辑变化（含未提交改动）触发失效；CLI 输出/前端/日志等
   无关改动（即使 rebuild）不触发重建。此前（Q181）用二进制 hash，
   任何 rebuild 都全量失效——过度；更早只按源码 hash，验证仓库 曾命中
   Q178 前旧逻辑缓存（receiver 数据边全部陈旧）
3. 缓存文件结构变化 → pkgCacheFormat 递增

**重建场景与范围（Q182 区分）**：
1. **代码发生变化**（包源码 pkg_hash 失效）→ **局部**：update 增量
   （全量分析 + 只写变更文件）
2. **codeintel 新特性**（analyzer 变化）→ **全局**：update 检测全局
   marker（`.codeintel/cache/analyzer`，FullBuild 写入）与当前二进制
   hash 不匹配 → **自动降级全量重建**（增量写库范围仅变更文件，无法
   让新特性在未变更包上生效）。无 marker 的旧库同样降级（保守）。

已知边界（未覆盖）：依赖包签名变化（本包源码未变但依赖 API 变了）
——后续可加直接依赖包 hash 组合。

**流程**：Adapter.Index 按包处理——hash 命中 → 加载缓存 emit + fd
合并进 a.fd；未命中 → 现有分析 + 写缓存。init 也受益（同代码重复
重建秒级）。缓存加载走 emit 通道（orchestrator 的 keep 过滤天然
丢弃未变更包产物——增量写入语义不变）。

**不缓存**：SSA 构建（内存态、非大头 36ms）、loadPackages（Go
build cache 已覆盖）、computeAliases/emitSummaries（全局依赖，
每次重算但输入 fd 从缓存加载）。

## 38. relations 性能优化：内存图 BFS + 结果缓存 + CLI 过滤（Q177，2026-08-17）

**目标**：query relations 从逐节点 SQL 改为一次加载内存图 BFS（go2o 实测
--all 数分钟 → 4.8s，单表首次 0.78s / 缓存命中 39ms）。

**① 内存图**（`relations_graph.go`）：
- `loadRelationGraph` 两条全表查询（边 15 万 + 节点 15 万，~40MB）：
  - 全部边（kind 分流）→ dataAdj（数据流边双向，BFS 主边）/ allAdj
    （全部边双向，循环读出桥 2 跳检查——桥 EXISTS 不限定边 kind）
  - 全部节点元数据（access_kind/type_string/func_id/full_path/is_external）
- `readsByFunc` 函数 → read field_access 节点索引（桥候选 O(1)）
- BFS/bridge/byNode/Q159 过滤全部内存等价复刻旧 SQL 语义
- **顺带修复两个旧 bug**：
  - byNode 漏 xorm（只认 sql/gorm）→ xorm 表关联全丢（Q175 残留）
  - 同列多节点 Type 升级只处理 query（write 不覆盖 read）→ 结果依赖 map
    遍历顺序不确定（go2o 实测 3163 条 read↔write 漂移）→ 改 rank 比较
    （query > write > read），与 --all 合并逻辑一致，输出确定性

**② --memory 模式**（大仓库防爆内存逃生口）：
- `--memory full` 强制内存图 / `--memory sql` 强制逐节点 SQL（旧实现保留
  为 `relationsForSQL`，含 OR 邻接查询）/ 默认 auto
- auto：build_metadata 缓存规模（Nodes/Edges，构建时写入——**不每次
  COUNT**），节点 >50 万或边 >80 万走 SQL 路径（3.5G 机器安全线）
- schema v4：build_metadata 加 nodes_count/edges_count 列

**③ relation_candidates 缓存**（schema v4 新表）：
- 键：build_id + (from_table, from_col, to_table, to_col)；`from_col=''`
  为 marker 行（标记"该表已计算过、无关联"，避免无关联表每次重算）
- 单表查询：缓存命中直接返回（与实现模式无关）；未命中现场算 + 写缓存
- --all：全量重算（内存图一次加载）→ DELETE + 全表 marker + 真实行重建
- build_id 变化（增量 update）→ 全缓存自然失效

**④ CLI 过滤**：
- `--type query|write|read`（可多次/逗号分隔）；默认 query + write
  （read 低置信间接扩散隐藏）——全库 42596 条分布 write 34373 / read 8202
  / query 21，read 是主要噪音源
- `--max-hops N`（0=不限）/ `--max-results N`（0=不限）
- 过滤在 CLI 层（缓存与 export 保持全量）

**验证**：go2o 新旧结果对比——key 集合完全一致（0 独有），3030 条差异
全部为 read→write rank 升级（旧实现不确定性修复）；新实现两次运行完全
一致。单表缓存命中 39ms。schema v4 需 clean + 重建（go2o/验证仓库 已重建）。

**Q177 追加修复（大库验证中发现）**：
- 桥 2 跳检查改为**定向出边**（allOut）——旧 SQL EXISTS（e1.source_id =
  n2.id）是定向的；内存版最初用双向邻接导致桥过度宽松（go2o 内存 vs
  SQL 路径差 3368 条 write 关联）。fixture 全正向边未暴露，大库对比
  才定位。教训：**内存重写 SQL 时方向语义（定向/双向）必须逐条核对**
- SQL fallback（relationsForSQL）的 Type 升级同步为 rank 比较（旧逻辑
  只升级 query——恢复旧代码时未同步内存版修复，两路径差 3368 write）
- 修复后 go2o 上两路径完全一致（33995 条、0 差异）；两次重建的库内容
  微小差异（边差 3 → 关联差 759）为 degraded 构建非确定性（既有问题）

**Q177 追加修复 2（P2）：跨批 FK 冲突丢边**——重建非确定性根因
- 现象：go2o 三次 clean+init 边数 156217/156214/156217（节点恒 152211）
- 机制：并发构建（--workers>1）边批先于其端点节点批落库 → 外键冲突 →
  SaveBatchStats 静默跳过（SkippedEdges++）→ 每次重建丢不同边（丢哪条
  取决于 flush 调度时机）→ 非确定性。节点无 FK 依赖故节点数稳定
- 修复：FK 失败项（边/摘要/来源）收集进 Failed* 返回；orchestrator
  flush 收集 → runAdapters 尾部（flushWg.Wait 后，全部节点已落库）
  统一重试 retryFailedFK；重试后仍失败的（真缺节点，如 Git 追踪到
  未索引文件）才计入 SkippedEdges
- 顺带发现：go2o 源码目录非 git 仓库 → git 适配器每次降级（degraded
  的 error_message = "git log failed"），与丢边无关但会显示降级警告

## 39. go2o ER 键关联 21 条全量源码验证（2026-08-17）

**背景**：P0/P2 修复后 go2o 索引完整（边 164594，status=success——git init
后不再 degraded）；21 条 query 键关联逐条读源码验证"终点列是真实查询条件
且与起点列同业务键"。**21/21 全部通过**。

按终点分组的证据（文件:行 = 终点列为查询条件的位置）：

| 关联（from → to） | 查询条件证据 |
|---|---|
| order_list.order_no ↔ sale_sub_order.order_no（双向 2 跳） | order_repo.go:228 `SELECT id FROM sale_sub_order where order_no= $1`；:230 同值查 order_list |
| 7 表 member_id → mm_account.member_id（flow_account_log/balance_log/block_list/extra_field/integral_log/levelup/relation，7-8 跳） | member_repo.go:379 `m._orm.Get(memberId, e)`（GORM 主键=member_id）；:736 `UPDATE mm_account ... where member_id= $6` |
| mm_member.id → mm_account.member_id（12 跳） | account.go:98 `a.rep.GetAccount(a.member.GetAggregateRootId())`——member 聚合根 ID 即 mm_member 主键 |
| image/online_shop/product/sku/trade_snapshot 的 id/item_id → snapshot.item_id（8-12 跳） | item_repo.go:231 `i.o.Get(itemId, e)` 主键查；:103 `GetItemBySkuId`（"SKU-ID为商品ID"） |
| message.sender_id / to_role → msg_list 同名列（8 跳） | mss.go:102 `WHERE ... sender_id= $4 AND to_role= $5` |
| category.parent_id → product_category.parent_id（8 跳） | category_repo.go:88 `DELETE FROM product_category WHERE parent_id= $1`（删分类用其 id 删子类） |
| promotion_info.type_flag → pm_info.type_flag（12 跳） | promotion_repo.go:100 `SELECT id FROM pm_info WHERE goods_id= $1 AND type_flag= $2` |
| rise_day_info / rise_log.person_id → rise_info_value.person_id（8 跳） | personfinance_repo.go:49 `p.o.Get(id, e)` 主键查 |

**方法**：filter 节点定位（nodes 表 access_kind=filter）→ 读源码确认查询条件
→ value-trace/调用点确认值与起点列同业务键。两处旧标注（er_verified.py 的
SWITCH 换轨：category/message/promotion_info/rise 系列）在新索引下核对后
仍成立（换轨是 from 列标注偏差，终点 filter 均真实）。

**环境变更**：go2o 已 git init + commit（7fbacae）——构建状态 success
（此前无 .git 导致 git 适配器每次降级 degraded）。索引重建 13.85s
（Q176 包缓存）；--all 4.8s，relation_candidates 缓存命中 15ms。

## 40. SelfContained 集成测试迁移为单元测试（2026-08-17）

**背景**：integration/ 的 22 个 SelfContained 测试（fixture 自建、断言全为
SSA/sqlite 产物）本质是单元测试——却依赖 scip-go + CLI 全管道，且带
integration tag（make test 不覆盖）。按"单元测试与实现同目录"标准迁移
到 internal/infrastructure/ssa/，随 make test 覆盖。

**迁移机制**（工具 tmp/ast_split/migrate.go，go/ast 结构化变换）：
- 语句级识别替换：writeFile(t, Join(dir, path), content) → indexFixtureRepo
  files map；dir := t.TempDir() / runCLI init / sqlite.Open / NewRepo 删除；
  runCLIOut query trace-forward/backward/value-trace/fields → repo 直接调用
- 断言替换：CLI 输出文本 contains → traceHas（rows 的 Name/FullPath/FuncID）/
  ffsHas（字段摘要）/ vtCandHas（EdgeOrigin 动态候选标注）
- module 前缀统一 example.com/mtest（源码、yaml iface/func 路径、裸包名
  "dyncand.Writer" 形态全部替换——dispatchRegs 按 Repository.Modules 过滤，
  fixture go.mod 必须匹配）
- minConf 语义保留：value-trace 默认 1.0（剪枝），原 --min-conf 0 才展开候选

**遗留修复**：indexFixtureRepo 落库补 summaries（原丢弃导致 function_field_summary
查询为空）；db.Query/QueryRow 残留 → repo（Repo 嵌入 *sql.DB）。

**结果**：20 个迁移测试全绿；文件全部 ≤300 行（trace_object 216/trace_chain
224/vt_trace 160/vt_dispatch 296/orm_chain 222/migrated 114）；integration
剩余为真集成测试（CLI 全流程 + scip），TestCLIFullFlow 拆 Part1/Part2。

## 41. relations 降噪体系（Q195–Q198，2026-08-18）

**背景**：全量 relations（go2o 41142 条）噪音大——全列 INSERT/UPDATE 的
列爆炸、6-10 跳长链失真。Q195 起按"跳数上限 + 聚合"两级降噪，全部
relations 出口统一应用。

**Q195 降噪（dedupRelationNoise，全部出口统一）**：
- ① 跳数上限：query/write/read 各 4 跳（0=不限制）
- ② 聚合：同 from 字段 → 同 to 表的多列（全列 INSERT/UPDATE 列爆炸）
  只留 hops 最小一条；**query 列级保留**（键关联每列独立有意义）
- Q196：query 也套跳数上限（此前保留长链）；`--include-long-query` 查看
- Q197：三类跳数可配置 `--query-max-hops/--write-max-hops/--read-max-hops`
  （0=不限制；-1=未传用默认 4）；网页版 `/api/er?q_hops/w_hops/r_hops`
- Q198：自关联（from==to）兜底丢弃（主机制 BFS 已排除，防回归）

**聚合细则（Q202b 补充）**：write 且目标列以 `id` 结尾（外键列
res_id/role_id）**不聚合**——每个外键列独立真实关联；非外键列（列爆炸）
按 字段→表 聚合。

## 42. 跨函数 write 精度链与缓存键版本化（Q199/Q200/Q202 系列，2026-08-18）

**Q199**：跨函数 write 丢弃——对象整体传递 ≠ 字段值流入（argument/returns
经过的链上 write 终点无字段级证据）。同时引入 **relationsAlgoVersion**：
relation_candidates 缓存键 = build_id + 版本，**改 rg_*.go/relationsFor*
必须递增**，否则旧缓存残留（Q205/Q208 各递增一次，当前 q208）。

**Q200**：前端同字段双向链合并为一条线（严格反向同字段对，标注 ↔）。

**Q202 值级 taint**（跨函数 write 精确保留）：
- BFS 传播起点列字段名集合：字段读节点 → 解引用值时与字段名求交
  （role.Id.read 只取 id 的 taint——create_time 不流入 id 值）
- 对象（指针/结构体）→ 字段写节点不延续 taint（基地址只是取址）
- 终点判定：跨函数 write 保留条件 = 列名呼应（id ⊆ order_id）或外键
  列回退（fkColMatches + pkColMatches）
- **Q202c**：跨函数 write 目标列须外键形态（呼应起点表名）——
  role.id → res_id 虽 taint 呼应但 res_id 非角色外键（同函数上下文
  连通假关联），不展示；role_id/order_id 呼应保留

**工具函数**：colNameOf/intersectTaint/taintMatches（HasSuffix 双向）/
fkColMatches（列去 _id/id 后缀 base 呼应表名）/pkColMatches（id 或表名单数）。

## 43. Query 回调闭包形态（Q201，2026-08-18）

`Query(sql, func(rows){...})` 形态：读出值进入回调闭包形参（rows）——
read 节点边指向闭包形参（归属父函数）而非调用返回值（静态无连接链断）。
闭包内 rows.Scan(&i) 后 i 参与后续值流，跨函数链贯通（go2o
settleRiseData 的 pf_riseinfo.person_id 因此断链修复）。

## 44. gof orm 字符串 where 形态（Q205 系列，2026-08-18）

**背景**：go2o 的 `p.o.Select(&list, "attr_id = $1", pk)` 等封装调用此前
无 spec——where 字符串列名不产 filter 节点（attr.id → attr_item.attr_id
键关联漏报根因）。

**① 内置 spec**：`orm.Orm` 接口补 Select/GetBy（read + where）/Delete
（write + where）/SelectByQuery/GetByQuery（sql）/Save（方法形态）——
直调常量 where 的 Select 全部识别（go2o 新增 297 个 filter 节点）。

**② 接口兜底 inferInterfaceFilter**：无 spec 的业务接口方法（SelectAttr/
SelectAttrItem 等包裹查询——内部 p.o.Select 的 where 是形参、常量在调用
点不跨函数传播），按 where 常量串（含 = 与 $）+ 返回 slice 元素类型启发
式发射 filter 节点 + 绑定值边。**vtype 不写死 gorm**：where 串是完整
SQL（SELECT/UPDATE/DELETE 前缀）标注 sql 且列名走 parseSQLStmt（whereColsOf
对 SQL 全文会解析出整串）。

**③ 双发射修复**：slice 变量返回（`return list`）的 load 节点（#list）与
Alloc 节点（#t0）是两个节点——统一为变量名 ID（applyScanOut/load 分支
同规则；emitValue 的 UnOp MUL of Alloc 与 Alloc 通用分支都走 instancePath）。
跨函数 values 缓存按函数新建，直接按规则生成不依赖缓存命中。

**④ filterFKNoise 修正**：同目标列多起点时 FromCol="id" 的起点此前一律
滤（Q159 主键起点=桥接噪音假设）——**query 类型不参与**（attr.id 读出 →
查 attr_item.attr_id 是真实键关联）；read/write 保持原语义。

**⑤ 前端修正（Q205c/Q205d/Q205e）**：SVG 高度预留行间隙（绕障线垂直段
被裁剪）；http_call method 按调用形态提取（Get→GET；NewRequest→Args[0]；
NewRequestWithContext→Args[1]；Do→复用 reqMethods——此前 http.Get 字面量
URL 被误当 method）；模块间调用页线在节点矩形上层。

## 45. ER 图前端交互与懒加载（Q203/Q204/Q209/Q210，2026-08-18）

**Q203**：双击表标题/字段文字也能展开——文字补 data-tbl（此前 dblclick
的 closest('[data-tbl]') 沿祖先链找不到表）。

**Q204**：全图画线开关（页顶勾选直接画全部关系线，localStorage
codeintel.erAllLines）——不勾选维持默认（不连线，双击展开）。

**Q209/Q210 关系加载按需三级**：
- 首次加载：`/api/er?skip_relations=1` 只返回表清单（单查询毫秒级，
  不触发全库 BFS——无缓存时 5.4s）
- 双击某表：`/api/er?table=X` 只返回该表相关 relations（单表 BFS +
  单表缓存，GetTableRelations）；多表展开前端累积合并（mergeRels 去重）
- 全图画线开关/跳数变更：才请求全量（GetAllTableRelations，一次后缓存命中）

**前端交互汇总**（er.html，go:embed）：双画法（平铺/嵌套）、双击展开
多选、正交绕障布线（列/行间隙通道 + 端点微弯分叉 + 全局线序号偏移防
重合）、每条线独立配色（12 色调色板）、同字段双向合并、跳数配置
（localStorage codeintel.erHops）、滚动重置（滚动容器是 window）。

**Q217（2026-08-18）**：全图画线开关刷新后不生效——SHOW_ALL_LINES 从
localStorage 恢复为 true 时初始化只加载表清单（Q209 skip_relations），
未触发 ensureFullRels（线必须手动点击开关才出现）。修复：绑定逻辑
末尾补 `if (SHOW_ALL_LINES) ensureFullRels().then(render)`——恢复开启
状态时自动全量加载。实测刷新后 linePaths 0 → 8。

**Q219（2026-08-18）**：同字段反向对（A.x→B.y 与 B.y→A.x）合并为一条
双向线（Q200 mergeBidirectional）——但合并取类型的 relRank 在 Q218
引入 fk 后未更新：fk 得 0 分，混合反向对（一方向 fk、另一方向
query/write，go2o 实测 1 对：mm_block_list.member_id ↔
mm_extra_field.id，write+fk）合并结果降级为 query/write（细虚线），
默认只画 fk 视图下样式错误。修复：relRank 补 fk=3（与后端 relTypeRank
一致）；info 栏类型统计补 fk 计数（fk 为默认线，缺统计误导）。测试
先行：e2e 新增 6 项断言（fk+query→fk / write+fk→fk / fk+fk /
query+query 回归 / 非严格反向不合并 / info 栏 fk 计数），红→绿。
go2o 实测：185 条关系合并后 140 条线（45 对反向对各合并为一条 bi
线），混合对合并为 fk 双向线。

---

## 46. 可观测性（Q206/Q207，2026-08-18）

**Q206**：全部 `(Actions)` 导出方法（31 个）入口 info 日志——
`enter (Actions).Xxx` + 入参（zap.String/Int/Float64/Bool/Any 按参数
类型）+ `defer exit`。静态 AST 检查测试 TestActionsEntryLogs 防回归。

**Q207**：慢操作耗时日志——loadRelationGraph/GetAllTableRelations
enter/exit Info + elapsed 字段（go2o 实测：图加载 530ms、无缓存全流程
5.4s、缓存命中 62ms）。

## 47. 缓存语义修正与 write 跳数（Q208，2026-08-18）

**① 缓存存未过滤全量**：relation_candidates 此前存 dedup（hops 过滤）后
的行——首次窄参数查询后放宽 q_hops 无法展示长链（长链行没进缓存）。
修复：缓存写未过滤全量（单表 saveRelationCandidates / 全库
rebuildRelationCandidates），hops 过滤只在读取期（缓存命中路径也过
dedup）。TestRelationCacheHopsWiden 覆盖。

**② dedup 快速路径删除**：`len(rels) < 2` 直接返回曾跳过跳数过滤（单条
长链不受上限约束）。

**③ write 默认不限制跳数**（DefaultRelationHops.Write=0）：Q199/Q202 已
把无值流 taint 的跨函数 write 丢弃，剩余 write 均精确（go2o 全库 write
仅 1 条 4 跳）——跳数上限会误伤深层字段赋值链（order.id → A.order_id
6 跳）；w_hops 显式设置仍生效。

---

## 48. 参数节点统一与展示名恢复（Q178–Q180，2026-08-17）

**Q178 参数值节点统一（109f8a5）**：用户最小复现仓库指出 filter 的
summary_io 入边来自**临时节点**（`...Find#orderID`）而非实际参数
orderID。根因：emitValue 对 `*ssa.Parameter` 生成临时值节点（`#orderID`），
与前端签名参数节点（`#param.orderID`）分裂。修复：

- emitValue Parameter 特判：返回签名参数节点 ID（`#param.<name>`，
  receiver `#param.recv.<name>`），不发射新节点
- 查询层同步三处：TraceForward 递归 CTE 起点 2 的 kind 条件
  （`ssa_value` → 含 parameter）、Expand 移除参数桥边转换（旧双节点
  设计 `#param.x` → `#x`，现数据边直接挂参数节点）、aliasPass
  valueNodeID 对 Parameter 同样走签名参数节点（Q178 遗漏点，e2e 暴露）
- 语义提升：argument 边此前与参数符号节点脱节，value-trace 无法回连
  ——统一后 `← orderID:12` 显示签名行号

**Q179 SSA 临时寄存器（tN）恢复为源码变量名（5f3c1c7/4c95fa6）**：
用户问"SSA 的临时节点 txx 的作用是什么？能否恢复为原来的变量名或者
参数名？"。实现：

- **recoverVarName**：`u := f()` 的 t0 按 assignTargets（表达式区间 →
  目标变量）反查恢复为 `u`；`&T{}` 字面量无变量名保持 t0（合理）
- **instancePath 叶子恢复**：字段访问节点 `t0.A` 的 base 寄存器一并
  恢复（`t.A`）——emitValue/field_extractor 双路径统一调用
- ID 保持稳定（slot 仍为 SSA 名，展示名存 name 字段）——CLI trace、
  前端 flows 面板、Expand 全用展示名

**Q180 字段数据流面板可读性（289c4d1）**：用户"字段数据流的展示，
可读性不好"。两块：

- **值节点补行号**：ssa_value 节点发射时未填 LineStart（只 ID/Kind/
  Name/Properties）——emitValue 三处节点构造补 lineOf（SSA 指令 Pos）
- **前端读/写合并**：renderFlowsGroup 合并同行读改写（`[读/写]` 标记）
  + 值节点行号 + 统一缩进

e2e 教训（触发 Q181）：**clean 保留 `.codeintel/cache`（包级分析缓存）
而缓存键只看源码 hash**——Q178/Q179 改了分析逻辑但源码未变，验证仓库
命中旧逻辑缓存（receiver 边 1 → 清缓存后 8 条）——分析器版本纳入失效
键即 Q181。

---

## 49. 信息栏展示优化与收尾（Q184–Q193，2026-08-17）

用户对信息栏（节点详情侧边栏）的展示迭代，全部前端 panel.js + 后端
metadata 配合，截图逐轮验证：

| Q | Commit | 内容 |
|---|---|---|
| Q184 | `9a97018` | **接收者分组合并**：两个"接收者"分组（has_method 入边 = 类型 Manager、has_param receiver = 变量 m）语义不同但同名——合并为一行 `→m · Manager`（has_method 先渲染暂存类型，receiver 分组时合并） |
| Q185 | `0933e90` | **实参来源标注具体实参**：passes_result（"接收者持有返回参数"，A(B(C)) 嵌套调用的 AST 发射）补 metadata `arg_index`/`arg_name`（外层实参下标 + 接收者参数名）；server expand 透传 |
| Q186 | `a0b267b` | **参数/返回显示"名称 · 类型"**：result 节点 name 改为签名参数名（匿名 fallback 类型）；前端 byKind 带 type + shortType（包路径短化）；receiver 移除 Q184 的手工拼接改统一 typeHtml |
| Q187 | `c15db6b` | **实参来源箭头化**：条目改 `来源 → 实参`（来源在左、箭头指向实参） |
| Q188 | `41d5e6c` | **参数/返回分组表格化**（复用 fields 表格样式，名称/类型两列） |
| Q189 | `540b845` | **实参来源条目带来源函数签名**（去 `func ` 前缀，签名已含函数名防重复） |
| Q190 | `f19c1c1` | **箭头两侧留白 + 实参加粗**（指向明确） |
| Q191 | `7ebf8c3` | **长签名挤出可视区修复**：.rel flex nowrap 溢出（箭头 left=1440 超信息栏右边界 1440）——签名独占一行可折行 + 箭头实参下一行缩进（right=1420 回可视区） |
| Q192 | `b2fd80e` | **实参来源表格化**：实参在左、来源在右；来源签名包路径短化（`llm.ChatMessage` 保留最后一段）+ title 悬浮完整路径；清理 Q191 CSS |

**Q193 嵌套赋值表达式误配外层变量名（bf0fd5a）**：用户发现 t63 名称是
err。根因：`if err := agent.EnsureSchema(db.DB()); err != nil`——t63
（`db.DB()` 调用结果）的 Pos **落在整个 RHS 区间内**（`EnsureSchema(
db.DB())`），assignTargets 区间匹配误配到外层变量 err。修复 **topCallPos
方案**：assignTarget 记录 RHS **直接调用的 `(` 位置**（== SSA Call.Pos
语义，`u := f()` 时 t0.Pos 是 `(` 而非函数名起点——初版 Pos 严格相等
失败，再改 AST 精确方案）；嵌套子表达式不再误配。发现独立问题：aliasPass
双发射 `#t1|err` + `#t1|t1`（hasTemp 污染断言）——记入待办。

**收尾（98df6a7/a417eaa）**：新增 `make serve`（构建 + 前台启动 Web
服务）；**去除对私有验证仓库的引用**（E2E_REPO 默认改当前目录、e2e
符号 ID 环境变量化、文档注释中性化——仓库内 grep=0）。

---

## 50. 待办事项与设计决策（Q211–Q216，2026-08-18）

2026-08-18 对历年交接文档"已知边界与待办"逐项代码核查后的状态总表与
设计树决策（两轮访谈，用户逐项确认）。

### 50.1 待办状态总表

| 待办 | 状态 | 说明 |
|---|---|---|
| alias 双发射 | ✅ 已解决 | Q193 topCallPos 修正误配 + Q205 Alloc/load 统一变量名 ID；DB 主键合并语义确认（insertNodeSQL `ON CONFLICT(id)` 只补 properties、name 先写者胜，emitValue 主 pass 先发射）；nested-repro 实测无 `#t1\|err`/`#t1\|t1` 残留 |
| 参数直通 filter 链（字段级外键映射剩余缺口） | ✅ 已解决 | Q178 参数节点统一后全链贯通（Q202 前交接记录的旧状态）：users.buyer_id 读出 → Scan → 字段 → argument → `#param.buyerID` → orders.buyer_id.filter，4 跳（param-filter-repro 实测：users 方向标 query、orders 方向标 read——CLI 默认过滤 read 属 Q177 设计） |
| 接口摘要泛化（xorm/sqlx 之外框架） | ✅ 已实现 | field-summary.yaml 用户自定义即当初方案，无需代码改动 |
| 配置表入库 | ✅ 预留完成 | ResetGraphTables 只 DROP 三张图表（edges/function_field_summary/nodes），build_metadata 与未来配置表保留；配置功能无需求未开始 |
| 动态调用盲区 / 入口可达 / Count-Pluck / ER 懒加载语义 / e2e 断言形态 | 🔒 设计边界 | 用户确认保持或设计权衡（§10/§14.10/§22/§45 已记录） |
| orm.Mapping 表名映射 | ✅ 已实现（Q211） | go2o pm_coupon/dlvl_area 等表已补齐（2026-08-18） |
| SQL 路径 taint 同步 | ✅ 已实现（Q212） | `--memory sql` 与内存路径语义一致（2026-08-18） |
| 依赖签名缓存失效 | ✅ 已实现（Q213） | 失效键纳入直接依赖包 hash（2026-08-18） |
| G6 CDN 锁版本 | ✅ 已实现（Q214） | 锁 @antv/g6@5.1.1 + 颜色断言恢复（2026-08-18） |
| 包级缓存陈旧行清理 | ✅ 已实现（Q215） | OR REPLACE 覆盖陈旧摘要（2026-08-18） |
| 列名呼应升级 | 🔭 Q216 长期候选 | 保持呼应（用户接受权衡） |
| SQLite 驱动切换（modernc 纯 Go） | 🔭 待办候选（Q221 实测否决） | 基准实测 modernc 批量写慢 38%（mattn 3.15s vs modernc 4.36s，14 万节点+20 万边）——cgocall 16% 边界开销上限 < 纯 Go 翻译引擎执行劣势；不切换（详见 build_perf.md §3.7） |

### 50.2 设计决策（两轮设计树，全部采纳推荐）

**Q211 orm.Mapping 表名映射（已实现，2026-08-18）**
- 动机：gof `orm.Mapping(ValueCoupon{}, "pm_coupon")` 注册实体→表名，
  未识别 → go2o pm_coupon/dlvl_area 等表缺失
- 实现：**collectOrmMappings 预扫描**（Index 开头全量扫描模块内动态
  invoke：接口路径 = github.com/ixre/gof/db/orm.Orm + 方法名 Mapping，
  解 MakeInterface 实体类型 + 表名常量）→ extractor.typeMapping；
  tableNameOfSlow 在 TableName() 之后、snakeCase fallback 之前查映射
- 匹配键：**实体类型标识（*types.Named）精确匹配**
- 跨包时序：**收集独立于发射**（Index 开头一次，emitFunction 并发期间
  只读——Mapping 在包 A 注册、包 B 使用）
- 优先级：链式 Table()（调用点）> TableName() 方法 > Mapping > snakeCase
- 顺带修复：applySpecKind 的 WhereArg 对非字符串常量调 StringVal panic
  （Save(0, item) 等未配 where_arg 的 spec 把首参 int 常量误当 where
  串——补 Kind 检查）
- 验证：单测 3 个（跨包/TableName 优先/写路径，replace 模拟 gof 接口
  路径）+ 12 包 + it；go2o 实测 pm_coupon/dlvl_area 等表补齐（162 表，
  含 read/write/filter 全形态）

**Q212 SQL 路径同步 Q202 值级 taint（已实现，2026-08-18）**
- 动机：`--memory sql` 逃生口路径跨函数 write 仍是 Q199"一律丢弃"，
  精度低于内存路径（Q177 曾验证两路径一致，Q202 后分叉）
- 实现：rg_sql.go 的 BFS 边查询 **join 两端节点元数据**（kind/access/
  type_string/name，json_extract 可为 NULL 用 sql.NullString）——值级
  taint 传播与内存路径一致（read 字段→出边值求交 / 对象→字段写不
  延续）；write 终点判定复用共享判定函数（fkColMatches/pkColMatches/
  taintMatches）对齐 Q202/Q202b/Q202c 全链
- **filterFKNoise 统一**：SQL 路径内联版缺 query 豁免（hasFK 时 id 起点
  过滤不作用于 query——attr.id → attr_item.attr_id 被误滤），改用共享
  函数
- 验证：单测 2 个（跨函数 write taint 保留/丢弃 + query 豁免，两路径
  一致断言）+ 12 包 + it；go2o 实测 rbac_role 两路径一致（id →
  rbac_role_res.role_id write）；全库 --all full=sql=53 条（write 39 /
  query 14）

**Q213 依赖签名变化纳入缓存失效键（已实现，2026-08-18）**
- 动机：包级缓存键 = 本包源码 hash + analyzer 版本，依赖包 API 变化时
  本包缓存命中旧产物（正确性隐患）
- 实现：**pkgCacheKeyHash**——本包源码 hash + 直接依赖包源码 hash 列表
  （按包路径排序拼接保证确定性）；depMemo 复用依赖包 hash（Index 级
  共享，O(依赖包数) 次文件读取，非 O(包数×依赖数)）
- **传递性自动覆盖**：C 变 → B 键失效 → B 重建后 hash 变 → A 键含 B
  hash → A 也失效
- 已知边界：依赖包非 API 改动（注释/内部实现）保守失效，可接受
- 验证：单测 2 个（键变化/恢复确定性 + 端到端失效——以缓存文件 mtime
  区分命中/重算，命中重放节点时 emit 回调同样收到）+ 12 包 + it

**Q214 G6 CDN 锁版本（已实现，2026-08-18）**
- 动机：index.html `@antv/g6@5`（major 范围）解析到 5.1.1 后
  getElementRenderStyle 行为漂移，e2e 颜色断言降级为存在性断言
- 实现：锁 **`@antv/g6@5.1.1`**；e2e 颜色断言恢复为双层验证——节点
  存在 + kind 正确（数据层）+ 前端 KIND_COLOR 映射常量（state.js
  fetch 检查 parameter→#d48806 / result→#f759ab）——getElementRenderStyle
  在 5.1.1 对 relayoutTree 重建元素抛错（shapeMap 未建），数据层断言
  不依赖渲染 API 行为
- 验证：G6 5.1.1 页面加载正常（graph-ready 无 pageerror）；颜色常量
  断言通过

**Q215 陈旧摘要覆盖（已实现，2026-08-18）**
- 动机：增量更新后 fields 展示陈旧摘要（行号/代码片段不更新）
- 调研修正（与设计决策不同，以实测为准）：**行残留不存在**——schema
  的 FK ON DELETE CASCADE 已保证（go2o 实测 summary/origins 残留 0）；
  真实问题是**内容陈旧**——INSERT OR IGNORE 在 UNIQUE
  (function_id, access_kind, field_path) 冲突时保留旧行，函数修改后
  行号/代码片段不更新
- 实现：insertSummarySQL 与 origins 写入改 **INSERT OR REPLACE**（同键
  覆盖；origins 的 UNIQUE 含全部业务列无陈旧场景，REPLACE 保证幂等）
- 验证：单测 2 个（summary 同键覆盖行号更新 + origins 同键幂等）+ 12
  包 + it

**Q216 列名呼应升级（长期候选，不实施）**
- 现状：Q153 呼应规则已知权衡（列名不呼应的真键关联降级 read），
  Q153+Q202 组合已收敛噪音，用户接受
- 候选方案：query 判定从列名呼应升级为 filter 实参来源字段精确匹配
  ——待真实仓库出现"列名不呼应但确有关联"的反例再评估

---

---

## 51. fk 类型：值流验证的真实键关联（Q218，2026-08-18）

**动机**：ER 图默认 query 线含"对象字段换名"型噪声（pay_order.id →
t15.BuyerId → mm_block_list.member_id [9跳]——起点主键读出后对象整体
传递，对象上取**另一个字段** BuyerId——id 值并未流入），而真实键关联
（item_info.id → item_image.item_id [11跳]——字段 Id 与起点列 id 是
同一逻辑值）也被同跳数上限误滤。

**决策**（用户设计树确认）：新增 **fk 类型**（外键键关联）——query 的
值流验证子集；**ER 图默认只画 fk**（真实链）；**fk 默认不限跳**（值流
已验证）；**CLI 独立类型**（--type fk，文本标签 [外键关联]）。

**实现**：
- domain 加 RelationFK；**intersectTaint 改 lowercase 比较**（Go 字段名
  Id 与列名 id 是同一逻辑值，精确匹配导致真实链 taint 断裂）
- BFS 终点判定（内存/SQL 两路径）：query + `taintMatches(终点 taint,
  终点列)` → 升级 fk——噪声链（BuyerId 求交空）终点 taint 空 → 保持
  query
- dedup：fk 不限跳 + 列级 key；relTypeRank fk 最高；filterFKNoise 豁免
- CLI：默认输出 fk+query+write、--type fk 过滤、文本/JSON/mermaid 支持
- ER 图：默认 SHOW={fk:true, query:false, write:false, read:false}；
  fk 粗实线（2.8）/ query 长虚线（区分）；图例与开关加 fk
- relationsAlgoVersion q208 → q209（rg_*.go 改动）

**顺带修复（Q212 同步遗漏）**：SQL 路径起点 taint 初始化缺失 + 桥接/
入队丢失 taint——导致 SQL 路径整链 taint 空、fk 判定与内存路径不一致。

**验证**：单测 3 个（真实链 fk/噪声链 query 分类、12 跳 fk 保留、fk
rank 最高）+ 12 包 + it + e2e-fixture 22 项全绿；go2o 实测 item_info.id
→ item_image.item_id [11跳] fk 默认显示，噪声链保持 query（9 跳）；
ER 图 78 条 fk 线渲染。

---

## 52. where 串解析、error 链阻断、用户连线规则（Q220，2026-08-19）

用户实测 ER 图三问题，全部修复/实现：

**Q220a where 条件串解析垃圾列名**。三处根因：
- `whereColsOf` 的 AND/OR 拆分正则大小写敏感——go2o 的 lowercase
  " and " 整串未拆分 → 列名含 " = ? and ..." 垃圾（pay_merchant.
  user_type = ? and user_id、ad_data.ad_id=$1 and id、sys_district.
  parent = 0 and code）。修复：`(?i)` 拆分 + 尾部子句清理（LIMIT/
  OFFSET/ORDER BY/GROUP BY/HAVING）+ 操作符正则（= / <> / < / > /
  LIKE / BETWEEN / IS / IN，兼容 "ad_id=$1" 无空格与字面量 "parent =
  0"）+ 裸列名形态（In("amount")）保留 + 占位符/字面量残留跳过
- GORM Where 字符串列名只截 " = "（summary_orm.go）——"b.id is
  null" / "name LIKE ?" 整串当列名。修复：改用 whereColsOf 取首列
- 修复后 pay_merchant 拆出 user_type/user_id 两个正常 filter 节点，
  值实参按 ? 顺序正确映射

**Q220b error 值链误串表关联**。根因：多返回值元组 (T, error) 共享
节点，err 元素与业务值元素（如 (int, error) 的 int）被无向边连在
一起——approval_log.id → (*ApprovalLog, error) → err → 跨函数 err 传播
（errorV2 → DivideSuccess）→ (int, error) → 支付单 id → pay_divide.
pay_id [12跳 fk] 假链（实际 pay_divide.pay_id 的值来自 pay_order.Id）。
修复：BFS（内存 rg_relationsfor.go / SQL rg_sql.go 双路径）跳过
type_string="error" 的节点——error 不携带业务列值。合法链不受影响
（fixture 对照链仍 fk）。relationsAlgoVersion q209 → q210。

**Q220c 用户连线规则（设计树确认）**。merchant_id 等外键形态列值来自
函数参数、无值流验证 → ER 图无线（8 张表实测均无）。用户决策：不做
自动外键回退，改为**用户添加规则声明连线**：
- `codeintel rule add "merchant_id → mch_merchant.id"`——模式规则（
  所有含 merchant_id 列的表 → mch_merchant.id，一条覆盖 8 张表）；
  `"pt_member_level.merchant_id → mch_merchant.id"`——显式列对；
  目标列省略默认 id；→ 或 -> 均可
- `codeintel rule list [--json]` / `rule remove <id>`
- 存 relation_rules 表（数据库），**clean/reindex 保留**（ResetGraphTables
  不 DROP 配置表，schema IF NOT EXISTS）
- 生效约束：目标表/列必须真实存在（幽灵线防护）；来源列（显式规则）
  存在；自关联跳过。生成关系 type=fk（用户声明可信，ER 默认显示）、
  hops=1；读取期合并（GetTableRelations/GetAllTableRelations 缓存命中
  与计算路径统一），同 key 时 rank 覆盖，不进 relation_candidates
  （规则独立于 build_id，加规则无需重算）

**验证**：whereColsOf 单测 16 例 + GORM Where fixture + error 阻断
BFS fixture + 规则 4 测（模式/显式+校验/clean 保留/rank 覆盖）+ CLI
3 测 + 12 包 + e2e-fixture 28 项全绿；go2o 实测垃圾节点消失、
approval_log → pay_divide 假链消失（新旧 build 缓存并存无害）。

---

## 53. 构建期性能优化（Q221，2026-08-19）

> 完整记录（测量数据/pprof 明细/实验对比/经验教训）见独立文档
> **docs/build_perf.md**；本节为摘要。

目标：降低大项目构建期时间与内存。go2o 全量构建基线 **5m16s**（workers=1
默认串行）。测量 → pprof 定位 → 逐项优化：

**耗时分布（基线）**：emitFunction 循环 5m11s（98%）、loadPackages 1.9s、
flush <1s。workers=8 冷启动仅 1.56 倍加速（3m27s）——CPU 利用率 2.9 核，
暴露并行度不足。

**优化 1：包间并行（全库函数块池）**。原实现包循环串行 + 包内 200 函数
分块——135 包平均 95 函数/包 < 分块阈值 → 每包只有 1 块 → 同一时刻仅
1 个 goroutine。改为：未命中缓存包全部拆块进全局 worker 池并行（块内
单包，产物按包收集写缓存）。3m27s → 2m20s。

**优化 2：dispatchRegs/regHits Index 级初始化（pprof 46% 热点 + 复查
同模式第二处）**。CPU profile 定位 collectDispatchRegistrations cum
305s：a.dispatchRegs 从未初始化（零值 nil map）→ extractor 解引用
复制后 nil 检查永远成立 → 懒初始化兜底导致**每个函数都全程序
AllFunctions 扫描**（12875 次 × 全图遍历）。修复后重采 pprof 又发现
同模式：ext.regHits（注册命中判定表）也是每函数懒构建（遍历全部
注册点方法 ≈ 180s CPU）——一并 Index 级一次。2m20s → **12.0s**
（总加速 18.8 倍）；CPU 660s → 48s。

**优化 3：GOGC 可调（CODEINTEL_GOGC）**。pprof 显示 GC 占 ~38% CPU
（GOGC=40 并行扫描开销）。GOGC=100 实测：wall 40s→36s（+9%）但 RSS
2.88G→4.44G（+54%）——40 是时间/内存平衡点，保持默认；环境变量可调。

**默认 workers = min(NumCPU, 8)**（原默认 1 串行）：8 核实测冷启动
5m16s → 40s、峰值 RSS ~2.9G；上限 8 防大机器内存翻倍；小内存机器可
--workers 1。

**诊断工具**：`CODEINTEL_CPU_PROFILE=<file>` 输出构建期 CPU profile
（main 构建类命令内 Start/Stop，os.Exit 前落盘）。

**最终指标（go2o 冷启动）**：5m16s → 16.8s（18.8 倍）；CPU 660s → 48s；
峰值 RSS 2.71G（workers=8 + GOGC=40）。缓存命中构建 15s。

---

## 54. ORM 读路径 read→对象边缺失（Q222，2026-08-19）

**复现**（examples/repro-clearing-order-id-fk）：`Table("t").Where("id >
?").Find(&orders)` 后 `for _, o := range orders` 消费——ORM 读的 read
节点（t.merchant_id.read）**无 summary_io 出边** → 真实键关联
（merchant_id → account_book_tab.merchant_id）**漏报**。

**根因链**（probe 逐层定位）：变量 `orders` 被 range 消费 → SSA 产生
`*orders`（UnOp(MUL, Alloc)）→ emitValue(UnOp) 的 **Q205 双发射分支
第一个 if（isAlloc）设 `values[Alloc]=#orders` 后提前 return**（节点
未发射）→ 后续 ORM 读分支 emitValue(Alloc) **命中缓存返回未落库的
ID** → read → #orders 边 **FK 失败 skip** → read 节点孤立。对比：
accountBooks（未被 range 消费，无 UnOp）正常落库。

**修复**（fe_value.go）：Q205 的 isAlloc 分支**不提前 return**——落入
下方统一发射分支（节点落库；values 缓存保持双发射语义）。

**验证**：
- 真实 repro：read 节点出边恢复；`clearing_order_tab.merchant_id →
  account_book_tab.merchant_id [query]` 出现（README 预期真实关系）；
  **0 条 fk**（id → merchant_id 保持 query——字段换名 taint 求交空，
  Q218 验证挡住 seed 的 5 条假 fk）
- 回归测试 TestORMReadRangeUnOpEdge（#orders 落库 + read 出边 + 字段
  读链）+ 12 包 + e2e-fixture 28 项全绿
- seed（伪造历史图）仍复现 5 条假 fk——属构造图，真实分析不产生该
  值流（README 已注明当前索引不再发射 row-read 边）

---
## 55. 闭包参数未落库与嵌套闭包丢失（Q223，2026-08-19）

**触发**：举一反三（Q222 修复后）——排查 emitValue 全部「只设缓存不发射
节点」的分支，对照形态矩阵（起点 × 传递 × 写入变体）补未覆盖用例，测试
先行确认 3 个真实 bug：

| 形态 | 代码 | 后果 |
|---|---|---|
| 闭包参数作 Find 对象实参 | `func(tx *Session, target *[]Order) { tx.Find(target) }` | `#param.target` 未落库 → read→对象边端点缺失 → 真实键关联漏报（**Q222 同款**） |
| 闭包参数作 Where 条件值 | `func(tx *Session, lastID uint64) { tx.Where("id > ?", lastID) }` | filter 值节点缺失 → 值链断（value-trace 断链） |
| 嵌套闭包内 ORM 读 | `withTx(s, func(tx){ withTx(tx, func(tx2){ tx2.Find(&bs) }) })` | emitFunction 直接跳过 → 字段访问/ORM 调用**整块丢失** |

**根因**（两条独立缺陷，均围绕闭包）：

1. **Parameter 分支假设签名节点已发射**（fe_value.go Q178）：emitValue 对
   Parameter 直接返回 `funcID#param.<name>` 且**不发射**——前置条件是
   emitSignatureNodes 已建节点。但该发射只对**顶层函数**（FuncDecl）执行
   （adapter_emit.go）；闭包（FuncLit）由 emitFunction 闭包分支归外层函数
   处理（Q14），**不发射签名节点** → 闭包参数返回未落库 ID → 下游
   summary_io/argument 边端点缺失（FK 失败静默跳过）。
2. **嵌套闭包被 emitFunction 跳过**（adapter_emit.go 闭包分支）：
   `parent.Object().(*types.Func)` 失败（parent 也是闭包，无 Object）即
   return——内层闭包的字段访问与 ORM 调用全部不发射。

**修复**：

1. fieldExtractor 加 `sigEmitted` 标记（顶层函数 true / 闭包 false）；
   emitValue(Parameter) 在 `!sigEmitted` 时**自行发射** ssa_value 节点
   （ID 与签名节点规则一致 `#param.<name>`；外层函数恰好有同名参数时
   共享签名节点，与 shadowing 合并语义一致）。
2. emitFunction 闭包分支对嵌套闭包**向上找最外层具名函数**（不再跳过），
   字段/ORM 归最外层函数（与 funcIDOf 向上归并规则一致）。

**验证**：

- 3 个新回归测试（TestClosureParamFindTarget / TestClosureParamWhereValue
  / TestNestedClosureORMRead，indexFixtureFull 自建 xorm mock）
- make test 12 包（含 -race）+ e2e-fixture 28 项全绿（注：首次 e2e 失败
  系 8096 被验证仓库 serve 占用，非代码回归）
- go2o reindex（后台+轮询）：1431 个闭包参数节点全部落库且**全部接入
  数据流图**（edges 连接数 = 节点数）；relations 9 条（fk 5 + write 4，
  无假 fk，Q218 taint 验证仍生效）；gRPC Handler 闭包 `#param.ctx`
  跨函数 argument 链恢复（→ rbacServiceImpl.CheckRBACToken#param._）

**教训**：Q178 的「节点已发射」前置只对顶层函数成立——任何「缓存 ID 不
发射」的分支都要复查其前置条件是否覆盖全部函数形态（闭包/嵌套闭包/合成
函数）；AllFunctions 遍历到 ≠ 已发射。

---
## 56. 业务 id 同源双写识别（Q225，2026-08-19）

**场景**（用户提供）：表 A 的某个业务 id 先创建，和这条数据一起
insert（`a.BizID = bizID; Insert(a)`），之后同一值再更新到表 B
（`b.BizID = bizID; Update(b)`）——期望识别 `a_tab.biz_id →
b_tab.biz_id` 同源 write。

**现状验证**（测试先行）：

- **同函数**变体天然识别（write 路径无 crossed 判定，hops=6）——
  无需修复
- **跨函数**变体（insert/update 拆独立函数，argument 边跨函数传
  bizID）识别不了——三层根因：
  1. **Q202 清空规则**：BFS 无向先到先得，「对象→字段写节点清空
     taint」把链上 `a.BizID.write` 清零——字段写节点的值边方向
     （bizID → 字段写）永远晚于基址方向到达，visited 去重后 taint
     丢失
  2. **EqualFold 不处理 snake_case**：`{biz_id}` ∩ `{BizID}` 为空
     （字段读求交的严格性 Q218 是有意的——防换名噪声；但对象→
     字段写是 ORM 字段映射，需 snake 对照）
  3. **Q202c 外键形态**：跨函数 write 目标列须呼应表名，
     `biz_id` 呼不应 `b_tab` → 丢弃

**修复**（rg_relationsfor.go）：

1. Q202 清空规则改为**与字段名求交**（与字段读求交对称）——
   对象 taint 只取与字段名呼应的部分；`colMatchFold` 去下划线 +
   小写归一（BizID ≈ biz_id、OrderID ≈ order_id，无需
   commonInitialisms 表；ResId ≈ res_id 与 id 仍不匹配，Q202
   role 案例不回归）
2. **isExternal 虚拟列节点豁免**——虚拟列的值来源就是对象字段
   映射（ORM 类型展开），对象整体传递即字段值传递
3. **Q202c 加 taintExact 豁免**——与终点列完全同名（biz_id =
   biz_id）是同名列双写的强呼应，值流真实传递，不因非外键形态
   丢弃（弱呼应 id ⊆ res_id 仍要求外键形态，Q202c 原意保持）

**验证**：

- 3 个新测试（orm_write_same_source_test.go）：同函数（hops=6）、
  值流链路、跨函数（hops=8）；跨函数断言 `b_tab.id` 被 Q202c
  丢弃（对象展开噪声，严格性锁定）
- make test 12 包（含 -race）全绿
- go2o reindex：mm_member 9→16 条——**fk 5 全保留**（Q202/Q218
  降噪未破坏），新增 7 条**同名列跨函数双写**（create_time/email/
  phone/update_time/profile_photo → 各表同名列，真实同源）；
  mm_flow_log → mm_balance_log/mm_integral_log 的 8 跳字段复制
  同源出现
- 新 fixture **examples/repro-bizid-same-source**（脱敏：a_tab/
  b_tab/biz_id）：同函数 + 跨函数双变体；README 注明 `b_tab.id`
  是同函数对象展开的已知噪声（id 结尾列不聚合，Q202b）

**教训**：无向 BFS 的「清空」语义会误伤值边方向（先到先得）；
字段读写节点的 taint 都应与字段名呼应（读写对称求交）——清空是
「求交为空」的特例，但对象 taint 与字段名呼应时（同名列双写）
清空会丢失真实值流。

---
## 57. ER 页面配置连线规则（Q226，2026-08-19）

**需求**：在 ER 页面（er.html）直接配置用户连线规则——此前仅 CLI
（`codeintel rule add <from> <to>`，Q220c/d）。

**后端**（/api/rules 新端点）：

- `GET /api/rules` 规则列表 / `POST /api/rules` 添加（JSON：
  from_table?/from_col/to_table/to_col?，目标列省略默认 id，与 CLI
  语义一致）/ `DELETE /api/rules?id=N` 删除
- RelationRule 类型从 sqlite 层上移到 domain（存储层复用，action 层
  Reader 接口 + 薄封装，server 按 method 分发）
- 读取期合并不变（/api/er 响应自动含规则生成的 fk 线）——**添加/
  删除后前端重新拉取即生效，无需 reindex**；clean/reindex 保留

**前端**（er.html 规则面板）：

- header「规则」按钮 → 右侧面板：添加表单（来源 → 目标两个输入框，
  回车/按钮提交；来源无表名前缀 = 模式规则）+ 规则列表（删除按钮）
- 操作后 `refreshRels()`：失效按需加载缓存 + 全量重拉 + 渲染

**验证**：

- TestHandleRules（server 端到端）：列表空 → 添加 → 列表含规则 →
  /api/er 响应含规则 fk 线 → 删除 → 列表空 → 无效规则 400
- e2e 新增 3 条断言（面板添加 → 列表出现 → ER relations 含
  orders.id→settlement.order_id:fk → 面板可关闭），e2e-fixture
  32 项全绿
- make test 12 包；go2o serve 实测 POST/DELETE 正常（临时规则
  已清理）

**教训**：er.html 编辑时误把 bindRelFilter/bindModeSwitch/
bindDblClick/bindHopsConfig 四个初始化调用覆盖删除（Edit 的
old_string 含调用序列）——双击/开关全部失效，e2e 第 15 条（双击
弹框）稳定失败暴露；修复后恢复。前端初始化调用序列是隐性契约，
编辑时勿误删。

---

## 58. 全图画线开关不持久化（Q227，2026-08-19）

**需求**：每次刷新 ER 页面，「全图画线」开关重置为关——此前（Q204/
Q217）存 localStorage 并在刷新后恢复（恢复 true 时自动触发全量加载）。

**改动**（er.html bindRelFilter）：移除 `codeintel.erAllLines` 的读取与
写入——开关每次页面加载默认关；Q217 的「恢复后自动全量加载」逻辑随之
失效并删除（不再恢复即不再需要）。其余开关（关系类型 fk/query/write/
read、跳数）保持持久化不变。

**验证**：e2e 新增第 17 条断言（打开开关 → reload → 开关为关且
localStorage 无残留），e2e-fixture 33 项全绿。

---

## 59. 全量 relations 计算进度协议（Q228，2026-08-19）

**需求**（用户设计）：添加命令计算全量表间关联、进度记录在 db；前端
或命令行获取时查询进度——计算完成才返回数据，否则返回进度。

**现状**：全量 relations（/api/er 缺省 / query relations --all）为
「查询时现场计算」——go2o 冷请求 4.5s（152 表 206 关系），缓存命中
0.12s。首次请求无反馈干等。

**实现**：

1. **进度表**（configSchema 幂等补建，按 build_id 主键——增量构建/
   分析逻辑版本变更自动失效）：`relation_progress (build_id, status
   pending/running/done, done_count, total_count, updated_at)`；clean
   保留（configSchema 表不 DROP）
2. **计算循环进度化**：PrecomputeAllRelations 逐表 relationsFor，每
   5 表写一次 db 进度 + 回调（CLI 打印）；完成写 relation_candidates
   缓存 + status=done。CLI `codeintel precompute relations --repo
   <path>`（前台同步执行）与 serve 后台任务共用
3. **查询协议**：GetAllTableRelations 先查进度——done 才返回数据；
   未完成返回 `ErrRelationInProgress`（domain 哨兵）→ 调用方读
   RelationProgress。CLI --all 打印进度；serve /api/er 全量路径
   **自动兜底**：无活跃任务（unknown/pending/过期 running）时
   StartRelationComputeIfNeeded 抢占（db 原子 UPDATE + INSERT OR
   IGNORE 防跨进程重复）→ goroutine 执行 → 返回
   `{tables, relations:null, progress:{status,done,total}}`
4. **前端轮询**：fetchERFull——响应含 progress 时展示「计算关联中
   X/Y 表」（复用 Q224 弹框）+ 1s 轮询，done 后返回数据渲染
5. **单表查询**（双击展开）保持现场算（快）不受影响；规则读取期
   合并不变

**验证**：

- sqlite：进度流程测试（未计算 → ErrRelationInProgress → 预计算回调
  推进 → done → 缓存命中返回）+ StartRelationComputeIfNeeded（unknown
  启动 / running 不重复 / done 不启动）
- go2o 实测（清进度+缓存模拟冷状态）：首次请求 0.65s 返回
  tables+progress(running 0/152) → 6s 后返回 206 条 relations，
  db done|152|152
- make test 12 包 + e2e-fixture 33 项（e2e-fixture 流程加
  precompute 步骤保证环境恒为已计算）
- 既有测试适配：GetAllTableRelations 全量路径测试全部前置
  PrecomputeAllRelations（新协议不再现场算）

**教训**：serve 兜底「先 begin 再起 goroutine」与 PrecomputeAllRelations
内部 begin 重复抢占——后者失败提前 return 导致进度永远停在 running；
修复为 begin 失败仍继续计算（rebuild 幂等覆盖）。「查询不再现场算」
改变了全量查询语义——相关测试的 fixture 需显式预计算。

---

## 60. ER 线点击聚焦（Q229，2026-08-19）

**需求**：ER 图的关系线可点击——点击一条线时隐藏其他线（只显示该线），
点击空白（失去焦点）恢复全部线的展示。

**实现**（er.html）：

- 线 path 加 `class="edge" data-key="from_table|from_col|to_table|to_col"`
  （平铺 + 嵌套两画法；edge-label 文本同样可点击）
- `FOCUS_LINE` 全局状态：render 的 draw 过滤在类型/展开过滤之后
  追加 `draw.filter(r => edgeKey(r) === FOCUS_LINE)`
- svg-wrap click 监听：`closest('path.edge, text.edge-label')` 命中 →
  聚焦该线；未命中（空白/表）→ 清除聚焦恢复全部。与 dblclick 共存：
  双击表先触发两次 click（各恢复一次，无副作用）再正常展开

**验证**：e2e 新增 2 条断言（全类型开关+全图画线 → 点击线 total=4→
focused=1 → 点击空白 restored=4），e2e-fixture 35 项全绿。

---

## 61. ER 字段/表级 checkbox 控制连线（Q230，2026-08-19）

**需求**：所有表字段前加 checkbox（默认勾选）——取消勾选隐藏连接到该
字段的线；每个表有表级 checkbox，一键开关表内所有字段的连线。

**实现**（er.html，SVG 自绘 checkbox——SVG 不支持原生 input）：

- `chkBox(x, y, checked, key, cls)`：rect + 勾 path + 放大热区（15×15
  透明 rect，`data-field-chk`/`data-table-chk` 属性名供选择器匹配——
  **教训：cls 最初误放 class 属性，属性选择器不匹配导致 e2e 全红**）
- `FIELD_HIDDEN` Set（表.列 key，默认空=全勾选）；render 在类型/展开/
  焦点过滤前追加字段隐藏过滤（线两端任一端字段隐藏即不画）
- 平铺/嵌套两画法：字段行/矩形左侧 checkbox（文本右移），表头 checkbox
  在标题左侧；表 checkbox 状态 = 表内字段全勾（点击：全勾→全隐藏，
  否则→全恢复）
- click handler 扩展：字段 checkbox → 表 checkbox → 线聚焦（Q229）优先
  级；与双击表展开共存

**验证**：e2e 新增 3 断言（表级 base=4→0→恢复；字段级 base=4→2→恢复
restored=4），e2e-fixture 38 项全绿。

---

## 62. 大文件拆分（Q231，2026-08-20）

**需求**：检查超过 300 行的文件，用 scripts/asttool（analyze/split）
协助拆分——Q161 的延续（当时 14 个大文件全拆后，Q219–Q230 期间
relations/进度/闭包参数等改动使文件重新超行）。

**拆分结果**（17 个 >300 行 → 全部 ≤300；internal 下无超行文件）：

- sqlite（4）：repo_relations.go 491 → 168 + relations_dedup.go
  （降噪）+ relations_columns.go（表列）+ 进度方法移入 rg_progress.go；
  rg_relationsfor.go 333 → 249 + rg_taint.go（taint/列名工具）；
  rg_sql.go 325 → 285 + rg_sql_all.go；repo.go 311 → 177（删除尾部
  130 行孤立注释——方法实现早拆走、注释残留且与实现文件重复）
- ssa（8）：summary_iface.go 407 → 286 + summary_where.go；pkg_cache.go
  332 → 219 + pkg_cache_io.go；summary_orm.go 314 → 170 +
  summary_orm_write.go；summary_helpers.go 311 → 189 +
  summary_sqlparse.go；dispatch.go 304 → 183 + dispatch_emit.go；
  adapter_index.go 317 → 295 + adapter_finish.go（Index 尾部收尾
  抽方法）；fe_value.go 302 → 293（lineOf 移 fe_nodes）；
  fe_emit.go 302 → 247（collectAddrUses + emitElementOp 抽方法）
- ast（1）：ast_objects.go 310 → 176 + ast_objects_type.go
- 测试（3）：server_er_test.go 511 → 286 + server_er_table_test.go +
  server_rules_test.go（TestHandleRules + HTTP helpers）；
  repo_save_test.go 344 → 277 + repo_summary_test.go；
  gof_orm_test.go 321 → 235 + gof_iface_filter_test.go

**流程**：asttool analyze 列声明 → 按主题分组 → asttool split 搬移
（os.Create 新建文件）→ goimports 清 import → 手动移动跨主题方法
（Precompute → rg_progress.go）→ gofmt → 全量验证。

**验证**：make test 12 包 + e2e-fixture 38 项全绿；internal 全部
≤300 行。

**教训**：单方法超行（Index 285 / emitFunctionFields 289）按声明拆
不动——抽辅助方法（finishIndex/collectAddrUses/emitElementOp）或移
小函数（lineOf）；方法抽取的签名/日志开销可能使行数不减反增
（emitElementOp 初次抽取后 312 > 310）——移到行数余量大的文件解决。

---

## 63. where 条件字段识别：filter 增强 fk 判定（Q234，2026-08-20）

**需求**：增加一种识别方式——找出所有表在查询时用的 where 语句，
提取出所有被 where 作为条件的字段（这些字段通常有外键）。经确认：
不做独立产出形态（非新连线模式/清单），而是把 where 条件字段作为
**增强条件**——筛选 fk（query 候选→fk）和把同源写提升为 fk，最终
统一 fk 展示；呼应判定「两者都做」（外键形态呼应表名 + 与另一表
主键列呼应）。

**机制**：SSA 适配器已产出 `access_kind="filter"` 的外部虚拟节点
（table.col——SQL WHERE 列解析 / gorm/xorm Where 条件字段）。两条
规则（内存路径 rg_relationsfor.go + SQL 路径 rg_sql.go 同步）：

- **规则 A（BFS 终点提升）**：query/write 终点 + 终点列是 where 条件
  字段（存在 filter 节点）+ 键形态（isKeyCol：下划线归一后以 id 结尾
  或等于 id，排除 create_time/status）+ 呼应（同名键列 colMatchFold /
  外键形态 fkColMatches / 值流 taintMatches）→ 提升 fk。同源写
  （Q225 biz_id 双写）被 where 使用 → fk；Q218 换名噪声（t15.BuyerId
  呼应全不满足）保持 query 不误升。
- **规则 B（filter 字段直接识别）**：BFS 值流之外——本表 filter 节点
  按列名呼应直接生成 fk（hops 0）：外键形态（user_id ↔ user 表名 →
  user.id，要求目标表有 id 列）或同名键列（biz_id ↔ 另一表 biz_id，
  colMatchFold 归一）；自表主键（WHERE id=?）与非键字段排除。where
  参数来自请求/字面量（值流不通）也能识别——Q220c 的 merchant_id
  案例自动解决，无需用户规则。

**实现**：relationGraph 增加 whereCols 集合（loadRelationGraph 收集）；
SQL 路径 collectWhereMeta 一次全表查询收集；共享 mergeRelation（同
key 去重：rank 最高 + hops 最小）；用户规则合并改为同 rank 也覆盖
（用户显式声明优先于自动识别，保持规则 hops 语义）。rg_sql.go 超行
300 → Q234 代码抽入 rg_where.go（collectWhereMeta/whereDirectRelsSQL）。

**验证**：新增 relations_where_fk_test.go（同源写提升/无 where 保持
write/create_time 不提升/外键形态直接识别/同名键列直接识别/自表主键
排除/Q218 噪声不误升，full + sql 双路径）；3 处既有测试期望更新
（table_b.a_id 反向 read→fk——规则 B 正确新行为）；make test 12 包 +
e2e-fixture 38 项全绿。go2o 实测：merchant_id 系列（dlv_merchant_
bind/gs_sale_label/mch_api_info/mch_buyer_group/pm_info/pt_mail_queue
等 8 表）自动识别 fk 连到 mch_merchant.id；同名键列 85 条（item_id/
member_id/order_id/order_no 跨表引用）语义合理；fk 16 → 172 条。

---

## 64. schema 加法自动迁移（Q235-3，2026-08-22）

**需求**：借鉴 GitNexus schemaFingerprint 摘要驱动自动重建——但规避其
教训（新旧二进制交替导致反复重建）。我们的现状：SchemaVersion=4 +
PRAGMA user_version 严格相等校验，v≠4 报错要求 clean；而 v1→v4 演进
全是加法（新表/新索引），clean 是多余的（Q161/Q220c 均踩过）。

**设计**（不存 fingerprint——「期望列 ⊆ 实际列」子集判断无写入状态，
交替二进制无反复迁移）：

1. user_version 仅作初次建库标记（v==0 建全量），不再严格相等校验
2. 打开时总是幂等执行 schema DDL（CREATE IF NOT EXISTS）——旧库
   （v1–v3）自动补建缺失表/索引
3. 结构齐全性检查（verifySchema）：PRAGMA table_xinfo 校验每个核心表
   期望列（schemaCols 常量清单）；缺列（破坏性列变更，幂等无法表达）
   → 报错提示 clean；旧二进制打开新库（实际列更多）通过
4. 补建阶段早期失败路径（表达式索引引用缺失列 → no such column）也
   包装为 clean 提示

**坑**：PRAGMA table_info **不返回生成列**（signature_text VIRTUAL 只
在 table_xinfo 里）——初版 verifySchema 误报缺列，改用 table_xinfo。

**验证**：schema_migrate_test.go 三用例（v1 旧库自动补建+查询可用 /
缺列报错 clean / 未知版本 v99 结构齐全可用——替代原
TestOpenSchemaVersionMismatch）；12 包全绿 + e2e-fixture 38 项；
go2o 15 万节点库 Open 实测 4–7ms（幂等 DDL 空操作，可忽略）。

**边界**：列类型/约束/删除/加列变更（CREATE IF NOT EXISTS 不动已存在
表）→ 仍 clean（schemaCols 清单与 DDL 不同步即暴露）；分析逻辑版本
变更走 build_id/relation_progress 失效（不纳入 schema 迁移）。

---

## 65. asttool rename：符号感知重命名（Q235-4，2026-08-22）

**需求**：借鉴 GitNexus「重命名禁用查找替换，必须用符号感知 rename
工具」。我们的教训：Q232 move 脚本文本替换误删代码行（rg_bfs.go func
行、action.go 变量行）——文本替换不感知符号边界。

**设计**：`asttool rename <file.go> <old> <new> [--scope pkg|file]
[--dry-run] [--include-tests]`：

- AST Ident 遍历替换（astutil.Apply）——字符串/注释/import 路径不动
- 声明跟随：包级函数+调用处 / 类型+使用处 / 方法+选择器 / 局部变量
  （var/短声明/参数）+ 引用
- 遮蔽：词法作用域栈（根=包级声明），声明点起生效（p <= pos 边界——
  遮蔽声明处 ident 命中局部而非包级，防包级重命名误改）；局部遮蔽
  作用域内引用不替换
- 方法重命名近似：同文件 SelectorExpr.Sel 全替换（无类型信息，文件内
  有同名结构体字段时需人工复核——头注释明示）
- 冲突检测：新名与包级声明/同 Recv 方法集冲突 → 报错不写文件
- scope=pkg 预扫描全局声明（跨文件引用文件不误报「未找到」）+ new 名
  跨文件冲突检测；--scope file 只改指定文件

**坑**（测试驱动发现）：
1. 声明处 ident 被 astutil 二次命中 identReplacer → seen 标记防重复
2. nearestDecl 边界 `p < pos` → 遮蔽声明处落入包级被误改 → `p <= pos`
3. scope=pkg 引用文件（无声明）resolveMode 误报 → global 模式沿用

**验证**：rename_test.go 9 用例（包级函数/类型/方法/局部变量/遮蔽/
冲突/dry-run/scope file/scope pkg）全绿；真实文件 dry-run 验证
（file 单文件、pkg 跨文件 rg_sql.go+rg_where.go 正确列出）。

---

## 66. Q235 六项借鉴总览 + query context 聚合查询（Q235-5，2026-08-22）

调研 GitNexus（Agent 上下文的神经系统——预计算关系智能 + AI 代理
协作工程实践）后选取六项落地（设计文档 docs/design-q235.md，实施
完成后归档删除，本节省略号内为最终形态）：

| # | 借鉴项 | 落点 | 完成 |
|---|---|---|---|
| ① | impact-before-edit 规则 + 非阻断 hook | AGENTS.md 强制流程节 + .claude/hooks/impact-check.sh（PreToolUse，只提示不拒绝） | 3faac62 |
| ② | asttool rename 符号感知重命名 | §65（Q235-4） | 3f3ae11 |
| ③ | Runbook 故障速查表 | docs/runbook.md（14 条真实踩坑） | 9572cae |
| ④ | DoD 交付清单 + 五轴自检 | docs/DoD.md + AGENTS.md 导航 | 9572cae |
| ⑤ | query context 聚合查询 | 本节约（下述） | 本批 |
| ⑥ | schema 加法自动迁移 | §64（Q235-3） | 3376331 |

**⑤ query context（借鉴 GitNexus context 工具——一次调用返回完整
上下文，替代多次查询链，省 token、小模型可用）**：

- `codeintel query context <节点> --repo <path>`：一次返回 symbol +
  callers/callees（depth 1）+ fields（按 direct_read/write/
  indirect_write 分组）+ chain（summary 生命周期主链）+ traces（值流
  depth 4）+ dispatch（接口节点候选）
- action 层 Context(input) 编排——**全部复用现有 repo/action 查询，
  无新增图逻辑**；子查询失败部分降级（字段 null 不整体失败），主字段
  （symbol）失败整体失败
- **MCP 地基**：编排与传输解耦，未来 MCP 暴露直接复用 action.Context
  （只加 transport 层）
- server `/api/context?node=<锚点>`（缺 node 400 / 未知符号 500）
- traces 深度固定 4（上下文摘要级，防输出过载；深链用 value-trace）

**验证**：action_context_test.go 4 用例（完整结构/字段锚点 chain/
接口 dispatch/未知符号）+ CLI + server 测试；13 包全绿 + e2e-fixture
38 项；go2o 实测：orm.Save（fields+chain+traces）与 init（49 callees
一次拿到），含进程启动 179ms。

---

## 67. 匿名分配类型短名（Q235-6，2026-08-22）

**背景**：调研「ssa 中间量名称场景」时发现 go2o 4814 个 tN Alloc——
经 probe 实验（go/ssa v0.26）确认 **Alloc.Pos 语义**：`&T{}` 指向复合
字面量 `{`（非变量 Ident）、`make()` 指向 make 关键字、标量变量
（`var a int` / `b := 1`）不产生 Alloc、仅被取址变量声明的 Pos 指向
变量 Ident。**4814 个 tN Alloc 全部是匿名分配**（`&proto.String{}` /
grpc 生成的 `&UnaryServerInfo{}` 等）——无源码变量名，tN 语义正确
但展示不可读。

**改动**（纯展示优化，ID/图结构/边不变，不影响判定逻辑）：

1. `allocTypeShort`（fe_helpers.go）：取最后一个 `/` 之后并**补回
   `*`/`[]` 前缀**——`*` 与 `[]` 在包路径之前直接取 `/` 后会丢
   （初版两次迭代踩坑：先 TrimLeft 去前缀丢形态、后取 `/` 丢 `*`）；
   **保留末段包名与指针/数组形态**（`*github.com/.../proto.String`
   → `*proto.String`，用户确认）；无包路径（`*interface{}` /
   `*member.Member`）取本身
2. emitValue 通用分支：Alloc 且 Name 仍 SSA 名（tN）→ 类型短名；
   phi 等纯中间值仍回退 slot
3. instancePath Alloc 分支：idents 命中预声明标识符（make/new/len
   等关键字位置）不算变量名（防某些 go/ssa 版本 make Pos=关键字
   的误恢复）
4. alias 路径（valueNodeID / objectIDOf）同步类型短名回退

**效果**（go2o 实测）：tN Alloc 4814 → 3；value-trace 展示
`← t0:73` → `← *proto.messageServiceClient:73`（`*` 与末段包名保留，
用户确认：`[]`/`*` 是类型形态信息）。make 的 `[]int` → `[]int`。
取址变量声明（arr）仍恢复源码变量名（回归保护）。

**测试先行**：fe_anon_alloc_test.go 2 用例（匿名 &T{} 类型短名 +
make 防误恢复；取址变量仍恢复变量名）；13 包全绿 + e2e-fixture
38 项。

**遗留**：FieldAddr 的实例路径基址仍是 tN（`t0.cc`）——instancePath
基于 SSA 名拼接，与节点 Name 不一致（展示瑕疵，ID 链一致）；修复需
改 instancePath 的 tN 基址恢复，见 §68（Q235-7）。

---

## 68. 字段路径基址 tN → 类型短名（Q235-7，2026-08-22）

**用户视角问题**（Q235-6 后复查真实 value-trace 发现）：tN 仍出现在
**用户必读的字段路径**里——`t21.AccountEmail [写]:118 [条件: userType==1]`
——用户不认识 t21，且同一字段 3 个分支写点（67/118/159）因 tN 前缀
看不出是同一对象字段。这是 §67「遗留」从用户视角升级为**最显眼的
干扰源**（非展示瑕疵）。

**设计**：instancePathDepth 的叶子回退处（Q179 recoverVarName 之后）——
仍为 SSA 名且是 Alloc（匿名分配基址）→ 回退类型短名（allocTypeShort，
保留 * 与末段包名）：

- `t21.AccountEmail` → `*payment.PayMerchant.AccountEmail`
- `t0.cc` → `*proto.messageServiceClient.cc`
- 变量名恢复（idents 命中 / Q179 assignTargets）**优先级不变**——
  `var arr T` 场景仍显示 `arr.AccountEmail`（类型短名只在恢复失败时兜底）
- Phi 基址（非 Alloc）保持 SSA 名（结构性盲区，不变）

**影响面**（instancePath 全局调用点统一受益）：
1. 字段节点 instance_path / Name / **ID**（accessID 含 instance）——
   reindex 兼容（构建内自洽）
2. emitValue ⑥/通用分支：instancePath 返回非 SSA 名 → 分支行为变化
   ——ID 从 `#t0@行号`（slot）变 `#*payment.PayMerchant`（实例路径），
   Name 一致（殊途同归）；Q205 统一逻辑（*alloc 与 Alloc 同节点）依赖
   `ext.values` 缓存命中，不受 instancePath 返回值影响——**go2o
   SelectAttr 案例回归验证**
3. cf_call 参数路径 / summary_apply ORM 基址 / fe_elements 容器路径
   同步可读

**边界**：不改 recoverVarName 的 Q193 精确匹配（Call 恢复收窄保持）；
不改 phi/纯中间值（§66 分类的 C 类）。

**测试先行**：新用例（匿名 &Inner{} 基址字段 instance_path =
`*mtest.Inner.Value`；变量名恢复回归 arr.Value）。

**实现**：instancePathDepth 叶子回退（recoverVarName 后）加 Alloc 类型
短名兜底；emitValue 的 UnOp/*alloc/Alloc 三分支 ID 构造统一走
`valueIDByInstance`——类型短名（含 */[]/. 特征）同函数内同名附加
@行号消歧（phi 两分支同类型匿名分配防 Q155 误合并），源码变量名
（arr）保持合并（Q205 shadowing 语义）。

**验证**：13 包全绿（-race）+ e2e-fixture 38 项；go2o reindex 后
`t21.AccountEmail [写]` → `*payment.PayMerchant.AccountEmail [写]`、
`← t21` → `← *payment.PayMerchant`；cf_edges_test 断言更新（returns
边 source `#t` → `#*mtest.T`，类型短名更可读）。

**边界**：非 Alloc 基址（lifting 寄存器/phi——recoverVarName 恢复
失败的 Call 场景，Q193 收窄）保持 tN——go2o 实测剩余 1789 个
instance_path tN 前缀（t6 read 104 等）均属此类，不在本范围（见
§66 A 类 Call 待评估）。

---

## 69. 链级展示：tN 全量回退类型短名（Q235-8，2026-08-22）

**用户视角验证**（链级 before/after）：构造含三形态的数据流链
（`u := svc.GetOrm()` 无参调用 / `brands := svc.GetBrands(svc.GetID())`
嵌套调用 / `return &T{}` 无赋值）——**before** 链在 GetBrands 内部
断链：`← t4:20`（切片字面量 MakeSlice 非 Alloc，用户无法与调用方
brands 联系）；**after** 显示 `← []*tndemo.Brand:20`——整条链
`*tndemo.T:24 → u:28 → brands:29 → u.Brands [写]:30` 前后可联系，
tN 从链上消失。

**改动**（承 Q235-6/7）：
1. emitValue 通用分支：tN 回退类型短名从 Alloc 扩展到**全部指令**
   （Call/MakeSlice/Convert 等）；**phi 保留**（分支汇合语义）
2. alias 路径 valueNodeID 同步扩展（非 phi 回退）

**评估**（probe 确认）：go/ssa 的 Call.Pos = **Lparen**（左括号——
builder.go:1002 `c.pos = e.Lparen`）——原 recoverVarName 的
`p == callPos`（Lparen）**有效**：无参/有参调用赋值均恢复变量名
（u := f() / u := makeT(42) 的 Call.Pos = 调用 '('，与
buildAssignTargets 记录的 ce.Lparen 精确匹配）；嵌套内层调用
Pos = 内层 '(' ≠ 外层 callPos，防误配依旧成立。
**更正（Q236，2026-08-22）**：本节原记录「Call.Pos = Rparen、Lparen
匹配是死代码、有参数调用不恢复」系 probe 索引错位误判——token.Pos =
base+offset（base 自 1 起），直接用 `src[pos]` 反查字符错位 1 字节，
把 '(' 显示成 ')'。修正索引（`Position().Offset`）后复核 + x/tools
源码双证：Call.Pos = Lparen，恢复逻辑无死代码，行为正确（补测试
TestTempValueCallWithArgsRecovers 固化）。

**效果**（go2o）：tN 总量 2.15 万 → ~3200（Phi 1732 设计保留 +
load 1374 + Field 90 残余）。链级验证 + 13 包全绿 + e2e 38 项。

**遗留修正**：初判「load/Field 残余 tN 的 Name/ID 分离」为**统计误报**
——SQLite GLOB `t[0-9]*` 的 `*` 匹配任意字符（含 `.`），`t0.Account.
Balance`（Name 带 lifting 基址路径，ID/Name 一致、展示可读）被误计入
tN；严格纯 tN（无点）仅剩 **Phi 1732（设计保留）+ 2 残余**。真正
遗留：lifting 参数基址（`t0.Account.Balance` 的 t0 是 lifting 后的
参数寄存器，recoverVarName 对参数无 Pos 匹配）——恢复需参数名映射，
属 §66 A 类结构性边界，待评估。

---

## 70. 匿名 phi 恢复变量名 + 合成 phi 类型短名（Q235-9，2026-08-22）

**继续攻两个遗留场景**（§69/§66 记录）——probe 展示 SSA 解析形态：

- **phi 场景**：`size, lastId := 5, 0` + 循环更新——go/ssa 对短声明
  多值变量 lifting 后 phi **不保留变量名**（匿名寄存器），但 **phi 的
  Pos 指向源码声明位置**（var u / size, lastId 的 Ident）
- **lifting 参数**：参数多块使用提升为 phi——NamedRegister 时 Name
  本就保留参数名（fixture 验证既有机制已恢复）；真正匿名的是短声明
  多值/循环形态

**实现**：recoverVarName 开头加 **idents[Pos] 直接反查**——phi 的
Pos 命中源码声明 Ident → 恢复变量名（size/lastId/err/i 等）；对
Call（Pos=Lparen，§69 更正）/Alloc（Pos='{'）等非 Ident 位置天然
不命中，不影响既有路径；合成 phi（无 Pos）查不到保持原样。

**第二层**：通用分支/alias 路径去掉 phi 排除——无 Pos 的合成 phi
同样回退类型短名（`int` 比 t3 可读；汇合语义由链结构体现，不依赖
名字）。

**效果**（go2o）：纯 tN 1734 → **0**（size/lastId/err 422/i 45/arr
等恢复变量名；无 Pos 合成 phi 回退类型短名）；13 包全绿 + e2e 38
项。**tN 从索引中彻底消失**（Q235-6/7/8/9 四轮治理 2.15 万 → 0）。

---

## 71. value-trace 四格式输出（Q235-10，2026-08-22）

**需求**：用户反馈 value-trace 输出格式看不懂（超长 canonical ID
刷屏、英文边类型、行号无源码对照、函数分组割裂链）——优化为分组
文本 + 树形图 + mermaid 图 + json 四种格式。

**设计**（用户确认）：分组按**锚点行等号左右**分类来源侧节点：
- 写入值：等号右边变量（`u.Brands = brands` 的 brands）
- 对象：等号左边路径基址（u——字段所属对象）
- 来源：更深层的值产生处（递归子层）
- 去向：dir=1 使用链

**实现**：
1. TraceRow 加 FilePath；GetValueTrace SQL 补 file_path 列（ssa_value
   无 file_path——Go 层批量从函数节点补，**missing 以 index 为键**——
   同函数多节点共 FuncID 以 FuncID 为键会后者覆盖漏填）
2. CLI vt_render.go：文本（分组+源码片段+短锚点）/ --format tree
   （ASCII 树 ├─└─）/ --format mermaid（flowchart LR）/ --json 保持
3. 源码片段：FilePath+行号读文件（截断 60 字符，缓存）

**坑**：单连接池——rows 未 Close 时开新查询静默失败（补函数文件
查询须先 rows.Close）；replace 全量替换误伤 GetValueTraceMulti 的
scan（SQL 加列但 scan 未对应 → 列错位 → SummaryChain/Lifecycle
去重错乱——测试回归暴露）。

**效果**（go2o 实测）：`AccountEmail: req.AccountEmail,` 等源码片段
随节点展示；分组/树形/图四种格式。13 包全绿 + e2e 38 项。

**遗留**：复合字面量初始化锚点（`AccountEmail: req.AccountEmail,`
无等号）分组退化为全「来源」——等号解析需扩展复合字面量形态。
**解决（Q236，2026-08-22）**：splitAssign 扩展——无等号时识别
`Key: value,` 冒号形态：右侧去行尾注释 + 去尾逗号后按完整表达式
匹配节点 instance_path（`req.AccountEmail`）→ 归「写入值」；左侧
字段名非对象基址（对象在字面量赋值目标处，行内取不到），不产生
「对象」组。文本/tree/mermaid 三种格式共用 classifySource 同步受益
（补测试 TestValueTraceFormatCompositeLiteral[Tree]）。

---

## 72. mermaid 父子链连线（Q235-11，2026-08-22）

**需求**：用户反馈 mermaid 节点关系不友好——全部直连锚点 W（星形），
丢了层级（brands 的来源是 GetBrands 内部构造）。

**实现**：GetValueTrace CTE 增加 parent 列（递归时带出当前节点 id，
反向/正向 UNION 各加 d.id）；TraceRow 加 ParentID；最终 SELECT 按
c_iface 模式取最小 depth 的 parent。mermaid 渲染：depth=1 连锚点 W，
depth>1 连 ParentID 对应节点（S3 --- S2：GetBrands 构造 →
brands）；depth=1 的写入值/对象带分组名标签。

**效果**：
```
W["u.Brands [写]:30"]
S1["对象 u:28"] --- W
S2["写入值 brands:29"] --- W
S3["[]*tndemo.Brand:20 ((Svc).GetBrands)"] --- S2   ← 父子链
S4["*tndemo.T:24 ((Svc).GetOrm)"] --- S1             ← 父子链
```

**PDF 输出修复**：value-trace 示例 PDF 的 mermaid 图未显示——根因：
单页内容溢出，图插入 rect 在页面外（images=1 但不可见）——重写
生成脚本（分页：y 超限 new_page；图独立段），pymupdf + Noto CJK
（reportlab 对 DroidSansFallback 字形渲染失败——黑方块）。

**验证**：13 包全绿 + e2e 38 项；mermaid 父子链 + PDF 3 页（图在
第 2 页）。PDF 宽度适配：mermaid.ink `?width=2000` 高分辨率渲染 +
插入时宽度优先缩放（min(可用宽/图宽, 可用高/图高)）+ 居中。

---

## 73. 方法调用接收者补充来源 + 文本来源树归组（Q235-12，2026-08-22）

**需求**：用户指出 `u := svc.GetOrm()` 的完整来源应含**接收者 svc**
（u 来自 svc 对象的方法调用）——此前来源链只有 GetOrm 内部
`return &T{}`，缺调用对象。

**实现**（渲染层补充，不动图/边——安全）：
1. `receiverSource`：节点源码行若为方法调用赋值（`u := svc.GetOrm()`）
   ——提取接收者（svc）并向前扫描找其定义行（`svc := &Svc{}`）——
   补充为「来源」子层节点
2. 文本格式重构为**来源树**：depth=1 写入值/对象为顶层组；depth>=2
   按 ParentID 归入对应顶层组的子来源层（与 mermaid 父子链一致——
   `*tndemo.T` 归 u 子层、`[]*tndemo.Brand` 归 brands 子层）；
   receiver 与深层来源并列在子层

**效果**（tn-demo）：
```
  对象 ←
    u:28   u := svc.GetOrm()
      来源 ←
        svc:27   svc := &Svc{}                ← 接收者
        *tndemo.T:24   func (s *Svc) GetOrm()...
  写入值 ←
    brands:29   brands := svc.GetBrands(svc.GetID())
      来源 ←
        svc:27   svc := &Svc{}                ← 接收者
        []*tndemo.Brand:20   return []*Brand{{Name: "a"}}
```

**验证**：13 包全绿 + e2e 38 项。go2o 复合字面量锚点（无等号）
仍退化全「来源」（§71 遗留）。

---

## 74. export-pdf skill：查询结果导出 PDF（Q235-13，2026-08-22）

**需求**：把 value-trace 四格式导出 PDF 的流程沉淀为 skill（仓库内
版本化，可软链全局）——源码带行号 + 文本/tree/mermaid/json + mermaid
渲染图。

**沉淀**（skills/export-pdf/）：
- SKILL.md：用途/前置（pymupdf + 网络）/使用/技术要点
- scripts/value-trace-pdf.py：主脚本（--repo/--anchor/--out/--bin/
  --depth/--src-file/--title）——CLI 四格式查询 + mermaid.ink 渲染
  （失败自动跳过图）+ pymupdf 构建（分页/宽度适配/中英混排）
- scripts/render-mermaid.py：独立 mermaid.ink 渲染（可单独用）

**技术要点沉淀**（Q235-10/11/12 教训入 skill）：
- 字体：PDF 标准字体（courier 英文等宽 + china-s 中文）不嵌入——
  文件 ~240KB（Noto CJK 全嵌入 21MB 教训）；中英混排分段绘制
  （china-s 对英文全角宽度——字母间隔过大教训）
- mermaid：width=2000 高分辨率渲染 + 插入时宽度优先缩放居中
- 分页：y 超限自动 new_page（单页溢出图插到页面外教训）
- 无网络：mermaid.ink 失败跳过图继续

**验证**：tn-demo 端到端跑通（3 页、图在第 2 页、237KB）。

---

## 75. Q236 收尾：复核更正 + 复合字面量分组 + 项目自举（2026-08-22）

本会话三项收尾（P0/P1/P2 排序执行），均为内嵌更正段的汇总：

1. **P0 — Call.Pos 结论复核（更正 §69/§70 错误记录，非死代码）**
   probe 索引错位发现：`token.Pos = base + offset`（base≥1，多文件
   递增），直接 `src[pos]` 反查错位 1 字节把 '(' 显示成 ')'——§69 原
   记录「Call.Pos=Rparen、Lparen 匹配死代码、有参数调用不恢复」系此
   误判。修正索引（`Position().Offset`）+ x/tools v0.26 源码
   （builder.go:1002 `c.pos = e.Lparen`）双证：**Call.Pos = Lparen**，
   recoverVarName 恢复逻辑正确（无参/有参调用均恢复变量名；嵌套内层
   Pos=内层 '(' ≠ 外层 callPos 防误配）。补测试
   TestTempValueCallWithArgsRecovers 固化（此前无有参调用覆盖）。

2. **P1 — 复合字面量键值对锚点分组（解决 §71 遗留）**
   splitAssign 无等号时识别 `Key: value,` 冒号形态：右侧去行尾注释
   + 尾逗号后按完整表达式匹配节点 instance_path（req.Email）→ 归
   「写入值」；左侧字段名非对象基址（对象在字面量赋值目标处，行内
   取不到），不产生「对象」组。文本/tree/mermaid 共用 classifySource
   同步受益。补复合字面量 fixture 测试（行号对齐教训）。

3. **P2 — go2o serve 二进制重建**
   旧二进制（8/18）嵌入 Q228 时代的 er.html——`go build` 重建后
   strings 命中 Q230×8，serve 验证 `/er.html` 200 + `/api/er` 200。
   教训入 runbook #16：前端 go:embed 构建时打包，改 `assets/web/`
   后必须重新构建二进制。

4. **项目自举**：用户明确后续分析/修改/搜索本项目自身用 codeintel
   命令（`./codeintel query ... --repo /home/schaepher/Codes/ana`）——
   已 reindex 本仓库索引（45MB，含最新逻辑）；写入 AGENTS.md 自举节
   与全局记忆。教训入 runbook #15：源码位置反查一律经 Position。

---

## 76. --repo 缺省当前工作目录（Q237，2026-08-22）

**需求**：用户两点要求——①`--repo` 不传时默认找当前工作目录（在仓库
内直接 `codeintel init/query/serve ...`）；②文档不硬编码本仓库绝对路径
（目录可能被重命名，与现状不一致）。

**现状**：query/clean/serve/export/export_graph 已默认 "."（resolveRepo
兜底）；init/reindex/update 报 `--repo is required`（exit 2）；rule/
precompute 的 parseRepoFlag 返回空串报错；main.go extractRepoDir 空时
日志保持 stdout。

**改动**：
1. init/reindex/update：`repo` flag 默认 "."，删除 `--repo is required`
   分支（Q237 注释）
2. parseRepoFlag（rule.go）：未指定默认 "."——precompute/rule 的
   `repoDir == ""` 报错分支随之删除（不再可能为空）
3. main.go extractRepoDir：未指定回退 os.Getwd()（日志与 db 同目录，
   缺省即 cwd/.codeintel）
4. AGENTS.md 自举节 / 全局 skill / 记忆：去掉本仓库绝对路径硬编码，
   统一为「在仓库内直接跑（--repo 缺省 = 当前目录）」

**测试**（先行）：TestCmdInitNoRepoDefaultsToCwd / TestCmdReindexNoRepo
DefaultsToCwd（chdir fixture 后缺省跑，断言输出命中 fixture 路径且不再
exit 2；发现 cmdInit(nil ctx) 会 panic——测试须传 context.Background()）、
TestParseRepoFlagDefaultsToCwd。13 包全绿。

**效果**：`cd <仓库> && codeintel query symbol ...` 直接可用；外部仓库
仍需 `--repo <path>`（语义不变）。

---

## 77. 全局注册表 + worktree/workspace（Q238，2026-08-22）

**需求**（四轮设计访谈收敛，design-q238.md 已归档）：
- `~/.codeintel/codeintel.db` 全局注册台账；init 后自动注册（含路径）
- 全局任意位置可用 `--repo <短名>` 指定已注册仓库
- 支持 git worktree（独立索引 + worktree_of 关联）与 workspace
  （把所涉及项目创建 worktree 到 workspace 目录）

**实现**：
1. **存储层**（sqlite registry）：repos 表（path UNIQUE/module/go_mod_count/
   head_commit/build_id/last_built_at/is_worktree/worktree_of/workspace/
   registered_at）；缺失自动重建（Q12）；列变更自动重建表+迁移数据
   （Q16 不丢台账）；单写者 busy_timeout=5000
2. **worktree 检测**（detectWorktree）：.git 目录=主仓库；.git 为
   gitdir 指针文件=worktree（解析 `<主仓库>/.git/worktrees/<名>` 前缀）
3. **注册钩子**：init/reindex 成功注册（含 worktree 归属、HEAD、
   build_id=CommitSHA——BuildResult 无 BuildID 字段）、update 成功刷新
   （registered_at 不变）、clean 注销（级联 worktree 条目）、失败不注册；
   注册失败仅警告（非必需前置）
4. **--repo 四步解析**（ResolveRepoRef）：文件系统存在 → 注册表路径
   后缀（arg 以 / 开头）→ 目录名 → module 名；唯一命中即用，多命中
   报候选（不静默），未命中原样；缺省 cwd 非仓库报错附引导
   （printRepoHint：已注册 N 个仓库）
5. **codeintel list**：台账（短名/路径/module/状态/worktree 归属 ⊢/
   workspace）；四态状态机（已构建/过期=HEAD 变/未构建/【missing】=
   目录消失）；过滤 --worktree-of/--workspace/--module/--stale/--unbuilt；
   --json
6. **workspace init/prune**：注册表驱动 `git worktree add`（幂等跳过、
   --repo 子集、--build 逐个构建、单失败继续汇总 exit 非零、注册
   worktree_of+workspace）；prune 清理目录消失条目（list 先标
   【missing】）

**实施修订**（git 硬约束，Q5 原「默认当前分支」不可行）：同一分支
不能被主仓库与 worktree 同时 checkout——默认 detached HEAD；--branch
用 `-b` 创建新分支（worktree add 不会自动建分支）。

**坑**（端到端实测发现）：main.go extractRepoDir 把 `--repo` 短名当
相对路径 → logging.Setup 在错误位置建 .codeintel（`--repo ana` 误建
cwd/ana/.codeintel），且污染 ResolveRepoRef 的文件系统检查——显式
--repo 值经 ResolveRepoRefQuiet 解析（不打印候选，避免与命令重复）。

**验证**：13 包全绿；端到端（真实注册表）：reindex 注册 ana →
`codeintel list` 台账 → workspace init 创建真实 worktree（注册
worktree_of+workspace，未构建）→ `--repo ana` 多命中报候选（主仓库+
worktree 同名）→ 清理 prune。测试隔离：TestMain 注入注册表目录
（防污染真实 ~/.codeintel）；isolateRegistryDir 每测试独立目录。

---

## 78. SQL 关系识别增强（Q239，2026-08-22）

**背景**（Q238 验证）：go2o 152 表 20 张孤立——4 类分析短板：JOIN 不解析
（sys_sub_station/sale_sub_item）、子查询括号并进表名（mm_member)）、
gorm Model(类型实参) 表名错（transaction_data 假表）、动态 where 盲区
（rbac 系）。四轮访谈收敛（design-q239.md 已归档）：JOIN 键对归 query
（来源作元数据）、还原深度 3 层、部分还原尽力、parser 长期候选、
完全跟随现有降噪。

**实现（四批）**：
1. **JOIN ON 键对**（B1）：parseSQLStmt 提取（INNER/LEFT/RIGHT/CROSS +
   别名映射 + AND 多键对；逗号/子查询 JOIN/无 ON 放弃）→ from/to 两侧
   filter 虚拟节点（origin=join）+ data_flows_to 边——JOIN 等值语义 =
   值流，relations BFS 自然吸收。坑：多行 SQL（\n\t\tINNER JOIN）
   stop 前导空格匹配不到——INNER 残留并进表名（sale_sub_item.order_id
   \n\t\tINNER）——ON 操作数取首 token
2. **子查询括号剥离**（B2）：表名/where 列名去尾 ')'（(SELECT ... FROM
   mm_member) → mm_member）；子查询 FROM（派生表）按 Q6 放弃
3. **gorm Model(类型实参)**（B3）：chainTableNameValue 兼容 Value 风格
   方法调用（链式中间值 Method=nil、Value=MethodValue——此前只查
   Method 导致 Table/Model 分支对链式调用从未生效，Q177 隐藏失效）；
   实参 Args[1]（Args[0]=receiver）；any 参数 MakeInterface 解包；
   类型实参 → tableNameOf。wal_wallet_log 恢复
4. **动态拼接还原**（B4）：resolveSQLString——常量 / Sprintf 模板 + %s
   实参值流（嵌套 Sprintf / 跨函数参数静态调用点追溯，深度 3）；
   变参打包 slice 解包（Alloc/MakeSlice + IndexAddr + Store 序列）；
   部分还原不误报；只处理 string Kind

**go2o 复检**（端到端）：mm_member) / transaction_data 假表消失；
wal_wallet_log 出现 + 107 关系；sys_sub_station → sys_district fk；
sale_sub_item 1→15 条（多行 JOIN 修复）；**rbac 系保持孤立为合理盲区**
——where 来自 RPC 请求参数（r.Params.Where 用户输入）+ dao 接口调用，
静态无法还原（非 bug，文档标注）。

---

## 79. 表间通路查询（Q241，2026-08-23）

**需求**：添加 action——获取表 A 到表 B 之间的通路（从一张表可以找到
另一张表的数据，中间可能跨过 mapping 表或其他关联表）。

**设计**（design-q241.md 已归档，访谈确认）：独立 `query table-path`
子命令（与 query relations 并列表级家族）；同跳数多路径文本输出类型
优先级最优一条（fk>query>write>read）、--json 全列候选；--max-hops
默认 6。

**实现**：
- action：Actions.TablePath（relations 全量 GetTableRelations 建表级
  无向邻接——同表对多条边取类型最优；BFS 最短跳数 + 前驱边集合回溯
  全部同跳数路径；类型序列字典序最小为最优）+ ResolveTableName（大小
  写不敏感精确匹配，多匹配报候选）
- CLI：query table-path <表A> <表B> [--max-hops N] [--json]；输出
  `表A.列 → [类型] → 表B.列` 每步列对（用户可据此追溯代码）

**坑**（测试驱动）：fixture 缺中间 SSA 值节点 → 值流边被 SaveBatchStats
外键约束静默跳过 → relations 链断（只有列名呼应的 fk 规则 B 命中）——
补 tN/xN 节点；parseQueryFlags 已消费 --json（f.json）——table-path 需
经参数传入；entrylog 约定 enter/exit 用 logger.Info（AST 测试校验）。

**测试**：直接关联 / 跨 mapping 表（2 跳）/ 不可达（exit 非零）/
--json 结构 / 同跳数多路径类型优先级（fk 链胜 read 链）。

---

---

## §80 Q243/Q244 Agent/UX 批次（2026-08-23）

**背景**：Agent 视角 + 普通程序员视角的 UX 改善批次（任务 #216-221/#211-215）。
Q243 = Agent 向（JSON 契约 / MCP / 新鲜度 / 确定性）；Q244 = 意图命令。

### §80.1 Q243 JSON 输出契约（#219）

query context 直接 marshal domain.CodeEntity/Fact/FunctionFieldSummary/
TraceRow——无 json tag 时输出 Go 默认 camelCase，与其余命令 snake_case
不一致。**domain 12 个输出类型统一加 snake_case tag**；契约文档
docs/json-contract.md（标准 + 核心类型 + 各命令结构 + 稳定性承诺）；
json_contract_test.go 固化（禁止 camelCase 键）。server /api 前端私有
契约（fullPath/funcName）不承诺。

### §80.2 Q243 MCP server（#216）

`codeintel mcp [--repo]`：stdio MCP server，**go-sdk**
（github.com/modelcontextprotocol/go-sdk v1.7.0，协议由 SDK 实现，不
手写 JSON-RPC）。13 个工具（symbol/fields/callers/callees/impact/trace/
value_trace/context/table/relations/table_path/summary/module_calls）：
参数结构体 json tag 即 inputSchema（自动生成），输出复用 #219 契约；
工具错误 → isError（文本带原因）。测试：内存 transport + SDK client
直连。注：go get 顺带升 x/tools v0.26→v0.42——ssa 全量验证无破坏。

### §80.3 Q243 索引新鲜度显式化（#217）

staleInfo 原为 timestamp 比较（build 时间 vs HEAD commit 时间）——
不可靠。升级：build_metadata.commit_sha vs git HEAD SHA 比较（SHA 不同
→ 提示「基于 commit <sha>，HEAD 为 <sha>，N 个文件未索引」）；SHA 一致
但工作区变更 → 提示文件数（排除 .codeintel/ 产物目录）；commit_sha 空
回退 timestamp（兼容历史构建）。MCP 集成：staleWrap 包装全部工具——
结果非错误且过期时 content 追加 `[stale]` 标注（Agent 可见），
content[0] 契约 JSON 不变。

### §80.4 Q243 输出确定性（#218）

审计全部 map range 输出点：vt_render groups/query_fields groups 为
slice 或固定 key 顺序（确定）；非确定的是 mermaid 渲染——relations
（列节点/子图/fromCols）与 module 边（export graph --type modules）
遍历 map 随机。修复：收集后 sort.Strings / 按 (from,to) 排序。
table-path BFS 复查：adj/preds 值为 slice，顺序确定（无 map range）。
测试：连续 10 次输出一致（修复前第 6 次即不同）。

### §80.5 Q244 意图命令 before/trace + serve 首屏（#211）

普通程序员入口：不问「用哪个子命令」，只问「改这个会炸谁」（before）
与「数据从哪来到哪去」（trace）。决策（访谈确认）：before + trace 两个
命令；serve 首屏本轮做；目标形态分派。

- `codeintel before <符号|字段|表>`：目标形态分派（含 '.' 的字段路径
  优先字段→回退符号/表；纯名优先表→回退符号；输出 target.kind 标注）
  → 符号聚合 callers(深度2)+impact(深度3)；字段聚合 writers/reads
  （AllSummaries 按 field_path 过滤）；表聚合 relations+columns。
  文本三段式（目标/影响面）；--json 契约（缺省组 omitempty）
- `codeintel trace <字段|符号|表>`：值流全链（ValueTrace）+ 生命周期
  主链（SummaryChain）；表目标输出关联链
- serve 首屏：index.html 加「常用查询」速览条（before/trace/relations/
  table-path 命令示例 + 复制按钮 + ER/模块页链接）

**测试**：action 层（形态分派 symbol/field + Before 聚合 + TraceFlow）
+ cli 层（before 符号/字段/表文本 + JSON 契约 + trace 文本/JSON）。

## §81 排障树脚本化 + 防忘机制（Q245，2026-08-23）

**背景**：本会话排障经验拆为双文档——「事后树」
docs/troubleshooting-tree.md（怎么找问题，五步定位法 + 症状分支）
与「事前树」docs/prevention-tree.md（怎么让问题不发生，五层拦截）。
本 Q 把树中可脚本化条目固化为 scripts/ 工具（AI 直接调用不再
现写），并用「pre-commit 硬拦截 + PostToolUse 软提醒」双机制防止
AI 忘记验证。细节引两棵树/runbook，此处不重复。

**交付**：
- `scripts/verify.sh`——全量验证基线（事后树主干步骤 5 固化）：
  TMPDIR 自动切换（runbook #1）+ build + vet + -race -count=1 -p 1
  逐包 timeout 300s（挂起自动终止，事后树分支 B）；`--quick` 供
  提交前（build + vet + 非 race 单测）。失败退出非零。
- `scripts/dbdiag.sh`——sqlite 库健康诊断（事后树分支 D1 固化）：
  表行数 / build_metadata 最新 3 条 / relation_candidates marker 行
  提示。查询结果不对时先跑它确认数据在不在，免临时写 sqlite3
  查询或临时 diag 测试。
- `scripts/assert_replace.py`——带断言文本替换（runbook #10 固化）：
  默认断言恰好 1 次，`--all`（≥1 次）/ `--count N` 变体；不满足
  退出非零，杜绝 str.replace 静默失败。
- `scripts/install-precommit.sh`——安装 pre-commit hook：commit 前
  自动跑 verify.sh --quick，失败拒绝提交（防忘硬拦截；本仓库已装，
  含 GIT_* 环境变量防护）。
- `.claude/hooks/verify-remind.sh` + settings.json PostToolUse——
  改 Go 文件后提醒跑 verify.sh（防忘软兜底，覆盖未装 pre-commit
  场景；与 impact-check.sh 同模式）。
- AGENTS.md 强制流程第 4 条注册 + 两棵树对应条目标注「已固化」；
  runbook 新增 #17。

**实战抓到真坑（runbook #17）**：机制首次运行即拦截一次提交——
git commit 的 pre-commit 阶段设置 GIT_INDEX_FILE 指向提交用 index，
hook 内嵌套 git 命令（workspace 测试的 git worktree add、增量构建
的 git 检测）继承后报 "index file open failed: Not a directory"
（cli 包 workspace 测试 6 个失败 + server 增量构建 409→202 快速
失败）。修复：hook 开头 unset GIT_INDEX_FILE/GIT_DIR/GIT_WORK_TREE
（verify.sh 内双保险）。

**验证**：assert_replace 5 用例（恰好 1 次 / --count / --all /
拒绝路径）；dbdiag 对仓库自索引正常；quick 与全量（13 包 -race）
基线通过；commit 触发 pre-commit 实战全绿。commit 1b95890。

---

**文档结束**。本版由 go-cpg v1.0 设计文档（2026-08-13 之前版本）整体适配而来：保留全部 SSA 语义与映射规则，重塑为 codeintel 适配器形态；§1–§12 为设计正文（Q1–Q73），§14 为 2026-08-14 实现阶段需求增补（Q74–Q83），§15 起为实现记录（Q84–Q245，逐 Q 编号 + 日期）。

## §82 表识别完整性修复（Q250，2026-08-23）

自举验证触发：用户问「检查数据库里的表，是否都被正确识别到」。
自查流程（沉淀为方法论）：重建索引 → 提取 SQL 表级节点（type_string=
sql 且无点/括号/中括号的 field_access）→ 与代码 CREATE TABLE 定义 +
SQL 引用对比 → 4 个形态缺口逐项 test-first 修复：

1. **UPDATE 子串误命中**（最隐蔽）：分支判断 `Contains(upper, "UPDATE")`
   对 `SELECT updated_at FROM relation_progress` 先命中 UPDATE 分支，
   从 `D_AT` 处切出假表 `d_at`（#249 只修了 WHERE 别名，漏了分支）。
   同理 CREATE TABLE DDL 里的 updated_at。修复：语句类型改词边界正则
   `\bUPDATE\b`（updated_at 的 update 后是 word char，词边界不成立）。
2. **SELECT 列段噪音**：`SELECT DISTINCT callee_id` → DISTINCT 并进列名；
   `COALESCE(a,''), b` 内部逗号把函数段劈成 `'')` 残片。修复：顶层逗号
   拆分（括号内不切）+ DISTINCT/ALL 前缀剥离 + validSQLColumn 过滤
   （emit 层 read/write 列节点兜底同规则）。
3. **多行 SQL FROM 不识别**：`SELECT ...\n\t\tFROM function_field_summary`
   ——`" FROM "` 子串匹配不到 tab 前导。修复：`\bFROM\b` 词边界。
4. **Prepare 批量写恒判读**：内置配置 `SQLWrite: fn=="Exec"`——批量写
   走 `tx.Prepare(insertSQL)` + `stmt.Exec(args)`，SQL 在 Prepare 处解析
   恒 read。修复：语句类型覆盖方法名判定（sqlStmtIsWrite：INSERT OR
   REPLACE/IGNORE、REPLACE INTO、UPDATE、DELETE FROM 词边界）；写分支
   补表级 write 节点 + 无值实参列节点（Prepare 无值也可知写目标列）。

配套：INSERT OR REPLACE / REPLACE INTO 语句形态（repo_write 批量写）
原不识别，并入 reInsertOrReplace 分支正则。

**验证证据**：13 包 -race 全绿 + verify.sh OK；重建索引后 10 张真实表
（build_metadata/edges/function_field_summary/nodes/relation_candidates/
relation_progress/relation_rules/repos/summary_origins + registry repos）
全部 read+write 双向识别（修前 3 张表无表节点、2 处噪音）；噪音扫描
（DISTINCT/引号残留/括号残留/d_at）归零。测试新增 4 组用例。

**方法论沉淀**：功能交付后主动做「表识别完整性」自检——真实表集合
从 CREATE TABLE + SQL 引用双向收集（词边界），与索引表节点对账；
噪音面（子串误命中/关键字/引号/括号/CTE 名）显式扫描归零。

## §83 Wiki ER 图页面 + CTE/占位符噪音修复（Q251，2026-08-23）

grilling 确认（Q1-Q5 接受推荐）：wiki 增加**独立 ER 图页面**——md
独立文件 er.md + html 独立导航项 #er（架构图后/表清单前）；mermaid
erDiagram 渲染（零新依赖，与架构图/时序图同款）；数据复用已算
relation_candidates、未算时 wiki 生成同步兜底计算；粒度表级节点 +
列级标注（label `from_col→to_col [fk/query]`）；只画 fk/query 直接
键关联（write/read 间接关联不画）；yaml tables.hidden 白名单复用。

**真实验证抓到 3 个数据层噪音**（er.md 首版输出）：

1. **递归 CTE 引用当表**：value-trace 查询
   `WITH RECURSIVE back(...) AS (...) UNION SELECT ... FROM edges e JOIN back d`
   ——递归分支的 `JOIN back`/`FROM walk` 把 CTE 名（back/walk/reach/
   flows/e/def_trace/fwd_trace）当表，ER 图出现假实体 + 假键关联
   （如 e.source_id → back.id）。修复：parseSQLStmt 提取 CTE 定义名
   （`name(cols) AS (` 正则），主表/JOIN 表是 CTE 名则跳过；FROM
   段全局扫描注册别名（UNION 递归分支的 `FROM edges e` 别名缺失
   会把 e 当表名）。
2. **fmt.Sprintf 动态 SQL 的 %s 占位符**：`WHERE %s = ?`——whereColRe
   正则搜索把 `%s` 的 s（% 后标识符片段）当列名（edges.s）；JOIN
   ON `e.%s = w.%s` 的 %s 列残留。修复：whereColRe 加前导捕获组
   `(^|[^A-Za-z0-9_%.])`（RE2 无 lookbehind）排除 % 后残留；JOIN
   pair 列过 validSQLColumn。
3. **JOIN 列右括号残留**：`d.id)` 截断——JOIN pair 列 TrimRight(")")。

**验证证据**：13 包 -race 全绿 + verify.sh OK；重建索引后 ER 图噪音
归零（back/e/flows/reach/walk/s/%s 全消失），剩 6 张真实表的 9 条
fk 键关联（edges↔nodes、function_field_summary↔summary_origins、
nodes→relation_candidates→build_metadata/repos）全部合理。测试新增
TestParseSQLCTE（3 形态）+ %s 列用例 + TestWikiERMermaid/ERPage +
TestWikiGenerate/HTML er 断言。

**备注**：无 build_metadata 的仓库（fixture）兜底计算 finish 跳过置
done——wiki ER 图降级显示「无表间直接关联」不阻塞生成（stderr
warning）。md/html 同目录互覆盖问题：html 生成清目录会删 md——
双格式需分目录生成（wiki skill 已注明）。

## §83 补：mermaid 语法验证机制 + 两处渲染错误修复（Q251 补，2026-08-23）

用户指出「包间调用图渲染有误」——交付前未验证 mermaid 语法（交付
纪律违反，用户要求写脚本先验证）。

**真实语法错误两处**（用真实 mermaid 解析器抓到）：
1. **`[cli]` 纯方括号节点非法**：mermaid flowchart 要求 `id[文本]`
   形态——`[cli] -->|79| [action]` 解析失败（旧模块级 gRPC 图是空
   图从未渲染，包级图填内容后暴露）。修复：archNode 改
   `cli[cli]`（id 用短名保证唯一）。
2. **sequenceDiagram 参与者含括号符号名**：`(Actions).BatchSymbols->>...`
   非法——自动时序的参与者是方法符号短名。修复：参与者别名化
   （P0/P1… + `participant P0 as "显示名"`，消息行用别名）。

**验证机制固化**（用户要求）：
- `scripts/mermaid-check/`（package.json 固定 jsdom+mermaid；node_modules
  不入 git）——check.mjs 提取 html/md 全部 mermaid 块，HTML 实体还原
  后用**真实 mermaid 解析器**逐个 parse，输出 ✓/✗ + 退出码
- `scripts/wiki-check.py` 新增第 7 项「mermaid 语法」——交付前必跑
  的检查证据从 6 项扩到 7 项（html）/6 项（md）

**验证证据**：修复后 html 7/7 PASS（mermaid 8 块全部通过）、md 6/6、
13 包 -race 全绿。测试新增 TestWikiSeqMermaidAlias + archNode 断言
更新。教训：**图类生成物交付前必须过真实渲染器语法检查**（结构
断言 ≠ 渲染正确）。

## §84 SQL 解析换专业库（Q252，2026-08-23）——混合方案根治形态 bug

用户提出：SQL 解析犯了多次错误（Q220a/Q247/Q249/Q250/Q251），换
专业解析库能否更好解决。分析结论：8 类错误中 7 类是「解析器本该做
的事」（词边界/列段拆分/CTE 作用域/语句类型判定）——启发式在重新
发明解析器。但两个约束专业库也解决不了：Go 动态 SQL 残留 %s（非
合法 SQL，解析器全有全无）、SQLite 特有语法（INSERT OR REPLACE/
GLOB，vitess 是 MySQL 方言）。实施**混合方案**：

- **主路径**：vitess.io/vitess v0.24.0 sqlparser——完整 SQL 解析为
  AST 精确提取（表/别名/SELECT·INSERT·UPDATE·DELETE 列/WHERE 过滤
  列（比较运算符 + 右操作数占位符 Argument）/JOIN ON 等值键对/CTE
  定义名天然作用域）。新增 summary_sqlparse_ast.go。
- **降级路径**：parse error → 现有启发式 parseSQLStmtHeuristic
  （动态 SQL %s 残留、INSERT OR REPLACE、GLOB 场景）。
- **接口不变**：parseSQLStmt 输出契约（table/alias/cols/whereCols/
  joinPairs）原样——emit 层零改动，全部现有测试断言一次通过
  （AST 主路径与启发式输出等价）。

**版本坑**（runbook 新增）：vitess v0.24.2 要求 go >= 1.26.4（本机
/usr/local/go 是 1.26.3；GOTOOLCHAIN=auto 只对当前进程生效，
codeintel 运行时 go/packages 子进程用 PATH 的 go 报错）；v0.22/v0.23
有 go/hack/ensure_swiss_map.go 与 go 1.26 不兼容的编译错误。选定
**v0.24.0**（要求 go 1.26.2，系统 1.26.3 直接可用）。go get 会把
go.mod 的 go 版本自动提升（1.26 → 1.26.2）——预期内，examples
子模块需同步 go mod tidy。

**验证证据**：13 包 -race 全绿 + verify.sh OK；全部 SQL 形态测试
（15 基础 + CTE/别名/子查询/JOIN/%s 降级/Prepare）一次通过；重建
索引后 9 张真实表全识别、噪音（DISTINCT/引号/括号/d_at/CTE 名）
归零，与启发式结果一致。探测：vitess 对项目 18 种 SQL 形态覆盖
15（83%），失败 3 种正是降级场景。

## §84 补：%s 多候选还原（Q252 扩展，2026-08-23）

用户提议：%s 场景能否用项目自身功能（SSA 值流）还原——把所有分支
条件都加进去，尽可能让工具可解析，还失败才 fallback。实施：

- **resolveSQLCandidates（多值）**：Sprintf 实参的 phi（if/else 分支
  赋值）每分支常量各一候选；多占位符候选笛卡尔积（上限 16 防爆炸）；
  跨函数参数多调用点候选并集。resolveSQLString 变薄封装（取第一
  候选，Q239 语义不变）。
- **applySQLSummary 多候选循环**：每个候选独立解析 emit（同调用点
  同表列 → 同 id，落库 REPLACE 幂等去重）。walkEdges 的
  `WHERE %s = ?` 还原出 source_id/target_id 两分支 → 真实 filter 节点。
- **排查中连抓 4 个噪音源**（phi 还原后 %s 减少暴露了剩余残留）：
  1. **Go 反引号 SQL 的字面 `\n\t`**（不做转义）——vitess 视为非法
     token → AST 失败降级启发式。修：parseSQLStmt 第二尝试（字面
     \n\t 转真实空白后再 AST；GetGrpcCalls 真实形态）。
  2. **validSQLColumn 关键字检查大小写敏感**：`CASE` 大写绕过 `case`
     黑名单——CASE WHEN 表达式被当列名。修：ToLower。
  3. **emit 写循环漏列校验**：`INSERT INTO repos(%s)` 有值实参时 %s
     列名残留产出。修：有值循环加 validSQLColumn。
  4. **CTE 引用列**：`w.d < ?`（w 是 walk/reach 别名）剥点后 d 当
     edges 列——AST 主表是 CTE 时降级启发式，启发式剥点前只查 CTE
     名不查别名。修：AST 收集 CTE 限定符（名+别名）；启发式
     reCTEAlias 注册 JOIN/FROM 段 CTE 别名。

**验证证据**：13 包 -race 全绿 + verify.sh；噪音终扫归零（CASE/
edges.d/%s 残留/CTE 名/d_at 全无）；edges.source_id/target_id filter
节点双分支产出；ER 图 edges→nodes fk 关联完整。测试新增
TestSQLDynamicSprintfPhi（phi 双分支）+ TestSQLCaseKeywordUpper（CASE
+ 字面 \n）+ TestSQLWhereCTEAlias（CTE 别名列）。

## §85 行数治理 + funcsize + pre-commit 行数硬拦截（2026-08-23）

**16 个 >300 行 Go 文件全量拆分**（用户要求"用 skill 处理大于 300
行的 go 文件"）：line-limit skill 流程（检测 → asttool analyze/split
按主题分组 → goimports 清 import → find-misplaced/fix-comments 清
孤立注释 → verify.sh）。cli 11（wiki/mcp/wiki_html/vt_render/
relations + 3 测试）、ssa 6（applySQLSummaryOne 336 行抽读分支
applySQLRead；emitValue 手工提取）、sqlite 2。踩坑两个：
- **split 覆盖已存在输出文件**（fe_emit.go 含 emitFunctionFields 被
  emitValue 拆写覆盖）——git checkout 恢复 + 手工提取
- **测试文件命名**：`mcp_test_extra.go` 不以 `_test.go` 结尾被当普通
  源文件编译（build 报测试符号 undefined）——重命名 `*_test.go`

**funcsize 子命令**（用户要求）：`asttool funcsize <file...>`——AST
遍历函数/方法行数（含 receiver、泛型/指针/包限定），降序输出
`行数 | (Receiver).Name | 起止行`——行数治理先看函数大头，决定拆
文件还是拆函数。SKILL.md 拆分流程加第 0 步（funcsize 预检）。

**pre-commit 行数硬拦截**（用户要求）：`scripts/check-file-size.sh`
——staged .go 文件 wc -l >300 拒绝提交，报错提示 asttool
funcsize/analyze/split 用法；install-precommit.sh 把检查插在
verify.sh --quick 前。实测 601 行临时文件被拦截。事前树分支 D
防忘机制描述同步。

**验证**：verify.sh 全过（build+vet+-race 13 包）；全项目 174 文件
函数行数排名最大 127 行（(Actions).TablePath）；超行复查 0；
DUP-DEF 清零。

## §86 待办清理批次：索引落后检测 + SQL 子查询作用域 + wiki serve 网页版 + 编辑器 Hover + git diff 审计（2026-08-23）

**索引落后检测修复**（待办 P0 自查发现）：`detectChangedGoFiles` 只检测
工作区变更（git diff HEAD + 未跟踪文件），**索引 commit 落后于 HEAD 且
工作区干净时 update 误报"无变更"**（真实触发：索引停在 609bd65、
HEAD 7994bf3，phi 还原逻辑未 reindex）。修复：读 build_metadata 最新
commit_sha 与 HEAD 比对，落后时补 `git diff buildSHA..HEAD`——与
staleInfo 过期判定对齐（此前两套检测逻辑不一致）；serve /incremental
与 MCP update 工具同步受益。测试 TestDetectChangedGoFilesIndexStale。

**SQL 子查询作用域**（Q239 Step 3 残余）：AST 路径（astWhereCols /
astJoinPairs）的 Walk 递归进子查询内部——EXISTS / IN / `= (SELECT…)`
里的 `列 = ?` 或双 ColName 等值被误当外层 WHERE 过滤列 / JOIN 键对；
启发式路径（whereColRe 全文正则）同样泄漏。修复：AST 遇 Subquery 节点
跳过子树；启发式 `stripSubqueries` 按括号块剥离子查询（SELECT/WITH/
VALUES 开头，等长空白替换保 ? 序对齐），JOIN ON 段同处理。测试 +4
形态用例（EXISTS / IN / 子查询赋值 / %s 降级路径）+ ON 内 EXISTS 双
路径（AST + 启发式）+ stripSubqueries 直接单测。

**wiki serve 网页版**（待办 P2b）：`codeintel serve` 加 `/wiki/` 多页
路由——overview（架构图 + 模块目录 + 术语表）/ 每模块一页 / ER 图 /
表清单，左侧目录导航（折叠/搜索/持久化 JS 复用单文件 html 模板）；
请求时内存渲染（永不 stale），快照按 build_id + wiki.yaml mtime 失效
（增量 update 后自动跟上）；wiki.yaml 自动加载（仓库根存在即用）。
架构：server 包 SetWikiHandler 注入点；cli 包 wiki_serve.go（数据快照）
+ wiki_serve_pages.go（页面渲染）按主题拆；wiki 命令与 serve 并存共用
渲染原语（表清单 section 提取 wikiTablesSectionHTML 共用）。

**VS Code 扩展 Hover**（#215 深化）：悬停 Go 标识符显示符号信息（名称/
kind/签名/位置/调用者被调用者计数 + 「查看详情」命令入口），查询失败
静默（hover 不阻塞编辑）；onLanguage:go 激活。querySymbol 重构抽
queryAndShow（输入框与光标符号共用），新 querySymbolAt 命令；
renderHoverMarkdown 纯函数（静态断言验证）。

**git diff 解析审计**（分支 G 候选）：两盲区——`+++ b/` 前缀在
`git diff.noprefix` 配置下整段静默丢失（--since 标注全失效）；deleted
段（+++ /dev/null 不匹配）留下幽灵 key "-deleted-"。修复：`+++ `
通用前缀匹配 + 剥 b/（覆盖默认/无前缀形态）；deleted 段 curFile 置空。
审计结论：格式仍受 git 控制（--unified=0 输出稳定），出 bug 再换库。

**验证**：全仓 -race 13 包全绿；wiki serve 真实冒烟（302 / 各页 200 /
404）；真实 git 两种前缀模式冒烟；pre-commit 行数拦截实测生效
（wiki_serve.go 306 行被拒 → 拆两文件）。commit：27d5b81 / f4fdb2e /
5b0692a / 72279a2 / 966ed44。

### 遗留待办（2026-08-23 盘点，保留优先级）

- **P0（需用户操作）XORM Settlement Service 真实仓库验证**：长期
  遗留——工具在真实复杂仓库的效果验证（表识别/字段追溯/ER 图/
  wiki）。用户提供仓库路径后执行。
- **P2 wiki serve 离线条目**：ER 图/架构图 mermaid 走 CDN，无网络
  时图空白（单文件 html 同病——f7496af 内嵌→f205d97 回退 CDN 的
  教训）。serve 版可加内嵌回退（体积 ~3.3MB，可仅 serve 场景）。
- **P3 LSP 编辑器集成**（#215 长期未做部分）：VS Code 扩展已覆盖
  Hover/跳到定义/查询命令/自动更新，LSP 价值低，暂缓。
- **P3 SQL 解析器持续观察**：子查询作用域已补（§86），启发式降级
  路径有测试锚定——无已知残余，出 bug 再处理（分支 G）。

## §87 构建性能整改（Q246，2026-09-19）——接口候选池化 + 包产物增量落盘 + 写库侧优化

**背景**：有人在 3GB 内存机器上分析 `codeintel init` 卡一个多小时，结论是
内存耗尽 + SQLite 单写者 + SSA 算法问题，给了一份 P1/P2 清单（接口候选
枚举无缓存、全量产物驻留内存、无用索引、SQLite 未调参、单写者解耦…）。
本次按「先验证数字、再改代码」落实 P1 + 零风险 P2，清单里其余项有明确
理由不做或留待决策（见文末）。

### 改动

**① 接口动态派发候选池化 + memo（`impl_pool.go`）**：原
`implMethodsFor` 在**每个接口调用点**重扫全部模块内包 `scope.Names()`
（每次分配整个 []string）+ 每类型 `types.Implements`（每类型再分配
`types.NewPointer`）——`cf_call.go` 是**按调用点**调它，是 SSA 阶段最大
分配源之一。改为 `implTypePool`：Index 级扫一遍各包 scope（顺带预计算
指针类型），结果按 (接口, 方法名) memo（RWMutex）。测试
`TestImplTypePoolMatchesLegacyScan` 把旧实现作为 golden 留在测试里逐条
比对（值/指针方法集、接口自反排除、非模块内包跳过），并做了变异验证
（去掉指针方法集分支 → 测试失败）。

**② 包产物增量落盘（`pkgCollectSet`）**：原实现把整轮构建的全部 node/fact
留在 `pkgCols`，只为最后统一写包缓存。改为按块序号收集、**该包最后一块
到达即落盘并释放**（写文件在锁外）。单测锁定三个不变量：块乱序完成仍按
序号拼接（确定性）、最后一块后从集合释放、hash 为空不写文件。

**③ schema/DSN 写库侧优化**：
- 删 `idx_nodes_signature`（生成列索引，全仓库无查询用它；`init` 里
  `DROP INDEX IF EXISTS` 迁移旧库）
- `edges.id` 去 `AUTOINCREMENT`（无任何查询/外键用过 edges.id 值；每行
  插入都要读写 sqlite_sequence b-tree + 额外 WAL）
- `idx_nodes_field_path` 改**部分索引**（`WHERE kind='field_access'`）——
  所有等值使用都带该谓词；`idx_nodes_func_id` 不动（`repo_trace.go`
  的 ssa_value/parameter 起点查询不带 kind 过滤，改部分索引会退化为全表扫）
- DSN 加 `cache_size(-131072)`（默认 8MB → 128MB，300MB 库 + 十余索引
  严重不足）与 `synchronous(NORMAL)`（WAL 下提交不逐次 fsync；进程被杀
  不会损坏库）。**未采纳**：`synchronous(OFF)`（丧失崩境保护，本仓库已有
  WAL 损坏教训）、`temp_store(MEMORY)`（小内存机器风险）、构建期关外键
  （会静默留下悬挂边，且现有 retryFailedFK 语义依赖 FK 报错）

### 实测（go2o 副本，冷缓存，同机顺序执行）

进程内 benchmark（`make bench`，含 VmHWM 峰值 RSS 采样）：

| 指标 | 优化前 | 优化后 |
|---|---|---|
| 总耗时 | 123.8s | 91.1s（-26%） |
| ssa 适配器 | 114.7s | 72.2s（-37%；第三次重跑 60.7s） |
| 峰值 HeapAlloc | 3407MB | 3085MB |
| 峰值 RSS（VmHWM） | 2489MB | 2218MB |
| 节点/边 | 119215 / 135502 | 119215 / 135501（差异见「确定性」） |

CLI `init` A/B（`/usr/bin/time -v`，父进程含 scip-go 子进程）：

| 指标 | 优化前 | 优化后 |
|---|---|---|
| wall | 1:24.3 | 1:15.7 |
| 次要页错误 | 5570116 | 1366609（-75%） |
| 非自愿上下文切换 | 216152 | 12271（-94%） |
| 文件系统写出 | 5557360 块 | 3758008 块（少写 ~1.8GB） |
| Max RSS | 2455852KB | 2432588KB（该项被 scip 子进程主导） |

写库微基准（`BenchmarkSaveBatchInsert`，8000 行/轮，同机 -count=3）：
143/150/144ms → 98/109/112ms（**约 1.4x**，allocs 相同——纯 I/O 与索引维护）

### 顺带查清的三件事（与本次改动无关，baseline worktree 对照）

1. **基准工具本身是坏的**（"基准数字不可信"的真凶之一）：`bench_test.go`
   构造 Repository 时没设 `ModuleDirs`，`loadPackages` 按 ModuleDirs
   遍历 → 一个包都不 Load → AST/SSA 适配器空跑（0-1ms）而 `scip`/`git`
   正常，"构建"其实只产出了 scip+git 的产物；另有 `Status` 类型不匹配
   导致的编译错误（`-tags benchmark` 不在 `go build ./...` 覆盖内，坏了
   没被发现）。修复：`DiscoverModules` 同 CLI 构造 + `string(res.Status)`。
2. **同一仓库两次全量构建图不一致**（违反 #218 确定性目标）：baseline 两次
   构建边数 135502 / 135503，diff 567 行——`#tN` 与 `#tN@line` 槽位名
   二选一（AGENTS.md 已知的 SSA 临时名不稳定），另有 `init` 里
   `data_flows_to` 指向 `var.X` / `var.Y` 漂移。本次未动这些逻辑。
3. **`make it` 在 HEAD 上就是红的**（6 个用例）：`go/packages` 加载 0 包
   （依赖解析失败），而 `loadPackages` 不看 `pkg.Errors`，
   三个适配器都报 "ok"、状态 success、产物只剩 scip——**静默降级**类
   问题（Q221 同源教训）。与本次改动无关（baseline 同款 6 失败）。

### 留待决策（P2/未做）

- **内存峰值位置**：RSS 峰值出现在 **go/packages 类型检查 + SSA 构建**
  阶段（t≈11-14s 已达 2.2-2.5GB，之后 100 秒都在峰值以下）——不是 emit
  阶段。下一步降内存要针对依赖加载（`NeedDeps`/export data）或分模块
  流式构建，而不是继续动产物收集。
- **单写者解耦**（多 worker 各写各库后合并 / 两阶段：中间文件 → drop
  索引批量导入 → 重建索引）：改动面大，收益需先证明写库是瓶颈（当前
  flush 尾部 10-27s，占 91s 的 12-30%）。
- **构建期关外键**：需配套 `PRAGMA foreign_key_check` 收尾校验，且要
  保留"悬挂边被丢弃"的语义，风险高于收益。

## §88 构建期内存整改第二轮（Q247，2026-09-19）——load 阶段去 NeedDeps + 内存兜底

设计稿 `docs/design-q247.md`（本次实施后归档）。**目标**：小内存机器上
大仓构建不换页/不被 OOM 杀，产物质量不降。

### 根因（设计阶段实测，探针代码未入库）

`loadPackages` 的 `packages.Config.Mode` 含 `packages.NeedDeps` → go/packages
把**整个传递依赖图的 AST/TypesInfo 也解析并常驻**。go2o（136 模块包 /
774 reachable）：带 NeedDeps 时 774 个包全带 AST（3718 个语法文件）/ load
后存活堆 955MB；去掉后 137 包 / 526 文件 / 148MB。本仓库 1095MB → 55MB。

代码注释本来就写着"依赖包走 fast 模式（NeedTypes 从 export data 加载）"
——**注释与实现不符**；紧随其后那行 `释放依赖 AST` 只对**返回切片里**的
非模块包置 nil，而返回切片全是模块包（每个 module 各自 `./...`）→
**恒为空操作的假动作**，这也是早先"释放依赖 AST 一步只降几十 MB"的原因。

### 改动

1. **`loadPackages` 去掉 `NeedDeps` + 契约测试**（`orch_build.go`）：
   Mode 不含 NeedDeps；文档注释升级为**契约**——"模块内包给
   Syntax+TypesInfo+Types；依赖包只保证 Types，任何适配器不得读非模块包
   的 Syntax/TypesInfo"，并列出全部现有消费者的用法。
   `TestLoadPackagesDependencyContract`（orchestrator，用**本仓库自身**
   作 fixture：真实 module + 真实外部依赖，无需网络）断言三条：
   ① 返回包全是模块包且 Syntax/TypesInfo/Types 齐全；② reachable 外部包
   Types 必须可达（保护 `ast_grpc_collect` 的 R90 外部注册识别——它按
   types 设计）；③ 外部包不得带 Syntax（防有人把 NeedDeps 加回来；
   无 CompiledGoFiles 的编译器伪包 `unsafe` 除外）。这条测试同时是
   **18 倍提速的回归护栏**：改前 36.3s（要解析全部依赖 AST），改后 1.3s。
2. **删掉 `释放依赖 AST` 空循环**（`ssa/adapter_index.go`）。
3. **小内存内存上限兜底**（`cmd/codeintel/memlimit.go` + main.go，仅
   init/reindex/update，与 `CODEINTEL_GOGC` 同处）：优先级
   `GOMEMLIMIT`（Go 原生已生效，不覆盖）> `CODEINTEL_MEMLIMIT`
   （`1500MiB`/`2GiB`/纯字节，非法则警告忽略）> 自动
   （`MemTotal < 4GiB` → `min(1.5GiB, 55%)`）> 不设；生效值 zap + **stderr
   双通道**打印（zap 在 logging.Setup 之前是 noop，只打 zap 用户看不到）。
   判定/解析是纯函数（`decideMemLimit`/`parseMemLimit`），8 个单测覆盖。
4. **峰值堆 profile 工具**（`ssa/memprofile.go`）：`CODEINTEL_MEM_PROFILE=<file>`
   在**每个构建阶段边界检查 HeapAlloc，只在刷新峰值时**落盘（GC 后写，
   拿到真实 live）。设计稿原写"退出时 dump"——实测那样拿到的是"产物已
   释放后"的堆，看不到峰值构成。
5. 阶段日志加 `HeapInuse`（`[index] ssa 步骤 … heap 1060MB/1167MB inuse`），
   并注明 HeapAlloc 含未回收垃圾、只当趋势看。
6. **顺带修复**：`DiscoverModules` 排除 `.tmp`——契约测试在并发跑测试时
   真的把 `.tmp/` 下别人的临时 module 当成了待索引 module（实测报
   `chdir … no such file or directory`）。`.tmp` 是本项目 TMPDIR
   （R67），不是索引目标。

### 实测（go2o 副本，冷缓存，同机顺序 A/B；基线 = Q246 提交 abeee54）

进程内 bench（`make bench`，VmHWM 采样）：

| 指标 | Q246 | Q247 | Δ |
|---|---|---|---|
| 总耗时（GOGC 默认） | 87.1s | **26.6s** | -69% |
| ssa 适配器（GOGC 默认） | 73.7s | **18.6s** | -75% |
| 峰值 HeapAlloc | 3298MB | **1471MB** | -55% |
| **峰值 RSS（VmHWM）** | 2472MB | **1464MB** | **-41%（-1008MB）** |
| 总耗时（GOGC=40） | 45.3s | 25.7s | -43% |
| 峰值 RSS（GOGC=40，3 次） | 2514MB | 1513 / 1788 / 1805MB | -28%…-40% |

CLI `init`（`/usr/bin/time -v`，冷启动，Max RSS 含 scip-go 子进程）：

| 指标 | Q246 | Q247 | Δ |
|---|---|---|---|
| wall | 51.37s | **32.69s** | -36% |
| Max RSS | 2428512KB | **1908644KB** | -21%（-507MB） |
| 次要页错误 | 1178582 | **777719** | -34% |
| 非自愿上下文切换 | 18565 | **9419** | -49% |
| 节点/边 | 119215 / 135503 | 119215 / 135501 | 一致 |

阶段差（CLI stderr）：`ssautil.Packages` 时 heap **1282MB → 189MB**；
emitFunction 循环 **27.7s → 9.0s**；adapters done 30.4s → **11.8s**；
flush done 45.2s → **20.1s**。

**产物等价性**：codegraph（AST）边集 30817 行 **逐字节相同**；全图边集
归一化（去 `@行号` 槽位后缀）后 128665 vs 128663 行，**仅 2 行差**——
`(serverSelector).loadNodes/Watch → GetVal` 的 `indirect_write`，同一对
边在 Q246 自身两次构建之间也出现过同样漂移（既有不确定度，见 §87）。

### 验收结论（设计稿指标对照）

- 达成：CLI wall ≤83s（实测 32.7s）、页错误/被动切换不劣化（各降 34%/49%）、
  AST 产物 md5 相同、全图差异在既有不确定度内。
- **未严格达成**：in-process VmHWM 目标 ≤1400MB——最好 1464MB（超 4.6%），
  GOGC=40 下 1513–1805MB。降幅本身超过预估（1008MB > 预估 808MB），但
  基线当日也更高（2472MB vs 设计时 2218MB）。（另记一个反直觉观察：
  GOGC=40 的 RSS 峰值高于 GOGC=100，且抖动大——未深究。）

### 顺带发现：第三轮 SSA 内存的**头号热点已经定位**

用本次新做的峰值 profile（`CODEINTEL_MEM_PROFILE`）跑一次 go2o：

```
inuse_space（峰值时刻，GC 后）: (*fieldExtractor).sourceLine  412MB = 66%
alloc_space:                   sourceLine 415MB flat / 1084MB cum = 25% 全部分配
```

原因：`fe_nodes.go` 的 `sourceLine` 行缓存是**每函数一个 extractor 一份**，
每个函数都把整份源文件重新 `os.ReadFile` + `strings.Split`（go2o 1.2 万
函数 × 各自文件；源码才 41MB）。这是纯 churn：改成 Index 级共享行缓存
（全部模块源码行 ≈ 30MB）预计能把峰值压到 ~1.1GB 量级。**留待第三轮**
（设计稿 §5 的前置条件"先归因"已完成）。

### 验证

`verify.sh --quick` 全绿；改动包 `-race`（orchestrator/ssa/ast/cmd）全绿；
`make it` 失败集合与 HEAD 完全一致（6 个既有失败，见 §87）；
`make e2e-fixture` 38 passed / 0 failed。commit：见提交记录。

## §89 SSA 源码行缓存共享（Q248，2026-09-19）——补上 Q247 未达成的内存指标

**目标**（Q247 欠账）：go2o 冷构建 in-process VmHWM ≤ 1400MB。

### 根因（Q247 的峰值 profile 定位）

`ssa.(*fieldExtractor).sourceLine` 的行缓存是**每函数一份**（`fieldExtractor`
每函数新建），`aliasPass` 另有一份同样缓存：go2o 1.2 万函数，每个函数
都把**整份源文件**重新 `os.ReadFile` + `strings.Split`——而全仓源码才 41MB。

```
峰值 inuse_space: sourceLine 412MB（占 66%）
alloc_space:      sourceLine 415MB flat / 1084MB cum（占 25%；含 os.readFileContents 462MB + genSplit 255MB）
```

### 改动

- 新增 `ssa/line_cache.go`：**Index 级共享行缓存**（`Adapter.lines` 每轮
  Index 新建）——`map[filePath][]string` + `sync.RWMutex`（多 worker 并发读），
  读盘在锁外（重复读无害，不持锁 I/O），读失败**负缓存**，`reads` 计数供
  测试/诊断。
- `fieldExtractor.lines` 与 `aliasPass.lines` 都改为指向它（原先各自一份）；
  `sourceLine` 退化为一行委托，语义逐字不变（同一份 `strings.Split` +
  `TrimSpace(lines[n-1])`，越界/缺失返回空串）。
- 签名透传：`Adapter.Index → emitFunction → emitFunctionFields` 与
  `finishIndex → computeAliases` 各加一个 `*lineCache` 参数。
- 测试 `line_cache_test.go`（4 个）：与"直接读文件"逐字等价（含 0/负数/
  越界/缺失文件）、同文件只读一次盘（含负缓存只读一次）、16 协程并发
  （`-race` 基线）、共享命中不再读盘。

### 实测（go2o 副本冷构建，基线 = Q247 11e26f7）

CLI `init`（`/usr/bin/time -v`，Max RSS 含 scip 子进程）：

| 指标 | Q247 | Q248 | Δ |
|---|---|---|---|
| wall | 39.10s | **17.39s** | -56% |
| Max RSS | 1903052KB (1.82GB) | **1366744KB (1.30GB)** | -28%（-536MB） |
| 次要页错误 | 773827 | 624298 | -19% |
| 非自愿上下文切换 | 11581 | 7835 | -32% |
| emitFunction 阶段 heap | 1047MB | **700MB** | -33% |
| finishIndex | 2.58s / 1258MB | **0.86s / 728MB** | 时间 -67% |

进程内 bench（`make bench`，交错 A/B 三组，GOGC 默认）：

| | Q247 | Q248 |
|---|---|---|
| 峰值 RSS（VmHWM） | 1861 / 1961 / 2091 MB | **1243 / 1271 / 1494 MB** |
| 总耗时 | 23.6 / 24.2 / 31.5 s | **15.1 / 17.9 / 19.9 s** |
| 峰值 HeapAlloc | 1583 / 1640 / 1625 MB | **909 / 942 / 1159 MB** |

**验收：达成**（中位 1271MB；三组里一组 1494MB 略超，记录备查）。

### 产物等价性（三重 dump + 同二进制对照）

| 集合 | 规模 | 归一化 diff | **同二进制两次运行对照** |
|---|---|---|---|
| nodes（含 properties） | 119215 | 1954 行 | **1890 行** |
| edges | 135501/135503 | 2 行 | 2 行 |
| function_field_summary（含 code_snippet） | 21164 | 124 行 | **122 行** |

跨版本差异与同二进制噪声同量级 → 判为**既有不确定度**，本次改动未改变
产物。差异来源是并发写库的 last-write-wins（同一 `external_summary` 节点
的 `func_id`、同一 (函数, 字段) 摘要行的 `instance_path`/`line_start`/
`code_snippet` 取决于哪个 worker 最后写入）。

### 两处对 §87/§88 记录的修正

1. **Q247 的验收判定偏乐观**：§88 记的 VmHWM 1464MB 是单次幸运样本；
   多次交错测量 Q247 实际落在 **1464–2091MB**（中位约 1.9GB）。Q248 的
   达标是在同一测量方式下、以中位数为准判定的。
2. **图不确定性的量级比 §87 记载的更大**：§87 只统计了边集合（567→2 行）；
   本次实测同二进制两次运行的 **nodes 归一化差异 1890 行 / 摘要 122 行**。
   将来做"图确定性"立项时以这个量级为准。

### 复测 profile：剩余构成（未动，留作下一轮的输入）

修复后峰值 inuse 总量 **621MB → 192MB**（sourceLine 项消失），剩余
live 是设计内的 `go/types` 类型信息 + SSA。alloc 4284MB → 3175MB，top：

| 分配点 | alloc flat | 占比 | 风险评估 |
|---|---|---|---|
| `go/types.(*Selection).Type` | 467MB | 14.7% | 中（类型身份语义，需先确认调用点可否按 selector 缓存） |
| `slices.Grow` | 270MB | 8.5% | 未定位来源 |
| `ssautil.AllFunctions.func1` | 213MB | 6.7% | 低（纯函数，Index 级缓存一次调用即可） |
| `encoding/json/v2.makeStructArshaler` | 418MB cum | 13.2% | 包缓存写盘附带（Q246 已改增量） |

按本轮约定（>10% 且低风险才附带），以上均未动——`Selection.Type` 超 10%
但不低风险，`AllFunctions` 低风险但未超 10%。

### 验证

`verify.sh --quick` 全绿；ssa/orchestrator `-race` 全绿；`make it` 失败集合
与 HEAD 一致（既有 6 个）；`make e2e-fixture` 38 passed / 0 failed。

## §90 函数全集快照共享（Q249，2026-09-19）——AllFunctions 6 处 → 1 处

**依据**（Q248 后的峰值 profile）：`ssautil.AllFunctions(prog)` 在构建期被
调用 **6 处**（`collectDispatchRegistrations` / `emitDispatches` /
`emitGlobalInit` / `collectOrmMappings` / `computeAliases` / `byPkg` 建索引），
每次都全程序遍历所有函数体 + 指令操作数并建 map——累计分配 213MB（6.7%）；
另有 `summary_dynsql.allFunctions()` 把结果**按函数**物化成
`[]*ssa.Function`（`ext.funcCache`，每个用到的 extractor 各一份）。

### 改动

- 新增 `ssa/func_snapshot.go`：`Adapter.funcs` 在 Index 级采集一次
  （`newFuncSnapshot`），提供两个视图——`all()`（全程序，含合成包装，
  summary_dynsql 找静态调用点用）与 `moduleFuncs(modules)`（模块内函数，
  集中过滤一次供其余 5 处消费者共享）。
- 6 处消费者改为接收共享切片（不再各自 `AllFunctions` + `isModuleFunction`
  过滤）；`summary_dynsql` 删除 per-extractor `funcCache` 字段与物化逻辑。
- 快照一次的安全性依据（写在文件头注释里）：模块内函数在 `sp.Build()`
  循环后已全部存在；`AllFunctions` 自身通过 `prog.MethodValue` 物化的包装
  函数在**第一次调用**即被创建并纳入结果；我们的代码不调用 MethodValue。

### 实测（go2o 副本冷构建，基线 = Q248 9de9dcf）

CLI `init`（`/usr/bin/time -v`，Max RSS 含 scip 子进程）：

| 指标 | Q248 | Q249 | Δ |
|---|---|---|---|
| wall | 28.35s | **16.40s** | -42% |
| Max RSS | 1421876KB | **1085284KB（1.09GB）** | -24%（-337MB） |
| 次要页错误 | 635101 | 592392 | -7% |
| 非自愿上下文切换 | 8479 | 5125 | -40% |
| emitFunction 阶段 heap | 665MB | **519MB** | -22% |

进程内 bench（交错 2 组，GOGC 默认）：

| | Q248 | Q249 |
|---|---|---|
| 峰值 RSS（VmHWM） | 1462 / 1447 MB | **1155 / 1147 MB** |
| 峰值 HeapAlloc | 1129 / 1036 MB | **747 / 795 MB** |
| 总耗时 | 19.5 / 18.3 s | **12.7 / 12.2 s** |

**产物等价性**：nodes 归一化差异 1898 行（同二进制对照 1890）、edges 2 行
（既有那对）、摘要 142 行（对照 122）→ 同量级，判为既有不确定度。
计数一致（119215 节点 / 21164 摘要）。

### 复测 profile（剩余构成，未动）

alloc 总量 **3175MB → 2027MB**；峰值 inuse 最高的单项已降到 32MB
（9.7%，`go/types` 类型检查记录）——**没有超过 10% 的"病态"单项**了。
剩余 alloc top：

| 分配点 | flat | 占比 | 来源/风险 |
|---|---|---|---|
| `slices.Grow`（`jsonwire.AppendQuote`） | 316MB | 15.6% | **包缓存 JSON 序列化**（Q246 已改增量写）；换格式属中等风险，留待单独一轮 |
| `reflect.unsafe_New` | 100MB | 5.0% | json v2 结构体 arshaler（同上） |
| `bytes.Clone` | 100MB | 4.9% | 未定位 |
| `go/types.lookupFieldOrMethodImpl` | 136MB cum | 6.7% | 类型方法查找（设计内） |

### 三轮累计（go2o 冷构建，同一口径）

| 口径 | Q246 基线 | Q249 | 降幅 |
|---|---|---|---|
| CLI wall | 51.4s | **16.4s** | -68% |
| CLI Max RSS | 2.32GB | **1.09GB** | -53% |
| bench 峰值 RSS（VmHWM） | 2472MB | **1155MB** | -53% |
| bench 总耗时 | 87.1s | **12.2s** | -86% |
| CLI 次要页错误 / 非自愿切换 | 1178582 / 18565 | 592392 / 5125 | -50% / -72% |
| 产物 | 119215 节点 / 135502 边 | 119215 / 135503 | 不变（差异在既有不确定度内） |

### 验证

`verify.sh --quick` 全绿；ssa/orchestrator `-race` 全绿；`make it` 失败集合
与 HEAD 一致（既有 6 个）；`make e2e-fixture` 38 passed / 0 failed。

## §91 图构建确定性（Q250，2026-09-19）——同仓双跑四类产物全等

**目标**：#218「输出确定性」——同一次构建两次运行必须产出同一张图
（对 Agent 是契约：diff/缓存/回归都依赖它）。

### 事实（go2o 副本，同二进制双跑对照）

| 变体 | nodes（归一化） | 摘要 | 边 |
|---|---|---|---|
| 改动前 workers=8 | 1890 | 122 | 2 |
| 改动前 **workers=1** | **1670** | **136** | 1 |
| + 函数全集排序（F1） | 114（JSON 键序归一后 47） | 90 | 492（含 count） |
| + 本轮全部修复 | **0** | **0** | **0** |

**关键判断**：串行（workers=1）双跑照样差 1670 行 → **与并发写序无关**，
根因是 **map 迭代顺序**（Go 按 map 实例随机播种）决定"谁先认领裸槽位名"
与"先到先得"的间接写传播先后。

### 改动

1. **F1 函数全集排序**（`func_snapshot.go`）：`ssautil.AllFunctions` 的
   结果按 `String()` 排序后再遍历——跨函数处理顺序不再随 map 变。单这一项
   把 nodes 差异 1670 → 114。
2. **F5 认领顺序确定**（`order.go` + `alias_pass.go` / `alias_compute.go`）：
   两处"遍历 map → 认领槽位名/发射 alias 边"的循环改为按确定键
   （Name + Pos + String）排序后遍历——原先 `#t0` 与 `#t0@行号` 谁的裸名
   随运行翻转（492 行 alias 边差异）。
3. **F3' 摘要代表由内容决定**（`summary.go emitSummaryRows`）：同一字段
   路径多条候选时取**最早行号**（行号相同取 instance_path 字典序最小），
   而非"切片首条"（切片由指令序 + 若干 map 补录路径构成）。
4. **F3'' 间接写传播种子排序**（`summary.go sortedFuncIDs`）：传播是
   "先到先得"（`indirect[caller][key]` 前检查已存在），map 顺序会决定最终
   条目集合 → 摘要行与 `indirect_write` 边的**存在性**都随顺序变。
5. **F2 写库侧确定赢家**（`repo.go`）：`nodes` UPSERT 的
   `properties`（`func_id`/`ssa_op`/`type_string`/`origin_kind` 取字典序
   最小，由 `buildInsertNodeSQL` 生成 SQL）、`kind`（更具体者优先——
   `parameter`/`receiver` 胜过泛化的 `ssa_value`）、`file_path`/`line_start`/
   `line_end`（非空优先、更小者优先）不再"首个/末个写者赢"。
   **注意**：`function_field_summary` 保持 `INSERT OR REPLACE`（Q215
   语义：新分析覆盖陈旧行）——确定性放在发射端（第 3 条），若在 SQL 层
   改成"最早行号赢"会让行号下移的新分析被旧行挡住（本轮的既有测试
   `TestSummaryReplace` 正是这么抓到的）。

### 验收（go2o 副本冷构建，同二进制双跑）

| workers | 节点 ID 集合 | 节点内容 | 边（含 count） | 摘要 |
|---|---|---|---|---|
| 1 | 0 | **0** | **0** | **0** |
| 8 | 0 | **0** | **0** | **0** |

（节点内容比较时 properties 的 **JSON 键序归一化**——它由 sqlite `json_patch`
与 json v2 的序列化顺序决定，无查询语义，明确排除在"确定性"定义之外。）

**与上一版（Q249）的差异**：节点 ID 集合**完全相同**（0 差异）；
`kind` 变 745 个（ssa_value → parameter/receiver 这类更具体的赢家）、
`line_start/line_end` 变 3864 个（min 规则）、属性取 min 若干、边/摘要
各数百行——即"原先每次运行随机的那一份被固定"，无 ID churn。

### 顺带发现（Q251 候选）：多 module 仓库的 SSA 位置是错的

`scripts/detcheck.sh .` 在本仓库（嵌套 module：skills/asttool、examples/*、
integration/fixtureapp、tmp/*）跑出 1052 行差异，根因不是顺序而是**位置**：

| 证据 | 值 |
|---|---|
| asttool 模块的 `ssa_value`/`field_access` 节点 | **file_path 全为空**（256/50 个） |
| 这些节点的行号 | 出现 **498**，而 `rename.go` 只有 **461 行** |
| SCIP 产出的 function/method 节点 | 路径行号**正确** |

机制：`loadPackages` 对**每个 module 各调一次 `packages.Load`**（各自一个
`token.FileSet`），而 `ssautil.Packages` 建的 SSA Program 只有
**第一个包的 Fset**——非首模块的 `token.Pos` 在那个 Fset 里解析出的是
别的文件/错误行号，`relPath` 也因此失败返回空 → 嵌套 module 的节点
文件路径丢失（顺带影响增量构建的按文件删除：`DeleteByFile` 匹配不到）。
影响面：多 module 仓库的 file:line 展示、增量刷新、以及本次的确定性
（同一现象在不同运行下取到不同的错误行号）。**单 module 仓库（如 go2o）
不受影响**。

### 新增工具与门槛

- `scripts/detcheck.sh <repo> [workers]`：权威口径——连续构建两次，比对
  四类产物，全等退出 0。大仓（go2o）约 40s/轮。
- `ssa/determinism_test.go`：同进程双构建（Go 的 map 顺序每次随机）+
  摘要代表选择单测；`integration/determinism_gate_test.go`：fixtureapp
  双构建门槛（`-tags integration`）。
  **诚实说明**：这两个 CI 门槛的**敏感度有限**（fixture 规模小，实测对
  某些顺序回归不报红）——权威判定用 `detcheck.sh`（大仓）。

### 验证

`verify.sh --quick` 全绿；`-race`（sqlite/ssa/orchestrator）全绿；
`make it` 失败集合与 HEAD 一致（既有 6 个）；`make e2e-fixture` 38/38；
go2o 双跑（workers=1/8）四类产物全 0 差异。

## §92 多 module 仓库位置/路径修复（Q251，2026-09-19）

由 §91 顺带发现（`scripts/detcheck.sh .` 在本仓库红 1052 行）。两个缺陷
同一个根因：**每个 module 独立处理，未归一到仓库根**。

### 事实（本仓库，含 13 个嵌套 module）

| 现象 | 改前 | 来源 |
|---|---|---|
| `file_path` 在磁盘上不存在的节点 | **105**（`main.go`×27、`rename.go`×14、`bizid_same_source.go`×8…） | **SCIP**：scip-go 以 `cmd.Dir=<module 目录>` 运行，`document.RelativePath` 是**模块相对**路径，适配器原样使用 |
| 嵌套 module 的 `field_access` 节点 `file_path` 为空 + 行号越界 | **51**（例：92 行的文件报 `@1430`） | **SSA**：`loadPackages` 每个 module 一次 `packages.Load`（各自 `token.FileSet`），而 `ssautil.Packages` 的 Program 只用 `initial[0].Fset`（`ssautil/load.go:82`） |

连带后果：`file:<模块相对路径>` 节点 ID 跨模块碰撞（两个 `main.go` 合成
一个）；增量构建 `DeleteByFile` 用仓库相对路径 → 嵌套 module 的 SCIP 节点
**永远删不掉**；错误行号本身每次运行还不同（Q250 detcheck 红的直接原因）。

### 改动

1. **共享一个 `token.FileSet`**（`orch_build.go loadPackages`）：`packages.Config`
   有 `Fset` 字段（事实核查后确认）——给每个 module 的 Config 传同一个
   Fset，所有包的位置回到同一坐标系。
   *设计时我推荐的是"28 处调用点改成按包 Fset 解析"，事实核查后发现
   `Config.Fset` 存在，改成 3 行且同时修好 SSA/AST 两侧——事实变了就改推荐。*
2. **SCIP 路径归一**（`scip/adapter.go`）：新增 `repoRelPath(moduleRel, docRel)`
   （根 module `.` 原样，嵌套模块 `path.Join(moduleRel, docRel)`），
   `Index` 的 module 列表改为带"相对仓库根的目录"，`file:` 节点 ID 与
   `file_path` 都变成仓库相对路径。
3. **缓存版本 v1 → v2**（`ssa/pkg_cache.go`）：包缓存里存的是带位置语义的
   节点，而 `analyzerVersionHash` 只覆盖 `ssa/*.go` 源码（本次改动在
   orchestrator/scip）——不递增版本号，旧缓存会把错误路径重放回来
   （实测踩到：改完 reindex 无效，清 `.codeintel/cache` 才生效）。
4. **测试**：`TestRepoRelPath`（纯函数）、`TestLoadPackagesSharedFileSet`
   （嵌套 module fixture：所有包同一 Fset 实例 + 嵌套模块位置可解析）、
   `integration TestFixtureAppPathsResolve`（构建 fixtureapp 后所有非空
   `file_path` 必须在仓库内存在）。

### 验收

| 门槛 | 改前 | 改后 |
|---|---|---|
| 本仓库 `scripts/detcheck.sh .`（双跑四类产物） | 1052 行差异 | **全等**（53881 节点 / 59231 边 / 10023 摘要） |
| 磁盘上不存在的 `file_path` | 105 | **0** |
| 嵌套 module `field_access` 空路径 | 51 | **0** |
| `file:` 节点 ID | 模块相对（碰撞） | 仓库相对（`file:skills/…/asttool/main.go`） |
| go2o（单 module）计数 | 119215 / 135503 / 21164 | **不变**，双跑仍全 0 差异 |

其余：`verify.sh --quick` 全绿、`-race`（orchestrator/scip/ssa）全绿、
`make it` 失败集合与 HEAD 一致（既有 6 个）、`make e2e-fixture` 38/38。
**旧库需 `reindex`**（路径/行号语义变了，schema 未变不需 clean）；
包缓存已由 `pkgCacheFormat=2` 自动失效。

### 经验

- `go/packages` 的 `Config.Fset` 可用于**跨多次 Load 共享文件集**——多 module
  场景必须共享，否则 `token.Pos` 不可比（SSA Program 只认第一个 Fset）。
- **验证矩阵要补"多 module"一维**：此前多 module 只测过"模块划分/模块图"
  本身，没测过**位置正确性**（file:line 落在哪个文件、路径是否可解析）——
  这类缺陷在单 module 仓库（如 go2o）完全不暴露。
- 缓存键覆盖范围要跟着改动走：`analyzerVersionHash` 只哈希 `ssa/*.go`，
  改 orchestrator/scip 的语义必须靠 `pkgCacheFormat` 兜底。

## §93 包缓存：gob 编码 + 保真度缺陷修复（Q252，2026-09-19）

### 事实（先量再改）

| 项 | 值 |
|---|---|
| 缓存稳态收益（go2o，交错 4 轮） | 冷中位 21.6s vs 暖中位 18.8s ≈ **13%**（噪声大） |
| 写路径成本 | `savePkgCache` cum **7.2%** CPU（ana 全量）；`jsonwire.AppendQuote` 316MB flat = go2o 总分配 **15.6%** |
| 读路径成本 | `loadPkgCache` cum 3.3% |
| 缓存体积 | ana 42MB / go2o 88MB（最大单文件 12.9MB） |
| 内容构成（最大文件） | nodes 57% / facts 39% / func_data 9% |

### 改动

1. **JSON → gob**（`pkg_cache_io.go`）：头（version/analyzer/pkg_hash）与载荷
   分两段编码——读侧**先头后身**，hash 不符时不再白反序列化 88MB 载荷。
2. **原子写**：写临时文件 + `os.Rename`（原先直接 WriteFile，进程被杀留截断
   文件；解码失败虽按 miss 处理，但白读盘）。
3. `pkgCacheFormat` v2 → **v3**（格式不兼容，旧缓存自动失效）。

### 实测（ana 与 go2o 各交错 2 轮）

| 指标 | JSON | gob |
|---|---|---|
| 缓存体积 | ana 42MB / go2o 88MB | **35MB / 74MB（-16~17%）** |
| 写路径 CPU 占比 | 7.2% | **3.3%（-54%）** |
| 读路径 CPU 占比 | 3.3% | **2.1%（-38%）** |
| 冷构建 wall | ana 9.7s（中位）/ go2o 24.5s | 8.8s / 20.5s（**噪声内**） |
| 暖构建 wall | 8.4s / 18.6s | 8.5s / 18.3s（噪声内） |

编解码基准（`BenchmarkPkgCacheSerialization`，载荷 = 1.75 万节点 + 1.96 万边
+ 400 funcData，即真实最大缓存文件量级）：

| 路径 | 耗时 | 分配 |
|---|---|---|
| gob encode | **41.2ms** | 52.8MB |
| json encode（对照） | 54.3ms | 31.6MB |
| gob decode | **56.3ms** | 40.7MB |
| json decode（对照） | 80.4ms | 26.8MB |

**诚实结论**：gob 达到"CPU ↓ / 体积 ↓"，但**分配反而上升 ~60%**——我原先
推荐的"三降"只实现两降（15.6% 分配占比并未消失）。绝对量级上编解码路径只占
构建 CPU 3-7%，所以 wall 变化落在噪声里；保留 gob 的理由是 CPU 与磁盘更稀缺，
且它顺带支撑了下面的保真度修复与"先头后身"。若日后发现分配压力回升，
回滚到 JSON 只需改回 `pkg_cache_io.go` 两端 + 版本递增。

### 顺带修复：**缓存重放保真度缺陷**（暖构建静默少内容）

验证时发现 go2o 暖构建（127/127 命中）产出与冷构建不同：**边 135503→135460
（-43）、摘要 21164→19851（-1313，direct_write -1087）**。旧 JSON 二进制
同样如此 → 与序列化无关。埋点定位：

```
冷：a.fd funcs=8922 reads=15532 writes=6656 calls=7056
暖：a.fd funcs=8899 reads=15228 writes=5556 calls=6396   ← 缓存内容本身就少
```

根因：缓存收集用**覆盖**语义（`blkFD[owner] = fd`、`pkgCollect.save` 里
`fd[id] = d`），而全局 `a.fd` 用 `mergeFuncData` 的**追加**语义——闭包归到
外层函数时同一 owner 会被 `emitFunction` 返回多次，缓存只留最后一份。
修复：两处都改成追加合并（复用 `mergeFuncData`）。修后**冷=暖**
（135503 / 21164，127/127 命中）。

新增门槛：`TestPkgCacheReplayFidelity`（同目录构建两次，第二次走缓存，
产物必须一致；修前红：摘要 24→22）、`scripts/detcheck.sh` 增加
**第三次不清库的暖构建**与冷构建对照（原先脚本每轮都清库，测不到重放）。

### 验证

`verify.sh --quick` 全绿；`-race`（ssa/orchestrator）全绿；`make it` 失败
集合与 HEAD 一致（既有 6 个）；`make e2e-fixture` 38/38；
`scripts/detcheck.sh .`（冷1 vs 冷2 确定性 + 冷2 vs 暖3 保真度）**全等**；
go2o 冷/暖计数一致。

## §94 `make it` 六个长红失败：三条独立病因（Q252b，2026-09-19）

### 背景

`make it`（integration 套件）在 HEAD 上长期 6 个失败，且"各轮改动后失败集合
完全一致"——这种**长期红灯**本身是验证矩阵失效：每次改动都要人肉比对失败
集合，且真回归会被"反正有 6 个红的"掩盖。逐个查下来，**其中 3 个是真 bug**
（数据流跨函数链断、渲染静默截断），另 3 个是测试与设计演进脱节。

定位手法（便宜好用）：`runCLI` 是**进程内**调 `cli.Main`，所以 `git worktree
add <commit>` + 在该 worktree 里 `go test -tags integration` 即可按 commit
二分旧回归——二分到 `f7ef7dd~1`（module-calls 两例此前通过）与更早（另四例
早已红），把 6 个失败拆成两条时间线。

### 病因 A：module-calls fixture 与识别规则脱节（2 例）

`f7ef7dd`（R29 补遗）把 grpc 注册函数识别改为**按签名**（首参
`grpc.ServiceRegistrar` / `*grpc.Server`，或函数体调用 `RegisterService`）——
fixture 里的 `func RegisterGreeterServer(s any, impl GreeterServer)` 是**假
形态**（为省依赖而简化），改动后不再识别 → 无 `registerServers` 条目 →
`emitGrpcServiceEntry` 不触发 → **`grpc_impl` 边缺失** → `ModuleCalls` 的
`ToModule` 空（输出 `[外部服务]`）。

修复：fixture 改成**真实形态**（protoc 生成代码 + 本地 stub module
`google.golang.org/grpc` + `replace`，与 fixtureapp 的 gorm/xorm 同法；不联网）。
抽成 `writeGrpcMonoFixture(t, dir, clientCode)` 供两例共用（生成代码形态
`pb.NewGreeterClient` / 手写形态 `conn.Invoke`）。实测 `grpc_impl` 边 0 → 1，
`module-calls` 输出 `svc_a → svc_b [grpc]: example.com/mono/pb.Greeter.SayHello`。

### 病因 B：Q228 relations 进度协议（2 例）

`query relations --all` / `Repo.GetAllTableRelations` 自 Q228 起**不再现场
计算**（未 precompute 时返回 `relation compute in progress`，runbook #6 已记录）。
两例测试补上 `precompute relations`（标准用法）。

### 病因 C（真 bug）：同一 SSA 值分裂成两个节点（2 例）

`TestQueryPathSelfContained`（`path` 不可达）与 `TestCLIFullFlowPart2`
（value-trace 停在参数）：

```
main#t0         ← alias pass 发（只有 alias 边）
main#*pp.T      ← fe 发（只有 argument/returns 边，Q235-7 起匿名分配槽位
                  回退类型短名）
```

同一 SSA 值（`t := &T{}`）**两条发射路径命名口径不同**——`alias_ids.go`
用 `v.Name()`（`t0`），`fe_emitvalue.go` 用 `instancePath`（Q235-7 回退类型
短名）。于是 alias 边与 argument/returns 边落在两个节点上，
`query path` / `value-trace` 的跨函数链在匿名分配处断开（go2o 实测 1218 个
重复 `ssa_value` 节点）。

修复：抽 `aliasSlot(v)` 单一口径（源码变量名不变；匿名 `Alloc` 回退类型
短名），`aliasPass.valueNodeID` / `objectIDOf` 与 `fieldExtractor.instancePath`
共用。回归测试 `TestAnonAllocSingleValueNode`（断言 alias 端点 == argument
端点；回退该改动即红）。集成侧锚点改为**从库查**（`allocValueID`）而非硬编码
`#t0`——命名规则演进不该让测试变红。

go2o 量化（同仓库双版本对照）：

| 指标 | 修复前 | 修复后 |
|---|---|---|
| 节点总数 | 119215 | **117997（-1218 重复节点合并）** |
| 边 / 摘要 | 135503 / 21164 | 135503 / 21164（**不变**——无数据丢失） |
| alias 边落点同时挂数据流/传参边的条数 | 24 | **328（13.7×）** |
| "只有 alias 边"的分裂孤儿节点 | 2057 | 1958 |

### 病因 D（真 bug）：渲染层静默截断跨函数链

Q235-10 的 value-trace 文本渲染只渲染 `depth=1` 顶层 + `parent` 命中的
`depth=2` 子层；`depth>=3` 的行被归入 `"W"` 桶后**无人渲染**，且改版后不再
输出边类型标注（`argument`/`returns` 从输出里消失，Aug-14 的旧渲染器有）。
于是"跨两跳以上函数边界"的值流在用户可见输出里凭空消失（数据层其实是完整的）。

修复 `renderText`：来源树**任意深度**递归渲染 + 每行标注边类型
（`[argument]`）+ 跨函数行补 `(funcName)`（与 mermaid 渲染一致）。

### 验证

`make it` **全绿**（本轮第一个全绿基线，7.6s）；`e2e-fixture` 38/38；
`verify.sh --quick` 全绿；`-race`（ssa/cli/action）全绿；
`scripts/detcheck.sh .`（冷1/冷2 确定性 + 冷2/暖3 缓存保真度）四类产物全等；
本仓库 reindex 52754 节点 / 59280 边 / 10038 摘要（较修复前少 1193 个重复
`ssa_value` 节点）。

## §95 跨函数链完整性门槛：`scripts/chaincheck.sh`（Q252c，2026-09-19）

### 动机

Q252b 一轮里抓到**两个"静默断链"真 bug**（同一 SSA 值分裂成两个节点、
`GetPath` 把 `maxDepth` 当节点预算）——它们**不会让任何既有断言变红**，
只在用户查询时表现为"链断了"。所以需要一个常驻门槛，量化的问题不是
"图里有没有边"，而是**"图上存在的路径，查询端找不找得到"**。

### 检查项

| 项 | 口径 | 性质 |
|---|---|---|
| 一跳对可达率 | `argument`/`returns` 边两端（跨函数值流最小单元）经 `action.Path` 必须可达 | **0 容忍**（= 100%） |
| 多跳对可达率 | 沿查询端同一批边集走 4 跳、**只取 ≥2 跳**的对（原始图内必有路径） | 基线（容差 2%） |
| alias 连通数 | alias 边落点同时挂数据流/传参边的条数（Q252b 前 24 → 后 328） | 基线（降即失败） |
| 分裂候选数 | 同 `(func_id, type_string, lower(ssa_op))` 且行号存在性互补的 `ssa_value`（Q252b 前 3101 → 后 892，**不是** 0 容忍项——fe 的 load/alloc 分支与 alias pass 合法共存也有命中） | 基线（涨即失败） |

抽样确定性：按 id 排序后等步长取（不依赖 map 迭代顺序，可复现）。
**只取 ≥2 跳**是多跳项能咬人的关键——1 跳/浅对在主实现有 bug 时照样通过
（实测：把 `GetPath` 的深度修复回退后，1 跳 200/200 依旧全过，多跳 96/100
才暴露）。

### 用法

```shell
scripts/chaincheck.sh --repo /path/to/repo --label go2o   # 比较基线（需已建索引）
scripts/chaincheck.sh --repo /path/to/repo --update       # 写/更新基线
```

- 基线文件：`scripts/baselines/chain-<label>.json`（本仓库存 go2o 基线）
- 退出码 0 通过 / 1 不达标或回归 / 2 环境问题（未索引）
- 规模：go2o（117997 节点）一跳 500 + 多跳 400 ≈ **1.7s**（Q252d 邻接表
  进程内缓存后；缓存前同规模要 35.7s——见 §96）
- 不建索引：度量 = "当前库 + 当前查询实现"。改图构建后要**先 reindex 再跑**

### 落地形态

- `integration/chain_check_test.go`：度量 + 比较（`chainProblems` 纯函数）
- `integration/chain_gate_test.go`：`TestChainIntegritySmoke`（fixtureapp，
  in-process 0.4s，**进 make it**）+ `TestChainIntegrityBaseline`（大仓，
  `CHAIN_REPO` 驱动）+ `TestCompareChainMetrics`（比较规则 7 用例）
- 门槛自身也做了变异验证：回退 `GetPath` 深度修复 → 多跳 96/100 → FAIL ✓

### 顺手修掉的第三个真 bug（Q252c）

`GetPath` 的 BFS 用 `len(parent) <= maxDepth` 决定是否继续扩展——把
`maxDepth` 当成了**已发现节点数预算**。起点扇出稍宽或目标在若干跳之后时
BFS 提前停止，**可达的两点被静默报成"无路径"**（go2o 实测 4 跳抽样 113 对
里 6 对假阴性）。修法：按 BFS 深度限制扩展（`depth[e.to] < maxDepth`），
另设独立常量 `maxPathVisited`（20 万）做病态图内存兜底。回归测试
`TestGetPathDepthNotNodeBudget`（3 跳链 + 起点扇出 6 个宽邻居；回退即红）。

## §96 邻接表进程内缓存：链完整性门槛提速 20×（Q252d，2026-09-19）

### 事实（先量再改）

`GetPath`（`query path` / value-trace 的底层）每次调用都要**扫边集 + 建邻接
map**：ana（45478 条数据流边）实测 **77ms/次**，其中原始 SQL 扫描 84ms 量级
——**BFS 本身只占很小一部分**。§95 的链完整性门槛要跑上千次查询，2 万对
抽样下 **35.7s**，成本几乎全在这里。

### 设计

`edge_graph.go`：`Repo` 增加 `edgeGraphCache`（`edgeGraphMu RWMutex` 只保护
缓存槽），语义：

| 维度 | 取法 | 理由 |
|---|---|---|
| 缓存对象 | **视图**（一组 kind 的邻接表：`dataflow` / `calls`）**按需惰性加载** | 单条 CLI 查询仍只扫它需要的那批边——不做"全边集缓存"（那会让单查询从 77ms 涨到 114ms） |
| 失效键 | **只用 `build_id`**，不引入版本常量 | 缓存的是**原始边**而非推断结果；边语义变化必然伴随 reindex（build_id 变）。与 `relationsAlgoVersion` 不同，改本文件/边发射逻辑**无需**手动递增 |
| 并发 | 只读共享（建好不再改）；构建在锁外、写锁内二次检查（并发首访可能重复建一次，用先到者） | 与 `cachedRelationGraph` 同款；Go map 并发读安全 |
| 内存护栏 | 单视图边数 > 200 万不缓存（`maxCachedEdgeCount`） | 小内存机器不叠大图；go2o 数据流视图 6.5 万条，留 30× 余量 |
| 无 `build_metadata` | 不缓存，每次现算 | 与 `relation_candidates` 同语义 |

### 实测（go2o 117997 节点 / 135503 边）

| 指标 | 改前 | 改后 |
|---|---|---|
| `GetPath` 首次调用（建邻接表） | 77ms（每次） | 106ms（仅一次） |
| `GetPath` 后续调用 | 77ms | **81µs（≈950×）** |
| 链完整性门槛（抽样从 200/100 提到 **500/400**） | 35.7s | **1.7s（≈20×）** |
| CLI 单查询端到端（`query path`，每次新进程） | 0.13s | 0.13s（**无回归**——按视图惰性加载） |
| 门槛进程 Max RSS | 442MB | 442MB（**无可见增长**，在噪声内） |

门槛抽样同时提高到一跳 500 / 多跳 400（多跳生成器给出 405 对 ≥2 跳），
0 容忍项与基线项全绿：一跳 500/500=1.0000、多跳 405/405=1.0000、
alias 连通 328、分裂候选 892（基线已按新抽样更新）。

### 测试

`internal/infrastructure/sqlite/edge_graph_test.go`：
`TestEdgeGraphCacheHitAndInvalidation`（同 build_id 命中——库里直插新边不可见；
build_id 变化 → 失效重读）、`TestEdgeGraphKindViews`（数据流/调用视图不串味）、
`TestShouldCacheEdgeGraph`（阈值）、`TestEdgeGraphConcurrentPaths`（`-race`）。

**坑**：测试里手工插 `build_metadata` 必须给 `duration_ms` **与
`error_message`**（`GetLatest` 直接 Scan 这两列，不 COALESCE）——NULL 会让
`currentBuildID()` 返回空串，于是缓存静默退化为"每次现算"（本测试第一次就是
这么红的）。

## §97 SSA 阶段整改（Q252e，2026-09-19）：并行建图 + 排序 key 预计算 + 阶段标记

### 事实（阶段拆分先量）

`adapter_index.go` 原本只有 4 个 `stage()`，第 50→76 行之间塞了 5 个耗时步骤
（串行 `sp.Build()`、`newFuncSnapshot`、`moduleFuncs`、
`collectDispatchRegistrations`、`buildRegHits`）**没有任何标记**——日志停在
`ssautil.Packages` 时人无法判断卡在哪，只能上 sample。先补两个标记把这段
劈开，再逐个量：

| 步骤 | 改前（go2o workers=8） | 改后 | 倍数 |
|---|---|---|---|
| 串行 `sp.Build()`（135 个模块包） | 429ms（workers=1 实测） | **318ms**（并行，8 workers） | 1.35× |
| `newFuncSnapshot` 排序（`AllFunctions` 量级） | **1.77s** | **0.59s** | **3.0×** |
| `buildIdentIndex`（原有标记） | 130ms | 130ms | — |
| 该段合计 | **2.43-2.60s** | **1.04-1.07s** | **2.3×** |
| go2o 端到端 `reindex --workers 8` wall | 23.6/33.3s（中位 28.4） | 24.2/24.4s（中位 24.3） | -14% |
| 峰值 RSS（`/usr/bin/time -v`） | 1034-1077MB | 1016-1047MB | **无增长** |

归因（改后二进制拆开量 + 只回退排序 key 的实验）：`ssaBuild` 318ms +
`funcSnapshot+dispatchRegs` 588ms + `buildIdentIndex` 130ms ≈ 1.04s，与改后
实测吻合；回退排序 key 后 `funcSnapshot+dispatchRegs` 回到 **1.768s** →
**本段收益主要来自排序 key 预计算（-1.18s），并行建图只贡献 0.11s**。

**反直觉（如实记录）**：go2o 的**串行**建图只占 429ms——此前"15 分钟不出
build progress 是逐包串行导致"的假设**不成立**（那是内存压力/换页下所有
阶段一起变慢；go2o 上真正的大头是 `AllFunctions` 排序）。并行建图的价值
在更大的仓库（模块包更多、每包更大）与**日志可定位性**上，本轮实测收益
有限但零风险（产物逐字节一致）。

### 实现

- **`ssa_build.go`**：`buildModuleSSA` 照抄 go/ssa `Program.Build` 的信号量
  结构（x/tools@v0.47.0 builder.go：`cpuLimit <- unit{}` + 每包一 goroutine，
  且**不按依赖排序**——跨包引用拿到声明节点、body 就地填充，故顺序无关），
  但①**只对模块包生效**（`prog.Build()` 会连整个传递依赖图一起建，峰值内存
  不可控）②**上界用 `--workers`**（并发度直接换内存，小内存机器可 `--workers 1`
  退回串行）。并发原语抽成 `runBounded(workers, n, fn)` 以便单测。
- **`func_snapshot.go`**：`sort.Slice` 比较器里现算 `fn.String()`（内部
  `RelString` 拼字符串）→ 预计算 key 后 `O(n)`；`funcKeySorter` 同步交换
  list/keys。
- **阶段标记**：`ssaBuild`（建图）、`funcSnapshot+dispatchRegs`（函数全集 +
  派发注册）——日志从此能区分卡点。
- `--workers` 帮助文本改为"SSA 分析并发数"（同时约束建图与函数发射）。

### 测试

- `ssa_build_test.go`：`TestRunBoundedParallelismAndLimit`（**确定性**证明并行
  ——3 个任务必须同时在跑才放行，串行实现会超时失败；并验证上界不被突破、
  `workers=1` 退串行）、`TestBuildModuleSSAOnlyModulePackages`（**内存契约**：
  依赖包不得被建 body——换 `prog.Build()` 即红）、
  `TestBuildDeterminismAcrossWorkers`（workers=1 与 4 的节点/边/摘要逐条一致）。
- fixture 收集器 `collectFixtureIndex(t, files, workers)` 抽出
  （`fixture_index_test.go`，`adapter_test.go` 299→254 行、`determinism_test.go`
  抽出 `determinism_snapshot_test.go`，全部 ≤300 行）。
- 大仓：go2o `reindex` 产物 117997 节点 / 135503 边 / 21164 摘要——与 Q252b
  基线**逐项一致**；`scripts/detcheck.sh` 四类（冷1/冷2 确定性 + 冷2/暖3 缓存
  保真）全等。

### 顺带抓到既有缺陷（下一步 Q252f）

`TestFullBuildAndQuery` 长期只报"209 节点 / 1 边、status=success"：测试构造
`domain.Repository` 时**没给 `ModuleDirs`** → `loadPackages` 循环体一次都不进
→ AST/SSA 一个包都没加载（scip/git 兜出 209 节点 1 边）→ 断言"非空"被"看起来
正常"骗过。与 Q246 benchmark 同款**静默退化**。且该测试**只在 scip-go 在 PATH
时才真跑**（缺失即 skip）——我此前多轮"绿"其实是跳过（Q252f 修）。

## §98 静默退化根治：ModuleDirs 空 / 零包加载必须大声报错（Q252f，2026-09-19）

### 触发链：所谓"偶发验证失败"其实是长期真红

`verify.sh --quick` 曾三次红、重跑即绿（runbook #22 当时记为"未复现"）——本轮定位：
不是偶发。`internal/orchestrator.TestFullBuildAndQuery` 长期失败，报告
`build: 209 nodes, 1 edges, status=success`：

- 测试构造 `domain.Repository{Path, Module, Modules}` 时**没给 `ModuleDirs`**
  → `loadPackages` 的 `for i, d := range o.Repo.ModuleDirs` **循环体一次不进**
  → 返回空包集 → AST/SSA 适配器全部空跑（scip/git 兜出 209 节点 1 边），
  而测试只断言"节点/边非空"+`status=success` → 被"看起来正常"骗过。
- 与 Q246 的 `benchmarks/bench_test.go` **同款静默退化（第二次命中）**。

**为什么有时看着是绿的**：该测试开头 `exec.LookPath("scip-go")` 不满足即
`t.Skip`——scip-go 不在 PATH 时，集成型单测**整批静默跳过**。此前多轮
`go test ./...` 没把 `$HOME/go/bin` 放进 PATH，"13 包全绿"实为跳过。

### 修法

1. **生产守卫**（`loadPackages`，唯一入口）：
   ① `len(ModuleDirs)==0` 直接报错（拒绝返回空包集）；
   ② 全量构建（`patterns==nil`）加载到 0 个包也报错——增量构建**不报错**
   （"该 module 无变更包"是合法语义，patterns 会让无关 module 跳过）。
   错误信息点明 path/modules/dirs。
2. **测试 fixture**：6 个 orchestrator 测试的 Repository 补
   `ModuleDirs: []string{"."}`；`newTestOrchestrator` 改成真实 module
   （go.mod + main.go，不再用裸空目录）。
3. **门槛脚本不再允许静默跳过**：`scripts/verify.sh` 与 `make test`
   **自动把 `$(go env GOPATH)/bin` 加入 PATH**，verify 头部打印
   `== scip-go: <path> ==`；两者都找不到时显式告警。

### 效果

| 项 | 改前 | 改后 |
|---|---|---|
| `TestFullBuildAndQuery` 产物 | 209 节点 / **1 边**（status=success） | **212 节点 / 12 边**（真实 AST/SSA 边） |
| 该测试是否真跑 | scip-go 不在 PATH 即 skip（无人察觉） | 门槛脚本保证 PATH + 打印路径 |
| `loadPackages(ModuleDirs 空)` | 静默返回空包集 | 报错（点明 modules） |
| `loadPackages(全量构建 0 包)` | 静默成功 | 报错 |

新增回归测试：`TestLoadPackagesRejectsEmptyModuleDirs`、
`TestLoadPackagesFullBuildZeroPackagesFails`。

验证：`verify.sh --quick` 绿（头部 scip-go 行可见）、`make test`（13 包 -race）
绿、`make it` 绿、`e2e-fixture` 38/38。

### 教训

- **`ok` 不等于"跑了"**：`go test` 的 `ok` 不区分"执行并通过"与"全部 skip"。
  依赖外部工具的集成型单测，必须在**门槛脚本**里显式定位工具并打印路径。
- **静默退化守卫要写在唯一入口**：同一类问题（Repository 少字段 → 适配器空跑
  → status=success）已在 Q246/Q252f 两次命中；守卫放 `loadPackages` 一处，
  优于在每个调用方查字段。
- **"偶发红/重跑即绿"的日志必须在第一次就落盘**（runbook #22）——本次三次红
  的详情全被 `| tail` 截断，多花了一轮才复现。

## §99 构建进度条（Q253，2026-09-20）：codegraph 风格步骤列表

### 形态（照 codegraph 的实测输出做）

参考 `/usr/local/bin/codegraph index`（Node CLI，伪终端实测）：步骤列表
`┌ │ ◆ · └` + 25 格 `█/░` 条 + 右对齐百分比 + `\r` 原地刷新；无分母的步骤
只写静态文字（`Scanning files — 7 found`、`Resolving refs — done`）。

本仓库实测（伪终端）：

```
┌  构建索引
│  ◆ loadPackages — 51ms
│     · emitFunction 循环（全库函数块池 + 缓存）  ░░░░░░░░░░░░░░░░░░░░░░░░░    0%
│     ✗ git — 3ms（失败: git log failed: exit status 128）
│     ◆ emitFunction 循环（全库函数块池 + 缓存） — 2ms（8/8）
│     ◆ scip — 67ms
│  ◆ adapters done — 67ms
│  ◆ flush done — 2ms
│  ◆ runAdapters — 69ms
└  完成（总耗时 120ms）
```

### 设计

| 维度 | 取法 | 理由 |
|---|---|---|
| 契约 | `domain.Progress`：`Begin(name, depth, total)` / `Advance(name, done)` / `End(name, elapsed, err)` / `Finish()` | 六边形内核只定义契约；**耗时由调用方传入**（各调用方本来就为日志算好了 `time.Since(start)`）——实现不必自记时钟，测试可传固定值 |
| 实现 | `internal/progress`：`TTY`（列表 + 活动行）、`Plain`（逐行，保底）、`Nop` | 零新依赖（TTY 判定用 `os.Stderr.Stat().ModeCharDevice`），字形/节流全可控 |
| 模式 | `--progress auto\|plain\|none`（默认 auto） | auto 按 stderr 是否字符设备；**agent/日志抓取用 plain**（无 ANSI、可解析）、只要结果用 none |
| 并行 | **单活动行模型**：最新 Begin 的步骤占活动行，其余步骤在 End 时按完成顺序打印静态行 | 本仓库适配器并行（scip/ast/git/ssa），多行 live 区要光标上移 + 逐行清理且易被其它 stderr 写入（`packages.PrintErrors`/警告）打乱；单行模型诚实且稳 |
| 分母 | 只有真实分母才画条（SSA 发射循环 = 模块函数总数）；scip/git/flush 无分母 → 只显示"进行中 + 已用时" | **不编假百分比**（假进度比没进度更糟） |
| 输出流 | 只写 **stderr**；stdout 仍只承载结果/`--json` 契约 | 既有约定（Q88）；实测 plain 跑 init：stdout 仅"构建索引"头 + 构建报告 |
| 兼容 | plain 逐行格式与改动前**逐字一致**：`[index] 步骤 X（1.2s）`；SSA 子步骤保持 `[index] ssa 步骤 X（41ms, heap 170MB/189MB inuse）` | 既有日志检索/runbook 不失效；heap 统计是 Q247/Q248 内存排查的依据（注入 plain 时 SSA 会换回自己的保底实现，见 `Adapter.SetProgress`） |

覆盖的步骤：orchestrator 顶层（`loadPackages` / `runAdapters` / `adapters done`
/ `flush done`）+ **每个适配器**（codegraph/git/ssa/scip，depth=1，失败显示 ✗）
+ SSA 内部 6 个子步骤（`ssautil.Packages`/`ssaBuild`/`funcSnapshot+dispatchRegs`/
`buildIdentIndex`/`emitFunction 循环`/`finishIndex`，depth=1）。

### 测试

`internal/progress/progress_test.go`：plain 行格式（正则锁死）、Detail/失败
渲染、`bar` 纯函数 7 组边界（含越界钳位与 total=0）、TTY 列表渲染（头/完成行/
进度条/收尾符）、失败 ✗、并行步骤 End 后重夺活动行、节流（间隔内不重绘但满
进度必重绘）、模式选择（none/plain/auto 非 TTY/未知模式回退/TTY）、并发
Advance（`-race`）。接线：`orchestrator.TestFullBuildReportsProgress`（顶层 +
每适配器都上报）、`ssa.TestAdapterProgressFallbackIsPlain` /
`TestAdapterPlainInjectedKeepsSSAFormat` / `TestAdapterProgressInjected`。

验证：`make test`（13 包 -race）绿、`make it` 绿、`e2e-fixture` 38/38、
`verify.sh --quick` 绿；伪终端实测见上（复现：`script -qec "codeintel reindex
--repo <repo> --progress auto" out.raw`，再按 `\r` 覆盖还原可见内容）。

### 已知取舍（本轮未做）

- **不做 NDJSON 事件流**：`--json`/MCP 场景用 `--progress plain`；出现真实
  消费者（如 IDE 插件）再加。
- **不显示 ETA/速率**：没有可靠依据。
- `precompute relations` 仍用自己的 10% 打印（stdout）——后续统一到本契约。
- 并行适配器共用一个活动行：非活动步骤的中间进度不可见（End 时给出耗时）。

## §100 Stage 0 诊断脚本：DB 体量 / 索引冗余 / 查询计划 / pragma 现状（Q254，2026-09-20）

### 背景

真实业务系统验证（用户机器：**7.46M 边 / 13GB 库**）暴露 6 项优化：
①两个单列索引冗余（≈2.26GB）②全量构建后 VACUUM 无收益却重写 13GB（7+ 分钟 +
磁盘爆满风险）③edges 用 canonical ID（145B）做键、7 棵 B 树各存一份
（13GB → 估 5-6GB）④单写者流水线重新成为瓶颈 ⑤构建期外键开销 + 20.7 万条
重试边驻留内存 ⑥WAL 收尾涨到 1.33GB。

**先量化再动手**：本轮只交付诊断脚本（零风险、只读），用它在自己库上产出
决策输入；Stage 1（索引/VACUUM/FK/WAL）、Stage 2（整数代理键）、Stage 3
（流水线解耦）随后按顺序上。

### 交付

`scripts/dbdiag.sh`（保持原健康检查为默认模式）+ `scripts/dbdiag.py`：

| 模式 | 输出 |
|---|---|
| （默认） | 原健康检查：表行数 / build_metadata 最新 3 条 / 完整性 marker |
| `--size` | 文件与页（page_size/page_count/freelist/WAL/空闲磁盘）+ **pragma 现状**（区分"库内持久"与"连接默认"，并列出构建期 DSN 实际值）+ dbstat 逐表逐索引字节数（含 %）+ canonical ID 平均/最长长度 + **结构占比**（edges 系/nodes 系/其余）+ **冗余索引候选**（逐条均摊 B/条、预计可回收、VACUUM 磁盘预检） |
| `--plans` | 12 条热点 SQL 的 `EXPLAIN QUERY PLAN`：①真实库 ②**内存副本（去掉候选索引）**——两侧对比即"删除是否安全"的判据 |
| `--all` | 以上全部（一次产出全部决策输入） |
| `--self-test` | 临时小库自检脚本本身（无真实索引库也能跑，已进验证流程） |

只读（`file:...?mode=ro`），可直接在生产库跑；dbstat 在 python 侧缺失时
自动回退系统 `sqlite3` CLI。超大库 `--size` 需数十秒（dbstat 全页扫描）。

### 本仓库实测证据（Q254 的判定依据）

```
== 查询计划（真实库 59280 边）==
邻接-出边(source_id=?)      SEARCH edges USING COVERING INDEX sqlite_autoindex_edges_1 (source_id=?)
邻接-入边(target_id=?)      SEARCH edges USING INDEX idx_edges_target_kind (target_id=?)
== 查询计划（内存副本：去掉候选索引）==
邻接-出边+kind              SEARCH edges USING INDEX sqlite_autoindex_edges_1 (source_id=?)
邻接-入边+kind              SEARCH edges USING INDEX idx_edges_target_kind (target_id=? AND kind=?)
邻接加载器(kind IN)         SEARCH edges USING INDEX idx_edges_kind (kind=?)
```

→ **`idx_edges_source` / `idx_edges_source_kind` / `idx_edges_target` 三个可删**
（UNIQUE(source_id,target_id,kind) 提供最左前缀且**覆盖** target_id+kind；
target 侧由 `idx_edges_target_kind` 顶替）；`idx_edges_confidence` 待确认
（全仓库无查询按 confidence 过滤，仅 SELECT 列）；`idx_edges_kind` **必须保留**
（邻接加载器等 3 处 `WHERE kind …` 走它）。

体量与占比（本仓库，88.4MB）：edges 系 49.9MB(56.4%)、nodes 系 32.5MB(36.8%)、
其余 6.1MB；三个候选索引 17.5MB ≈ 19.8%（每条 98-110B）。用户库按 ID 长度
（145B vs 本仓库 87-90B）放大后 ≈**3.5GB**（比最初估的两个索引 2.26GB 更多）。

### 坑

- **pragma 读数要区分持久性**：只有 `journal_mode`/`auto_vacuum`/`page_size`
  是库内持久；`cache_size`/`synchronous`/`foreign_keys`/`wal_autocheckpoint`/
  `journal_size_limit` 都是**连接级**（脚本会注明，否则会误判"构建期没开外键"）。
- **同连接迭代 sqlite_master 中执行 DDL 会中断迭代**（内存副本构造第一版就
  因此静默丢表）——先 `fetchall()` 再执行（本项目 sqlite 坑清单同款）。

## §101 Stage 1（Q254）：索引裁剪 + VACUUM 守卫 + 构建期关外键 + WAL 收尾

依据：真实业务库（7.46M 边 / 13GB）实测 + §100 的诊断证据（`EXPLAIN QUERY PLAN`
证明三个 edges 索引冗余、`dbstat` 给出体量）。逐项落地如下。

### 1. 索引裁剪（DROP INDEX，幂等迁移，**不递增 SchemaVersion**）

`schema.go` 不再创建 `idx_edges_source` / `idx_edges_source_kind` /
`idx_edges_target` / `idx_edges_confidence`；旧库由
`dropRedundantEdgeIndexes`（`maintenance.go`）在 `Open` 时幂等 DROP 并记日志。
**不递增 SchemaVersion 是刻意的**：删索引不改表结构，不该逼用户重建 13GB 库。

保留：`idx_edges_kind`（邻接加载器 `WHERE kind IN (...)` 走它）、
`idx_edges_target_kind`（唯一以 target_id 打头）、UNIQUE 自动索引（合并语义 + 覆盖）。

**连带修掉 3 处 `INDEXED BY`**（`repo_value_trace.go` ×2、
`repo_value_trace_multi.go` ×1）：显式提示锁定了被删索引名 →
`idx_edges_target` → `idx_edges_target_kind`；`idx_edges_source` →
`sqlite_autoindex_edges_1`（隐式索引可被 INDEXED BY 引用，已实测）。

**实测（go2o 129236 边/308MB 库）**：4 索引删除；`used`（page_count−freelist）
**305.9MB → 254.9MB（-51MB，-16.7%）**，与 §100 预测的可回收 49.3MB 一致。

### 2. VACUUM 守卫（原来无条件执行是纯浪费）

`cmdInit` 原先无条件 `VACUUM`：而 `ResetGraphTables` 走 DROP TABLE+重建 → 建完
`freelist≈0` → VACUUM 回收不到任何页却重写整库（真实库 13GB/7+ 分钟，且需 ≈13GB
临时空间）。改为 `sqlite.VacuumIfWorthwhile(reason)`：

- 触发条件：`freelist >= max(64MB, 5% × 库大小)` **且** 磁盘空闲 ≥ 1.2× 库大小
- 不满足则跳过并把**原因**打给用户（`[index] 跳过 VACUUM：freelist 53MB < 阈值…`）
- `init` 与 `update` 共用（update 按文件删数据才真正产生空洞）
- `CODEINTEL_VACUUM_MIN_MB` 可覆盖下限（设 0 = 只要 freelist 非空就回收，
  用于"删索引后一次性回收"）

go2o 实测：`跳过 VACUUM：freelist 53MB < 阈值 64MB（库的 17.3%）`（无收益，
跳过正确——那 53MB 是删索引留下的空页，真要回收只需设 `CODEINTEL_VACUUM_MIN_MB=1`）。

### 3. 构建期关外键 + 末尾一次性清理悬挂边

原来：`foreign_keys(1)` 全程生效 → 跨批依赖的边插入失败 → 进 `failedEdges`
**全程驻留内存**（真实库 20.7 万条）→ 构建尾部一次大批重试，仍失败者才算跳过。

现在（**仅全量构建路径**，`runAdapters(..., fkOff=true)`）：构建期
`PRAGMA foreign_keys=0`（每行 2 次父表探测的开销也一并省掉）→ 末尾
`DropDanglingEdges` 用 `pragma_foreign_key_check('edges')` 分批取违规 rowid 删除
（无该 pragma 的老库回退 set-based `NOT IN`）→ 计数并入 `SkippedEdges` →
恢复 `foreign_keys=1`。**语义不变**：悬挂边不进图、计数上报。

`DropDanglingEdges` 的循环也要注意单连接坑：`rows` 必须 `Close()` 后再 `Exec`
（第一版在这里死锁过一次，`checkpoint` 里也有同款——已在代码注释里标注）。

**增量路径保持外键开启**：`DeleteByFile` 依赖 `ON DELETE CASCADE`，关外键会改变
级联语义（另行评估，见待办）。

**等价性实测（go2o）**：FK-on 与 FK-off 两次全量构建产物**完全一致**
（117998 节点 / 136028 边 / 484 跳过边）——同一二进制只差一个开关，是最好的对照。

### 4. WAL 收尾

- DSN 加 `journal_size_limit(64MB)`（checkpoint 后截断目标；**注意 pragma 是
  连接级**，库内不持久——诊断脚本会区分打印）
- flusher 每 50 批做一次 `wal_checkpoint(PASSIVE)`（WAL 小时是廉价空操作；有
  读者持快照时返回 busy，仅告警）
- 构建末尾 `wal_checkpoint(TRUNCATE)`；go2o 实测构建后 `-wal` = **0MB**
  （真实库此前收尾 1.33GB）

### 5. 基线漂移的排查（顺带纠错）

Q254 中途发现 go2o 产物比 §95 基线多 **+1 节点 / +525 边**。二分：用 Q252c
（`4cbb419`）二进制在**有 .git** 的 go2o 目录上跑 → 同样 117998/136028；在
**去 .git 的副本**（当年基线就是在这个 `.probe` 副本上量的）上跑 → 117997/135503。
差额正是 git 适配器的 **1 个 COMMIT 节点 + 525 条 modified_by 边**。
→ 基线本身量错了口径（少了 .git），**不是回归**；已用 `chaincheck --update`
刷新基线。教训：**度量夹具要含 `.git`**，否则 git 相关产物系统性缺失。

### 测试与验证

- `maintenance_test.go`：`decideVacuum` 5 组阈值/磁盘预检、`VacuumIfWorthwhile`
  真回收（阈值调小）、冗余索引迁移（幂等 + 数据不动 + 新库不建）、
  `DropDanglingEdges`（增量插入悬挂边→清理计数→合法边保留）、
  `CheckpointTruncate` 归零 + `journal_size_limit` 生效、`SetForeignKeys` 开关
- `orchestrator/progress_fk_test.go`：`TestFullBuildDropsDanglingEdges`
  （悬挂边计入 SkippedEdges、图中无悬挂、外键已恢复）
- go2o：`detcheck` 三类全等（冷1/冷2/暖3）、`chaincheck` 通过、
  `make test`（13 包 -race）、`make it`、`e2e-fixture` 38/38、`verify.sh --quick`

## §102 stale 判定重写：只算会进索引的变更 + 工作区内容指纹（Q254b，2026-09-20）

### 症状（用户报）

```
warning: 索引可能过期（工作区 15 个文件未索引）
```

即使那些文件**已经索引**（刚 `reindex` 过）也照报；而且 15 个里全是
`docs/*.md`、`scripts/*.py`、`.gitignore` 之类**根本不进索引**的文件。

### 两处误报的根因

1. **按 `git status --porcelain` 行数统计**（`staleInfo` 原实现）：任何脏文件
   ——文档、脚本、配置——都被算成"未索引"。**只有 `.go`/`go.mod`/`go.work`
   会进索引**（`detectChangedGoFiles` 早就是这个口径，update 路径一直用它）。
2. **不区分"这些脏文件是否已在构建时被索引"**：只要 HEAD SHA 一致 + 有脏
   文件就报。而"改文件 → `reindex`（工作区脏着建）"是**正常闭环**——构建时
   索引的就是这份内容，却被判过期。

### 修法

- 变更集合改用 `detectChangedGoFiles`（.go/go.mod/go.work）。
- `build_metadata` 新增 `worktree_fingerprint` 列：构建**前**记录工作区脏
  Go 文件的 **`path → 内容 sha256` JSON**（`dirtyGoFiles` + `worktreeFingerprint`）。
- 查询时重算当前指纹并 `fingerprintDiff` 比对：
  - 完全一致 → **不报**（这些变更构建时已进索引）
  - 有差异 → 报精确条数：`构建后 N 个 Go 文件改动：X 已改/Y 新增/Z 删除；
    工作区共 M 个未提交变更`
  - 老构建记录（无该列/非 JSON）→ 保守提示并说明"构建记录无工作区指纹"

### 关键坑：指纹口径必须**构建前后稳定**

第一版指纹用 `detectChangedGoFiles`（含"索引 commit 落后于 HEAD"的提交差异）
→ 构建前集合里多出提交差异文件，构建后索引追上、同一函数只返回工作区脏文件
→ **集合漂移，指纹永不匹配**（实测：重索引后仍报"11 个 Go 文件在构建后被
改动"）。故拆出 `dirtyGoFiles`（只相对 HEAD：已跟踪改动 + 未跟踪新文件）作为
指纹口径；**提交差异交给 SHA 比较**，不进指纹。回归测试
`TestStaleInfoFreshAfterReindexWhenIndexWasBehind` 锁死该口径。

换 JSON 逐文件表（而非聚合哈希）还有一个好处：诊断能逐文件定位差异，提示也
能给出"已改/新增/删除"的分类计数。

### 真实仓库验证（本仓库，工作区常年脏）

| 操作 | 改前 | 改后 |
|---|---|---|
| `reindex` 后（工作区 10 个脏 Go 文件） | `工作区 15 个文件未索引` | **无提示** ✓ |
| 构建后再改 1 个 Go 文件 | `工作区 N 个文件未索引` | `构建后 1 个 Go 文件改动：1 已改/0 新增/0 删除；工作区共 11 个未提交变更` ✓ |
| 只改 `docs/*.md` | 报（误报） | **无提示** ✓ |
| 还原改动 | 仍按脏文件数报 | **无提示** ✓ |

### 测试

`stale_fingerprint_test.go`（新增）：非 Go 改动不报、脏 Go 文件已索引不报
（用户报的场景）、构建后再改报"已改"、新增未跟踪 Go 文件报、索引落后时重索引
后不报（口径回归）、指纹只随内容变（mtime 无关）/空集合为空指纹。
`stale_test.go`（原有 4 例保留）：`TestStaleInfoDirty` 断言更新为新措辞（老记录
无指纹 → 保守提示）。

### 两个过程教训（本轮踩的，已进 AGENTS）

- **`write` 会静默覆盖同名文件**：我直接 `write internal/cli/stale_test.go`
  （以为是新文件），覆盖了已存在的 157 行测试（含被三个测试文件引用的
  `seedGitRepo`）→ 包编译不过。恢复：`git checkout HEAD -- <file>`（原文在
  git 里），新测试改放 `stale_fingerprint_test.go`。**写文件前先确认路径是否
  已存在**。
- **别用 `git checkout <file>` 撤销小实验**：验证时用它在 `update_detect.go`
  里撤销一行探针，**连带丢弃了该文件全部未提交改动**（`dirtyGoFiles` 等）——
  撤探针要用针对性编辑（本轮改用 python 精确删除）。

## §103 Stage 2：整数代理键（Q254c，2026-09-20）

依据：真实业务库 7.46M 边实测——canonical ID 平均 145B，而它在 `edges` 的
7 棵 B 树里各存一份（索引 ~7GB），edges 表本体再存两份（~2.1GB）。

### 设计

| 表 | 改动 |
|---|---|
| `nodes` | `id_int INTEGER PRIMARY KEY`（rowid 别名，不额外占索引）+ `id TEXT NOT NULL UNIQUE`（canonical 查询走它）。**与"id TEXT PRIMARY KEY"存储等价**，故 nodes 侧不涨 |
| `edges` | `source_ref`/`target_ref INTEGER`（FK → `nodes(id_int)`，`ON DELETE CASCADE` 保留）+ `UNIQUE(source_ref, target_ref, kind)` |
| `edges_v` | **兼容视图**：`JOIN nodes` 暴露 `source_id`/`target_id` —— 冷路径（点查/小结果集）SQL 一行不用改 |
| 热路径 | 邻接表（`edge_graph.go`）、`GetPath`（BFS）、value-trace 递归 CTE 改走整数空间；canonical ID 只在**边界**解析（起点/终点 2 次点查 + 结果回填 1 次批量查询） |

写入路径：`resolveNodeRefs` 按批（chunk 800）把本批边的端点 canonical ID 解析成
`id_int`（走 `nodes.id` 唯一索引）；**解析不到 → 进 `FailedEdges` 延迟重试**
（与原先"FK 冲突"同路径），构建尾部重试后仍失败 = 真悬挂边，计入跳过数。

**顺带修掉一个既有计数缺陷**：`saveBatchResult.SkippedEdges` **从未被赋值**——
Q254 之前报表里的"跳过边"数字实际来自 Stage 1 的 `DropDanglingEdges`，而
失败重试丢掉的边从未计数。现改为在 `retryFailedFK` 里按 `len(res.FailedEdges)`
统计（go2o：484 → **561**，差额正是此前静默未计的）。

### 迁移（不做数据迁移）

图是派生数据 → **clean/reindex 即迁移**。旧库打开时 `verifySchema` 报
`schema mismatch: edges 缺列 "source_ref"`，并附加 Q254 Stage 2 说明。另修
`codeintel reindex`：它在文档里就是"删旧库绕过 schema 检查"，但实现只调
`init`——现改为检测到 schema 不兼容时**自动删除库文件后重建**（打印提示：
`relation_rules` 配置表会一起丢）。

### 实测（go2o 129236 边 / 本仓库 60762 边）

| 指标 | Stage 1 | Stage 2 | 变化 |
|---|---|---|---|
| go2o DB 文件 | 308.3MB（used 254.9MB） | **114.5MB** | **-55%** |
| 本仓库 DB 文件 | 92.7MB | **48.7MB** | -45% |
| `sqlite_autoindex_edges_1`（UNIQUE） | 32.4MB | **3.8MB** | 8.5× |
| `idx_edges_target_kind` | 17.5MB | **3.3MB** | 5.3× |
| `edges` 表本体 | ~13MB（Stage 0 口径） | 6.8MB | — |
| go2o 全量构建 | ~21s | **11–13s** | ~1.7× |
| go2o flush 阶段 | 4.3s（Stage 0） | **0.5–1.5s** | — |

节点/边数逐项不变（117998 / 136028），`detcheck` 四类全等（含缓存重放保真）、
`chaincheck` 通过、`make test`（13 包 -race）、`make it`、`e2e-fixture` 38/38。

### 坑

- **外键不能引用 `rowid`**：第一版 `REFERENCES nodes(rowid)` → SQLite 报
  `foreign key mismatch - "edges" referencing "nodes"`（父键必须是**命名列**且有
  唯一索引）。故必须显式声明 `id_int INTEGER PRIMARY KEY`（原设计）。
- **`INDEXED BY` 与视图不兼容**：value-trace 的递归 CTE 原本用
  `INDEXED BY idx_edges_target_kind` 锁索引；切到 `edges_v` 后必须去掉提示
  （视图不能加 hint）。
- **门槛脚本会"静默假绿"**：`scripts/detcheck.sh` 的 dump SQL 用基表
  `source_id`（列已删）→ `sqlite3` 报错但脚本没检查退出码，两侧都成空集、
  报告"边(含count): OK（共 0/0）"。现 dump 全部走 `edges_v` + **检查退出码与
  非空**（空集直接退出 2）。
- **旧 schema 夹具**：`integration/fixtureapp` 等目录留有旧库 → 集成测试
  `init` 全部失败。修法：`clearIndex(t, repoDir)` 在夹具 init 前清 `.codeintel`
  （夹具是自包含测试，本应自己清）。

## §104 Stage 3：写库流水线——实测后**否决**多行批量（Q254d，2026-09-20）

### 结论

**Stage 2 之后单写者已不是瓶颈**：go2o 全量构建 11–13s 里 flush 只占
**0.5–1.5s（5–12%）**，剩余在计算（SSA `emitFunction` 3.5s + `finishIndex`
3.3s + scip 2.3s）。原先设想的"两阶段导入（中间文件）/ 分片 DB / 导入期
drop 全部索引"因此**收益不成立**——为 5% 的耗时引入一条独立写库通道
（含序列化、离线导入、错误归属），风险远大于收益。该方向**降级为观察项**
（触发条件：出现 flush 占构建 >30% 的仓库，例如超大边集 + 弱 I/O 机器）。

### 做过并实测否决的优化：多行批量 INSERT

实现 `INSERT ... VALUES (..),(..),.. ON CONFLICT DO UPDATE`（200 行/语句，
失败逐行回退保留错误语义），A/B 交错各 3 次（go2o，workers=8）：

| 配置 | flush | 总耗时 |
|---|---|---|
| 多行 200 行/语句（全部表） | 1.80 / 1.86 / 1.93s | 13.3 / 13.5 / 13.1s |
| **预编译 + 逐行 Exec（原实现）** | 1.23 / 1.56s | 11.7 / 12.2s |
| 仅 edges 多行 500 行/语句 | 1.16 / 0.60s | 11.9 / 11.6s |
| 仅 edges 预编译逐行 | 0.47 / 1.14s | 10.8 / 11.6s |

→ **多行批量没有收益**（节点 INSERT 的 `ON CONFLICT` 子句极大——Q250 的
确定性合并要写 json_patch/CASE 链；长语句每 chunk 重新解析/计划的开销抵消了
往返节省；driver+预编译下逐行 Exec 的往返成本本就低）。按 Q221 的对象池
纪律**回滚该实现**（保留预编译逐行），实测数据留档于此。

教训：**"批量一定更快"也是要先量的直觉**——与"换格式一定更省内存"（§93
gob 分配 +60%）同类。

## §? 索引重建安全 + 插件本地查询恢复 + 包级函数值注册表（2026-10-13）

按 codeintel-changelog-2 实现：

- **索引重建安全**：旧库 schema 不兼容时 `reindex` 不再删库，改为
  `sqlite.RebuildDerivedSchema` 在**单事务**中 DROP 派生图表（nodes/edges/
  function_field_summary/summary_origins/relation_candidates/edges_v）并重跑
  schema——保留 relation_rules / qa_history / relation_progress / build_metadata；
  任一步失败回滚（数据库原样），非 schema 错误直接返回不删文件。`clean` 明示
  删除范围（含人工规则/问答/时序图）。
- **标识约束**：`id_int`/`source_ref`/`target_ref` 仅库内使用，对外 JSON 一律
  canonical ID（`internal/cli/index_safety_test.go` 回归）。
- **包级函数值注册表**：`collectPkgFuncSetVars` 扫包级 `var` 的函数集合初始化
  表达式收集具名函数（去重排序）；变量作为实参传入「函数集合入参+返回」的
  getter 时补 getter→函数 的 CALLS 边（conf 0.8）。`collectFuncSetRefs` 的递归
  保护改为**路径回溯集**（同一类型的不同兄弟元素都要收集）。
- **接口候选池**：实现类型集合按接口缓存（同接口多方法只 `types.Implements`
  扫一次），方法级过滤；`computes` 计数供测试断言只算一次。
- **Wiki 主入口预算**：Markdown/HTML 流程页共用 `--max-entries` 总展开预算
  （覆盖所有 main 入口），预算外一级调用保留清单。
- **插件本地查询恢复**：光标查询改经 VS Code Go 定义提供器（Location /
  LocationLink）取真实定义 → 从定义文件最近 go.mod 拼 canonical ID（多定义不
  猜）；多仓库依次查询（显式 repoPath 只查指定）；结果节点保存查询仓库；
  时序图用最近查询仓库 + canonical ID 哈希文件名；侧栏自动聚焦。
- **构建**：`make plugin`（固定版本 vsce）/ `make install-plugin`；`.vscodeignore`
  排除 `*.vsix`；`scripts/selfcheck-vscode-extension.cjs` 纯逻辑自检。
- **SSA 诊断**：`CODEINTEL_EMIT_SAMPLE=1` 容器采样（emit_sample.go）。

## §? 多活动行进度条 + --ignore-dir（2026-10-13）

- **TTY 多活动行**（`internal/progress/tty.go`）：从单活动行改为活动块——所有
  进行中的步骤各占一行、各自独立进度条/已用时，Begin/Advance/End 时上移光标
  擦块再重绘（`eraseBlockLocked`/`drawBlockLocked`）。并行适配器与 SSA 子步骤
  同时可见。
- **主流程分母**：
  - `loadPackages`：total = module 数（逐 module `packages.Load` 后 Advance）；
  - `scip`：子步骤 `scip index`，total = module 数；
  - `ast`：子步骤 `ast packages`，total = 模块内包数；
  - `git`：子步骤 `git commits`，total = 提交数；
  - `ssaBuild`：total = 模块内 SSA 目标包数（`moduleSSATargets`）；
  - `dispatchRegs` / `emitFunction 循环`：原有真实分母；
  - `funcSnapshot` 保持心跳（`ssautil.AllFunctions` 原子调用无真实分母，
    不编造假百分比——Q253 原则）；`runAdapters`/`flush done`/`finishIndex`
    为已用时行。
- **忽略目录配置**：`codeintel config ignore-dir add|rm|list` 管理仓库级
  `<repo>/codeintel.yaml` 的 `ignore_dirs`（不再用命令行 `--ignore-dir`）；
  `buildRepo` 自动加载，init/update/reindex 及所有读取路径统一生效。链路：
  `domain.IsIgnoredPath` → `DiscoverModules` 不进入 → `loadPackages` 过滤包 →
  scip document / git 文件过滤 → 增量检测与工作区指纹过滤。端到端实测：
  忽略目录内符号不入图，未忽略包正常索引。

## §? 函数值调用者补边 + 接口二级缓存 + emitFunction 采样增强 + 包缓存分块 v4（2026-10-14）

按 codeintel-changelog3 实现（基准 8ff4e99）：

- **函数值调用者补边**（ast）：函数集合参数传入「函数集合入参+返回」的
  getter 时，除 getter→注册函数外，补**当前调用者→注册函数**的 CALLS
  边（conf 0.8，metadata `line_num` + `registered_function_value: true`）；
  回归覆盖包级注册表经 getter 传递与递归类型。
- **Schema/JSON 契约**：schema mismatch 报错指引改为 `reindex`（说明保留
  relation_rules/qa_history）；`configSchema` 注释明确 reindex 保留 / clean
  删除；schema_migrate_test 断言 reindex 与保留说明；callers JSON 测试断言
  返回 canonical ID 且不泄露 id_int/source_ref/target_ref。
- **插件**：package.json 为查询符号/光标查询/影响分析/更新索引补图标；
  README 补充仓库根 `make plugin` / `make install-plugin`。
- **接口候选二级缓存**（ssa/impl_pool.go）：在一级「按接口缓存实现类型
  集合」之上，增加 `(接口, 方法名)` 候选方法缓存（`methodComputes` 计数），
  同一方法不同调用点不再重复过滤；`legacyImplMethodsFor` 保留作结果对照。
- **emitFunction 采样增强**（ssa/emit_sample.go）：改为**函数处理结束后**
  （defer）采样；计入嵌套 slots、returns 与参数调用者切片
  （paramCallerCache.callers）；输出累计函数/map/entry、最大采样提取器条目
  总数与 heap/GC/耗时。
- **包缓存分块编码 v4**（ssa/pkg_cache_io.go）：格式 v3→v4，节点/边/摘要
  每 200 条一个 gob 消息 + 独立结束标记；解码拒绝截断/缺结束标记/结束标记
  带数据/尾随消息；`pkgCollect.save` 直接编码已有块（避免拼接整包指针切片）；
  摘要仍按追加合并。新增跨块往返、损坏文件、旧格式拒绝测试。
  实测（go2o）：v3 缓存自动失效重建 11.6s → v4 命中 9.4s，节点/边/跳过边
  与既有基线完全一致（117998 / 136028 / 561）。

## §? 重复解析/重复计算治理 + 缓存分块 v4 复查（2026-10-14）

按 codeintel-changelog3 的“尚未实施”候选逐项落地（每项一提交）：

- **函数身份构建级缓存**（e2a70ad）：`funcSnapshot.identityOf`；修 nil 快照
  回归（8d19017，见下）。
- **静态调用点反向索引**（fdc1c69）：`funcSnapshot.staticCallSites` 惰性一次；
  `resolveParamCandidates` 查索引（基准 ≈2450×）。
- **Return 操作数构建级缓存**（cee00ab）。
- **类型表名构建级缓存**（8bb626c）。
- **SQL 解析结果缓存**（e99e31a）：按原始 SQL，含失败；统计按调用口径。
- **摘要包合并 map 复用**（86fcfc8）+ 中间复制基准；预分配实测中性→不采纳。
- **采样准确性/开关回归**（0d59db0）、**接口二级缓存基准**（4b7ab9d）、
  **缓存写盘/体积/读取基准**（141cc7e）、**共享机制守护**（5f1a7be）。

**真回归与根治（8d19017）**：`emitGlobalInit` 的轻量 `fieldExtractor` 未设
`funcs` → `identityOf` 对 nil 快照返回空 ID → 丢 50 个 global-init `ssa_value`
节点（go2o 117998→117948）。这类“新缓存引入的静默丢节点”不会让既有单测变红，
是 **go2o A/B 产物逐行对照** 抓到的。根治：`fieldExtractor.identityOf` 在
`funcs==nil` 时回退纯 `funcIdentity`（语义等价，不静默降级），并显式给
`emitGlobalInit` 传快照；新增 `TestExtractorIdentityFallsBackWithoutSnapshot`。
教训：**任何“把纯函数换成带缓存包装”的改动，必须覆盖所有构造点**（本处有
`fe_emit.go` 与 `fe_global.go` 两个 `fieldExtractor` 构造点），并用大仓产物
逐行对照兜底。

**大仓 A/B（go2o）**：旧/新版 warm init wall/RSS 基本持平（≈8.2s/930MB），
产物 nodes 117998 / edges 136028 **逐行全等（diff 0）**；局部缓存收益显著
但端到端未测出稳定提速。详见 `docs/build_perf.md`。

## §? 单文件 HTML 去掉内联模块章节（2026-10-15）

用户反馈：go2o 单文件 wiki 里「术语表」之后的模块章节（`github.com/ixre/go2o`，
下一个顶层区块是「构建 SQL 解析降级统计」）**没什么用而且重复**。

- **定位**：`renderWikiHTML` 里 `for i, wm := range ordered` 把每个模块
  六区块（职责/入口/核心符号/关键数据流/相关表 + 包间架构图 + 流程时序）
  内联进 `index.html`，与顶层区块（实体协作/系统流程/ER 领域分组/表清单）
  大量重叠；单模块仓库（go2o）就是整仓聚合，重复最明显。
- **改动**（仅单文件 HTML）：删除模块 `main` 区块与左侧 `mod-head` 目录树，
  快速开始引导改指 `#tables`/`#er`；`ordered`/`sort`/`domain` 依赖随之移除。
  **md 模式与 serve 不受影响**——模块详情仍在 `index.md` 的「模块」链接与
  独立模块页（`<短名>.md`）/ `/wiki/mod/<短名>`。
- **验证**：新增 `TestWikiHTML` 断言单文件 HTML 不含 `id="mod-"` /
  `href="#mod-"` / `data-target="sec-"`；本仓库实测生成 HTML 的 section
  顺序为 `… packages/er/er-domains/tables/glossary/degrade`（无 `mod-*`）。
  `scripts/verify.sh --quick` 全绿。

## §? 构建期分配治理重新实现（changelog4「已完成待同步」，2026-10-16）

changelog4 描述的一批优化来自另一套环境，本仓库并不存在对应代码；本轮按
描述在本仓库重新实现并通过本机验证（完整调查与基准见
`docs/codeintel-gc-investigation.md`）：

- **构建级字符串缓存**（`ssa/string_cache.go`）：共享 `types.Type.String()` 与
  `candidateKey`（挂在 `funcSnapshot`，不跨 SSA Program）；`cf_call.go` 派发
  判定与 `fe_emitvalue.go`/`fe_nodes.go`/`fe_elements.go`/`alias_ids.go` 复用；
  快照缺失回退纯函数（不静默返回空串）。本机基准：派发键 631ns → 49ns。
- **调试日志级别检查**（`ssa/cf_call.go`）：Debug 关闭不再构造 `cc.String()`。
- **同批次等价节点写入消除**（`orchestrator/node_batch.go`）：只跳过与同 ID
  上一次贡献完全相同的节点，保留 A→B→A；边不去重、count 不变。
- **构建期端点正向缓存**（`sqlite/build_write_cache.go`）：32768 上限、缺失
  不缓存、事务提交后才发布、`EndBuildWriteCache` 不跨构建复用、带统计；
  本机基准：端点解析 1.01ms → 58.5µs。
- **CPU profile 收尾修复**（`cmd/codeintel/cpu_profile.go`）：停止时关闭启动
  句柄，不再二次 `os.Create` 截断；测试用 `go tool pprof -raw` 解码。
- **匿名嵌套字段类型路径**（`ssa/fe_nested.go`）：沿字段访问/解引用/索引/
  切片/单一赋值副本回溯最近具名类型，生成与变量名无关的 `full_path`
  （元素层级用 `[*]`）；独立匿名结构体仍回退 `instance_path`。
  测试 `fe_anonymous_path_test.go` 覆盖指针/值/副本/不同所属类型/索引/遍历/
  数组/子切片/两层匿名元素/独立回退。

未完成（需大仓副本，本机无）：P0 内容差异（节点名称 / `register_site` /
`code_snippet`）、P1 `emitValue` 与端点解析临时容器、P2 缓存淘汰与 gob 编码
分配、统一测量条件与大仓冷/暖保真 + chaincheck 历史基线。

## §? todo9 适配器超时/取消传递/包缓存范围隔离（2026-10-20）

- **适配器超时可配置**（`orchestrator/orchestrator.go` + `cli/{init,update,reindex}.go`）：
  `SetAdapterTimeout` 拒绝 0/负值；零值退默认 10m（兼容直接构造的
  Orchestrator）；`init/reindex/update --adapter-timeout` 显式传入。
  每个适配器仍独立 `context.WithTimeout`（一个超时不取消其他）。
  测试：默认/覆盖/非法值 + 阻塞适配器 40ms 超时 → `BuildDegraded`、
  快适配器数据保留、`build_metadata.error_message` 记录。
- **取消及时传递**（`orch_adapters.go` + SSA 缓存/发射路径）：
  - 适配器 emit 回调先 `adapterCtx.Err()`（select 在 channel 可写时会随机
    选中发送，不能只靠 Done 分支），再 select `ch`/`adapterCtx`/`ctx`；
  - SSA：缓存准备（`hashFile`/`pkgCacheKeyHash` 分块读与 hash 后检查）、
    缓存重放（每 256 条）、worker 令牌等待（select ctx）、逐函数/逐发射
    检查；取消或 `emitFunction` 失败的包标记 `aborted`，**不落盘半包缓存**；
  - `buildModuleSSA`/`collectDispatchRegistrations`/`finishIndex` 各收尾
    pass（alias/摘要/全局/dispatch）按函数检查 ctx，错误向上返回。
  测试：发射阻塞、worker 令牌等待、暖重放取消（缓存文件字节/mtime 不变）、
  超时后 `emit` 立即返回 deadline、无缓存残留。
- **包缓存按分析范围隔离**（`ssa/pkg_cache_scope.go`）：构建级范围指纹 =
  模块集合（排序）+ 加载包集合（按 PkgPath 排序）+ 各包源码 hash（复用
  memo）+ 语法树数量 + 编译文件数 + Errors/TypeErrors 计数 + IllTyped；
  与原包键 `combineScopeKey` 组合后用于读写（缓存文件协议/schema 不变，
  旧键自然失效）。指纹失败 → 警告 + 本次禁用包缓存、继续分析。
  测试：输入顺序不变/不修改调用方切片、源码/语法/类型错误变化、
  读取失败、单包↔整仓切换不共享缓存、整仓暖重放不重写文件且产物一致。

验收：`verify.sh --quick` / `-race ./...`（13 包）/ `integration` 全绿；go2o
冷构建内容与旧版 **五类产物 diff 全 0**（118574/136510/21158/3445），
detcheck 冷1/冷2/暖3 全等、chaincheck 一跳 500/500 / 多跳 408/408 / alias 328、
dbdiag 无异常；go2o 全量构建 wall ≈ 5.7s（默认超时下 success）。

## §? 全仓 Go 注释体检：拆分残留的孤立/过期注释（2026-10-21）

背景：`docs/DoD.md` 要求文档与实现一致，但 300 行拆分（dev-line-limit）
实施多轮后，**doc comment 常留在原文件、函数搬到新文件**——原文件只剩
一串"孤立注释块"（注释后紧跟空行 + 另一个注释块），新文件里的同名函数
没有注释或被截断成半句。这类残留在编译/测试里完全看不出来。

体检手法（可复用，脚本在 `tmp/`，不进仓库）：
1. **孤立注释块检测**（最高产）：column-0 注释块后紧跟空行，且下一段
   非空内容是**另一段注释**或 EOF → 该注释没有附着任何声明；再看注释
   首个标识符是否在**别的文件**里声明（=`DECL@other-file`）→ 拆残留。
   本轮命中 ~40 处（`action_seq_code.go`、`action_wiki.go`、`wiki_tables.go`、
   `wiki_enums.go`、`ast_grpc_register.go`、`summary_helpers.go`、`update.go`
   等），全部删除并确认目标文件已有完整注释。
2. **doc comment 首词 ≠ 声明名**（说明注释是别处的）：修掉 `enumEntry`
   → `EnumEntry`、`extractEnums` → `Enums`、`resolveParamAtCalls` →
   `resolveParamCandidates`、`ExprName`/`StrconvUnquote` 的重复首行、
   `TableRelation` 注释重复挂在 `RelationRule`、`wikiTableConfig` 注释挂在
   `wikiTableColumn`、`dispatchJSON` 注释挂在 `edgeCandidateJSON`、
   `isSSAName` 注释挂在 `allocTypeShort`、`handleValueTrace` 注释挂在
   `handleContext`、`AddRelationRule` 前半段是 `RelationRule` 的说明。
3. **注释里的标识符/文件/flag 已不存在**：全仓词表比对（CamelCase +
   反引号 token + `name(`）→ 0 命中；`--flag` 与真实解析分支比对 →
   命中 `--ignore-dir`（8ff4e99 起改为 `codeintel config ignore-dir`）、
   `--mermaid`（改为 `--format mermaid`）、`query path --kind`（改为
   `--format calls`）；`design-q23x.md`/`docs/design-q247.md` 已归档删除
   → 全部改指 `docs/field_trace.md §77/§78/§88`。
4. **数字/默认值类断言逐个对代码**：`sequence --code` 默认 depth 1（非 3）、
   `query er` 的 500 边降级只发生在 wiki 渲染（CLI 不截断）、
   `DefaultRelationHops` write=0（旧注释"默认 4"）、orchestrator
   分批 `BatchSize=20000`（包注释旧写 1000）、MCP 工具 30 个（旧写 20）、
   MCP 注释 `pkgCacheFormat` 缺 v5、`relationsAlgoVersion` 注释缺 q209/q210、
   模块页区块从"六区块"扩到职责/入口/核心符号/模块间调用/相关表/数据流/
   包间图/流程时序、`vtRender` 三格式（旧写四种）、usage 里 `wiki`
   漏 `--init/--seq-depth`、`domains` 已改为可选（`wiki.yaml` 缺 domains
   走纯自动模式）。

纪律沉淀：**拆文件时把 doc comment 一起搬**（新文件函数必须有注释），
搬完 grep 原文件的注释块；pre-commit 只拦行数，不拦"注释与实现脱节"，
所以交付前仍需人工/脚本过一遍。验收：`scripts/verify.sh --quick` 全绿
（13 包），gofmt 无新增未格式化文件（原有 5 个历史文件未动）。

补充（同批次，2026-10-21）：`seq.depth` 全局配置项此前**只在代码里读**
（`loadSeqDepth`），模板 `internal/cli/config_example.yaml` 没写 → 用户无法
从 `codeintel config default` 发现。补进模板（注释说明"只作用于 wiki 流程页，
`query sequence --code` 用自己的 `--depth`"），顺手修 `config merge` 的插入
位置：新键曾落在**下一个顶层键的前导注释**之下（新增 `seq.depth` 后
`# S4：plantuml.jar` 的注释变成 depth 的说明）——`insertBlock` 现回退越过
属于下一个键的注释块，插到父块末尾。测试：`TestConfigMergeNestedScalarPlacement`
（位置 + YAML 层级 + 解析值）、`TestConfigMergeNoDuplicateComments`（幂等）。
`config merge` 仍是**按缩进扫描文本**而非解析结构：稀疏旧配置（缺整个
`ai:`/`seq:` 父块）合并后顶层块可能交错，已记入 runbook #25。

## §? todo10：流程证据与代码级时序语义（2026-10-21）

用户交付一批 9 项任务（todo10）；先按设计树访谈对齐后分批实施（每项一个
提交）。本轮（批 ①/②）覆盖 1、9、2、3、4、8；5/6/7（业务条件约束、异步
因果、副作用摘要）留批 ③ 单独访谈判据。

### 1. reindex 的 `--adapter-timeout` 校验前置

根因：`cmdReindex` 用 `fs.Duration(...)` **注册但不取值**（注释写着"透传
给 init"），而它自己先 `sqlite.Open` → 可能 `RebuildDerivedSchema`（重置
派生图表）再调 `cmdInit`——`--adapter-timeout 0s` 会先动库才发现参数非法。
修法：抽 `parseReindexArgs`（flagset 默认值 0 = 未指定，用 `fs.Visit` 区分
"显式传 0"与"没传"；显式 ≤0 → error），`cmdReindex` 解析后**立即**返回
exit 2，早于 `filepath.Abs`/`Open`；合法值经 `initArgs` 追加规范化写法
`--adapter-timeout=<v>` 透传 init（不依赖原始形式二次解析）。
测试：`TestParseReindexArgsAdapterTimeout`（0/负/合法/未传）、
`TestReindexInvalidAdapterTimeoutTouchesNothing`（库文件 sha256 不变、
无 `.codeintel` 新建、exit 2）。

### 9. 代码级时序的阶段计时（`CODEINTEL_SEQ_TIMING`）

需求：能定位 `query sequence --code` 的耗时阶段与展开规模，且**不得把主动
终止报告为成功**。

- 阶段口径（互不重叠，递归展开也不重复计）：`resolve`（只查库解析符号）/
  `read`（读源码 + 语法解析，`seqTimingAcc.read` 累加）/ `walk`（AST 遍历
  + 调用点定位 + 接口/字段具体化 + 子函数递归 = 墙钟 - read）/ `render`
  （cli 侧 mermaid/plantuml/写文件；**JSON 输出记 0**——编码即输出自指）。
- 展开规模 `nodes`（`countSeqNodes`，含分支/else/循环）+ `depth` +
  `stop`（`none|depth|canceled`；depth 截断 = 有可解析调用点但层级不够）。
- 取消：`CodeSequenceRequest.Ctx`，`codeSeqForSymbol`/`walkStmts` 每语句
  检查；取消 → `ErrSeqCanceled`，cli 打印错误并 **exit 1**（不报告成功）。
- 通道：结构化日志（`logger.Info("seq timing")` + Debug 渲染耗时）；
  `CODEINTEL_SEQ_TIMING=1` 时 stderr 打 `[seq] resolve=… read=… walk=…
  render=… total=… nodes=… depth=… stop=…`；JSON 的 `meta.timing` **只在
  开关开启时**出现（默认输出与体积不变，只新增 `meta.seq_version`）。
- 测试：`TestCodeSequenceTimingStages`（depth 1/2/3 同字段、规模单调、
  depth 截断 vs 自然结束）、`TestCodeSequenceCanceledStopsQuickly`、
  `TestCountSeqNodes`、`TestQuerySequenceCodeTimingDiagnostics`（开关开/
  关的 JSON 与 stderr）。
- 明确不做（需求里写明需采样确认后另列任务）：缓存/按需加载/预算控制。

### 2. 代码级时序的执行语义与返回语义（P0）

`walkStmt` 原本把 `defer`/`go` 当普通调用（`DeferStmt`/`GoStmt` 直接
`callNode`），`return` 只在不含调用时才有节点（含调用时被调用节点吸收）。

- **执行语义**：`CodeSeqNode.Exec = sync|defer|async`。defer/go **位置保持
  在声明处**（位置是事实），执行时机用 Exec 表达；渲染：文本前缀
  `defer `/`go `，mermaid 用 `-)` 异步箭头 + `Note ... 并发启动（完成顺序
  未知）`，且**不画返回线**（没有同步完成语义）。
- **返回语义**：return 一律输出独立节点 `Kind:"return"`，字段
  `Values`（表达式文本，按书写顺序）/`Slots`（具名结果名，否则 `#i`）/
  `Terminates:true`；返回表达式内的调用先求值（`InReturn:true`）再输出
  return 节点；`walkStmts` 见到 `Terminates` 即停止剩余语句——返回后的
  语句不属于该路径。文本渲染 `return resp, nil   [slots: resp, err]`
  （槽与值文本重复时不重复标注）。
- **焦点（part 3）**：`--focus <字段路径|return>`（可逗号分隔/重复）。
  字段目标的判据**复用 SSA 摘要**：本函数 `GetFunctionFields` 的
  direct_write/indirect_write 行 + 被调者命中 `GetFieldWriters` 名单 +
  赋值语句左侧文本兜底（`s.status = …`）；条件是依据，子树有命中即保留；
  非焦点模式输出与之前完全一致（不新增 assign 步骤）。无命中时**不输出
  空图**：保留全量并在 `meta.focus.applied=false` 标记。
- 测试：`TestCodeSequenceDeferGoSemantics`（按行断言 exec，不靠 Label——
  `unlock()` 与 `defer unlock()` 同名）、`TestCodeSequenceReturnNodeAlways`
  （调用 + return 节点 / 求值顺序 / 返回后语句不在路径）、
  `TestCodeSequenceResultSlots`（具名结果映射）、`TestCodeSequenceFocusField/
  Return/Miss`、`TestSequenceCodeMermaidDeferGoSemantics`（`-)` + Note +
  不画返回线）、`TestSequenceCodeTextSemantics`、`TestSequenceCodeFocusFlag`。
  CLI 测试夹具踩坑：节点 `LineStart` 必须与源码行号一致（填错会定位到
  相邻函数，输出的是另一个函数体的时序）。

### 3. 展开终点诊断 + 节点证据（P0，todo10-3）

原状：`codeSeqForSymbol` 有 7 处 `return nil`（visited/无 file_path/读源码
失败/解析失败/符号缺失/定位失败/…），全部塌缩成"时序不可用"一句话——
分不清"分析停止"与"业务流程结束"。

- **终点代码**（节点级 `stop.code`）：`no_calls`（本函数无可展开的内部调用
  = 业务流程结束）/ `depth`（上限）/ `stop_pkg`（配置停止包）/ `cycle`
  （防环）/ `unresolved`（调用点未在索引——外部库或覆盖缺失）/
  `index_gap`（节点无 file_path：虚拟/生成符号）/ `source_missing`（源码
  读不到）/ `func_not_found`（行号处无函数声明）/ `parse_error`。
  子函数体的终点会**上提**到它的调用节点（"为什么这个调用后面没有东西"）。
- **证据**（节点级 `evidence`）：`source`（call_edge/ast/iface/
  field_dataflow/localvar/grpc_impl）、`call_file`+`call_line`（调用点）、
  `symbol_id`+`file`+`line`（被调符号）、`confidence`（复用 calls 边）、
  `candidates`+`reason`+`ambiguous`（接口派发）。
- **接口多候选不静默**：调用点映射改用**原始 calls 边**（此前
  `CalleesConcrete` 先把接口调用替换成第一个实现，选择过程不可见）；现在
  由 walk 层经 implements 边生成候选集合，`ambiguous=true` +
  `reason=first-of-N`；渲染层文本加 `? `前缀 + 诊断清单，mermaid 标签 `? `
  （回归：`action_seq_dataflow_impltype_test` / `action_seq_param_test` 的
  断言从 Type=实现 改为 Type=声明接口 + ImplType=实现——语义更准确）。
- **meta 聚合**：`meta.diagnostics` 按 code 计数（分析停止可整体看到）；
  根不可用时返回 `*SeqDiagError{Code,Target,Detail}`，cli 映射为可操作
  提示（索引缺失 → 先 update/reindex）。
- 测试：`action_seq_diag_test.go`（5 类终点 + depth/stop_pkg + 错误可操作
  + 证据可定位）、`action_seq_diag_iface_test.go`（多候选 ambiguous）、
  `query_sequence_code_diag_test.go`（文本诊断节 / mermaid Note / JSON
  字段 / 错误提示）。
- 踩坑：测试夹具的 `LineStart` 与调用边 `line_num` 必须与源码逐行对齐，
  否则时序按行号对齐会落到相邻函数（本次两处夹具都因此先红后修）。

### 4. ext-chain 精确 RPC 方法续接 + 跨仓解析（P0，todo10-4）

原状：`grpcServerMethods` 返回该服务**全部方法**，`extChain` 全部续接——
调 `Submit` 会把 `Cancel` 的下游一并挂上；仓库固定用起始 `repoAbs`，没有
注册表解析，也没有"为什么没续接"的说明。

- **精确方法匹配**：按 RPC 方法名匹配服务端实现（先比 proto 名，再比 Go
  方法名——`GrpcHandlerGoMethod` 从 handler 反推），只续接同名方法；
  最关键的**数据前提**：`chainGrpcHTTP` 原来丢弃了 grpc_call 边的
  `metadata.method`（AST 早就写了），现已带上，否则无法精确匹配。
- **跨仓解析**：`ExtChainRequest` 新增 `CandidateRepos`（cli 从全局注册表
  取已构建仓库）与 `Open`（打开目标仓库只读视图的回调——action 不依赖
  注册表/DB 打开细节）；起始仓库优先，其次候选仓库；递归切换到目标仓库
  视图，节点输出 `repo`、`target_repo`、`target_method`、`match_reason`。
- **诊断**（复用 `SeqStop{Code,Detail}`）：`method_not_found`（附该服务已
  实现的方法清单，便于发现名字不同）、`repo_unavailable`（区分"只有调用侧
  节点"与"完全没实现"）、`cycle`、`depth`；调点未记录方法名时明确说明
  "无法精确续接"而不是继续猜。
- **已知数据限制**（重要）：`edges` 的 `UNIQUE(source,target,kind)` 会把
  "同一调用方 → 同一服务的不同方法" 的 grpc_call 边合并成一条（target 是
  服务节点），因此同函数调两个方法时索引只剩一个方法名。测试夹具因此用
  不同调用方验证两个方向；真正的多方法支持需要让 grpc_call 边的 target
  按方法区分（改 schema 语义，另立任务）。
- 测试：`action_ext_chain_test.go`（精确匹配/Run 只挂 sms、CancelJob 只挂
  mail、跨仓 target_repo 与递归视图）、`action_ext_chain_diag_test.go`
  （方法缺失清单、无实现仓库、循环）、cli 端到端（树状输出含
  `服务名.方法`，JSON 含 server/http）。

### 8. 箭头证据身份 + 四类脱敏夹具（todo10-8）

- **证据身份**：`SeqEvidence` 增 `query`（可复现命令
  `codeintel query sequence <t> --code --depth N`）与 `verdict`
  （`direct` = 索引边且置信度 ≥0.8；`corroborated` = 源码/值流补证；
  `unverified` = 多候选歧义或证据缺失）。所有箭头统一经
  `finishSeqEvidence` 收尾（避免各具体化分支各写一份）。
- **图形与结构化同身份**：mermaid 每条消息前输出
  `%% evidence P0->P1 @ main.go:6 id=symbol:… verdict=direct`
  （注释不参与渲染，但文件可审计）；文本模式 `--evidence` 追加"箭头证据"
  清单（位置/来源/verdict/ID/置信度/候选数/可复现命令）。CLI 测试断言两侧
  出现同一个 canonical ID。
- **四类中性夹具**（`internal/action/testdata/todo10/`，fixture 只读复制到
  临时目录再索引）：
  1. `wrap_status`：默认状态（`DefaultState`）→ 包装函数改写 → 最终返回
     （`return out`）——默认状态来源与最终状态在树上可区分（嵌套
     `return "pending"` vs 顶层 `return out`）；`--focus Resp.State` 剔除
     无关 `audit`。
  2. `cross_entry_async`：人工审核入口 + 定时任务入口，共享状态字段与
     待审集合（供 todo10-6 的因果判据使用）。
  3. `dual_advance`：同一节点人工推进 / 内部审核自动推进并存（验证"不推断
     固定操作次数"）。
  4. `partial_write`：主写入成功后追踪记录失败（部分成功）+ 错误被后续
     赋值覆盖的可疑形态（供 todo10-7 使用）。
- **脱敏门禁**（测试固化）：模块名必须 `example.com/fx/<name>`；源码不得
  含 `github.com/`、`gitee.com/`、`gitlab.`、`go2o`、`ixre`、`gof/`、
  `mch_`、`pay_`、`merchant`、`http(s)://`、`internal.` 等私有/线上特征；
  源码必须能被 `go/parser` 解析。
- 测试：`TestTodo10FixturesSanitized`、`TestWrapStatusFixtureSemantics`、
  `TestArrowEvidenceIdentity`（证据四要素齐全 + verdict 合法）、
  `TestSequenceCodeEvidenceIdentity`（mermaid `%% evidence` 与 `--evidence`
  清单同一身份）。夹具 2/3/4 的行为断言已在批 ③ 落地：`TestAsyncFieldLink` /
  `TestAsyncDualAdvance`（todo10-6）与 `TestEffectsPartialWrite` /
  `TestEffectsErrorOverwrite`（todo10-7）；夹具索引器（`todo10_index_test.go`）
  额外产字段读写摘要，供 --focus 与因果判据复用。

### 5. 场景条件约束路径（P1，todo10-5）

- **输入**：`--scene k=v`（可重复/逗号分隔）。作用面：`query sequence`
  （分支裁剪，见下）与 `query effects`（只保留场景涉及的字段写入）；**已知
  限制**：`query path` 接受该参数但本轮不做裁剪——path 是图 BFS，行上没有
  可静态判定的条件表达式，裁剪只能靠猜测（宁可保留候选）。
- **静态判据**（用户确认不做完整值流求解）：只识别
  `field == "lit"` / `field != "lit"`（含 `"lit" == field`、外层括号、
  一层 `!`）；`field` 末段与场景键大小写不敏感匹配（`req.Region`、
  `o.Region`、`region` 都命中 `region`）。
- **判定**：场景值 == 字面量 → `taken`；否则 `excluded`；无对应键 →
  `unknown`（**保留候选**）。排除的分支**保留节点但剔除内容**（用户能看到
  "此处被场景排除"及依据 `scene:region=CN`），else 分支按条件取反处理。
- **一层条件传播**：调用点实参是字符串字面量时随展开传入被调函数
  （`callArgLits` 按位置 → `paramLiteralArgs` 按形参名对齐），使其
  `if param == "lit"` 判定为 `taken`（`reason=scene-arg:region=CN`）；
  跨多层不追（`unknown:no-scene-key`）——不做新的 SSA 值流分析。
- **输出**：节点 `scene{status,key,field,literal,expected,reason}`；根
  `meta.scene{taken,excluded,unknown}`；文本标注 `[scene:taken …]` + 汇总行
  （明说"未命中分支保留原样，静态推断不是线上事实"）；mermaid `Note`。
- 测试：`action_scene_test.go`（CN/US 两场景的 taken/excluded、无场景全
  unknown、排除分支无内容、meta 统计、实参字面量传播 vs 动态实参不判定）、
  `query_sequence_code_scene_test.go`（文本/JSON/mermaid 三通道 + 未指定不标注）。
- 踩坑：`req` 按值传递 → 场景计数必须用指针（同 `seqTimingAcc`），否则
  meta 统计恒为 0。

### 6. 异步生命周期关联 + 因果证据（P1，todo10-6）

- **入口**：`query async <入口符号|表> [--json]`（新命令；`cli` 只渲染）。
- **节点**：seed + 候选入口 = 同字段作用域（`pkg.Type` 近似"表"）读写者
  ∪ seed 调用链上的函数；角色按符号名启发式判定（`consumer`→
  consume/listener/subscribe；`cron`→cron/timer/tick/sweep/schedule/job；
  `audit`→audit/review/check/verify；`human`→approve/manual/human/confirm；
  `auto`→auto/system/advance/apply），命中词写进 `role_rule`；
  无特征词 → `other` + `verdict=unverified`（不猜）。
- **因果判据**（三条任一 → `corroborated`）：
  (a) `field:<F>` 一方写、另一方读/写同名字段（注：值流可达性未逐跳验证，
  故为 corroborated 而非 direct）；(b) `call_chain` 两者都在 seed 的
  `chainSymbols` 链上（**必须双方都在**——seed 自身也在链里，写成 `||`
  会把 seed 与任意节点的对全判成 call_chain，本轮踩过）；(c)
  `id_field:<col>` 同名 ID 类字段（`*_id`/`*Id`/`_no`/`_code`）。
- **"仅同表不算因果"**：只共享作用域（字段前缀相同或同包）→
  `shared_scope_only` + **`verdict=unverified`**，输出里显式写
  "不构成因果证据"，既不隐藏也不结论化。
- 不推断固定操作次数（只给证据与角色，不给"调用 N 次"这类结论）。
- 测试：`action_async_test.go`（cross_entry_async：Approve↔Sweep 的
  `field:…State`；dual_advance：调用链证据 vs 仅同作用域 unverified；
  partial_write：至少一条可核验证据）、`query_async_test.go`（文本角色/
  证据、"不构成因果"标注、JSON 契约）。
- 踩坑：`ResolveSymbol` 对 `...:Commit` 会因 `Commit`/`CommitOverwrite`
  两个匹配而报歧义 → 测试用 canonical ID。

### 7. 按路径输出副作用与返回结果（P1，todo10-7）

`codeintel query effects <函数> [--depth N] [--json]`（新命令，action 出结构化
结果、cli 只渲染）：

- **db_writes**：SSA 摘要的 `direct_write`/`indirect_write`（`--depth` 展开
  被调者）→ 字段名按 snake_case 归一到**表列索引**（`GetAllTableColumns`：
  `table.column`）得到"表.列"；无映射时 `table/column` 空 + `verdict=unverified`
  + `reason=no_table_mapping`（不猜表名）。每条带 `evidence{source,verdict,reason,query}`。
- **remote_writes**：`grpc_call`/`http_call` 出站边（含被调者，按 `--depth`），
  输出 kind/service/method/path/行号 + 边置信度。
- **tx_scope**：AST 扫 `Begin/BeginTx/Commit/Rollback/Transaction/Tx` →
  `begin_commit`（corroborated）或 `tx_wrapper`（unverified，回调边界未展开）；
  `covers_writes` 只陈述"写点是否落在 [Begin, Commit) 内"——**不推断**
  "错误返回 = 全部写入回滚"。
- **result**：`return` 表达式文本 + 行号 + 错误变量（`err`/`*Err`/`e`）+
  `suspicious`（错误变量被再次赋 nil、或返回 nil 而此前赋过错误 → 可疑形态，
  verdict 降为 `unverified` 并标 `file:line`）。
- `--scene` 复用 todo10-5：只保留场景键命中的字段写入（不推断值）。
- 测试：`action_effects_test.go`（partial_write：写入+证据分级、部分成功返回
  错误、无事务不推断回滚、`CommitSwallow` 的错误覆盖可疑点）、
  `query_effects_test.go`（四组小节/证据标注/事务只陈述事实/`--depth 2` 含
  被调出站/JSON 契约）。
- 夹具补充：`partial_write` 加 `Ledger.State` 写入（表列映射素材）与
  `CommitSwallow`（错误被覆盖 → 返回 nil 的可疑形态）。

## §? todo11：关系身份 / 路径级副作用 / 异步因果 / 场景值流（2026-10-25）

用户交付 4 项（todo11），按访谈顺序 **1 → 4 → 3 → 2** 实施（先修数据身份，
后续三项都依赖逐方法/逐路径的准确输入）。

### 1. 同一调用方的不同 RPC 方法不再合并（P0）

根因：`grpc_call` 边以**服务节点**为目标（`symbol:go:<pkg>:svc.<Svc>`），而
`edges UNIQUE(source_ref,target_ref,kind)`——同一函数调同一服务的 Submit 与
Cancel 落到同一身份，后写者覆盖 metadata，方法只剩一份。

- **做法**：edges 增加 `edge_key TEXT NOT NULL DEFAULT ''`，唯一键改为
  `UNIQUE(source_ref, target_ref, kind, edge_key)`；`grpc_call` 的 `edge_key`
  = RPC 方法名（服务节点与所有服务级查询不变）。`domain.Fact` 增 `Key`
  （`json:"key"`）——只在需要关系身份的读取路径上带出（`GetFactsByKinds`
  走新的 `scanFactsKeyed`，8 列含 count），避免给全部热路径加列。
- **消费者**：`chainGrpcHTTP` 的 `Method` 改从 `Fact.Key` 取（`metadata.method`
  留作旧库回退）；ext-chain 因此天然逐方法续接；`external-interfaces` 等按
  metadata 分组的消费方也随每条边独立而正确。
- **重建契约**：`verifySchema` 期望列加 `edge_key` → 旧库打开即报错，提示
  "grpc_call 需要按 RPC 方法区分身份（edge_key），旧库的方法元数据已丢失、
  **无法还原**——必须 reindex（保留 relation_rules/qa_history）"。
- **缓存/增量**：AST 改发射后 `ast.SourceHash()` 变化 → `analyzerVersionHash`
  变化 → 包缓存失效 + 增量走全量（Q181 既有机制，无需另加版本号）。
- 测试：`repo_edge_key_test.go`（两方法各自一条边、同身份重复写入只累加
  count、旧库缺列报错并给 reindex+无法还原提示）、
  `adapter_grpc_edgekey_test.go`（源码 → 两条边 Key=Submit/Cancel）、
  `action_ext_chain_identity_test.go`（同调用方两方法各自续接到对应实现，
  Submit 只挂 sms、Cancel 只挂 mail）。

### 4. 副作用细化为路径级摘要（P1，todo11-4）

`query effects` 增 `paths[]`（`{id, conditions[], writes[], remote_writes, tx,
result, reachable, notes[]}`）；函数级 `db_writes/remote_writes/tx/result`
保留为兼容视图。

- **路径枚举**（AST，非 sequence 树）：用"待续路径"模型——每步对每条待续
  路径展开，分支两侧各复制一条，`return` 直接落为终态并**终止该路径**（其
  后语句不进这条路径）；列表走完仍待续的在顶层收尾。上限 24 条（超出停并
  在 notes 说明）。循环体按"0..N 次"处理（区间覆盖 + notes），`defer` 标注
  "函数退出时执行"，`switch/select` 暂不细化为独立路径（notes 明示）。
- **写入归属**：路径写点用**AST 观察**（`x.F = …` 的 selector 赋值）——不能
  用 SSA 摘要行号：`function_field_summary` 的 `(function, access, field)`
  唯一键会把同字段多行写坍缩成一条（本轮踩坑：Route 两个分支写同一字段，
  摘要只剩一行 → 路径归属全错）。AST 写点再经表列索引映射 `table.column`
  （无映射 → `unverified + no_table_mapping`）。
- **场景语义改正**：`--scene` 不再按"字段名命中场景键"过滤写入（todo10-7 的
  近似，已被本项取代），改为**路径可达性**——被场景排除的分支路径
  `reachable=false` + `notes` 写排除依据（`scene:region=CN`），写点仍保留在
  该路径上（它是该分支的事实，只是不可达）。
- **early return 验收**：`Validate` 失败路径写点 0 条；主写入失败路径只含
  `State`（不含后续 `TraceID`）；部分成功路径两个写点 + 返回表达式来自
  `Trace(...)`——三条路径互斥、各自 return。
- 测试：`action_effects_paths_test.go`（三路径区分/提前返回不含后续写入/
  部分成功返回来源/场景可达性 + 不过滤写入）、`query_effects_test.go`
  （文本"执行路径"节 + JSON `paths/reachable/conditions`）。

### 3. 异步关联的身份与因果验证（P1，todo11-3）

原先 `field:`（共享字段读写）、`id_field:`（同名标识）、`call_chain`（双方都在
seed 展开集合）都被当作 corroborated——需求指出这三样都**不能证明具体异步因果**。

- **证据分级**：`links[].evidence_kind` = `call_path` / `value_origin` /
  `field_shared` / `name_only` / `shared_scope_only`。只有 `call_path` 与
  `value_origin` 是 `corroborated`；其余一律 `unverified`（启发式候选仍输出，
  但明示"不构成因果"）。
- **可达性收紧**：`call_chain` → `call_path`，判据改为**真实 BFS 可达**
  （`calls` 边邻接表 + 按起点缓存），不再是"双方都在 seed 的展开集合里"——
  同一入口下互斥的两个分支（`if/else` 各调一个）不再被判成可达。
- **身份传递验证**：`value_origin` 用 `summary_origins` 的值来源指纹
  （`callee@call_line` 排序拼接）比对——两函数对同一标识字段的指纹一致 →
  corroborated；**都非空但不同 → `name_only` + 明确"同名标识但值来源不同，
  不构成同一生命周期"**；来源未知 → `name_only`（启发式）。
  `AllSummaries()` 不带 origins，故按候选函数逐个 `GetFunctionFields` 取
  （节点上限 20，成本可控）。
- 判据顺序：`call_path` → 身份字段（*_id/*Id/_no/_code，值来源）→ 其他字段
  共享（field_shared）→ 仅同作用域（shared_scope_only）。
- 测试：`action_async_identity_test.go`（同名不同源 → name_only/unverified；
  来源指纹一致 → value_origin/corroborated；同入口互斥分支不判 call_path）、
  原有 async 测试改为启发式口径、CLI 文本显示 `[verdict · evidence_kind]`。
- 踩坑：`SaveBatchStats` 的 origins 走**显式参数**（`summaries[].Origins` 不落库），
  夹具必须用第 4 个参数写 origins。

### 2. 场景条件的值流传播与实现选择（P1，todo11-2）

原先 `--scene` 只有"字面量分支 + 一层实参字面量"。

- **值流传播（有界）**：`resolveSceneArgLiterals` 解析调用点每个实参 →
  `resolveLiteralExpr`：① 同**当前函数体**的字面量赋值（`region := "CN"`）
  ② 当前函数形参 → 本次调用**入站实参**（`incomingArgs`，按形参位置）。
  串起来即"变量链 + 两层传参"（`Dispatch{region := "CN"} → RouteFrom(region)
  → Route(region)` 的最内层分支仍 `taken`，`reason=scene-arg:region=CN`）。
  深度上限 2（`maxSceneFlowDepth`），非字面量即 `unknown`（不猜）。
- **两个"扫全文件"的坑（本轮实测）**：`paramIndex`/`localAssignLiteral` 最初
  在**整个文件**里找同名变量/形参 → 把别的函数的 `region := "CN"` 串进来，
  导致"实参来自请求字段"和"变量名相似但不同源"两种情形被误判 `taken`。
  改为限定 `req.curBody`（当前函数体）与 `req.curParams`（当前形参表）后，
  这两种情形正确落到 `unknown`——**不做字段名相似推断**（用户要求）。
  中途还试过"向上找任意调用者"的解析（`GetCallers`）——同样会串分支，已删。
- **实现选择**：`sceneImplChoice` 在同函数内找被调接口变量 `d` 的具体赋值
  （`d = &ImplCN{}` / `NewImpl()`），若赋值被场景守卫的 `if` 覆盖且场景命中
  → 选中该实现，`evidence.reason=scene-guard:<k=v>`、`ambiguous=false`；
  否则保留**候选集合** + `ambiguous=true`（不静默把第一个当结论）。该分支
  先于 localvar/receiver 数据流执行（否则数据流会先挑第一个赋值，忽略场景）。
- 测试：`action_scene_flow_test.go`（两层传参 taken、请求字段 unknown、
  相似变量名不推断、场景守卫选中 ImplCN 且无场景保留候选 ambiguous）。

## §? todo12：目标筛选 / 资源生命周期 / 到达定义 / 异步范围（2026-10-29）

用户交付 17 项任务（todo12）；本轮完成 13 项、部分完成 2 项（#8 写点 kind、
#13 构建失败明细），保留 4 项（#6 跨入口值身份、#10 value-trace 常量、
#16 多服务 RPC 识别、#17 查询成本）与部分子项。逐项状态/测试名/缺口见
[`docs/todo12-checklist.md`](todo12-checklist.md)。

关键实现（每项一个 commit）：

- **effects 目标筛选 + 路径预算**（#1/#7）：`--target-field` 按
  `pkg.Type.Field` 身份解析（同名不同结构体不混用），`--target-return`
  名字/#槽归一化且不重编号；路径与函数级汇总同步筛选，被调写入按调用行
  归属；`analysis.status=partial` 覆盖预算/嵌套/循环/switch/未知类型，
  `--path-budget` 可提高预算。
- **ext-chain 目标库所有权**（#2）：`resolveRemoteMethod` 不再 defer 关闭
  被选中的目标 DB——`closeFn` 交给调用方在递归结束后 `release`；读取失败
  给 `query_failed` + partial，合法无下游保持 Stop=nil。
- **场景到达定义**（#3/#4）：`reachingLiteralAt` 做作用域感知的前向抽象
  解释（定义顺序/无条件覆盖/条件合流/遮蔽/循环保守），有定义但无法证明
  唯一值时传播 `sceneArgUnknown`（不回退 `--scene` 键）；实现选择按到达
  定义 + 守卫极性（else/else-if/后续覆盖），无场景保持候选+ambiguous。
- **异步范围**（#5）：候选只取字段身份精确相同/同结构体类型/ID 列同源/
  调用链；预算 200 + 稳定排序，`candidates_truncated`/`no_related_links`
  诊断；nodes/links 共用同一集合。
- **焦点依赖闭包 + Mermaid 赋值**（#9/#11）：焦点按返回值/字段值的到达
  定义闭合初始化、条件改写、必要调用；mermaid 用 `Note over` 渲染 assign，
  与文本/JSON 共用节点切片；不存在焦点报错、合法无写入正常返回。
- **具名返回槽**（#12）：`resultNamesOf` 逐名展开（修复同组两名都取第一个
  名字），裸 return 按声明顺序填槽。
- **诊断完整性**（#13）：未解析调用点标 `unresolved`；原分析诊断在投影前
  固定，另加 `focus_projection`/`scene_projection`；`meta.coverage` 透传
  build status/SHA/降级统计并给 `index_degraded`。
- **证据重放**（#14）：`evidence.query` 含 repo/canonical ID/depth/focus/
  scene + POSIX quoting，`evidence.request` 快照含 `index_sha`；非模块目录
  bash/zsh 实跑与进程内结果归一化一致。
- **workspace 归属恢复**（#15）：clean 默认保留台账元数据（`--forget` 才
  注销），init 重建读回 workspace/worktree；workspace init 对已有目录按
  git worktree 元数据认领（不猜目录名），不匹配明确失败。
- **effects 被调写入 + 错误来源**（#8）：路径写点带 `origin`；if/switch
  初始化语句纳入路径；`error_sources` 判定 returned/swallowed/stale/
  overwritten/wrapped；未映射调用点进 `path_callee_unresolved` → partial。
- **后续增量**：
  - #10 value-trace：phi_operand 不再跳过常量；literal 节点按类型+值去重，
    行号由 phi 变量名反查（条件随行标注）；`analysis.status/stop` 区分
    无流与深度截断；字段名锚点给明确契约错误（commit 7f263ec）。
  - #6 跨入口身份：`chains[]` 逐跳 write→persistence/queue→read→filter，
    边界未建模 → `persistence_boundary_unverified` + identity_partial；
    入口注册证据（calls 来源名）判 cron/consumer，名称启发式降为 unverified
    （commit b674184）。
  - #16 gRPC：按接收者类型识别客户端（DI/字段/外部生成代码），同名方法不
    跨服务；多模块替身集成验证（commit 06181b1）。
  - #13-R3：包/类型检查覆盖写入 build_metadata，类型错误 → degraded；
    查询携带 coverage + typecheck_errors（commit f711f43）。
  - #8-R2：写点 kind（field_assign/field_write/db_write/callee_write）+
    commit_scope；取消按列名近似冒充数据库写（commit 407174d）。
  - #9-R2：焦点依赖按类型身份匹配；未知类型 partial + 诊断；修正
    typeFromValue 把单参调用当类型转换的误判（commit 50e03a2）。
  - #17（部分）：`query sequence --timeout` 取消/失败退出；value-trace
    elapsed_ms；大仓基准与细分计数器保留（commit b58724d）。

## §? todo13：调用语义完整性 / 查询身份与预算（2026-11-01）

逐项状态与证据见 [`todo13-checklist.md`](todo13-checklist.md)；要点：

- **场景值失效**：取址/别名传入调用使旧字面量失效（`call-may-write`），
  两分支保留 + scene partial；两层传参来源为正行号；depth 上限不保留确定值。
- **接口实现未消歧**：Mermaid 参与者标“实现未消歧”，图内列完整候选；
  JSON/文本/图同一身份；指定场景仍唯一选择。
- **async 范围**：无字段摘要 seed 只取调用/值身份（正向 callee + 反向
  caller；可直接被调者摘要推导），2000 无关类型大反例输出 1266B。
- **effects**：return 表达式内调用写点入路径（writes 0/1/2）；错误来源按
  赋值/构造/末槽分析（改名不变）；预算诊断带 24/24、停止位置、前沿=1、
  额外终态 unknown。
- **焦点/值流**：`--focus return` 沿别名保留被调写入、排除无关实例；
  未知回调写入 `call_unknown`，value-trace 输出 partial + 文件:行号。
- **调用分级/降级**：`external_target` / `unknown_implementation` /
  `index_gap` / `no_calls` 分开；失败包明细（error_packages）与
  `target_coverage`、`sql_degraded` 随查询携带。
- **证据身份**：结构化 argv + CLI/分析器版本 + 索引 build_id/SHA + 配置
  hash；`--verify-evidence` 比对（同 SHA 重建报构建身份变化；配置差异）。
  真实二进制在非模块目录 sh/zsh 重放空格/括号/#1/--out。
- **workspace/proto**：ext-chain 默认限定同一 workspace（--all-repos 显式
  扩展）；既有 worktree 可由 git 元数据认领；同名服务按完整服务 ID 消歧，
  多候选报 `service_identity_ambiguous`。
- **预算/缓存**：sequence 阶段计数（sym/sql/sig/dispatch/cache）与
  value-trace `--timeout`（QueryContext 真取消）、结果缓存按 build_id 失效；
  固定 9018 节点夹具 sequence 13.5–16ms×3、value-trace 冷 173ms/暖命中。
- **仍待办**：任务 6 持久化/消息边界到「同一记录」的静态证明；任务 17
  并发分布/资源峰值采样（见 checklist 未完成项）。

## §? todo14：同记录身份 / 错误汇总 / 可执行 argv / 查询统计（2026-11-01）

逐项证据见 [`todo14-checklist.md`](todo14-checklist.md)。

- **持久化/消息边界**：仅当「记录键字面量 K + 同一主题字面量 T + 读取侧
  同 K 过滤」齐备时，链升级 corroborated/identity_partial=false，逐跳带
  写/发/收/过滤位置与键；键不一致 → `boundary_key_mismatch`，互斥分支
  多键 → `boundary_key_ambiguous`，无边界 → unverified + 写入侧位置。
- **错误汇总**：错误变量按名字/类型/错误构造识别，`failure` 与 `err`
  的路径/汇总/目标筛选结论一致（swallowed + suspicious 覆盖行 + unverified）。
- **结构化 argv**：`meta.evidence.argv` 为可直接 execve 的原始参数；展示
  命令单独 shell quoting；非模块目录直接执行 argv[1:] 验证。
- **查询统计/取消**：value-trace 分阶段真实计数（SQL/符号/条件/派发）、
  覆盖口径、逐行 ctx 检查；缓存容量 128 FIFO、build_id 失效；固定大仓
  矩阵/并发/停止延迟/VmHWM 实测见 `build_perf.md`。

## §? todo15：边界实际值身份 / 缓存 A/B / 大仓矩阵与峰值（2026-11-01）

逐项证据见 [`todo15-checklist.md`](todo15-checklist.md)。

- **边界证明收紧**：实际 Send 实参键（字段→同实例/直接/变量字面量）与载荷
  实例一致；读取侧只认 Receive 返回键参与的 `==/!=`，读取必须位于对应
  分支（`==` then / `!=` else）。`!=` 读取 → `boundary_condition_mismatch`
  并排除路径；发送 JOB-99/过滤 JOB-42 → mismatch 且显示实际 99；无关变量/
  无关调用常量/同字段不同实例/多发送均不升级。
- **缓存 A/B**：固定索引 n=6，cache-off sql12/sym6/miss6 vs
  cache-on sql7/sym1/hit5（wall 7.2ms→1.4ms），结果规模一致。
- **大仓矩阵/资源**：2212 节点/1706 边夹具覆盖 depth1/2、接口实现、未知
  回调、少结果/异常 value-trace 冷暖与 4×2 并发；`/usr/bin/time -v` 峰值
  27MB；5ms 预算在 SQL 后取消（sql_queries=2，delay≈7ms）。

## §? todo16：接收侧值/实例身份 + 采样能力/独立取消（2026-11-01）

逐项证据见 [`todo16-checklist.md`](todo16-checklist.md)。

- 接收侧：读取实例必须回到 Receive 载荷（别名允许，`other := Job{}` 排除）；
  过滤键用**当前到达定义**（重赋值/遮蔽不再算 Receive 键）；比较只认接收键/
  载荷字段，无关同名字段不算；不同 Receive 结果不混用。
- API 身份：变量→类型；生产/消费必须同包 + 同接收者类型（Bus）才可能
  corroborated；BusA/BusB 或类型未知 → unverified + API 身份缺口。
- 资源采样：探测 GNU `time -v` → BSD `time -l`，不支持明确 unavailable；
  查询失败单独报错；取消验收拆为独立测试（5ms 预算 SQL 后取消，
  `sql_queries=2`、delay≈7ms）。

## §? todo17：载荷覆盖到达定义 / 实际 API 目标与配置绑定（2026-11-01）

逐项证据见 [`todo17-checklist.md`](todo17-checklist.md)。

- 读取 `payload.Field` 时要求 payload 的**到达定义**仍是选中 Receive 返回槽；
  `job = Job{}` 后报告覆盖定义/Receive/读取三处行号，boundary/chain 不升级。
- API 身份改用调用边 canonical 目标（完整包/类型），同类型仅候选；再核对
  发送/接收实例绑定：同一实例声明或同一非空配置字面量才 corroborated；
  不同配置 → mismatch（显示两端配置与位置）；未知绑定 → unverified。
- 正例（未改写载荷、别名、同配置不同实例）保留四跳证据与 `identity_partial=false`。

## §? todo18：调用位置的系统绑定矩阵（2026-11-01）

逐项证据见 [`todo18-checklist.md`](todo18-checklist.md)。

- `resolveBindingAt` 以**调用位置**取绑定：最新实例定义（局部重赋值/包级声明）
  + 调用前字段覆盖（字面量更新签名；条件/未知修改降级）。
- 反例矩阵：直接 `receiver.System="b"`、`receiver=&Bus{...}`、别名修改、
  条件分支修改、未解析调用传递 → 均不 corroborated（mismatch/unverified +
  identity_partial），诊断定位初始化/覆盖/调用行；调用后修改不倒推。
- 正例：未改写配置、同配置不同实例保持四跳 corroborated；实际 API canonical
  目标与 binding_source 保留。

## §? todo19：调用时绑定矩阵 / workspace 构建元数据 / PlantUML 产物（2026-11-01）

逐项证据见 [`todo19-checklist.md`](todo19-checklist.md)。

- 绑定：调用后重赋值不倒推；条件分支重赋值 → unknown；别名按实例位置 id
  区分旧实例/新实例；调用接收者方法（Configure）视为未知修改 → unverified。
- workspace：认领保留 BuildID/LastBuiltAt/构建 HeadCommit；未构建仍空、
  HEAD 变化仍过期；两个真实 worktree 的 ext-chain 认领前后均续接。
- PlantUML：`%% diag/evidence` → `' ...` 且多行压平；真实 JAR 输出 PNG 魔数
  + `.puml` sidecar + `-checkonly` 通过；PNG 失败写 `.puml` 文本回退、非零退出。

## §105 P1-02/P1-04/P1-05：全扫投影缓存 + SSA 重复构建缓存 + 注册表 schema 事实源（2026-10-26）

三项待办（`docs/self-analysis.md` 原 P1-02/04/05）一次交付，各自带
回归、实测与验收证据。口径统一：本机 8 vCPU / 3GB，go2o 121,331 节点 /
137,111 边，Go 1.27.0；A/B 用同一仓库、同一库、冷/暖缓存分开记录。

### P1-02 全扫类查询的 build_id 投影缓存

`internal/infrastructure/sqlite/edge_projection.go`（缓存基建）+
`edge_projection_views.go`（各视图加载器，SQL 与过滤条件与原实现逐字一致）。

- 语义：键 = build_id（**缓存原始行**，派生逻辑仍在消费者里 → 边语义
  变化必然伴随重建）；无 build_metadata 不缓存（裸库/测试语义不变）；
  并发首次访问共享一次加载（`ready` channel）；失败/超行数上限不缓存；
  行数上限 `maxCachedProjectionRows = 200_000`（canonical ID 行 ≈ 60–100MB/视图）
- 接入 3 处：`GetImplementsEdges`（repo_chain）、`GetAllCalls`（repo_flows）、
  repo_unused 的 calls/引用/var-init 边 + 两种函数清单口径。
  **返回切片/map 只读共享**（调用方不得修改元素）——已核对全部调用方只读
- `rg_bfs` 的 `loadRelationGraph` **经核查不接入**：派生结果已有
  relationGraph 缓存（键 build_id + relationsAlgoVersion），常态每构建
  只加载一次；再缓存一份原始行（7.5M 边级别上百 MB）纯增常驻内存。
  超大图走 SQL 路径（relations_graph.go），不加载内存图

实测（go2o，进程内 5 次调用，`go test -bench`，基线 = HEAD worktree 同代码）：

| 消费者 | 改造前 | 投影缓存命中 | 倍数 |
|---|---:|---:|---:|
| GetAllCalls | 17.45 ms | 0.112 ms | 156× |
| GetImplementsEdges | 585 µs | 95.5 µs | 6.1× |
| GetUncalledFunctions | 97.9 ms | 1.80 ms | 54× |
| GetIsolatedChains | 104.0 ms | 10.4 ms | 10× |

端到端（单进程一次性命令，含进程启动/开库）：`query unused --json` 377→347ms
（−8%）；`wiki --diagram mermaid` 222.7→216.1s（−3%，但 wiki 由时序/渲染主导）。
**结论口径**：投影缓存的主要收益在"同一进程内反复查询"（serve/MCP/
一次命令内的多报告），一次性 CLI 受磁盘 I/O 主导，不能拿 in-process
倍数当端到端收益。

回归：`edge_projection_test.go`（命中/失效/无 build_metadata 不缓存/
超限不缓存/并发单次加载/kind 集顺序复用/implements Unimplemented 过滤/
unused 两入口共用视图/结果稳定）。

### P1-04 SSA 重复构建缓存 + 节点属性序列化

- `instancePath`（按值）、`recoverVarName`（按值）：extractor 内 memo
  （每函数一个 extractor、单 goroutine；结果只依赖函数内 idents/
  assignTargets 与构建级缓存）——`path_cache_test.go` 对 fixture 内**每个**
  SSA 值断言"缓存结果 == 未缓存递归实现"，并验证命中不新增条目
- `allocTypeShort`：构建级 `funcSnapshot` 缓存（RWMutex 双检；空串不缓存；
  快照缺失回退纯函数）。微基准 22.0 ns/8B/1 alloc → 8.6 ns/0B/0 alloc（2.5×）
- `marshalProps` → `marshalPropsJSON`（repo_props.go）：空/nil 属性返回共享
  `"{}"`；非空走池化 bytes.Buffer + json.Encoder（裁掉 Encode 的 '\n'），
  输出与 json.Marshal **逐字节相等**（形态矩阵含 HTML 转义/多字节/数值/
  嵌套）。微基准 950 ns/584B/13 allocs → 892 ns/376B/12 allocs；空属性
  87 ns/16B/2 → 2.7 ns/0B/0。**不做内容缓存**：节点属性逐节点构造，最终
  库只有约 13% 与已有属性重复（等值节点已由 node_batch 跳过），按内容
  判定等值本身要先编码，收益低于成本

A/B（go2o 暖缓存，两次交错各 2 轮，`CODEINTEL_MEM_PROFILE`）：

| 指标 | HEAD | 本改动 |
|---|---:|---:|
| total_alloc | 1347 / 1345 MB | 1333 / 1343 MB |
| mallocs | 19.73M / 19.80M | 19.63M / 19.77M |
| num_gc | 52 / 46 | 48 / 47 |
| wall | 7.76 / 10.13 s | 8.46 / 7.96 s |

CPU profile（go2o 冷/暖构建同口径）：`instancePath` 0.45% → 采样中消失、
`recoverVarName` 0.30% → 消失、`marshalProps` 2.08% → `marshalPropsJSON` 1.65%。
**收益是分配量（−0.5% 量级）与热函数占比，不是 wall time**——wall 在本机被
换页/GC 噪声主导（同一二进制两次可差 2.4s）。

确定性/保真：`scripts/detcheck.sh go2o 1` 冷1/冷2/暖3 四类产物全等
（节点 121331、边 137111、摘要 21158、来源 3445）。

### P1-05 全局注册表 schema 作为仓库外事实源

`sqlite.RegistryTableSchemas(dir)`（读 `~/.codeintel/codeintel.db` 的
sqlite_master，库不存在返回空且**不创建文件**）+ `cli.globalSchemaDDLs()`
并入 `wikiSchemas`；合并语义 **仓库内 DDL 优先**（同名表不被覆盖）。

验收（本仓库 wiki 实渲染）：`repos` 表 10 列全部有类型与默认值——
`path TEXT`、`go_mod_count INTEGER 0`、`is_worktree INTEGER 0`、
`registered_at TEXT` 等（改造前 wiki 里这 10 列类型为空）。

### 本轮的坑（已固化到 AGENTS.md / runbook）

1. **"投影缓存"必须先数第二次加载**：`rg_bfs` 的派生图缓存已覆盖常态，
   投影只增加常驻内存——先核查"缓存是否已有等价层"，再动手
2. **in-process 微基准 ≠ 端到端收益**：一次性 CLI 由开库/磁盘 I/O 主导
   （go2o `query unused` 只 −8%），报告必须分开给数字
3. **改完代码忘 rebuild 导致"改动没生效"**：P1-02 首轮验证跑的是旧二进制
   （AGENTS.md 老坑复发一次，重 build 后数字才对）
4. **`make it` 不带 GOPATH/bin**：CLI 子进程找不到 scip-go → init 失败，
   看似"集成测试红"。已修 Makefile（与 `make test` 同款 PATH 注入），
   并记入 runbook #26

## §106 todo20：PlantUML 默认 headless / 重复调用点身份 / 大图裁切提示（2026-11-02）

### todo20-8 默认 Java 启动模式

- `plantumlRender` 固定加 `-Djava.awt.headless=true`（不看调用方
  `JAVA_TOOL_OPTIONS`）——命令行场景不做 AWT GUI 初始化；macOS/Java 26
  默认路径 30s 超时被杀的问题在标准 headless 下 <2s 完成。`plantumlJavaArgs`
  抽成纯函数，单测锁定 headless/tmpdir/-tpng/-pipe 参数
- 超时错误改为明确的“plantuml 渲染超时（预算 30s，java 进程已终止）”，
  不再只报 `signal: killed`（预算仍 30s，不靠延长掩盖启动模式问题）
- 验收：集成测试显式 `unset JAVA_TOOL_OPTIONS` → init → CLI 两个图变体
  （depth=1 / depth=2+focus+scene）真实 JAR 成功、PNG 魔数、`.puml` 保留
  分支/返回/诊断注释、`java -headless -checkonly` 通过（`TestTodo20PlantumlDefaultHeadless`）

### todo20-9 重复调用点目标身份

- 根因：calls 边按 `(source,target,kind,edge_key)` 合并，同函数重复调用同一
  目标只有**首个**位置的 `pos/line_num` metadata → 后续调用点按位置查不到边，
  被误判 unresolved（夹具 100 次 Step 实测 99 个 unresolved）
- 修法：`seqTargets` 额外保存本函数目标集合（按符号短名索引）；位置未命中时
  `matchAggregated` 用 **调用名 + 包路径/函数-方法类别** 过滤，唯一候选才回退
  （同名多目标仍 unresolved，不猜）。证据 `source=call_edge`、
  `reason=index-call-edge-aggregated`、`verdict=corroborated`（位置→目标是汇总
  边推断，不是该位置的直接 metadata）；纯 AST 且无目标 ID 的调用改判 `unverified`
- `--focus return` 下回退调用仍须命中调用点依赖行才展开（否则被调者内部字段
  写入会把无关实例的调用误算命中——`TestSeqFocusReturnAliasWrites` 锁定）
- 回归：`action_seq_repeat_test.go`（同层连续/分支/循环后调用/递归按路径防环）、
  `query_sequence_repeat_test.go`（CLI JSON 两位置+depth/展开）+
  `TestTodo20RepeatedCallSequence`（真实 init → CLI depth1/depth2 + Mermaid 诊断）
- depth=1 两处均 `depth`（不再 unresolved）；depth=2 两处都展开
  `return "pending"`；递归在**当前路径**命中 `cycle`（访问过的目标不残留）

### todo20-10 大图尺寸上限提示

- 渲染成功 ≠ 完整图：读 PNG IHDR 宽高，任一维达到 `PLANTUML_LIMIT_SIZE`
  （默认 4096）→ stderr 警告“可能被裁切 + 实际上限”，并给可执行出口
  （`PLANTUML_LIMIT_SIZE=16384` 重跑 / `java -jar … -tsvg` 完整矢量图）；
  显式放大上限后仍触顶照样提示（不是把 4096 换成另一个常数）
- 验收：同一 `.puml` 对照 PNG/SVG——默认 PNG 高=4096 且有提示；放大上限后
  PNG 高度与 SVG 自然高度 ±20px、SVG/`.puml` 含全部 100 次 Step 与最后
  `return "done"`（`TestTodo20PlantumlSizeLimitWarning`）；小图/失败出口仍由
  `TestTodo20PlantumlDefaultHeadless`、`TestPlantumlPngFailureDoesNotWriteTextToPng` 覆盖

## §107 待办 P1-01 / P1-07…P1-13 收口（2026-10-27）

用户指定完成 P1-01 与 P1-07…P1-13 共 8 项（此前全部卡在"需大仓 profile /
需外部环境"）。本轮按"先量后改"逐项落地：能改的有实测收益，判据不足的
**只留数据与触发条件**，不为了"完成"而制造无收益改动。

**测量环境**（go2o，127 个包 / 12.1 万节点 / 13.7 万边；8 核 / 3GB、
GOGC=40、workers=8、同一份源码副本 `.tmp/perf-go2o`，`.codeintel` 可复现）：

| 口径 | 冷构建 | 暖构建（包缓存 + SCIP 缓存全命中） |
|---|---|---|
| wall | 6.25s（同机重复 6.28–6.85s） | 6.77s（6.28–6.85s，噪声内） |
| Max RSS（`time -v`，含 scip-go 子进程） | 741MB | 772MB |
| 峰值 live（`CODEINTEL_MEM_PROFILE`） | 386MB | 363MB |
| TotalAlloc / mallocs / NumGC | 1337MB / 19.67M / 47 | 1242MB / 19.52M / 48 |
| `scip index` 阶段 | 2.53s | **47ms（缓存命中）** |
| flush（写库）p50 / p95 / max | 460ms / 704ms / 704ms（10 批） | 同量级 |

### P1-12 增量 SCIP 按变更包索引（已实现，A/B 等价）

- 现状：`update` 只 Load 变更包，但 SCIP 适配器**忽略** `pkgs` 参数 → 每次
  增量都全量跑 scip-go（go2o：2.8s 与 10 万级 document 解码发射）。
- 改法：`scip.Adapter.SetPackagePatterns`（orchestrator 在
  `IncrementalBuild` 注入）把变更包 pattern 追加为 scip-go 的位置参数；
  **只传变更包**——补 Load 的 dispatch 包只服务 SSA，库里它们的 SCIP 产物
  没被删除（第一版把合并后的 65 个包全传过去，收益缩水）。
- A/B（同一份源码副本，只改一个文件，A 用 patterns / B 用
  `CODEINTEL_SCIP_PATTERNS=off` 强制全量）：`scip index` **1.18s vs
  2.80s**；两轮 update 后节点/边（含 metadata）/摘要/摘要来源逐项比较
  **diff = 0**（121331 / 137110 / 21158 / 3445）。
- 单测：`TestIndexArgs`（参数顺序）、`TestIncrementalSCIPPatternsOnlyChangedPackages`
  （只注入变更包；Load 侧仍并入 dispatch 包）。

### P1-08 全量构建的 SCIP 产物内容缓存（已实现，保真度已验证）

- 测量推翻了原设想"暖构建慢在 SSA 建图"：暖构建 SSA 侧
  `ssaBuild 0.18s + funcSnapshot 0.21s + dispatchRegs 0.02s + finishIndex
  0.59s ≈ 1.0s`，而 `scip index` 2.5s、写库 ~4s 才是大头。SSA 侧"少建图"
  受制于别名/全局 init/派发需要全程序 SSA（`codeintel-gc-investigation.md`
  §7 已评估），故**不动**。
- 改法：`scip/artifact_cache.go`——按原发射顺序缓存节点/边（分块 gob +
  结束标记），键 = 分析范围内容指纹（与 SSA 包缓存**同一口径**，含模块与
  依赖包源码 hash）+ scip-go 版本 + 模块目录集合 + `scipCacheFormat`。
  命中直接重放，跳过子进程与 protobuf 解码；增量构建（patterns 非空）与
  键不符/截断/缺结束标记一律不走缓存。
- 验收：`scip index` **2.53s → 47ms**；`detcheck` 冷1/冷2/暖（暖=缓存
  命中）四类产物**全等**；缓存损坏/键/版本/结束标记矩阵测试
  （`artifact_cache_test.go`）全部拒绝。
- 边界（写进代码注释）：内容指纹覆盖已加载包（含依赖）源码；本地
  `replace` 依赖源码变化同样会让键变（与包缓存同源）。

### P1-13 写库流水线（已量化，不改架构）

- 新增 `flushLatency`（最近秩 p50/p95/max）+ 构建结束日志：go2o 10 批，
  **p50 460ms / p95 704ms / max 704ms**——p95/p50 ≈ 1.5，没有"少数长尾批"
  的证据；每批成本均匀（2 万节点或边/批 ≈ 20µs/行）。
- 写库分配的 pprof（`BenchmarkSaveBatchInsert` 2000 节点 + 6000 边）：
  `database/sql.driverArgsConnLocked` 占 36%（驱动内部逐行 args 转换）、
  `resultFromStatement` 50%（端点解析查询）。**试过复用 `[]any` 参数切片：
  allocs/op 172266 → 172267（零变化）→ 按纪律回滚**（"批量/复用一定更快"
  同属要先量的直觉）。
- 结论与 §104 一致：单写者串行不是当前瓶颈的证据链更完整了（p95 无长尾、
  成本在驱动与索引维护），两阶段导入/分片写库仍**不启动**。

### P1-07 内存与 GC（已测量，改动无收益 → 不做）

- 新增 `func data` 观测（构建结束一次，O(函数数)）：go2o
  `funcs=8184, calls=3491, arg_paths=25212, arg_names=6006,
  direct=22188, indirect=23`——调用记录总量 ~3.5k 条（估算 1–2MB），
  相对峰值 live 386MB <0.5%。
- 结论：**"裁剪无匹配写的调用记录"没有收益**（且 fixpoint 前无法判定
  → 有正确性风险）；`a.fd` 在 `emitSummaries` 后已释放
  （`adapter_finish.go` 既有逻辑）。暖缓存的字符串共享同理（P1-04 已做
  typeString 缓存，剩余为 gob 解码内置分配）。

### P1-10 `emitValue` 分配（已按行归因，改动不成立）

行级 alloc 归因（`pprof -list`）：`emitValue` flat 27MB / TotalAlloc 1159MB
（2.3%），其中 props map 10MB、`instancePath` 8.5MB（P1-04 已按值缓存）、
`slots` 2MB、`CodeEntity` 1.5MB。剩余分配来自 `CodeEntity.Properties
map[string]any` 这一数据模型本身——要再降就得改领域模型（属性改类型化
结构），收益 ~0.5% 分配、风险遍及查询/JSON 契约，**不成立**。

### P1-11 摘要/index 整数化（部分完成：删 2 个前缀冗余索引）

- `dbdiag --size`（go2o 114.3MB）：`idx_summary_func_access` 2.5MB 与
  `idx_summary_origins_func` 0.4MB 分别是
  `UNIQUE(function_id,access_kind,field_path)` /
  `UNIQUE(function_id,access_kind,field_path,call_line,callee_id)` 的**最左
  前缀**——冗余。Open 时幂等 DROP（`dropRedundantSummaryIndexes`，与 Q254
  Stage 1 同纪律，不递增 SchemaVersion），DDL 同步删除、bulk load 清单同步。
- 验收：库 114.3MB → **111.4MB（−2.9MB/−2.5%）**；`EXPLAIN QUERY PLAN`
  复核摘要查询仍走 UNIQUE 覆盖索引（`TestDropRedundantSummaryIndexes` 锁死）；
  `detcheck` 全等。
- **仍未做**：`function_field_summary.function_id` / `summary_origins.
  function_id` 改整数代理键（约 12.8MB + 2.4MB，占 13%）与
  `idx_nodes_func_id`（9.9MB，8.7%）。后者有更省的替代（用 `id` 前缀范围
  扫替代 json_extract 索引），但需要"所有带 func_id 的节点 ID 都是
  `funcID#…`"的构造不变量 + 8 处查询改写，本轮未动；两条路都需按
  `reindex` 全量重建验证。触发条件：大仓 DB 体量成为瓶颈（生产 13GB
  库的 summary 段占比明显高于 go2o）。

### P1-09 构建期内存线复测（已完成）

- gob 分配未回退：冷 1337MB TotalAlloc / 19.67M mallocs / NumGC 47 /
  pause 17.3ms；暖 1242MB / 19.52M / 48 / 12.6ms——与 §13 的 1449MB 基线
  相比继续下降（期间无格式变更）。SSA 剩余热点仍是 `go/types` 记录
  （recordTypeAndValue 37MB live）与 protobuf 解码，属外部包。
- 结论：内存线无回退，无新增热点。

### P1-01 运行时配置 / 动态别名的边界（已实现：定位到表达式与行号）

- 判定等级**不变**：运行时来源仍 unverified，字面量配置的既有
  corroborated/mismatch 行为不变（新增回归锁定）。
- 新能力（`action_async_config_source.go` / `action_async_dynamic_alias.go`）：
  - 配置字段值分类：`cfg.KafkaAddr`（运行时配置字段）、`os.Getenv("X")`
    （环境变量）、`reflect.*`（反射）、`v.(*T)`（接口类型断言）、
    其他运行时调用/表达式；
  - 非字面量字段不再被丢弃：签名保留 `Addr=~cfg.KafkaAddr`，未知原因写成
    "配置值在运行时确定：Addr=运行时配置字段 cfg.KafkaAddr（L12）"；
  - 工厂初始化（`b := NewBus(cfg.Addr)`）把实参来源一并指出；
  - `bindingText` 把定位后的原因带给 Producer/ConsumerBinding 与 Detail。
- 验收：`TestRuntimeBindingSourcesLocated`（5 种形态都含来源+行号）、
  `TestRuntimeBindingVerdictStaysUnverified`、`TestLiteralBindingStillCorroborated`、
  `TestLiteralBindingMismatchStillDetected`、`TestEmptyLiteralBindingUnchanged`。
- 仍未闭合（保持 unverified，属能力边界而非遗漏）：地址/主题在**运行时**
  由配置文件或环境注入时，"是否同一系统"无法静态证明；本轮的作用是让
  缺口可定位、可复核。

### 本轮顺手修的坑

1. **`detcheck` 的假红**：节点内容归一化用 `split("|", 6)` 从左切，而
   properties 里的签名可能含 `|`（类型并集）→ 列错位 → go2o 报 8 条"内容
   差异"（HEAD 同样复现）。改为 `rsplit`（JSON 是最后一列）后确定性四类
   全等。**门槛脚本的分隔符必须假设"内容里可能有分隔符"**。
2. **pattern 集合的口径**：`update` 的 Load patterns（变更包 ∪ dispatch 包）
   与 SCIP 需要的 patterns（仅变更包）不是一回事，先深拷贝再合并
   （`clonePkgPatterns`），否则 scip-go 扫描面被放大 65/127。
3. **"完成"不等于"改代码"**：P1-07/P1-10/P1-13 用数据证明改动无收益
   （或收益 <1% 而风险跨层）后**明确写下触发条件**，比塞一个无收益的
   优化更难也更符合本项目纪律。

## §108 待办 P1-03：cli → action 迁移收尾（审计 + 查询侧组合下沉，2026-11-03）

P1-03 原文只写"~100 文件按 R89 模式"，与 R98 的结论（"已基本完成；
运维/配置/服务/AI 问答命令保留 cli"）口径冲突。本轮**先做审计**再动手：
逐个 cli 非测试文件按"是否仍承担查询/分析/聚合/流程编排"分类，发现查询侧
早已薄壳，真实残留是三类——①组合逻辑仍在 cli（导致 MCP/HTTP 拿不到同一
能力）②历史重复实现（死代码）③cli 自带裸 SQL。已修这三类，其余按审计
结论保留或列为待确认。

### 1. 符号派发候选组合下沉 action（MCP 契约兑现）

- 现象：`query symbol` 的 `candidates[]` 是 **cli 自拼**的（cli 里 `if
  n.Kind == interface { acts.DispatchCandidates(...) }` + 自己读 metadata），
  而 MCP `symbol` 工具描述写着"含动态派发候选"却一个都没返回；
  `docs/json-contract.md` 也只对 CLI 成立。
- 修法：`action.SymbolDetail` 增加 `Dispatch []DispatchCandidate`
  （`Impl/Method/Origin/Confidence/RegisterSite/RegisterFile`），只有接口
  类型才查 `dispatch_to`（非接口零额外查询）；CLI 与 MCP 都从 `d.Dispatch`
  取数（MCP `SymbolOut.Candidates`，键名与 `query symbol --json` 一致）。
- 验收：`TestSymbolDetailDispatchCandidates`（action，含"非接口为空"）、
  `TestMCPToolSymbolCandidates`（MCP 端真调用）。真实仓库实测
  （本仓库 `action:Reader`）：CLI `--json` 与 MCP `structuredContent` 均
  返回同一批 72 个候选，首项字段逐项相同。

### 2. rule 命令逻辑下沉 action

- 原状：`internal/cli/rule.go` 234 行里含表达式解析（`splitRuleExpr`）、
  规则拆分（表/列）、分类文案；仓储只提供增删查。
- 迁移：`internal/action/action_rule.go`——`ParseRule(from,to)`、
  `ParseRuleExpr(单参旧形态 from..to / 箭头)`、`ParseRuleID`、
  `RuleKindLabel`、哨兵错误 `ErrInvalidRule`；增删查复用 Q226 已有的
  `AddRelationRule/ListRelationRules/RemoveRelationRule` 薄封装（不新造
  第二条路径）。cli 只留参数解析 + 渲染，`parseRepoFlag` 抽到
  `repo_flag.go`（precompute 也用）。
- 行为差异（有意，已核对）：两位置参数形态此前**不做校验**
  （`rule add a.b.c x` 会写出 `a` / `b.c` 的怪规则），现在按
  `ErrInvalidRule` 拒绝并退出 2；`rule list --json` 仍保持紧凑
  `json.Marshal + Println`（`encodeJSON` 会缩进，属输出契约变化，未采用）。
- 验收：`TestAddRuleParsing`（模式/显式/省略目标列 + 4 类非法）、
  `TestAddRuleLegacyExpression`、`TestRuleAddListRemoveRoundTrip`、
  `TestRuleKindLabel`；cli 侧 `TestRuleCLIAddListRemove/Explicit/Invalid`
  原样通过（转发断言）。真实仓库实测：add 模式/显式 → list（文本+JSON）
  → remove 两条；`garbage` 与 `remove abc` 均退出 2。

### 3. cli 裸 SQL 清零 + 删除历史重复实现

- `internal/cli/wiki_arch_enhance.go` 里的 `archSvcPkgs`（`SELECT id FROM
  nodes WHERE kind IN ('grpc_service','http_route')`）自 R100 起就该由
  `action.ArchSvcPkgs` 提供，**cli 侧那份没有任何调用者**（死代码）；
  删除后该文件只剩渲染期层名判定（`archLayerOf`/`archLayerName`）。
  （踩坑：首次整文件删除触发编译错误——同文件还有两个在用函数。）
- `internal/cli/stale.go` 的 `build_metadata` 裸 SQL 查询 →
  `Repo.LatestBuildFreshness()`（返回 commit_sha/timestamp/指纹三元组，
  口径与 `GetLatest` 一致：`timestamp DESC, rowid DESC`）。
- `internal/cli/update_detect.go` 的 `indexCommitSHA`（`database/sql` 直连）
  → `sqlite.LatestCommitSHAFromPath(repoPath)`：**只读打开、不建目录、不做
  schema 迁移/校验**（增量检测要在"尚未建索引/旧库"时也能问，失败即空串
  回退工作区检测）。
- 结果：`grep -E "SELECT|INSERT|UPDATE|DELETE" internal/cli/*.go` 无命中，
  cli 不再自带 SQL。验收：`TestLatestBuildFreshness`、
  `TestLatestCommitSHAFromPath`（含"未建索引返回空且不建 .codeintel"）；
  `scripts/verify.sh --quick` 全绿。

### 4. 审计结论：剩余 cli 文件的处置

| 类别 | 文件 | 结论 |
|---|---|---|
| 查询渲染（`query_*/relations_*/table*/vt_render*/export*`） | 已薄壳：参数解析 + action 调用 + 输出/排序/标记 | 保留（R89 定义） |
| wiki 渲染（`wiki_*`、`plantuml_*`） | 组合 action 结果到 md/html/mermaid | 保留（R89 定义） |
| 运维/构建流程（`init/update/reindex/clean/list/registry/workspace*/worktree`） | 仍在本包编排 orchestrator/sqlite.Registry/文件删除 | **待用户确认**：R98 明确决定保留，与 P1-03 文字冲突；若要迁 action 需新增 Registry/Build 端口 |
| 配置（`config_*`、`ignore_config`） | 读写全局/仓库级 yaml | 待确认（同 R98 保留决定） |
| 服务/AI/子进程（`serve`、`mcp*`、`ask*`、`agent*`） | 进程/传输/AI 子进程 wiring | 保留（基础设施装配） |

### 教训

1. **消费者多于一个时，"组合"就是业务逻辑**：同一份查询 CLI 有、MCP 没有，
   等于契约文件只描述了一半消费者。判断标准：某能力是否被 ≥2 个入口消费。
2. **死代码也可能是"第二条实现路径"**：R100 把 wiki 数据源迁 action 后，
   cli 侧旧实现没人删——它不会报错，只会在下次有人"顺手用"时把裸 SQL
   重新引回来。收口类改动应当把旧路径删除作为验收项。
3. **删除文件前先确认文件里还有别的符号**（本轮 `wiki_arch_enhance.go`
   里同时有 `archLayerOf/archLayerName`，整文件删除直接编译失败）。

## §109 P1-03（续）：构建流程收口——action.Build 成为 CLI/MCP/serve 的唯一实现（2026-11-03）

§108 的审计发现"运维/构建流程仍留 cli"与 P1-03 文字冲突。用户定案：
**只迁构建流程**（其余运维/配置按 R98 保留 cli），理由是这不是风格问题而是
真实分叉：

| 入口 | workers | --adapter-timeout | 工作区指纹 | VACUUM 判定 | 台账登记 |
|---|---|---|---|---|---|
| CLI `init` | ✅ min(NumCPU,8) | ✅ | ✅ | ✅ | registerRepoAfterBuild |
| CLI `update` | ✅ | ✅ | ✅ | ✅ | refreshRepoAfterUpdate |
| CLI `reindex` | ✅（透传 init） | ✅ | ✅ | ✅ | 同 init |
| **MCP `init`**（旧） | ❌ | ❌ | ❌ | ❌ | refreshRepoAfterUpdate（当增量处理） |
| **MCP `update`**（旧） | ❌ | ❌ | ❌ | ❌ | refreshRepoAfterUpdate |
| **serve `/incremental`**（旧） | ❌ | ❌ | ❌ | ❌ | 不登记 |

旧 MCP 全量构建不写 `worktree_fingerprint` → 之后 `query`/MCP 读同一仓库时
把"构建时就已进索引的脏文件"误报过期（Q254b 修过的误报从另一个入口复现）。

### 迁移内容

- `action.Build(ctx, BuildRequest)`（`action_build.go`）：校验目标 →
  变更检测（增量，含 `--base` 基准）→ 打开库 → `--base` 物化 → orchestrator
  装配（workers / 适配器超时 / 工作区指纹 / 进度）→ Full/Incremental →
  VACUUM 判定。返回 `BuildOutcome{Repo, Result, Changed, NoChange,
  NeedsFull, AnalyzerDegraded, BaseMaterialized, BaseDir, Warnings, Vacuum}`。
- `action_build_detect.go`：`DetectChangedGoFiles` / `DirtyGoFiles` /
  `DetectChangedGoFilesSince` / `RepoCommitSHA` / `WorktreeFingerprint` /
  `CurrentDirtyHashes` / `FingerprintDiff` / `FilterIgnoredFiles` 从 cli 迁入
  （原 `update_detect.go` / `update_base.go` 删除）；`indexCommitSHA`
  调用上一轮的 `sqlite.LatestCommitSHAFromPath`。
- `action_ignore.go`：仓库级忽略目录（`codeintel.yaml`）读/归一/写迁入
  （`LoadIgnoreDirs`/`SaveIgnoreDirs`/`NormalizeIgnoreDir`/`IgnoreConfigPath`），
  cli 侧只剩命令解析 + 输出。
- `action.DiscoverRepository` / `ValidateBuildTarget` / `DefaultWorkers` /
  `AnalyzerVersionChanged`：模块发现、目标校验、默认并发、分析器标记判定；
  cli 的 `buildRepo`/`readGoModule`/`resolveRepo` 保留（query/serve/wiki 共用，
  `buildRepo` 成为 action 的薄转发）。
- CLI：`init.go` 271→193 行、`update.go` 212→125 行，只留 flag/头部输出/
  报告渲染/VACUUM 文案/台账登记；`reindex` 仍走 `cmdInit`（参数校验单独保留，
  todo10-1：非法参数先于库操作拒绝）。
- MCP `runBuildTool`：改调 `action.Build`，台账口径与 CLI 一致（全量
  `registerRepoAfterBuild`、增量 `refreshRepoAfterUpdate`），`needs_full_build`
  / `up_to_date` 仍作为工具状态返回。
- serve `POST /incremental`：改调 `action.Build`（获得指纹 + VACUUM 判定）。
- 输出顺序微调：`--base` 的"物化 base 索引: …"从构建前改为构建后打印
  （outcome 才带 `BaseMaterialized`）；进度/报告/错误文案其余逐字不变。
- 顺手修：`staleInfo` 指纹比对按 `ignore_dirs` 过滤脏文件——此前构建期
  过滤、查询期不过滤，配了 `codeintel.yaml` 的仓库一改生成目录就永远"过期"。
- 顺手删：cli 里无调用者的 `ensureGoEnv`。

### 验收

- 单测（action）：`TestBuildRequiresGoModule`、`TestBuildRejectsGoWorkRoot`、
  `TestBuildInvalidAdapterTimeout`、`TestBuildIncrementalRequiresGit`、
  `TestBuildFullThenIncremental`（含"构建前脏文件 → 指纹入库"）、
  `TestBuildGoModChangedNeedsFull`、`TestBuildIgnoresIgnoredDirs`
  （忽略目录内的改动不触发增量）；随迁的检测/指纹 8 个用例；
  cli 侧 `TestStaleInfoIgnoresIgnoredDirs`（新行为）、原有
  `TestCmdUpdateNoChanges/GoModChanged/NoGit/Base`、`TestMCPToolInit/Update`
  原样通过。
- `scripts/verify.sh --quick` 全绿（14 包）。
- 真实仓库（/tmp 临时 module，git 仓库 + 未跟踪脏文件）：CLI `init` →
  `build_metadata.worktree_fingerprint` 79 字节、`query` 无过期提示；
  `update` → 提交后再跑 = "无变更"。
- **MCP 分叉证据**（本轮修复点）：MCP `init` 工具建同一 fixture →
  指纹同样 79 字节、随后 `query symbol` 无 stale 提示（旧实现在此会提示
  "构建记录无工作区指纹"）。

### 教训

1. **同一命令出现两个入口 = 两份实现 = 必分叉**：MCP 那份不是"简化版"，
   它漏掉的是数据正确性（指纹）。迁移的收益要用"行为差异表"证明，
   而不是"分层更好看"。
2. **早返回的 outcome 也要可渲染**：`Build` 在校验失败时返回 `nil, err`，
   而增量分支返回 `out, err`（`NeedsFull`）——cli 必须先判 `out != nil`
   再用字段（本轮 `TestUpdateNoGitRepo` 因 nil 解引用 panic 抓到）。
3. **保留输出顺序要注入 hook，不要让调用方重算**：`update` 需要在构建前
   打印变更清单，而清单在 Build 内部才算出——用 `OnPlan func(*BuildOutcome)`
   回调（与 `PrecomputeRelations` 的 `progressFn` 同款），而不是在 cli 里
   再跑一遍 `DetectChangedGoFiles`（两次检测会因构建期间的 git 变动而不一致）。
4. **迁移测试要连"口径前提"一起搬**：`TestBuildFullThenIncremental` 第一版在
   构建**之后**才写脏文件，却断言指纹非空——指纹记录的是构建时的脏文件，
   正确写法是构建前就制造脏文件（错误假设被测试自己暴露）。

## §110 todo21：增量构建竞态 / 时序查询热点与可取消 SQL（2026-11-03）

用户给的 todo21 分两块：13（`/incremental` 测试同步 + `buildFn` 真实 data race）
与 14（时序查询三处热点：签名查询模糊回退、包清单全库回表、一跳递归 CTE；
外加取消未真正终止 SQL 与预算范围不可观察）。**先复现反例，再修，再对照**。

### 13.1 增量构建互斥测试的同步歧义

- 旧测试结构：先装一个立即返回的 buildFn（`executed <- "ok"` 后返回），再装
  阻塞 buildFn 并**异步** POST（错误与 body 都不处理），然后轮询全局
  `srv.building` 猜"第二轮已开始"。
- 反例（确定性复刻，`执行中应 409，got 202`）：第一轮仍阻塞时异步 POST 被
  409 拒绝（被丢弃）→ 轮询读到的是**第一轮残留的 true** → 第一轮结束复位后
  第三次 POST 实际处于空闲，返回 202。整包 `-count=3` 偶发正是这条；
  单跑该测试 110 次全绿不能否定它（复现依赖整包调度）。
- 修法：同一次 buildFn 进入后发信号并阻塞；同步 POST 断言 202 → 等"已进入"
  信号 → 再 POST 断言 409 → 释放 block。`release` 走 `sync.Once` + defer
  （断言失败也不泄漏 goroutine），并断言 buildFn 只执行 1 次、释放后返回。
  未配置 buildFn 的 404 断言保留。

### 13.2 buildFn 锁外读取的真实 data race

- `SetBuildFunc` 在 `buildMu` 内写 `s.buildFn`；`handleIncremental` 先
  `buildMu.Unlock()` 再 `buildFn := s.buildFn` —— 修复前
  `go test -race ./internal/server -run TestIncrementalConcurrentBuildFuncReplacement`
  稳定报 `WARNING: DATA RACE / Write: (*Server).SetBuildFunc … Previous read:
  (*Server).handleIncremental`（exit=1）。
- 修法：同一临界区内完成「buildFn 非空检查 → building 检查 → 置 building →
  捕获 buildFn 局部变量」，解锁后异步调用**捕获值**（替换不影响已准入请求）。
  404/202/409 契约、构建结束复位、错误日志均不变（不改成同步构建）。

### 14.1 内部 canonical ID 的签名查询必须精确

- 修复前反例（恢复 `ResolveSymbol` 后跑附录 A 回归）：
  `internal canonical ID triggered 2 fuzzy searches`。
- `sigTypesOf` 改用 `a.repo.GetSymbol(domain.CanonicalID(symID))`，缺失/无签名
  返回 ok=false；用户输入 `ResolveSymbol` 的模糊语义不变（不改、不猜相似方法）。
- `CodeSequence` 入口在接触仓储**之前**检查 ctx：预取消返回 `ErrSeqCanceled`
  （`New(nil).CodeSequence` 不碰 nil repo）。
- 回归：`action_seq_sig_lookup_test.go`（附录 A 两条）。

### 14.2 包清单：窄索引计划 + 可取消 + 索引缺失回退

- 真实计划（go2o 库，121,331 nodes / 137,111 edges / 136 packages）：
  旧 `SCAN nodes USING INDEX idx_nodes_name`（97.387ms）→
  `FROM nodes INDEXED BY idx_nodes_file_kind` 后
  `SEARCH nodes USING INDEX idx_nodes_file_kind (file_path>?)` +
  `USE TEMP B-TREE FOR ORDER BY`（11.640ms，5 次最好值；行数同为 136）。
- 谓词/排序/去重逐项不变：`packagesQueryIndexed`/`packagesQueryPlain` 共用
  `packagesWhere`，测试用**同一份常量**做「旧语句输出 vs GetPackagesContext」
  逐项对照（含 `../` `tmp/` `integration/` `examples/` `e2e/` `skills/` 排除项
  与非 package 节点）。
- 显式索引名是硬依赖：全量构建 `BeginBulkLoad` 会 DROP `idx_nodes_file_kind`。
  故查询失败（且非 ctx 取消）时回退到无提示等价语句——旧实现没有这个依赖，
  不能把"构建期间只读"从慢变成报错（`TestPackagesContextFallsBackWithoutIndex`）。
- 端口：`Reader.GetPackagesContext(ctx)`（sqlite 用 `QueryContext` + `defer
  rows.Close()`；`GetPackages()` 保留为 background 兼容入口）；`indexedPkgSet(ctx)`
  返回 error，`CodeSequence` 在入口与包清单返回后各查一次取消，取消返回
  `ErrSeqCanceled`（不把空包集当完整成功）。
- 回归（附录 B 前半）：`TestPackagesContextCancelsConnectionWait`——唯一连接被
  `sql.Conn` 占用时 25ms 内 `context.DeadlineExceeded`，释放后下一次查询成功。
- 计划回归：`repo_packages_plan_test.go`（EXPLAIN QUERY PLAN 锁定不走
  `idx_nodes_name`）。

### 14.3 一跳调用边：直接邻接查询（兼容矩阵）

- 真实测量（go2o，锚点 `…/pkg/interface/service/proto:init`，49 条一跳边）：
  直接 `SELECT DISTINCT … FROM edges_v WHERE source_id=? AND kind='calls' AND
  confidence>=?` **224.6µs**；旧递归 CTE（depth=1）**361.9–367.8ms**（~1600×）。
- `walkEdges` 在 `depth<=1` 走直接查询（callers 按 target_id，callees 按
  source_id），`depth>1` 保持递归；`depth<=0` 仍返回一跳（历史兼容）。
  `GetCallersContext/GetCalleesContext` 走 `QueryContext`；旧方法转 background。
  `codeSeqForSymbol` 用 `GetCalleesContext(req.ctx(), …, 1, MinConfidence=0.8)`。
- 兼容矩阵回归：`repo_walk_compat_test.go` 用**旧递归实现做 golden**，对照
  0/1/2/3 跳、双方向、环、低置信度、implements 非 calls 边、metadata、重复
  事实去重；与既有 `TestCallersCalleesDepthAndConfidence` 互补。
- 输出等价（同源码/索引/参数，HEAD 二进制 vs 本轮二进制）：go2o
  `proto:init --code --depth 2` 的 Mermaid 输出**逐字节相同**；JSON 去掉
  `timing` 与 `analyzer_version` 的 `+dirty` 标记后完全相同（节点数 50 不变，
  没有靠减节点/降深度/隐藏诊断取得加速）。

### 14.4 取消必须终止实际递归 SQL

- 修复前反例：递归 CTE 去掉 `AS MATERIALIZED` → 附录 B
  `TestCalleesContextInterruptsRecursiveSQL` FAIL（5.08s，err=nil）。
  根因：`modernc.org/sqlite` v1.57.0 `stmt.query` 的 `defer interruptOnDone()()`
  在首条结果返回后撤销监听，`rows.Next` 后续 step 不再处于取消窗口。
- 修法：递归体 `AS MATERIALIZED`，重计算压到首条结果之前（SQL 注释写清驱动
  生命周期与撤销条件）。修复后：25ms 预算 → `context.DeadlineExceeded`，
  总耗时 < 1s（实测 0.03s），随后同一单连接 `GetCallees(a,1,.8)` 立即复用。
- 未宣称：其它 Reader 方法、文件系统阻塞的可取消性未覆盖；物化的深递归
  临时存储开销已知但未在大图上量化（显式记为未验范围）。

### 14.5 预算范围可观察（成功与取消都留记录）

- CLI 计时从**创建查询 ctx 之前**开始（含请求配置构造），到 `CodeSequence`
  同步返回；开关 `CODEINTEL_SEQ_TIMING=1` 时stderr 写
  `[seq.query] elapsed=<ms> budget=<label> canceled=true|false`；此前的仓库打开/
  新鲜度检查与之后的渲染都不计入（进程墙钟另测）。
- 实测（fixture `example.com/seqbudget`）：成功 `elapsed=1.394ms budget=2s
  canceled=false`；1ns `elapsed=0.169ms budget=1ns canceled=true`、
  exit=1、stdout 0 字节。
- 默认（开关关闭）stdout/JSON 契约不变；回归见
  `TestQuerySequenceCodeBudgetRecord`。

### 14.6 真实生产路径的小模块回归

- `integration/todo21_sequence_budget_test.go`（teeth: `-tags integration`）：
  写真实 `go.mod`+`flow.go` → 本轮构建的二进制 `init --repo <fixture>` →
  `query sequence Run --code --depth 2 --timeout 2s --json` / `--mermaid` /
  `--timeout 1ns --json`。
- 断言：init 有真实索引产物（nodes/edges 非 0）；JSON 可解码、2 次 `Work`
  调用且证据 `symbol_id` 指向 `example.com/seqbudget:Work`、含 `err != nil`
  分支与 `return 0, err`；Mermaid 头为 `sequenceDiagram`、2 次 `P0->>P1: Work`、
  `alt err != nil`；1ns → 非零退出、stdout 空、stderr 含预算错误与
  `canceled=true`。
- 顺带修 `--mermaid` 别名（此前被未知选项分支静默忽略 → 输出退化成缩进
  文本）：等价于 `--format mermaid`。

### 14.7 大图补充验证（实际规模 + 未验范围）

- 仓库：本机既有 go2o 索引（`/home/schaepher/Codes/go2o`）——
  **121,331 nodes / 137,111 edges / 136 packages**（不是 todo 里的 250 万节点
  仓库；未复刻 61s 场景，明确记为未验范围）。
- 时序（canonical 入口 `…/cmd/go2o:main`，`--code --depth 2 --timeout 2s`）：
  JSON `[seq.query] elapsed=190.662/200.467ms`、节点 50、`stop=depth`、
  `resolve≈186–197ms`（用户输入走模糊搜索，非 14.1 的内部 ID 路径）、
  `read≈0.2–0.7ms`、`walk≈2.9–3.7ms`、进程墙钟 0.24–0.36s、Max RSS 145–152MB；
  Mermaid 同参数 `elapsed≈195–200ms`、墙钟 0.23–0.24s。
- `proto:init --depth 3 --focus return`：`[seq.query] elapsed=22.077ms`
  （resolve 18.0ms / read 2.2ms / walk 1.4ms），节点 3；`--timeout 1ms` →
  `elapsed=1.355ms canceled=true`、exit=1、stdout 0 字节、墙钟 0.02s。
- 包清单与一跳 SQL 见 14.2/14.3（同一 go2o 库）。
- 未验证：250 万节点级仓库的实际大图矩阵、PNG 出口（本轮未改渲染）、
  深递归物化的临时存储峰值。

### 交付矩阵（生产改动 / 回归 / 命令与断言）

| 要求 | 生产改动 | 回归 | 关键断言 |
| --- | --- | --- | --- |
| 13.1 | `server_build_test.go` 重写 | `TestHandleIncremental` | 404/202/409 基于进入信号；buildFn 恰 1 次；失败也释放 |
| 13.2 | `server_handlers.go` 锁内捕获 buildFn | `TestIncrementalConcurrentBuildFuncReplacement` | `-race -count=10` 无 race |
| 14.1 | `action_seq_sig.go` + `action_seq_code.go` 入口取消 | `TestSequenceSignatureLookupIsExact`、`TestSequenceAlreadyCanceledDoesNotQuery` | fuzzy=0；签名正例；预取消不碰仓储 |
| 14.2 | `repo_graph_packages.go`、`action_seq_classify.go`、Reader 端口 | `TestPackagesContextCancelsConnectionWait`、计划/等价/回退三连 | 计划走 `idx_nodes_file_kind`；输出逐项一致；连接等待可取消 |
| 14.3 | `repo_walk.go` 一跳直接查询 + `GetCalleesContext` | `TestCallersCalleesDepthAndConfidence`、`RepoWalkCompat`（2 条） | 0/1/2/3 跳×双方向 golden 一致；HEAD/新二进制 JSON+Mermaid 等价 |
| 14.4 | `AS MATERIALIZED` | `TestCalleesContextInterruptsRecursiveSQL` | DeadlineExceeded、<1s、同连接立即复用 |
| 14.5 | `query_sequence_code.go` 预算记录 + `query_flags.go --mermaid` 别名 | `TestQuerySequenceCodeBudgetRecord` | 成功/取消各一条实测计时；取消 stdout 空 |
| 14.6 | — | `TestTodo21SequenceBudgetRealCLI` | 真实 init→JSON/Mermaid/1ns 全链；退出码/身份/分支 |
| 14.7 | — | 手工实测记录（本节） | go2o 实际规模与阶段数据；未验范围显式列出 |

## §111 todo22：`--format svg` 矢量图出口（PNG 尺寸上限的正解，2026-11-03）

问题来自用户提问："渲染 PNG 会不会超大被截断？能否用 plantuml/mermaid 出
SVG？"——答案：会（PlantUML 默认 `PLANTUML_LIMIT_SIZE=4096`），能（`-tsvg`），
但此前 CLI **没有** SVG 出口，且 `--format plantuml --out x.svg` 会把 PNG
字节写进 `.svg`（exit=0，`file` 才能发现）。

### 实测（本机 java + `/opt/plantuml/plantuml.jar`）

| 场景 | PNG | SVG |
| --- | --- | --- |
| 300 步时序图（自然高 9655px） | 238×4096（底部裁掉） | 239×9655，尾行 `tail-marker-END` 在 y≈9578 |
| `PLANTUML_LIMIT_SIZE=100` | 100×100 | 仍 9655px（**上限只作用于位图**） |
| 140 调用真实 init → `Entry --depth 1` | 4096×4096 + 裁切警告 | 高 9854，含 `Step139` |

### 改动

- `plantuml_render.go`：`plantumlJavaArgsFormat(jar, "png"|"svg")`（`-tpng`/
  `-tsvg`，headless/tmpdir/`-pipe` 一致）；`plantumlRenderSVG`；
  `plantumlSizeWarning` 的出路首选改成 `--format svg`（保留
  `PLANTUML_LIMIT_SIZE` 与手敲 java 的备选）。
- `query_sequence_code.go`：`--format svg` = mermaid → PlantUML → `-tsvg`。
  **失败即失败**（不降级文本、不写假扩展名）；成功时 `--out` 写文件 + 同名
  `.puml` 可编辑源，无 `--out` 打印 SVG 文本（可管道/diff）。
- 输出契约校验放在查询**之前**（不先跑大图分析再失败）：
  `--json` + `--format svg` 互斥；非 svg 模式 `--out *.svg` 报错；svg 模式
  `--out *.png` 报错。
- `query_flags.go`/`query_dispatch.go`：`--mermaid` 别名（todo21）与 svg
  走同一 format 解析；根帮助补 `--format svg` 与裁切说明。

### 回归

- `internal/cli/query_sequence_svg_test.go`：stdout SVG 文本（无 base64/
  mermaid）、`--out` 写 SVG+`.puml`、渲染失败非零退出且不写文件、五组扩展名/
  契约互斥（`plantuml→.svg`/`mermaid→.svg`/`text→.svg`/`svg→.png`/`svg+json`）、
  `plantumlJavaArgsFormat` 用 `-tsvg`、裁切提示指向 `--format svg`。
- `integration/todo22_svg_test.go`（真实 jar）：同一张大图 PNG 触顶
  （高=4096、stderr 含 `尺寸上限 4096` + `--format svg`）vs SVG 完整
  （高>4096、含最后一次调用、`.puml` sidecar、`PLANTUML_LIMIT_SIZE=100` 仍完整）；
  无 `--out` 时 stdout 以 `<svg` 开头。
- 修复前反例（HEAD 二进制）：`--format svg` → 缩进文本 exit=0；
  `--format plantuml --out out.svg` → `out.svg: PNG image data` exit=0。

### 未做（范围外，用户已确认先只做 query sequence）

- `wiki --diagram` 仍嵌 PNG（HTML 的 mermaid 模式由浏览器渲染 SVG）；
- `export graph` 无 SVG（可外部 `dot -Tsvg`）；无内置 mermaid→SVG/PNG
  （可用 `npx @mermaid-js/mermaid-cli`）。

## §112 todo22-14.4-B：递归查询资源基准与峰值采集（2026-10-27）

todo21 §110-14.4 把深递归物化列为"已知但未量化"。本轮交付可重复执行的资源基准
（不是新的性能优化，也不改生产 SQL/索引/schema/超时）：交付记录与原始数据在
`docs/benchmarks/walk-resource/`，逐项验收清单在 `docs/todo22-checklist.md` §A。

### 实现要点

- **SQL 单源**：把 `walkEdges` 里的两句 SQL 抽成 `walkDirectQuery` /
  `walkRecursiveQuery(anchor, walkCol, materialized)`；基准的 `recursive` /
  `materialized` / `direct_one_hop` 三组直接用生产构造器（`repo_walk_compat_test.go`
  的旧递归对照也改用它），语句文本逐字不变。
- **独立子进程**：每次样本用 `<test binary> -test.run=^TestWalkBenchChild$` 拉起，
  环境变量传 DB/N/depth/variant/结果路径；父进程串行跑，每组默认 3 次。
  夹具 N=256/4096 由父进程 `SaveBatchStats` 写入并断言 nodes=N/edges=3N。
- **峰值口径**：`rss_before_bytes`（Query 前 VmRSS）、`max_rss_bytes`
  （`/usr/bin/time -v` 的 Maximum RSS，回退 VmHWM 并标 source）、
  `temp_peak_bytes`（父进程 5ms 采 `/proc/<pid>/fd`，前缀匹配子进程 TMPDIR，
  已 unlink 的 fd 仍能 stat 到大小）。**0 只有在采样点落在查询时间窗
  （子进程上报 query_start/end）时才是有效观测**，否则输出 `unavailable` +
  原因（depth=1/2 的短查询就会命中这一分支）。
- **自动校验**：每组期望边数（3/12/66/282/768 与 3/12/66/282/1146）+ 六列
  归一化摘要（SHA-256）跨变体逐项一致；取消契约（depth=1e6 + 25ms →
  DeadlineExceeded、<1s、同连接复用）在夹具上再验一次。

### 实测（linux/amd64，go1.27.0，modernc sqlite v1.57.0，GOMAXPROCS=8，66 样本）

| N | depth | 期望边 | 原递归中位ms | 物化中位ms | direct 中位ms | 物化/原递归 | 最大RSS rec/mat | RSS比 | 临时峰值 rec/mat |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | --- | --- | --- |
| 256 | 1 | 3 | 0.99 | 1.00 | 0.18 | 1.01x | 13.3/13.4 MiB | 1.01x | unavailable/unavailable |
| 256 | 2 | 12 | 2.75 | 2.67 | – | 0.97x | 13.2/13.2 MiB | 1.00x | unavailable/0 |
| 256 | 8 | 66 | 44.79 | 42.88 | – | 0.96x | 13.5/13.7 MiB | 1.01x | 0/0 |
| 256 | 32 | 282 | 723.45 | 726.03 | – | 1.00x | 15.3/16.7 MiB | 1.09x | 0/0 |
| 256 | 128 | 768 | 12149 | 12264 | – | 1.01x | 27.6/36.9 MiB | 1.33x | 12,054,528/20,709,376 B |
| 4096 | 1 | 3 | 11.80 | 11.63 | 0.21 | 0.99x | 17.3/17.3 MiB | 1.00x | 0/0 |
| 4096 | 2 | 12 | 41.29 | 39.73 | – | 0.96x | 17.3/17.2 MiB | 0.99x | 0/0 |
| 4096 | 8 | 66 | 698.87 | 688.45 | – | 0.99x | 17.8/17.7 MiB | 0.99x | 0/0 |
| 4096 | 32 | 282 | 11534 | 11592 | – | 1.01x | 19.2/20.9 MiB | 1.09x | 0/0 |
| 4096 | 128 | 1146 | 186912 | 188317 | – | 1.01x | 29.5/37.3 MiB | 1.26x | 11,915,264/20,529,152 B |

取消契约：`elapsed=26.2ms`、`DeadlineExceeded=true`、复用后一跳 3 条边。

### 结论与边界

- 物化在本夹具上**不增加耗时**（0.96–1.01x），代价是 RSS 略高
  （depth=128 时 1.26–1.33x）与落盘临时存储（depth=128：12MB/20MB，三次样本
  逐字节一致；depth≤32 全在页缓存，无临时文件）。
- depth=128 在 N=4096 上约 187–188s（结果仅 1146 条边），两种递归实现同样慢
  ——记录事实，不据此改生产实现（用户已定范围）。
- 未复现"250 万节点 61s 延迟"；未 drop OS page cache（无权限），冷/暖只表示
  该库本轮首个查询进程。

## §113 todo22 §6：`SymbolSource`（`query symbol --include-source`，2026-10-27）

### 契约

`query symbol <符号> --include-source [--json]` 在原输出上追加
`source{symbol_id,file,line_start,line_end,text}`；不加参数时输出契约不变；
任何失败 → CLI 非零退出、stdout 为空（不输出部分成功 JSON）。

### 实现

- action `SymbolSource`（`action_symbol_source.go`）：只接受 canonical ID
  （精确 `GetSymbol`，不做模糊名称搜索）→ kind 必须 function/method →
  文件路径安全解析（拒绝绝对路径/`..`/symlink 逃逸）→ 最近 `go.mod` 还原
  包 import path 与 ID 比对（支持嵌套 module）→ `go/parser` 解析 → 按
  **函数名 + receiver 基名**（剥 `*`/`(T)`/`T[P]`/`T[P,Q]`）匹配声明 →
  用 `fset` 的字节 Offset 直接切原文（行号来自 AST，不用索引 `LineStart`）。
- CLI：`--include-source` 解析 + JSON 追加 `source`、文本追加源码块；
  取源码在**任何输出之前**，失败即返回 1。

### 反例矩阵（每条都断言错误关键词 + 不返回部分结果）

非 canonical 输入、ID 不存在、struct（不支持的声明种类）、虚拟节点（无文件）、
缺文件、receiver 不匹配、多重声明、解析失败、`../` 穿越、symlink 逃逸、
包身份与最近 go.mod 不符。正例：`(A).Run` / `(B).Run`（同名不同 receiver 不串线）、
`(Box[T]).Get`（泛型 receiver）、索引行号写成 999 仍按 AST 实际位置输出。

### 真实 CLI 验收

`integration/flowfixture_test.go` 逐字照抄 todo22 §8 的 `example.com/flow` +
`example.com/tx` 夹具（含 4 空格缩进的 `(Store).Insert`），
`integration/todo22_symbol_source_test.go` 真实 `init` 后断言 §6 期望的
`source` 五字段逐字节相同（`flow.go` 15–18 行、原样文本），并断言无参数时
无 `source` 键、struct 节点失败时 exit≠0 且 stdout 空。

## §114 todo22 §2（第一增量）：函数值/闭包/回调执行证明（2026-10-27）

### 语义（用户确认）

函数字面量只建值，**在实际调用处**展开；回调按调用点数据流证明（实参→形参
绑定），证据记录绑定/调用位置与依据；确定不执行的不画；可能执行但证据不足
的保留明确 unknown（未绑定/多值未消歧/逃逸），不展开内部执行。

### 实现

- `action_seq_funcvalue*.go`：`seqValue`（lit/named/unknown/multi）+ `seqEnv`
  （按 `*ast.Object` 身份，父环境=闭包捕获；`mergeBranches` 条件合并、
  `mergePossible` 循环"可能未执行"）、`seqValueOfExpr`（字面量/标识符绑定/
  包选择器按 import 路径/调用结果与复合字面量→明确 unknown）、
  `bindSeqParams`（按位置绑定，未绑定=unknown）、`recordSeqAssign`
  （赋值在调用节点之后记录 → RHS 读旧值）。
- `action_seq_funcvalue_exec.go`：`seqCallFuncValue`（IIFE/闭包变量/回调形参）、
  `seqExpandSingleValue`（字面量内联遍历 = 用字面量所在函数的 calls 边 +
  闭包环境；具名函数走 `codeSeqForSymbol` 并传实参绑定）、
  `seqArgCallNodes`（实参求值顺序，跳过 FuncLit）、`seqFuncArgEscape`。
- `action_seq_walk.go`：`collectCalls` 不穿透 FuncLit；Expr/Assign/Return/
  Send/select Comm 先出实参调用；`DeclStmt` 记录 `var f = func(){}`；
  If 分支环境合并；For/Range 循环"可能未执行"合并。
- `action_seq_targets.go`：抽 `seqTargetsFor`（字面量内联展开要复用**字面量
  所在函数**的调用边——索引把闭包内调用记在外层函数上）+ `seqASTCallTarget`
  （实参位置调用没有 calls 边，按 AST 对象身份/import 路径恢复精确符号；
  外部库不用它冒充可展开目标）。
- 证据：新增 `SeqEvidenceClosure` + 停止码 `func_value_unbound`；闭合证据
  reason 为 `iife`/`callback-binding`/`func-value-var`（+`-literal`/`-named`），
  未消歧 `func-value-multi`，未知 `func-value-unknown`（均 `ambiguous`）。

### 反例矩阵与实测

- 未调用字面量、作为实参传入但未调用的回调 → 零内部调用；
- 调用前覆盖 → 旧值不执行；条件覆盖 → 两候选分别展开 + 整体 ambiguous；
- IIFE 恰一次；实参工厂节点先于外层调用（Go 求值顺序）；
- `Entry → Run → f()` 的 `f()` 证据 `closure`+`callback-binding`，其下展开
  回调内部调用；形参无绑定 → `func_value_unbound` 且无子节点；
- 函数值参数进入未解析调用 → `Stop.Detail` 标注"逃逸"；
- §8 真实夹具：`process(inner)` 在变参/工厂未落地前必须是 ambiguous 多候选，
  `store.Insert` 只作为候选出现（不冒充确定链路）。

验证：`go test ./internal/action -run TestSeqFuncValue`、
`go test -tags integration ./integration -run TestTodo22`、
`scripts/verify.sh --quick`、`make it` 全绿。

### 未做

工厂返回函数 / 条件返回 / 变参+`[]func` 列表与 range 折叠（B.5）——做完
§8 的 `BeforeSecond→BeforeFirst→Store.Insert→AfterFirst→AfterSecond` 才是
确定链路。

## §115 todo22 §2.3/§2.4 + §5：工厂返回、函数列表与折叠、场景常量（2026-10-27）

### 工厂返回（§2.3）

`seqCalleeReturnValues` → `seqValueReturnValues` → `seqReturnValuesOf`：调用结果
按**被调函数的 return 表达式**求值（不按函数名猜返回类型）：

- 被调者是函数值（局部变量/形参/字面量）→ 按其身份解析；具名函数走
  `loadSeqFuncDecl`（canonical ID → 源码 → 名字+receiver 精确匹配）。
- 字面量工厂：用其捕获环境 + 实参绑定构造环境，返回的闭包因此能看到被调函数
  的形参（`First` 返回的闭包捕获 `f`）。
- 多条 return（条件返回）→ 未消歧多候选，证据 `ambiguous` + candidates。

### 函数列表与折叠（§2.4）

- 值：`[]func(){...}`、`append(列表, …)`、变参形参（`…T` 收剩余实参，无实参
  = 确定空列表）、`f(list...)` 摊平；`var l []func()` 是确定空列表。
- range：`seqRangeOverFuncList` 按列表顺序逐项展开，每项绑定元素后再走循环体
  ——`process = wrapper(ctx, process)` 的 RHS 读**迭代开始**的值，赋值对下一次
  迭代生效，两层装饰器因此折叠成嵌套闭包（实测 Before2 → Before1 → 原回调）。
- 预算：元素 >32 / 迭代 >16 / 条件覆盖下多候选列表 → 明确诊断，不截取前几项。

### §5 场景补强（§8 用例前置）

`matchCondSrc` 现在：剥离括号与单参数内建转换（`int32(x)`/`int(x)`/`Source(7)`）、
接受字符串/整数/浮点/字符字面量与**包内常量**（同目录 `.go` 的 const 声明，
值来自真实声明）、数值感知比较（`"7" == 7`）、`&&`/`||` 短路（左侧为假即可
排除分支）与 `!` 取反。跨包常量仍未解析（保持 unknown）。

### 实测（§8 夹具，真实 init → CLI）

- Source=7 → `checks` 4 项：Check1–4 各 1 次、Check5–7 0 次；Source=19 → 7 项各 1 次。
- 装饰器折叠后 `process(inner)` 是未消歧多候选，两条路径分别保留：
  bypass（BeforeFirst→…→AfterFirst，无 Second 前后）与非 bypass
  （BeforeSecond→BeforeFirst→…→AfterFirst→AfterSecond），Insert 证据
  `symbol:go:example.com/flow:(Store).Insert`。
- `MakeFirst` 的 `Setup` 在执行 `Execute` 前恰一次；工厂返回的闭包创建时不执行。

### 顺带修的坑

- `if` 没有 else 且条件**未知**时，"条件为假、什么都不做"必须作为候选值参与
  合并；但场景明确 taken 时不能补（否则会把 7 项列表当成 4/7 多候选）。
- `runCLIOut` 用 `os.Stdout` 管道，树大过管道缓冲（>64KB JSON）时
  `json.Encoder` 写阻塞，表现为"分析卡死"——大输出用例必须用外部进程。

## §116 todo22 §2.1：捕获入口统一 + 绑定元数据 + 方法值（2026-10-27）

### 统一入口

`action_seq_capture.go` 提供 `captureSeqClosureValue` / `captureSeqClosureArgs` /
`captureSeqCallbackLists`（均带显式 `*Actions`），所有取函数值的位置（普通调用、
接口/字段/局部变量具体化、grpc、外部未解析分支、赋值/var 声明、range 元素、
工厂 return、逃逸判定）都只走这三个入口；底层的 `seqValueOfExprDepth` 只被
capture 内部调用，口径不再分叉。方法值在 capture 里兜底解析。

### 绑定元数据

`seqValue` 现在保存：词法文件 + AST（`seqFileCtx`）、包（`pkgPath`）、
receiver（`recvType/recvDecl`）、所在函数（`enclosing`）、**声明对象**
（`declObj`）、**调用上下文**（`bindFile`/`bindLine`）与**条件**（`cond`），
并由 `seqStampBinding` 在赋值/声明时统一盖章。条件一路进到多候选证据
（`candidates: ["... (when cond)", "... (when !(cond))"]`），对应 §2.3
"保留每条返回路径、条件及原回调身份"。

### 覆盖表语义

`seqEnv.lookup` 沿闭包父链区分"没有覆盖"；覆盖为不支持的值时在当前层写入
**明确未知**，不会回退到旧/父绑定（测试：`f = Mutate()` 后旧字面量不再执行）。
同名阴影按 `*ast.Object` 身份隔离（内层 B、外层 A 各执行一次）。

### 方法值

`seqMethodValue`：接收者类型来自同一 `*ast.Object` 的类型数据流
（`&T{}`/`T{}`/构造器返回类型，走现有 `rhsTypes`），再构造
`symbol:go:<pkg>:(T).Method` 并要求索引中真实存在；不做按变量名的全局搜索。

### 顺带修的坑

`callReturnTypes` 在递归构造器场景不递减 depth——`func F() func() { return F() }`
经 `rhsTypes → callReturnTypes → funcReturnTypes → rhsTypes` 无限递归（栈溢出，
`fatal error: stack overflow`）。改为每层递减并由 `seqMaxFactoryDepth` 之外的
depth 预算终止；回归 `TestSeqCaptureRecursiveFactory`。

## §117 todo22 §3.2：接口候选与展开预算（2026-10-27）

- 多实现且**没有消歧证据**时不再"选第一个展开"：节点保留完整候选集合
  （`evidence.candidates`）、`ambiguous=true`、新增停止码
  `iface_ambiguous`，且不写 `ImplType`/`symbol_id`——确定调用序列里不出现
  任何具体实现（对应 §8 "两个同名实现均只作候选"）。
- 新增 `SeqEvidence.CandidateDepth` / `CandidateBudget`：候选上限
  `seqMaxIfaceCandidates=12`，超出截断并写明 `impls>12（已截断为 12，候选
  深度 0=未展开）`；未消歧时为 `impls=N（候选深度 0=未展开）`。
- 已证明单实现（到达定义/scene 守卫）仍照常具体化并展开（depth=1 也保留
  选定实现 ID）。
- 回归：`TestSeqIfaceCandidatesNotExpanded`、`TestSeqIfaceProvenImplExpanded`、
  `TestSeqIfaceCandidateBudgetTruncation`（夹具用真实 AST 行号 + 接口方法
  调用边 pos，与生产索引口径一致）。

### 坑

直接 `go test -tags integration ./integration` 跑真实 init 用例时，子进程
可能找不到 scip-go（`make it` 会注入 `$(go env GOPATH)/bin`）——表现成
"SCIP 符号索引不可用"，不是代码回归（runbook #26）。

## §118 todo22 §3.3 第一增量：DI 注册证据 + AOP 包装目标（2026-10-27）

字段注入只认**可核对的证据**，不按框架名猜：

- key 来源：字段注释注解（`// @inject k` / `// inject:k` / `//di:k`）优先，
  `inject:"k"` / `di:"k"` tag 兜底，最后按字段名。
- 注册来源：同包 `.go` 里 `init()`/`Init()`/`Setup()`/`RegisterDeps`/
  `Bootstrap` 的**顶层** `Register(<字符串 key>, <impl>)` / `Bind(...)`
  （支持 `c.Register(...)` 与 init→同包 `RegisterXxx()` 一跳）。
- 顺序：调用点先跑 `receiverFieldImpl`（显式字段写者的 SSA 数据流），无结论
  才用 DI 证据。
- AOP：注册值是包装调用（`Wrap(&T{})`）时目标取包装器的返回类型，reason
  `di-aop-wrapper`，包装层内部再调用原实现（不跳过 AOP 直接接业务方法）。
- 证据：`evidence.source=di` + `reason` + `symbol_id` + `decl_type` +
  `di_register_file`/`di_register_line`。
- 未知边界：动态 key、多重注册（含原因）、非引导注册、条件注册、impl 类型
  无法解析——一律不产出确定实现；"唯一实现/接口相容/类型断言"不作为注册证明。

测试：`internal/action/action_seq_di_test.go`（4 正例 + 4 类反例 + AOP）。

### 顺带的结构治理

`action_seq_walk_call.go` 抽走 1b/2 两条具体化分支（`action_seq_walk_impl.go`），
DI 注解解析独立成 `action_seq_di_annotation.go`，保持文件 ≤300 行。

## §119 todo22 §4.2：外部依赖按需源码解析（2026-10-27）

**目标**：外部（本地可定位的）依赖函数被实际调用时，按需读它的源码继续展开，
让"事务包装 → 回调 → 业务实现"这类跨模块链不断；同时严格离线/只读。

- 定位：`go list -e -json -find -mod=readonly <importPath>`，Dir=仓库根；
  环境剥掉并重设 `GOFLAGS/GOPROXY/GOSUMDB/GONOSUMDB`，测试断言 go.mod
  字节不变、不生成 go.sum。
- 解析：按 canonical ID 的声明名（`Func` / `(T).Method`）在包目录的非测试
  `.go` 里精确匹配（不用模糊名称搜索）。
- 展开：外部函数用**它自己的形参**重新绑定实参（`bindSeqParams` +
  `captureSeqClosureArgs`），只有函数体真的调用了形参，回调才算已执行；
  外部包没有本仓索引边，所以内部调用只有回调/形参路径被证明（其余按未解析
  分类，不伪造）。
- 边界：`depth<=1` 只写准确外部目标 + `stop=depth`（不启动 go list）；标准库
  （`Standard=true`）不展开（避免 stdlib 噪声，保持 `external_target`）；
  失败按请求缓存并给可读原因（含 import path）。
- 证据：`source=external_source`、`symbol_id=<外部 ID>`、`file=<external>/<pkg>/<file>`。

**测试**：`replace ../ext` 的本地模块夹具，覆盖"外部函数调用形参→回调执行"、
"只保存不调用→回调不执行"、`depth=1` 目标保留、缺失包 + go.mod 只读。

## §120 todo22 §7.1/§7.2：精确接口查询 + 路由投影索引计划（2026-10-27）

### §7.1 单次派发不再全扫

`seqIfaceMethodImpl` 原来调 `GetImplementsEdges()`（**全量** implements 边）再内存
过滤接口；大仓上一次派发就是一次全表扫描。改为新仓储方法
`Repo.InterfaceImplsExact(ifaceID)`：

```sql
SELECT t.id FROM nodes s
JOIN edges e ON e.source_ref = s.id_int AND e.kind = 'implements'
JOIN nodes t ON t.id_int = e.target_ref
WHERE s.id = ? AND t.id NOT LIKE '%Unimplemented%'
```

走 `nodes.id` 唯一点查 → 整数 `source_ref` 的 `UNIQUE(source_ref,target_ref,kind)`
最左前缀，不 JOIN `edges_v` 视图、不加载全量边。`interfaceImpls`（供
`InterfaceMethodImpl`）也复用它。

门禁测试 `TestSeqIfaceExactQueriesAndBudget`：`strictReader` 包装器把
`GetSymbolByName`/`AllSymbolNames`/`Expand`/`AllNodeIDs`/`GetImplementsEdges`
全部改成报错并计数，断言派发期间 0 次；同一 canonical 入口跑两次给出
`cold: queries=7 total=0.634ms` / `warm: queries=7 total=0.500ms`，断言查询
次数一致（速度只作参考，次数才可断言）。

### §7.2 路由投影索引（幂等加法）

- `idx_nodes_grpc_service`：部分索引 `ON nodes(kind) WHERE kind='grpc_service'`
  （查询谓词 `kind='grpc_service'` 蕴含索引谓词，规划器可用）。
- `idx_nodes_registers_service`：`ON nodes(json_extract(properties,'$.registers_service'))`
  ——该查询没有 kind 谓词，只能做表达式索引。
- 两处都在 `schema.go` 用 `CREATE INDEX IF NOT EXISTS`（旧库 Open 自动补建，
  **不递增 SchemaVersion**、不要求 reindex），并同步进 `bulk_load.go` 的
  重建清单（全量构建会先 DROP 再建）。
- `repo_routes_plan_test.go` 用 `EXPLAIN QUERY PLAN` 锁计划（SQL 与生产共用
  常量，避免漂移），并断言投影结果等价（不是靠过滤服务名缩小结果）。

### 未做

`chainSymbols`（ext-chain 全链 BFS）仍一次性加载 calls/implements 边——属"整链"
用例，改造需按链局部取边；已记入 checklist。

## §121 todo22 §9.3（部分）：JSON↔Mermaid 一致性与流程 SVG（2026-10-27）

`integration/todo22_render_consistency_test.go`（真实 init → CLI，§8 夹具）：

- **调用顺序一致性**：JSON 先序调用序列 vs Mermaid `P->>P: label` 序列逐项相等
  （实测 28 条）。两处渲染约定显式归一化：入口节点是参与者本身、不画自调用
  箭头；未消歧调用在图上加 `? ` 前缀（分析树里由 `evidence.ambiguous` 表达）。
- **条件结构一致性**：JSON 的 branch/loop（带子步骤）标签必须出现在 Mermaid 的
  `alt`/`loop` 行；再断言 `alt ` 与 `loop range wrappers` 存在，避免"两边都空"
  的假一致。纯诊断的空循环（未消歧 range 候选）只体现在 JSON stop 里，不要求
  画出（已在测试注释说明）。
- **流程 SVG**：`--format svg --out flow.svg`（plantuml.jar + java 可用时；缺失
  时 skip），断言产物含 `<svg`、关键节点 `BeforeFirst`/`BeforeSecond`/
  `AfterSecond`/`store.Insert` 与条件结构；实测 73187 字节。

范围：夹具是两层装饰器 + 外部事务回调 + 场景检查，**不含 RPC/DI**——§9.3 的
"含 RPC、DI 的流程 SVG"与逐编号验收行仍待 §4.1/§9.1-9.2 落实。

## §122 todo22 §7.3（部分）：接口实现候选请求内缓存（2026-10-27）

同一请求里同一接口的多处派发原来每次都要 `InterfaceMethodImpl` +
`InterfaceImplsExact` 两跳；现在缓存 `{chosen, candidates, ok}`：

- 命中与**未命中**都缓存（`ErrNotFound`/无可证明实现是正常未命中，不重复
  全库发现，也不把未命中报成查询故障）。
- 缓存原始候选，chosen 与 candidates 同源（首次查询用
  `InterfaceMethodImpl` 的选定项，缓存命中复用同一结果）——避免两套口径
  在同一次输出里打架（`TestSeqNodeImplType`/`TestSeqParamDI` 保持通过即
  是该口径的回归）。
- 回归 `TestSeqIfaceImplCachePerRequest`：两处 `d.Do()` → 精确查询只 1 次，
  两处仍各保留 2 个未消歧候选（缓存不改变结论）。

### 本轮环境坑

`make it` 报 `link: mapping output file failed: no space left on device`：
根分区被 `.tmp/go-build*`、旧测试目录与 `.tmp/ci|wiki-*|codeintel-base` 占满
（`.tmp` 1.1GB）。清理 `.tmp/go-build*`/`.tmp/Test*`/旧对比目录后恢复正常。
（runbook「/tmp 满」同类问题，属环境而非代码。）

## §123 todo22 §4.1：go-micro 服务协议与注册续接（2026-10-27）

输入端（AST 适配器，`ast_micro.go`）——不按服务名形状过滤，按协议事实识别：

- **客户端**：`client.NewRequest(service, endpoint, req)` / `client.Call(...)`
  且 callee 属于 go-micro client 包。`NewRequest` 前两参必须**精确可解析**
  （字面量/字符串常量）——动态拼接的服务名保持未知，不用前缀冒充完整身份。
  端点 `AccountService.Apply` 拆成 handler 短名 + RPC 方法名。
  生成客户端桩（同函数内 `NewRequest` + `Call`）→ `grpc_call` 边
  （source=桩方法，edge_key=方法名）+ 服务节点（`rpc_protocol=micro`，
  `rpc_client_service`=客户端声明身份）。
- **服务端**：第一参是 go-micro `server.Server` 的注册函数
  （生成代码 `Register<X>Handler(s, hdlr XHandler, ...)` 或根包
  `micro.RegisterHandler`）→ 服务节点（`service_name`/`handler_name`=X，
  `methods`=接口方法全集）+ `grpc_impl` 边（注册实参类型 → 服务）。
  完整注册身份取 `micro.NewService(micro.Name("..."))` 的局部变量绑定 →
  `rpc_service`。`registers_service` 打在**注册函数**节点上（不是调用方——
  同一 `Setup` 注册多个服务时调用方单属性会互相覆盖；native gRPC 同口径），
  注册行号由 `GetFirstCallTo`（calls 入边）恢复。
- **协议判定按调用点签名**：go-micro 客户端接口方法与 gRPC 同形（ctx+error），
  但可选项是 `...client.CallOption`——`isMicroClientOptsSig` 决定
  `grpc_call` 的 `rpc_protocol`，`grpcClientServiceOf` 不再把 micro 客户端
  接口误标成 native gRPC。

查询端（`action_seq_rpc.go`）——在原 RPC 调用点续接服务端子树：

1. 调用点出站边（`GetRPCForwards(源函数)`，按 pos → 行号 → 方法名唯一回退；
   同义边合并导致重复调用只剩首个 metadata 时标 `-aggregated`）
   → 服务身份/方法。桩源码（`NewRequest`/`Call`）不再作为业务流程展开。
2. 服务解析（请求内缓存，命中/未命中都缓存）：注册身份精确匹配
   （`idx_nodes_rpc_service` 表达式索引 + `idx_nodes_grpc_service` 部分索引）
   → 缺失时按 handler 短名唯一匹配，但**注册身份与客户端声明不一致即
   fail-closed**（`rpc_identity_conflict`，服务改名/配错不兜底）。
3. 实现（`grpc_impl` 边，多实现→`rpc_ambiguous`；零实现→`rpc_impl_missing`）
   → `(Impl).Apply` canonical ID 精确查询（缺失→`rpc_method_missing`，附注册
   方法清单）→ 展开服务端函数体。证据记录 service_id/完整身份/协议/方法/
   注册 file:line，`reason=micro-register-identity`（精确）或
   `micro-register-handler-name`（身份不完整 → verdict `unverified`）。
4. depth=1 保留准确 RPC 目标 + depth 诊断（与 §4.2 外部依赖同口径）；
   防环键 = `仓库|方法入口`（为跨仓续接预留）。

验收（真实 init → CLI）：

- `integration/todo22_micro_test.go`：客户端只请求 `example.flow.AccountService.Apply`
  → 只续到 `(AccountServer).Apply`（含 `SaveAudit`），不出现 `(OtherServer)`；
  另一入口（OtherService）只到 `(OtherServer).Apply`；`c.c.Call` 不成为流程节点；
  depth=1 给 depth 诊断。
- 反例矩阵：移除注册（`rpc_impl_missing`）、换成非 go-micro 注册协议
  （`rpc_impl_missing`）、改服务名（`rpc_identity_conflict`）——都不串到
  OtherServer。
- 单测 `TestSeqRPCContinuationAndRequestCache`：两条同服务调用都续到实现；
  同源函数出站边只查一次；同服务身份只查一次；未注册服务只枚举一次
  （kind 过滤，不是全库扫描）；返回值/证据为 corroborated。
- 仓储 `TestRPCForwardQueriesAndPlan`：客户端声明身份与注册身份分开保存、
  多实现全部返回、完整身份查询命中 `idx_nodes_rpc_service`。

**本轮踩坑**：① `registers_service` 是单值属性——同函数注册多个服务会互相
覆盖，改为按注册函数记录（与 native gRPC 一致）；② 生成客户端桩的
`NewRequest` 命中服务节点与服务端注册**同一 ID**，原先 `rpc_service` 双写会
让"改服务名"看起来正常——拆成 `rpc_service`（注册）/`rpc_client_service`
（客户端声明），冲突才能被检出；③ 结构相同的两个客户端接口会互相
"实现"（Go structural typing）——按接口派发必歧义，故用调用点出站边
（协议已在索引期证明）直接续接，不走接口候选。

**跨仓增量（同轮）**：`CodeSequenceRequest.CandidateRepos/Open/Scope`（与
ext-chain 同款 opener）+ cli `seqCandidateRepos`——起始仓库有 workspace 归属
才用同 workspace 候选，无归属时 **repo-only**（不因全局注册表里同名服务改变
时序分析默认结果），`--all-repos` 显式扩展。起始仓库未找到注册（只有客户端
声明身份 → `rpc_registration_missing`）时按候选逐个定点解析；目标仓库的
服务方法用**独立 CodeSequence** 展开（源码/包集合/文件缓存隔离），只拼回
子节点，证据带 `remote_repo` + 目标 `service_id`；候选视图由请求级
`seqRPCResources` 在分析结束时统一关闭（覆盖子树使用期——避免 todo12-2
"边界处关闭、递归时 DB 已关"的旧坑），嵌套请求复用同一资源指针不重复关闭。
防环键 `仓库|方法入口`。

**未做**（下一步）：go-micro 直接 `micro.RegisterHandler` 形态的服务短名规则
（当前只在第二参是 `<X>Handler` 接口时可解析；具体类型注册保留
`rpc_impl_missing`，不猜）。

## §124 todo22 §9.1：八个同步流程验收 + 两处闭包上下文修正（2026-10-27）

夹具 `integration/flowmatrix_*_fixture_test.go`（module `example.com/flowmatrix`）：
§8 的装饰器/事务回调/存储/检查清单结构 + trace 提交与批准 + 准确 go-micro RPC
注册（§4.1 的 stub 模块）+ DI/AOP 字段注入（`// @inject store` 注解 +
`WrapStore(&Store{})` 包装器）+ 审核完成函数（`FinishDataReview` /
`FinishServiceReview` 各调一次 `FinishReview`，node_id 不同）。

八个入口（`flow_sync.go`，编号 21–28）：SourceA/B × 新建实体/新增子项/编辑
子项/编辑实体，每个入口独立方法、独立存储终点（`Insert` / `InsertChild` /
`UpdateChild` / `UpdateEntity`）。公共链：检查清单（4/7）→ `SaveTrace` →
`ApplyRemote`（go-micro 客户端 → 服务端 `(AccountServer).Apply`）→
`a.tx{Op}`（`Execute` + `MakeFirst`/`Second` 两层装饰器 + `tx.Run` 事务回调）→
DI → `storeAOP`（AOP wrapper）→ `Store.<Op>` → `ExecContext` → `ApproveTrace`。

验收 `TestTodo22SyncFlows`（16 个子测试 = 8 流程 × 2 来源，逐项独立）：
检查次数（4/7 各一次）、链路顺序（SaveTrace < ApplyRemote < 存储 < ApproveTrace）、
RPC 目标身份（`(AccountServer).Apply`）、装饰器/事务节点齐全、DI 证据
（`di-aop-wrapper` + `storeAOP`）、到达 `(DB).ExecContext`、人工 FinishReview
**0 次**（也不出现 AutoApprove）。

### 顺带修的两处闭包上下文错误（§2.1 口径）

1. **`codeSeqForSymbol`/`seqFileCtxFor` 用 `parser.ParseFile(..., 0)` 丢注释**：
   DI 注释注解（`// @inject store`）永远读不到——§3.3 的单测之所以"通过"，是
   按字段名兜底匹配（字段名恰好等于注册 key）。改为 `parser.ParseComments`；
   注释形态从此真正生效（本夹具字段 `Store` + key `store` 只能靠注解对上）。
2. **闭包展开的 `curSym`/`curFile` 用了"当前内联到哪"而不是"字面量写在哪个
   函数/文件"**：闭包经包级函数（Execute/tx.Run/工厂）回调后在别的包执行时，
   包身份/文件口径全错（实测 DI 注册表去 `example.com/tx` 的目录里找、
   `storeAOP` 被解析成 `example.com/tx:(storeAOP)`）。修法：字面量展开时
   `sub.curSym = fv.enclosing`、`sub.curFile = fv.ctx.rel`（与工厂返回值的
   既有口径一致）。

### 已知诊断（不阻塞验收，属 §2 既有语义）

`Execute` 的 `process` 在循环里被重新赋值 → 入口展开时 `process` 是
"循环未执行（原值）/已执行（包装后）"的多候选，树上因此保留
`func_value_unbound`（0 候选那条诊断）+ 多候选两条分支；`MakeFirst(ctx)` 作为
变参装饰器元素只有标签、无 symbol 证据（`iface first-of-2`）。§9.3 的
"候选/截断/未知"列会如实记录这些项。

## §125 todo22 §9.2：二十个流程形态 + 审核 finish 规则（2026-10-27）

在 §9.1 夹具上补 `flow_review.go`（01–13）与 `flow_host.go`（14–20）两组入口，
复用共享后端链（`checksAndTrace` → RPC → `tx{Op}` 事务/装饰器 → 存储），并按
形态分派入口包装（`webSubmit` / `appSubmit` / `apiSubmit` / `partnerSubmit`）。

**审核规则（源码即事实）**：

| 规则 | 源码事实 |
| --- | --- |
| 资料节点人工 FinishReview 一次（node_id=101） | `FinishDataReview` → `FinishReview(DataNode)` + `PersistDataReview()`（`saveReviewRow("review_data")`） |
| 服务节点人工 FinishReview 一次（node_id=202） | `FinishServiceReview` → `FinishReview(ServiceNode)` + `PersistServiceReview()`（`saveReviewRow("review_service")`） |
| 共两次且 node_id 不同 | 两个包装各调用一次 `FinishReview`（不同调用行）；`DataNode.ID=101` / `ServiceNode.ID=202`；持久化到不同行 |
| 自动审核通过不调用人工 finish | `autoApproveData` → `AutoApprove(DataNode)`（体内无 `FinishReview`） |
| 外部注册状态同步是自动步骤 | `SyncRegistry()` 出现在 RPC 服务端实现/流程内，不触发 `FinishReview` |
| 无审核配置 = 0 | `FlowAPINewChildDirect` 只做 `apiSubmit` + `txInsertChild` |

**二十个形态与验收点**（`TestTodo22FlowForms`，25 个子测试）：

| 编号 | 入口 | 断言要点 |
| --- | --- | --- |
| 01–03 | `FlowWebNewEntity/NewService/NewChild` | `webSubmit` 存在、`appSubmit` 不出现；两次人工 finish；存储 `Insert`/`SaveService`/`InsertChild`；`ApproveTrace` |
| 04–06 | `FlowAppNewEntity/NewService/NewChild` | `appSubmit` 存在、`webSubmit` 不出现；共享后端链（`checksAndTrace`/`txInsert`）不串源 |
| 07–09 | `FlowPartnerNewEntity/NewService/NewChild` | A：`AutoApprove` 且 finish=0；B：`FinishDataReview/FinishServiceReview` 各一次、finish=2 |
| 10 | `FlowEditChild` | 审核完成（`FinishDataReview`+持久化）与基本资料更新（`UpdateChild`）分别证明 |
| 11 | `FlowAppNewBankAccount` | A：自动批准 finish=0；B：人工 finish=2；两条路径都有 `SaveAccount` + `UpdateEntityState` |
| 12–13 | `FlowAppEditEntity` / `FlowWebEditEntity` | 不同入口（appSubmit/webSubmit）各自 + 共享审核 `FinishServiceReview` + `UpdateEntity` |
| 14–16 | `FlowHost{A,B,C}NewBankAccount` | 宿主专用处理器 `hostA/B/CHandler` 身份唯一（其他两个不出现）+ 共享 `hostApply` + `SaveAccount`；A 自动（0）、B 人工（2）、C 资料审核（1） |
| 17 | `FlowPaymentNewEntity` | A 条件自动审核（`AutoApprove`）+ 人工资料审核 1 次 + `SyncRegistry`（不增加 finish） |
| 18 | `FlowHostTransferNewService` | 提交 → `FinishDataReview` → `SyncRegistry`（外部注册/回调）→ `SaveService` → `ApproveTrace` |
| 19–20 | `FlowAPINewEntityReview` / `FlowAPINewChildDirect` | 19：两次人工 finish；20：finish=0 且不出现任何审核符号（不虚构审核节点） |

**跨入口共享不串源**：01–03 与 04–06 走同一后端链（`checksAndTrace` +
`txInsert`），但入口包装不同；测试对每个入口分别断言"自己的包装出现、对方的
不出现"。14–16 的宿主处理器同理（每个只出现自己的 handler）。

**已知候选/未知**（如实保留）：`Execute` 的 `process` 循环重赋值仍产生
`func_value_unbound`（0 候选）+ 多候选两条分支；`MakeFirst(ctx)` 作为变参
装饰器元素只有标签（`iface first-of-2`）。这些不改变"入口 → 存储 → 审核 →
完成"的确定性连接，逐项列在 §9.3 的验收表里。

## §126 todo22 §9.3：流程矩阵最终输出与交付验收（2026-10-27）

交付物：`docs/todo22/flow-matrix.md`（28 个编号的验收行：入口/场景/命令/
关键目标 ID/已证明连接/候选与未知/finish 次数依据/JSON-图一致性）+
`docs/todo22/flow.svg`（205216 字节，含 RPC/DI/两层装饰器/外部事务回调）。
临时 JSON/Mermaid 中间产物按 §9.3-5 清理（导出入口保留为
`TestTodo22DocOutputs`，`CODEINTEL_TODO22_DOCS_OUT` 指定目录时可复现）。

自动化验收（`integration/todo22_flow_matrix_render_test.go`）：

- **JSON↔Mermaid**：同一入口（`(App).FlowAppNewBankAccount`，Source=19）的
  先序调用标签与 Mermaid 箭头逐项相等（JSON 100 / Mermaid 99——入口自身不画
  自调用）；条件结构 17 条 `alt` 覆盖 JSON 的全部带子步骤 branch/loop（含人工/
  自动审核分支）。
- **SVG**：`--format svg --out` 真导出（plantuml+java 可用），断言 `<svg`、关键
  节点（BeforeFirst/BeforeSecond/AfterSecond、`a.Store.Insert`、
  `FinishDataReview`、`SaveAccount`、`UpdateEntityState`、`SyncRegistry`）与
  条件结构（alt/group）。
- **分段验收**：段 1（入口→`(App).txSaveAccount`/`txUpdateEntityState`）路径上
  无 ambiguous/unverified；段 2/3 以段 1 终点为根，根 ID 完全一致、场景一致，
  并各自证明主数据写入（`(storeAOP).SaveAccount`→`(Store).SaveAccount`→
  `ExecContext`）与状态更新（`(Store).UpdateEntityState`）。

回归实测：`go test ./...`（14 包 ok）、`scripts/verify.sh --quick` PASS、
`make it` PASS（53.5s）、`-race` 回调/场景（action）与递归取消（sqlite）PASS。

## §127 todo22 P1：ext-chain 全链 BFS 改为逐节点精确邻接（2026-10-27）

**问题**：`chainSymbols`（ext-chain / grpc-callers / http-callers 的链 BFS）
一次性 `GetFactsByKinds(calls, grpc_call)` + `GetImplementsEdges()` +
`AllNodeIDs()`，把全库边/节点读进内存；`chainGrpcHTTPDiag` 再全量扫
grpc_call/http_call/calls 边后按 seen 过滤。大仓几十万边时，一次链查询的
I/O/内存与链规模无关。

**改法**：
- 新增 `Reader.GetOutgoingFactsByKinds(ctx, id, kinds...)`（sqlite 实现走
  `nodes.id → id_int` + `edges(source_ref, kind)` 整数邻接，metadata 全量）。
- `chainSymbols` 逐节点查询 calls/grpc_call 出边；接口具体化改用
  `InterfaceImplsExact`（精确）+ `GetSymbol` 判方法存在性；同请求内缓存
  （出边/接口实现/方法存在性各一份）。语义保持：接口类型取首个实现、
  接口方法取首个有该方法者、`Unimplemented` 桩排除、上限 300。
- `chainGrpcHTTPDiag` 按 `seen` 排序后逐节点查询 grpc_call/http_call 与
  calls（不再全量扫描）；排序补 method/path/line 作为并列键，保证同输入
  同输出（map 迭代顺序不参与结果）。

**实测**（本仓库索引：81521 节点 / 88396 边；删 `ext_chain_cache` 后单跑）：

| 入口 | 旧 | 新 | 产物 |
| --- | --- | --- | --- |
| `(Actions).CodeSequence` | 0.14s / 72.7MB | 0.07s / 31.1MB | 逐字节相同 |
| `(Repo).SaveBatchStats` | 0.15s | 0.06s | 逐字节相同 |
| `(Actions).Build` | 0.23s | 0.22s | 逐字节相同 |
| `main`（短链） | 0.04s | 0.04s | 逐字节相同 |

**门槛测试**：`action_chain_symbols_exact_test.go` 用拒绝
`GetFactsByKinds/GetImplementsEdges/AllNodeIDs` 的 Reader 包装器跑
`chainSymbols` 与 `chainGrpcHTTPDiag`，断言只用逐节点/精确查询且结果不变
（接口具体化、Unimplemented 排除）。**剩余**：`GetImplementsEdges` /
`AllNodeIDs` 仍保留给其它用例（wiki/relations）；本改动只收口链 BFS。

## §128 todo22 P1：场景判定的跨包常量（2026-10-27）

**问题**：`seqConstValues` 只建**当前包**（同目录 .go）常量表；`req.Source ==
status.SourceB`（`status` 是另一个包）里的 `status.SourceB` 被当成字段/未知，
条件恒 unknown——§9.2 的"跨函数来源分派"和真实项目里的枚举常量都无法裁剪。

**改法**：
- 常量表从 `map[string]string` 改为 `*seqConstTable`（实现 `sceneConstLookup`
  `constValue(name)`）；比较表达式里的 `alias.Name` 按**该文件**的 import
  别名反查 import path，再 `seqExternalPackage`（`go list -e -json -find
  -mod=readonly` 离线只读）定位包目录、解析其 `const` 声明。
- **按需**：只有比较表达式真的引用 `alias.Name` 才触发 go list；按 import
  path 在请求内缓存包常量表（未命中/标准库也缓存）。包内常量支持前向/互相
  引用（3 轮迭代解析）；只取导出常量（跨包可访问）。
- 解析不到（包内没有该常量、非 const 选择器、无 import 别名）→ 保持未知，
  不按名称猜值；本地包常量逻辑与旧实现等价（返回表同样含 name→值）。
- 跨仓 RPC 子树的 `constPkgs` / `sceneConsts` 显式清空（目标仓库包路径不同）。

**测试**（`action_scene_const_test.go`，真实 `go list` + 两包源码）：
默认 import（`status.SourceB`）、别名 import（`st.SourceA`）、
`int32(status.Source) == int32(status.SourceB)`、未声明常量（unknown）、
无场景（unknown）——6 个子测试全部命中。**未做**：常量算术表达式
（`Base + 12`）、dot-import；这些仍保持 unknown（不猜）。

## §129 todo22 P1：场景值沿实参/结构体字段跨函数传播（2026-10-27）

**问题**：场景条件传播此前只有"一层实参字面量 → 形参"（`paramLiteralArgs`），
且只认识标量标识符；§9.2 的入口把分支放进入口函数正是因为
`Submit(req)` 后被调函数里的 `req.Source` 无法判定（handoff P1 遗留）。

**改法**：
- `litScopes` 增加 selector 键（`req.Source`）：复合字面量声明
  （`r := &Req{Source: X}`）、字段赋值（`r.Source = X`）、整体重新赋值清旧字段、
  取址传入调用后字段失效（`invalidate` 连同 `name.*` 一起置未知）。
- `evalLitExpr` 认识字段读取与**包内/跨包常量**（枚举常量作字段值/实参也能解析）。
- `resolveSceneArgFields` 按调用点收集实参结构体字段的已知值（复合字面量 /
  局部变量可达定义 / 当前形参已传播的字段）；`paramFieldArgs` 映射成被调函数
  的 `param.Field` 键，`codeSeqForSymbol` 与函数字面量展开时合并进
  `sceneArgs/sceneSrc/sceneWhy`。
- 严格语义：字段值未知（`pick()`/被取址调用改写）→ `sceneArgUnknown`，内层
  **不回退** `--scene` 键；调用点实参的已知值优先于场景键；不按字段名相似
  跨变量推断。

**测试**（`action_scene_field_prop_test.go`，真实源码 + 索引边，三跳
`Run* → Submit → helper → check`）：复合字面量字段、`r.Source = SourceB`
（常量）、直接 `Submit(&Req{Source: SourceB})` 均判 `taken`；实参值优先于
`--scene Source=7`；`r.Source = pick()` 无场景/带 `--scene Source=19` 都是
`unknown`（未回退）。**未做**：跨包结构体字段传播（被调函数在另一个包时，
日志仍按 `param.Field` 键传播，但包身份/类型不做校验——与现有"按名传递"
口径一致，可能出现同名结构体误配；如需严格化要引入类型校验）。

## §130 todo22 P1：AOP bypass 的运行时事实（ctx.Value 场景求解，2026-10-27）

**问题**：AOP/事务包装器常用 `if ctx.Value("bypass") != nil { 直连 } else { 包装 }`
控制跳过包装；此前该条件是 `!= nil`（非字面量对），场景判定恒 `unknown`，
两分支都保留——无法回答"指定绕过时到底走哪条路"。

**改法**（`action_scene_ctx.go`）：
- 识别 `x.Value(<key>) == nil` / `!= nil`（两侧可交换）；key 取 `Value` 参数的
  字符串值（string 字面量 / 包内常量 / 跨包常量）。
- **场景键 = context key**，值 `true/1/on/present` → 存在；`false/0/off/absent/none`
  → 不存在；`x != nil` 表示"存在"、`== nil` 表示"不存在"，据此
  taken/excluded。**没有 `--scene` 键时保持 unknown（不猜）**；动态 key →
  `unknown:ctx-key`（两分支保留）。
- 该规则在普通比较逻辑之前，非 `nil` 比较不受影响（继续走既有
  `sceneCompare`）。

**测试**：`action_scene_ctx_test.go` 单测矩阵（taken/excluded/反向写法/常量 key/
无场景/只有无关场景键/动态 key/非 nil 比较）+ 真实源码时序
（`Bypassed`/`BypassedConst`/`Dynamic`，索引边）：`--scene bypass=true` 只执行
`Direct`、`bypass=false` 只执行 `Wrapper`、无场景两分支、动态 key 两分支。

## §131 todo22 P1：框架式 DI 契约（Bean 注解 / 容器 Set）+ 跨包注册点（2026-10-27）

**问题**：§3.3 只认当前包引导函数里的 `Register/Bind(key literal, impl)`；
真实项目常见 ①注册点在另一个包（bootstrap 包）②框架式契约（Bean/Provider
注解、容器 `Set/Provide/Apply/Put`）——字段注解正确也解析不到实现。

**改法**：
- **跨包注册点**：新增 `Reader.GetFunctionsByNames`（`kind='function'` +
  `name IN (init/Init/Setup/RegisterDeps/Bootstrap)` + `idx_nodes_name` 前缀，
  `ORDER BY id LIMIT 500`）。`seqDIRegistrationsRepo` 只在**当前包没有该
  key** 时触发，逐函数解析所在文件（`seqFileCtxFor` 有 AST 缓存）；跨包
  引导函数的 `req.curSym/curFile` 换成该函数身份（同包类型解析按它的包）。
- **请求内缓存**：`diRegs`/`diRegsAll` 在 CodeSequence 入口初始化为共享 map，
  用哨兵键区分"未扫描"与"扫描后为空"（此前按值传 req，空 map 无法当命中
  标志，等同每次重扫）。跨仓 RPC 子树重置两张表。
- **框架式契约**：
  - Bean/Provider 注解 `// @bean key` / `// @Bean(key)` / `// di:bean key` /
    `// provide: key`：provider 函数**第一个返回类型**登记为 key 的实现，
    证据 reason = `di-bean-annotation`；
  - 容器方法 `Set/Provide/Apply/Put(key literal, impl)`：与 Register/Bind 同一
    收集路径，kind 标记为扩展契约；
  - **扩展契约必须有显式字段注解**（`@inject`/`inject:` tag 等）才采纳，
    不看字段名兜底——`cache.Set("k", &T{})` 这类普通调用不会误配。

**测试**（`action_seq_di_repo_test.go`）：Bean 注解 → `(memStore).Add` +
`di-bean-annotation`；`Set("mem", &memStore{})` + 注解 → 具体化；**无注解 +
同名字段** → 不走扩展 DI；跨包 `di.Setup` 注册 → 具体化 + `di/di.go:11`
注册站点；同一请求多处注入只查一次 `GetFunctionsByNames`（calls=1）。

## §132 todo22 P1：外部依赖方法调用 + 外部包内部跨包目标 + go.work（2026-10-27）

**问题**：§4.2 只解析外部包**包级函数**（`ext.Run(...)`）；`extT.Method()` 的
接收者类型不解析 → 未命中；外部包内部再调用自己的子包时 `go list` 用主仓库
cwd，主模块 go.mod 没有该间接依赖 require 时会定位失败。

**改法**：
- 接收者类型解析：`seqReceiverTypeRef` 支持 ①局部变量（`var s ext.Store` /
  `s := &ext.Store{}` / `s := ext.NewStore()`，来自 env 类型数据流）②当前
  receiver 的字段（`s.store.Method()`，按结构体声明取字段类型）。新增
  `seqRecordParamTypes`（形参声明类型）与 `recordSeqDecl` 的 `var x T` 类型；
  构造器返回类型在 rhsTypes 未命中时按**外部源码第一个返回类型**解析。
- 外部方法展开与包级函数共用 `seqExpandExternalDecl`：准确 ID
  `symbol:go:<pkg>:(T).M`、depth=1 保留目标、标准库不展开、按外部方法自己的
  形参绑定回调、receiver 字段类型表来自外部结构体声明。
- `seqExternalPackageFrom(importPath, workDir)`：从外部包内部继续解析时
  `go list` 的 cwd = 该外部包的模块根（`seqModuleRoot` 向上找 go.mod），
  请求内缓存键含 workDir。
- go.work：`go list` 从模块目录运行会自然使用工作区（无需额外参数）；
  外部模块（app 的 go.mod 不 require，`go.work use` 提供）可定位。

**测试**（`action_seq_external_method_test.go`，真实 replace / go.work 夹具）：
声明类型/复合字面量/构造器返回三条来源都展开到
`(Store).Run` 且回调内 `Inner` 执行一次；depth=1 只留目标 + depth 诊断；
外部包内部 `util.Do` 解析到 `example.com/ext/util:Do`；go.work 外部模块
`shared.Run` 展开并继续 `Called`；标准库 `bytes.Buffer.WriteString` 不按外部
依赖展开。**未做**：跨文件/跨包结构体字段声明解析（当前只查当前文件的结构体
声明；字段类型在同包另一个文件时保持未解析）。

## §133 todo22 P1：到达定义按声明对象区分推广到实现候选分析（2026-10-27）

**问题**：§2.1 给函数值环境建立的"覆盖表按 `*ast.Object` 区分 + 区分'没有
覆盖'与'明确未知'"只用于 `seqEnv`；实现候选分析（`implState`）仍是**单个
`defs []implDef`**——`reachingImplsAt` 的 `varName` 参数压根没用，函数里任何
变量的赋值都会覆盖同一份 defs。真实后果（本轮回归测试锁定）：同一函数里
`d := &A{}; other := &B{}; other.Do(); d.Do()` 两个调用点都拿到 `B`
（最后赋值的实现）。

**改法**：
- `implState.defs` 改为 `map[*ast.Object][]implDef`；`set/get/clone/merge`
  按对象身份操作（`DeclStmt`/`AssignStmt` 用 `id.Obj` 定位变量）。
- `reachingImplsAt(fset, body, target, obj, varName)` 返回
  `(defs, found bool)`：键不存在 = 没有定义；键存在但 defs 为空 = 定义为
  未知（不再混为一谈）。`obj == nil` 时回退按名字找（旧调用兼容）。
- 分支/循环/switch 合流逐变量取并集（保持旧"defs 并集"语义）；
  `sceneImplChoice` 传接收者 `*ast.Ident.Obj`。

**测试**：`action_scene_impl_object_test.go`（两变量各拿自己的定义、内外层
同名遮蔽按对象区分、未知 vs 未声明）+ 时序回归
`TestSceneImplTwoVarsReachingPerObject`（`d.Do`→ImplCN、`other.Do`→ImplJP）。

**边界**：结构体字段键仍是 `var.Field` 名称口径（词法作用域栈已隔离同名
变量），不引入字段声明对象；函数值环境保持原实现。

## §134 todo22 P2 §7.3：receiver 字段类型/工厂来源请求内缓存（2026-10-27）

**先量化**：同一请求里同一 receiver 字段被调用 N 次时，每次
`receiverFieldImpl` 都 `GetFieldWriters` 查一次、`fieldWriteTypes` 都
`os.ReadFile + parser.ParseFile` 写入函数源码一次；跨包构造器
`indexedFuncReturnTypes` 同理。

**改法**（全部请求级缓存，nil map = 未启用，单测直调 helper 行为不变）：
- `fieldWriters[".T.field"]`：写入者查询（命中/未命中都缓存）。
- `fieldTypes[writerID\x00field]`：写入 RHS 的类型来源；写入函数文件改用
  `seqFileCtxFor` 共享 AST 缓存（不再每次读盘/解析）。
- `funcRets[pkg\x00func\x00depth]`、`varChains[pkg\x00file\x00name\x00depth]`：
  工厂返回类型/变量链回溯（depth 进键，避免深/浅预算互相污染）。
- `seqFileCtxFor` 增加 nil fileCache 防护与 `acc.cacheHits/cacheMisses`
  计数（共享 AST 缓存的量化依据）。
- 跨仓 RPC 子树的这四张表显式清空（不同仓库同名类型不串）。

**实测**（`TestReceiverFieldTypeCachePerRequest`，3 处同字段调用）：
`GetFieldWriters` **3 → 1** 次；写入函数源码解析 3 → 1 次（`cache_misses=1`，
`cache_hits=12`）；三处结论不变（都是 `m.orderManagerImpl`）。另有
`TestIndexedConstructorReturnCache` 锁定工厂返回类型缓存命中同一结果。
**键坑**：`varChains` 的文件身份不能用 `token.Pos`（每个文件独立 FileSet，
位置会重复）——用 AST 指针 `%p`；`TestVarChainCacheKeyedByFile` 锁定同包两个
文件同名变量不串缓存。
**判定**：缓存收益成立（查询/解析次数随调用点线性下降的隐患已消除），
故落地；未做更激进的"跨请求缓存"（源码可能随工作区变化，请求级最安全）。

## §135 todo22 P2：go-micro 根包 RegisterHandler 的具体类型实参（2026-10-27）

**问题**：`micro.RegisterHandler(s server.Server, hdlr any)` 的第二参是 `any`，
`microRegisterShape` 只从**形参类型**取 handler 接口名 → 具体类型注册
（`micro.RegisterHandler(s, new(AccountServer))`）永远返回 `rpc_impl_missing`。

**改法**（`ast_micro.go`）：
- `microRegisterShape` 增加 `argType`（`TypesInfo.TypeOf(call.Args[1])`）；
  根包形态先用 `microConcreteHandler(argType)`，再回退接口形态。
- `microConcreteHandler`：具名非接口类型 → handler 名 = **类型名本身**
  （go-micro 反射得到的 handler 名就是类型名，endpoint 前缀为
  `AccountServer.Apply`），方法集取 `types.NewMethodSet(NewPointer(named))`
  的导出方法（跳过 `mustEmbed*`）。
- 根包注册没有 pb 包上下文：服务节点 ID 用**实现类型所在包**
  （`typePkgPath`）+ `svc.<Type>`，避免不同包同名 handler 在
  `go-micro.dev` 根包身份下碰撞；`grpc_impl` 边与 `registers_service` 属性
  照常发射。
- 动态实参（`interface{}` 变量）/非具名类型不猜（不产生服务节点）。

**测试**（`ast_micro_test.go`）：`new(AccountServer)` → 服务节点
`app:svc.AccountServer`、`service_name=AccountServer`、methods 含 Apply、
实现边 + `registers_service`；`micro.RegisterHandler(s, h)`（动态）→ 不产生
服务节点。

## §136 todo23 §2.5：防环身份含入站回调上下文（2026-10-27）

**问题**：`codeSeqForSymbol` 的 `visited` 只按符号 ID；`Entry→Execute(f1)→
Middle→Execute(f2)` 中第二次 Execute 被误判为循环（Middle 的子树完全丢失）。
反例 `Again(f)` 又必须及时截断，不能靠放宽 visited 解决。

**改法**：防环键 = `repo|符号|callbackCtx`；`callbackCtx` 在进入**函数字面量/
具名函数值**时记录词法身份（`seqLitKey`/symID）+ 绑定站点（`bindFile:line`）+
声明对象名，并随当前展开路径继承。不用剩余深度或每层新对象地址（会造假
身份）；同一上下文递归仍一次截断。

**测试**：`action_seq_cycle_context_test.go`（正例两个 Execute 展开、Sink 一次、
0 cycle；反例 depth 16/24/48 均 1 cycle、Sink 0）。**边界**：固定预算/超限
上下文合并诊断、真实 init→CLI 版独立输入未做（清单 §2.5 保留）。

## §137 todo23 §4.1/§7.1/§10.1/§10.2 小批量收口（2026-10-27）

- **§4.1 depth=1 前沿**：`seqExpandRPCForward` 原先在 depth<=1 直接返回
  `fwd.ServiceID`（服务节点 ID）。改为先解析注册/实现/方法（`svc.stop` 仍
  fail-closed），再判断 depth；`Evidence.SymbolID` 与深查询同为
  `(Impl).Method`，`RegisterFile/Site`、`RemoteRepo` 一并保留。集成
  `todo22_micro_test.go` depth=1 断言同步收紧。
- **§7.1 接口缓存**：缓存键从 `ifaceID` 改为 `ifaceID\x00method`，并新增
  `ifaceImplTypes[ifaceID]` 缓存实现**类型**、读取时按当前方法重建 ID。
  反例回归：Insert→SaveService 不串 ID，Missing 不借用。
- **§10.1 BuildID**：`orchestrator.BuildResult.BuildID` 回填实际落库值；
  CLI/MCP 注册/刷新台账传 `result.BuildID`（此前 `BuildID: head`）。
  `headCommitSHA`/`gitHead` 增加 `--show-toplevel == repo` 校验：模块在父
  Git checkout 下不再继承父 HEAD；`.git` 为文件（worktree/submodule）仍有效。
- **§10.2 取消边界**：`ssa.acquireWorker(ctx, sem)`（取到令牌后再查 ctx，
  已取消立即归还）替换发射块的 select；init/update 显式零/负
  `--adapter-timeout` 在库操作前 exit 2（reindex 已有同款）。

## §138 todo23 14.4-B：短查询临时文件峰值覆盖（2026-10-27）

**问题**：父进程 5ms 轮询在 `query_ms < 间隔`（depth=1）时没有窗口内采样点，
只能 unavailable；已 unlink 仍打开的临时文件也可能在采样间隙被漏掉。

**改法**：
- **子进程内采样**（`repo_walk_bench_self_temp_test.go`）：查询边界前后各一次
  快照 + 查询期间 250µs 轮询 `/proc/self/fd`，统计 TMPDIR 下常规文件（含
  `... (deleted)`）大小之和；结果随样本提供 `temp_peak_bytes`/
  `temp_samples`/`temp_max_gap_ms`/`temp_peak_source=child_query_poll`。
- **事件记录**：按 fd 目标（去 deleted 后缀）做快照差，记录 create/grow/
  unlink（deleted 状态转变）/close，写 `temp_events`。
- **父进程回退**：子进程无采样（平台无 /proc）时仍按原“窗口内采样点”规则，
  不能证明覆盖就 unavailable；不拿 0 冒充。
- **可控夹具**：`CODEINTEL_WALK_BENCH_TEMP_FIXTURE=1` 时子进程创建 4KB→
  64KB 临时文件、查询期间持有、unlink 后继续持有 fd、最后关闭；
  `TestWalkBenchShortQueryTempPeakFixture` 断言峰值精确 65536 且 create/grow/
  unlink 事件齐全；`TestWalkBenchShortQueryNoTempFileIsZero` 断言无临时文件
  短查询为有效 0。

**全量重跑**（1771.71s，66 样本，`docs/benchmarks/walk-resource/`）：
`temp_peak_source` 全部 child_query_poll、unavailable 0、12 个深样本 >0；
边数 256→3/12/66/282/768、4096→3/12/66/282/1146 全部命中；两实现摘要相等、
exit_code=0；取消契约 26.7ms + 复用边 3。**边界**：子进程 250µs 轮询对
生存期短于该间隔的临时文件仍不能数学证明峰值（事件只能记录被观察到的
创建/扩容）；完全无采样时回退 unavailable。

## §139 todo23 §6：SymbolSource 扩展（struct/interface/alias/const/var + 依赖）（2026-10-27）

- `matchAnySymbolSourceDecl`：先按函数/方法精确匹配（多重声明直接报错，
  不回落到类型/常量）；再匹配 TypeSpec（struct/interface/type/alias）与
  ValueSpec（const/var）。const/var **输出整个 GenDecl**（保留 iota/多值
  语境），`selection_line_start/end` 指所选项；type 单 spec 输出含 `type`
  关键字的 GenDecl。
- 无图节点/无 file_path：按 import path 用离线 `go list -e -json -find
  -mod=readonly` 定位包目录；仓库内 → location=repository + 相对 file；
  仓库外（replace/模块缓存）→ location=dependency + 绝对 file；声明存在但
  无节点 → `index_status=not_indexed`（不写伪节点，不重新建索引）。
- CLI 文本/help 同步（kind/location/selection/index_status）；原
  `--include-source` 五字段契约对函数/方法不变（新字段 omitempty）。
- 测试：`action_symbol_source_ext_test.go`（alias/interface/struct/const 块/
  var 块 selection、not_indexed、依赖定位 + go.mod 只读）；旧失败矩阵更新
  struct 由“不支持”改为正例；集成 `TestTodo22SymbolSourceRealCLI` 通过。

## §140 todo23 §5：场景判定整数转换范围/遮蔽与布尔求值顺序（2026-10-27）

- `action_scene_num.go`：`sceneBuiltinConversionCall` 只接受 `Ident.Obj==nil`
  的内建整数类型名（`int/int8..uint64/byte/rune/uintptr`）；`sceneConvertInt`
  用 `big.Int` 做有/无符号范围校验——`int8(256)`、`uint8(-1)`、
  `int64(9223372036854775808)` 返回 unknown（不截断后匹配）。
- `unwrapSceneExpr` 只剥未遮蔽的内建转换（字段侧 `int32(req.Source)`）；
  同名包级函数/局部变量遮蔽时按普通调用处理（unknown）。
- 跨包常量选择器：`x.Name` 的 `x` 有非 Pkg 对象（局部变量/遮蔽）时不查
  包常量表。
- 布尔短路：`unknown || taken` → unknown（`unknown:or-left-may-mutate`），
  不因右侧为真忽略左侧未知调用的副作用；`taken || x` 与
  `excluded && x` 仍按 Go 短路语义。
- 测试：`action_scene_num_test.go`（范围/合法边界/遮蔽函数与局部变量/
  `mutate() || ...` 顺序）。

## §141 todo23 §7.3（第一步）：变量链按声明对象隔离（2026-10-27）

`varChainTypes` 原先在整个文件里按**变量名**扫赋值：同文件两个函数的同名
局部变量会互相借用（`F.worker:=&A{}` 会拿到 `G.worker:=&B{}`）。现在：
- `rhsTypes` 的 Ident 分支传 `e.Obj`，`varChainTypes` 只接受 `id.Obj == obj`
  的赋值；无对象（极少见）才回退按名匹配。
- 缓存键加入对象身份（`%p`），同名不同变量不命中同一缓存。
- 测试 `TestVarChainRespectsObjectIdentity`（F 只拿 A、G 只拿 B）。

**剩余**：跨文件同包兄弟文件的包级变量/导入全局单例、守卫单例与 DI 契约
的复用仍是待办（清单 §7.3）。

## §142 todo23 §2.4（第一步）：命名函数类型/别名/跨包识别（2026-10-27）

- 新增 `seqIsFuncTypeIn`/`seqEmptyFuncSliceTypeIn`/`seqExprFuncTypedIn`：
  `type Check func()`、`type Alias = Check`、`var checks []dep.Check` 都识别为
  函数（列表）；TypeSpec 递归解析别名链，**环**（`type C1 C2; type C2 C1`）
  与超深（>4）保守按非函数处理；跨包用离线包源码（`seqExternalPackage`），
  源码缺失/标准库不猜；同包兄弟文件按包目录扫描（外部包同包兄弟文件为
  已知边界）。
- 空列表判定（`var checks []NamedFunc` → 确定空列表）与"声明为函数类型"
  的逃逸判定改走新入口；旧的无上下文 `seqIsFuncType`/`seqExprFuncTyped`/
  `seqEmptyFuncSliceType` 删除（避免死代码）。
- 测试：`action_seq_functype_test.go`（命名/别名/环/非函数、跨包 dep.Check）。

## §143 todo23 §2.2（第一步）：平行赋值先算全部 RHS（2026-10-27）

`recordSeqAssign`（函数值环境）与 `applyReachingStmt`（场景值流）此前按
`Lhs[i] → Rhs[i]` 顺序边算边写：`a, b = b, a` 的第二个 RHS 会读到刚被
覆盖的 `a`，导致 `b` 得到新值。现在先收集全部 RHS 值/类型（旧环境），
再统一更新 LHS；调用后的赋值语义（`f = wrap(ctx,f)` 的 RHS 读旧 f）不变。

测试：`action_seq_parallel_assign_test.go`（场景 `x,y=y,x` 后 y=旧 x；
函数值 `a,b=b,a` 后 `b()` 命中旧 `A`）。

## §144 todo23 §3.1（第一步）：receiver 字段绑定 receiver 对象（2026-10-27）

`receiverFieldSel` 原先只判断 `s.field` 形态，完全不校验 base 是否为当前
方法 receiver——局部变量 `x.field.Method()` 会错误复用 receiver 字段的
SSA 写入证明。现在：
- `codeSeqForSymbol` 记录 `curRecvName` / `curRecvObj`（receiver 声明的
  `*ast.Object`）；函数字面量内联时清空（字面量没有 receiver）。
- `receiverFieldSel(sel, recvObj, recvName)` 要求 base 标识符与 receiver
  对象同一（无对象时回退 receiver 名），否则不走 receiver 字段/DI 路径。
- 测试：`TestReceiverFieldSelRequiresReceiverObject`（`x.f.Do` 不命中、
  `t.f.Do` 命中 f）。

## §145 todo23 §3.1（第二/三步）：receiver 对象 + 同行旧边核对（2026-10-27）

- receiver 字段路径已绑定当前 receiver `*ast.Object`（见 §144）。
- 旧索引无 pos、只有行号时，`seqTargets.byLine` 命中不再直接采用：
  `lookupCall` 用 `seqCallSiteIdentity` 对比目标（调用名/包提示/函数 vs
  方法），不一致则回退 `matchAggregated` 的唯一匹配；仍不唯一则未解析
  （不猜）。`TestLookupCallSameLineDifferentPackages` 锁定同一行
  `a.Foo(); b.Foo()` 不串包。

## §146 todo24 14.4-B：短生命周期临时文件峰值（事件驱动 + unavailable 下界）（2026-10-27）

**问题**：§138 的子进程 250µs 轮询对"生存期短于采样间隔"的临时文件只能记录
被观察到的 create/grow——整个存在期都落在两次采样之间（创建→扩容→关闭，或
再 unlink）时，采样不覆盖，却仍按 0/观测值报告峰值（把轮询覆盖等同于精确峰值）。

**改法**：
- **事件驱动采样**（`repo_walk_bench_watch_linux_test.go`）：子进程用 inotify
  监听 TMPDIR 的 create/modify/attrib/close_write/delete/moved，事件到达即做一次
  `snapshot("event")`——采样时机不再取决于轮询间隔；非 Linux 记
  `temp_watch_note` 后回退轮询（`repo_walk_bench_watch_other_test.go`）。
- **快照同时枚举 TMPDIR 目录项**：短生命周期文件在采样间隙被**关闭但仍在目录
  里**时按路径 stat 到大小并计入本次快照（`sized` 保存历史最大，`onDiskSeen`
  用于 grow/closed 事件）。已 unlink 且仍打开的仍按 fd 计入。
- **峰值依据显式化**：`temp_peak_basis=exact|lower_bound`、
  `temp_peak_phase=event|poll|query_start|query_end`、`temp_unobserved[]`。
  文件整个存在期都没取到尺寸（create→grow→unlink 全在间隙里）→ `lower_bound`，
  父进程输出 `unavailable` + 原因（观测值是下界），**不用 0 冒充观测**。
- **可控夹具**：`hold`（4KB→64KB→unlink 后持 fd→查询后关闭，原有）与
  `ephemeral`（4KB→64KB→close，留在目录里；轮询间隔显式拉到 100ms，故峰值
  只能来自事件快照）。断言峰值精确 65536、`temp_peak_phase=event`、
  `temp_peak_basis=exact`、事件含最终大小、`temp_unobserved` 为空。
- 平台：`requireLinuxTempSampling` 在非 Linux 显式 skip 并说明原因（inotify +
  /proc/self/fd 均不可用，生产采集返回 unavailable），不把跳过计为验收通过。

**全量重跑**（1298.66s，66 样本，`docs/benchmarks/walk-resource/`）：
`temp_peak_source` 全部 `child_query_events`、`temp_peak_basis` 全部 `exact`、
`unavailable` 0；12 个深样本峰值 >0（recursive 12,054,528 / materialized
20,709,376 字节，三次重复一致）；期望边数（256→3/12/66/282/768、
4096→3/12/66/282/1146）、两实现摘要一致、exit_code=0、取消契约
（26.1ms / 复用后一跳边 3）全部保持。

**边界**：inotify 事件本身不携带大小；若文件在事件唤醒前被 unlink 且从未取得
尺寸，峰值仍不可知（→ lower_bound/unavailable）。采集仍不 sleep、不拖长
query_ms（ephemeral 夹具的事件等待发生在查询边界之前）。

**测试**：`TestWalkBenchShortQueryTempPeakFixture` / `TestWalkBenchShortLivedTempPeakFixture` /
`TestWalkBenchShortQueryNoTempFileIsZero` / `TestInotifyNamesParsesShortLivedEvents`。

## §147 todo24 §11.3：canonical ID 精确未命中不再退回名称扫描（2026-10-27）

**问题**：`ResolveSymbol` 对 `symbol:`/`file:`/`commit:` 输入先精确查，未命中后
**继续走名称查找**（`GetSymbolByName` 的 LIKE 全扫）→ 再拉
`AllSymbolNames(5000)` 做相似名候选。代价高、且把别的符号当候选误导。

**改法**：`isCanonicalID()` 判定三种前缀；精确 miss 直接返回
`fmt.Errorf("not found: ...: %w", domain.ErrNotFound)`——不进名称扫描、不拉
全名池。普通名称查询原样保留（候选/歧义提示、相似名建议）。`ResolveAnchor`
经 `ResolveSymbol` 自动继承该边界（仍有字段路径回退）。

**测试**：单测 `action_symbol_exact_test.go`（三种前缀均 `errors.Is(ErrNotFound)`、
计数 reader 断言 `GetSymbolByName`/`AllSymbolNames` 均为 0；200 个无关节点不改变
计数；普通名称查询仍调用 `GetSymbolByName`）；集成
`integration/todo24_symbol_exact_test.go`（真实 init → CLI：非零退出、stdout 为空、
stderr 含 not-found；`Present` 名称查询正常返回）。

## §148 todo24 §11.4：SymbolSource 携带声明文件 imports（2026-10-27）

**改法**：`SymbolSource` 增加可选 `imports[]{path,alias?}`（源文件顺序，
`f.Imports`）。别名只在 `ImportSpec.Name` 存在时输出——显式别名、点导入 `.`、
副作用导入 `_` 原样保留，不做"目录末段猜包名"。提取函数
`symbolSourceImports(f)` 在 `matchAnySymbolSourceDecl` 里统一调用，故函数/方法、
struct/interface/type/alias、const/var 声明回退、依赖源码（`location=dependency`）
与名称入口（先 ResolveSymbol 再取源码）共用同一份逻辑；原正文/位置
（`line_start/end`、`selection_*`）契约不变，无导入文件省略字段。CLI 文本模式
增加一行"导入:"。

**测试**：`action_symbol_source_imports_test.go`（Entry/Value/Flag/Current 四种
声明 kinds 的 imports 逐项相等、无导入文件为空、离线依赖 `str "strings"`）；
集成 `integration/todo24_source_imports_test.go`（真实 init → CLI：canonical ID
入口与名称入口的 source.imports 精确一致；未传 `--include-source` 时不附带
source）。

## §149 todo24 §11.6：汇总调用边不混用实例方法与包函数（2026-10-27）

**问题**：`seqCallSiteIdentity` 对 SelectorExpr 只在 base 是 Ident 时才做类别判断：
嵌套 receiver（`box.worker.Error()`）返回"类别未知"，导入别名按**名字**匹配、不看
AST 对象——于是 `logger := w; logger.Error()` 被当成包调用、`err.Error()` 可
按名称借用同名包函数（旧行为 kindKnown=false 时包函数也能匹配）。

**改法**：
- 嵌套 receiver（base 非 Ident）→ 一定是方法/字段值调用：`method=true,
  kindKnown=true`，包函数候选被排除。
- base 是 Ident 时**先核对 AST 对象**：`id.Obj != nil && Kind != ast.Pkg`
  （参数/局部变量/遮蔽导入名）一律按实例 selector 处理，再看导入路径；
  局部包级变量（跨文件 Obj==nil 但不是导入）同样按实例处理。
- 汇总回退（`matchAggregated`）多候选时按**可证明的 receiver 类型**消歧：
  `seqCallSiteReceiverType` 支持当前 receiver、`recvDecl` 字段类型、
  同函数局部变量（`:=` RHS 的 `&T{}`/`T{}`/`new(T)`/已知变量链，深度≤3，
  屏蔽绕圈）与嵌套匿名结构体字段类型。类型不可证明时保持歧义（不选第一个）；
  唯一候选沿用既有回退（接口方法目标记录的是静态接口类型，与局部具体类型
  不同不算矛盾——否则接口派发会全部失效）。

**测试**：`action_seq_call_identity_test.go`（包函数恢复、`err.Error` 不借用包
函数、receiver/遮蔽/嵌套三种实例调用、可证明类型消歧、未知 receiver 多方法
歧义、仅包候选不得选中）；集成 `integration/todo24_call_identity_test.go`
（真实 init → CLI：Entry 两处 `logger.Error`=log:Error 且 `err.Error` 无
aggregated/corroborated 证据；三个实例入口均为 `(Worker).Error`；Mermaid
不出现 `log:Error`）。

**边界**：未知 receiver + 唯一方法候选仍沿用旧回退（真实索引里接口方法调用
不建节点/边，故 `err.Error` 在夹具中是无候选 → unresolved）；函数值/工厂返
回类型走 §3.4 的专门路径，不在此处按名字猜。

## §150 todo24 §11.2：同包兄弟文件工厂 + 字段来源真实形态（2026-10-27）

**问题（三个真实 init 才暴露的缺口）**：
1. `funcReturnTypes` 只看**当前文件**：`Bridge()` 在 flow.go、`Build()` 在
   factory.go 时返回类型永远解析不到（裸函数名跨文件）。
2. `receiverFieldImpl` 用短路径 `.Type.field` 精确查 `function_field_summary`，
   而 SSA 真实写的是 `pkg.Type.field` 全路径 → **真实 init 下字段数据流从未命中**
   （单测因手写短路径摘要而假绿）。
3. `fieldWriteTypes` 只认 `x.Field = ...` 赋值，`&Service{Biz: Bridge()}`
   这种构造器字段写入不算 → 接口字段只能落回接口候选。

**改法**：
- `findFuncDeclInFile` 精确匹配顶层函数（方法不算）；当前文件有声明 → **只**分析
  该声明；否则扫同包目录（`seqPackageFilesOf`，按被分析文件定位包目录），
  多处声明/缺失 → unknown（不挑第一个）。AST 局部对象（`Build := runtimeFactory`）
  证明是函数值/类型时**不**回退包函数。
- 新增仓储查询 `GetFieldWritersBySuffix`（`field_path LIKE '%.Type.field'`）：
  精确短路径未命中时按后缀补查（请求内缓存）。
- `fieldWriteTypes` 增加 `&T{Field: expr}`（CompositeLit KeyValueExpr）来源。
- §3.2 配套：depth=1 先做"仅身份"消歧（`seqIdentityBeforeDepth`：场景守卫 →
  receiver 字段数据流 → DI → 局部变量 → 接口已证明实现），再按 depth 停止展开。

**效果**：`s.Biz.Run` 在 depth=1 即输出 `(Impl).Run`（field_dataflow，非候选），
depth=8 继续到 Sink；局部函数值遮蔽时保持 unknown。

**测试**：`action_seq_sibling_factory_test.go`（兄弟文件/当前文件优先/兄弟冲突/
缺失工厂/局部遮蔽）、`integration/todo24_sibling_factory_test.go`（真实 init →
CLI：depth=1 身份、depth=8 Sink、遮蔽反例）。

## §151 todo24 §9.1/§9.2：DI/AOP 在闭包内解析（八个同步流程 + 二十个流程全通）（2026-10-27）

**问题**：`(App).txInsert` 把存储回调写成闭包 `func(inner) error { return
a.Store.Insert(inner) }`。闭包展开时 `curRecvObj=nil / curRecvName=""`（"字面量
没有 receiver"），`receiverFieldSel` 因此失败 → `a.Store.Insert` 只能落回接口
候选（`(Store).Insert` 与 `(storeAOP).Insert` 二选一）→ `iface_ambiguous`，
§9.1 的"非空装饰器确定执行证明"与存储终点全部缺失（`store=-1`）。

**改法**：`seqValue` 记录字面量创建处的 `recvName/recvObj`（词法外层 receiver），
`literalSeqValue` 从 `req` 捕获，字面量执行时写回 `sub.curRecvName/sub.curRecvObj`
——闭包捕获的是**同一个** `a`（AST 对象身份不变），字段识别安全。

**效果**：`a.Store.Insert` → `(storeAOP).Insert`（`di` / `di-aop-wrapper`）→
`a.inner.Insert` → `(Store).Insert` → `(DB).ExecContext`；八个同步流程 16 个
（Source=7/19）子用例与二十个流程形态（含 JSON/Mermaid/SVG 一致性、分段流程）
全部通过；`FinishReview=0` 保持。

**测试**：既有 `TestTodo22SyncFlows` / `TestTodo22FlowForms` /
`TestTodo22FlowMatrixJSONMermaid|SVG` / `TestTodo22SegmentedFlow` 由红转绿
（此前 4 个套件长期红），integration 整包 `-count=1` 全绿（52.8s）。

## §152 todo24 §2：`--continue-segments` 分段续查深度前沿（2026-10-27）

**问题**：`sequence --code` 的 depth 是展开预算——depth=1 时只输出被调函数
的准确 ID + `stop.code=depth`，业务链（装饰器/回调/事务/存储）要人工顺着源码
再补接。提高 depth 重跑会把整棵前缀重算且无法区分"哪一段是追加的"。

**改法**（`action_seq_continue.go`）：
- **前沿登记**：停在 depth 的调用节点在构造结束时登记 `seqFrontier`，保存
  **请求值快照**（env/形参-实参绑定/receiver/文件上下文/场景条件）+ 防环祖先
  集合副本 + 恢复闭包。四种前沿：已证明符号（`codeSeqForSymbol`）、函数值回调
  （`seqExpandSingleValue`，保留字面量/具名与实参绑定）、RPC 服务端子树
  （`seqExpandRPCForward`，跨仓按 `RemoteRepo`）、AST 身份恢复目标。
- **续查循环**：每段对当前前沿展开"原请求 depth 层"，新前沿进入下一段；前沿
  按节点指针去重（回调+普通调用两层只算一次）；同步完成（不延后用被改写的
  环境）；跨段防环用祖先集合副本（自递归第二段即 cycle，不靠耗尽段数）。
- **记账**：`meta.continuation{segments_budget,segments_used,budget_stops,
  frontiers[]}`（逐段 call_file/call_line/target_id/repo/depth_reason/continued）；
  预算耗尽时保留原 depth 诊断并加 `continuation_budget` 诊断（明示"段数预算不是
  节点/内存硬上限"）。未启用时不输出该键、argv/config_hash 与旧行为一致
  （`seqConfigHash` 用 `*int + omitempty` 保持兼容）。
- **CLI**：`--continue-segments` 严格校验（缺值/非数字/0/负数/>128/非
  `sequence --code`）在**开库前** exit 2；合法值进入结构化 argv 与 config_hash。

**验收（真实 init→CLI，公开夹具）**：`integration/todo24_continue_test.go`：
depth=1 只有 First+depth；+16 段得到 Entry→First→Second→Execute→回调→Sink
（Sink 1 次/Wrong 0 次，覆写不污染旧绑定）；JSON 与 Mermaid 调用顺序逐步一致；
`--continue-segments 1` → budget_stops=1 + continuation_budget；DifferentEntry
两个 Execute 回调都展开；LoopEntry cycle=1/Wrong=0；`--scene kind=1` 只走
Sink 分支且保留场景依据、未知守卫保留互斥分支；DeferredEntry Sink×2 且
defer/async 标记保留；1ns 预算非零退出且 stdout 为空；证据 argv 含
`--continue-segments 3` 且 config_hash 与未启用不同；flowmatrix 联合夹具
depth=2 + 20 段仍保持 MakeFirst/Setup 顺序、First/Second 装饰器、AOP 包装器
→ Store.Insert → ExecContext、RPC 服务端 (AccountServer).Apply、ApproveTrace。

**边界（保留）**：HTTP 跨仓续接（§4.3 的 origin/handler 证明）尚未实现——
HTTP 调用点仍按原样停在未解析/外部诊断，不做自动续查；`Cleanup` defer 标记
与"外部事务回调"以本地 `tx.Run` 夹具等价验证（todo24 业务仓库原件不在本仓）。

## §153 todo24 §11.5：普通数据 range 内的只读回调保持来源（2026-10-27）

**根因（三处静默降级/误展开）**：
1. `seqRangeElems` 只检查值是否为 list：`for _, step := range steps`
   （`steps []int` 来自调用点字面量）被当成**函数列表**逐项展开 → 循环体画了
   两遍（重试间隔被画成必然执行两次）。
2. `seqEnv.mergePossible`（循环"可能不执行"）无条件把值降级为多候选 → 只读
   回调也被打上"多值未消歧"。
3. `Replace(&f)` / `for _, f = range others` 既不失效也不诊断 → 循环内仍沿用
   循环前的 `f`，继续执行原 Sink。

**改法**：
- `seqRangeElems` 增加 `seqListHoldsFuncValues`：元素必须都是函数值；空列表
  必须由声明类型证明是函数列表（`seqExprFuncTypedIn`）。普通数据列表退回
  普通循环（循环体只分析一次）。
- `mergePossible` 仅在值真的变化时降级：新增 `sameSeqValue`
  （kind + 字面量指针 / 符号 ID / 未知原因 / 列表逐项）。
- 新增 `seqInvalidateAddrTaken`（调用实参 `&f` → 函数槽降级未知）与
  `seqInvalidateRangeFuncSlots`（range 赋值目标是已绑定函数值 → 失效），
  在 `walkStmts`/`newSeqCallNode` 调用点应用。

**测试**：`action_seq_range_source_test.go`（只读保持、取址失效、range 赋值
失效、数据列表不按函数列表展开）；`integration/todo24_range_callback_test.go`
（真实 init → CLI：`f` 回调 corroborated + 准确 Sink + range/err==nil 条件 +
Sink 一次；去掉 defer 仍通过；三个反例 loop-overwrite / addr-escape /
range-assign-unknown-list 都不执行原 Sink）。


## §154 todo25 §4.3：标准 HTTP origin 证明与跨仓续接（2026-10-28）

**问题**：`query sequence --code` 对 `net/http.Get/Head/Post` 只按外部库分类
（`external_target`），HTTP 服务端 handler 从未进入时序树；同包不同文件的
`http_route` 节点 ID 用每文件自增 `route.1`，UPSERT 后只留一条（另一条注册
在真实 init 后静默消失）。

**改法**：
- 路由节点 ID 改为 `包:route.<仓库相对路径>@<表达式 offset>`（同包多文件
  唯一；既有 `routes.yaml` 的人工路由 ID 不变）。
- 新增 `seqExpandHTTPAt`（调用点）：
  - 识别 `net/http.Get/Head/Post` 与导入别名；URL 用既有场景字面量值流解析
    （支持形参/局部变量到达定义，调用后覆写不污染先前值）。
  - 动态/相对/HTTPS → `http_endpoint_unknown`；候选读取不完整/端口不符/
    workspace 外/注册无法证明 → `http_target_unproven`；两个满足证明的注册 →
    `http_target_ambiguous`；均不输出确定服务端子树。
  - origin 证明首版限定注册函数**直接语句** `HandleFunc(path, handler)` +
    `ListenAndServe(<字面量 addr>, nil)`，addr 与 URL host:port 完全相等。
  - 证明成立：证据 `source=http_server`、`reason=http-origin+method+registered-handler`、
    handler canonical ID/定义位置、`remote_repo`；depth=1 先保留身份再停 depth，
    并登记续查前沿（跨仓 resume 复用请求级仓库视图，外层统一关闭）。
- 请求级缓存：每仓库路由表 + 注册源码 AST（含读取/解析失败），不跨请求复用。

**验证**：`internal/action/action_seq_http_test.go`（endpoint 矩阵、端口不符、
非直接 Listen、歧义候选）、`internal/infrastructure/ast/adapter_http_routes_test.go`
（同包两文件 ID 唯一）、`integration/todo25_http_test.go`（双模块 workspace 真实
init → CLI：正例/浅查询/跨仓续查/workspace 外/动态 URL/两条注册均存在）。


## §155 todo25 §3.4：工厂返回实例的字段/方法续接（2026-10-28）

**问题**：`b, _ := Build(kind)` → `b.Run()→b.Step()→b.Get().Work()` 中
`b.Get()` 返回 `b.worker`，但时序展开只看到接口方法 `(API).Work` 的两个
候选（`first-of-2`），字段 setter 的具体实现与 `kind` 守卫全部丢失。

**改法**（`action_seq_factory_field*.go`）：
- `curRecvOrigin`：`b.Run→b.Step` 等直接调用展开时，按变量声明对象的赋值
  RHS 工厂调用 + 返回类型匹配记录"实例来自哪个工厂"，沿同 receiver 传递
  （不用同名变量/同类型全局借用）。
- `b.Get().Work`：解析 `Get` 方法体 `return <receiver>.<field>`（唯一字段），
  在工厂函数里扫描该字段 setter 的调用实参：类型来自 `rhsTypes`（`&One{}`/
  构造器），守卫来自所在 `switch case`/`if` 条件；每个候选生成互斥 `branch`
  子节点（`kind == 1` / `kind == 2`），父节点证据
  `source=field_dataflow` + `candidates=[(One).Work,(Two).Work]` + `ambiguous`。
- 保守失败：getter 非唯一字段返回、无工厂来源、fallthrough、返回实例被
  别名/取址逃逸 → 不使用字段证据（保留原接口候选诊断）；返回实例按
  `*ast.Object` 身份匹配，同名阴影/其他实例不借用。

**验证**：`integration/todo25_continuation_test.go` 的
`TestTodo25FactoryFieldContinuation` / `TestTodo25FactoryFieldNegative`
（真实 init → CLI，depth=24）。

**保留边界**：闭包捕获后修改、未知方法改写字段、嵌入提升方法真实 owner、
子类型未索引覆盖方法/多条提升路径、完整反例矩阵（todo25 §3.4 剩余项）。

## §156 todo25 §12：async 候选预算按关系强度分配（2026-10-28）

**问题**：`query async` 把 candidates 放进 map 后按 canonical ID 排序截前 200，
字母序靠后的真实调用邻居/同字段候选被通用 `A000...` 类型挤出；值来源摘要
仍对截断前集合逐函数查询（220 弱候选时 GetSymbol 约 600 次）。

**改法**（`action_async.go`）：候选带优先级（direct_call → field_identity →
type_scope → call_path → id_name），同级按 canonical ID 排序后截断；`selected`
集合供 `funcsForOrigins`/值来源摘要使用；`AsyncNode.candidate_reason` 记录
依据（不升级 verdict）；查询内 `asyncSymbolCache` 复用 GetSymbol（含失败，
不跨请求）。

**验证**：`integration/todo25_async_budget_test.go`（真实 init，210 个异类型
Id 候选 + ZCaller/ZConsume）、`internal/action/action_async_budget_test.go`
（GetFunctionFields≤201、GetSymbol≤404）。顺带修复 integration 大输出测试
helper 的 pipe 死锁（运行期间并发排空 stdout/stderr）。

## §157 todo25 §10.1：真实 worktree/submodule 构建身份（2026-10-28）

新增 `integration/todo25_build_identity_test.go`：父仓库提交公开模块后，创建
真实 `git worktree`（独立提交 HEAD）、本地文件型 submodule（HEAD 与父仓库
不同）、以及父仓库内无自身 `.git` 的相邻模块。连续 init 两次 + update 后，
注册表与 `build_metadata` 的 BuildID 相等且非空、两次 init 不同；HeadCommit
分别取自身 HEAD / 子模块 HEAD / 空；RegisteredAt 保持首次值。§10.2 的
adapter timeout/late emit 与 §10.3-F 的 CPU profile 二次启动由既有测试覆盖
（本轮复跑通过）。

## §158 todo25 §11.1：包级单例字段来源（2026-10-28）

**问题**：`NewService(){ return &Service{Biz: api.Get()} }` 中 `api.Get()` 返回
包级 `current`；真实 init 下 `s.Biz.Run` 在 depth=1 只到 `(API).Run`，
depth=8 退化为 `iface_ambiguous`——`funcDeclReturnTypes` 对 `return current`
只能看到 `api` 包内 `current = v`，无法把 writer 形参连到 `impl.init()` 的
`api.Inject(&Impl{})`。

**改法**：`action_seq_global_var.go` 在 `funcDeclReturnTypes` 的 RHS 为空时，
沿包内所有对包级变量的赋值取 RHS 类型；RHS 是 writer 形参时按形参下标找
writer 调用者，只接受 `init` 中的实参并取具体类型（独立 `seqGlobalSourceBudget=8`
层，不受展示 depth 影响）。`receiverFieldImpls` 返回全部具体实现；调用点
多个实现 → 保留候选 + `iface_ambiguous`，不选第一个。

**验证**：`integration/todo25_field_budget_test.go`（真实 init：depth=1/8
均 `(Impl).Run`、depth=8 展开 Sink；另一实现写者/无 init 写入不保留唯一
Impl）。

## §159 todo25 §5/§6：场景枚举跨包常量 + 未索引声明源码回退（2026-10-28）

- §5：新增 `integration/todo25_scene_test.go`，覆盖 `type Source int32`、本包
  常量、跨包 `dep.B` + `AliasB` 类型转换；真实 init 后 `Source=7` 只执行
  Check1–4，`Source=19` 执行 Check1–7。
- §6：新增 `integration/todo25_source_decl_test.go`。索引缺 alias/const/var
  节点时，`query symbol --include-source` 在 `SymbolDetail` 失败后回退到
  `SymbolSource`，JSON 只输出 `source`（`index_status=not_indexed`），不写
  伪节点；const/var 块保留整段正文与 selection 行号。

## §160 todo25 §6：离线依赖声明源码与失败矩阵（2026-10-28）

`integration/todo25_source_decl_test.go` 增加：离线 `replace ../tx` 依赖的
`query symbol --include-source` 输出 `location=dependency`、绝对 file、完整
正文，查询前后 go.mod 字节不变且不生成 go.sum；未知符号非零退出、stdout
为空、stderr 说明原因。

## §161 todo25 第五批五项（2026-10-28）

1. §2.5：`integration/todo25_continuation_test.go::TestTodo25CycleInboundCallbackContext`
   覆盖独立真实 init 输入：不同入站回调上下文都展开（Sink=1/cycle=0），同上下文
   递归 cycle=1/Sink=0。
2. §4.3：同路径两条证明注册保留歧义（`TestSeqHTTPOriginAmbiguous`）；同包不同
   文件路由 ID 唯一（`TestHTTPRouteIDsUniqueAcrossFiles`）。
3. §7.5：复跑 `TestTodo22FlowMatrixJSONMermaid` PASS（JSON/Mermaid 调用顺序与
   条件结构一致）。
4. §9.1：复跑 `TestTodo22SyncFlows` 16/16 PASS。
5. §9.2：复跑 `TestTodo22FlowForms` / `TestTodo22SegmentedFlow` PASS。

## §162 todo25 第六批：函数值装饰/列表核心边界（2026-10-28）

`integration/todo25_funcvalue_boundary_test.go`：`f = Wrap(f)` 工厂副作用恰一次、
返回回调在实际调用点执行、未调用函数零执行；`[]func{A,B}` + `append(C)` +
range 顺序执行 A/B/C；确定空列表跨函数 `Forward` 转发后 range 不执行元素。
分支内 append/覆盖的完整反例矩阵仍未覆盖。

## §163 todo25 §8：核心夹具逐项断言（2026-10-28）

`integration/todo25_core_fixture_test.go` 对 todo22 §8 完整夹具做真实 init →
CLI 断言：Source=7/19 的 Check 1–7 计数、Setup 恰一次、MakeFirst/First/Second
两层装饰、Store.Insert→ExecContext、ApproveTrace，以及 Second bypass/非 bypass
两条分支同时保留（不串行）。

## §164 todo25 §7.3：跨仓同名接口方法缓存隔离（2026-10-28）

**问题**：`ifaceImpls`（方法级结果）与 `ifaceImplTypes`（实现类型）的键只有
接口/方法身份。外层 workspace 请求若复用同一份请求缓存解析多个仓库，同名接口
（canonical ID 相同）会命中另一个仓库的实现候选；RPC 跨仓解析的 `another`
分支也只清了 `ifaceImplTypes`，漏了 `ifaceImpls`。

**改法**：
- 新增 `seqIfaceRepoKey(repoAbs, ifaceID)`：`RepoAbs` 非空时键为
  `<repo>\x00<ifaceID>`（空值保持旧键形态，单测/库内直调行为不变）；
  `ifaceImpls`（再加 `\x00<method>`）与 `ifaceImplTypes` 共用该前缀。
- `seqRPCServiceAcrossRepos` 的目标仓库子请求同时清空 `ifaceImpls`。

**验证**：
- `TestSeqIfaceCacheRepoIsolation`（unit）：两个仓库 DB 各自 `API → StoreA/StoreB`；
  同一 `req.ifaceImpls` 缓存下切换 `RepoAbs`，Insert 分别得到本仓实现，
  候选不含另一仓；Missing 不借用 Insert/SaveService；暖查询与冷查询逐项一致。
- `integration/todo25_iface_repo_test.go`：两仓各含 `API.Insert/SaveService`
  与 `Store`，真实 init + workspace 外层请求；主仓路径与 workspace worktree
  路径都落到本仓 `(Store).Insert`、`HitInsert` 一次、`HitSave` 零次，
  且两次查询的控制流（kind/label/actor/证据 ID+reason）完全相同。

## §165 todo25 §2.4：分支内 append/覆盖的函数列表（2026-10-28）

**问题**：`list := []func(){A,B}; if cond { list = append(list,C) }` 分支合并后
得到 `seqValueMulti`（两个列表候选）；`seqRangeElems` 只认单个列表 →
`seqRangeAmbiguous` 把整段 range 标为未消歧，**公共的 A/B 也被丢掉**（C 同样
不展开）。

**改法**（`action_seq_funcvalue_multilist.go`）：
- `seqRangeMultiListsValue`：只有全部候选都是确定函数列表（无 `why`、元素类型
  可证明）时才走新路径，否则保持原诊断。
- `seqRangeCommonPrefix`：按位置用 `sameSeqValue` 求公共前缀 → 按确定路径
  展开一次（顺序一致）。
- 差异尾部：每个候选一条 `branch` 节点（`Evidence.Ambiguous=true` +
  `candidates=[列表标签]`），分支内按该候选顺序展开；空尾部（条件未追加）
  不产生分支。分支环境走 clone 后 `mergeBranches` 合流。
- 预算：任一候选 >32 元素或公共前缀 >16 迭代 → 明确诊断，不截断。

**验证**：
- `TestSeqFuncValueConditionalAppend`：A/B 各一次，C/D 各恰一次且祖先链含
  ambiguous 分支；range 节点 = 2 公共前缀 + 2 互斥分支。
- `TestSeqFuncValueConditionalOverwrite`：无公共前缀 → A/B 各在一条歧义分支。
- `TestSeqFuncValueConditionalListBudget`：公共前缀 17 → 预算诊断。
- `integration/todo25_funcvalue_boundary_test.go` 新增真实 init 的
  `conditional-append`（A/B/C/D 均出现）与 `conditional-overwrite`（A/B 均出现）。

## §166 todo25 §3.4：工厂字段的嵌入/闭包/未知方法边界（2026-10-28）

**问题**：`b.Get().Work()` 的字段来源只认 `Box` 自身的方法与 setter；
`Box struct{ *Base }`（Get/Set 提升）、工厂内 `apply := func(v){ box.Set(v) }; apply(&One{})`
（闭包捕获后修改）、以及 `box.Rewrite()`（未知方法可能改写字段）都会丢证据
或错误沿用。

**改法**：
- `action_seq_factory_embed.go`：`seqMethodOwnerTypes`/`seqFieldOwnerTypes` 沿
  同包嵌入链解析方法声明与字段 writer；>1 owner（多条提升路径）保守放弃。
- `seqFactoryCallsWithClosures`：工厂体内局部闭包被**直接调用**时递归扫描，
  闭包形参按 `*ast.Object` 映射调用点实参类型（`seqClosureArgTypes`）。
- `seqFactoryUnknownMethod`：返回实例上的非已知 writer 方法/作为实参逃逸 →
  整批候选作废（不假设"没看到写入就没有写入"）。
- getter 类型解析同样按唯一提升 owner；保守失败保留原接口候选诊断。

**验证**：真实 init→CLI `TestTodo25FactoryEmbeddedPromotion`（两条 kind 守卫 +
One/TwoEvent 各一次）、`...ClosureCapture`（闭包内 setter + 守卫）、
`...UnknownMethodRewrite`（无字段证据、事件零次）；unit
`TestSeqFieldOwnerTypesMultiplePromotionPaths` 锁定多 path 返回两条供调用方放弃。

## §167 todo25 §3.3：DI 闭包注册/嵌入注解/未知改写（2026-10-28）

- **闭包注册**：`Setup(){ reg := func(){ c.Register("store",&Store{}) }; reg() }`
  ——`seqScanBootstrapBlock` 收集引导函数内局部闭包，顶层直接调用时递归扫描
  闭包体（仍不允许条件/循环内的注册）。
- **嵌入注解**：`diFieldKeyInPackage` 在自身结构体找不到注解时沿嵌入字段在包内
  查找（`Box{*Base}` 的 `Base.Store // @inject store`）；多个嵌入 key 不一致
  返回未知。
- **未知改写**：`action_seq_di_rewrite.go` 按同一容器变量（`*ast.Object`）收集
  注册 key；其它方法带字符串 key → 只失效该 key，不带 key → 失效该容器全部
  注册。`diFieldImpl` 对 invalid 返回 `why`，调用方保持 unknown。

**验证**：`TestTodo25DIClosureRegistration/DIEmbeddedFieldAnnotation/
DIUnknownMethodRewrite`（真实 init→CLI；正例证据 `source=di` 且实现执行一次，
未知改写后无 DI 证据、事件零次）。

## §168 todo25 §4.1：同行 RPC 消歧与注册实参类型断言（2026-10-28）

- `seqRPCForwardAt` 的线号回退不再"取第一条"：同行多条时按静态方法名过滤，
  唯一才命中（标 `aggregated`）；仍多/不匹配 → 未知。
- AST `emitMicroRegistration`：注册实参经 `expr.(I)` 时，实现类型取 `expr`
  的静态类型（支持 `container.Get().(pb.XHandler)`），handler 短名仍按注册
  实参静态接口类型。
**验证**：`TestSeqRPCForwardSameLineDisambiguation`（unit：同名多服务未知、
不同方法唯一命中）；`TestTodo25MicroRegisterTypeAssertion`（真实 init→CLI
续到 `(AccountServer).Apply`）。

## §169 todo25 §6：多模块包身份/标准库失败矩阵（2026-10-28）

`TestTodo25SourceMultiModuleIdentity`：根 module + `a`/`b` 两个嵌套 module，
`a/pkg` 与 `b/pkg` 同名 package 的声明分别定位到 `a/pkg/x.go`/`b/pkg/x.go`；
用 `example.com/a/pkg` 查只存在于 b 的符号必须失败且 stdout 为空。
`TestTodo25SourceStdlibFailure`：`symbol:go:fmt:Println` 明确报"标准库不提供
源码输出"、非零退出、stdout 空。symlink 逃逸/路径穿越沿用既有单测。

## §170 todo25 §8：Insert 错误路径后继精确断言（2026-10-28）

`TestTodo25CoreFixtureAssertions` 不再只数 `ApproveTrace` 出现次数：在 Entry
顶层步骤中定位 `err != nil` 分支，断言其子树不含 `ApproveTrace`；`ApproveTrace`
位于该分支之后，且其后的顶层步骤只能是 `return`（错误路径已提前返回）。

## §171 todo25 §13：运行时快照 v1/v2 与 SQL 读取（2026-10-28）

**新增能力**：`query sequence --code --runtime-data <path>`（CLI 只传路径，验证/解析在
action；开库前先 `ValidateRuntimeData`）。
- **输入**：`runtime_snapshot*.go` 严格解析。v2 五部分（sources/bindings/
  observations/scope+coverage/provenance）与 v1 归一化到同一 `RuntimeSnapshot`；
  递归重复 JSON 键、未知结构字段、重复 id/binding/observation、缺 complete、
  rows 缺失/null、越界/额外/类型不兼容列、非 RFC3339、8MiB/50000 行都拒绝。
  v1 `context.region` 只作样本标签，不写代码变量。
- **消费**：`runtime_eval*.go` 从入口做**轻量符号执行**（字面量/局部 const/
  形参绑定/返回多路径/Scan 成功与失败两状态），保留返回值与错误相关性；
  SQL 用 vitess 结构化解析（表/SELECT 列/WHERE eq/in），按 scope 覆盖与
  coverage.complete 选 observation、按查询谓词筛行；QueryRow+Scan 写目标
  变量并产生 `err != nil` 的真/假两状态；静态/--scene 优先，运行时只补
  unknown 分支。集合路径支持 `QueryContext + rows.Next/Scan + make(map) +
  append + range map`。
- **证据**：`SeqEvidence.Runtime`（snapshot_hash/source/table/query/args/scope/
  rows/scan_target/observed_at/revision）；`config_hash` 含快照内容 hash，
  规范化 argv 含 `--runtime-data`；Mermaid/文本共用同一棵树。
- **验证**：`integration/todo25_runtime_{scalar,feature,collection,edge}_test.go`
  真实 init→CLI：v1/v2、node=2/3/4、scope 不覆盖、complete=false、
  binding 错、重复行、缺快照、TwoReads/Rebind/RunChecked 返回相关性、
  feature alpha/beta/gamma、集合 2/1/0 元素、非法输入开库前失败。

## §172 todo25 §13.4：生成 DAO/动态 SQL、集合与多轮审核（2026-10-28）

- **生成 DAO/动态 SQL**：轻量符号执行新增 `rtDB`（绑定全局 `*sql.DB` 或结构体
  字段）、结构体 keyed 字面量/`&T{...}`、工厂返回具体类型、方法调用
  （`(DAO).QueryByFilter`，含接口变量持有具体 DAO 时按值的真实类型解析）、
  `sql += ...` 字符串拼接、`[]any` + `append` + `args...` 展开、`strings.Repeat/
  Join`/`strconv.Itoa`、`make(map)`/`append`/range map、多列 `Scan`。
- **状态保持**：`cloneRuntimeState` 深拷贝 rtRow/rtMap/rtSlice——此前成功/失败
  状态共享 map，Scan 多目标时成功值被失败状态的 unknown 覆盖。
- **多轮审核**：`Load` 返回 `(Cfg,error)`，`Audit` 按配置行 `Enabled/Auto`
  条件决定 Finish/Auto；两行配置不等于两次 Finish，未知 node 保留未知。
- **验证**：`TestTodo25RuntimeGeneratedDAO`（2/1/0 元素、动态 SQL、接口传播、
  不完整范围）、`TestTodo25RuntimeFeatureCollectionDAO`（tenant/feature 二/一
  元素）、`TestTodo25RuntimeMultiRoundAudit`（node2/node3/未知 node）。

## §173 P1-11 摘要/索引整数化收口 + P3-10 precompute 进度统一（2026-10-28）

### P1-11a `summary`/`summary_origins.function_id` → 整数代理键

- **结构**：`function_ref INTEGER NOT NULL`（FK → `nodes(id_int)`，ON DELETE
  CASCADE）+ UNIQUE 键改 `function_ref`。canonical ID 不再在摘要表里存一份
  （go2o：`function_field_summary` 4.80→2.99MB、其 UNIQUE 索引 3.95→2.08MB）。
- **写路径**：`resolveSummaryRefs`（同事务批量 `SELECT id, id_int`，与 Q254c
  边端点同一手法）先解析再插入；解析不到 = 跨批依赖 → `FailedSummaries`/
  `FailedOrigins` 延后重试（与原 FK 冲突路径同语义，go2o 实测无残留失败）。
- **读路径**：canonical 只在边界解析——`GetFunctionFields`/`TraceBackwardIndirect`
  先 `nodeRef(funcID)`（未索引函数按"无摘要/无来源"返回）；全表导出
  （`AllSummaries`/实体分组/`GetFieldWriters*`）JOIN nodes 还原 canonical。
- **旧库**：`verifySchema` 缺 `function_ref` → 报错并提示 reindex（摘要表是
  派生数据）；`materialize` 列清单同步（`function_ref` 随 `id_int` 原样搬）。
- **测试**：`p1_11_summary_ref_test.go`（结构/FK/旧库提示/往返/延后重试/
  级联删除）；`detcheck.sh` 与 integration determinism dump 改为 join nodes
  （`id_int` 与插入顺序相关，直接比会假红）。

### P1-11b 删 `idx_nodes_func_id`，改 nodes.id 前缀范围扫

- **不变量**：带 `func_id` 的**函数内节点**（ssa_value/parameter/field_access）
  ID 一律 `funcID + "#" + slot`。范围谓词 `id >= funcID+"#" AND id < funcID+"$"`
  与"ID 以 funcID+'#' 开头"等价（BINARY 字节序：`#`=0x23 < `$`=0x24，`$` 不是
  合法 ID 字符）。
- **守卫**：`SaveBatchStats` 写节点时校验（`validateFuncIDPrefix`，fail-closed）
  ——违反会让范围查静默漏节点。`external_summary` 的 `func_id` 是"算出摘要的
  调用方"（本就可以不是 ID 前缀），不套用该不变量（go2o 实测仅 14 行此类）。
- **改写点**（8 处谓词）：`repo_trace.go`（backward 锚点/间接写链 IN→OR 区间/
  forward 三个锚点，其中 `func_id=? OR origin_kind='global'` 拆成独立 UNION
  分支避免 OR 破坏索引选择）、`repo_flows.go`（锚点 + 双向递归步）、
  `rg_sql.go`（同函数桥改 `n1.func_id||'#'` 运行时边界）。
- **计划**：`EXPLAIN QUERY PLAN` 锁死——ssa_value 锚点与 rg_sql 桥走
  `sqlite_autoindex_nodes_1 (id>? AND id<?)`（`TestFuncIDPrefixRangePlan`）；
  field_access 锚点仍走 `idx_nodes_field_path`（部分索引，已断言）。
- **删除**：DDL/bulk load 清单去掉该索引；Open 时幂等 `DROP INDEX`（旧库自动
  释放 9.9MB，不递增 SchemaVersion——删索引不改表结构）。

### 实测（go2o 同一源码 + 清空 `.codeintel`，HEAD 二进制 vs 本提交，workers=8）

| 指标 | HEAD | 本提交 | 变化 |
|---|---|---|---|
| 逻辑页（dbstat 合计） | 113.4MB | **99.3MB** | −14.1MB（−12.4%） |
| DB 文件（VACUUM 后） | 118.9MB | **104.1MB** | −14.8MB（−12.4%） |
| 节点/边 | 121331/137111 | 121331/137111 | 相同（跳过边 561 相同） |
| 产物（nodes/edges/摘要 canonical） | — | — | 逐行全等（键序归一化） |
| `trace ad_data.ad_id` 三次 | 3.20/3.13/3.14s | 3.15/3.13/3.17s | 无回退 |
| `scripts/detcheck.sh go2o 8` | — | 冷1/冷2/暖 四类产物全等 ✓ | — |
| 全量构建耗时（go2o，清库） | 4.899s | 4.878s | 无回退 |

集成：`go test -tags integration ./integration/` PASS（69s）；`go test ./...` 全绿。

### P3-10 `precompute relations` 进度统一到 `domain.Progress`

- `Repo.PrecomputeAllRelations(progress domain.Progress)`：加载关系图后
  `Begin("relations", 0, total)`（真实分母，不编假数）、逐表 `Advance`、
  defer `End`（带最终 err）；`nil` → `NopProgress`（serve 后台任务静默）。
- action 签名随之改为 `PrecomputeRelations(progress domain.Progress)`；CLI
  `precompute relations --progress auto|plain|none` 用 `internal/progress`
  （**只写 stderr**，与 init/update 同一渲染器与 plain 格式
  `[relations] 步骤 relations（1.1s）`），删除原 stdout 上的 `\r计算关联中 X/Y 表`。
- 测试：`TestRelationProgressFlow`（Begin total/Advance/End/nil 不 panic）、
  `TestActionsPrecomputeRelations`（action 编排注入 Progress）；真实 CLI
  `--progress plain` 实测 stdout 只有结果、stderr 一行步骤；`--progress none` 静默。

## §174 todo26：调用求值/续查兼容/HTTP 分步/U 项边界（2026-10-29）

本轮按 todo26 文件逐项实现，先写测试再改实现；每项单独提交（pre-commit 跑
`scripts/verify.sh --changed`）。**未完成项如实列在最后**，不宣称已交付。

### 已交付（生产代码 + 回归）

- **U05 SQLite 文件 URI**：`dbDSN`/注册表/`LatestCommitSHAFromPath`/`materialize
  ATTACH` 统一走 `sqliteFileURI`（`url.URL{Scheme:"file",Path:abs}`）——`#`/`?`/`%`/
  空格不再被当成 URI 片段/参数/转义。回归：`file_uri_test.go`（含 `repo#one` vs
  `repo#two` 不串库、连续重开、WAL/外键/busy_timeout 保持）。
- **U01 规范化 scope 判重**：v2 快照 IN 值去重 + 稳定排序（`normalizeRuntimeScope`），
  判重键带类型前缀（int 2 ≠ string "2"）。**todo29 T19b 调整**：相同规范化
  scope 的观测不再在加载阶段拒绝（保留两份，读取端只在恰好一条完整观测可回答
  查询时使用，多条 → `ambiguous_observations`）——避免重复有效观测被误报成
  输入错误，也不会拼接部分观测。
- **U02 状态预算不静默截断**：`capStates` 超 64 → `runtime-data: analysis state
  budget exhausted (64)`（不丢尾部状态继续排除分支）；`rtEval` 接入 ctx（执行中
  取消 → `ErrSeqCanceled`、无半棵树）。
- **U06 未知实例来源不借唯一实现**：接口字段无写入/DI 证明 → `unknown_receiver`
  （`Ambiguous` + 空 SymbolID，不展开实现、不计确定执行）；渲染参与者标
  「实例来源未知」。正例（DI 注册/工厂 setter 证明）不受影响。
- **T01 调用求值顺序**：defer/go 的实参在当前流程求值（`defer Use(Build())` 的
  Build 立即执行，延迟/异步标记只加在被调度的调用）；AST 身份恢复的调用补参与者
  类型（与索引边路径一致）。
- **T08 场景常量归一化**：整型/字符字面量归一化为十进制（`0x4` → `4`；`'a'` →
  `97`），十六/八/二进制、下划线一致；回归矩阵覆盖 iota/别名常量、遮蔽、越界转换、
  布尔短路顺序。
- **T11/U07 HTTP 传输与 handler 分步**：调用点保留 `net/http:Post` 身份
  （verdict=corroborated），handler 作为子步骤 `HTTP POST <url>`（canonical ID +
  origin 证明），handler 内部调用的发送方是 handler 节点自身（无空发送方）；
  `SeqEvidenceHTTPServer` 纳入 verdict 判定。
- **T12 兼容续查入口**：`CodeSequenceRequest.Continue *SeqContinuationOptions{MaxSegments}`
  归一到 `ContinueSegments` 引擎（互斥、1–128、同步续接、`extra_expansions` 计数）；
  身份变化保留原前沿并标 `identity_changed`；兼容入口进入 `config_hash`；CLI
  `--continue-segments` 补「后接 flag」用例。
- **T13 声明源码**：type/const/var 统一输出整组 `GenDecl` 正文（`type ( … )`），
  selection 指向所选项；`SymbolSource.Package`；未索引路径 JSON 顶层
  `file/id/index_status/kind/line/name + source`；`SymbolID`/`Target` 双入口
  （不一致即失败）。
- **T14 运行时边界**：链式接收者调用先展开（`DB.QueryRowContext(...).Scan` 两级，
  DB 参与者恢复 `sql.DB`）；取址实参跨调用使标量证明失效（`rewrite(&enabled)` 后
  两分支都保留）；解释器步数预算 10000 + 深度 16（耗尽即失败）；`LoadRuntimeData`
  兼容入口；`--runtime-data` 重复/空值/后接 flag 开库前拒绝。
- **T15 async 缓存与截断提示**：截断 detail 对齐
  `direct_call/field_identity/type_scope/call_path/id_name + canonical ID`；边界证明
  解析缓存（请求内成功/失败都缓存，下一请求重新读取）。
- **T16 路由投影/接口邻接**：`GetRouteRegisterNodes` 一次投影（grpcRoutes 复用，
  不再每服务查属性；同名未注册 helper 不成路由）；可取消
  `GetInterfaceImplements`（整数邻接、只取 implements、稳定排序、未知接口空集）；
  `idx_nodes_grpc_service`/`idx_nodes_registers_service` DDL 单一定义（schema 与
  bulk_load 共用）。
- **T17 构建身份与取消**：`acquireWorker` 抢槽前检查取消；注册台账 BuildID/commitSHA
  用本次构建身份（无自身 git 的相邻模块保持空 commit，worktree 用自身 HEAD，重建保留
  `RegisteredAt`）；新增独立 `emitUnlessCanceled` 包装器（未接入生产发射路径）。

### 全量交付补充（第二轮：T02–T10 / U03 / U04 / T12 / T14 / T18）

- **T02/T03 函数列表回调路径**：`range` 函数列表渲染为
  `callback list path`（Scene taken，理由 source-callback-list）+
  `item i/N` 逐项循环；列表元素调用与其内部调用 verdict=corroborated；
  支持 `list...` 转发、`append`、确定空列表（零元素、不生成分支）、
  未知列表（明确诊断，不当空列表）、路径上限 16 / 元素上限 32。
- **T04 构造器/单例/字段来源**：接口返回的**单一具体 return 来源**才采纳
  （多来源回退声明接口）；包级单例未知写者使结论失效（哨兵）；
  builtin `new(T)` 来源；`Get().Work()` getter 具体化（唯一具体类型），
  来源未知时 `unknown_receiver`（不借唯一实现）。
- **T05/U07 工厂字段续接**：局部变量携带工厂来源（Run→Step 不丢失）；
  守卫分支（kind==1/2）各有准确 `(One/Two).Work` + `kind` 守卫；
  候选实现节点带稳定参与者（无空发送方）；无 default/未知方法改写/
  接口类型 setter 实参 → 拒绝旧证明。`funcDeclReturnTypes` 对接口返回值
  改为"唯一具体来源才采纳"。
- **T06 DI 字段注入契约**：`/*@Inject(name=worker)*/`（同行块注释按位置
  解析）、`RegisterBeanByType(key, reflect.TypeOf((*T)(nil)))` 注册、
  容器自身 `GetBean` + `FieldByName` + `Set` + 注解读取的四步同函数证明；
  动态 key / 非 init 注册 / 契约缺失 → 未知；反射容器依据统一标
  `di-field-registration`（含注册点与注入代码位置）。
- **T07 未验证实现候选**：多实现接口调用展开为互斥
  `alt unverified implementation: <id>` 分支（每候选 ≤2 层、最多 12 个，
  父候选列表保留全部，`candidate_depth/candidate_budget` 记录），后代
  `candidate=true`（不计确定执行）、禁止自动续查。
- **T09 micro 注册实参工厂证明**：`c.Get().(pb.Handler)` 沿工厂函数体
  **全部第一返回槽**的唯一具体具名类型证明实现；含 nil/接口/不一致返回
  → 不产生唯一注册证明（E-T09 反例）。
- **T10 外部依赖回调边界**：形参按外部函数自身签名重绑定（不继承调用者
  同名参数）；外部包定位/失败均请求内缓存（`timing.external_loads`）；
  ctx 取消中止 go list 与目录解析。
- **U03 运行时集合/动态 SQL/model-tag**：条件拼接 SQL（`q +=`）可求值、
  `IN (?,?)` 参数展开、多列 `Scan(&a,&b)`、`map[K]V` 分组与索引；
  review_config(int 键) 与 feature_flag(string 键) 同一实现（无业务名
  特判）；`make(map)` 完整空 → len=0；不完整/错绑定/范围不符 → 两分支保留；
  `reflect.TypeOf/Field/Tag.Get` 链解析（E-U03：Manual=1/Auto=0/Failure=1）。
- **T14 scope 覆盖方向（规则修正）**：observation scope 的每条限制必须被
  **查询蕴含**（全表 observation 覆盖任意查询；`region=ID` 覆盖
  `region+node`；`region+node` 不覆盖只查 region）。
- **U04 持久化边界**：INSERT/UPDATE 字面量的表/列写进调用诊断，明示
  "参数值来源/跨入口顺序未证明"，不凭配置把 Submit 连到后续人工审核；
  FinishReview 的 kind 分支与读取调用保留。
- **T12 候选后代不续查**：`inCandidate` 时前沿登记 no-op（单测）+
  init→CLI 断言候选后代不进入 continuation frontiers。

### 保守边界（按 todo26 要求作为"未证明"输出，不是缺失实现）

- **U03 生成器框架 SQL**：只支持"源码内字符串拼接 + 字面量"的可静态证明
  路径（条件 `q +=`、`IN (?,?)`、`list...`）；外部 DSL/反射构造 SQL 保持
  unknown——规范明确"不能新增配置表达式"，故不扩展。
- **U04 跨入口整合**：只输出持久化边界（表/列 + 参数来源/跨入口顺序未证明）；
  Submit→两次人工 FinishReview 的顺序与同记录身份未被建模（夹具本身不足以
  证明，规范要求作为边界输出，禁止用配置条数推算次数）。
- **T09 外部依赖生成的客户端桩**：仓库内生成桩按源码解析
  `NewRequest`/`Call` 对与工厂返回（E-T09 正/反例）；依赖内的桩走 T10 的
  local replace 离线路径，不做无源码的反射猜测。
- **T12 同一预算停止前沿只计一次**、**T14 机器字长保守范围**：沿用既有
  实现与测试（未另写扩展用例，但代码路径已覆盖）。

### 本轮踩坑

- **文件行数门槛会拦住"只加 3 行"**：`action_seq_walk_call.go` 恰好被推到 300+，
  必须把整块逻辑（场景守卫选择 / 未知接收者）拆到 `action_seq_walk_impl.go` /
  `action_seq_unknown_receiver.go`——拆分时注意 import 重复（`time` 两次）与移出后的
  未使用 import。
- **U06 与既有 DI 正例冲突**：`seqTryDIAndLocalVar` 在字段分支之后执行——不能一发现
  "无写入证明"就返回，必须先让 DI/局部变量证明有机会命中，否则 todo10-3 的 DI 用例
  全红。最终实现：先记 `unknownField`，DI 未命中才落 `unknown_receiver`。
- **`--continue-segments` 后接 flag** 原本也会被当数值解析失败（`--evidence` → 需要整数），
  行为正确但缺显式回归；补用例而非改实现。
- **旧的 `/tmp/ci` 二进制导致"改动没生效"的误判**（U06 第一次验证）：改完必须
  `go build -o /tmp/ci` 再跑夹具（与 R37 同一坑）。
- **tests 引用 `Evidence.Verdict(...)` 这类臆造方法**会直接编译失败——证据 verdict
  统一由 `seqEvidenceVerdict(ev)` 计算。

## §175 todo27 U06：未知实例来源的剩余入口（2026-10-30）

对照 `todo27.txt` U06：未知 receiver 判定要接到 getter、包级单例、普通接口
形参/别名、接口根入口与续查路径；先验证实例来源，再用 implements。

### 实现

- **实例来源闸门**（`action_seq_instance_source.go`）：`seqReceiverInstanceUnknown`
  在所有正向证明（场景守卫 / receiver 字段 / DI / 局部变量 / getter / 工厂
  字段 / RPC）之后、`InterfaceMethodImpl` **唯一实现回退之前**执行。接收者
  为形参 / 形参别名 / 未知返回值 / 包级变量 / 无初始化局部变量时 →
  `unknown_receiver`（保留接口身份，不展开实现）。depth>1 与 depth=1
  （`seqIdentityBeforeDepth`）共用同一口径——续查前沿不再从"唯一实现"
  产生确定身份。
- **形参的调用点证明**（`seqParamInstanceProven`）：形参不是一律未知——
  当前函数**全部已索引调用点**在同一实参位置给出同一个具体类型来源
  （`Run(&Store{})`、构造器）时来源成立；无调用点（查询入口）/ 多来源 /
  实参来源未知 → 未证明。既有跨仓隔离回归（`todo25_iface_repo_test`）因此
  保持：`Entry(){Run(&Store{})}` 仍具体化到本仓 `(Store).Insert`。
- **字段写者来源不完整**（`receiverFieldImplsEx` + 未知写者哨兵）：
  `fieldWriteTypes` 遇到形参/未知调用 RHS 时追加 `seqUnknownWriteSource()`
  ——构造器写具体类型 + setter 写形参（混合写者）不再被当作唯一来源。
  `Mixed.biz` 由具体 `&One{}` + `Set(v API)` 写入 → `unknown_receiver`。
- **字段写者扫描范围 = 写者函数体**（此前是整个文件）：同一文件里
  `Mixed.Set` 的 `s.biz = v` 会把哨兵写进 `Known.biz` 的来源证明，导致
  正例 `KnownEntry` 退化成 unknown。改为先按 `LineStart` 定位 `FuncDecl`
  再 `ast.Inspect(fd.Body, …)`。
- **方法 getter 返回字段**（`seqExpandFactoryFieldCall` 无工厂来源分支 +
  `seqGetterFieldImpls`）：`s.Get().Work()` 在 `origin==""` 时读 receiver
  字段写入证明——无写入/未知写者 → `unknown_receiver`；单一具体写者 → 展开；
  多写者 → 互斥候选。depth=1 走 `seqGetterFieldImpls` 得到同一身份。
- **接口根入口不外推实现**（`codeSeqIfaceEntryRoot`）：`(API).Work` 作为
  查询入口（无方法体）时，实现方法只作为 `alt unverified implementation`
  **候选子树**（`candidate=true`，不计确定执行、不参与自动续查）；根节点
  带 `interface-entry` 依据 + `iface_ambiguous` 诊断。普通无方法体节点
  （非接口/无实现）仍返回 nil，保持"回退索引调用链"的旧行为。
- **包级单例未知注入**（`seqParamCallTypes`）：writer 形参的场景此前只认
  `init` 调用点，非 init 调用者被跳过；现在追加未知写者哨兵——`Inject`
  既被 `init` 调用、也被运行时函数调用时，`Get().Work()` 不再确定。

### 验收（E-U06 夹具，源码→init→CLI）

`integration/todo27_u06_test.go`（真实 init，9 个目标，depth 1 / 12）：
前七项（Getter/API 根/Empty/Mixed/Local/Parameter/Singleton）无确定
`Hit`（unknown_receiver 或未验证候选）；`KnownEntry`/`KnownLocal`
`Hit=1`；接口根入口 JSON 带 `"candidate": true`。既有 E-T01…T14 正例
逐字对照无变化（12 个夹具 mermaid 输出 diff 为空）。

### 边界

- 形参调用点证明只认"全部已索引调用点同一具体来源"；跨仓/动态调用
  仍未知（`GetCallers` 上限 16，超限保守放弃）。
- 接口根入口的候选子树深度沿用 `seqExpandCandidateBranches`（≤2 层）。

### 本轮踩坑

- **"唯一实现"回退不能一刀切关掉**：首版在派发前无条件拦形参 → 既有
  多候选诊断（`iface_ambiguous` + 候选列表）全部退化成 unknown（5 个
  测试红）。正确位置是**唯一实现分支之前**：多候选保留候选集合，单实现
  才要求实例来源。
- **字段写者扫描必须限定函数体**：整文件扫描把同名 `.field` 写者的未知
  哨兵串到别的类型（`Mixed.Set` 污染 `Known.biz`），正例静默退化。
- **接口方法节点的 `line_start` 可能是 0**（SCIP 虚拟符号）：证据行输出
  `flow.go:0` 无意义——无行号时只给符号 ID。

### §175 追加：T01 局部闭包的取址逃逸（2026-10-30）

- `seqValueOfExprDepth` 的标识符分支在 env 命中后检查当前函数体内是否对该
  AST 对象取址（`&f`）：取址后指针写入（`*p = func(){…}`）可以改写回调，
  旧绑定失效 → `unknownSeqValue("…取址逃逸…")`（`func_value_unbound`），
  不接原回调、也不猜测新回调。
- 回归 `integration/todo27_t01_test.go`（真实 init → CLI）：嵌套实际回调
  Hit=1 且无假 cycle；调用前覆盖只用新绑定；闭包捕获的后续改写执行新来源；
  未执行字面量不展开；retry 内回调仍绑定；取址逃逸无确定执行；真正递归
  `cycle` 停止。E-T01 `defer Use(Build())` 求值顺序输出逐字一致。
- 递归键 `seqVisitKey` = 仓库 + 符号 + `callbackCtx`（字面量/函数名 +
  绑定站点文件:行 + 声明对象），不含剩余 depth——嵌套同源回调不误判环。

## §176 todo27 T02/T03：函数列表跨帧 + 条件装饰器（2026-10-30）

### T02 命名函数列表

- **纯内建不产生调用节点**（`seqPureBuiltinCall`）：`append/len/cap/copy/make/
  new/delete/close/print/println/complex/real/imag/clear/min/max`（未遮蔽）
  不是图里的函数调用——此前 `l = append(l, B)` 会落一条"函数值参数在未解析
  调用中逃逸: B"的假诊断。
- **列表元素统一走函数值求值**：复合字面量元素现在支持方法值
  （`[]Fn{s.M, A}`、`(&S{}).M`）——`seqMethodValue` 对非标识符接收者按
  **类型来源**（复合字面量/构造器/括号）解析，标识符仍要求同一声明对象。
- **`Run(l...)` 多候选列表**：变参绑定保持多候选边界（不包成
  `list(1)[multi]`），交给 `seqRangeMultiListsValue`——公共前缀确定执行、
  差异尾部 `range 列表候选 i/N` 互斥分支（不带候选标记的前缀仍是确定执行）。
- 回归：`integration/todo27_t02_test.go`（命名 slice / 方法值 / 别名 /
  覆盖 / 空列表 / 兄弟分支 append / builtin 假诊断）。

### T03 条件装饰器

- **工厂条件返回按 guard 裁剪**（`seqReturnValuesOf` 改为语句路径遍历）：
  `if cond { return X }` 的 return 带 `cond`，guard 子句（body 必然 return）
  之后的语句带 `!cond`；`Wrap(false, Hit)` 只走 `return f`，包装闭包链
  （GuardedA/B）不再被当"另一条可达链"。实参/常量由 `sceneValueOf`
  （字面量/内置转换/包内常量/跨包常量）提供，未知实参保持多候选。
- **裸布尔条件参与场景判定**（`Scene.matchBoolValueCond`）：`if enabled`
  在实参/常量已知时 Taken/Excluded（此前只支持比较表达式，恒 unknown）。
- **字面量展开键含捕获环境**（`seqLitVisitKey`/`seqEnvCaptureKey`/
  `seqValueVisitKey`）：同一 AST 字面量（工厂 return 的
  `func(){process()}`）在不同绑定下是不同回调实例——`Use(Use(Hit))`
  不再被误判 cycle；键确定性（对象名 + 值身份 + 有界递归），不含指针/剩余
  depth。
- 回归：`integration/todo27_t03_test.go`（条件返回原回调/包装闭包、
  多层同名包装、多层 guard 互斥链、捕获改写新来源、未知改写 unbound）。

## §177 todo27 T04：未知返回与全部来源（2026-10-30）

- **未知 return 使具体证明失效**：`seqTraceReturnSources` 对无法解析的
  return（`nil`、未解析调用、形参）追加未知写者哨兵（包级变量 return 除外，
  由 `seqGlobalReturnTypes` 证明）；`seqFactoryCallReturnSources` 把"退回到
  声明接口"的来源（`funcDeclReturnTypes` 的 decl 回退）也按未知处理——
  不能因为还有一个具体 return 就当唯一实例。
- **类型转换按实参来源**：`rhsTypes` 对 `T(x)`（Fun 是类型对象/`*T`）取
  `rhsTypes(x)`——`current := API(&Two{})` 解析为 Two（此前回退到全库实现
  候选 One/Two）；转换本身也不再产生"未解析调用"节点。
- **工厂调用接收者 + 守卫**：`FromField(kind).Work()` 先走
  `seqExpandFactoryCallReceiver` → `seqFactoryCallReturnSources`（if/switch
  守卫 + `seqCalleeArgLiterals`），已知实参只保留可达 return
  （`FromField(1)` → One）；未知实参保留 unknown 边界。`switch` 无 default
  且各 case 返回时，后续语句带 `tag != case 值` 守卫。
- **对象隔离**：`NewBoxA().Get().Work()` 的 getter receiver 类型取构造器
  返回（唯一具体类型），字段写入证明按 `.BoxA.biz`/`.BoxB.biz` 分别查——
  同一请求内两个对象的 getter 不串用缓存/来源。
- 回归：`integration/todo27_t04_test.go`（未知 return / 混合写者 / 局部
  遮蔽 / switch 守卫 / 两对象 getter / init 唯一写者正例）。
- 边界：包级单例的**非 init** 写者（运行时 `InjectCond(true,&One{})`）仍是
  unknown——写入是否发生缺少调用证明（保留守卫但不升级为确定）。

## §178 todo27 T05：局部实例字段的顺序敏感到达定义（2026-10-30）

- `seqLocalInstanceFieldValue`（`action_seq_local_instance.go`）：从局部实例
  声明（`box := &Box{}`）按**源码顺序**走到读取点，记录最后一次字段写入
  （直接赋值/已知 writer 方法实参）；`EntryOverwrite`（先 Two 后 One）→ One、
  `EntryRepeat`（重复 setter）→ 最后一次的 Two、`EntryOther`（两个对象各自
  setter）→ 各自来源。
- 失效（unknown）：取址逃逸（`&box`/`*p=`）、未知方法调用（可能经 receiver
  改写字段，只读 getter 例外）、条件分支内写入（执行未证明）、实例重绑定。
  读取点之后的语句不参与（调用后修改不倒推）；单行多语句夹具用**语句结束
  位置**判断是否包含读取点。
- `localVarImpl` 增加对象身份（`localVarImplObj`）+ 只扫 `req.curBody`——
  此前按名字扫整个文件，`EntryOther` 里的 `b := &Box{}` 会被 `Step` 的
  receiver `b` 借用（other receiver 串源）。
- `curRecvFields` 沿调用链传递（Run→Step→Get）——`Step` 的
  `b.Get().Work()` 使用调用点之前最后一次 Set 的实参类型；工厂路径
  （`curRecvOrigin`）不受影响。
- 回归：`integration/todo27_t05_test.go`（覆写/重复/多对象/逃逸/未知方法/
  无 default switch/E-T05 守卫正例）。

## §179 todo27 T06/T07：DI 容器契约 + 调用身份先于 depth（2026-10-30）

### T06 DI

- **容器身份**：`seqDIReg.container` 记录注册调用接收者（`di.Container` →
  `Container`）；`seqDIContract.containers` 记录注入代码 `GetBean` 的接收者
  ——两者不一致 → 明确 unknown（错误容器不再被接受）。
- **变量级注入链**：`seqDIContractInFunc` 用污点标签（annotation / bean /
  field / bean_value / field_value）沿赋值传播，要求
  `FieldByName` 结果的变量 `.Set(reflect.ValueOf(<GetBean 结果>))`；不再把
  函数里分别出现的四个调用当契约（无关联赋值 → unknown）。
- 反例（`integration/todo27_t06_test.go`）：错误容器 / 无关联 Set / 动态 key /
  条件注册 / 非引导函数注册 / 错误 key 均不升级；E-T06 正例仍准确给出
  `(Worker).Work` + 注册点 + 注入代码位置。

### T07 身份先于 depth

- 遮蔽导入别名、同行同名跨包调用按 AST 对象 + 包/种类核对（既有
  `seqCallSiteIdentity`），depth=1 与完整展开的身份逐条一致（续查同源）。
- **渲染层 bug**：IIFE 节点的 Actor 是 `func(){…}` 签名，被
  `seqBaseTypeActor` 当"基础类型转换"整节点跳过 → 闭包体内的调用链在
  Mermaid/文本里消失（JSON 树里有）。修复：跳过消息但**递归渲染子节点**，
  JSON/Mermaid 共享同一分析树。

## §180 todo27 T08：常量身份（iota/算术）与转换边界（2026-10-30）

- **iota 与省略表达式**：`seqConstSpecValues` 统一处理 const 块（同一实现
  供同包表、跨包表、局部 const 表使用）：省略表达式重复上一行、`iota`
  按块内序号注入；`sceneValueOf` 扩展**常量算术**（`+ - * / % << >> &
  | ^ &^`，big.Int 越界拒绝，字符串仅 `+`）。
- **局部 const 同时进字面量侧求值**：此前局部 const 只写 `sceneArgs`，
  `sourceType == int32(local)` 的右侧转换永远求不出来；现在同步写
  `sceneConsts`（同请求内的表是新建的，不污染跨请求）。
- 边界保持：越界/未知值转换（`int32(big)`）、被局部函数遮蔽的 `int32`、
  未知左值短路（`cond() && sourceType==4`）→ unknown（两分支保留）。
- 回归：`integration/todo27_t08_test.go`（跨包 iota/局部别名/0x4 taken；
  三类未知边界）；E-T08 逐字一致。

## §181 todo27 T09：go-micro 旧索引源码回退（2026-10-30）

- 旧索引（缺 `registers_service`/`rpc_service` 属性与 `grpc_impl` 边）下，
  `seqMicroService` 在"只有客户端声明身份"时调用
  `seqMicroRegisterSourceFallback`：
  1. 按生成注册函数名 `Register<Handler>Handler` 找函数节点；
  2. 必须有**真实 calls 入边**（未被调用的 helper 不是路由）；
  3. 解析调用点（同名嵌套调用取外层）、第二实参类型断言 `x.(pb.H)`
     → 接口 implements 候选；
  4. 多实现时用注册实参的工厂返回类型收窄（`c.Get().(pb.H)` →
     `Container.Get` 方法体唯一 return `new(AccountServer)`），不按名字挑。
- 证据 reason = `micro-register-handler-source`，注册点 = helper 的调用点。
- 回归：`integration/todo27_t09_test.go`：
  - 同形 `OtherServiceClient` 只续接 `OtherServer`（不按方法短名串源）；
  - 重复调用每次都保留 `(AccountServer).Apply` 身份；
  - `EntryGhost`（Register helper 存在但从未被调用）→ `rpc_registration_missing`；
  - 删除 rpc 属性 + `grpc_impl` 边模拟旧索引 → 仍经源码回退展开服务端。

## §182 todo27 T10：外部回调的创建处身份（2026-10-30）

- **工厂返回闭包按创建处身份捕获**：`seqCalleeReturnValues` ② 分支此前把
  调用者的 `curSym` 传给 `seqReturnValuesOf`，外部模块工厂返回的字面量
  继承了调用者的包路径 → 闭包内 `Inner()` 解析成 `example.com/flow:Inner`
  （index_gap）。现在 `sub.curSym = symID`（被调函数），字面量的
  enclosing/pkgPath/ctx 都是创建处。
- **外部包同包裸调用**：`seqExternalSamePkgCall`（仅 `curFile` 为
  `<external>/` 且标识符是包级函数）→ 按 `req.curSym` 包路径展开同包声明
  （T10：闭包/装饰器内部调用）。
- 新增 `seqExternalReturnValues`：外部包函数（本仓未索引）的 return 表达式
  → 闭包/具名回调值（带调用点实参绑定与返回守卫），调用方
  `seqCalleeReturnValues` 在目标未索引时回退到这里。
- 回归：`integration/todo27_t10_test.go`（普通/同名形参/列表/ellipsis/
  返回闭包/未用回调；depth=1 外部 ID 准确且 `external_loads=0`）。

## §183 todo27 T12：续查前沿的调用点上下文（2026-10-30）

- `seqRegisterCallFrontier`：depth 前沿登记时把**调用点上下文**（工厂来源
  `curRecvOrigin` / 局部实例字段到达定义 `curRecvFields`）写进请求快照——
  此前快照只有 env/实参/祖先，续查展开 `Run→Step→Get().Work()` 时丢失
  工厂来源，退化成 `unknown_receiver`。
- `seqFactoryFieldImplsAtDepth1`：depth=1 身份解析补工厂字段（getter 返回
  字段 + 工厂 setter 候选），与完整展开同一口径：单候选给 SymbolID，多候选
  标 `iface_ambiguous`（不续查）。
- 回归：`integration/todo27_t12_test.go`：不同实参/回调前沿各自绑定；
  调用后覆写不污染已保存环境；factory 字段 depth1+续查与 depth12 输出同一
  候选集合（不升级为确定执行）。

## §184 todo28 U04a/U04b/U04c：写入身份、结构化 storage 与标量来源（2026-11-04）

- **U04a 写入身份闸门**：`seqPersistenceSQLArg` 只认 `database/sql` 的
  `(DB/Tx).Exec`（SQL 在参数 0）与 `(DB/Tx/Conn).ExecContext`（参数 1）；
  `Stmt.Exec`（SQL 来自 Prepare）、自定义同名方法、日志调用、缺 SymbolID
  的未解析调用都不产生写入诊断。SQL 字符串按 Go 语法 `strconv.Unquote`
  解码（不再 `Trim("`\"")` 猜）。
- **U04b 结构化 storage**：表/列/谓词**全部来自 vitess SQL AST**（删除
  `parseInsertTarget`/`parseUpdateTarget`/`splitTrim` 字符串切分）。实参按
  占位符出现顺序绑定为 `argument`（零基、不含 context/SQL，保留调用处 Go
  表达式原文），SQL 字面量给 `literal` + 原文（`'ID'`）。资源声明只认
  **准确的包级无初始化** `var X *sql.DB`（`seqStorageResourceDecl`）。
  形态拒绝矩阵：INSERT SELECT / 多行 VALUES / IGNORE / REPLACE / ON DUP /
  重复写列 / 表别名 / 限定名 / 多表 / 表达式赋值 / OR / IN / LIMIT / 命名
  绑定（`?` 会被 vitess 归一成内部名 v1，故按 SQL 文本扫 `:name`）/ 多语句。
- **U04c 标量来源**：`seqEnv.scalars`（按 `*ast.Object` 隔离，带持续逃逸
  标记）复用现有 clone/merge 通道：
  - 入口形参 → `parameter`（symbol=**本次查询入口**、零基 index、repo）；
    被调函数形参沿用**调用点立即捕获**的实参来源（`callArgOrigins`），
    缺失即未知（不借同名参数）；
  - 字面量 → `literal`（字符串解码后重新加引号、整数归一为十进制）；
  - 字符串 `+` → `concat`（两侧都必须是已证明 string 来源；深度 8 / 64KiB
    上限，超限即未知而不是截取部分）；
  - 失效：普通覆盖替换来源；compound/incdec 与 range 元素置未知；取址
    （`&x` / `p:=&x`）与闭包内写者使声明槽**持续逃逸**（其后赋值也不能
    恢复来源）；分支合并来源相同保留、不同未知；循环用 `mergePossible`
    把循环前值作为候选。
- 生产链路验收：`integration/todo28_u04b_test.go`（真实 init→CLI，UPDATE
  编号/字符串内逗号/局部资源/动态 SQL/数量不符/日志不产生诊断）、
  `integration/todo28_u04c_test.go`（Entry parameter+concat、Escape/Capture
  省略、Branch 未知 / Same 保留、Shadow 隔离、Distinct 两次调用不串、
  Compound/Loop 省略；depth=1+续查与 depth=12 同口径）。
- **踩坑（本轮）**：把 `defer func(){ annotate(node) }()` 改写成
  `defer annotate(node)` 会让 `node` 在 **defer 语句执行时**求值（此刻还是
  nil），调用节点证据被静默丢掉——`TestSequenceCodeEvidenceIdentity` 报
  "证据清单缺 codeintel query sequence"。重构收尾逻辑时保持闭包捕获，
  或把变量改成指针参数。

## §185 todo28 批量交付（2026-11-05）

- **SQL 证据链**：U04a 写入身份闸门 → U04b `storage`（AST 表/列/谓词/实参原文/
  资源声明）→ U04c origin（parameter/literal/concat + 持续逃逸，位置敏感到
  同一语句内更早求值的实参）→ U04d `storage.resource`（bound/binding_missing/
  binding_mutated/analysis_not_visited/ambiguous_resource；未知调用/取址/闭包
  写者/for·switch init/range/Scan 目标/深度截断使 DB 绑定失效）→ U04e
  `storage_read`（明确列投影 + AND 等式 + 读取边界 Note）→ U04f/U04g XORM 终端
  操作与模型声明 → U04h/U04i/U04j 错误槽/签名源码/影响行数 → U04k/U04l 返回槽
  共识与错误守卫等价 → U04m `Result.RowsAffected` → U04n 事务身份/独立错误槽。
- **外部源码**：U04o 递归 go list 固定主仓模块图；U04p 同包跨文件函数；
  U04q 方法 owner/嵌入 path；U04r/U04s 字段声明文件与显式匿名字段/标准库终端；
  U04t/U04u 导入包变量与省略类型恢复；U06c 外部接口实例边界；U06d vendor
  包身份（vendor 边界 + modules.txt + go list 选中文件）。
- **候选与续查**：U06b `candidate_budget` 标记 + 两个续查入口拒绝候选
  （不登记前沿/不 replay/不消耗预算）；U07 条件工厂（单例 switch 字段、工厂
  字段 `return &local`）保留 Actor/Type 与守卫。
- **运行时**：T19 `runtime.boundary{kind,code,needs}`；无快照时对已证明的字面量
  读取给出 `snapshot_missing`（不索要配置）；完整零行保持 empty。
- 测试：`integration/todo28_*_test.go`（每项真实 init→CLI）+ 相关 action 单测。
- 踩坑：`defer f(node)` 会在 defer 语句处求值（node 仍为 nil）——收尾证据逻辑
  要用闭包捕获；`Diagnostic` 类结构拆分时注意 `*ast.ComparisonExpr` 不存在
  （比较是 `*ast.BinaryExpr`）；外部文件上下文的 import path 不能靠 rel 的
  首个 `/` 猜（`<external>/<import path>/<file>`），要显式携带 pkgPath。

## §186 todo28 U04v–U04y：字段读取/构造/复制/赋值观察（2026-11-05）

- **field_read (U04v)**：`seqFieldReadOrigin` 把 `req.Field`/`req.Nested.ID` 解析为
  字段读取来源——根为入口形参对象（`kind=parameter_object`）、每次求值独立
  ID、声明 owner/type_id/声明行来自结构体声明文件（跨文件通过包内声明核对），
  读取位置来自选择器本身；getter（单一 return：字面量或 receiver 字段）给出来源，
  `Defined` 定义类型保留自身方法（literal）。
- **struct_literal (U04w)**：`initialization_only` 构造观察；字段只复用已有分析，
  省略字段不补零值；位置式/泛型/局部同名/遮蔽 new 不建来源；预算 64 字段/
  深度 8/256 观察；同一构造经实参/别名/拷贝保留观察 ID。
- **struct_copy (U04x)**：`*dst = <expr>` 在指针层级与结构体类型一致时记录
  `construction_ancestry_only` 祖先；条件分支/go·defer 调度体/遮蔽 new/未知源
  不建立；立即执行字面量回写捕获变量（`seqMergeImmediateClosureEnv`）。
- **field_writes (U04y)**：默认时序保留字段赋值节点（焦点模式不变）；
  operator/result_slot/guard/scheduled；LHS 接收者调用先求值；RHS 顺序固定；
  预算 256 项，超出项仅给 `field_write_budget` 诊断。
- 兼容修正：标量槽逃逸保留逃逸前来源（位置判定），`setScalar` 不再清空旧来源。

## §187 todo29：运行时缺口/追加预算/取址逃逸/RPC 注册/复制字段证据（2026-11-06）

本轮按 todo29 逐项实现；每项真实 `init → CLI` 回归（`integration/todo29_*`）。
未完成项见 `docs/todo29-checklist.md`（U04 跨入口条件图）。

- **T19b 缺口优先级**：`runtimeObservationFor` 的失败分类改为
  scope_not_covered > columns_missing > incomplete_rows > missing_observation
  （最接近有效匹配）；输入顺序无关，多条有效观测 → ambiguous_observations。
  为满足"重复有效观测 → ambiguous"，相同 source/table/规范化 scope 的观测
  从**加载拒绝**改为保留（读取端单条匹配，不拼接）——U01 的安全目标不变。
- **T19c 无 Context SQL**：`runtimeQuerySQLArg`：`QueryRow`/`Query` 的 SQL 实参
  是 0，`*Context` 版本是 1；值实参从 `sqlArg+1` 开始。接收者仍必须是已证明的
  `database/sql` 身份，自定义同名方法不走快路径。
- **T14b 取址逃逸**：`rtState.escaped`（对象 → 逃逸位置）+ `rtGlobal.escapedAt`；
  `&n`/`&(n)`/`&obj.Field`/`&slice[0]` 标记根对象，逃逸后的读取/赋值保持
  unknown（位置判定：取址前已求值的读取不受影响）。状态克隆保留逃逸集合；
  已建模的 `Scan(&x)` 不经过取址失效路径（成功/失败状态仍相关）。
- **T14b RuntimeData 双入口**：`CodeSequenceRequest.RuntimeData` 改为 `any`，
  同时接受路径字符串与 `LoadRuntimeData` 返回的 `*RuntimeSnapshot`；typed-nil
  等同未配置；对象/Runtime/路径同时给出时校验 hash 一致，冲突只报一次
  `runtime-data:` 前缀。对象入口与路径入口场景/快照 hash 相同。
- **T12b 统一追加预算**：`ContinueSegments`/`Continue.MaxSegments` 统一为
  **全请求总追加次数**：循环每展开一个前沿先占用 1 次预算；兄弟/嵌套/RPC/HTTP/
  回调/外部源码前沿共享；FIFO 让"预算 1 只追加第一个 Step"可复现。第二轮补齐
  "在调用点完成续查、再绑定结果、处理后续语句"：`walkStmts` 每条语句结束时只
  展开**本语句登记**的前沿（`seqContinueAtStatement`，保持 BFS 预算顺序），
  随后 `seqResolvePendingResults` 把返回槽绑定回登记时的函数 env；局部字面量
  来源参与后续 `if` 的场景判定。
  `meta.continuation.expanded` 与 extra_expansions/segments_used 同口径；预算
  耗尽的前沿记 budget_stops（identity_changed 不虚拟成追加次数）。外部依赖
  depth 前沿也登记续查（否则 depth1+续查会漏外部框架/事务包装）。
- **T09b 具体注册实参**：源码回退增加 helper 声明证明（第二参 `<X>Handler`、
  体内真实 `NewHandler(&wrapper{h})` 且 wrapper 嵌入接口；或直接转发形参），
  具体实参 `&Handler{...}` 的类型 canonical ID 必须出现在
  `InterfaceImplements(iface)`；服务身份取生成 wrapper（`wire:Ledger`），
  实现方法 `(Handler).Submit`。静态 calls 边指向接口方法时，若接收者具体类型
  已由构造器/返回槽证明（且 implements 已证明），收窄到具体方法（RPC 续接/
  方法展开才拿得到真实桩）。defer/go 调度体内展开出的子调用继承 exec 标签
  （Cleanup 标 defer）。
- **U04x 分配对象身份**：整值复制写入的是分配对象——`seqPointerRoot`（别名沿
  声明初始化递归，函数内重绑定 → 根未知）把来源记到根变量与全部别名；未知
  来源/类型不符/条件分支/逃逸使根来源失效；`*alias = *Build("second")` 支持
  解引用调用返回槽；函数列表逐项环境仍由既有机制保证最终祖先。
- **U04y 字段读写根**：`SeqFieldRoot` 增加 `type_id`/`id`（构造/复制历史根）；
  字段读取/写入基支持 parameter_object/struct_literal/struct_copy；内建类型
  转换（`int64(id)`）保留实参来源；`+=` 只记录右操作数。第二轮补齐调用构造根
  （`Get().ID = ...`，`seqCallCtorFieldBase`）与下标元素类型（`box.Items[0].ID`，
  `seqIndexElemTypeRef`），LHS 内所有调用先于 RHS 求值。
- **U04k 返回槽**：`sameSeqScalarOrigin` 补齐 WriteError/RowCount/SQLResult
  身份比较（此前不同写入错误被当同一来源，冲突写入会误取第一条）；续查完成
  后**后序**重算全部 `return` 槽来源（`seqRefreshReturnOrigins`），否则
  `return Save()` 在 depth1 首轮固化成空、包装函数的错误/行数条件丢失；
  取址/defer 写者的逃逸标记可能在外层环境，`setErr`/`setRows` 沿父链查找
  逃逸槽（`setTxErr` 的 delete 会抹掉刚写入的错误逃逸标记，顺序需先清事务槽）。
  第二轮补齐错误守卫：`if err != nil { return err }` 之后登记 err==nil 路径，
  只有受守卫的 `return nil` 才保留错误槽等价；未受守卫的 nil 路径返回未知。
- **U04 跨入口**：本轮只验证 Submit 单入口树的持久化边界（不凭静态源码加入
  FinishReview/Complete）；通用入口整合（记录键/过滤/成功路径/请求身份/第二次
  Finish）与条件图输出契约仍未实现——todo29 未给出该输出的命令/API 契约，
  需先确认接口（精确 Submit 简化 Mermaid 也未替换现有渲染）。
- 测试：`internal/action/action_seq_t19b_test.go`、`action_seq_t12b_budget_test.go`、
  `action_seq_t14b_escape_test.go` + `integration/todo29_*`（真实 init→CLI）。

## §188 todo30 U04a/U04c/U07b：关联入口集合、条件操作数与参与者作用域（2026-11-07）

- **U04a 关联入口集合**：`CodeSequenceRequest.RelatedEntries` + CLI 可重复
  `--related-entry`。**先校验全部入口再分析**（准确 canonical 函数/方法 ID +
  当前仓库精确 `GetSymbol`），重复入口只分析一次、根入口外按 canonical ID
  排序、上限 32（含根）；每个入口从**未修改的请求副本**派生独立环境/防环
  路径（不继承根入口的 env/paramValues/focus），共享 `req.acc` 的取消信号与
  追加预算、共享 pkgSet。`workflow{entries[{symbol,repo,sequence}],
  ordering=unproven, continuation{segments_budget,segments_used,expanded,
  budget_stops}}` 挂在根节点；根入口条目是根的浅拷贝（`workflow` 置空——
  避免 JSON 自引用）。共享 acc 的 `callNodes`/`pendingVarsByObj`/`writeIDs`
  按 AST/节点对象键控，进入下一个入口前清空（同一辅助函数被两个入口展开时
  会互相覆盖绑定）。
- **U04c 分支条件来源**：branch 节点 `condition`（`operator/left/right/terms/
  unknown/expression`）。操作数复用 `seqScalarOriginOf`（参数/字面量/字段
  读取/返回槽/拼接收敛）+ 既有覆盖/取址逃逸规则；未知操作数省略该侧并记
  `operand_origin_unproven`；64 节点/16 层上限超出时**整项**返回
  `operator=unknown`+`condition_budget`（不保留部分布尔表达式再判断分支）。
  只记录来源，不改变 `scene` 判定。
- **U07b 参与者作用域**：关联入口 Mermaid 参与者以 `入口 canonical ID +
  actor` 为身份；P0 固定 `External entries`；短名跨入口冲突时入口自身用
  canonical ID、局部对象用 `<入口ID>.<actor>`（`alpha.Run.db`）。单入口输出
  保持原 `.Label` 参与者与 `P0 as Run` 形式；JSON 原树 Actor 不被渲染改写。
- **U04i 字段值类型**：`SeqStorageFieldRead` 新增内部 `valueRef`（不进 JSON，
  `cloneSeqScalarOrigin` 的 struct copy 保留）；`seqFieldReadValueRef` 优先用
  缓存值类型，缺失时从 `type_id` owner + 最后一级字段声明恢复（不退回外层
  同名字段）。`seqCanonicalTypeRef` 只沿 `type X = Y` 别名链（Assign 有效）
  解析，新定义类型保持自身（不借用原类型方法集合）。`req.GetChild().ID` 的
  CallExpr 基新增 FieldRead 分支；`req.Child.GetID()` 用字段值类型定位方法。
  实测 `example.com/nested`：5 个条件左操作数全部 `field_read` owner=Leaf
  （`Child.ID`/`Ptr.ID` 路径保留），`Escaped`/`WrongGetter` 保持未知，别名
  解析到 `model.Leaf` 且源码位置 `model/model.go`。
- 测试：`integration/todo30_u04a_test.go`、`todo30_u04c_test.go`、
  `todo30_u07b_test.go`（真实 `init` → CLI，含拒绝非法入口/集合预算/
  逐行 participant 契约）。剩余项与依赖顺序见 `docs/todo30-checklist.md`。

- **U04d 读取结果身份**：`storage_read.result`（`read-N`，按本次求值分配；
  QueryRow→Row / Query→Rows）+ 标量来源 `sql_read_result`；`row := QueryRow`
  沿标量环境、别名、return 槽传播，`rows, err := Query` 绑定槽 0。`columns`
  以内部快照随来源复制（不新增 JSON 列字段）。覆盖/赋 nil/取址逃逸/星号投影/
  自定义同名方法不产生或恢复身份；错误槽保持未知。
- **U04e Scan 列来源**：`evidence.scan{id,read,success_conditions,targets,
  unsupported,outcome}`；按 SELECT 真实列序绑定 `&scalar`（声明类型必须是内建
  标量），列来源 `read_column{result=Scan,column,index,when=scan_success}`；
  `scan_error` 与 if-init 错误变量进入条件操作数（nil 操作数给 `kind=nil`）。
  方法身份优先用索引调用边，变量接收者无调用边时由**读取结果类型**证明；索引
  解析到其它方法（自定义 Scan）不覆盖。标准 Scan 的本次地址传递可绑定列来源，
  但**早于**本次调用的取址逃逸持续失效——`markScalarEscapedAt` 改为保留最早
  逃逸位置（此前后写覆盖会把失效起点推后，正是本项反例暴露的 bug）。列数不符
  或目标不支持时清掉目标旧值；defer/async 调度体不生成列来源。
  测试：`integration/todo30_u04d_test.go`、`todo30_u04e_test.go`（真实
  init→CLI；含 Rows 前提、辅助函数+别名、depth1+续查身份一致）。

- **U04j 值模型字段槽**：`env.fields`（键 = 对象声明/分配 + 字段名）+ 分支/
  循环合并（缺失/不同 → 未知）；Scan `&record.Kind` 按 SELECT 列序绑定
  `read_column`；256 槽/256 根/4096 别名/4096 归属预算 → `scan_field_budget`；
  普通字段写、整对象覆写、`*alias=...`、方法接收者（未证明只读）、捕获写者、
  go/defer 目标闭包体读取均失效；类型别名/指针根无分配/嵌套路径/自定义
  Scanner 不支持。
- **U04k 分配**：`new(T)` → `allocation`（别名共享 ID；重绑只切分配；传出/
  全局/通道/未知调用/方法接收者失效；跨入口/仓库不借用）。**位置敏感的
  取址**：标准 Scan 的 `&record.Kind` 会让 `record` 在 Scan 前被标逃逸，
  因此分配查找用 `seqAllocOriginForScan`（按调用位置忽略本次地址传递），
  绑定成功后清除本次逃逸标记（`clearScanPassEscape`）；更早的逃逸仍持续。
- **U04l/B01 getter 返回槽**：`return getter()` 用调用方对象字段槽来源并在
  **求值时刻**标 `snapshot`（续查后序重算不覆盖）；defer/go 调度目标闭包体
  读取外层字段时以 `fieldsUnknown` 掩码返回未知，而**实参**（IIFE）仍按
  当前值立即求值。测试：`integration/todo30_field_slots_test.go`。

## §189 todo30 剩余交付：跨入口连接/实例/渲染 + 字段槽链 + B 系列（2026-11-07）

- **U04b/f/g/h/U04**：`action_seq_workflow_conn.go`（资源/表/AND 键匹配、条件化
  `connections`、4096/256 预算）→ `action_seq_workflow_instance*.go`（BFS 实例、
  `instance_condition` 真值、64/8/65536 预算、`related_reads` 合并、循环/预算
  `partial`）→ `internal/cli/query_sequence_render_instances.go`（`opt`/instance
  消息行、条件真值/读取值/请求键/缺失证明注记；>1 实例优先于 U04a 入口视图）。
  Scan 错误退出在实例复制树中保留；depth=1+续查与完整深度同流程（测试）。
- **U04j/k/l/B01**：`action_seq_field_slot*.go` 字段槽（对象/分配 + 字段路径）、
  `new(T)` 分配与别名、只读 getter、求值时刻快照、调度体 `fieldsUnknown` 掩码。
  位置敏感的 Scan 地址传递：`seqAllocOriginForScan`/`clearScanPassEscape`；
  `markScalarEscapedAt` 保留**最早**逃逸点，后续取址不能把失效起点推后。
- **B02**：构造返回分配在调用方重新归属（`seqRebaseReturnedAllocation`）；
  `seqReadOnlyObserveCall` 保守只读证明 + `seqPreInvalidateCall`（未知调用前
  失效）+ `seqSeedParamFieldSlots`（只读调用传字段槽快照）。
- **B03**：SQL 字段路径逐级解析（`seqFieldPathType`）；ORM 证据 → 工作流
  `seqORMWritesFromEvidence/seqORMReadsFromEvidence`（xorm 显式 Table + 标签列名，
  `snakeCase` 默认）。
- **B04/B05/B06**：同键不同写入合并；`(Result).LastInsertId` → `generated_key`；
  事务资源取 Begin 接收者的包级 DB 声明 + `transaction_commit` 缺失证明。
- **B07**：实例读取值种子重分析（`seedVarLits/seedParamOrigs/scanSeeds`，
  `seqWFMergeBranchConditions` 保留原 read_column 身份）；`localvar-return-slot`
  按返回槽具体类型解析接口方法；重分析 ≤16 次/请求。
- **B08**：实例读取值代入快照谓词（`seqWFRuntimeReadValues`/`seqWFSnapshotRow`），
  唯一行补列值；多行/缺绑定不补（ambiguous/missing_fact）。
- **B09/B10/B11**：前端 TS/TSX 导出函数/真实 onClick/fetch → http_route handler；
  选择器常量/条件枚举 → `coverage`；`sequence-batch` 导出 Markdown/SVG/index，
  失败隔离与重复 id 校验。
- 测试：`integration/todo30_*_test.go`（真实 init→CLI，覆盖正反例与 depth 一致性）；
  全量 `go test ./internal/...` + `-tags integration ./integration` 通过。

## §190 todo31 剩余连接项：资源失效/字段键/实例预算 + B02b–B11b（2026-11-07）

- **U04bR**：`action_seq_workflow_resource.go` 解析入口及本地调用链（≤4）的包级
  资源改写（`Reset(){DB=nil}`）→ `binding_mutated` 拒绝连接；连接端点增加
  `from.path`/`to.path`（入口 sequence 节点路径）。跨文件包级 `var DB *sql.DB`
  通过包内文件回退解析（单文件 parser 不解析跨文件 Obj）。
- **U04hR**：`seqWFOriginKey` 纳入字段读取 type_id/路径/根身份与读取列/分配/
  生成键/Scan 身份；不同字段连接不合并；`seqCollect*` 记录节点路径。
- **U04fR**：实例根/子加入结果前检查 65536 节点（超限 0 实例 +
  `instance_node_budget`）；来源 JSON >64KiB 丢弃读取替换并标
  `instance_value_origin`。公开预算测试 `remaining_budget_public_test.go` 逐字匹配。
- **B02b**：`seqCalleeDecl` 按导入路径解析仓库内包函数（外部依赖不加载源码，
  保持 T10 depth=1 无外部加载）；只读证明要求至少读取一次参数字段且无写入/
  保留/捕获/未知转手；`seqPreInvalidateCall`/`seqInvalidateByCall` 共用证明。
- **B03a**：指针中间字段由同对象 `new(T)`/`&T{}` 证明（`seqPointerFieldAllocated`）；
  别名根按真实声明；提升字段唯一命中；`clearObjField/clearAllocField` 前缀清除
  嵌套槽（指针字段重绑使 `Detail.Kind` 失效）；值根要求本地变量/值参数。
- **B03b/B05b**：ORM Update 的 `&record` 取址来源（位置敏感，不被本次取址逃逸
  挡住）进入写入模型值；Find `[]T` 元素模型解析；ORM Insert `pk autoincr` 回填
  绑定对象字段槽 `generated_key{backfill_field}`（在 ORM 错误槽附加之后绑定，
  ORM Insert 不按未知调用清槽）。
- **B06b**：源入口 AST 检测显式 Commit 错误检查 + 正常返回 →
  `success_conditions=["commit_success"]`，移除 `transaction_commit`。
- **B09b**：前端解析记录 fetch 实参表达式与包装调用实参，沿函数链传播常量
  方法/路径（`request('/requests',id)` → `fetch(path)`）。
- **B10b**：选择器组合明细（参数→值）；按 Supported 调用实参映射入口形参，
  逐组合重分析（`seedParamOrigs` 对入口生效）→ `workflow.scenarios`；
  `coverage.analyzed` 按实际完成场景统计。
- **B11b**：manifest 支持 runtimeData/combinationSelector/depth/continueSegments/
  scene/timeout；相对 runtime 路径、重放参数与 sha256 写入 Markdown；
  组合场景逐项导出。
- **回归修复**：`seqInvalidateEscapedArg` 区分值复制与取址（`record.ID` 传参不再
  清槽）；只读证明要求字段读取（空方法体/纯转手不算只读）；`clearObjField` 前缀
  清除；`seqAllocOriginForScan` 检查 `escapedAllocs`。
- 测试：`integration/todo31_*.go`、`internal/action/remaining_budget_public_test.go`；
  全量 internal + integration 通过。

## §191 todo32：提交事务绑定/资源位置/前端身份/DAO/组合流程/批量预校验（2026-11-07）

- **B06c**：`seqEntryFacts` 现在返回入口级事实：资源事件（按执行偏移）+
  `commitVars`（`if err = tx.Commit(); err != nil { return }` 的事务变量名）；
  `seqWFWrite` 增加 `TxVar`（调用接收者），连接只在同变量 + 正常返回时加
  `commit_success`/移除 `transaction_commit`。另一事务/忽略错误保留缺失证明。
- **U04bS**：资源事件遍历按语句顺序（入口用真实偏移，被调链/闭包用调用点偏移；
  未执行闭包不计；仓内跨包/同包跨文件解析；深度 ≤8 超限 partial）；写入/读取用
  入口树 path **首段调用节点**的 `callOffset` 比较，后续改写不倒推。
- **B09c**：前端函数表键改为 `file+name`；事件绑定/调用按当前文件→命名导入
  （相对路径、多扩展名）解析，`z.ts` 同名 request 不再覆盖 `a.ts`。
- **B03c**：`seqPkgLevelXormSession` 回退解析跨文件包级 `var Session *xorm.Session`
  （单文件 parser 的 Obj==nil），DAO 内 Find 保留 table/模型/键。
- **B10c**：组合场景重分析携带 `RelatedEntries`/前端，生成独立
  `scenario.workflow`（entries/connections/instances），不复制公共 workflow。
- **B11c**：`seqBatchValidateFlows` 在执行前统一校验 timeout/depth/
  continueSegments/scene/selector/runtimeData（相对 manifest、防越界、JSON
  校验），失败 stdout 为空、exit=1、不创建输出目录；运行期失败仍按失败隔离。
- 测试：`integration/todo32_*.go`；全量 internal + integration 通过。

## §192 todo33：条件提交路径/资源声明身份/前端别名请求体/Find 元素/组合导出（2026-11-07）

- **B06d**：事务身份由行号改为**声明偏移**（同一行多声明可区分）；新增
  `seqCommitSuccessVars` 路径分析（If/Else/循环/静态条件；Commit 错误检查必须
  覆盖全部正常出口），`SubmitConditionalTx` 不再借用 `commit_success`。
- **U04bT**：资源赋值目标按 AST `*ast.Object` 包级声明身份（pkgVarObjs），局部
  遮蔽不命中；静态 true/false 裁剪不可达分支；包内文件按 basename 映射，子目录
  包入口事件不再丢失。
- **B09d**：前端导入结构保留本地/导出名（alias/重导出）；`body:` 对象字段
  记录相对当前动作形参的来源，包装链按实参位置重绑定；新增 `request_body` JSON。
- **B03d**：ORM select 生成读取结果身份（列+Go 字段名），绑定集合变量并沿返回槽
  传播；`range` 元素字段槽绑定 `read_column`（Find/DAO 包装路径）；同语句
  `&records` 地址传递用 `setScalarScanTarget` 覆盖。
- **B10d**：batch 每个组合导出使用完整 `scenario.workflow`（`seqTextRoot`）+
  ` ```plantuml ` 图块，SVG 复用同一 puml；转换/渲染为空明确失败。
- **B11d**：`parseBatchTimeout` 改为复用 `parseTimeout`（整串解析）；单流程
  `--timeout` 显式非法在开库前拒绝（`timeoutSet`）。
- 测试：`integration/todo33_*.go`；全量 internal + integration 通过。

## §193 todo34：Commit 来源/资源路径/ORM 错误槽/默认导入/图内前端动作/timeout 溢出（2026-11-07）

- **B06e**：事务身份改为"Begin 调用来源"，证明落到**Commit 调用位置**：
  `seqCommitSuccessVars` 重写为数据流分析（`..._commit_dataflow.go` +
  `..._commit_origins.go`）——事务绑定沿 `tx,err:=BeginTx` / 同包 helper 唯一
  return / 别名赋值传播，重绑或非事务赋值清槽；被检查的错误必须是该次
  `Commit` 的赋值 LHS（别名沿赋值链，不按 `err` 前缀）；连接侧用写入的
  `Origin.ID` 找该事务的**全部** Commit 调用点，全部通过才 `commit_success`。
  `SubmitWrongError`/`SubmitReboundTx` 从错误的 `commit_success` 变为保留
  `transaction_commit`；`SubmitTx`/`SubmitErrAlias`/`SubmitHelperTx` 保持正例。
  `seqTxOriginForBegin` 首次分配即写全 `File/Offset`（只给 ID 会让写入侧丢身份）。
- **U04bU**：资源事件带 `die` 可达边界（终止块里 `DB=nil; return` 不影响后续
  读取）；`for false` 执行 Init、跳过 Body/Post；Post 参与改写；`mutatedAt`
  只认能到达调用点的改写。`ReviewZeroLoop`/`ReviewEarlyReset` 恢复 1 个连接。
- **B03e**：ORM 结果 `SeqSQLReadResult` 增加 `errSlot`（Find=0 / Get=1）；
  新增 `SeqOriginReadError` + `SeqReadError`，沿调用槽/返回槽/别名传播；
  `seqReadResultOriginAt` 不再把 ORM 槽 0 当集合/行。`ReviewDAO` 的
  `err!=nil` 从 `sql_read_result` 变为 `read_error`，`r.Kind` 列来源保持。
- **B09e**：前端解析支持 `export default function`、默认导入、默认值重导出
  （深度 ≤8；冲突默认导出 → unknown）与"只有重导出的桥接文件"；未解析事件
  保留动作 + `declaration_not_found`。
- **B10e**：`workflow.frontend` 进入文本/Mermaid/PlantUML/SVG：动作参与者、
  请求消息、请求体来源与 handler 同图，并标注"动作顺序不代表真实请求顺序"。
- **B11e**：`parseTimeoutExact` 整串解析；整数秒在乘 `time.Second` **之前**
  检查 `floor(MaxInt64/time.Second)`；单流程与 batch 共用；非法值在开库/
  建目录前拒绝（stderr 一行、stdout 空、exit=1）。
- 测试：`integration/todo34_*.go` + `internal/cli/timeout_parse_test.go`；
  全量 internal + integration 通过。

## §194 todo35：正常出口/helper 事务/资源可达与预算/ORM 静态表名/前端来源/覆盖取消/timeout 存在性（2026-11-08）

- **B06e.3**：`seqCommitAnalyzer` 遍历 `CaseClause`/`CommClause`，switch 提前
  `return nil` 计入正常出口；Commit 守卫要求失败分支传播错误（`return nil`
  或裸 return 但命名返回值不是该 Commit 错误槽 → 不证明）。公开示例
  `SubmitSwitchBypass`/`SubmitSwallowCommit` 从错误的 `commit_success` 变为
  保留 `transaction_commit`。
- **B06e.4**：helper 槽 0 沿局部变量/命名返回值/同包跨文件/跨包 import 解析到
  同一次 Begin（`..._commit_helper.go`）；`seqBareReturnOrigins` 补事务槽；
  跨包 Begin 的形参接收者按父调用实参回到入口包级 DB 声明
  （`..._workflow_tx_resource.go`）。`SubmitLocalHelperTx`/命名/跨包 helper
  获得 `commit_success`，冲突返回/重绑不证明。
- **U04bU.1–4**：资源块遍历在 return/branch/panic 后停止，switch/select 分支
  参与；未遮蔽内建 panic 形成 `die` 边界；跨包 `Clear(&DB)` 按调用帧把
  `*handle=nil` 映射到 `&DB`；深度 32/调用 4096 预算超限 → `partial` +
  `mutatedAt` fail-closed（不再用旧状态证明同对象）。
- **B03e.4**：`seqORMStaticModelTable` 按模型类型接收者解析静态
  `TableName()`（64 文件预算）；动态返回/同名其它类型/未知链修饰器不借用；
  显式 `Table` 仍优先；`kind` 列来源保持。
- **B09e.3/.4**：函数体截取先跨过参数列表；对象解构/别名/嵌套字段解析为
  `field_read` + `parameter` + `path`；函数体内声明/字段改写使来源失效；
  包装链共享 16 层预算并区分 `declaration_cycle`/`declaration_budget_exhausted`/
  `declaration_not_found`，不按示例层数硬编码。
- **B10e.3/.4**：`workflow.coverage` 先按 `scenario.partial` 汇总（complete 与
  partial 互斥）；新增测试钩子 `SeqScenarioStageHook` 确定性触发场景阶段
  取消，错误传播到单查询（stdout 空、exit=1、`error: context canceled`）与
  batch（停止后续 flow 调度）。
- **B11e.3**：manifest timeout 改为保留原始 JSON 值的 `seqBatchTimeout`
  （缺省/`""`/null/类型错误可区分），非法值在开库/建目录前拒绝；CLI 裸
  `--timeout` 与后接其它选项不再被静默忽略（exit=2）。
- 测试：`integration/todo35_*.go`；`scripts/verify.sh --quick`、
  `make it`（integration 全量）通过。

## §195 todo36：goto 目标可达/ORM 忽略字段/前端包装 field_read 重绑定（2026-11-08）

- **U04bU.1**：资源事实遍历新增函数级 `gotoFrames`（标签声明 → 语句列表与
  下标）。`goto` 不再与 break/continue 共用"停止本块"规则：`walkGotoTarget`
  从真实标签目标继续到列表末尾；break/continue 仍只停止本块。目标缺失、
  重复/向后跳转、64 跳预算超限 → `partial` + 资源匹配 fail-closed。
  `ReviewGotoReset` → 0 连接、`ReviewGotoSkip` → 1；跨文件 helper/其它资源/
  读取后改写分别按声明与调用位置区分。
- **B03e.4**：`seqORMColumnName` 对 `xorm:"-"` 返回空（不再回退默认列名）；
  新增 `seqORMValidColumnBindings` 统一过滤忽略字段与"多字段同一列"歧义，
  ORM 写入/工作流读取/读取结果/条件列来源共用；全忽略模型仍建立读取身份以
  保留 Find/Get 错误槽。`ORMIgnoredFind` 条件列来源为空，`ORMNamedFind`
  保留 `kind`。
- **B09e.4**：前端函数模型记录改写位置（相对函数体）与调用位置；`fetchPos`
  区分请求前后。`seqFrontendRebaseBody` 不再只处理 `parameter`，`field_read`
  同样按调用实参重绑根参数并合并解构/字段路径；调用方在调用**之前**的
  字段/整对象/父字段改写与局部遮蔽使来源 unknown，请求之后的改写不倒推。
  `click` → parameter=1 path=[id]，`clickMutated` → unknown；交换形参、
  解构别名多层包装、同名不同文件及动态下标均有正反例。
- 测试：`integration/todo36_*.go`；`scripts/verify.sh` 与 `make it` 通过。

## §196 todo37：调用方解构别名经包装函数后的字段来源（2026-11-08）

- **问题**：`seqFrontendResolve` 构造 `argOrigins` 时只把原始形参字符串
  交给 `seqFrontendArgOrigin`；解构形参在 `fn.params` 里是 `{profile: selected}`，
  而调用实参是 `selected`，根名匹配失败 → 该实参被当成 `unknown`。已建立的
  `fn.paramBindings[selected]={parameter:1,path:[profile]}` 没有参与跨调用来源解析。
- **修法**：`seqFrontendArgOrigin(arg, caller seqFrontendFunc)` 按
  `caller.paramBindings` 取根对象的**参数位置 + 解构路径**，未声明/局部遮蔽
  → `unknown`；`seqFrontendBodyOrigin.local` 记录调用点书写表达式
  （`selected` / `req.profile`），`seqFrontendRebaseBody` 用**合并前**的被调路径
  拼 `local + "." + calleePath` 与 `caller.mutations` 按 `call.pos` 比较，
  在真实调用位置应用改写失效（请求/调用之后的改写不倒推）。
- **删掉 `seqFrontendParamBaseName`**：解构形参的根名原先按 `paramBindings`
  map 迭代取第一个别名 → 多别名时改写判定不确定（Go map 顺序随机）。
  现在根名取真实实参表达式，多别名各自按声明路径解析。
- **公开示例**：`click`/`clickPlain` → `field_read parameter=1
  path=[profile,id]`（两种取值写法同源），`clickMutated` → `unknown`；
  嵌套解构 + 多层包装 `[outer,profile,id]`，传另一子对象 `[other,id]`，
  跨文件被调函数仍解析到 `/requests`。
- 测试：`integration/todo37_*.go`（Bindings/Paths/Invalidation/Identity 各正反例，
  多别名改写取 8 次查询验证确定性）；`scripts/verify.sh --quick` 通过。

## §197 `export chain`：调用链 3D 分层 HTML 导出（2026-12-01）

- **命令**：`codeintel export chain --from <A> --to <B> [--max-depth N]
  [--out <file.html>] [--repo <path>]`；用 calls 边集查 A→B 最短链
  （与 `query path --format calls` 同语义），`--out` 省略时 HTML 写 stdout。
- **分层**：数据编排在 `action.ExportChain`（Path + GetSymbolsByIDs 补
  file/line + 包依赖/标题/边类型计数）；`cli/export_chain.go` 只做参数
  校验、模板注入与写文件（R89：渲染留 cli）。
- **模板**：`cli/chain3d_template.html` 用 `go:embed` 编译进二进制，
  唯一占位符 `__CHAIN_DATA__` 由 `json.MarshalIndent` 注入（`<` 被转
  `\u003c`，符号名中的 `</script>` 不会提前闭合脚本）。
- **契约**：嵌入 JSON 为 `{title, subtitle, source, chain:[{id,name,
  package,file,line,kind,step,edge:{kind}}], packageDeps:[{from,to}]}`；
  页面同时兼容 `query path --json` 与 `packages/functions/calls` 图数据，
  包名可由 canonical ID 推导；`calls` 实线、`passes_to/passes_result` 虚线。
- **失败语义**：不可达/深度不足 exit=1、不写文件（不导出只有端点的假链）；
  缺 `--from/--to`、未知选项、非法 `--max-depth`、非 `.html/.htm` 的
  `--out` 都在开库前 exit=2。
- 测试：`action_chain_export_test.go`（calls/dataflow 边集、深度不足、
  单节点）；`export_chain_test.go`（文件/stdout、`--x=y`、坏参数、不可达
  不落盘、`</script>` 转义）。
