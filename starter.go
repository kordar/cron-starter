package cron_starter

import (
	"github.com/kordar/gocron"
	goframeworkcron "github.com/kordar/goframework-cron"
	logger "github.com/kordar/gologger"
	"github.com/spf13/cast"
)

type CronModule struct {
	name string
	args map[string]interface{}
	load func(moduleName string, itemId string, item map[string]string)
}

func NewCronModule(name string, load func(moduleName string, itemId string, item map[string]string), args map[string]interface{}) *CronModule {
	return &CronModule{name, args, load}
}

func (m CronModule) Name() string {
	return m.name
}

func (m CronModule) runFn() (gocron.InitializeFunction, gocron.RuntimeFunction) {
	var initializeFn gocron.InitializeFunction
	if m.args != nil && m.args["cfgFn"] != nil {
		initializeFn = m.args["cfgFn"].(gocron.InitializeFunction)

	} else {
		initializeFn = DefaultInitializeFn
	}

	var runtimeFn gocron.RuntimeFunction
	if m.args != nil && m.args["validateFn"] != nil {
		runtimeFn = m.args["validateFn"].(gocron.RuntimeFunction)
	} else {
		runtimeFn = func(job gocron.Schedule) bool {
			return true
		}
	}

	return initializeFn, runtimeFn
}

func (m CronModule) _load(id string, cfg map[string]string) {

	if id == "" {
		logger.Fatalf("[%s] the attribute id cannot be empty.", m.Name())
		return
	}

	starterOptions := NewStarterOptions(id, cfg)
	mode := resolveMode(starterOptions)
	if starterOptions.Mode != "" {
		mode = starterOptions.Mode
	}
	strategy := resolveDistributedStrategy(starterOptions)
	scheduler := loadScheduler(m.Name(), starterOptions)
	jobLock := loadJobLock(m.Name(), starterOptions)

	fn1, fn2 := m.runFn()
	err := InitGocronInstance(id, map[string]string{
		gocron.CfgKeyMode:     mode,
		gocron.CfgKeyNodeId:   starterOptions.NodeId,
		gocron.CfgKeyNodeAddr: cfg["node_addr"],
		"strategy":            strategy,
	}, fn1, buildExecutionPolicy(scheduler.LB, fn2), jobLock, scheduler.Gate)

	// 配置节点类型为work时，生成rest请求对象，并插入提交定时任务进行心跳维护。
	loadWorker(m.Name(), starterOptions)

	if err != nil {
		logger.Fatalf("[%s] failed to initialize gocron instance.", m.Name())
	}

	if m.load != nil {
		m.load(m.name, id, cfg)
		logger.Debugf("[%s] triggering custom loader completion", m.Name())
	}

	if scheduler.Gate != nil {
		goframeworkcron.SyncRegistration(id)
	}

	logger.Infof("[%s] loading module '%s' successfully", m.Name(), id)
}

func (m CronModule) Load(value interface{}) {
	items := cast.ToStringMap(value)
	if items["id"] != nil {
		id := cast.ToString(items["id"])
		m._load(id, cast.ToStringMapString(value))
		return
	}

	for key, item := range items {
		m._load(key, cast.ToStringMapString(item))
	}
}

func (m CronModule) Close() {
}
