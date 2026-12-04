package cron_starter

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	goframeworkredis "github.com/kordar/goframework-goredis"
	"github.com/kordar/gocron"
	"github.com/redis/go-redis/v9"
)

type RedisJobLock struct {
	client redis.UniversalClient
	prefix string
	nodeId string
	ttl    time.Duration
}

func NewRedisJobLock(client redis.UniversalClient, prefix, nodeId string, ttl time.Duration) *RedisJobLock {
	return &RedisJobLock{
		client: client,
		prefix: prefix,
		nodeId: nodeId,
		ttl:    ttl,
	}
}

func loadJobLock(name string, options *StarterOptions) gocron.JobLock {
	if !options.LockEnable {
		return nil
	}

	redisName := options.LockRedis
	if redisName == "" {
		redisName = options.LbRedis
	}
	if redisName == "" {
		slog.Error("lock_enable requires lock_redis or lb_redis", "module", name)
		os.Exit(1)
	}
	if !goframeworkredis.HasRedisInstance(redisName) {
		slog.Error("redis instance is required for job lock", "module", name, "redis", redisName)
		os.Exit(1)
	}

	prefix := options.LockPrefix
	if prefix == "" {
		if options.LbRedisPrefix != "" {
			prefix = options.LbRedisPrefix + ":lock:" + options.Id
		} else {
			prefix = "cron:lock:" + options.Id
		}
	}

	return NewRedisJobLock(
		goframeworkredis.GetRedisClient(redisName),
		prefix,
		options.NodeId,
		time.Second*time.Duration(options.LockTTL),
	)
}

func (l *RedisJobLock) TryLock(job gocron.Schedule) (func(), bool) {
	key := fmt.Sprintf("%s:%s", l.prefix, job.GetId())
	ctx := context.Background()

	ok, err := l.client.SetNX(ctx, key, l.nodeId, l.ttl).Result()
	if err != nil || !ok {
		return nil, false
	}

	return func() {
		script := `if redis.call("get", KEYS[1]) == ARGV[1] then return redis.call("del", KEYS[1]) else return 0 end`
		_ = l.client.Eval(ctx, script, []string{key}, l.nodeId).Err()
	}, true
}
