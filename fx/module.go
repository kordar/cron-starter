package cron_starter

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	cronstarter "github.com/kordar/cron-starter"
	"github.com/kordar/gocfg"
	gocfgmodulefx "github.com/kordar/gocfg-load-module/fx/v2"
	"github.com/kordar/gocron"
	goframeworkcron "github.com/kordar/goframework-cron"
	"github.com/kordar/nodeman"
	"github.com/spf13/cast"
	"go.uber.org/fx"
)

// InstanceConfig 单个 cron 实例配置。
type InstanceConfig struct {
	ID     string
	Config map[string]string
}

// ModuleConfig cron 模块配置。
type ModuleConfig struct {
	Instances    []InstanceConfig
	InitializeFn gocron.InitializeFunction
	RuntimeFn    gocron.RuntimeFunction
	OnLoaded     func(moduleName string, itemId string, item map[string]string)
}

type cfgModule struct {
	name  string
	index int
}

var _ gocfgmodulefx.GoCfgModule = cfgModule{}
var _ gocfgmodulefx.GoCfgIndex = cfgModule{}

type Option func(*cfgModule)

// WithIndex 设置加载优先级。
func WithIndex(index int) Option {
	return func(s *cfgModule) {
		s.index = index
	}
}

// StarterModule 返回可注册到 gocfg-load-module/fx 的 cron 模块适配器。
// name 对应配置段名称，例如 "cron" → [cron] / [cron.xxx]。
func StarterModule(name string, opts ...Option) gocfgmodulefx.GoCfgModule {
	c := &cfgModule{name: name}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

func (m cfgModule) Name() string {
	return m.name
}

func (m cfgModule) Index() int {
	return m.index
}

func (m cfgModule) Load(data any) []fx.Option {
	slog.Info("Module Load Complete", "module", "cron-starter(fx)")
	return []fx.Option{
		Module(buildModuleConfig(data)),
	}
}

type provideParams struct {
	fx.In

	LC                fx.Lifecycle
	ModuleCfg         ModuleConfig
	InitHook          InitializeFnHook           `optional:"true"`
	RuntimeHook       RuntimeFnHook              `optional:"true"`
	OnLoadedHook      OnLoadedHook               `optional:"true"`
	InstanceInitHooks []InstanceInitializeFnHook `group:"cron-instance-init-fns"`
}

// Module 返回一个 fx.Option，按配置初始化并注册所有 cron 实例。
// 每个实例以 `name:"cron.<id>"` 的命名标签注册到 fx 容器。
func Module(config ModuleConfig) fx.Option {
	opts := make([]fx.Option, 0, 3+len(config.Instances)*2)
	opts = append(opts, fx.Supply(config))
	opts = append(opts, fx.Invoke(func(lc fx.Lifecycle) error {
		if err := EnsureNodePlane(); err != nil {
			return err
		}
		lc.Append(fx.Hook{
			OnStop: func(ctx context.Context) error {
				_ = ctx
				StopNodePlane()
				return nil
			},
		})
		return nil
	}))

	for _, ic := range config.Instances {
		cfg := ic
		tag := fmt.Sprintf(`name:"cron.%s"`, cfg.ID)
		opts = append(opts,
			fx.Provide(
				fx.Annotate(
					func(p provideParams) (*gocron.Gocron, error) {
						return provideCronInstance(p, cfg)
					},
					fx.ResultTags(tag),
				),
			),
			// 配置了的实例在启动时就要跑起来，不能等业务注入才构造。
			fx.Invoke(
				fx.Annotate(
					func(*gocron.Gocron) {},
					fx.ParamTags(tag),
				),
			),
		)
	}

	return fx.Module("cron-starter", opts...)
}

// HasCronInstance 检查 cron 实例是否已初始化。
func HasCronInstance(id string) bool {
	return goframeworkcron.HasGocronInstance(id)
}

func buildModuleConfig(data any) ModuleConfig {
	cfg := ModuleConfig{
		Instances: make([]InstanceConfig, 0),
	}

	section := cast.ToStringMap(data)
	if len(section) == 0 {
		return cfg
	}

	if section["id"] != nil {
		id := cast.ToString(section["id"])
		if id != "" {
			cfg.Instances = append(cfg.Instances, InstanceConfig{
				ID:     id,
				Config: cast.ToStringMapString(section),
			})
		}
		return cfg
	}

	for key, raw := range section {
		v := cast.ToStringMapString(raw)
		id := key
		if v["id"] != "" {
			id = v["id"]
		}
		cfg.Instances = append(cfg.Instances, InstanceConfig{
			ID:     id,
			Config: v,
		})
	}

	return cfg
}

func withProcessNodeID(cfg InstanceConfig) InstanceConfig {
	if strings.TrimSpace(cfg.Config["node_id"]) != "" {
		return cfg
	}
	nodeID := strings.TrimSpace(nodeman.ParseProcessConfig(gocfg.GetSection("nodeman")).NodeID)
	if nodeID == "" {
		return cfg
	}
	next := make(map[string]string, len(cfg.Config)+1)
	for k, v := range cfg.Config {
		next[k] = v
	}
	next["node_id"] = nodeID
	cfg.Config = next
	return cfg
}

func provideCronInstance(p provideParams, cfg InstanceConfig) (*gocron.Gocron, error) {
	cfg = withProcessNodeID(cfg)
	if cfg.ID == "" {
		return nil, fmt.Errorf("cron-starter: instance id cannot be empty")
	}

	if err := validateRedisDependencies(cfg); err != nil {
		return nil, err
	}

	initFn, runtimeFn, onLoaded := resolveHooks(p.ModuleCfg, p.InitHook, p.RuntimeHook, p.OnLoadedHook)
	initFn = chainInstanceInitializeFn(cfg.ID, initFn, p.InstanceInitHooks)

	args := map[string]interface{}{
		"cfgFn":      initFn,
		"validateFn": runtimeFn,
	}

	module := cronstarter.NewCronModule("cron-starter", onLoaded, args)
	module.Load(toLoadData(cfg))

	if !goframeworkcron.HasGocronInstance(cfg.ID) {
		return nil, fmt.Errorf("cron-starter: failed to initialize instance %q", cfg.ID)
	}

	client := goframeworkcron.GetCronClient(cfg.ID)
	if err := EnsureNodePlane(); err != nil {
		return nil, err
	}
	attachCronNode(cfg)

	p.LC.Append(fx.Hook{
		OnStop: func(ctx context.Context) error {
			detachCronNode(cfg.ID)
			goframeworkcron.RemoveGocronInstance(cfg.ID)
			slog.Info("cron instance stopped", "id", cfg.ID)
			return nil
		},
	})

	slog.Info("cron instance initialized", "id", cfg.ID)
	return client, nil
}

func toLoadData(cfg InstanceConfig) map[string]interface{} {
	data := make(map[string]interface{}, len(cfg.Config)+1)
	for k, v := range cfg.Config {
		data[k] = v
	}
	data["id"] = cfg.ID
	return data
}

func defaultInitializeFn(job gocron.Schedule) map[string]string {
	return DefaultInitializeFn(job)
}

func defaultRuntimeFn(job gocron.Schedule) bool {
	return true
}

func chainInstanceInitializeFn(instanceID string, base gocron.InitializeFunction, hooks []InstanceInitializeFnHook) gocron.InitializeFunction {
	if len(hooks) == 0 {
		return base
	}
	merged := base
	for _, hook := range hooks {
		if hook.InstanceID != instanceID || hook.Fn == nil {
			continue
		}
		merged = ChainInitializeFn(merged, hook.Fn)
	}
	return merged
}
