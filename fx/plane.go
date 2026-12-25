package cron_starter

import (
	"fmt"
	"sync"
	"time"

	"github.com/kordar/gocfg"
	goframeworkgoredis "github.com/kordar/goframework-goredis"
	"github.com/kordar/nodeman"
	"github.com/redis/go-redis/v9"
)

var (
	planeMu sync.Mutex
	plane   *nodeman.Plane
)

func redisClient(cfg nodeman.ProcessConfig) redis.UniversalClient {
	if !cfg.NeedsRedis() || !goframeworkgoredis.HasRedisInstance(cfg.RedisID) {
		return nil
	}
	return goframeworkgoredis.GetRedisClient(cfg.RedisID)
}

// EnsureNodePlane 按 [nodeman] 拉起 cron 自己的 Master。
func EnsureNodePlane() error {
	planeMu.Lock()
	defer planeMu.Unlock()
	if plane != nil {
		return nil
	}
	cfg := nodeman.ParseProcessConfig(gocfg.GetSection("nodeman"))
	p, err := nodeman.OpenPlane(nodeman.RuntimeCron, cfg, redisClient(cfg))
	if err != nil {
		return err
	}
	plane = p
	return nil
}

func StopNodePlane() {
	planeMu.Lock()
	p := plane
	plane = nil
	planeMu.Unlock()
	if p != nil {
		p.Close()
	}
}

func currentPlane() *nodeman.Plane {
	planeMu.Lock()
	defer planeMu.Unlock()
	return plane
}

func NodeMaster() *nodeman.Master {
	if p := currentPlane(); p != nil {
		return p.Master()
	}
	return nil
}

func NodePlaneReady() bool {
	p := currentPlane()
	return p != nil && p.Ready()
}

func IsCluster() bool {
	p := currentPlane()
	return p != nil && p.IsCluster()
}

func LocalNodeID() string {
	if p := currentPlane(); p != nil {
		return p.LocalNodeID()
	}
	return "local"
}

func IsLocalNode(nodeID string) bool {
	if p := currentPlane(); p != nil {
		return p.IsLocalNode(nodeID)
	}
	return nodeID == "" || nodeID == "local"
}

func ListNodes(instanceID string) []nodeman.Node {
	if p := currentPlane(); p != nil {
		return p.ListNodes(instanceID)
	}
	return nil
}

func GetNode(instanceID, nodeID string) (nodeman.Node, bool) {
	if p := currentPlane(); p != nil {
		return p.GetNode(instanceID, nodeID)
	}
	return nodeman.Node{}, false
}

func ListCommands(instanceID, nodeID string) []nodeman.CommandSpec {
	if p := currentPlane(); p != nil {
		return p.ListCommands(instanceID, nodeID)
	}
	return nil
}

func ListRecords(instanceID, nodeID string, limit int) []nodeman.CommandRecord {
	if p := currentPlane(); p != nil {
		return p.ListRecords(instanceID, nodeID, limit)
	}
	return nil
}

func PreferredNodeID(instanceID string) string {
	if p := currentPlane(); p != nil {
		return p.PreferredNodeID(instanceID)
	}
	return LocalNodeID()
}

func Dispatch(instanceID, nodeID, code string, params map[string]any) (nodeman.DispatchResult, error) {
	p := currentPlane()
	if p == nil {
		return nodeman.DispatchResult{}, fmt.Errorf("cron node plane unavailable")
	}
	return p.Dispatch(instanceID, nodeID, code, params)
}

func DispatchAndWait(instanceID, nodeID, code string, params map[string]any, timeout time.Duration) error {
	p := currentPlane()
	if p == nil {
		return fmt.Errorf("cron node plane unavailable")
	}
	return p.DispatchAndWait(instanceID, nodeID, code, params, timeout)
}

func Elect(instanceID string) nodeman.Elector {
	if p := currentPlane(); p != nil {
		return p.Elect(instanceID)
	}
	return nodeman.LocalElector{}
}
