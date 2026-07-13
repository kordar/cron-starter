package cron_starter

const (
	ModeLocal       = "local"
	ModeDistributed = "distributed"
	ModeLeader      = "leader"
)

// LocalLB runs every job on the current node.
type LocalLB struct{}

func (LocalLB) Can(string) bool {
	return true
}

func (LocalLB) Load([]string) {}

// DistributedLB decides whether the current node should execute a job.
type DistributedLB interface {
	LB
}

func resolveMode(options *StarterOptions) string {
	if options.Mode != "" {
		if options.Mode == ModeLeader {
			return ModeDistributed
		}
		return options.Mode
	}
	if options.Lb != "" {
		return ModeDistributed
	}
	return ModeLocal
}
