package main

import (
	"context"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"
)

func TestConnectionPool(t *testing.T) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("Set DATABASE_URL before running this check")
	}

	settings := []struct {
		maxOpen int
		maxIdle int
	}{
		{maxOpen: 1, maxIdle: 1},
		{maxOpen: 5, maxIdle: 5},
		{maxOpen: 10, maxIdle: 5},
	}

	for _, setting := range settings {
		t.Run(fmt.Sprintf("max_open_%d", setting.maxOpen), func(t *testing.T) {
			db, err := openDB(dsn)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()

			db.SetMaxOpenConns(setting.maxOpen)
			db.SetMaxIdleConns(setting.maxIdle)

			ctx, cancel := context.WithTimeout(
				context.Background(),
				8*time.Second,
			)
			defer cancel()

			const requests = 20
			errs := make(chan error, requests)
			var wg sync.WaitGroup

			start := time.Now()

			for i := 0; i < requests; i++ {
				wg.Add(1)

				go func() {
					defer wg.Done()

					_, err := db.ExecContext(
						ctx,
						"SELECT pg_sleep(0.05)",
					)
					errs <- err
				}()
			}

			wg.Wait()
			elapsed := time.Since(start)
			close(errs)

			for err := range errs {
				if err != nil {
					t.Fatal(err)
				}
			}

			stats := db.Stats()

			t.Logf(
				"max_open=%d max_idle=%d requests=%d duration=%s",
				setting.maxOpen,
				setting.maxIdle,
				requests,
				elapsed.Round(time.Millisecond),
			)
			t.Logf(
				"wait_count=%d wait_time=%s",
				stats.WaitCount,
				stats.WaitDuration.Round(time.Millisecond),
			)
		})
	}
}
