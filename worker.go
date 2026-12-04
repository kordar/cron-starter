package cron_starter

import (
	"log/slog"
	"os"
	"time"

	"github.com/go-resty/resty/v2"
	goframeworkcron "github.com/kordar/goframework-cron"
	goframeworkresty "github.com/kordar/goframework-resty"
	"github.com/kordar/goresty"
	"github.com/spf13/cast"
)

func loadWorker(name string, options *StarterOptions) {

	if options.NodeType != "worker" {
		return
	}

	feign := getFeign(name, options)
	goframeworkcron.AddJob(options.Id, NewWorkerHeartSchedule(feign, options))
}

func getFeign(name string, options *StarterOptions) *goresty.Feign {
	if options.NodeId == "" {
		slog.Error("node_id is required", "module", name)
		os.Exit(1)
	}

	if options.WorkerFeignHost == "" {
		slog.Error("worker_feign_host is required", "module", name)
		os.Exit(1)
	}

	attachWorkerHeaders := func(feign *goresty.Feign) {
		feign.OnBeforeRequest(func(client *resty.Client, request *resty.Request) error {
			if options.WorkerHeartbeatToken != "" {
				request.SetHeader("X-Cron-Token", options.WorkerHeartbeatToken)
			}
			if options.NodeId != "" {
				request.SetHeader("X-Cron-Node", options.NodeId)
			}
			if options.Id != "" {
				request.SetHeader("X-Cron-Instance", options.Id)
			}
			if options.WorkerFeignTrace == "enable" {
				request.EnableTrace()
			}
			return nil
		})
	}

	if options.WorkerFeign != "" && goframeworkresty.HasFeignInstance(options.WorkerFeign) {
		feign := goframeworkresty.GetFeignClient(options.WorkerFeign)
		attachWorkerHeaders(feign)
		return feign
	}

	feign := goresty.NewFeign(nil)
	attachWorkerHeaders(feign)

	feign.Options(func(client *resty.Client) {
		client.SetBaseURL(options.WorkerFeignHost)
		if options.WorkerFeignDebug == "enable" {
			client.SetDebug(true)
		}
		if options.WorkerFeignTimeout != 0 {
			remoteTimeout := cast.ToDuration(options.WorkerFeignTimeout)
			client.SetTimeout(time.Second * remoteTimeout)
		}
		if options.WorkerFeignRetryCount != 0 {
			client.SetRetryCount(options.WorkerFeignRetryCount)
		}
		if options.WorkerFeignRetryWaitTime != 0 {
			remoteRetryWaitTime := cast.ToDuration(options.WorkerFeignRetryWaitTime)
			client.SetRetryWaitTime(time.Second * remoteRetryWaitTime)
		}
	})

	feign.OnError(func(request *resty.Request, err error) {
		slog.Error("worker feign request failed", "module", name, "err", err)
	})

	return feign
}

type FetchMethod struct {
	Name  string      `json:"name"`
	JobId string      `json:"job_id"`
	Param interface{} `json:"param"`
}
