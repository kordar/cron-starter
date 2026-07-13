package cron_starter

import (
	"github.com/kordar/gocron"
	"go.uber.org/fx"
)

const (
	// RecommendedLoadIndex 建议在 goredis-starter（通常 WithIndex(1)）之后加载。
	RecommendedLoadIndex = 10
)

// InitializeFnHook 可选的全局任务初始化函数。
type InitializeFnHook struct {
	Fn gocron.InitializeFunction
}

// RuntimeFnHook 可选的全局运行时校验函数。
type RuntimeFnHook struct {
	Fn gocron.RuntimeFunction
}

// OnLoadedHook 实例加载完成后的回调。
type OnLoadedHook struct {
	Fn func(moduleName string, itemId string, item map[string]string)
}

// InstanceInitializeFnHook 针对指定 cron 实例的额外初始化（在默认/全局 InitializeFn 之后执行）。
type InstanceInitializeFnHook struct {
	InstanceID string
	Fn         gocron.InitializeFunction
}

// AfterGoredis 设置推荐加载优先级，确保在 goredis-starter 之后初始化。
func AfterGoredis() Option {
	return WithIndex(RecommendedLoadIndex)
}

// ProvideInitializeFn 注册全局 InitializeFunction。
// 优先级低于 ModuleConfig.InitializeFn。
func ProvideInitializeFn(fn gocron.InitializeFunction) fx.Option {
	return fx.Provide(func() InitializeFnHook {
		return InitializeFnHook{Fn: fn}
	})
}

// ProvideRuntimeFn 注册全局 RuntimeFunction。
// 优先级低于 ModuleConfig.RuntimeFn。
func ProvideRuntimeFn(fn gocron.RuntimeFunction) fx.Option {
	return fx.Provide(func() RuntimeFnHook {
		return RuntimeFnHook{Fn: fn}
	})
}

// ProvideOnLoaded 注册实例加载完成回调。
// 优先级低于 ModuleConfig.OnLoaded。
func ProvideOnLoaded(fn func(moduleName string, itemId string, item map[string]string)) fx.Option {
	return fx.Provide(func() OnLoadedHook {
		return OnLoadedHook{Fn: fn}
	})
}

// ProvideInstanceInitializeFn 为指定 cron 实例注册额外 InitializeFunction（例如从 DB 读取 spec）。
func ProvideInstanceInitializeFn(instanceID string, fn gocron.InitializeFunction) fx.Option {
	return fx.Provide(
		fx.Annotate(
			func() InstanceInitializeFnHook {
				return InstanceInitializeFnHook{InstanceID: instanceID, Fn: fn}
			},
			fx.ResultTags(`group:"cron-instance-init-fns"`),
		),
	)
}

func resolveHooks(moduleCfg ModuleConfig, initHook InitializeFnHook, runtimeHook RuntimeFnHook, onLoadedHook OnLoadedHook) (gocron.InitializeFunction, gocron.RuntimeFunction, func(string, string, map[string]string)) {
	initFn := moduleCfg.InitializeFn
	if initFn == nil && initHook.Fn != nil {
		initFn = initHook.Fn
	}
	if initFn == nil {
		initFn = defaultInitializeFn
	}

	runtimeFn := moduleCfg.RuntimeFn
	if runtimeFn == nil && runtimeHook.Fn != nil {
		runtimeFn = runtimeHook.Fn
	}
	if runtimeFn == nil {
		runtimeFn = defaultRuntimeFn
	}

	onLoaded := moduleCfg.OnLoaded
	if onLoaded == nil && onLoadedHook.Fn != nil {
		onLoaded = onLoadedHook.Fn
	}

	return initFn, runtimeFn, onLoaded
}
