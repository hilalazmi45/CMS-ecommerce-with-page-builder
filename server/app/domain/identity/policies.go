package identity

// Ability is one method of a Laravel policy, named by the permission it checks.
type Ability string

const (
	CmsPageViewAny Ability = "cms.view"
	CmsPageCreate  Ability = "cms.create"
	CmsPageUpdate  Ability = "cms.update"
	CmsPagePublish Ability = "cms.publish"
	CmsPageDelete  Ability = "cms.delete"

	CouponViewAny Ability = "promotion.view"
	CouponCreate  Ability = "promotion.create"
	CouponUpdate  Ability = "promotion.update"
	CouponDelete  Ability = "promotion.delete"

	MediaView   Ability = "media.view"
	MediaCreate Ability = "media.upload"
	MediaDelete Ability = "media.delete"

	OrderView          Ability = "order.view_all"
	OrderUpdateStatus  Ability = "order.update_status"
	OrderAddNote       Ability = "order.add_note"
	OrderProcessRefund Ability = "order.process_refund"

	PickupLocationViewAny Ability = "shipping.view"
	PickupLocationCreate  Ability = "shipping.create"
	PickupLocationUpdate  Ability = "shipping.update"
	PickupLocationDelete  Ability = "shipping.delete"

	ProductViewAny          Ability = "catalogue.view"
	ProductCreate           Ability = "catalogue.create"
	ProductUpdate           Ability = "catalogue.update"
	ProductDelete           Ability = "catalogue.delete"
	ProductManageCategories Ability = "catalogue.manage_categories"
	ProductManageBrands     Ability = "catalogue.manage_brands"

	RoleView   Ability = "role.view_all"
	RoleCreate Ability = "role.create_custom"
	roleUpdate Ability = "role.update_custom"
	roleDelete Ability = "role.delete_custom"

	SettingViewAny Ability = "settings.view"
	SettingUpdate  Ability = "settings.update"

	ShippingZoneViewAny Ability = "shipping.view"
	ShippingZoneCreate  Ability = "shipping.create"
	ShippingZoneUpdate  Ability = "shipping.update"
	ShippingZoneDelete  Ability = "shipping.delete"

	UserViewAny Ability = "user.view_all"
	UserCreate  Ability = "user.create"
	userUpdate  Ability = "user.update"
	userDelete  Ability = "user.delete"

	InventoryView   Ability = "inventory.view"
	InventoryAdjust Ability = "inventory.adjust"
	ReviewsModerate Ability = "reviews.moderate"
)

// Can is false for a guest. A Super Administrator may do anything.
func (a *Actor) Can(ability Ability) bool {
	return a != nil && (a.IsSuperAdmin() || a.holds(string(ability)))
}

func (a *Actor) CanUpdateRole(role *Role) bool { return a.canChangeRole(roleUpdate, role) }

// CanDeleteRole never lets go of the Super Administrator role, whoever asks.
func (a *Actor) CanDeleteRole(role *Role) bool {
	return role.Slug != SuperAdministrator && a.canChangeRole(roleDelete, role)
}

func (a *Actor) canChangeRole(ability Ability, role *Role) bool {
	if a.IsSuperAdmin() {
		return true
	}

	return a.Can(ability) && !role.IsSystemRole && role.Level >= a.Level()
}

func (a *Actor) CanViewUser(target *Actor) bool {
	return a.User.ID == target.User.ID || a.Can(UserViewAny)
}

func (a *Actor) CanUpdateUser(target *Actor) bool {
	return a.IsSuperAdmin() || (a.Can(userUpdate) && a.Level() <= target.Level())
}

func (a *Actor) CanDeleteUser(target *Actor) bool {
	return a.IsSuperAdmin() || (a.User.ID != target.User.ID && a.Can(userDelete) && a.Level() <= target.Level())
}

// CanGrant tells whether the actor may hand out a role with these permissions.
// Nobody may give more than they hold themselves.
func (a *Actor) CanGrant(role *Role) bool {
	if a.IsSuperAdmin() {
		return true
	}
	if role.Slug == SuperAdministrator || role.Level < a.Level() {
		return false
	}

	return a.holdsAll(role.Permissions)
}

// CanChangeSignIn guards the email and password of another account: whoever
// sets them can sign in with everything that account may do.
func (a *Actor) CanChangeSignIn(target *Actor) bool {
	if a.IsSuperAdmin() || a.User.ID == target.User.ID {
		return true
	}
	for _, code := range target.Permissions {
		if !a.holds(code) {
			return false
		}
	}

	return !target.IsSuperAdmin()
}

func (a *Actor) holdsAll(permissions []Permission) bool {
	for _, permission := range permissions {
		if !a.holds(permission.Code) {
			return false
		}
	}

	return true
}
