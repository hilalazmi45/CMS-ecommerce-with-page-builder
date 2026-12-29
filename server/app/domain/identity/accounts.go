package identity

import (
	"context"
	"time"

	"github.com/goravel/framework/contracts/database/orm"
	"github.com/goravel/framework/facades"
	"github.com/goravel/framework/support/str"

	"visual-commerce/app/support"
)

// Error carries a message that is safe to show to the visitor. The texts are Laravel's.
type Error struct{ Message string }

func (e *Error) Error() string { return e.Message }

var (
	ErrNoUser       = &Error{"We can't find a user with that email address."}
	ErrThrottled    = &Error{"Please wait before retrying."}
	ErrBadToken     = &Error{"This password reset token is invalid."}
	ErrSamePassword = &Error{"Please choose a password you have not used here before."}
)

// Authenticate returns the account when the password is right. It returns nil
// for a wrong password, an unknown email and a deactivated account alike.
func Authenticate(ctx context.Context, email, password string) (*User, error) {
	user, err := FindUser(ctx, "email", email)
	if err != nil {
		return nil, err
	}
	if user == nil {
		CheckNoPassword(password)
		return nil, nil
	}
	if !CheckPassword(password, user.Password) || !user.IsActive {
		return nil, nil
	}

	return user, nil
}

type NewUser struct {
	Name, Email, Password string
	IsActive              bool
	MustChangePassword    bool
}

func CreateUser(tx orm.Query, input NewUser) (*User, error) {
	hash, err := HashPassword(input.Password)
	if err != nil {
		return nil, err
	}

	user := &User{
		Ulid: support.NewULID(), Name: input.Name, Email: input.Email, Password: hash,
		IsActive: input.IsActive, MustChangePassword: input.MustChangePassword,
	}

	return user, tx.Omit("Roles").Create(user)
}

func ChangeOwnPassword(ctx context.Context, user *User, password string) error {
	hash, err := HashPassword(password)
	if err != nil {
		return err
	}
	_, err = query(ctx).Model(&User{}).Where("id", user.ID).Update("password", hash)

	return err
}

// UpdateProfile asks for a new email address to be verified again.
func UpdateProfile(ctx context.Context, user *User, name, email string) error {
	values := map[string]any{"name": name, "email": email}
	if email != user.Email {
		values["email_verified_at"] = nil
	}
	_, err := query(ctx).Model(&User{}).Where("id", user.ID).Update(values)

	return err
}

func VerifyEmail(ctx context.Context, user *User) error {
	_, err := query(ctx).Model(&User{}).Where("id", user.ID).Update("email_verified_at", support.Now())
	return err
}

func DeleteOwnAccount(ctx context.Context, user *User) error {
	return facades.Orm().WithContext(ctx).Transaction(func(tx orm.Query) error {
		if err := refuseLastSuperAdmin(tx, user.ID, "password"); err != nil {
			return err
		}
		_, err := tx.Where("id", user.ID).Delete(&User{})

		return err
	})
}

// RememberToken returns the token behind "remember me", creating it when needed.
func RememberToken(ctx context.Context, user *User) (string, error) {
	if user.RememberToken != nil && *user.RememberToken != "" {
		return *user.RememberToken, nil
	}

	return cycleRememberToken(ctx, user)
}

// ForgetRememberToken signs out every browser that chose "remember me".
func ForgetRememberToken(ctx context.Context, user *User) error {
	if user.RememberToken == nil || *user.RememberToken == "" {
		return nil
	}
	_, err := cycleRememberToken(ctx, user)

	return err
}

func cycleRememberToken(ctx context.Context, user *User) (string, error) {
	token := str.Random(60)
	_, err := query(ctx).Model(&User{}).Where("id", user.ID).Update("remember_token", token)
	user.RememberToken = &token

	return token, err
}

// RequestPasswordReset returns the token to email to the user.
func RequestPasswordReset(ctx context.Context, email string) (*User, string, error) {
	user, err := FindUser(ctx, "email", email)
	if err != nil {
		return nil, "", err
	}
	if user == nil {
		return nil, "", ErrNoUser
	}

	existing, err := findResetToken(ctx, user)
	if err != nil {
		return nil, "", err
	}
	throttle := time.Duration(facades.Config().GetInt("auth.reset_throttle")) * time.Second
	if existing != nil && time.Since(existing.CreatedAt.Time) < throttle {
		return nil, "", ErrThrottled
	}

	token, err := CreateResetToken(ctx, user)

	return user, token, err
}

// CreateResetToken replaces any earlier token. Only its hash is stored.
func CreateResetToken(ctx context.Context, user *User) (string, error) {
	token := str.Random(64)
	hash, err := HashPassword(token)
	if err != nil {
		return "", err
	}

	return token, facades.Orm().WithContext(ctx).Transaction(func(tx orm.Query) error {
		if _, err := tx.Where("email", user.Email).Delete(&PasswordResetToken{}); err != nil {
			return err
		}

		return tx.Create(&PasswordResetToken{Email: user.Email, Token: hash, CreatedAt: support.Now()})
	})
}

// ResetPassword uses up the token and signs out "remember me" browsers. Whoever
// must replace a password cannot keep the old one.
func ResetPassword(ctx context.Context, email, token, password string) error {
	user, err := FindUser(ctx, "email", email)
	if err != nil {
		return err
	}
	if user == nil {
		return ErrNoUser
	}

	stored, err := findResetToken(ctx, user)
	if err != nil {
		return err
	}
	expire := time.Duration(facades.Config().GetInt("auth.reset_expire")) * time.Minute
	if stored == nil || time.Since(stored.CreatedAt.Time) > expire || !CheckPassword(token, stored.Token) {
		return ErrBadToken
	}
	if user.MustChangePassword && CheckPassword(password, user.Password) {
		return ErrSamePassword
	}

	hash, err := HashPassword(password)
	if err != nil {
		return err
	}

	return facades.Orm().WithContext(ctx).Transaction(func(tx orm.Query) error {
		if _, err := tx.Model(&User{}).Where("id", user.ID).Update(map[string]any{
			"password": hash, "remember_token": str.Random(60), "must_change_password": false,
		}); err != nil {
			return err
		}
		_, err := tx.Where("email", user.Email).Delete(&PasswordResetToken{})

		return err
	})
}

func findResetToken(ctx context.Context, user *User) (*PasswordResetToken, error) {
	var tokens []PasswordResetToken
	if err := query(ctx).Where("email", user.Email).Limit(1).Get(&tokens); err != nil || len(tokens) == 0 {
		return nil, err
	}

	return &tokens[0], nil
}
