package repository

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"strings"
	"superindo/internal/domain"
	"superindo/internal/tools"

	"github.com/google/uuid"
	"github.com/google/wire"
)

type productRepository struct {
	db        *sql.DB
	redisRepo domain.RedisRepository
}

func NewProductRepository(db *sql.DB, redisRepo domain.RedisRepository) domain.ProductRepository {
	return &productRepository{db, redisRepo}
}

var ProductRepositorySet = wire.NewSet(NewProductRepository)

func (r *productRepository) GetAll(ctx context.Context, filter *domain.FilterProduct, pagination *tools.Pagination) ([]*domain.Products, *tools.Pagination, error) {
	query := `
        SELECT 
			p.id, 
			p.name, 
			p.price, 
			p.created_at, 
			p.updated_at, 
			c.id AS category_id,
			c.name AS category_name
        FROM products p
        LEFT JOIN categories c ON p.category_id = c.id`

	var args []interface{}
	var argsLimit []interface{}

	queryLimit := `
		SELECT 
			COUNT(p.id)
        FROM products p
        LEFT JOIN categories c ON p.category_id = c.id`

	if filter.Search != "" {
		query += ` WHERE (p.id::text = $1 OR p.name ILIKE $2)`
		args = append(args, filter.ID, "%"+filter.Search+"%")

		queryLimit += ` WHERE (p.id::text = $1 OR p.name ILIKE $2)`
		argsLimit = append(argsLimit, filter.ID, "%"+filter.Search+"%")
	}

	if filter.CategoryID != "" {
		argCount := len(args)
		if argCount < 2 {
			query += fmt.Sprintf(" WHERE p.category_id::text = $%d", argCount+1)
			args = append(args, filter.CategoryUUID)

			queryLimit += fmt.Sprintf(" WHERE p.category_id::text = $%d", argCount+1)
			argsLimit = append(argsLimit, filter.CategoryUUID)
		} else {
			query += fmt.Sprintf(" AND p.category_id::text = $%d", argCount+1)
			args = append(args, filter.CategoryUUID)

			queryLimit += fmt.Sprintf(" AND p.category_id::text = $%d", argCount+1)
			argsLimit = append(argsLimit, filter.CategoryUUID)
		}
	}

	sortColumn := "p.created_at"
	if filter.SortingBy == "price" {
		sortColumn = "p.price"
	} else if filter.SortingBy == "name" {
		sortColumn = "p.name"
	}

	sortDir := "DESC"
	if strings.ToLower(string(filter.Sorting)) == "asc" {
		sortDir = "ASC"
	}

	query += fmt.Sprintf(" ORDER BY %s %s", sortColumn, sortDir)

	argCount := len(args)
	query += fmt.Sprintf(" LIMIT $%d OFFSET $%d", argCount+1, argCount+2)
	args = append(args, pagination.Limit, pagination.Offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	var allData []*domain.Products
	for rows.Next() {
		var u domain.Products
		u.RowsScan(rows)
		allData = append(allData, &u)
	}

	if err = rows.Err(); err != nil {
		return nil, nil, err
	}

	var total int
	err = r.db.QueryRowContext(ctx, queryLimit, argsLimit...).Scan(&total)
	if err != nil {
		return nil, nil, err
	}

	pagination.Count = total
	pagination = tools.Paging(pagination)

	return allData, pagination, nil
}

func (r *productRepository) GetDetail(ctx context.Context, ID uuid.UUID) (*domain.Products, int, error) {
	query := `
		SELECT 
			p.id, 
			p.name, 
			p.price, 
			p.created_at, 
			p.updated_at, 
			c.id AS category_id,
			c.name AS category_name 
		FROM products p 
		LEFT JOIN categories c ON p.category_id = c.id 
		WHERE p.id = $1`

	rows := r.db.QueryRowContext(ctx, query, ID)
	var data domain.Products
	err := data.RowScan(rows)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, http.StatusNotFound, fmt.Errorf("product not found")
		}

		return nil, http.StatusInternalServerError, err
	}

	return &data, http.StatusOK, nil
}

func (r *productRepository) Create(ctx context.Context, form *domain.FormProduct) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := `
		INSERT INTO products (category_id, name, price) 
		VALUES ($1, $2, $3)`

	_, err = r.db.ExecContext(ctx, query, form.CategoryUUID, form.Name, form.Price)
	if err != nil {
		return err
	}

	err = r.redisRepo.DeleteByPrefix(ctx, domain.ProductKey)
	if err != nil {
		return err
	}

	err = r.redisRepo.DeleteByPrefix(ctx, domain.ProductKeyPaginate)
	if err != nil {
		return err
	}

	err = tx.Commit()
	if err != nil {
		return err
	}

	return nil
}

func (r *productRepository) Update(ctx context.Context, form *domain.FormProduct) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := `
		UPDATE products 
		SET 
			category_id = $1, 
			name = $2, 
			price = $3,
			updated_at = $4
		WHERE id = $5;`

	_, err = r.db.ExecContext(ctx, query, form.CategoryUUID, form.Name, form.Price, form.UpdatedAt, form.ID)
	if err != nil {
		return err
	}

	err = r.redisRepo.DeleteByPrefix(ctx, domain.ProductKey)
	if err != nil {
		return err
	}

	err = r.redisRepo.DeleteByPrefix(ctx, domain.ProductKeyPaginate)
	if err != nil {
		return err
	}

	err = tx.Commit()
	if err != nil {
		return err
	}

	return nil
}

func (r *productRepository) Delete(ctx context.Context, ID uuid.UUID) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := `
		DELETE 
		FROM products 
		WHERE id = $1`

	_, err = r.db.ExecContext(ctx, query, ID)
	if err != nil {
		return err
	}

	err = r.redisRepo.DeleteByPrefix(ctx, domain.ProductKey)
	if err != nil {
		return err
	}

	err = r.redisRepo.DeleteByPrefix(ctx, domain.ProductKeyPaginate)
	if err != nil {
		return err
	}

	err = tx.Commit()
	if err != nil {
		return err
	}

	return nil
}
