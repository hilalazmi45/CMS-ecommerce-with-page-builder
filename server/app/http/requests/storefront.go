package requests

import (
	"encoding/json"

	contractshttp "github.com/goravel/framework/contracts/http"

	"visual-commerce/app/support"
)

type FormSubmission struct {
	Key    string
	Fields support.JSON
	// IsRobot is set when the field that people cannot see was filled in.
	IsRobot bool
}

func NewFormSubmission(ctx contractshttp.Context) (FormSubmission, error) {
	var form struct {
		Key    string `form:"form_key"`
		Fields any    `form:"fields"`
		Hidden string `form:"_hp"`
	}
	if err := validate(ctx, map[string]string{
		"form_key": "required|string|max:100|alpha_dash",
		"fields":   "required|array|min:1|max:30",
		"fields.*": "present|nullable|string|max:2000",
		"_hp":      "nullable|string|max:255",
	}, &form); err != nil {
		return FormSubmission{}, err
	}
	fields, err := json.Marshal(form.Fields)

	return FormSubmission{Key: form.Key, Fields: fields, IsRobot: form.Hidden != ""}, err
}
