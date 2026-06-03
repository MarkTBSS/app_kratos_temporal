package workflow

import (
	"time"

	"go.temporal.io/sdk/workflow"

	"temporal-worker/activity"
	"temporal-worker/model"
)

// GetUserWithPolicies — Workflow: เรียก user + policies แล้วรวมผลลัพธ์
func GetUserWithPolicies(ctx workflow.Context, citizenID string) (*model.UserWithPolicies, error) {
	actCtx := workflow.WithActivityOptions(ctx, workflow.ActivityOptions{
		StartToCloseTimeout: 10 * time.Second,
	})

	// Activity 1: ดึงข้อมูล user
	var user *model.UserInfo
	err := workflow.ExecuteActivity(actCtx, activity.FetchUser, citizenID).Get(ctx, &user)
	if err != nil {
		return nil, err
	}

	// Activity 2: ดึงข้อมูล policies
	var policiesInfo *model.PoliciesInfo
	err = workflow.ExecuteActivity(actCtx, activity.FetchPolicies, citizenID).Get(ctx, &policiesInfo)
	if err != nil {
		return nil, err
	}

	// รวมผลลัพธ์
	return &model.UserWithPolicies{
		User:     *user,
		Policies: policiesInfo.Policies,
	}, nil
}
