package tests

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/goravel/framework/facades"

	"visual-commerce/app/domain/cms"
	"visual-commerce/app/domain/pagebuilder"
	"visual-commerce/app/support"
)

// attack is content that would run a script or change other parts of the page.
const attack = `{"schemaVersion":1,"components":[{"id":"a}</style><script>alert(1)</script>","type":"section","version":1,` +
	`"settings":{"_customCss":"h2 { color: red } </style><script>alert(1)</script>"},"styles":{"desktop":{"color":"red;} body { x: alert(1)"}},` +
	`"children":[{"id":"t","type":"text","version":1,"settings":{"text":"<b>Kept</b><img src=x onerror=alert(1)><a href=\"javascript:alert(1)\">x</a>"},"styles":[]},` +
	`{"id":"c","type":"columns","version":1,"settings":{"gap":"1px}</style><script>alert(1)</script>"},"styles":[]}]}]}`

func isClean(t *testing.T, where, body string) {
	t.Helper()
	if !strings.Contains(body, "Kept") {
		t.Errorf("%s lost the harmless text: %.300s", where, body)
	}
	if strings.Contains(body, "alert(1)") {
		t.Errorf("%s still has the attack: %.600s", where, body)
	}
}

type revisionRow struct {
	ID             uint64  `json:"id"`
	Label          string  `json:"label"`
	IsPublished    bool    `json:"is_published"`
	Author         *string `json:"author"`
	ComponentCount int     `json:"component_count"`
}

func (c *client) revisions(address string) []revisionRow {
	c.t.Helper()
	var list struct{ Revisions []revisionRow }
	c.do(http.MethodGet, address+"/revisions", nil, map[string]string{"X-Requested-With": "XMLHttpRequest"}).json(c.t, http.StatusOK, &list)

	return list.Revisions
}

func saving(content support.JSON, changes map[string]any) map[string]any {
	body := map[string]any{"content": content}
	for name, value := range changes {
		body[name] = value
	}

	return body
}

func TestBuildingAPage(t *testing.T) {
	fresh(t)
	editor := newUser(t, "marketing")
	c, visitor := signedIn(t, editor), newClient(t)
	page := newCmsPage(t, "about", "draft", nil)
	address := "/admin/builder/page/" + page.Ulid

	var document struct {
		Type, ID, Title, SaveURL, RevisionsURL, RestoreURL, BackURL string
		Content                                                     json.RawMessage
	}
	c.get(address+"/edit").prop(t, "document", &document)
	sameJSON(t, "content of a new page", document.Content, pagebuilder.Empty)
	equal(t, "document", document.Type+" "+document.ID+" "+document.Title, "page "+page.Ulid+" about")
	equal(t, "addresses", strings.Join([]string{document.SaveURL, document.RevisionsURL, document.RestoreURL, document.BackURL}, " "),
		appURL+address+"/save "+appURL+address+"/revisions "+appURL+address+"/restore "+appURL+"/admin/cms-pages")

	var saved struct {
		OK         bool   `json:"ok"`
		RevisionID uint64 `json:"revision_id"`
		SavedAt    string `json:"saved_at"`
	}
	c.fetch(http.MethodPost, address+"/save", saving(content("First"), nil)).json(t, http.StatusOK, &saved)
	first := saved.RevisionID
	equal(t, "answer", saved.OK && first > 0 && saved.SavedAt != "", true)
	visitor.get("/about").hasStatus(t, http.StatusNotFound)

	c.fetch(http.MethodPost, address+"/save", saving(content("Second"), map[string]any{"publish": true})).json(t, http.StatusOK, &saved)
	sameJSON(t, "published page", visitor.get("/about").schema(t), string(content("Second")))

	versions := c.revisions(address)
	equal(t, "revisions", len(versions), 2)
	equal(t, "newest", fmt.Sprintf("%s %v %d %s", versions[0].Label, versions[0].IsPublished, versions[0].ComponentCount, *versions[0].Author),
		"Published true 1 "+editor.Name)
	equal(t, "oldest", versions[1].Label, "Auto-save")

	var restored struct {
		OK      bool
		Content json.RawMessage
	}
	c.fetch(http.MethodPost, address+"/restore", map[string]any{"revision_id": first}).json(t, http.StatusOK, &restored)
	sameJSON(t, "restored content", restored.Content, string(content("First")))
	sameJSON(t, "page after restoring", visitor.get("/about").schema(t), string(content("First")))
	equal(t, "label", c.revisions(address)[0].Label, fmt.Sprintf("Restored from #%d", first))
	equal(t, "owner as PHP names it", count(t, "builder_revisions", "owner_type = ? AND owner_id = ?", `App\Domain\Cms\Models\CmsPage`, page.ID), 3)
	equal(t, "log", count(t, "activity_logs", "module = ? AND action IN ('saved', 'published')", "page_builder"), 3)

	// A revision belongs to one document.
	other := "/admin/builder/page/" + newCmsPage(t, "other", "draft", nil).Ulid
	c.fetch(http.MethodPost, other+"/restore", map[string]any{"revision_id": first}).hasStatus(t, http.StatusNotFound)
	c.fetch(http.MethodPost, other+"/restore", map[string]any{"revision_id": "x"}).hasStatus(t, http.StatusUnprocessableEntity)
}

func TestEveryDocumentType(t *testing.T) {
	fresh(t)
	c, visitor := signedIn(t, newUser(t, "administrator")), newClient(t)
	category, brand := newCategory(t, "phones", nil), newBrand(t, "acme", nil)
	header, layout := newTheme(t, "header", content("Old"), "null"), newTheme(t, "product", content("Old"), "null")

	for address, back := range map[string]string{
		"category/" + category.Ulid: "product-categories", "brand/" + brand.Ulid: "product-brands",
		"header/" + header.Ulid: "theme-templates", "product/" + layout.Ulid: "theme-templates", "theme/" + layout.Ulid: "theme-templates",
	} {
		address = "/admin/builder/" + address
		var document struct{ BackURL string }
		c.get(address+"/edit").prop(t, "document", &document)
		equal(t, "way back", document.BackURL, appURL+"/admin/"+back)
		c.fetch(http.MethodPost, address+"/save", saving(content("New"), map[string]any{"publish": true})).hasStatus(t, http.StatusOK)
		equal(t, "revisions of "+address, len(c.revisions(address)) > 0, true)
	}
	sameJSON(t, "category", visitor.get("/product-category/phones").schema(t), string(content("New")))
	sameJSON(t, "brand", visitor.get("/brand/acme").schema(t), string(content("New")))

	for _, address := range []string{"user/" + category.Ulid, "page/" + category.Ulid, "category/none", "404/" + header.Ulid} {
		c.get("/admin/builder/"+address+"/edit").hasStatus(t, http.StatusNotFound)
	}

	// The catalogue permission opens categories, not pages, and the other way round.
	page := newCmsPage(t, "about", "draft", nil)
	catalogue, marketing := signedIn(t, newUser(t, "catalogue_manager")), signedIn(t, newUser(t, "marketing"))
	catalogue.get("/admin/builder/category/"+category.Ulid+"/edit").hasStatus(t, http.StatusOK)
	catalogue.get("/admin/builder/page/"+page.Ulid+"/edit").hasStatus(t, http.StatusForbidden)
	marketing.get("/admin/builder/page/"+page.Ulid+"/edit").hasStatus(t, http.StatusOK)
	marketing.get("/admin/builder/category/"+category.Ulid+"/edit").hasStatus(t, http.StatusForbidden)
}

func TestOldAutomaticSavesAreRemoved(t *testing.T) {
	fresh(t)
	c := signedIn(t, newUser(t, "marketing"))
	page, other := newCmsPage(t, "about", "draft", nil), newCmsPage(t, "other", "draft", nil)
	address := "/admin/builder/page/" + page.Ulid
	c.fetch(http.MethodPost, "/admin/builder/page/"+other.Ulid+"/save", saving(content("Other"), nil)).hasStatus(t, http.StatusOK)
	c.fetch(http.MethodPost, address+"/save", saving(content("Named"), map[string]any{"label": "Before the sale"})).hasStatus(t, http.StatusOK)
	for i := range 23 {
		c.fetch(http.MethodPost, address+"/save", saving(content(fmt.Sprint("Save ", i)), nil)).hasStatus(t, http.StatusOK)
	}

	versions := c.revisions(address)
	equal(t, "revisions", len(versions), 21)
	equal(t, "named revision", versions[20].Label, "Before the sale")
	var newest pagebuilder.Revision
	check(t, facades.Orm().Query().Where("id", versions[0].ID).FirstOrFail(&newest))
	sameJSON(t, "newest", newest.Content, string(content("Save 22")))
	equal(t, "revisions of the other page", count(t, "builder_revisions", "owner_id = ?", other.ID), 1)
}

func TestBuilderRefusesBadContent(t *testing.T) {
	fresh(t)
	c := signedIn(t, newUser(t, "marketing"))
	page := newCmsPage(t, "about", "draft", content("Before"))
	component := func(children string) string {
		return `{"id":"a","type":"section","version":1,"settings":{},"styles":{},"children":[` + children + `]}`
	}
	deep := ""
	for range 21 {
		deep = component(deep)
	}
	many := strings.TrimSuffix(strings.Repeat(component("")+",", 501), ",")

	for name, test := range map[string]struct{ body, field string }{
		"nothing":           {`{}`, "content"},
		"text":              {`{"content":"x"}`, "content"},
		"no version":        {`{"content":{"components":[]}}`, "content.schemaVersion"},
		"no components":     {`{"content":{"schemaVersion":1}}`, "content.components"},
		"wrong components":  {`{"content":{"schemaVersion":1,"components":"x"}}`, "content.components"},
		"wrong shape":       {`{"content":{"schemaVersion":1,"components":[{"type":"text"}]}}`, "content"},
		"too deep":          {`{"content":{"schemaVersion":1,"components":[` + deep + `]}}`, "content"},
		"too many":          {`{"content":{"schemaVersion":1,"components":[` + many + `]}}`, "content"},
		"too long a label":  {`{"label":"` + strings.Repeat("a", 101) + `","content":` + pagebuilder.Empty + `}`, "label"},
		"publish not a yes": {`{"publish":"maybe","content":` + pagebuilder.Empty + `}`, "publish"},
	} {
		var refusal struct{ Errors map[string][]string }
		c.fetch(http.MethodPost, "/admin/builder/page/"+page.Ulid+"/save", json.RawMessage(test.body)).
			json(t, http.StatusUnprocessableEntity, &refusal)
		if len(refusal.Errors[test.field]) != 1 {
			t.Errorf("%s was refused with %v", name, refusal.Errors)
		}
	}
	equal(t, "revisions", count(t, "builder_revisions", "1 = 1"), 0)

	c.fetch(http.MethodPost, "/admin/builder/page/"+page.Ulid+"/save", json.RawMessage(`{"content":`+pagebuilder.Empty+`}`)).
		hasStatus(t, http.StatusOK)
	equal(t, "revisions after an empty page", count(t, "builder_revisions", "1 = 1"), 1)
}

func TestSavedContentIsCleaned(t *testing.T) {
	fresh(t)
	c, visitor := signedIn(t, newUser(t, "administrator")), newClient(t)
	page := newCmsPage(t, "about", "draft", nil)
	address := "/admin/builder/page/" + page.Ulid

	c.fetch(http.MethodPost, address+"/save", saving(support.JSON(attack), map[string]any{"publish": true})).hasStatus(t, http.StatusOK)
	var stored cms.Page
	check(t, facades.Orm().Query().Where("id", page.ID).FirstOrFail(&stored))
	isClean(t, "the page row", string(stored.BuilderContent))
	isClean(t, "the page", visitor.get("/about").body)

	c.fetch(http.MethodPost, "/admin/cms-pages/"+page.Ulid+"/content", saving(support.JSON(attack), nil)).hasStatus(t, http.StatusOK)
	var draft cms.PageRevision
	check(t, facades.Orm().Query().OrderByDesc("id").FirstOrFail(&draft))
	isClean(t, "the draft", string(draft.Content))

	c.fetch(http.MethodPost, "/admin/builder/templates", saving(support.JSON(attack), map[string]any{"name": "Mine", "type": "section"})).
		hasStatus(t, http.StatusCreated)
	var template pagebuilder.SavedTemplate
	check(t, facades.Orm().Query().FirstOrFail(&template))
	isClean(t, "the template", string(template.Content))
}

// Older content is checked too, not only what is saved now.
func TestStoredContentIsCleanedWhereverItIsShown(t *testing.T) {
	fresh(t)
	c, visitor := signedIn(t, newUser(t, "administrator")), newClient(t)
	dirty := support.JSON(attack)
	home, page := newCmsPage(t, "home", "published", dirty), newCmsPage(t, "about", "published", dirty)
	newCategory(t, "phones", dirty)
	newCategory(t, "empty", nil)
	newBrand(t, "acme", dirty)
	product := newProduct(t, 1)

	schemas := []string{"/", "/about", "/product-category/phones", "/brand/acme", "/product-category/empty", "/product/" + product.Slug}
	newTheme(t, "archive", dirty, "null")
	newTheme(t, "product", dirty, "null")
	for _, path := range schemas {
		isClean(t, "the schema of "+path, string(visitor.get(path).schema(t)))
	}

	newTheme(t, "header", dirty, "null")
	newTheme(t, "footer", dirty, "null")
	var theme struct{ Header, Footer json.RawMessage }
	visitor.get("/login").prop(t, "storefront", &theme)
	isClean(t, "the header", string(theme.Header))
	isClean(t, "the footer", string(theme.Footer))

	// The first visit is a complete HTML document.
	document := visitor.do(http.MethodGet, "/about", nil, nil)
	equal(t, "type", document.Header.Get("Content-Type"), "text/html; charset=utf-8")
	if strings.Contains(document.body, "<script>alert(1)") {
		t.Errorf("the document runs the attack")
	}

	address := "/admin/builder/page/" + page.Ulid
	isClean(t, "the editor", c.get(address+"/edit").body)
	revision := pagebuilder.Revision{
		OwnerType: `App\Domain\Cms\Models\CmsPage`, OwnerID: home.ID, Content: dirty, CreatedAt: support.Now(),
	}
	check(t, facades.Orm().Query().Create(&revision))
	isClean(t, "a restored revision",
		c.fetch(http.MethodPost, "/admin/builder/page/"+home.Ulid+"/restore", map[string]any{"revision_id": revision.ID}).body)
	check(t, pagebuilder.SaveTemplate(t.Context(), &pagebuilder.SavedTemplate{Name: "Old", Type: "page", Content: dirty, IsGlobal: true}))
	isClean(t, "the templates", c.do(http.MethodGet, "/admin/builder/templates", nil, map[string]string{"X-Requested-With": "XMLHttpRequest"}).body)
}

func TestSavedTemplates(t *testing.T) {
	fresh(t)
	owner, stranger := signedIn(t, newUser(t, "administrator")), signedIn(t, newUser(t, "administrator"))
	list := func(c *client) string {
		var result struct {
			Templates []struct {
				Name  string
				Count int `json:"component_count"`
			}
		}
		c.do(http.MethodGet, "/admin/builder/templates", nil, map[string]string{"X-Requested-With": "XMLHttpRequest"}).
			json(t, http.StatusOK, &result)
		names := []string{}
		for _, template := range result.Templates {
			names = append(names, fmt.Sprint(template.Name, " ", template.Count))
		}
		slices.Sort(names)
		return strings.Join(names, ", ")
	}
	save := func(name string, isGlobal bool) string {
		var result struct {
			OK         bool
			Ulid, Name string
		}
		owner.fetch(http.MethodPost, "/admin/builder/templates",
			saving(content(name), map[string]any{"name": name, "type": "section", "is_global": isGlobal, "created_by": 999})).
			json(t, http.StatusCreated, &result)
		equal(t, "answer", result.OK && len(result.Ulid) == 26 && result.Name == name, true)
		return "/admin/builder/templates/" + result.Ulid
	}

	equal(t, "templates of a new user", list(owner), "")
	private, shared := save("Private", false), save("Shared", true)
	equal(t, "templates of the owner", list(owner), "Private 1, Shared 1")
	equal(t, "templates of another user", list(stranger), "Shared 1")

	for field, changes := range map[string]map[string]any{
		"name": {"name": ""}, "type": {"type": "widget"}, "content": {"content": nil},
		"content.components": {"content": map[string]any{"schemaVersion": 1}},
	} {
		body := saving(content("x"), map[string]any{"name": "New", "type": "section"})
		for name, value := range changes {
			body[name] = value
		}
		var refusal struct{ Errors map[string][]string }
		owner.fetch(http.MethodPost, "/admin/builder/templates", body).json(t, http.StatusUnprocessableEntity, &refusal)
		if len(refusal.Errors[field]) != 1 {
			t.Errorf("%s was refused with %v", field, refusal.Errors)
		}
	}

	for _, address := range []string{private, shared} {
		stranger.fetch(http.MethodDelete, address, nil).hasStatus(t, http.StatusForbidden)
	}
	owner.fetch(http.MethodDelete, private, nil).hasStatus(t, http.StatusOK)
	signedIn(t, newUser(t, "super_administrator")).fetch(http.MethodDelete, shared, nil).hasStatus(t, http.StatusOK)
	owner.fetch(http.MethodDelete, private, nil).hasStatus(t, http.StatusNotFound)
	equal(t, "templates at the end", list(owner), "")
}

func TestThemeTemplateConditions(t *testing.T) {
	fresh(t)
	c := signedIn(t, newUser(t, "marketing"))
	c.home = "/admin/cms-pages"
	header := newTheme(t, "header", content("Header"), "null")
	address := "/admin/theme-templates/" + header.Ulid + "/conditions"

	var templates []struct {
		Name                string
		Conditions          json.RawMessage
		UpdateConditionsURL string `json:"updateConditionsUrl"`
	}
	c.get("/admin/theme-templates").prop(t, "templates", &templates)
	equal(t, "address", templates[0].UpdateConditionsURL, appURL+address)
	equal(t, "conditions of a new template", string(templates[0].Conditions), "[]")

	rules := `[{"mode":"include","rule":"singular:product"},{"mode":"exclude","rule":"singular:product:3"}]`
	c.send(http.MethodPatch, address, map[string]any{"conditions": json.RawMessage(rules)}).redirectsTo(t, "/admin/theme-templates")
	c.get("/admin/theme-templates").prop(t, "templates", &templates)
	sameJSON(t, "conditions", templates[0].Conditions, rules)

	for field, condition := range map[string]string{
		"conditions.0.rule":  `{"mode":"include","rule":"singular:user:1"}`,
		"conditions.0.rule ": `{"mode":"include","rule":"entire_site; DROP TABLE users"}`,
		"conditions.0.mode":  `{"mode":"maybe","rule":"entire_site"}`,
		"conditions":         ``,
	} {
		c.send(http.MethodPatch, address, map[string]any{"conditions": json.RawMessage("[" + condition + "]")}).redirectsTo(t, "/previous")
		if messages := c.errors(); len(messages) != 1 || messages[strings.TrimSpace(field)] == "" {
			t.Errorf("%s gave the messages %v", condition, messages)
		}
	}
	var stored pagebuilder.Template
	check(t, facades.Orm().Query().Where("id", header.ID).FirstOrFail(&stored))
	sameJSON(t, "conditions after refusals", stored.Conditions, rules)
}

func TestManagingCmsPages(t *testing.T) {
	fresh(t)
	editor := newUser(t, "administrator")
	c := signedIn(t, editor)
	c.home = "/admin/cms-pages"

	c.post("/admin/cms-pages", map[string]any{"title": "About Us", "status": "draft", "slug": ""})
	equal(t, "message", c.flash().Success, "Page created. Open the builder to add content.")
	var page cms.Page
	check(t, facades.Orm().Query().FirstOrFail(&page))
	equal(t, "page", page.Slug+" "+page.Status+" "+page.Template, "about-us draft default")
	address := "/admin/cms-pages/" + page.Ulid

	var form struct {
		CreatedBy struct{ Name string } `json:"created_by"`
		Latest    struct {
			Label   string
			Content json.RawMessage
		} `json:"latest_revision"`
	}
	c.get(address+"/edit").prop(t, "page", &form)
	equal(t, "author and draft", form.CreatedBy.Name+" "+form.Latest.Label, editor.Name+" Initial draft")
	sameJSON(t, "first draft", form.Latest.Content, pagebuilder.Empty)

	c.fetch(http.MethodPost, address+"/content", saving(support.JSON(pagebuilder.Empty), nil)).hasStatus(t, http.StatusUnprocessableEntity)
	c.fetch(http.MethodPost, address+"/content", saving(content("Text"), map[string]any{"publish": true})).hasStatus(t, http.StatusOK)
	check(t, facades.Orm().Query().Where("id", page.ID).FirstOrFail(&page))
	equal(t, "status and date", page.Status == "published" && page.PublishedAt.Valid, true)

	c.send("PUT", address, map[string]any{"title": "About", "status": "archived", "meta_title": "All about us"}).redirectsTo(t, "/previous")
	equal(t, "changed page", count(t, "cms_pages", "title = 'About' AND slug = 'about-us' AND status = 'archived' AND meta_title = 'All about us'"), 1)
	c.post("/admin/cms-pages", map[string]any{"title": "Other", "status": "draft", "slug": "about-us"}).redirectsTo(t, "/previous")
	equal(t, "message for a taken address", c.errors()["slug"], "The slug has already been taken.")
	c.post("/admin/cms-pages", map[string]any{"status": "live"}).redirectsTo(t, "/previous")
	equal(t, "number of messages", len(c.errors()), 2)

	for query, want := range map[string]int{"": 1, "?status=archived": 1, "?status=draft": 0, "?search=abo": 1} {
		var list struct{ Data []struct{ Title string } }
		c.get("/admin/cms-pages"+query).prop(t, "pages", &list)
		equal(t, "pages for "+query, len(list.Data), want)
	}
	c.send("DELETE", address, nil).redirectsTo(t, "/admin/cms-pages")
	c.get(address+"/edit").hasStatus(t, http.StatusNotFound)
	equal(t, "log", count(t, "activity_logs", "module = ? AND entity_id = ?", "cms", page.ID), 4)
}
