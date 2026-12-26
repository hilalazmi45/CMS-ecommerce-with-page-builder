package identity

import (
	"strings"

	"visual-commerce/app/support"
)

// Registry lists every permission in the order the role form shows them.
var Registry = []struct{ Code, Description string }{
	{"user.view_all", "View all users"},
	{"user.create", "Create users"},
	{"user.update", "Update users"},
	{"user.delete", "Delete users"},
	{"role.view_all", "View all roles"},
	{"role.create_custom", "Create custom roles"},
	{"role.update_custom", "Update custom roles"},
	{"role.delete_custom", "Delete custom roles"},
	{"permission.view_all", "View all permissions"},
	{"settings.view", "View system settings"},
	{"settings.update", "Update system settings"},
	{"media.view", "View media library"},
	{"media.upload", "Upload media files"},
	{"media.delete", "Delete media files"},
	{"audit.view", "View audit logs"},
	{"catalogue.view", "View products"},
	{"catalogue.create", "Create products"},
	{"catalogue.update", "Update products"},
	{"catalogue.delete", "Delete products"},
	{"catalogue.publish", "Publish products"},
	{"catalogue.manage_categories", "Manage categories"},
	{"catalogue.manage_brands", "Manage brands"},
	{"catalogue.manage_attributes", "Manage attributes"},
	{"inventory.view", "View inventory"},
	{"inventory.adjust", "Adjust stock levels"},
	{"order.view_all", "View all orders"},
	{"order.update_status", "Update order status"},
	{"order.process_refund", "Process refunds"},
	{"order.add_note", "Add order notes"},
	{"order.export", "Export orders"},
	{"customer.view_all", "View all customers"},
	{"customer.update", "Update customer profiles"},
	{"customer.disable", "Disable customer accounts"},
	{"promotion.view", "View promotions"},
	{"promotion.create", "Create promotions"},
	{"promotion.update", "Update promotions"},
	{"promotion.delete", "Delete promotions"},
	{"cms.view", "View CMS pages"},
	{"cms.create", "Create CMS pages"},
	{"cms.update", "Edit CMS pages"},
	{"cms.publish", "Publish CMS pages"},
	{"cms.delete", "Delete CMS pages"},
	{"reviews.moderate", "Moderate product reviews"},
	{"report.view", "View reports"},
	{"report.export", "Export reports"},
	{"shipping.view", "View shipping zones and methods"},
	{"shipping.create", "Create shipping zones and methods"},
	{"shipping.update", "Update shipping zones and methods"},
	{"shipping.delete", "Delete shipping zones and methods"},
}

// RegistryByModule is the { module: { code: description } } shape of the role form.
func RegistryByModule() support.Object {
	var modules support.Object
	for _, permission := range Registry {
		module, _, _ := strings.Cut(permission.Code, ".")
		if len(modules) == 0 || modules[len(modules)-1].Key != module {
			modules = append(modules, support.Pair{Key: module, Value: support.Object{}})
		}
		group := modules[len(modules)-1].Value.(support.Object)
		modules[len(modules)-1].Value = append(group, support.Pair{Key: permission.Code, Value: permission.Description})
	}

	return modules
}
