package product

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

type PostgresRepository struct {
	db *sql.DB
}

type Repository interface {
	GetAll(ctx context.Context, limit int, offset int) ([]Product, error)
	GetByArticleExact(ctx context.Context, article string) (Product, error)
	Search(ctx context.Context, query string, limit int, offset int) ([]Product, error)
	Count(ctx context.Context) (int, error)
	CountSearch(ctx context.Context, query string) (int, error)
	GetByID(ctx context.Context, id int64) (Product, error)
}

func NewPostgresRepository(db *sql.DB) *PostgresRepository {
	return &PostgresRepository{
		db: db,
	}
}

func (r *PostgresRepository) GetAll(
	ctx context.Context,
	limit int,
	offset int,
) ([]Product, error) {
	rows, err := r.db.QueryContext(
		ctx,
		"SELECT id, name, COALESCE(article, ''), description, price, stock_quantity, image_url FROM products ORDER BY id LIMIT $1 OFFSET $2;",
		limit,
		offset,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to query products: %w", err)
	}
	defer rows.Close()

	var products []Product
	for rows.Next() {
		var p Product
		if err := rows.Scan(
			&p.ID,
			&p.Name,
			&p.Article,
			&p.Description,
			&p.Price,
			&p.StockQuantity,
			&p.ImageURL); err != nil {
			return nil, fmt.Errorf("failed to scan product: %w", err)
		}
		products = append(products, p)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate products: %w", err)
	}

	return products, nil
}

func (r *PostgresRepository) GetByArticleExact(
	ctx context.Context,
	article string,
) (Product, error) {
	var p Product
	err := r.db.QueryRowContext(
		ctx,
		"SELECT id, name, article, description, price, stock_quantity, image_url FROM products WHERE article = $1;",
		article,
	).Scan(
		&p.ID,
		&p.Name,
		&p.Article,
		&p.Description,
		&p.Price,
		&p.StockQuantity,
		&p.ImageURL,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return p, fmt.Errorf("product with article %s not found: %w", article, err)
	}
	if err != nil {
		return p, fmt.Errorf("failed to query product by article: %w", err)
	}

	return p, nil
}

func (r *PostgresRepository) Search(
	ctx context.Context,
	query string,
	limit int,
	offset int,
) ([]Product, error) {
	rows, err := r.db.QueryContext(
		ctx,
		"SELECT id, name, COALESCE(article, ''), description, price, stock_quantity, image_url FROM products WHERE name ILIKE $1 OR article ILIKE $1 ORDER BY id LIMIT $2 OFFSET $3;",
		"%"+query+"%",
		limit,
		offset,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to query products by search term: %w", err)
	}
	defer rows.Close()

	var products []Product
	for rows.Next() {
		var p Product
		if err := rows.Scan(
			&p.ID,
			&p.Name,
			&p.Article,
			&p.Description,
			&p.Price,
			&p.StockQuantity,
			&p.ImageURL); err != nil {
			return nil, fmt.Errorf("failed to scan product: %w", err)
		}
		products = append(products, p)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate products: %w", err)
	}

	return products, nil
}

func (r *PostgresRepository) Count(ctx context.Context) (int, error) {
	var count int
	err := r.db.QueryRowContext(
		ctx,
		"SELECT COUNT(*) FROM products;",
	).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to query product count: %w", err)
	}
	return count, nil
}

func (r *PostgresRepository) CountSearch(ctx context.Context, query string) (int, error) {
	var count int
	err := r.db.QueryRowContext(
		ctx,
		"SELECT COUNT(*) FROM products WHERE name ILIKE $1 OR article ILIKE $1;",
		"%"+query+"%",
	).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to query search result count: %w", err)
	}
	return count, nil
}

func (r *PostgresRepository) GetByID(ctx context.Context, id int64) (Product, error) {
	var p Product
	err := r.db.QueryRowContext(
		ctx,
		"SELECT id, name, COALESCE(article, ''), description, price, stock_quantity, image_url FROM products WHERE id = $1;",
		id,
	).Scan(
		&p.ID,
		&p.Name,
		&p.Article,
		&p.Description,
		&p.Price,
		&p.StockQuantity,
		&p.ImageURL,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return p, fmt.Errorf("product with ID %d not found: %w", id, err)
	}
	if err != nil {
		return p, fmt.Errorf("failed to query product by ID: %w", err)
	}

	return p, nil
}
