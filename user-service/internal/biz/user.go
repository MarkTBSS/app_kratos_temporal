package biz

import "fmt"

type UserRepo interface {
	FindByCitizenID(citizenID string) (*User, error)
}

type UserUsecase struct {
	repo UserRepo
}

func NewUserUsecase(repo UserRepo) *UserUsecase {
	return &UserUsecase{repo: repo}
}

func (uc *UserUsecase) GetUser(citizenID string) (*User, error) {
	user, err := uc.repo.FindByCitizenID(citizenID)
	if err != nil {
		return nil, fmt.Errorf("user %s not found", citizenID)
	}
	return user, nil
}
