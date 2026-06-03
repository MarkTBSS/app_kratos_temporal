package main

import (
	"log"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"

	"temporal-worker/activity"
	wf "temporal-worker/workflow"
)

func main() {
	c, err := client.Dial(client.Options{})
	if err != nil {
		log.Fatalln("Unable to create Temporal client:", err)
	}
	defer c.Close()

	w := worker.New(c, "user-policy-task-queue", worker.Options{})

	w.RegisterWorkflow(wf.GetUserWithPolicies)
	w.RegisterActivity(activity.FetchUser)
	w.RegisterActivity(activity.FetchPolicies)

	log.Println("Worker started, listening on task queue: user-policy-task-queue")
	if err := w.Run(worker.InterruptCh()); err != nil {
		log.Fatalln("Unable to start Worker:", err)
	}
}
