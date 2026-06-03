package service

import (
	"context"

	"github.com/go-kratos/kratos/v2/errors"

	v1 "policy-service/api/policy/v1"
	"policy-service/internal/biz"
)

type PolicyService struct {
	v1.UnimplementedPolicyServer
	uc *biz.PolicyUsecase
}

func NewPolicyService(uc *biz.PolicyUsecase) *PolicyService {
	return &PolicyService{uc: uc}
}

func (s *PolicyService) GetPolicies(ctx context.Context, req *v1.GetPoliciesRequest) (*v1.GetPoliciesReply, error) {
	policies, err := s.uc.GetPolicies(req.CitizenId)
	if err != nil {
		return nil, errors.NotFound("POLICY_NOT_FOUND", err.Error())
	}

	var items []*v1.PolicyItem
	for _, p := range policies {
		items = append(items, &v1.PolicyItem{
			PolicyNumber: p.PolicyNumber,
			Type:         p.Type,
			Status:       p.Status,
		})
	}

	return &v1.GetPoliciesReply{
		CitizenId: req.CitizenId,
		Policies:  items,
	}, nil
}
