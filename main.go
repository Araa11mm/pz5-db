package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return fmt.Errorf("DATABASE_URL is not set")
	}

	db, err := openDB(dsn)
	if err != nil {
		return fmt.Errorf("openDB: %w", err)
	}
	defer db.Close()

	repo := NewRepo(db)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Second,
	)
	defer cancel()

	id, err := repo.CreateTask(ctx, "Task for ID lookup")
	if err != nil {
		return fmt.Errorf("CreateTask: %w", err)
	}
	log.Printf("Inserted task id=%d", id)

	batch := []string{"Batch task A", "Batch task B"}
	if err := repo.CreateMany(ctx, batch); err != nil {
		return fmt.Errorf("CreateMany: %w", err)
	}
	log.Printf("Committed batch: %d tasks", len(batch))

	found, err := repo.FindByID(ctx, id)
	if err != nil {
		return fmt.Errorf("FindByID: %w", err)
	}
	printTasks("Found by ID", []Task{*found})

	completed, err := repo.ListDone(ctx, true)
	if err != nil {
		return fmt.Errorf("ListDone true: %w", err)
	}
	printTasks("Done tasks", completed)

	pending, err := repo.ListDone(ctx, false)
	if err != nil {
		return fmt.Errorf("ListDone false: %w", err)
	}
	printTasks("Not done tasks", pending)

	tasks, err := repo.ListTasks(ctx)
	if err != nil {
		return fmt.Errorf("ListTasks: %w", err)
	}
	printTasks("All tasks", tasks)

	return nil
}

func printTasks(label string, tasks []Task) {
	fmt.Printf("\n=== %s ===\n", label)

	if len(tasks) == 0 {
		fmt.Println("(none)")
		return
	}

	for _, task := range tasks {
		fmt.Printf("#%d | %-24s | done=%-5v | %s\n",
			task.ID,
			task.Title,
			task.Done,
			task.CreatedAt.Format(time.RFC3339),
		)
	}
}
