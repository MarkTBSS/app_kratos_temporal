package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"go.temporal.io/sdk/client"

	"temporal-worker/model"
	wf "temporal-worker/workflow"
)

func main() {
	c, err := client.Dial(client.Options{})
	if err != nil {
		log.Fatalln("Unable to create Temporal client:", err)
	}
	defer c.Close()

	options := client.StartWorkflowOptions{
		TaskQueue: "user-policy-task-queue",
	}

	// ใช้ citizen_id ของ somsri (มี 2 policies)
	we, err := c.ExecuteWorkflow(context.Background(), options, wf.GetUserWithPolicies, "C002")
	if err != nil {
		log.Fatalln("Unable to start Workflow:", err)
	}

	log.Printf("Started Workflow: ID=%s, RunID=%s\n", we.GetID(), we.GetRunID())

	var result model.UserWithPolicies
	if err := we.Get(context.Background(), &result); err != nil {
		log.Fatalln("Workflow failed:", err)
	}

	data, _ := json.MarshalIndent(result, "", "  ")
	fmt.Println(string(data))
}
