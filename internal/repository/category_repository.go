package repository

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"superindo/internal/domain"
	"superindo/internal/tools"

	"github.com/google/uuid"
	"github.com/google/wire"
)

type categoryRepository struct {
	db        *sql.DB
	redisRepo domain.RedisRepository
}

func NewCategoryRepository(db *sql.DB, redisRepo domain.RedisRepository) domain.CategoryRepository {
	return &categoryRepository{db, redisRepo}
}

var CategoryRepositorySet = wire.NewSet(NewCategoryRepository)

func (r *categoryRepository) GetAll(ctx context.Context, pagination *tools.Pagination) ([]*domain.Category, *tools.Pagination, error) {
	query := `
		SELECT id, name 
		FROM categories  
		LIMIT $1 OFFSET $2`

	rows, err := r.db.QueryContext(ctx, query, pagination.Limit, pagination.Offset)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	var allData []*domain.Category
	for rows.Next() {
		var u domain.Category
		u.RowsScan(rows)
		allData = append(allData, &u)
	}

	if err = rows.Err(); err != nil {
		return nil, nil, err
	}

	var total int
	query = "SELECT COUNT(id) FROM categories"
	err = r.db.QueryRowContext(ctx, query).Scan(&total)
	if err != nil {
		return nil, nil, err
	}

	pagination.Count = total
	pagination = tools.Paging(pagination)

	return allData, pagination, nil
}

func (r *categoryRepository) GetDetail(ctx context.Context, ID uuid.UUID) (*domain.Category, int, error) {
	query := `
		SELECT id, name 
		FROM categories
		WHERE id = $1`

	rows := r.db.QueryRowContext(ctx, query, ID)
	var data domain.Category
	err := data.RowScan(rows)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, http.StatusNotFound, fmt.Errorf("category not found")
		}

		return nil, http.StatusInternalServerError, err
	}

	return &data, http.StatusOK, nil
}

func (r *categoryRepository) Create(ctx context.Context, form *domain.FormCategory) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := `
		INSERT INTO categories (name) 
		VALUES ($1)`

	_, err = r.db.ExecContext(ctx, query, form.Name)
	if err != nil {
		return err
	}

	err = r.redisRepo.DeleteByPrefix(ctx, domain.CategoryKey)
	if err != nil {
		return err
	}

	err = r.redisRepo.DeleteByPrefix(ctx, domain.CategoryKeyPaginate)
	if err != nil {
		return err
	}

	err = tx.Commit()
	if err != nil {
		return err
	}

	return nil
}

func (r *categoryRepository) Update(ctx context.Context, form *domain.FormCategory) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := `
		UPDATE categories 
		SET name = $1, 
		updated_at = $2 
		WHERE id = $3`

	_, err = r.db.ExecContext(ctx, query, form.Name, form.UpdatedAt, form.ID)
	if err != nil {
		return err
	}

	err = r.redisRepo.DeleteByPrefix(ctx, domain.CategoryKey)
	if err != nil {
		return err
	}

	err = r.redisRepo.DeleteByPrefix(ctx, domain.CategoryKeyPaginate)
	if err != nil {
		return err
	}

	err = tx.Commit()
	if err != nil {
		return err
	}

	return nil
}

func (r *categoryRepository) Delete(ctx context.Context, ID uuid.UUID) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := `
		DELETE 
		FROM categories 
		WHERE id = $1`

	_, err = r.db.ExecContext(ctx, query, ID)
	if err != nil {
		return err
	}

	err = r.redisRepo.DeleteByPrefix(ctx, domain.CategoryKey)
	if err != nil {
		return err
	}

	err = r.redisRepo.DeleteByPrefix(ctx, domain.CategoryKeyPaginate)
	if err != nil {
		return err
	}

	err = tx.Commit()
	if err != nil {
		return err
	}

	return nil
}
