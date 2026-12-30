package tests

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/goravel/framework/facades"

	"visual-commerce/app/domain/catalogue"
	"visual-commerce/app/domain/forms"
	"visual-commerce/app/domain/pagebuilder"
)

type card struct{ Name string }

func (r *response) names(t *testing.T, prop string) []string {
	t.Helper()
	var cards []card
	r.prop(t, prop, &cards)
	names := make([]string, 0, len(cards))
	for _, card := range cards {
		names = append(names, card.Name)
	}
	slices.Sort(names)

	return names
}

func (r *response) schema(t *testing.T) json.RawMessage {
	t.Helper()
	var schema json.RawMessage
	r.prop(t, "schema", &schema)

	return schema
}

func change(t *testing.T, table string, id uint64, values map[string]any) {
	t.Helper()
	_, err := facades.Orm().Query().Table(table).Where("id", id).Update(values)
	check(t, err)
}

func TestHomePage(t *testing.T) {
	fresh(t)
	visitor := newClient(t)

	first := visitor.get("/")
	equal(t, "component", first.page(t).Component, "Storefront/Home")
	sameJSON(t, "home without a page", first.schema(t), pagebuilder.Empty)

	draft, sold := newProduct(t, 1), newProduct(t, 1)
	change(t, "products", draft.ID, map[string]any{"status": "draft"})
	newCmsPage(t, "home", "draft", content("not yet"))
	sameJSON(t, "home with a draft", visitor.get("/").schema(t), pagebuilder.Empty)

	home := newCmsPage(t, "welcome", "published", content("Welcome"))
	change(t, "cms_pages", home.ID, map[string]any{"template": "home", "meta_title": "Best shop", "meta_description": "Buy here"})
	inactive := newCategory(t, "closed", nil)
	change(t, "product_categories", inactive.ID, map[string]any{"is_active": false})
	newCategory(t, "phones", nil)
	newBrand(t, "acme", nil)

	result := visitor.get("/")
	sameJSON(t, "home", result.schema(t), string(content("Welcome")))
	var about struct{ Title, Description, Canonical string }
	result.prop(t, "meta", &about)
	equal(t, "title, description and address", about.Title+"|"+about.Description+"|"+about.Canonical, "Best shop|Buy here|"+appURL)
	for prop, want := range map[string]string{"products": sold.Name, "categories": "phones", "brands": "acme"} {
		if got := result.names(t, prop); !slices.Equal(got, []string{want}) {
			t.Errorf("%s = %v; want only %q", prop, got, want)
		}
	}
}

func TestBrandAndCategoryPages(t *testing.T) {
	fresh(t)
	visitor := newClient(t)
	phones, brand := newCategory(t, "phones", nil), newBrand(t, "acme", content("About Acme"))
	inside, draft := newProduct(t, 1), newProduct(t, 1)
	newProduct(t, 1)
	for _, product := range []*catalogue.Product{inside, draft} {
		addToCategory(t, product, phones)
		change(t, "products", product.ID, map[string]any{"brand_id": brand.ID})
	}
	change(t, "products", draft.ID, map[string]any{"status": "draft"})

	for path, component := range map[string]string{"/product-category/phones": "Storefront/Category", "/brand/acme": "Storefront/Brand"} {
		result := visitor.get(path)
		equal(t, "component", result.page(t).Component, component)
		if got := result.names(t, "products"); !slices.Equal(got, []string{inside.Name}) {
			t.Errorf("%s shows %v; want only %q", path, got, inside.Name)
		}
		var about struct{ Canonical string }
		result.prop(t, "meta", &about)
		equal(t, "address", about.Canonical, appURL+path)
	}
	sameJSON(t, "brand", visitor.get("/brand/acme").schema(t), string(content("About Acme")))

	// A category without content of its own takes the archive template.
	sameJSON(t, "category without content", visitor.get("/product-category/phones").schema(t), pagebuilder.Empty)
	newTheme(t, "archive", content("Every list"), `[{"mode":"include","rule":"archive:product_category"}]`)
	sameJSON(t, "category with a template", visitor.get("/product-category/phones").schema(t), string(content("Every list")))
	change(t, "product_categories", phones.ID, map[string]any{"builder_content": content("Phones")})
	sameJSON(t, "category with content", visitor.get("/product-category/phones").schema(t), string(content("Phones")))

	for _, path := range []string{"/product-category/none", "/brand/none", "/brand/acme/more"} {
		visitor.get(path).hasStatus(t, http.StatusNotFound)
	}
}

func TestUnpublishedItemsAreHidden(t *testing.T) {
	fresh(t)
	product, category, brand := newProduct(t, 1), newCategory(t, "phones", nil), newBrand(t, "acme", nil)
	visitors := []*client{newClient(t), signedIn(t, newUser(t, "administrator"))}
	opens := func(path string, status int) {
		t.Helper()
		for _, visitor := range visitors {
			visitor.get(path).hasStatus(t, status)
		}
	}

	for _, item := range []struct {
		path, table, column string
		id                  uint64
		shown               any
		hidden              []any
	}{
		{"/product/" + product.Slug, "products", "status", product.ID, "active", []any{"draft", "archived"}},
		{"/product-category/phones", "product_categories", "is_active", category.ID, true, []any{false}},
		{"/brand/acme", "product_brands", "is_active", brand.ID, true, []any{false}},
	} {
		opens(item.path, http.StatusOK)
		for _, value := range item.hidden {
			change(t, item.table, item.id, map[string]any{item.column: value})
			opens(item.path, http.StatusNotFound)
		}
		change(t, item.table, item.id, map[string]any{item.column: item.shown})
		opens(item.path, http.StatusOK)
	}
}

func TestCmsPages(t *testing.T) {
	fresh(t)
	visitor := newClient(t)
	page := newCmsPage(t, "about-us", "published", content("About us"))
	newCmsPage(t, "soon", "draft", content("Soon"))
	newCmsPage(t, "gone", "archived", content("Gone"))
	newCmsPage(t, "login", "published", content("Not the sign in page"))

	result := visitor.get("/about-us")
	equal(t, "component", result.page(t).Component, "Storefront/Page")
	sameJSON(t, "page", result.schema(t), string(content("About us")))
	equal(t, "page that takes every address", visitor.get("/login").page(t).Component, "Auth/Login")

	for _, path := range []string{"/soon", "/gone", "/none", "/About-Us", "/about_us", "/about-us/more", "/%61bout-us%00", "/..%2fabout-us"} {
		visitor.get(path).hasStatus(t, http.StatusNotFound)
	}
	_, err := facades.Orm().Query().Delete(page)
	check(t, err)
	visitor.get("/about-us").hasStatus(t, http.StatusNotFound)
}

func TestThemeTemplatesFollowTheirConditions(t *testing.T) {
	fresh(t)
	visitor, product, other := newClient(t), newProduct(t, 1), newProduct(t, 1)
	id := func(product *catalogue.Product) string { return string(must(json.Marshal(product.ID))) }

	header := func(path string) string {
		t.Helper()
		var theme struct{ Header, Footer json.RawMessage }
		visitor.get(path).prop(t, "storefront", &theme)
		equal(t, "footer", string(theme.Footer), "null")
		var found struct {
			Components []struct{ Settings struct{ Text string } }
		}
		check(t, json.Unmarshal(theme.Header, &found))
		if found.Components == nil {
			return ""
		}
		return found.Components[0].Settings.Text
	}

	hidden := newTheme(t, "header", content("inactive"), "null")
	change(t, "page_builder_theme_templates", hidden.ID, map[string]any{"is_active": false})
	equal(t, "header without a template", header("/"), "")
	newTheme(t, "header", content("one product"), `[{"mode":"include","rule":"singular:product:`+id(product)+`"}]`)
	equal(t, "header of another page", header("/"), "")
	newTheme(t, "header", content("site"), "null")
	newTheme(t, "header", content("not on the front page"),
		`[{"mode":"include","rule":"singular:product"},{"mode":"exclude","rule":"singular:product:`+id(product)+`"}]`)
	equal(t, "header of the front page", header("/"), "site")
	equal(t, "header of the product", header("/product/"+product.Slug), "one product")
	equal(t, "header of another product", header("/product/"+other.Slug), "not on the front page")

	sameJSON(t, "product page without a template", visitor.get("/product/"+other.Slug).schema(t), pagebuilder.Empty)
	newTheme(t, "product", content("any product"), "[]")
	newTheme(t, "product", content("this product"), `[{"mode":"include","rule":"singular:product:`+id(product)+`"}]`)
	sameJSON(t, "product page", visitor.get("/product/"+product.Slug).schema(t), string(content("this product")))
	sameJSON(t, "other product page", visitor.get("/product/"+other.Slug).schema(t), string(content("any product")))
}

func must[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}
	return value
}

func TestFormWidget(t *testing.T) {
	fresh(t)
	form := func(changes map[string]any) map[string]any {
		values := map[string]any{"form_key": "contact-us", "fields": map[string]any{"name": "Ana", "message": "Hello"}, "_hp": ""}
		for name, value := range changes {
			values[name] = value
		}
		return values
	}

	visitor := newClient(t)
	visitor.post("/forms/submit", form(nil)).redirectsTo(t, "/previous")
	var flash struct{ Success bool }
	visitor.get("/login").prop(t, "flash", &flash)
	equal(t, "message of success", flash.Success, true)
	var saved forms.Submission
	check(t, facades.Orm().Query().FirstOrFail(&saved))
	sameJSON(t, "fields", saved.Payload, `{"name":"Ana","message":"Hello"}`)
	equal(t, "address", *saved.IPAddress, visitor.address)
	equal(t, "length of the ulid", len(saved.Ulid), 26)

	// A robot fills in the hidden field and sees the same answer.
	visitor.post("/forms/submit", form(map[string]any{"_hp": "https://spam.example.test"})).redirectsTo(t, "/previous")
	equal(t, "submissions after a robot", count(t, "form_submissions", "1 = 1"), 1)

	many := map[string]any{}
	for i := range 31 {
		many["field"+strings.Repeat("x", i)] = "a"
	}
	for field, changes := range map[string]map[string]any{
		"form_key":       {"form_key": nil},
		"form_key ":      {"form_key": "a b<script>"},
		"fields":         {"fields": nil},
		"fields ":        {"fields": map[string]any{}},
		"fields  ":       {"fields": many},
		"fields   ":      {"fields": "text"},
		"fields.message": {"fields": map[string]any{"message": strings.Repeat("a", 2001)}},
		"fields.0":       {"fields": []any{map[string]any{"nested": "x"}}},
	} {
		guest := newClient(t)
		guest.post("/forms/submit", form(changes)).redirectsTo(t, "/previous")
		if messages := guest.errors(); len(messages) != 1 || messages[strings.TrimSpace(field)] == "" {
			t.Errorf("%v gave the messages %v", changes, messages)
		}
	}
	equal(t, "submissions after refusals", count(t, "form_submissions", "1 = 1"), 1)

	busy := newClient(t)
	for range 5 {
		busy.post("/forms/submit", form(nil)).redirectsTo(t, "/previous")
	}
	busy.post("/forms/submit", form(nil)).hasStatus(t, http.StatusTooManyRequests)
}
