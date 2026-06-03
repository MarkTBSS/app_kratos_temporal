package service

import (
	"context"

	"github.com/go-kratos/kratos/v2/errors"
	"go.temporal.io/sdk/client"

	v1 "user-service/api/user/v1"
	"user-service/internal/biz"
)

type UserService struct {
	v1.UnimplementedUserServer
	uc             *biz.UserUsecase
	temporalClient client.Client
}

func NewUserService(uc *biz.UserUsecase, tc client.Client) *UserService {
	return &UserService{uc: uc, temporalClient: tc}
}

func (s *UserService) GetUser(ctx context.Context, req *v1.GetUserRequest) (*v1.GetUserReply, error) {
	user, err := s.uc.GetUser(req.CitizenId)
	if err != nil {
		return nil, errors.NotFound("USER_NOT_FOUND", err.Error())
	}
	return &v1.GetUserReply{
		CitizenId: user.CitizenID,
		Name:      user.Name,
		Email:     user.Email,
	}, nil
}

func (s *UserService) GetUserWithPolicies(ctx context.Context, req *v1.GetUserWithPoliciesRequest) (*v1.GetUserWithPoliciesReply, error) {
	// Start Temporal Workflow
	options := client.StartWorkflowOptions{
		TaskQueue: "user-policy-task-queue",
	}

	// workflow function name ต้องตรงกับที่ register ใน worker
	we, err := s.temporalClient.ExecuteWorkflow(ctx, options, "GetUserWithPolicies", req.CitizenId)
	if err != nil {
		return nil, errors.InternalServer("WORKFLOW_START_FAILED", err.Error())
	}

	// รอผลลัพธ์จาก workflow
	var result struct {
		User struct {
			CitizenID string `json:"citizenId"`
			Name      string `json:"name"`
			Email     string `json:"email"`
		} `json:"user"`
		Policies []struct {
			PolicyNumber string `json:"policyNumber"`
			Type         string `json:"type"`
			Status       string `json:"status"`
		} `json:"policies"`
	}

	if err := we.Get(ctx, &result); err != nil {
		return nil, errors.InternalServer("WORKFLOW_START_FAILED", err.Error())
	}

	// แปลงเป็น proto response
	var policies []*v1.PolicyItem
	for _, p := range result.Policies {
		policies = append(policies, &v1.PolicyItem{
			PolicyNumber: p.PolicyNumber,
			Type:         p.Type,
			Status:       p.Status,
		})
	}

	return &v1.GetUserWithPoliciesReply{
		CitizenId: result.User.CitizenID,
		Name:      result.User.Name,
		Email:     result.User.Email,
		Policies:  policies,
	}, nil
}
