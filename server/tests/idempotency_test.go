package tests

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/goravel/framework/facades"

	"visual-commerce/app/domain/idempotency"
	"visual-commerce/app/support"
)

type receipt struct {
	Order string `json:"order"`
	Total int64  `json:"total"`
}

func TestWorkRunsOncePerKey(t *testing.T) {
	fresh(t)
	var runs, conflicts atomic.Int32
	place := func() (receipt, error) {
		return idempotency.Remember(t.Context(), "checkout", "key-1", map[string]any{"total": 5}, func() (receipt, error) {
			runs.Add(1)
			time.Sleep(50 * time.Millisecond)
			return receipt{"A1", 5}, nil
		})
	}

	var wait sync.WaitGroup
	for range 10 {
		wait.Go(func() {
			result, err := place()
			var conflict *idempotency.ConflictError
			switch {
			case errors.As(err, &conflict):
				conflicts.Add(1)
			case err != nil || result != receipt{"A1", 5}:
				t.Errorf("got %+v, %v", result, err)
			}
		})
	}
	wait.Wait()

	equal(t, "runs", runs.Load(), 1)
	if conflicts.Load() == 0 {
		t.Fatal("no request met one in progress, so this test proves nothing")
	}
	result, err := place()
	check(t, err)
	equal(t, "replayed result", result, receipt{"A1", 5})
	equal(t, "runs after replaying", runs.Load(), 1)
}

func TestIdempotencyKeyCannotBeReusedForSomethingElse(t *testing.T) {
	fresh(t)
	run := func(scope string, payload any) error {
		_, err := idempotency.Remember(t.Context(), scope, "key", payload, func() (int, error) { return 1, nil })
		return err
	}

	check(t, run("checkout", map[string]any{"total": 5, "email": "a"}))
	check(t, run("checkout", map[string]any{"email": "a", "total": 5}))
	check(t, run("refund", map[string]any{"total": 9}))
	if err := run("checkout", map[string]any{"total": 6, "email": "a"}); err == nil || err.Error() != "Idempotency key reused with a different request payload." {
		t.Fatalf("err = %v", err)
	}
}

func TestFailedWorkMayBeTriedAgain(t *testing.T) {
	fresh(t)
	run := func(work func() (int, error)) (int, error) {
		return idempotency.Remember(t.Context(), "checkout", "key", nil, work)
	}

	if _, err := run(func() (int, error) { return 0, errors.New("card refused") }); err == nil {
		t.Fatal("the error was lost")
	}
	func() {
		defer func() { _ = recover() }()
		_, _ = run(func() (int, error) { panic("bug") })
	}()
	result, err := run(func() (int, error) { return 7, nil })
	check(t, err)
	equal(t, "result", result, 7)
}

func TestFingerprintMatchesLaravel(t *testing.T) {
	fingerprint, err := idempotency.Fingerprint(map[string]any{
		"total": 1500, "email": "ana@example.test", "note": nil, "gift": false,
		"address": map[string]any{"zip": "50000", "city": "Kuala Lumpur / <KL> é", "lines": []string{"b", "a"}},
	})
	check(t, err)
	equal(t, "fingerprint", fingerprint, "fe9d210ef1fdcae656ba043badd563619f5518d8af1a6af81f4f4bc4dc00337c")
}

func TestPruneCommand(t *testing.T) {
	fresh(t)
	for key, age := range map[string]time.Duration{"new": time.Hour, "old": 73 * time.Hour} {
		check(t, facades.Orm().Query().Create(&idempotency.Record{Scope: "checkout", IdempotencyKey: key, RequestFingerprint: "x", Status: "completed"}))
		_, err := facades.Orm().Query().Exec("UPDATE idempotency_keys SET created_at = ? WHERE idempotency_key = ?", support.NewTime(time.Now().Add(-age)), key)
		check(t, err)
	}

	check(t, facades.Artisan().Call("idempotency:prune"))
	equal(t, "keys left", count(t, "idempotency_keys", "1 = 1"), 1)
	check(t, facades.Artisan().Call("idempotency:prune --hours=0"))
	equal(t, "keys left", count(t, "idempotency_keys", "1 = 1"), 0)
}
