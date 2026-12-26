package tests

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"reflect"
	"testing"

	contractshttp "github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/facades"

	"visual-commerce/app/domain/identity"
	"visual-commerce/app/support"
)

// testdata/paginator.json was written by Laravel's LengthAwarePaginator.
func TestPaginatorMatchesLaravel(t *testing.T) {
	content, err := os.ReadFile("testdata/paginator.json")
	check(t, err)
	var cases []struct {
		Total         int64
		Current, Rows int
		Page          map[string]any
	}
	check(t, json.Unmarshal(content, &cases))

	facades.Route().Get("/pages", func(ctx contractshttp.Context) contractshttp.Response {
		request := ctx.Request()
		return ctx.Response().Json(http.StatusOK, support.NewPage(
			ctx, make([]int, request.QueryInt("rows")), request.QueryInt("current"), 25, request.QueryInt64("total"),
		))
	})
	for _, test := range cases {
		result := newClient(t).get(fmt.Sprintf("/pages?total=%d&current=%d&rows=%d", test.Total, test.Current, test.Rows))
		var built map[string]any
		check(t, json.Unmarshal([]byte(result.body), &built))
		built["data"] = []any{}
		if !reflect.DeepEqual(built, test.Page) {
			t.Errorf("total %d, page %d:\n got %v\nwant %v", test.Total, test.Current, built, test.Page)
		}
	}
}

func TestPasswordsFromLaravel(t *testing.T) {
	const fromPHP = "$2y$04$wJIkKTY5evzVMnS8/V58E.pIvUiW.qXSfZXIHPVWXxgss48Sm4n96"
	equal(t, "right password", identity.CheckPassword(password, fromPHP), true)
	equal(t, "wrong password", identity.CheckPassword("other", fromPHP), false)
}
