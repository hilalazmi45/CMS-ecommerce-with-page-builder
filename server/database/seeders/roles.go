package seeders

import (
	"fmt"
	"strings"

	"github.com/goravel/framework/contracts/database/orm"
	"github.com/goravel/framework/facades"

	"visual-commerce/app/domain/identity"
)

type systemRole struct {
	slug, name  string
	level       uint
	permissions []string
}

// systemRoles gives every permission to the Super Administrator.
var systemRoles = []systemRole{
	{slug: "super_administrator", name: "Super Administrator", level: 1},
	{slug: "administrator", name: "Administrator", level: 2, permissions: []string{
		"user.view_all", "user.create", "user.update", "user.delete",
		"role.view_all", "role.create_custom", "role.update_custom", "role.delete_custom",
		"permission.view_all",
		"settings.view", "settings.update",
		"media.view", "media.upload", "media.delete",
		"audit.view",
		"catalogue.view", "catalogue.create", "catalogue.update", "catalogue.delete", "catalogue.publish", "catalogue.manage_categories", "catalogue.manage_brands", "catalogue.manage_attributes",
		"inventory.view", "inventory.adjust",
		"order.view_all", "order.update_status", "order.process_refund", "order.add_note", "order.export",
		"customer.view_all", "customer.update", "customer.disable",
		"promotion.view", "promotion.create", "promotion.update", "promotion.delete",
		"cms.view", "cms.create", "cms.update", "cms.publish", "cms.delete",
		"report.view", "report.export",
	}},
	{slug: "store_manager", name: "Store Manager", level: 3, permissions: []string{
		"user.view_all",
		"role.view_all",
		"settings.view",
		"media.view", "media.upload", "media.delete",
		"audit.view",
		"catalogue.view", "catalogue.create", "catalogue.update", "catalogue.publish", "catalogue.manage_categories", "catalogue.manage_brands", "catalogue.manage_attributes",
		"inventory.view", "inventory.adjust",
		"order.view_all", "order.update_status", "order.add_note", "order.export",
		"customer.view_all", "customer.update",
		"promotion.view", "promotion.create", "promotion.update",
		"cms.view", "cms.create", "cms.update", "cms.publish",
		"report.view", "report.export",
	}},
	{slug: "catalogue_manager", name: "Catalogue Manager", level: 5, permissions: []string{
		"media.view", "media.upload",
		"catalogue.view", "catalogue.create", "catalogue.update", "catalogue.publish", "catalogue.manage_categories", "catalogue.manage_brands", "catalogue.manage_attributes",
		"inventory.view",
	}},
	{slug: "inventory_manager", name: "Inventory Manager", level: 5, permissions: []string{
		"catalogue.view",
		"inventory.view", "inventory.adjust",
		"order.view_all",
		"report.view",
	}},
	{slug: "order_fulfilment", name: "Order Fulfilment", level: 5, permissions: []string{
		"catalogue.view",
		"inventory.view",
		"order.view_all", "order.update_status", "order.add_note", "order.export",
		"customer.view_all",
	}},
	{slug: "marketing", name: "Marketing", level: 6, permissions: []string{
		"media.view", "media.upload",
		"catalogue.view",
		"promotion.view", "promotion.create", "promotion.update",
		"cms.view", "cms.create", "cms.update", "cms.publish",
		"report.view",
	}},
	{slug: "customer_service", name: "Customer Service", level: 6, permissions: []string{
		"catalogue.view",
		"order.view_all", "order.add_note",
		"customer.view_all", "customer.update",
	}},
	{slug: "customer", name: "Customer", level: 9},
}

type Permissions struct{}

func (Permissions) Signature() string { return "PermissionSeeder" }

func (Permissions) Run() error {
	return facades.Orm().Transaction(func(tx orm.Query) error {
		for _, permission := range identity.Registry {
			module, action, _ := strings.Cut(permission.Code, ".")
			err := upsert(tx, &identity.Permission{}, false, "code", permission.Code, map[string]any{
				"module": module, "action": action, "description": permission.Description,
			})
			if err != nil {
				return err
			}
		}

		return nil
	})
}

type Roles struct{}

func (Roles) Signature() string { return "RoleSeeder" }

func (Roles) Run() error {
	return facades.Orm().Transaction(func(tx orm.Query) error {
		var permissions []identity.Permission
		if err := tx.Get(&permissions); err != nil {
			return err
		}
		ids := make(map[string]uint64, len(permissions))
		for _, permission := range permissions {
			ids[permission.Code] = permission.ID
		}

		for _, role := range systemRoles {
			if err := seedRole(tx, role, ids); err != nil {
				return fmt.Errorf("role %s: %w", role.slug, err)
			}
		}

		return nil
	})
}

func seedRole(tx orm.Query, role systemRole, ids map[string]uint64) error {
	// A deleted role still occupies its slug.
	if _, err := tx.WithTrashed().Where("slug", role.slug).Restore(&identity.Role{}); err != nil {
		return err
	}
	err := upsert(tx, &identity.Role{}, true, "slug", role.slug, map[string]any{
		"name": role.name, "level": role.level, "is_system_role": true, "is_custom_role": false,
	})
	if err != nil {
		return err
	}

	var row identity.Role
	if err := tx.Where("slug", role.slug).FirstOrFail(&row); err != nil {
		return err
	}

	granted := make([]uint64, 0, len(ids))
	if role.slug == identity.SuperAdministrator {
		for _, id := range ids {
			granted = append(granted, id)
		}
	}
	for _, code := range role.permissions {
		id, ok := ids[code]
		if !ok {
			return fmt.Errorf("unknown permission %s", code)
		}
		granted = append(granted, id)
	}

	return identity.SyncPermissions(tx, row.ID, granted)
}
