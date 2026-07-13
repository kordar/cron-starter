package cron_starter

import (
	"github.com/kordar/gocron"
	goframeworkcron "github.com/kordar/goframework-cron"
)

func InitGocronInstance(
	id string,
	cfg map[string]string,
	initFn gocron.InitializeFunction,
	policy gocron.ExecutionPolicy,
	lock gocron.JobLock,
	gate gocron.RegistrationGate,
) error {
	return goframeworkcron.AddGocronInstanceWithOptions(id, goframeworkcron.GocronOptions{
		Cfg:              cfg,
		InitFn:           initFn,
		ExecutionPolicy:  policy,
		JobLock:          lock,
		RegistrationGate: gate,
	})
}

func buildExecutionPolicy(lb LB, validateFn gocron.RuntimeFunction) gocron.ExecutionPolicy {
	policies := make([]gocron.ExecutionPolicy, 0, 2)
	if lb != nil {
		policies = append(policies, NewLBPolicy(lb))
	}
	if validateFn != nil {
		policies = append(policies, gocron.NewRuntimeFunctionPolicy(validateFn))
	}
	if len(policies) == 0 {
		return gocron.LocalPolicy{}
	}
	if len(policies) == 1 {
		return policies[0]
	}
	return gocron.NewChainedPolicy(policies...)
}
