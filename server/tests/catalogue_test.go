package tests

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/goravel/framework/facades"

	"visual-commerce/app/domain/addons"
	"visual-commerce/app/domain/catalogue"
	"visual-commerce/app/domain/media"
	"visual-commerce/app/support"
)

func newMedia(t *testing.T) *media.File {
	t.Helper()
	file := &media.File{Ulid: support.NewULID(), Disk: "public", Path: "default/a.png", FileName: "a.png", MimeType: "image/png", Extension: "png"}
	check(t, facades.Orm().Query().Create(file))

	return file
}

func productForm(changes map[string]any) map[string]any {
	form := map[string]any{"name": "Blue Shirt", "type": "simple", "status": "active", "regular_price": 5000}
	for field, value := range changes {
		form[field] = value
	}

	return form
}

func productNamed(t *testing.T, name string) *catalogue.Product {
	t.Helper()
	var product catalogue.Product
	check(t, facades.Orm().Query().With("Variations").With("Images").With("Categories").Where("name", name).FirstOrFail(&product))

	return &product
}

func TestManagingProducts(t *testing.T) {
	fresh(t)
	manager := newUser(t, "administrator")
	c := signedIn(t, manager)
	c.home = "/admin/products"
	phones, brand, first, second := newCategory(t, "phones", nil), newBrand(t, "acme", nil), newMedia(t), newMedia(t)

	c.post("/admin/products", productForm(map[string]any{
		"slug": "", "sku": "BS-1", "meta_title": "Shirt", "meta_description": "A blue one", "brand_id": brand.ID,
		"category_ids": []uint64{phones.ID}, "image_ids": []uint64{second.ID, first.ID}, "created_by": 999, "Status": "draft",
	}))
	equal(t, "message", c.flash().Success, "Product created.")
	product := productNamed(t, "Blue Shirt")
	equal(t, "slug", product.Slug, "blue-shirt")
	equal(t, "meta", *product.MetaTitle+"|"+*product.MetaDescription, "Shirt|A blue one")
	equal(t, "status and creator", product.Status, "active")
	equal(t, "creator", *product.CreatedBy, manager.ID)
	equal(t, "category", product.Categories[0].ID, phones.ID)
	slices.SortFunc(product.Images, func(a, b catalogue.ProductImage) int { return int(a.SortOrder) - int(b.SortOrder) })
	equal(t, "pictures", len(product.Images), 2)
	equal(t, "first picture", product.Images[0].MediaID, second.ID)
	equal(t, "the first picture is the main one", product.Images[0].IsFeatured && !product.Images[1].IsFeatured, true)

	address := "/admin/products/" + product.Ulid
	var shown struct {
		Name       string
		Categories []struct{ Name string }
	}
	c.get(address+"/edit").prop(t, "product", &shown)
	equal(t, "form", shown.Name+" in "+shown.Categories[0].Name, "Blue Shirt in phones")

	// A list that is not sent stays; an empty one is cleared.
	c.send("PUT", address, productForm(map[string]any{"name": "Red Shirt", "image_ids": []uint64{}})).redirectsTo(t, "/previous")
	product = productNamed(t, "Red Shirt")
	equal(t, "slug after an update", product.Slug, "blue-shirt")
	equal(t, "categories", len(product.Categories), 1)
	equal(t, "pictures after an update", len(product.Images), 0)
	equal(t, "log", count(t, "activity_logs", "module = ? AND entity_id = ?", "catalogue", product.ID), 2)

	newProduct(t, 1)
	for query, want := range map[string]int{"": 2, "?search=red": 1, "?search=BS-1": 1, "?status=draft": 0, "?type=simple": 2, "?search=%25": 2} {
		var list struct {
			Data []card
		}
		c.get("/admin/products"+query).prop(t, "products", &list)
		equal(t, "products for "+query, len(list.Data), want)
	}

	c.send("DELETE", address, nil).redirectsTo(t, "/admin/products")
	c.get(address+"/edit").hasStatus(t, http.StatusNotFound)
	newClient(t).get("/product/blue-shirt").hasStatus(t, http.StatusNotFound)
	equal(t, "deleted products kept for old orders", count(t, "products", "deleted_at IS NOT NULL"), 1)
}

func TestProductVariations(t *testing.T) {
	fresh(t)
	c := signedIn(t, newUser(t, "administrator"))
	c.home = "/admin/products"
	variation := func(size string, price int, changes map[string]any) map[string]any {
		row := map[string]any{"attribute_values": map[string]string{"size": size}, "regular_price": price, "sku": "S-" + size}
		for field, value := range changes {
			row[field] = value
		}
		return row
	}
	form := func(rows ...map[string]any) map[string]any {
		return productForm(map[string]any{"type": "variable", "variations": rows})
	}
	skus := func() string {
		var list []string
		for _, row := range productNamed(t, "Blue Shirt").Variations {
			list = append(list, *row.Sku)
		}
		slices.Sort(list)
		return strings.Join(list, " ")
	}

	c.post("/admin/products", form(variation("S", 100, nil), variation("M", 200, map[string]any{"is_active": false})))
	equal(t, "variations", skus(), "S-M S-S")
	product := productNamed(t, "Blue Shirt")
	address, small := "/admin/products/"+product.Ulid, product.Variations[0]
	equal(t, "active by default", small.IsActive, true)
	equal(t, "switched off", product.Variations[1].IsActive, false)
	sameJSON(t, "attributes", small.AttributeValues, `{"size":"S"}`)

	other := newProduct(t, 1)
	stranger := catalogue.Variation{Ulid: support.NewULID(), ProductID: other.ID, RegularPrice: 1, StockStatus: "instock", Backorders: "no"}
	check(t, facades.Orm().Query().Omit("Image").Create(&stranger))
	c.send("PUT", address, form(
		variation("S", 150, map[string]any{"ulid": small.Ulid}), variation("L", 300, map[string]any{"ulid": stranger.Ulid}),
	)).redirectsTo(t, "/previous")
	equal(t, "variations after an update", skus(), "S-L S-S")
	equal(t, "changed row", count(t, "product_variations", "id = ? AND regular_price = 150", small.ID), 1)
	equal(t, "variation of the other product", count(t, "product_variations", "id = ? AND product_id = ? AND regular_price = 1", stranger.ID, other.ID), 1)

	c.send("PUT", address, form(variation("S", 1, map[string]any{"ulid": small.Ulid}), variation("S", 2, nil))).redirectsTo(t, "/previous")
	if messages := c.errors(); len(messages) != 1 || messages["variations.1.sku"] != "The variations.1.sku has already been taken." {
		t.Errorf("messages for a double sku: %v", messages)
	}
	equal(t, "variations after a refusal", skus(), "S-L S-S")

	c.send("PUT", address, productForm(nil)).redirectsTo(t, "/previous")
	equal(t, "variations of a simple product", skus(), "")
}

func TestProductAddons(t *testing.T) {
	fresh(t)
	c := signedIn(t, newUser(t, "administrator"))
	linked := newProduct(t, 1)
	option := func(label string, changes map[string]any) map[string]any {
		row := map[string]any{"label": label, "price_delta": 1000}
		for field, value := range changes {
			row[field] = value
		}
		return row
	}
	group := func(name string, changes map[string]any, options ...map[string]any) map[string]any {
		row := map[string]any{"name": name, "type": "warranty", "selection_mode": "single", "options": options}
		for field, value := range changes {
			row[field] = value
		}
		return row
	}
	form := func(groups ...map[string]any) map[string]any {
		return productForm(map[string]any{"addon_groups": groups})
	}
	stored := func() []addons.Group {
		var product catalogue.Product
		check(t, facades.Orm().Query().Where("name", "Blue Shirt").FirstOrFail(&product))
		groups, err := addons.OfProduct(t.Context(), product.ID)
		check(t, err)
		return groups
	}

	c.post("/admin/products", form(
		group("Warranty", nil, option("1 year", nil), option("2 years", map[string]any{"linked_product_id": linked.ID, "is_default": true})),
		group("Extras", map[string]any{"type": "extra"}, option("Bag", nil)),
	))
	groups := stored()
	equal(t, "groups", len(groups), 2)
	equal(t, "options", len(groups[0].Options), 2)
	equal(t, "linked product", *groups[0].Options[1].LinkedProductID, linked.ID)
	equal(t, "active by default", groups[0].IsActive && groups[0].Options[0].IsActive && groups[0].Options[0].IsAvailable, true)
	address := "/admin/products/" + productNamed(t, "Blue Shirt").Ulid

	c.send("PUT", address, productForm(nil)).redirectsTo(t, "/previous")
	equal(t, "groups when none were sent", len(stored()), 2)

	kept := groups[0]
	c.send("PUT", address, form(group("Cover", map[string]any{"ulid": kept.Ulid},
		option("1 year", map[string]any{"ulid": kept.Options[0].Ulid, "price_delta": -500}), option("3 years", nil),
	))).redirectsTo(t, "/previous")
	now := stored()
	equal(t, "groups after an update", len(now), 1)
	equal(t, "the same group", now[0].ID == kept.ID && now[0].Name == "Cover", true)
	equal(t, "the same option", now[0].Options[0].ID == kept.Options[0].ID && now[0].Options[0].PriceDelta == -500, true)
	equal(t, "new option", now[0].Options[1].Label, "3 years")
	equal(t, "removed groups stay for old orders", count(t, "product_addon_groups", "deleted_at IS NOT NULL"), 1)
	equal(t, "removed options stay for old orders", count(t, "product_addon_options", "deleted_at IS NOT NULL"), 1)
}

func TestProductFormRefusals(t *testing.T) {
	fresh(t)
	c := signedIn(t, newUser(t, "administrator"))
	c.home = "/admin/products"
	taken := newProduct(t, 1)
	groups := func(group map[string]any) map[string]any { return map[string]any{"addon_groups": []any{group}} }

	for field, test := range map[string]struct {
		changes map[string]any
		message string
	}{
		"name":           {map[string]any{"name": " "}, "The name field is required."},
		"type":           {map[string]any{"type": "other"}, "The selected type is invalid."},
		"status":         {map[string]any{"status": nil}, "The status field is required."},
		"slug":           {map[string]any{"slug": taken.Slug}, "The slug has already been taken."},
		"meta_title":     {map[string]any{"meta_title": strings.Repeat("a", 256)}, "The meta title field must not be greater than 255 characters."},
		"regular_price":  {map[string]any{"regular_price": -1}, "The regular price field must be at least 0."},
		"sale_price":     {map[string]any{"sale_price": "ten"}, "The sale price field must be an integer."},
		"brand_id":       {map[string]any{"brand_id": 999}, "The selected brand id is invalid."},
		"category_ids.1": {map[string]any{"category_ids": []any{newCategory(t, "real", nil).ID, 999}}, "The selected category_ids.1 is invalid."},
		"category_ids":   {map[string]any{"category_ids": make([]int, 1001)}, "The category ids field must not have more than 1000 items."},
		"image_ids.0":    {map[string]any{"image_ids": []any{"x"}}, "The selected image_ids.0 is invalid."},
		"variations.0.regular_price": {
			map[string]any{"type": "variable", "variations": []any{map[string]any{"attribute_values": []any{"S"}, "regular_price": -1}}},
			"The variations.0.regular_price field must be at least 0.",
		},
		"addon_groups.0.type": {
			groups(map[string]any{"name": "A", "type": "gift", "selection_mode": "single"}), "The selected addon_groups.0.type is invalid.",
		},
		"addon_groups.0.options.0.label": {
			groups(map[string]any{"name": "A", "type": "extra", "selection_mode": "single", "options": []any{map[string]any{"price_delta": 1}}}),
			"The addon_groups.0.options.0.label field is required.",
		},
		"addon_groups.0.options.1.price_delta": {
			groups(map[string]any{"name": "A", "type": "extra", "selection_mode": "single", "options": []any{
				map[string]any{"label": "a", "price_delta": 1}, map[string]any{"label": "b", "price_delta": "1.5"},
			}}),
			"The addon_groups.0.options.1.price_delta field must be an integer.",
		},
	} {
		c.post("/admin/products", productForm(test.changes)).redirectsTo(t, "/previous")
		if messages := c.errors(); len(messages) != 1 || messages[field] != test.message {
			t.Errorf("%s: messages %v; want %q", field, messages, test.message)
		}
	}
	equal(t, "products", count(t, "products", "1 = 1"), 1)
}

func TestCategoriesAndBrands(t *testing.T) {
	fresh(t)
	c := signedIn(t, newUser(t, "administrator"))
	c.home = "/admin/products"

	for path, table := range map[string]string{"/admin/product-categories": "product_categories", "/admin/product-brands": "product_brands"} {
		c.post(path, map[string]any{"name": "Kopi & Teh", "is_active": true})
		equal(t, "new row in "+table, count(t, table, "slug = ? AND is_active = ?", "kopi-teh", true), 1)
		c.post(path, map[string]any{"name": "Kopi Teh"})
		equal(t, "message", c.errors()["slug"], "The slug has already been taken.")
		c.post(path, map[string]any{"name": "!!!"})
		equal(t, "message for a name without letters", c.errors()["slug"], "The slug field is required.")

		var row struct {
			ID   uint64
			Ulid string
		}
		check(t, facades.Orm().Query().Table(table).Where("slug", "kopi-teh").Select("id", "ulid").Scan(&row))
		c.send("PUT", path+"/"+row.Ulid, map[string]any{"name": "Kopi", "slug": "", "is_active": false}).redirectsTo(t, "/previous")
		equal(t, "changed row in "+table, count(t, table, "id = ? AND name = ? AND slug = ? AND is_active = ?", row.ID, "Kopi", "kopi-teh", false), 1)
		c.send("DELETE", path+"/"+row.Ulid, nil).redirectsTo(t, "/previous")
		equal(t, "rows in "+table, count(t, table, "1 = 1"), 0)
		c.send("DELETE", path+"/"+row.Ulid, nil).hasStatus(t, http.StatusNotFound)
	}
}

// Every change needs its own permission, also when the address is known.
func TestCatalogueChangesNeedPermission(t *testing.T) {
	fresh(t)
	product, category, brand, page := newProduct(t, 1), newCategory(t, "phones", nil), newBrand(t, "acme", nil), newCmsPage(t, "about", "draft", nil)
	file, theme := newMedia(t), newTheme(t, "header", content("Header"), "[]")
	newRole(t, "reader", 6, "catalogue.view", "cms.view", "media.view")
	reader, guest := signedIn(t, newUser(t, "reader")), newClient(t)

	try := func(c *client, method, path string) *response {
		if method == http.MethodGet {
			return c.get(path)
		}
		return c.send(method, path, map[string]any{})
	}
	for _, call := range [][2]string{
		{"GET", "/admin/products/create"}, {"POST", "/admin/products"}, {"GET", "/admin/products/" + product.Ulid + "/edit"},
		{"PUT", "/admin/products/" + product.Ulid}, {"PATCH", "/admin/products/" + product.Ulid}, {"DELETE", "/admin/products/" + product.Ulid},
		{"POST", "/admin/product-categories"}, {"PUT", "/admin/product-categories/" + category.Ulid},
		{"DELETE", "/admin/product-categories/" + category.Ulid}, {"POST", "/admin/product-brands"},
		{"PUT", "/admin/product-brands/" + brand.Ulid}, {"DELETE", "/admin/product-brands/" + brand.Ulid},
		{"GET", "/admin/cms-pages/create"}, {"POST", "/admin/cms-pages"}, {"GET", "/admin/cms-pages/" + page.Ulid + "/edit"},
		{"PUT", "/admin/cms-pages/" + page.Ulid}, {"POST", "/admin/cms-pages/" + page.Ulid + "/content"}, {"DELETE", "/admin/cms-pages/" + page.Ulid},
		{"POST", "/admin/media"}, {"DELETE", "/admin/media/" + file.Ulid},
		{"GET", "/admin/theme-templates"}, {"PATCH", "/admin/theme-templates/" + theme.Ulid + "/conditions"},
		{"GET", "/admin/builder/page/" + page.Ulid + "/edit"}, {"POST", "/admin/builder/page/" + page.Ulid + "/save"},
		{"GET", "/admin/builder/category/" + category.Ulid + "/revisions"}, {"POST", "/admin/builder/brand/" + brand.Ulid + "/save"},
		{"POST", "/admin/builder/header/" + theme.Ulid + "/save"}, {"POST", "/admin/builder/header/" + theme.Ulid + "/restore"},
		{"GET", "/admin/builder/templates"}, {"POST", "/admin/builder/templates"},
	} {
		if status := try(reader, call[0], call[1]).StatusCode; status != http.StatusForbidden {
			t.Errorf("%s %s gave a reader %d; want 403", call[0], call[1], status)
		}
		if location := try(guest, call[0], call[1]).Header.Get("Location"); location != appURL+"/login" {
			t.Errorf("%s %s sent a guest to %q", call[0], call[1], location)
		}
	}
	for _, table := range []string{"products", "product_categories", "product_brands", "cms_pages", "media"} {
		equal(t, "rows in "+table, count(t, table, "1 = 1"), 1)
	}
}
