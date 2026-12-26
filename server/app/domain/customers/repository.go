package customers

import (
	"context"

	"github.com/goravel/framework/facades"
)

func WishlistProducts(ctx context.Context, userID uint64) ([]uint64, error) {
	ids := []uint64{}
	err := facades.Orm().WithContext(ctx).Query().Model(&Wishlist{}).
		Where("user_id", userID).OrderBy("id").Pluck("product_id", &ids)

	return ids, err
}
