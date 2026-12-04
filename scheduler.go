package cron_starter

import (
	"log/slog"
	"os"

	"github.com/kordar/gocron"
	goframeworkcron "github.com/kordar/goframework-cron"
)

type SchedulerContext struct {
	LB   LB
	Gate gocron.RegistrationGate
}

func loadScheduler(name string, options *StarterOptions) *SchedulerContext {
	mode := resolveMode(options)
	switch mode {
	case ModeLocal:
		return &SchedulerContext{}
	case ModeDistributed:
		return loadDistributedScheduler(name, options)
	default:
		return &SchedulerContext{}
	}
}

func loadDistributedScheduler(name string, options *StarterOptions) *SchedulerContext {
	if options.NodeId == "" {
		slog.Error("distributed mode requires node_id", "module", name)
		os.Exit(1)
	}
	if options.Lb == "" {
		options.Lb = "redis"
	}

	strategy := resolveDistributedStrategy(options)
	switch strategy {
	case StrategyLeader:
		leader := startRedisLeader(name, options)
		if options.LeaderRegisterOnly {
			leader.SetOnChange(func(bool) {
				goframeworkcron.SyncRegistration(options.Id)
			})
			return &SchedulerContext{
				Gate: gocron.NewFuncGate(leader.IsLeader),
			}
		}
		return &SchedulerContext{LB: NewLeaderLB(leader)}
	case StrategyHashring:
		if options.Lb == "redis" {
			lbNodeWithRedis := NewLBNodeWithRedis(options.NodeId, options.HashringSpots)
			StartRedisRegistry(options, lbNodeWithRedis)
			return &SchedulerContext{LB: lbNodeWithRedis}
		}
		slog.Error("unsupported distributed lb provider", "module", name, "lb", options.Lb)
		os.Exit(1)
	default:
		slog.Error("unsupported distributed strategy", "module", name, "strategy", strategy, "supported", []string{StrategyHashring, StrategyLeader})
		os.Exit(1)
	}
	return &SchedulerContext{}
}
