package cron_starter

import (
	"testing"
)

func TestBuildModuleConfigEmpty(t *testing.T) {
	cfg := buildModuleConfig(nil)
	if len(cfg.Instances) != 0 {
		t.Fatalf("expected 0 instances, got %d", len(cfg.Instances))
	}

	cfg = buildModuleConfig(map[string]any{})
	if len(cfg.Instances) != 0 {
		t.Fatalf("expected 0 instances, got %d", len(cfg.Instances))
	}
}

func TestBuildModuleConfigSingle(t *testing.T) {
	cfg := buildModuleConfig(map[string]any{
		"id":      "default",
		"mode":    "local",
		"node_id": "node-1",
	})

	if len(cfg.Instances) != 1 {
		t.Fatalf("expected 1 instance, got %d", len(cfg.Instances))
	}

	inst := cfg.Instances[0]
	if inst.ID != "default" {
		t.Fatalf("expected id 'default', got %q", inst.ID)
	}
	if inst.Config["mode"] != "local" {
		t.Fatalf("expected mode 'local', got %q", inst.Config["mode"])
	}
	if inst.Config["node_id"] != "node-1" {
		t.Fatalf("expected node_id 'node-1', got %q", inst.Config["node_id"])
	}
}

func TestBuildModuleConfigMulti(t *testing.T) {
	cfg := buildModuleConfig(map[string]any{
		"app": map[string]any{
			"mode":    "distributed",
			"node_id": "node-1",
			"lb":      "redis",
		},
		"worker": map[string]any{
			"mode":              "leader",
			"node_id":           "node-2",
			"node_type":         "worker",
			"worker_feign_host": "https://example.com",
		},
	})

	if len(cfg.Instances) != 2 {
		t.Fatalf("expected 2 instances, got %d", len(cfg.Instances))
	}

	byID := make(map[string]InstanceConfig, len(cfg.Instances))
	for _, inst := range cfg.Instances {
		byID[inst.ID] = inst
	}

	app, ok := byID["app"]
	if !ok {
		t.Fatal("expected instance 'app' not found")
	}
	if app.Config["mode"] != "distributed" {
		t.Fatalf("expected distributed mode, got %q", app.Config["mode"])
	}

	worker, ok := byID["worker"]
	if !ok {
		t.Fatal("expected instance 'worker' not found")
	}
	if worker.Config["node_type"] != "worker" {
		t.Fatalf("expected node_type worker, got %q", worker.Config["node_type"])
	}
}

func TestBuildModuleConfigMultiWithExplicitID(t *testing.T) {
	cfg := buildModuleConfig(map[string]any{
		"legacy": map[string]any{
			"id":   "custom-id",
			"mode": "local",
		},
	})

	if len(cfg.Instances) != 1 {
		t.Fatalf("expected 1 instance, got %d", len(cfg.Instances))
	}
	if cfg.Instances[0].ID != "custom-id" {
		t.Fatalf("expected id 'custom-id', got %q", cfg.Instances[0].ID)
	}
}

func TestToLoadData(t *testing.T) {
	data := toLoadData(InstanceConfig{
		ID: "my-cron",
		Config: map[string]string{
			"mode":    "local",
			"node_id": "node-1",
		},
	})

	if data["id"] != "my-cron" {
		t.Fatalf("expected id my-cron, got %v", data["id"])
	}
	if data["mode"] != "local" {
		t.Fatalf("expected mode local, got %v", data["mode"])
	}
}
