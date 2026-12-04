package cron_starter

import (
	"context"
	"log/slog"
	"os"
	"sync/atomic"
	"time"

	goframeworkredis "github.com/kordar/goframework-goredis"
	"github.com/redis/go-redis/v9"
)

type RedisLeader struct {
	client   redis.UniversalClient
	key      string
	nodeId   string
	ttl      time.Duration
	isLeader atomic.Bool
	onChange func(bool)
}

func NewRedisLeader(client redis.UniversalClient, key, nodeId string, ttl time.Duration) *RedisLeader {
	return &RedisLeader{
		client: client,
		key:    key,
		nodeId: nodeId,
		ttl:    ttl,
	}
}

func startRedisLeader(name string, options *StarterOptions) *RedisLeader {
	redisName := options.LbRedis
	if redisName == "" {
		slog.Error("leader strategy requires lb_redis", "module", name)
		os.Exit(1)
	}
	if !goframeworkredis.HasRedisInstance(redisName) {
		slog.Error("redis instance is required for leader election", "module", name, "redis", redisName)
		os.Exit(1)
	}

	key := options.LbRedisPrefix + ":leader:" + options.Id
	if options.LbRedisPrefix == "" {
		key = "cron:leader:" + options.Id
	}

	leader := NewRedisLeader(
		goframeworkredis.GetRedisClient(redisName),
		key,
		options.NodeId,
		time.Second*time.Duration(options.LbRedisTimeout),
	)
	leader.Start()
	return leader
}

func (l *RedisLeader) SetOnChange(fn func(bool)) {
	l.onChange = fn
}

func (l *RedisLeader) Start() {
	l.tick()

	interval := l.ttl / 3
	if interval < time.Second {
		interval = time.Second
	}

	ticker := time.NewTicker(interval)
	go func() {
		for range ticker.C {
			l.tick()
		}
	}()
}

func (l *RedisLeader) tick() {
	wasLeader := l.isLeader.Load()
	ctx := context.Background()
	val, err := l.client.Get(ctx, l.key).Result()
	if err == redis.Nil {
		ok, acquireErr := l.client.SetNX(ctx, l.key, l.nodeId, l.ttl).Result()
		if acquireErr != nil {
			l.isLeader.Store(false)
			l.notifyChange(wasLeader)
			return
		}
		l.isLeader.Store(ok)
		l.notifyChange(wasLeader)
		return
	}
	if err != nil {
		l.isLeader.Store(false)
		l.notifyChange(wasLeader)
		return
	}

	if val == l.nodeId {
		_ = l.client.Expire(ctx, l.key, l.ttl).Err()
		l.isLeader.Store(true)
		l.notifyChange(wasLeader)
		return
	}

	l.isLeader.Store(false)
	l.notifyChange(wasLeader)
}

func (l *RedisLeader) notifyChange(wasLeader bool) {
	if l.onChange != nil && wasLeader != l.isLeader.Load() {
		l.onChange(l.isLeader.Load())
	}
}

func (l *RedisLeader) IsLeader() bool {
	return l.isLeader.Load()
}

type LeaderLB struct {
	leader *RedisLeader
}

func NewLeaderLB(leader *RedisLeader) *LeaderLB {
	return &LeaderLB{leader: leader}
}

func (l *LeaderLB) Can(string) bool {
	return l.leader.IsLeader()
}

func (LeaderLB) Load([]string) {}
