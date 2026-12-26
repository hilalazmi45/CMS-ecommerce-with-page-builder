package support

import (
	"context"

	"github.com/goravel/framework/cache"
	contractscache "github.com/goravel/framework/contracts/cache"
	"github.com/goravel/framework/facades"
)

// memoryCache ignores the context: the framework's version stores it in a shared
// field, which every rate-limited request would overwrite at the same time.
type memoryCache struct{ *cache.Memory }

func NewMemoryCache() (contractscache.Driver, error) {
	memory, err := cache.NewMemory(facades.Config())
	return memoryCache{memory}, err
}

func (m memoryCache) WithContext(context.Context) contractscache.Driver { return m }
