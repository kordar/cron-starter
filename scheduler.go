package cron_starter

import (
	"github.com/kordar/gocron"
	goframeworkcron "github.com/kordar/goframework-cron"
	logger "github.com/kordar/gologger"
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
		logger.Fatalf("[%s] distributed mode requires parameter \"node_id\"", name)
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
		logger.Fatalf("[%s] unsupported distributed lb provider %q", name, options.Lb)
	default:
		logger.Fatalf("[%s] unsupported distributed strategy %q, use %q or %q", name, strategy, StrategyHashring, StrategyLeader)
	}
	return &SchedulerContext{}
}
