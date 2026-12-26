package identity

import (
	"strings"
	"sync"

	"github.com/goravel/framework/facades"
)

// maxPasswordBytes is where bcrypt stops reading. PHP ignores the rest; Go
// returns an error instead.
const maxPasswordBytes = 72

// HashPassword writes the $2y$ prefix, the only one Laravel accepts.
func HashPassword(password string) (string, error) {
	hash, err := facades.Hash().Make(password[:min(len(password), maxPasswordBytes)])

	return strings.Replace(hash, "$2a$", "$2y$", 1), err
}

func CheckPassword(password, hash string) bool {
	return facades.Hash().Check(password[:min(len(password), maxPasswordBytes)], hash)
}

var unusedHash = sync.OnceValue(func() string {
	hash, err := HashPassword("no account has this password")
	if err != nil {
		panic(err)
	}

	return hash
})

// CheckNoPassword takes as long as CheckPassword, so that the response time
// does not tell which emails have an account.
func CheckNoPassword(password string) { CheckPassword(password, unusedHash()) }
