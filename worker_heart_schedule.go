package cron_starter

import (
	"log/slog"
	"strings"

	"github.com/kordar/gocron"
	goframeworkcron "github.com/kordar/goframework-cron"
	"github.com/kordar/goresty"
)

type WorkerHeartSchedule struct {
	feign   *goresty.Feign
	options *StarterOptions
	*gocron.BaseSchedule
}

func NewWorkerHeartSchedule(feign *goresty.Feign, options *StarterOptions) *WorkerHeartSchedule {
	return &WorkerHeartSchedule{feign, options, &gocron.BaseSchedule{}}
}

func (h *WorkerHeartSchedule) GetId() string {
	return "#worker-heartbeat"
}

func (h *WorkerHeartSchedule) GetSpec() string {
	if h.options.WorkerHeartbeatSpec != "" {
		return h.options.WorkerHeartbeatSpec
	}
	return h.BaseSchedule.GetSpec()
}

func (h *WorkerHeartSchedule) Execute() {
	items := goframeworkcron.StateJob(h.options.Id)
	fetchMethod := FetchMethod{}
	_, err := h.feign.Request().SetBody(items).SetResult(&fetchMethod).Post(h.options.WorkerHeartbeatUrl)
	if err != nil {
		slog.Warn("worker heartbeat request failed",
			"instance", h.options.Id,
			"schedule", h.GetId(),
			"url", h.options.WorkerHeartbeatUrl,
			"err", err,
		)
		return
	}

	slog.Info("worker heartbeat response",
		"instance", h.options.Id,
		"schedule", h.GetId(),
		"response", fetchMethod,
	)

	if strings.HasPrefix(fetchMethod.Name, "#") {
		return
	}

	if fetchMethod.Name == "stop-job" {
		goframeworkcron.PauseJob(h.options.Id, fetchMethod.JobId)
	}

	if fetchMethod.Name == "start-job" {
		goframeworkcron.ResumeJob(h.options.Id, fetchMethod.JobId)
	}

	if fetchMethod.Name == "reload-job" {
		goframeworkcron.ReloadJob(h.options.Id, fetchMethod.JobId)
	}
}
