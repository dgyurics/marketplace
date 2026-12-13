package repositories

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/dgyurics/marketplace/types"
)

type ProductRepository interface {
	CreateProduct(ctx context.Context, product *types.Product) error
	GetProducts(ctx context.Context, filter types.ProductFilter) ([]types.Product, error)
	GetProductByID(ctx context.Context, id string) (types.Product, error)
	UpdateProduct(ctx context.Context, product types.Product) error
	RemoveProduct(ctx context.Context, id string) error
}

type productRepository struct {
	db *sql.DB
}

func NewProductRepository(db *sql.DB) ProductRepository {
	return &productRepository{db: db}
}

func (r *productRepository) CreateProduct(ctx context.Context, product *types.Product) error {
	if product.Status == nil {
		status := types.ProductPublished
		product.Status = &status
	}
	var categoryID sql.NullString
	if product.Category != nil {
		categoryID = sql.NullString{String: product.Category.ID, Valid: true}
	}
	if len(product.Details) == 0 {
		product.Details = json.RawMessage(`{}`)
	}
	query := `
		INSERT INTO products (id, name, price, member_price, member_only, borrow_only, summary, description, details, tax_code, inventory, cart_limit, featured, negotiable, category_id, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
	`
	_, err := r.db.ExecContext(ctx,
		query,
		product.ID,
		product.Name,
		product.Price,
		product.MemberPrice,
		product.MemberOnly,
		product.BorrowOnly,
		product.Summary,
		product.Description,
		product.Details,
		product.TaxCode,
		product.Inventory,
		product.CartLimit,
		product.Featured,
		product.Negotiable,
		categoryID,
		product.Status,
	)
	return err
}

func (r *productRepository) GetProducts(ctx context.Context, filter types.ProductFilter) ([]types.Product, error) {
	products := []types.Product{}
	productIDs := []string{}
	query, args := generateGetProductsQuery(filter)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var product types.Product
		if err = rows.Scan(
			&product.ID,
			&product.Name,
			&product.Price,
			&product.MemberPrice,
			&product.MemberOnly,
			&product.BorrowOnly,
			&product.TaxCode,
			&product.Summary,
			&product.Details,
			&product.Featured,
			&product.Negotiable,
			&product.Status,
		); err != nil {
			return nil, err
		}

		products = append(products, product)
		productIDs = append(productIDs, product.ID)
	}

	// Check for errors from iterating over rows.
	if err = rows.Err(); err != nil {
		return nil, err
	}

	images, err := getProductImages(ctx, r.db, productIDs)
	if err != nil {
		return nil, err
	}
	for i := range products {
		products[i].Images = images[products[i].ID]
	}
	return products, nil
}

// generateGetProductsQuery generates the SQL query to get products based on the filter
// and returns the query string and arguments to be used with db.QueryContext
func generateGetProductsQuery(filter types.ProductFilter) (string, []interface{}) {
	args := []interface{}{}
	var queryBuilder strings.Builder
	if len(filter.Categories) == 0 {
		queryBuilder.WriteString(`
			SELECT p.id, p.name, p.price, p.member_price, p.member_only, p.borrow_only, p.tax_code, p.summary, p.details, p.featured, p.negotiable, p.status
			FROM v_products p
			WHERE p.status = 'published'
		`)
	} else {
		placeholders := make([]string, 0, len(filter.Categories))
		for i, slug := range filter.Categories {
			placeholders = append(placeholders, fmt.Sprintf("$%d", i+1))
			args = append(args, slug)
		}
		queryBuilder.WriteString(fmt.Sprintf(`
			WITH RECURSIVE category_tree AS (
				SELECT id FROM categories WHERE slug IN (%s)
				UNION ALL
				SELECT c.id FROM categories c
				JOIN category_tree ct ON c.parent_id = ct.id
			)
			SELECT p.id, p.name, p.price, p.member_price, p.member_only, p.borrow_only, p.tax_code, p.summary, p.details, p.featured, p.negotiable, p.status
			FROM v_products p
			JOIN category_tree ct ON ct.id = p.category_id
			WHERE p.status = 'published'
		`, strings.Join(placeholders, ", ")))
	}

	argIndex := len(args) + 1
	if !filter.MemberOnly {
		queryBuilder.WriteString(" AND p.member_only = false")
	}

	if filter.Featured {
		queryBuilder.WriteString(" AND p.featured = true")
	}

	if filter.InStock {
		queryBuilder.WriteString(" AND p.inventory > 0")
	}

	if filter.SortBy != "" {
		queryBuilder.WriteString(fmt.Sprintf(" ORDER BY p.%s DESC, p.id DESC", filter.SortBy))
	}

	queryBuilder.WriteString(fmt.Sprintf(" LIMIT $%d OFFSET $%d", argIndex, argIndex+1))
	args = append(args, filter.Limit, (filter.Page-1)*filter.Limit)

	return queryBuilder.String(), args
}

func (r *productRepository) GetProductByID(ctx context.Context, id string) (types.Product, error) {
	query := `
	SELECT
		p.id,
		p.name,
		p.price,
		p.member_price,
		p.member_only,
		p.borrow_only,
		p.summary,
		p.description,
		p.details,
		p.inventory,
		p.cart_limit,
		p.featured,
		p.sort_order,
		p.negotiable,
		p.status,
		c.id,
		c.name,
		c.slug,
		c.description,
		c.parent_id
	FROM v_products p
	LEFT JOIN categories c ON p.category_id = c.id
	WHERE p.id = $1;
	`

	var product types.Product

	var categoryID, categoryParentID, categoryName, categorySlug, categoryDescription sql.NullString
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&product.ID,
		&product.Name,
		&product.Price,
		&product.MemberPrice,
		&product.MemberOnly,
		&product.BorrowOnly,
		&product.Summary,
		&product.Description,
		&product.Details,
		&product.Inventory,
		&product.CartLimit,
		&product.Featured,
		&product.SortOrder,
		&product.Negotiable,
		&product.Status,
		&categoryID,
		&categoryName,
		&categorySlug,
		&categoryDescription,
		&categoryParentID,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return product, types.ErrNotFound
		}
		return product, err
	}

	images, err := getProductImages(ctx, r.db, []string{product.ID})
	if err != nil {
		return product, err
	}
	product.Images = images[product.ID]

	// Populate Category if category data exists
	if categoryID.Valid {
		product.Category = &types.Category{
			ID:          categoryID.String,
			Name:        categoryName.String,
			Slug:        categorySlug.String,
			Description: categoryDescription.String,
		}
		if categoryParentID.Valid {
			product.Category.ParentID = &categoryParentID.String
		}
	}

	return product, nil
}

func (r *productRepository) UpdateProduct(ctx context.Context, product types.Product) error {
	var categoryID sql.NullString
	if product.Category != nil {
		categoryID = sql.NullString{String: product.Category.ID, Valid: true}
	}
	query := `UPDATE products SET
		name = $1,
		price = $2,
		summary = $3,
		description = $4,
		details = $5,
		tax_code = $6,
		category_id = $7,
		inventory = $8,
		cart_limit = $9,
		featured = $10,
		sort_order = $11,
		negotiable = $12,
		status = COALESCE($13, status),
		member_price = $15,
		member_only = $16,
		borrow_only = $17,
		updated_at = NOW()
		WHERE id = $14
	`
	res, err := r.db.ExecContext(ctx, query,
		product.Name,
		product.Price,
		product.Summary,
		product.Description,
		product.Details,
		product.TaxCode,
		categoryID,
		product.Inventory,
		product.CartLimit,
		product.Featured,
		product.SortOrder,
		product.Negotiable,
		product.Status,
		product.ID,
		product.MemberPrice,
		product.MemberOnly,
		product.BorrowOnly,
	)
	if err != nil {
		return err
	}
	// lib/pq always returns nil error for RowsAffected()
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return types.ErrNotFound
	}
	return nil
}

func (r *productRepository) RemoveProduct(ctx context.Context, id string) error {
	query := `UPDATE products SET status = 'archived' WHERE id = $1`
	res, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}
	// lib/pq always returns nil error for RowsAffected()
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return types.ErrNotFound
	}
	return nil
}
