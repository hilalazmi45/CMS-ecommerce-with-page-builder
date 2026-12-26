// Package console holds the application's artisan commands.
package console

import (
	"fmt"
	"time"

	contractsconsole "github.com/goravel/framework/contracts/console"
	"github.com/goravel/framework/contracts/console/command"

	"visual-commerce/app/domain/idempotency"
)

func Commands() []contractsconsole.Command {
	return []contractsconsole.Command{&pruneIdempotencyKeys{}}
}

type pruneIdempotencyKeys struct{}

func (*pruneIdempotencyKeys) Signature() string { return "idempotency:prune" }

func (*pruneIdempotencyKeys) Description() string {
	return "Delete expired idempotency keys so the table does not grow unbounded."
}

func (*pruneIdempotencyKeys) Extend() command.Extend {
	return command.Extend{Flags: []command.Flag{
		&command.IntFlag{Name: "hours", Value: 72, Usage: "Delete keys older than this many hours"},
	}}
}

func (*pruneIdempotencyKeys) Handle(ctx contractsconsole.Context) error {
	hours := ctx.OptionInt("hours")
	deleted, err := idempotency.Prune(ctx, time.Now().Add(-time.Duration(hours)*time.Hour))
	if err != nil {
		return err
	}
	ctx.Info(fmt.Sprintf("Pruned %d idempotency key(s) older than %dh.", deleted, hours))

	return nil
}
