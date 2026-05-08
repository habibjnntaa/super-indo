package service

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"superindo/internal/domain"
	"superindo/internal/tools"
	"time"

	"github.com/google/uuid"
	"github.com/google/wire"
	"github.com/redis/go-redis/v9"
)

type productServices struct {
	repo         domain.ProductRepository
	repoCategory domain.CategoryRepository
	redisRepo    domain.RedisRepository
	ctx          context.Context
}

func NewProductServices(repo domain.ProductRepository, repoCategory domain.CategoryRepository, redisRepo domain.RedisRepository, ctx context.Context) domain.ProductService {
	return &productServices{repo, repoCategory, redisRepo, ctx}
}

var ProductServiceSet = wire.NewSet(NewProductServices)

func (s *productServices) GetAll(filter *domain.FilterProduct, pagination *tools.Pagination, key string) ([]*domain.Products, *tools.Pagination, int, error) {
	fmt.Println(key, domain.ProductKey, domain.ProductKeyPaginate)

	paginateKey := "pagination:" + key
	val, err := s.redisRepo.GetData(s.ctx, key)
	if err == redis.Nil {

		filter.ID = uuid.Nil
		filter.CategoryUUID = uuid.Nil

		check := tools.ValidateUUID(filter.Search)
		if check {
			ID, err := tools.ConvertStringToUUID(filter.Search)
			if err != nil {
				return nil, nil, http.StatusBadRequest, err
			}

			filter.ID = ID
		}

		if filter.CategoryID != "" {
			categoryID, err := tools.ConvertStringToUUID(filter.CategoryID)
			if err != nil {
				return nil, nil, http.StatusBadRequest, err
			}

			filter.CategoryUUID = categoryID
		}

		result, pagination, err := s.repo.GetAll(s.ctx, filter, pagination)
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
		var products []*domain.Products
		err = json.Unmarshal([]byte(val), &products)
		if err != nil {
			return nil, nil, http.StatusBadRequest, err
		}

		valPagination, err := s.redisRepo.GetData(s.ctx, paginateKey)
		var paginate *tools.Pagination
		err = json.Unmarshal([]byte(valPagination), &paginate)
		if err != nil {
			return nil, nil, http.StatusBadRequest, err
		}

		return products, paginate, http.StatusOK, nil
	}
}

func (s *productServices) GetDetail(ID uuid.UUID) (*domain.Products, int, error) {
	return s.repo.GetDetail(s.ctx, ID)
}

func (s *productServices) Create(form *domain.FormProduct) (int, error) {
	categoryID, err := tools.ConvertStringToUUID(form.CategoryID)
	if err != nil {
		return http.StatusBadRequest, err
	}

	form.CategoryUUID = categoryID

	_, code, err := s.repoCategory.GetDetail(s.ctx, form.CategoryUUID)
	if err != nil {
		return code, err
	}

	err = s.repo.Create(s.ctx, form)
	if err != nil {
		return http.StatusInternalServerError, err
	}

	return http.StatusCreated, nil
}

func (s *productServices) Update(form *domain.FormProduct) (int, error) {
	_, code, err := s.repo.GetDetail(s.ctx, form.ID)
	if err != nil {
		return code, err
	}

	categoryID, err := tools.ConvertStringToUUID(form.CategoryID)
	if err != nil {
		return http.StatusBadRequest, err
	}

	form.CategoryUUID = categoryID

	_, code, err = s.repoCategory.GetDetail(s.ctx, form.CategoryUUID)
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

func (s *productServices) Delete(ID uuid.UUID) (int, error) {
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
