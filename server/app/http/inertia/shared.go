package inertia

import (
	"context"
	"strings"

	contractshttp "github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/facades"

	"visual-commerce/app/domain/cart"
	"visual-commerce/app/domain/customers"
	"visual-commerce/app/domain/identity"
	"visual-commerce/app/domain/pagebuilder"
	"visual-commerce/app/http/auth"
	"visual-commerce/app/support"
)

const sessionErrors = "errors"

var sharedNames = []string{"errors", "auth", "flash", "ziggy", "commerce", "designSystem", "storefront", "wishlist", "cart"}

func shared(ctx contractshttp.Context, storefront pagebuilder.Context) Props {
	request := ctx.Request()
	current := request.Session()
	requestContext := request.Origin().Context()
	actor := auth.User(ctx)

	return Props{
		"errors": Lazy(func() (any, error) {
			return current.Get(sessionErrors, map[string]any{}), nil
		}),
		"auth": identity.NewAuthResource(actor),
		"flash": Lazy(func() (any, error) {
			return map[string]any{"success": current.Get("success"), "error": current.Get("error")}, nil
		}),
		"ziggy": Lazy(func() (any, error) {
			config := ziggy()
			config.Location = support.AppURL() + strings.TrimSuffix(request.Origin().URL.EscapedPath(), "/")
			return config, nil
		}),
		"commerce":     map[string]any{"buyNowEnabled": facades.Config().GetBool("commerce.buy_now.enabled")},
		"designSystem": Lazy(func() (any, error) { return designSystem(requestContext) }),
		"storefront": Lazy(func() (any, error) {
			header, err := pagebuilder.MatchedContent(requestContext, "header", storefront)
			if err != nil {
				return nil, err
			}
			footer, err := pagebuilder.MatchedContent(requestContext, "footer", storefront)

			return map[string]any{"header": header, "footer": footer}, err
		}),
		"wishlist": Lazy(func() (any, error) {
			ids := []uint64{}
			if actor != nil {
				var err error
				if ids, err = customers.WishlistProducts(requestContext, actor.User.ID); err != nil {
					return nil, err
				}
			}

			return map[string]any{"count": len(ids), "product_ids": ids}, nil
		}),
		"cart": Lazy(func() (any, error) {
			found, err := cart.Find(requestContext, auth.CartOwner(ctx), false)
			if err != nil {
				return nil, err
			}

			return cart.Summarise(requestContext, found, support.AppURL())
		}),
	}
}

func designSystem(ctx context.Context) (any, error) {
	var rows []struct {
		Key   string
		Value support.JSON
	}
	err := facades.Orm().WithContext(ctx).Query().Table("settings").Select("key", "value").
		Where("group", "design_system").
		WhereIn("key", []any{"ds_colors", "ds_typography", "ds_spacing"}).Get(&rows)

	tokens := map[string]support.JSON{"colors": support.JSON("[]"), "typography": support.JSON("[]"), "spacing": support.JSON("[]")}
	for _, row := range rows {
		if len(row.Value) > 0 && string(row.Value) != "null" {
			tokens[row.Key[len("ds_"):]] = row.Value
		}
	}

	return tokens, err
}
