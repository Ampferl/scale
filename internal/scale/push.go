package scale

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	"log"
	"os"
	"strings"
	"sync"
)

func Push(client *redis.Client, cmd string) string {
	ctx := context.Background()

	jobID := fmt.Sprintf("job-%s", uuid.New().String())
	jobData := map[string]string{"id": jobID, "cmd": cmd}

	jsonJob, _ := json.Marshal(jobData)
	client.LPush(ctx, "scale_queue", string(jsonJob))

	result, err := client.BLPop(ctx, 0, jobID).Result()
	if err != nil {
		log.Fatalf("Error waiting for result: %v", err)
	}

	return result[1]
}

func MultiPush(client *redis.Client, specifier string, filePath string, cmd string) {
	if !(strings.HasPrefix(specifier, "__") && strings.HasSuffix(specifier, "__")) {
		fmt.Println("error: specifier must start and end with __")
		os.Exit(1)
	}
	fileContent, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatalf("Error reading file '%s': %v", filePath, err)
	}
	lines := strings.Split(string(fileContent), "\n")
	var wg sync.WaitGroup
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		fullCmd := strings.ReplaceAll(cmd, specifier, line)

		wg.Add(1)
		go func(task, cmd string) {
			defer wg.Done()
			result := Push(client, cmd)
			fmt.Printf("__RESULT__ %s\n%s", task, result)
		}(line, fullCmd)
	}
	wg.Wait()
	//fmt.Println("All jobs processed.")
}
