module github.com/kordar/cron-starter/fx/v2

go 1.22

require (
	github.com/kordar/cron-starter v0.0.0
	github.com/kordar/gocfg-load-module/fx/v2 v2.0.0
	github.com/kordar/gocron v1.1.1
	github.com/kordar/goframework-cron v1.1.2
	github.com/spf13/cast v1.7.1
	go.uber.org/fx v1.24.0
)

require (
	github.com/cespare/xxhash/v2 v2.2.0 // indirect
	github.com/dgryski/go-rendezvous v0.0.0-20200823014737-9f7001d12a5f // indirect
	github.com/go-resty/resty/v2 v2.16.5 // indirect
	github.com/kordar/godb v0.1.1 // indirect
	github.com/kordar/goframework-goredis v0.1.1 // indirect
	github.com/kordar/goframework-resty v0.0.2 // indirect
	github.com/kordar/gologger v0.0.8 // indirect
	github.com/kordar/goresty v0.0.3 // indirect
	github.com/kordar/hashring v0.0.0-20180426073119-5d542568fdbd // indirect
	github.com/kordar/registry v0.0.3 // indirect
	github.com/kordar/registry-goredis v0.0.2 // indirect
	github.com/redis/go-redis/v9 v9.6.1 // indirect
	github.com/robfig/cron/v3 v3.0.1 // indirect
	go.uber.org/dig v1.19.0 // indirect
	go.uber.org/multierr v1.10.0 // indirect
	go.uber.org/zap v1.26.0 // indirect
	golang.org/x/net v0.33.0 // indirect
	golang.org/x/sys v0.28.0 // indirect
)

replace (
	github.com/kordar/cron-starter => ../
	github.com/kordar/gocron => ../../../packages/gocron
	github.com/kordar/goframework-cron => ../../../packages/goframework-cron
)
