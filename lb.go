package cron_starter

import (
	"log/slog"
	"os"
	"time"

	goframeworkredis "github.com/kordar/goframework-goredis"
	"github.com/kordar/registry"
	registry_goredis "github.com/kordar/registry-goredis"
)

type LBNode struct {
	Id          string    `json:"node"`
	RefreshTime time.Time `json:"refresh_time"`
	Status      string    `json:"status"`
	Weight      int       `json:"weight"`
}

type LB interface {
	Can(key string) bool
	Load(value []string)
}

func StartRedisRegistry(options *StarterOptions, lb LB) {

	if !goframeworkredis.HasRedisInstance(options.LbRedis) {
		slog.Error("redis instance is required for redis registry", "redis", options.LbRedis)
		os.Exit(1)
	}

	if options.LbRedisPrefix == "" {
		slog.Error("lb_redis_prefix is required for redis registry")
		os.Exit(1)
	}

	if options.LbRedisChannel == "" {
		slog.Error("lb_redis_channel is required for redis registry")
		os.Exit(1)
	}

	redisClient := goframeworkredis.GetRedisClient(options.LbRedis)
	var redisnoderegistry registry.Registry = registry_goredis.NewRedisNodeRegistry(redisClient, &registry_goredis.RedisNodeRegistryOptions{
		Prefix:  options.LbRedisPrefix,
		Node:    options.NodeId,
		Timeout: time.Second * time.Duration(options.LbRedisTimeout),
		Channel: options.LbRedisChannel,
		Weight:  options.LbRedisWeight,
		Reload: func(value []string, channel string) {
			lb.Load(value)
		},
		Heartbeat: time.Second * time.Duration(options.LbRedisHeartbeat),
	})
	redisnoderegistry.Listener()
	_ = redisnoderegistry.Register()
}
