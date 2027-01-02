package cache

import (
	"context"
	"testing"

	"github.com/stackshy/cloudemu/v2/config"
	"github.com/stackshy/cloudemu/v2/errors"
	"github.com/stackshy/cloudemu/v2/internal/enginetest"
	driver "github.com/stackshy/cloudemu/v2/services/cache/driver"
)

type recordingCacheEngine struct {
	prov, deprov int
	host         string
	port         int
}

func (e *recordingCacheEngine) Provision(_ context.Context, _ config.CacheProvisionRequest) (config.ProvisionResult, error) {
	e.prov++
	return config.ProvisionResult{Host: e.host, Port: e.port}, nil
}
func (e *recordingCacheEngine) Deprovision(_ context.Context, _ string) error { e.deprov++; return nil }

func TestCreateCacheUsesEngine(t *testing.T) {
	eng := &recordingCacheEngine{host: "127.0.0.1", port: 6401}
	m := New(config.NewOptions(config.WithCacheEngine(eng)))
	ctx := context.Background()
	info, err := m.CreateCache(ctx, driver.CacheConfig{Name: "c1", Engine: "redis"})
	if err != nil {
		t.Fatalf("CreateCache: %v", err)
	}
	if info.Endpoint != "127.0.0.1:6401" || eng.prov != 1 {
		t.Fatalf("endpoint=%q prov=%d", info.Endpoint, eng.prov)
	}
	if err := m.DeleteCache(ctx, "c1"); err != nil {
		t.Fatalf("DeleteCache: %v", err)
	}
	if eng.deprov != 1 {
		t.Fatalf("expected 1 deprovision, got %d", eng.deprov)
	}
}

// TestOverlappingCreatesOfOneName starts a second create, whose name differs in
// case alone, while the engine works on the first. Only the first succeeds.
func TestOverlappingCreatesOfOneName(t *testing.T) {
	ctx := context.Background()
	rec := &enginetest.Recorder{}
	m := New(config.NewOptions(config.WithCacheEngine(rec.Cache())))
	second := make(chan error, 1)

	create := func(name string) error {
		_, err := m.CreateCache(ctx, driver.CacheConfig{Name: name})
		return err
	}

	rec.During(t, "cache.Provision", func() error { return create("red1") }, func() error {
		if release := m.engineOps.TryHoldKey("red1"); release != nil {
			release()
			return errors.New(errors.Internal, "the create does not hold its name")
		}

		go func() { second <- create("RED1") }()

		return nil
	})

	if err := <-second; !errors.IsAlreadyExists(err) {
		t.Errorf("second create = %v, want AlreadyExists", err)
	}

	if n := rec.Count("cache.Provision"); n != 1 {
		t.Errorf("the engine started %d servers, want 1", n)
	}
}
