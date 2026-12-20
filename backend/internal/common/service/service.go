package service

import (
	"backend/internal/common/model"
	"backend/internal/common/repository"
	"context"
	"errors"
)

type CommonService struct {
	Repo *repository.CommonRepository
}

func NewCommonService(repo *repository.CommonRepository) *CommonService {
	return &CommonService{Repo: repo}
}

func (s *CommonService) GetCommonCode(ctx context.Context, groupCode string) ([]model.CommonResponse, error) {

	if groupCode == "" {
		return nil, errors.New("groupCod is required")
	}

	result, err := s.Repo.FindCommonCode(ctx, groupCode)

	if err != nil {
		return nil, err
	}

	return result, nil

}
