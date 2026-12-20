package service

import (
	"backend/internal/register/model"
	"backend/internal/register/repository"
	"context"
	"errors"
)

type ResigerService struct {
	Repo *repository.Repository
}

func NewResigerService(repo *repository.Repository) *ResigerService {

	return &ResigerService{Repo: repo}

}

func (s *ResigerService) NewCustomerService(ctx context.Context, c model.Customer) (model.RegisterResponse, error) {

	count, err := s.Repo.FindCustomerExsit(ctx, string(c.Email))

	if err != nil {
		return model.RegisterResponse{}, err
	}

	if count > 0 {
		return model.RegisterResponse{}, errors.New("This email is already exists")
	}

	customerId, err := s.Repo.NewCustomer(ctx, c)

	if err != nil {
		return model.RegisterResponse{}, err
	}

	return model.RegisterResponse{
		ID:  customerId,
		Msg: "Create Successed!",
	}, nil

}
