package credentialcache

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/fitbeard/radosgw-assume/internal/config"

	"golang.org/x/sys/unix"
)

func TestStoreSerializesConcurrentRetrieval(t *testing.T) {
	now := time.Date(2030, time.January, 1, 0, 0, 0, 0, time.UTC)
	store := newStore(t.TempDir(), func() time.Time { return now }, refreshWindow(time.Hour))
	key := testKey(t)
	want := testResult(now.Add(time.Hour))
	started := make(chan struct{})
	release := make(chan struct{})
	var retrievals atomic.Int32
	retrieve := func() (*config.AssumeRoleResult, error) {
		if retrievals.Add(1) == 1 {
			close(started)
		}
		<-release
		return want, nil
	}

	const callers = 8
	var waitGroup sync.WaitGroup
	waitGroup.Add(callers)
	errorsChannel := make(chan error, callers)
	for range callers {
		go func() {
			defer waitGroup.Done()
			result, _, err := store.GetOrRetrieve(t.Context(), key, retrieve)
			if err == nil && result.AccessKeyID != want.AccessKeyID {
				err = errors.New("unexpected cached result")
			}
			errorsChannel <- err
		}()
	}
	<-started
	close(release)
	waitGroup.Wait()
	close(errorsChannel)

	for err := range errorsChannel {
		if err != nil {
			t.Errorf("GetOrRetrieve() error = %v", err)
		}
	}
	if retrievals.Load() != 1 {
		t.Errorf("retrievals = %d, want 1", retrievals.Load())
	}
}

func TestStoreHonorsContextCancellationWhileWaitingForKeyLock(t *testing.T) {
	now := time.Date(2030, time.January, 1, 0, 0, 0, 0, time.UTC)
	store := newStore(t.TempDir(), func() time.Time { return now }, refreshWindow(time.Hour))
	key := testKey(t)

	cacheLock, err := store.lockCache(unix.LOCK_SH)
	if err != nil {
		t.Fatalf("acquire shared cache lock: %v", err)
	}
	defer unlockFile(cacheLock)

	heldLock, err := store.lock(t.Context(), key)
	if err != nil {
		t.Fatalf("acquire per-key lock: %v", err)
	}
	defer unlockFile(heldLock)

	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() {
		_, _, err := store.GetOrRetrieve(ctx, key, func() (*config.AssumeRoleResult, error) {
			t.Error("retrieve callback must not run after cancellation")
			return nil, nil
		})
		done <- err
	}()

	time.Sleep(20 * time.Millisecond)
	cancel()

	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("GetOrRetrieve() error = %v, want context.Canceled", err)
		}
	case <-time.After(time.Second):
		t.Fatal("GetOrRetrieve() did not cancel while waiting for per-key lock")
	}
}

func TestStoreHonorsContextCancellationWhileWaitingForCacheLock(t *testing.T) {
	now := time.Date(2030, time.January, 1, 0, 0, 0, 0, time.UTC)
	store := newStore(t.TempDir(), func() time.Time { return now }, refreshWindow(time.Hour))
	key := testKey(t)

	heldLock, err := store.lockCache(unix.LOCK_EX)
	if err != nil {
		t.Fatalf("acquire exclusive cache lock: %v", err)
	}
	defer unlockFile(heldLock)

	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() {
		_, _, err := store.GetOrRetrieve(ctx, key, func() (*config.AssumeRoleResult, error) {
			t.Error("retrieve callback must not run after cancellation")
			return nil, nil
		})
		done <- err
	}()

	time.Sleep(20 * time.Millisecond)
	cancel()

	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("GetOrRetrieve() error = %v, want context.Canceled", err)
		}
	case <-time.After(time.Second):
		t.Fatal("GetOrRetrieve() did not cancel while waiting for cache management lock")
	}
}
