package inertia

import (
	"context"

	contractshttp "github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/facades"

	"visual-commerce/app/domain/cart"
	"visual-commerce/app/domain/pagebuilder"
	"visual-commerce/app/support"
)

const (
	// SessionCartToken holds the opaque guest cart token.
	SessionCartToken = "cart_token"
	sessionErrors    = "errors"
)

var sharedNames = []string{"errors", "auth", "flash", "ziggy", "commerce", "designSystem", "storefront", "wishlist", "cart"}

func shared(ctx contractshttp.Context, storefront pagebuilder.Context) Props {
	request := ctx.Request()
	session := request.Session()
	requestContext := request.Origin().Context()

	return Props{
		"errors": Lazy(func() (any, error) {
			return session.Get(sessionErrors, map[string]any{}), nil
		}),
		// Every visitor is a guest until login is ported.
		"auth": map[string]any{"user": nil, "roles": []string{}, "permissions": []string{}, "isSuperAdmin": false},
		"flash": Lazy(func() (any, error) {
			return map[string]any{"success": session.Get("success"), "error": session.Get("error")}, nil
		}),
		"ziggy": Lazy(func() (any, error) {
			config := ziggy()
			config.Location = support.AppURL() + request.Origin().URL.EscapedPath()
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
		"wishlist": map[string]any{"count": 0, "product_ids": []uint64{}},
		"cart": Lazy(func() (any, error) {
			token, _ := session.Get(SessionCartToken).(string)
			current, err := cart.ForGuest(requestContext, token, false)
			if err != nil {
				return nil, err
			}

			return cart.Summarise(requestContext, current, support.AppURL())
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
