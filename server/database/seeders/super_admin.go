package seeders

import (
	"errors"

	"github.com/goravel/framework/contracts/database/orm"
	"github.com/goravel/framework/facades"
	"github.com/goravel/framework/support/color"

	"visual-commerce/app/domain/identity"
	"visual-commerce/app/support"
)

const minSeedPassword = 12

// SuperAdmin creates the first administrator from the environment. The password
// must be replaced at the first sign-in.
type SuperAdmin struct{}

func (SuperAdmin) Signature() string { return "SuperAdminUserSeeder" }

func (SuperAdmin) Run() error {
	config := facades.Config()
	email, password := config.GetString("seeder.admin_email"), config.GetString("seeder.admin_password")
	if email == "" {
		color.Warningln("No administrator created: set SUPER_ADMIN_EMAIL and SUPER_ADMIN_PASSWORD.")
		return nil
	}

	return facades.Orm().Transaction(func(tx orm.Query) error {
		var users []identity.User
		if err := tx.Where("email", email).Limit(1).Get(&users); err != nil {
			return err
		}

		if len(users) == 0 {
			if len(password) < minSeedPassword {
				return errors.New("SUPER_ADMIN_PASSWORD must have at least 12 characters")
			}
			user, err := identity.CreateUser(tx, identity.NewUser{
				Name: config.GetString("seeder.admin_name"), Email: email, Password: password,
				IsActive: true, MustChangePassword: true,
			})
			if err != nil {
				return err
			}
			if _, err := tx.Model(&identity.User{}).Where("id", user.ID).Update("email_verified_at", support.Now()); err != nil {
				return err
			}
			users = append(users, *user)
		}

		return addSuperAdminRole(tx, users[0].ID)
	})
}

func addSuperAdminRole(tx orm.Query, userID uint64) error {
	var role identity.Role
	if err := tx.Where("slug", identity.SuperAdministrator).FirstOrFail(&role); err != nil {
		return err
	}

	var current []uint64
	if err := tx.Table("role_user").Where("user_id", userID).Pluck("role_id", &current); err != nil {
		return err
	}

	return identity.SyncRoles(tx, userID, append(current, role.ID))
}
