package cron_starter

import (
	"fmt"
	"strings"

	goframeworkredis "github.com/kordar/goframework-goredis"
	"github.com/spf13/cast"
)

func requiredRedisInstances(cfg map[string]string) []string {
	mode := resolveConfigMode(cfg)
	if mode != "distributed" {
		return nil
	}

	seen := make(map[string]struct{})
	names := make([]string, 0, 2)

	if r := strings.TrimSpace(cfg["lb_redis"]); r != "" {
		if _, ok := seen[r]; !ok {
			seen[r] = struct{}{}
			names = append(names, r)
		}
	}

	if cast.ToBool(cfg["lock_enable"]) {
		lockRedis := strings.TrimSpace(cfg["lock_redis"])
		if lockRedis == "" {
			lockRedis = strings.TrimSpace(cfg["lb_redis"])
		}
		if lockRedis != "" {
			if _, ok := seen[lockRedis]; !ok {
				seen[lockRedis] = struct{}{}
				names = append(names, lockRedis)
			}
		}
	}

	return names
}

func resolveConfigMode(cfg map[string]string) string {
	mode := strings.TrimSpace(cfg["mode"])
	switch mode {
	case "leader":
		return "distributed"
	case "local", "distributed":
		return mode
	case "":
		if strings.TrimSpace(cfg["lb"]) != "" {
			return "distributed"
		}
		return "local"
	default:
		return mode
	}
}

func validateRedisDependencies(cfg InstanceConfig) error {
	for _, name := range requiredRedisInstances(cfg.Config) {
		if goframeworkredis.HasRedisInstance(name) {
			continue
		}
		return fmt.Errorf(
			"cron-starter: redis instance %q is required for cron instance %q; register goredis-starter/fx first with WithIndex lower than cron (e.g. goredis=1, cron=%d)",
			name,
			cfg.ID,
			RecommendedLoadIndex,
		)
	}
	return nil
}
