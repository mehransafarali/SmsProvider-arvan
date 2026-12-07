package config

import (
	"fmt"
	"os"
	"strconv"
)

type WorkerConfig struct {
	ExpressWorkerCount int
	NormalWorkerCount  int
	ExpressQueueSize   int
	NormalQueueSize    int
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
