package main

import (
	"context"
	"time"

	"back-core-banjay/pkg/mlog"
)

func main() {
	logger := mlog.New()
	logger.Info("consumer-user started")

	ctx := context.Background()
	_ = ctx

	// TODO: subscribe to message broker and process jobs
	ticker := time.NewTicker(30 * time.Second)
	for range ticker.C {
		logger.Info("consumer-user heartbeat")
	}
}
