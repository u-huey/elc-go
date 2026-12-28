package main

import (
	"context"
	"fmt"
	"slices"

	"github.com/u-huey/elc-go/internal/platform/watermark"
)

const (
	publicPrefix   = "projects/"
	originalPrefix = "originals/"
)

type bucket interface {
	List(ctx context.Context, prefix string) ([]string, error)
	Get(ctx context.Context, key string) (data []byte, contentType string, found bool, err error)
	Put(ctx context.Context, key, contentType string, data []byte) error
}

func apply(ctx context.Context, public, private bucket, write bool, logf func(string, ...any)) error {
	keys, err := public.List(ctx, publicPrefix)
	if err != nil {
		return err
	}
	for i, key := range keys {
		data, contentType, saved, err := private.Get(ctx, originalPrefix+key)
		if err != nil {
			return fmt.Errorf("%s: read original: %w", key, err)
		}
		if !saved {
			var found bool
			if data, contentType, found, err = public.Get(ctx, key); err != nil || !found {
				return fmt.Errorf("%s: read public object: found=%t %w", key, found, err)
			}
		}
		stamped, err := watermark.Stamp(data)
		if err != nil {
			return fmt.Errorf("%s: %w", key, err)
		}
		logf("%d/%d %s %d -> %d bytes, original saved before: %t", i+1, len(keys), key, len(data), len(stamped), saved)
		if !write {
			continue
		}
		if !saved {
			if err := private.Put(ctx, originalPrefix+key, contentType, data); err != nil {
				return fmt.Errorf("%s: save original: %w", key, err)
			}
		}
		if err := public.Put(ctx, key, contentType, stamped); err != nil {
			return fmt.Errorf("%s: publish: %w", key, err)
		}
	}
	return nil
}

func restore(ctx context.Context, public, private bucket, write bool, logf func(string, ...any)) error {
	saved, err := private.List(ctx, originalPrefix+publicPrefix)
	if err != nil {
		return err
	}
	published, err := public.List(ctx, publicPrefix)
	if err != nil {
		return err
	}
	for i, savedKey := range saved {
		key := savedKey[len(originalPrefix):]
		if !slices.Contains(published, key) {
			logf("%d/%d %s skipped: no longer public", i+1, len(saved), key)
			continue
		}
		data, contentType, found, err := private.Get(ctx, savedKey)
		if err != nil || !found {
			return fmt.Errorf("%s: read original: found=%t %w", key, found, err)
		}
		logf("%d/%d %s %d bytes", i+1, len(saved), key, len(data))
		if !write {
			continue
		}
		if err := public.Put(ctx, key, contentType, data); err != nil {
			return fmt.Errorf("%s: restore: %w", key, err)
		}
	}
	return nil
}
