package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type WorkerConfig struct {
	ExpressWorkerCount int
	NormalWorkerCount  int
	ExpressQueueSize   int
	NormalQueueSize    int
	BatchSize          int
	PollInterval       time.Duration
	LeaseDuration      time.Duration
	WorkerID           string
}

func LoadWorkerConfig() (WorkerConfig, error) {
	var cfg WorkerConfig

	var err error

	if cfg.ExpressWorkerCount, err = getInt("EXPRESS_WORKER_COUNT"); err != nil {
		return cfg, err
	}

	if cfg.NormalWorkerCount, err = getInt("NORMAL_WORKER_COUNT"); err != nil {
		return cfg, err
	}

	if cfg.ExpressQueueSize, err = getInt("EXPRESS_QUEUE_SIZE"); err != nil {
		return cfg, err
	}

	if cfg.NormalQueueSize, err = getInt("NORMAL_QUEUE_SIZE"); err != nil {
		return cfg, err
	}

	if cfg.BatchSize, err = getInt("OUTBOX_BATCH_SIZE"); err != nil {
		return cfg, err
	}

	pollInterval, err := getInt("OUTBOX_POLL_INTERVAL_MS")
	if err != nil {
		return cfg, err
	}
	cfg.PollInterval = time.Duration(pollInterval) * time.Millisecond

	leaseDuration, err := getInt("OUTBOX_LEASE_DURATION_SECONDS")
	if err != nil {
		return cfg, err
	}
	cfg.LeaseDuration = time.Duration(leaseDuration) * time.Second

	cfg.WorkerID = os.Getenv("WORKER_ID")
	if cfg.WorkerID == "" {
		return cfg, fmt.Errorf("WORKER_ID is required")
	}
	return cfg, nil
}

func getInt(key string) (int, error) {
	value := os.Getenv(key)

	number, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("invalid environment variable %s: %w", key, err)
	}

	return number, nil
}
