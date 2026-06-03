package data

import (
	"fmt"
	"policy-service/internal/biz"
)

type policyRepo struct {
	policies map[string][]*biz.PolicyInfo
}

func NewPolicyRepo() biz.PolicyRepo {
	return &policyRepo{
		policies: map[string][]*biz.PolicyInfo{
			"C001": {
				{PolicyNumber: "POL-001", Type: "first-class", Status: "active"},
			},
			"C002": {
				{PolicyNumber: "POL-002", Type: "third-class", Status: "active"},
				{PolicyNumber: "POL-003", Type: "second-class", Status: "expired"},
			},
		},
	}
}

func (r *policyRepo) FindByCitizenID(citizenID string) ([]*biz.PolicyInfo, error) {
	policies, ok := r.policies[citizenID]
	if !ok {
		return nil, fmt.Errorf("policies for citizen %s not found", citizenID)
	}
	return policies, nil
}
