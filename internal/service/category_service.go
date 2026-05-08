package service

import (
	"context"
	"encoding/json"
	"net/http"
	"superindo/internal/domain"
	"superindo/internal/tools"
	"time"

	"github.com/google/uuid"
	"github.com/google/wire"
	"github.com/redis/go-redis/v9"
)

type categoryServices struct {
	repo      domain.CategoryRepository
	redisRepo domain.RedisRepository
	ctx       context.Context
}

func NewCategoryServices(repo domain.CategoryRepository, redisRepo domain.RedisRepository, ctx context.Context) domain.CategoryService {
	return &categoryServices{repo, redisRepo, ctx}
}

var CategoryServiceSet = wire.NewSet(NewCategoryServices)

func (s *categoryServices) GetAll(pagination *tools.Pagination, key string) ([]*domain.Category, *tools.Pagination, int, error) {
	paginateKey := "pagination:" + key
	val, err := s.redisRepo.GetData(s.ctx, key)
	if err == redis.Nil {
		result, pagination, err := s.repo.GetAll(s.ctx, pagination)
		if err != nil {
			return nil, nil, http.StatusInternalServerError, err
		}

		err = s.redisRepo.SaveData(s.ctx, key, result)
		if err != nil {
			return nil, nil, http.StatusBadRequest, err
		}

		err = s.redisRepo.SaveData(s.ctx, paginateKey, pagination)
		if err != nil {
			return nil, nil, http.StatusBadRequest, err
		}

		return result, pagination, http.StatusOK, nil
	} else if err != nil {
		return nil, nil, http.StatusBadRequest, err
	} else {
		var categories []*domain.Category
		err = json.Unmarshal([]byte(val), &categories)
		if err != nil {
			return nil, nil, http.StatusBadRequest, err
		}

		valPagination, err := s.redisRepo.GetData(s.ctx, paginateKey)
		var paginate *tools.Pagination
		err = json.Unmarshal([]byte(valPagination), &paginate)
		if err != nil {
			return nil, nil, http.StatusBadRequest, err
		}

		return categories, paginate, http.StatusOK, nil
	}
}

func (s *categoryServices) GetDetail(ID uuid.UUID) (*domain.Category, int, error) {
	return s.repo.GetDetail(s.ctx, ID)
}

func (s *categoryServices) Create(form *domain.FormCategory) (int, error) {
	err := s.repo.Create(s.ctx, form)
	if err != nil {
		return http.StatusInternalServerError, err
	}

	return http.StatusCreated, nil
}

func (s *categoryServices) Update(form *domain.FormCategory) (int, error) {
	_, code, err := s.repo.GetDetail(s.ctx, form.ID)
	if err != nil {
		return code, err
	}

	form.UpdatedAt = time.Now().UTC()

	err = s.repo.Update(s.ctx, form)
	if err != nil {
		return http.StatusInternalServerError, err
	}

	return http.StatusAccepted, nil
}

func (s *categoryServices) Delete(ID uuid.UUID) (int, error) {
	_, code, err := s.repo.GetDetail(s.ctx, ID)
	if code != http.StatusOK {
		return code, err
	}

	err = s.repo.Delete(s.ctx, ID)
	if err != nil {
		return http.StatusInternalServerError, err
	}

	return http.StatusNoContent, nil
}
