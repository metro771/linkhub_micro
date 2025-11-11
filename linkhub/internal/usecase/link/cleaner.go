package link

import (
	"context"
	"log/slog"
	"time"
)

type Cleaner struct {
	repo Repository
	log  *slog.Logger
	quit chan struct{}
}

func New(repo Repository, log *slog.Logger) *Cleaner {
	return &Cleaner{
		repo: repo,
		log:  log,
		quit: make(chan struct{}),
	}
}

func (c *Cleaner) Start(interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
				if err := c.repo.DeleteExpired(ctx); err != nil {
					c.log.Error("cant delete expired links")
				} else {
					c.log.Info("cleaner worked succesfully")
				}

				cancel()

			case <-c.quit:
				c.Stop()
				return
			}
		}
	}()
}

func (c *Cleaner) Stop() {
	close(c.quit)
}
