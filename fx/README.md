# cron-starter/fx

基于 `go.uber.org/fx` 的 cron starter，实现 `gocfg-load-module/fx` 的 `GoCfgModule` 接口，按配置创建多个命名 `*gocron.Gocron` 实例并注入到 Fx 容器。

## 快速接入

### 1. 注册 starter

```go
import (
    gocfgmodulefx "github.com/kordar/gocfg-load-module/fx/v2"
    cronstarterfx "github.com/kordar/cron-starter/fx/v2"
)

gocfgmodulefx.Register(cronstarterfx.StarterModule("cron"))
```

### 2. 配置（TOML）

#### 单实例

```toml
[cron]
id = "default"
mode = "local"
```

#### 多实例

```toml
[cron.app]
mode = "distributed"
node_id = "node-1"
lb = "redis"
lb_redis = "default"
lb_redis_prefix = "cron:nodes"
lb_redis_channel = "cron:registry"

[cron.worker]
mode = "leader"
node_id = "node-2"
node_type = "worker"
worker_feign_host = "https://control.example.com"
lb_redis = "default"
```

### 3. 在业务模块中注入

实例以 `name:"cron.<id>"` 注册，返回类型为 `*gocron.Gocron`：

```go
type MyService struct {
    fx.In
    AppCron *gocron.Gocron `name:"cron.app"`
}
```

### 4. 注册任务

```go
import goframeworkcron "github.com/kordar/goframework-cron"

goframeworkcron.AddJob("app", mySchedule)
// 或通过注入的 client
appCron.Add(mySchedule)
```

---

## 配置项说明

完整配置项与模式说明见 [cron-starter 主文档](../README.md)。

| 配置项 | 说明 |
|--------|------|
| `mode` | `local`（默认）/ `distributed` / `leader` |
| `node_id` | 节点 ID，分布式模式必填 |
| `distributed_strategy` | `hashring`（默认）/ `leader` |
| `lb` / `lb_redis` | 负载均衡后端，默认 `redis` |
| `lock_enable` / `lock_redis` / `lock_ttl` | 分布式锁 |
| `node_type` | `worker` 时启用远程心跳管控 |
| `worker_feign_host` | worker 控制端地址 |
| `worker_heartbeat_token` | 与控制面 `cron_worker_token` 一致；写入 `X-Cron-Token` |

---

## 自定义初始化与运行时策略

钩子优先级：`ModuleConfig` > `Provide*` > 默认值。

### 方式一：ModuleConfig

```go
fx.Provide(func() cronstarterfx.ModuleConfig {
    return cronstarterfx.ModuleConfig{
        InitializeFn: func(job gocron.Schedule) map[string]string {
            return map[string]string{"spec": "@every 1m"}
        },
        RuntimeFn: func(job gocron.Schedule) bool {
            return true
        },
        Instances: []cronstarterfx.InstanceConfig{
            {
                ID: "app",
                Config: map[string]string{
                    "mode":    "local",
                    "node_id": "node-1",
                },
            },
        },
    }
})
```

### 方式二：Provide 辅助函数（推荐配合 gocfg）

```go
fx.New(
    gocfgmodulefx.Module(...),
    cronstarterfx.ProvideInitializeFn(func(job gocron.Schedule) map[string]string {
        return map[string]string{"spec": "@every 1m"}
    }),
    cronstarterfx.ProvideRuntimeFn(func(job gocron.Schedule) bool {
        return true
    }),
    cronstarterfx.ProvideOnLoaded(func(moduleName, itemId string, item map[string]string) {
        // 实例加载完成
    }),
)
```

| 函数 | 说明 |
|------|------|
| `ProvideInitializeFn` | 全局任务初始化函数 |
| `ProvideRuntimeFn` | 全局运行时校验函数 |
| `ProvideOnLoaded` | 实例加载完成回调 |
| `AfterGoredis()` | 设置 `WithIndex(10)`，在 goredis 之后加载 |

---

## 对接 goredis-starter/fx

分布式模式（`distributed` / `leader`）和分布式锁依赖 `goframework-goredis` 中已注册的 Redis 实例。需先加载 `goredis-starter/fx`，再加载 cron。

### 注册顺序

```go
import (
    gocfgmodulefx "github.com/kordar/gocfg-load-module/fx/v2"
    cronstarterfx "github.com/kordar/cron-starter/fx/v2"
    goredisstarterfx "github.com/kordar/goredis-starter/fx/v2"
)

gocfgmodulefx.Register(
    goredisstarterfx.StarterModule("goredis", goredisstarterfx.WithIndex(1)),
    cronstarterfx.StarterModule("cron", cronstarterfx.AfterGoredis()),
)
```

### 配置对应关系

cron 配置中的 `lb_redis` / `lock_redis` 值，需与 goredis 实例 ID 一致：

```toml
[goredis.default]
addr = "127.0.0.1:6379"
db   = 0

[cron.app]
mode     = "distributed"
node_id  = "node-1"
lb_redis = "default"          # 对应 [goredis.default]
lock_enable = true
lock_redis  = "default"
```

若 Redis 实例未提前注册，Fx 启动时会返回明确错误（而非 `logger.Fatalf` 直接退出）。

---

## 生命周期

- 实例在 Fx `OnStart` 阶段之前完成初始化
- `fx.App.Stop()` 时自动调用 `goframeworkcron.RemoveGocronInstance()` 清理实例

---

## 实现说明

- 实现 `gocfgmodulefx.GoCfgModule`，可接入 `gocfg-load-module/fx`
- 每个实例以 `name:"cron.<id>"` 注册到 Fx 容器
- 实例同时通过 `goframeworkcron` 注册到全局 cron 管理器
- `HasCronInstance(id)` 可用于运行时检查实例是否已初始化
