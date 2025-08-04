package scale

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	"log"
	"os/exec"
	"sync"
)

func Pop(client *redis.Client) {
	ctx := context.Background()
	mainQueue := "scale_queue"
	workerID := fmt.Sprintf("worker-%s", uuid.New().String())
	processingQueue := fmt.Sprintf("processing-%s", workerID)

	fmt.Printf("Worker %s started. Listening on queue %s.\n", workerID, mainQueue)

	for {
		cmdJson, err := client.BRPopLPush(ctx, mainQueue, processingQueue, 0).Result()
		if err != nil {
			log.Fatalf("Error popping command: %v", err)
		}

		var jobData map[string]string
		err = json.Unmarshal([]byte(cmdJson), &jobData)
		if err != nil {
			fmt.Printf("Error unmarshalling command: %v. Removing invalid job from processing queue.", err)
			client.LRem(ctx, processingQueue, 1, cmdJson)
			continue
		}

		jobID := jobData["id"]
		cmd := jobData["cmd"]

		fmt.Printf("[%s] Executing command '%s'\n", jobID, cmd)
		command := exec.Command("sh", "-c", cmd)
		output, err := command.CombinedOutput()

		outputStr := string(output)
		if err != nil {
			outputStr = fmt.Sprintf("Error: %s\nOutput:\n%s", err.Error(), outputStr)
		}

		client.LPush(ctx, jobID, outputStr)
		fmt.Printf("[%s] Result sent\n", jobID)
		client.LRem(ctx, processingQueue, 1, cmdJson)
	}
}

func MultiPop(client *redis.Client, threads int) {
	var wg sync.WaitGroup
	fmt.Printf("Starting %d threads.\n", threads)
	for i := 0; i <= threads; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			Pop(client)
		}()
	}
	wg.Wait()
}
