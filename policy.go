package cron_starter

import "github.com/kordar/gocron"

const (
	StrategyHashring = "hashring"
	StrategyLeader   = "leader"
)

type LBPolicy struct {
	lb LB
}

func NewLBPolicy(lb LB) gocron.ExecutionPolicy {
	return LBPolicy{lb: lb}
}

func (p LBPolicy) ShouldExecute(job gocron.Schedule) bool {
	return p.lb.Can(job.GetId())
}

func resolveDistributedStrategy(options *StarterOptions) string {
	if options.DistributedStrategy != "" {
		return options.DistributedStrategy
	}
	if options.Mode == ModeLeader {
		return StrategyLeader
	}
	return StrategyHashring
}
