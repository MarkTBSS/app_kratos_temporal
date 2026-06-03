package data

import (
	"fmt"
	"user-service/internal/biz"
)

type userRepo struct {
	users map[string]*biz.User
}

func NewUserRepo() biz.UserRepo {
	return &userRepo{
		users: map[string]*biz.User{
			"C001": {CitizenID: "C001", Name: "somchai", Email: "somchai@insurance.com"},
			"C002": {CitizenID: "C002", Name: "somsri", Email: "somsri@insurance.com"},
		},
	}
}

func (r *userRepo) FindByCitizenID(citizenID string) (*biz.User, error) {
	user, ok := r.users[citizenID]
	if !ok {
		return nil, fmt.Errorf("user %s not found", citizenID)
	}
	return user, nil
}
