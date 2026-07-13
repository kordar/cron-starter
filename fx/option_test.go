package cron_starter

import (
	"testing"

	"github.com/kordar/gocron"
)

type testSchedule struct {
	gocron.BaseSchedule
	id string
}

func (s testSchedule) GetId() string   { return s.id }
func (s testSchedule) GetSpec() string { return "@every 1m" }
func (s testSchedule) Execute()          {}

func TestResolveHooksPrefersModuleConfig(t *testing.T) {
	moduleInit := func(gocron.Schedule) map[string]string { return map[string]string{"from": "module"} }
	moduleRuntime := func(gocron.Schedule) bool { return false }
	moduleLoaded := func(string, string, map[string]string) {}

	initFn, runtimeFn, onLoaded := resolveHooks(
		ModuleConfig{
			InitializeFn: moduleInit,
			RuntimeFn:    moduleRuntime,
			OnLoaded:     moduleLoaded,
		},
		InitializeFnHook{Fn: func(gocron.Schedule) map[string]string { return map[string]string{"from": "hook"} }},
		RuntimeFnHook{Fn: func(gocron.Schedule) bool { return true }},
		OnLoadedHook{Fn: func(string, string, map[string]string) {}},
	)

	if initFn(&testSchedule{id: "a"})["from"] != "module" {
		t.Fatal("expected module initialize fn to win")
	}
	if runtimeFn(&testSchedule{id: "a"}) {
		t.Fatal("expected module runtime fn to win")
	}
	if onLoaded == nil {
		t.Fatal("expected module onLoaded to win")
	}
}

func TestResolveHooksFallsBackToProvidedHooks(t *testing.T) {
	initFn, runtimeFn, onLoaded := resolveHooks(
		ModuleConfig{},
		InitializeFnHook{Fn: func(gocron.Schedule) map[string]string { return map[string]string{"from": "hook"} }},
		RuntimeFnHook{Fn: func(gocron.Schedule) bool { return true }},
		OnLoadedHook{Fn: func(string, string, map[string]string) {}},
	)

	if initFn(&testSchedule{id: "a"})["from"] != "hook" {
		t.Fatal("expected provided initialize fn")
	}
	if !runtimeFn(&testSchedule{id: "a"}) {
		t.Fatal("expected provided runtime fn")
	}
	if onLoaded == nil {
		t.Fatal("expected provided onLoaded")
	}
}

func TestResolveHooksUsesDefaults(t *testing.T) {
	initFn, runtimeFn, onLoaded := resolveHooks(ModuleConfig{}, InitializeFnHook{}, RuntimeFnHook{}, OnLoadedHook{})

	if initFn(&testSchedule{id: "a"})["spec"] != "@every 1m" {
		t.Fatalf("expected job spec from GetSpec, got %q", initFn(&testSchedule{id: "a"})["spec"])
	}
	if !runtimeFn(&testSchedule{id: "a"}) {
		t.Fatal("expected default runtime fn")
	}
	if onLoaded != nil {
		t.Fatal("expected nil onLoaded by default")
	}
}

func TestRequiredRedisInstancesDistributed(t *testing.T) {
	names := requiredRedisInstances(map[string]string{
		"mode":     "distributed",
		"lb_redis": "default",
	})
	if len(names) != 1 || names[0] != "default" {
		t.Fatalf("expected [default], got %v", names)
	}
}

func TestRequiredRedisInstancesWithLock(t *testing.T) {
	names := requiredRedisInstances(map[string]string{
		"mode":        "distributed",
		"lb_redis":    "default",
		"lock_enable": "true",
		"lock_redis":  "lock-redis",
	})
	if len(names) != 2 {
		t.Fatalf("expected 2 redis names, got %v", names)
	}
}

func TestRequiredRedisInstancesLocalMode(t *testing.T) {
	names := requiredRedisInstances(map[string]string{
		"mode":     "local",
		"lb_redis": "default",
	})
	if len(names) != 0 {
		t.Fatalf("expected no redis requirement, got %v", names)
	}
}

func TestRequiredRedisInstancesLeaderAlias(t *testing.T) {
	names := requiredRedisInstances(map[string]string{
		"mode":     "leader",
		"lb_redis": "default",
	})
	if len(names) != 1 || names[0] != "default" {
		t.Fatalf("expected [default], got %v", names)
	}
}

func TestResolveConfigModeFromLb(t *testing.T) {
	if resolveConfigMode(map[string]string{"lb": "redis"}) != "distributed" {
		t.Fatal("expected distributed mode when lb is set")
	}
}

func TestValidateRedisDependenciesMissing(t *testing.T) {
	err := validateRedisDependencies(InstanceConfig{
		ID: "app",
		Config: map[string]string{
			"mode":     "distributed",
			"lb_redis": "default",
		},
	})
	if err == nil {
		t.Fatal("expected error for missing redis instance")
	}
}
