// Package idempotency runs a one-shot operation once per client-supplied key,
// so that a retried or double-clicked request never repeats the work.
package idempotency

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"time"

	"github.com/goravel/framework/contracts/database/orm"
	"github.com/goravel/framework/facades"

	"visual-commerce/app/support"
)

const (
	processing = "processing"
	completed  = "completed"
)

// ConflictError is answered with HTTP 409.
type ConflictError struct{ Message string }

func (e *ConflictError) Error() string { return e.Message }

type Record struct {
	ID                 uint64
	Scope              string
	IdempotencyKey     string
	RequestFingerprint string
	Status             string
	Response           support.JSON
	CreatedAt          support.Time
	UpdatedAt          support.Time
}

func (Record) TableName() string { return "idempotency_keys" }

func query(ctx context.Context) orm.Query { return facades.Orm().WithContext(ctx).Query() }

// Remember runs work for a new key and stores its result. The same key and
// payload replays that result. A different payload, or a key still in use,
// returns a ConflictError. Failed work frees the key for another try.
func Remember[T any](ctx context.Context, scope, key string, payload any, work func() (T, error)) (T, error) {
	var none T
	fingerprint, err := Fingerprint(payload)
	if err != nil {
		return none, err
	}

	record := Record{Scope: scope, IdempotencyKey: key, RequestFingerprint: fingerprint, Status: processing}
	if err := query(ctx).Create(&record); err != nil {
		if !support.IsDuplicate(err) {
			return none, err
		}
		return replay[T](ctx, scope, key, fingerprint)
	}

	// The visitor may leave while the work runs; the key must still be settled.
	settle := query(context.WithoutCancel(ctx)).Model(&Record{}).Where("id", record.ID)
	done := false
	defer func() {
		if !done {
			if _, err := settle.Delete(); err != nil {
				facades.Log().Errorf("idempotency key %s/%s was not released: %v", scope, key, err)
			}
		}
	}()

	result, err := work()
	if err != nil {
		return none, err
	}

	// From here on the work is final: never free the key again.
	done = true
	response, err := json.Marshal(result)
	if err != nil {
		return none, err
	}
	_, err = settle.Update(map[string]any{"status": completed, "response": support.JSON(response)})

	return result, err
}

func replay[T any](ctx context.Context, scope, key, fingerprint string) (T, error) {
	var result T
	var records []Record
	err := query(ctx).Where("scope", scope).Where("idempotency_key", key).Limit(1).Get(&records)
	if err != nil {
		return result, err
	}

	switch {
	case len(records) == 0:
		return result, &ConflictError{"Idempotent request could not be resolved; please retry."}
	case subtle.ConstantTimeCompare([]byte(records[0].RequestFingerprint), []byte(fingerprint)) != 1:
		return result, &ConflictError{"Idempotency key reused with a different request payload."}
	case records[0].Status != completed:
		return result, &ConflictError{"A request with this idempotency key is already in progress."}
	}

	return result, records[0].Response.Decode(&result)
}

// Prune deletes the records created before a time and returns how many.
func Prune(ctx context.Context, before time.Time) (int64, error) {
	result, err := query(ctx).Where("created_at < ?", support.NewTime(before)).Delete(&Record{})
	if err != nil {
		return 0, err
	}

	return result.RowsAffected, nil
}

// Fingerprint is a SHA-256 of the payload that does not depend on key order.
func Fingerprint(payload any) (string, error) {
	encoded, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}

	// Decoding into any and encoding again sorts the keys of structs too.
	decoder := json.NewDecoder(bytes.NewReader(encoded))
	decoder.UseNumber()
	var plain any
	if err := decoder.Decode(&plain); err != nil {
		return "", err
	}

	var canonical bytes.Buffer
	encoder := json.NewEncoder(&canonical)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(plain); err != nil {
		return "", err
	}
	sum := sha256.Sum256(bytes.TrimSuffix(canonical.Bytes(), []byte("\n")))

	return hex.EncodeToString(sum[:]), nil
}
