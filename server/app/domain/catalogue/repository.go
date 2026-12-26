package catalogue

import (
	"context"
	"errors"
	"math"

	"github.com/goravel/framework/contracts/database/orm"
	frameworkerrors "github.com/goravel/framework/errors"
	"github.com/goravel/framework/facades"
)

var ErrNotFound = errors.New("record not found")

func query(ctx context.Context) orm.Query {
	return facades.Orm().WithContext(ctx).Query()
}

func imagesInOrder(q orm.Query) orm.Query { return q.OrderBy("sort_order") }

// FindBySlug loads a product with every relation its page needs.
func FindBySlug(ctx context.Context, slug string) (*Product, error) {
	var product Product
	err := query(ctx).
		With("Brand").
		With("Categories").
		With("Images", imagesInOrder).
		With("Images.Media").
		With("Variations").
		With("Variations.Image").
		With("OgImage").
		Where("slug", slug).
		FirstOrFail(&product)
	if errors.Is(err, frameworkerrors.OrmRecordNotFound) {
		return nil, ErrNotFound
	}

	return &product, err
}

func Featured(ctx context.Context, limit int) ([]Product, error) {
	var products []Product
	err := query(ctx).
		With("Brand").
		With("Images", imagesInOrder).
		With("Images.Media").
		Where("status", "active").
		Where("is_featured", true).
		Limit(limit).
		Get(&products)

	return products, err
}

func ActiveCategories(ctx context.Context) ([]Link, error) {
	links := []Link{}
	err := query(ctx).Table("product_categories").Select("id", "ulid", "name", "slug", "is_active").
		Where("is_active", true).OrderBy("sort_order").Get(&links)

	return links, err
}

func ActiveBrands(ctx context.Context) ([]Link, error) {
	links := []Link{}
	err := query(ctx).Table("product_brands").Select("id", "ulid", "name", "slug", "is_active").
		Where("is_active", true).Get(&links)

	return links, err
}

func ApprovedReviews(ctx context.Context, productID uint64, limit int) ([]ReviewResource, error) {
	var reviews []Review
	err := query(ctx).Where("product_id", productID).Where("is_approved", true).
		OrderByDesc("created_at").Limit(limit).Get(&reviews)
	if err != nil {
		return nil, err
	}

	rows := make([]ReviewResource, 0, len(reviews))
	for _, r := range reviews {
		row := ReviewResource{
			ID: r.ID, Ulid: r.Ulid, AuthorName: r.AuthorName, Rating: r.Rating,
			Title: r.Title, Body: r.Body, IsVerifiedPurchase: r.IsVerifiedPurchase,
		}
		if r.CreatedAt.Valid {
			date := r.CreatedAt.Format("2006-01-02")
			row.CreatedAt = &date
		}
		rows = append(rows, row)
	}

	return rows, nil
}

func SummariseReviews(ctx context.Context, productID uint64) (ReviewSummary, error) {
	var row struct {
		Count   int64
		Average *float64
	}
	err := query(ctx).Table("product_reviews").
		Select("COUNT(*) as count", "AVG(rating) as average").
		Where("product_id", productID).Where("is_approved", true).
		Scan(&row)
	if err != nil || row.Count == 0 || row.Average == nil {
		return ReviewSummary{}, err
	}

	average := math.Round(*row.Average*10) / 10

	return ReviewSummary{Average: &average, Count: row.Count}, nil
}
