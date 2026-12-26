package requests

import (
	"strconv"

	contractshttp "github.com/goravel/framework/contracts/http"
)

const (
	nameRule = "required|string|max:255"
	// minPassword is Laravel's Password::defaults().
	minPassword = "string|min:8"
)

type LoginInput struct {
	Email    string `form:"email"`
	Password string `form:"password"`
	Remember bool   `form:"-"`
}

func Login(ctx contractshttp.Context) (LoginInput, error) {
	input := LoginInput{Remember: ctx.Request().InputBool("remember")}

	return input, validate(ctx, map[string]string{
		"email":    "required|string|email",
		"password": "required|string",
	}, &input)
}

type RegisterInput struct {
	Name     string `form:"name"`
	Email    string `form:"email"`
	Password string `form:"password"`
}

func Register(ctx contractshttp.Context) (input RegisterInput, err error) {
	err = validate(ctx, map[string]string{
		"name":     nameRule,
		"email":    "required|string|lowercase|email|max:255|unique:users,email",
		"password": "required|confirmed|" + minPassword,
	}, &input)

	return input, err
}

func ForgotPassword(ctx contractshttp.Context) (email string, err error) {
	var input struct {
		Email string `form:"email"`
	}
	err = validate(ctx, map[string]string{"email": "required|email"}, &input)

	return input.Email, err
}

type ResetPasswordInput struct {
	Token    string `form:"token"`
	Email    string `form:"email"`
	Password string `form:"password"`
}

func ResetPassword(ctx contractshttp.Context) (input ResetPasswordInput, err error) {
	err = validate(ctx, map[string]string{
		"token":    "required",
		"email":    "required|email",
		"password": "required|confirmed|" + minPassword,
	}, &input)

	return input, err
}

func ChangePassword(ctx contractshttp.Context) (password string, err error) {
	var input struct {
		Password string `form:"password"`
	}
	err = validate(ctx, map[string]string{
		"current_password": "required|current_password",
		"password":         "required|" + minPassword + "|confirmed",
	}, &input)

	return input.Password, err
}

type ProfileInput struct {
	Name  string `form:"name"`
	Email string `form:"email"`
}

func Profile(ctx contractshttp.Context, userID uint64) (input ProfileInput, err error) {
	err = validate(ctx, map[string]string{
		"name":  nameRule,
		"email": "required|string|lowercase|email|max:255|" + uniqueExcept("users", "email", userID),
	}, &input)

	return input, err
}

func DeleteAccount(ctx contractshttp.Context) error {
	return validate(ctx, map[string]string{"password": "required|current_password"}, &struct{}{})
}

// uniqueExcept lets a record keep its own value.
func uniqueExcept(table, column string, id uint64) string {
	return "unique:" + table + "," + column + ",id," + strconv.FormatUint(id, 10)
}
