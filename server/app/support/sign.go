package support

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"

	"github.com/goravel/framework/facades"
)

// Sign proves that this server wrote the text. A signature made for one purpose
// is not accepted for another.
func Sign(purpose, text string) string {
	key := facades.Config().GetString("app.key")
	if key == "" {
		panic("APP_KEY is not set")
	}
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte(purpose + "\n" + text))

	return hex.EncodeToString(mac.Sum(nil))
}

func IsSigned(purpose, text, signature string) bool {
	return hmac.Equal([]byte(Sign(purpose, text)), []byte(signature))
}
