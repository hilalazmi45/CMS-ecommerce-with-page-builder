package mail

import (
	"fmt"

	"github.com/goravel/framework/facades"
)

func ResetPassword(to, link string) Message {
	return Message{
		To: to, Subject: "Reset Password Notification", Action: "Reset Password", ActionURL: link,
		Before: []string{"You are receiving this email because we received a password reset request for your account."},
		After: []string{
			fmt.Sprintf("This password reset link will expire in %d minutes.", facades.Config().GetInt("auth.reset_expire")),
			"If you did not request a password reset, no further action is required.",
		},
	}
}

func VerifyEmail(to, link string) Message {
	return Message{
		To: to, Subject: "Verify Email Address", Action: "Verify Email Address", ActionURL: link,
		Before: []string{"Please click the button below to verify your email address."},
		After:  []string{"If you did not create an account, no further action is required."},
	}
}
