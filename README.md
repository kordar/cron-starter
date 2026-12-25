# cron-starter 使用文档

一个 Go 语言的 cron 任务启动器，基于 **gocron** 和 **goframework-cron**，支持动态配置、分布式 worker、日志输出。

## 子模块

| 目录 | 说明 |
|------|------|
| [fx](./fx) | Uber Fx 集成，实现 `GoCfgModule` 接口，按配置创建 Named cron 实例并注入容器 |

## 快速接入 (Fx)

```go
import (
    gocfgmodulefx "github.com/kordar/gocfg-load-module/fx/v2"
    cronstarterfx "github.com/kordar/cron-starter/fx/v2"
    goredisstarterfx "github.com/kordar/goredis-starter/fx/v2"
)

// 分布式模式需先注册 goredis
gocfgmodulefx.Register(
    goredisstarterfx.StarterModule("goredis", goredisstarterfx.WithIndex(1)),
    cronstarterfx.StarterModule("cron", cronstarterfx.AfterGoredis()),
)

// 可选：注册全局钩子
cronstarterfx.ProvideInitializeFn(myInitFn)
```

配置后通过命名注入或全局 API 获取：

```go
// Fx 命名注入
type MyService struct {
    fx.In
    Cron *gocron.Gocron `name:"cron.default"`
}

// 全局 API
client := goframeworkcron.GetCronClient("default")
```

详细配置参考与使用示例见 [fx/README.md](./fx/README.md)。

------

下面通过 `starter_test.go` 测试示例说明传统（非 Fx）用法。

------

## 本地与分布式模式

cron-starter 通过 `mode` 控制调度行为：

| mode | 行为 | 适用场景 |
|------|------|----------|
| `local`（默认） | 每个节点都执行全部任务 | 单实例、或各节点需独立执行 |
| `distributed` | 一致性哈希，每个任务仅一个节点执行 | 多实例集群，避免重复执行 |

### 本地模式

```toml
[cron.sys]
```

`id` 缺省用段名，`mode` 缺省 `local`，`node_id` 缺省用 `[nodeman] node_id`。

### 分布式模式

```yaml
id: my-cron
mode: distributed
node_id: node-1
lb: redis
lb_redis: default
lb_redis_prefix: cron:nodes
lb_redis_channel: cron:registry
hashring_spots: 5
```

兼容旧配置：未设置 `mode` 但配置了 `lb=redis` 时，自动按分布式模式运行。

### 远端节点

拆分服务配 `[nodeman] remote_url` 后，本机 cron 实例作为远端节点向 Admin 上报心跳、快照并拉取命令。可选 `name` / `description` 会随节点上报：

- 上报：`POST /nodeman/agent/report`
- 拉命令：`POST /nodeman/agent/commands/pull`
- `cluster_id`：`cron/{instance}`

```toml
[nodeman]
node_id = "oa-1"
remote_url = "http://goadmin-host:8082"
# name = "OA 服务"
# description = "拆分出去的 OA 进程"

[cron.app]
```

旧配置 `role=agent`、`node_type=worker` 仍兼容。

### 分布式策略

| distributed_strategy | 行为 | 适用场景 |
|---------------------|------|----------|
| `hashring`（默认） | 一致性哈希，任务均匀分散到各节点 | 多任务、需水平扩展 |
| `leader` | 仅 Leader 节点执行全部任务 | 任务少、需避免全节点触发 |

也可用 `mode: leader` 作为 `distributed` + `leader` 的简写。

**Leader 模式：**
```yaml
id: my-cron
mode: leader
node_id: node-1
lb_redis: default
lb_redis_timeout: 30
leader_register_only: true   # 默认 true，仅 Leader 注册 cron 条目
```

`leader_register_only: true` 时，非 Leader 节点不会注册 cron 定时器，避免无效唤醒。设为 `false` 则回退到「全节点注册 + 执行时过滤」的旧行为。

**一致性哈希 + 分布式锁（防切换窗口重复执行）：**
```yaml
id: my-cron
mode: distributed
distributed_strategy: hashring
node_id: node-1
lb: redis
lb_redis: default
lb_redis_prefix: cron:nodes
lb_redis_channel: cron:registry
lock_enable: true
lock_ttl: 60
```

------

## 1️⃣ 初始化 Cron Module

```
import (
    cron_starter "github.com/kordar/cron-starter"
)

var handle = cron_starter.NewCronModule("AA", nil, map[string]interface{}{})
```

- 第一个参数 `"AA"` 是模块名称
- 第二个参数可以传入初始化回调函数，这里为 `nil`
- 第三个参数可以传入额外配置 `map[string]interface{}`

------

## 2️⃣ 定义任务配置

```
var cfg = map[string]interface{}{
    "AAA": map[string]interface{}{
        "node_id":           "xxx",
        "node_type":         "worker",
        "remote":            "worker",
        "worker_feign_host": "https://www.baidu.com",
    },
    "BBB": map[string]interface{}{
        "id":          "BBB",
        "remote":      "worker",
        "remote_host": "https://www.sina.com",
    },
}
```

- 每个任务 ID 对应一个 map 配置
- 可以自定义 `node_id`、`remote_host` 等属性
- 配置会被加载到对应的 cron 任务中

------

## 3️⃣ 创建自定义任务

```
import "github.com/kordar/gocron"

type TestNameSchedule struct {
    gocron.BaseSchedule
}

func (s TestNameSchedule) GetId() string {
    return "test-name"
}

func (s TestNameSchedule) GetSpec() string {
    return "@every 5s"
}

func (s TestNameSchedule) Execute() {
    config := s.Config()
    logger.Infof("--------------test name--------------%v", config)
}
```

- 继承 `gocron.BaseSchedule`
- 实现三个方法：
  - `GetId()` → 任务唯一 ID
  - `GetSpec()` → cron 表达式（如 `@every 5s`）
  - `Execute()` → 执行逻辑
- 可通过 `s.Config()` 获取任务对应的配置

------

## 4️⃣ 设置任务配置（可覆盖默认）

```
s := &TestNameSchedule{}
s.SetConfig(map[string]string{
    "spec": "@every 5s",
})
```

- 可以为任务单独设置 cron 表达式或其他自定义参数
- 优先级高于全局配置

------

## 5️⃣ 加载配置到 Cron Module

```
handle.Load(cfg)
```

- 把前面定义的 `cfg` 任务配置加载到模块中
- 模块会根据配置自动注册任务

------

## 6️⃣ 添加任务到调度器

```
import "github.com/kordar/goframework-cron"

goframeworkcron.AddJob("BBB", s)
```

- 第一个参数是任务 ID，对应上面 `cfg` 中的任务
- 第二个参数是实现了 `Schedule` 接口的任务对象
- 添加后，任务会根据 `GetSpec()` 周期自动执行

------

## 7️⃣ 启动任务

```
time.Sleep(100 * time.Second)
```

- 测试中用 `Sleep` 模拟任务运行
- 在实际应用中，可以直接调用模块的启动方法或将调度器放到后台服务中运行

------

## 8️⃣ 动态 cron 配置示例

测试中还演示了 **动态初始化函数**：

```
var initializeFn gocron.InitializeFunction = func(job gocron.Schedule) map[string]string {
    cfg := map[string]string{}
    cfg["spec"] = "@every 10s"
    logger.Info("Job initialized:", job.GetId())
    if job.GetId() == "AAA" {
        cfg["spec"] = "@every 5s"
    }
    return cfg
}
```

- 可以根据任务 ID 动态生成 cron 表达式
- 可用于分布式环境中不同节点的任务调度

------

## 🔹 总结

### 核心步骤

1. 初始化 CronModule
2. 定义任务配置（cfg）
3. 自定义任务（实现 Schedule 接口）
4. 设置任务参数（可选）
5. 加载任务配置
6. 添加任务到调度器
7. 启动任务 / 运行模块

### 特点

- 支持动态 cron 配置
- 支持分布式 worker
- 支持日志打印与调试
- 可快速扩展新任务