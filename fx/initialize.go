package cron_starter

import "github.com/kordar/gocron"

// DefaultInitializeFn 生成代码层调度元数据（GetSpec / 默认值），DB 调度通过 ChainInitializeFn 覆盖。
func DefaultInitializeFn(job gocron.Schedule) map[string]string {
	cfg := schedulingMetaFromJob(job)
	for k, v := range job.Config() {
		switch k {
		case "spec", "description", "tag":
			continue
		default:
			cfg[k] = v
		}
	}
	return cfg
}

func schedulingMetaFromJob(job gocron.Schedule) map[string]string {
	cfg := map[string]string{}
	if spec := gocron.CodeSpec(job); spec != "" {
		cfg["spec"] = spec
	} else {
		cfg["spec"] = gocron.DefaultJobSpec
	}
	if desc := gocron.CodeDescription(job); desc != "" {
		cfg["description"] = desc
	}
	if tag := gocron.CodeTag(job); tag != "" {
		cfg["tag"] = tag
	}
	return cfg
}

func cloneStringMap(src map[string]string) map[string]string {
	if len(src) == 0 {
		return map[string]string{}
	}
	dst := make(map[string]string, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

// ChainInitializeFn 在代码层初始化之后叠加 DB 调度，DB spec 优先级最高。
func ChainInitializeFn(base gocron.InitializeFunction, extra gocron.InitializeFunction) gocron.InitializeFunction {
	if extra == nil {
		return base
	}
	if base == nil {
		return extra
	}
	return func(job gocron.Schedule) map[string]string {
		return gocron.BuildInitConfig(base, extra, job)
	}
}
