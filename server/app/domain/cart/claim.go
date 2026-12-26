package cart

import (
	"context"

	"github.com/goravel/framework/contracts/database/orm"
	"github.com/goravel/framework/facades"
)

// ClaimGuestCarts hands a guest's carts to the user who signs in: lines of the
// standard cart are merged, and a Buy Now in progress replaces an older one.
func ClaimGuestCarts(ctx context.Context, userID uint64, token, expressToken string) error {
	if token == "" && expressToken == "" {
		return nil
	}

	return facades.Orm().WithContext(ctx).Transaction(func(tx orm.Query) error {
		if err := mergeGuestCart(tx, userID, token); err != nil {
			return err
		}

		return claimExpress(tx, userID, expressToken)
	})
}

func mergeGuestCart(tx orm.Query, userID uint64, token string) error {
	// The lock stops two sign-ins at once from merging the same cart twice.
	guest, err := find(tx.LockForUpdate(), standard, Owner{Token: token})
	if err != nil || guest == nil {
		return err
	}

	owner := Owner{UserID: userID}
	own, err := find(tx, standard, owner)
	if err == nil && own == nil {
		own, err = newCart(tx, owner)
	}
	if err != nil {
		return err
	}

	var items []Item
	if err := tx.With("Product").With("Variation").Where("cart_id", guest.ID).OrderBy("id").Get(&items); err != nil {
		return err
	}
	for i := range items {
		if err := mergeItem(tx, own.ID, &items[i]); err != nil {
			return err
		}
	}

	return deleteCart(tx, guest.ID)
}

func mergeItem(tx orm.Query, cartID uint64, item *Item) error {
	if item.Product == nil {
		return nil
	}

	existing, err := sameLine(tx, cartID, item.ProductID, item.VariationID, item.AddonFingerprint)
	if err != nil {
		return err
	}
	quantity := item.Quantity
	if existing != nil {
		quantity += existing.Quantity
	}
	if available, limited := stock(item.Product, item.Variation); limited {
		quantity = min(quantity, available)
	}

	switch {
	case quantity < 1:
		return nil
	case existing != nil:
		return setQuantity(tx, existing.ID, quantity)
	default:
		return tx.Omit("Product", "Variation").Create(&Item{
			CartID: cartID, ProductID: item.ProductID, VariationID: item.VariationID, Quantity: quantity,
			AddonConfig: item.AddonConfig, AddonFingerprint: item.AddonFingerprint, AddonPriceDelta: item.AddonPriceDelta,
		})
	}
}

func claimExpress(tx orm.Query, userID uint64, token string) error {
	guest, err := find(tx.LockForUpdate(), express, Owner{Token: token})
	if err != nil || guest == nil {
		return err
	}
	lines, err := tx.Model(&Item{}).Where("cart_id", guest.ID).Count()
	if err != nil || lines == 0 {
		return err
	}

	older, err := find(tx, express, Owner{UserID: userID})
	if err != nil {
		return err
	}
	if older != nil {
		if err := deleteCart(tx, older.ID); err != nil {
			return err
		}
	}
	_, err = tx.Model(&Cart{}).Where("id", guest.ID).Update(map[string]any{"user_id": userID, "session_id": nil})

	return err
}

func deleteCart(tx orm.Query, id uint64) error {
	if _, err := tx.Where("cart_id", id).Delete(&Item{}); err != nil {
		return err
	}
	_, err := tx.Where("id", id).Delete(&Cart{})

	return err
}
