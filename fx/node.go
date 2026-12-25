package cron_starter

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/kordar/gocfg"
	"github.com/kordar/gocron"
	goframeworkcron "github.com/kordar/goframework-cron"
	"github.com/kordar/nodeman"
)

var remoteAgents sync.Map

const (
	CmdJobStop   = "cron.job.stop"
	CmdJobStart  = "cron.job.start"
	CmdJobReload = "cron.job.reload"
)

func detachCronNode(id string) {
	if v, ok := remoteAgents.LoadAndDelete(id); ok {
		if agent, _ := v.(*nodeman.Agent); agent != nil {
			agent.Stop()
		}
	}
	if p := currentPlane(); p != nil {
		p.Detach(nodeman.RuntimeCron, id)
	}
}

type cronAdapter struct {
	id       string
	nodeID   string
	nodeType string
}

func (a cronAdapter) Runtime() string    { return nodeman.RuntimeCron }
func (a cronAdapter) InstanceID() string { return a.id }
func (a cronAdapter) NodeID() string {
	if a.nodeID != "" {
		return a.nodeID
	}
	return LocalNodeID()
}
func (a cronAdapter) NodeType() string {
	if nodeman.IsRemoteNodeType(a.nodeType) || NodeMaster() == nil {
		return nodeman.NodeTypeRemote
	}
	return nodeman.NodeTypeLocal
}

func (a cronAdapter) Snapshot(ctx context.Context) (map[string]any, error) {
	_ = ctx
	jobs := goframeworkcron.StateJob(a.id)
	objects := make([]map[string]any, 0, len(jobs))
	for _, job := range jobs {
		spec, desc, tag := jobMeta(job)
		objects = append(objects, map[string]any{
			"id":          job.JobId,
			"job_id":      job.JobId,
			"state":       job.State,
			"err":         job.Err,
			"spec":        spec,
			"description": desc,
			"tag":         tag,
			"data":        job.Data,
		})
	}
	return map[string]any{
		"objects":   objects,
		"jobs":      jobs,
		"job_count": len(jobs),
	}, nil
}

func (a cronAdapter) Handlers() []nodeman.CommandHandler {
	return []nodeman.CommandHandler{
		nodeman.HandlerFunc{
			CmdCode: CmdJobStop,
			CmdName: "停止任务",
			Params:  []string{"job_id"},
			Fn: func(ctx context.Context, params map[string]any) (*nodeman.CommandResult, error) {
				_ = ctx
				jobID, err := nodeman.MustParamString(params, "job_id")
				if err != nil {
					return nil, err
				}
				if !goframeworkcron.PauseJob(a.id, jobID) {
					return nil, fmt.Errorf("cron instance or job not found")
				}
				return &nodeman.CommandResult{Success: true, Message: "stopped"}, nil
			},
		},
		nodeman.HandlerFunc{
			CmdCode: CmdJobStart,
			CmdName: "启动任务",
			Params:  []string{"job_id"},
			Fn: func(ctx context.Context, params map[string]any) (*nodeman.CommandResult, error) {
				_ = ctx
				jobID, err := nodeman.MustParamString(params, "job_id")
				if err != nil {
					return nil, err
				}
				if !goframeworkcron.ResumeJob(a.id, jobID) {
					return nil, fmt.Errorf("cron job not found")
				}
				return &nodeman.CommandResult{Success: true, Message: "started"}, nil
			},
		},
		nodeman.HandlerFunc{
			CmdCode: CmdJobReload,
			CmdName: "重载任务",
			Params:  []string{"job_id"},
			Fn: func(ctx context.Context, params map[string]any) (*nodeman.CommandResult, error) {
				_ = ctx
				jobID, err := nodeman.MustParamString(params, "job_id")
				if err != nil {
					return nil, err
				}
				if !goframeworkcron.HasGocronInstance(a.id) {
					return nil, fmt.Errorf("cron instance not found")
				}
				goframeworkcron.ReloadJob(a.id, jobID)
				return &nodeman.CommandResult{Success: true, Message: "reloaded"}, nil
			},
		},
	}
}

func attachCronNode(cfg InstanceConfig) {
	if err := EnsureNodePlane(); err != nil {
		return
	}
	p := currentPlane()
	if p == nil {
		return
	}
	nodeID := strings.TrimSpace(cfg.Config["node_id"])
	nodeType := strings.TrimSpace(cfg.Config["node_type"])
	adapter := cronAdapter{id: cfg.ID, nodeID: nodeID, nodeType: nodeType}

	processCfg := nodeman.ParseProcessConfig(gocfg.GetSection("nodeman"))
	remoteURL := processCfg.RemoteURL
	if remoteURL == "" {
		remoteURL = strings.TrimSpace(cfg.Config["worker_feign_host"])
	}
	if remoteURL != "" && (processCfg.Remote() || nodeman.IsRemoteNodeType(nodeType) || p.Master() == nil) {
		if p.Master() == nil && processCfg.RemoteURL != "" {
			_, _ = p.Attach(adapter)
			return
		}
		token := processCfg.Token
		if token == "" {
			token = strings.TrimSpace(cfg.Config["worker_heartbeat_token"])
		}
		agent, err := nodeman.AttachRemote(
			nodeman.NewRemoteClient(remoteURL, token),
			adapter,
			nodeman.WithNodeIdentity(processCfg.Identity()),
		)
		if err == nil && agent != nil {
			remoteAgents.Store(cfg.ID, agent)
		}
		return
	}
	_, _ = p.Attach(adapter)
}

func jobMeta(job gocron.JobStateVO) (spec, desc, tag string) {
	if len(job.Data) == 0 || job.Data[0].Params == nil {
		return
	}
	params := job.Data[0].Params
	spec, _ = params["spec"].(string)
	desc, _ = params["description"].(string)
	tag, _ = params["tag"].(string)
	return
}
