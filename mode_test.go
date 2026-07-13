package cron_starter

import (
	"testing"

	"github.com/kordar/gocron"
)

func TestResolveModeDefaultsToLocal(t *testing.T) {
	mode := resolveMode(&StarterOptions{})
	if mode != ModeLocal {
		t.Fatalf("expected local mode, got %q", mode)
	}
}

func TestResolveModeDistributedFromLb(t *testing.T) {
	mode := resolveMode(&StarterOptions{Lb: "redis"})
	if mode != ModeDistributed {
		t.Fatalf("expected distributed mode, got %q", mode)
	}
}

func TestResolveModeExplicitValue(t *testing.T) {
	mode := resolveMode(&StarterOptions{Mode: ModeDistributed})
	if mode != ModeDistributed {
		t.Fatalf("expected distributed mode, got %q", mode)
	}
}

func TestResolveModeLeaderAlias(t *testing.T) {
	mode := resolveMode(&StarterOptions{Mode: ModeLeader})
	if mode != ModeDistributed {
		t.Fatalf("expected distributed mode for leader alias, got %q", mode)
	}
}

func TestResolveDistributedStrategyDefaultsToHashring(t *testing.T) {
	strategy := resolveDistributedStrategy(&StarterOptions{})
	if strategy != StrategyHashring {
		t.Fatalf("expected hashring strategy, got %q", strategy)
	}
}

func TestResolveDistributedStrategyLeaderMode(t *testing.T) {
	strategy := resolveDistributedStrategy(&StarterOptions{Mode: ModeLeader})
	if strategy != StrategyLeader {
		t.Fatalf("expected leader strategy, got %q", strategy)
	}
}

func TestBuildExecutionPolicyChainsLBAndValidate(t *testing.T) {
	validateCalled := false
	policy := buildExecutionPolicy(LocalLB{}, func(gocron.Schedule) bool {
		validateCalled = true
		return true
	})

	job := &policyTestSchedule{id: "job-a"}
	if !policy.ShouldExecute(job) {
		t.Fatal("expected chained policy to allow execution")
	}
	if !validateCalled {
		t.Fatal("expected validate function to be called")
	}
}

func TestLocalLBAlwaysAllowsExecution(t *testing.T) {
	lb := LocalLB{}
	if !lb.Can("job-a") {
		t.Fatal("local lb should always allow execution")
	}
}

type policyTestSchedule struct {
	gocron.BaseSchedule
	id string
}

func (j *policyTestSchedule) GetId() string {
	return j.id
}

func TestLeaderRegisterOnlyDefaultsTrue(t *testing.T) {
	options := NewStarterOptions("cron-a", map[string]string{})
	if !options.LeaderRegisterOnly {
		t.Fatal("expected leader_register_only to default to true")
	}
}

func TestLeaderRegisterOnlyCanBeDisabled(t *testing.T) {
	options := NewStarterOptions("cron-a", map[string]string{
		"leader_register_only": "false",
	})
	if options.LeaderRegisterOnly {
		t.Fatal("expected leader_register_only to be false")
	}
}
