package biz

import "fmt"

type PolicyRepo interface {
	FindByCitizenID(citizenID string) ([]*PolicyInfo, error)
}

type PolicyUsecase struct {
	repo PolicyRepo
}

func NewPolicyUsecase(repo PolicyRepo) *PolicyUsecase {
	return &PolicyUsecase{repo: repo}
}

func (uc *PolicyUsecase) GetPolicies(citizenID string) ([]*PolicyInfo, error) {
	policies, err := uc.repo.FindByCitizenID(citizenID)
	if err != nil {
		return nil, fmt.Errorf("policies for citizen %s not found", citizenID)
	}
	return policies, nil
}
