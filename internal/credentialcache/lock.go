package credentialcache

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/sys/unix"
)

const (
	cacheLockName            = ".cache.lock"
	initialLockRetryInterval = 5 * time.Millisecond
	maxLockRetryInterval     = 50 * time.Millisecond
)

func (store *Store) lockCache(mode int) (*os.File, error) {
	return store.lockCacheContext(context.Background(), mode)
}

func (store *Store) lockCacheContext(ctx context.Context, mode int) (*os.File, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	lockPath := filepath.Join(store.directory, cacheLockName)
	lockFile, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open credential cache management lock: %w", err)
	}
	if err := os.Chmod(lockPath, 0o600); err != nil {
		_ = lockFile.Close()
		return nil, fmt.Errorf("secure credential cache management lock: %w", err)
	}
	if err := flockWithContext(ctx, int(lockFile.Fd()), mode); err != nil {
		_ = lockFile.Close()
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return nil, err
		}
		return nil, fmt.Errorf("lock credential cache: %w", err)
	}
	return lockFile, nil
}

func (store *Store) lockCacheReadOnly() (*os.File, error) {
	lockPath := filepath.Join(store.directory, cacheLockName)
	lockFile, err := os.Open(lockPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("open credential cache management lock: %w", err)
	}
	if err := unix.Flock(int(lockFile.Fd()), unix.LOCK_SH); err != nil {
		_ = lockFile.Close()
		return nil, fmt.Errorf("lock credential cache: %w", err)
	}
	return lockFile, nil
}

func unlockFile(file *os.File) {
	_ = unix.Flock(int(file.Fd()), unix.LOCK_UN)
	_ = file.Close()
}

func (store *Store) lock(ctx context.Context, key string) (*os.File, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	lockPath := filepath.Join(store.directory, key+".lock")
	lockFile, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open credential cache lock: %w", err)
	}
	if err := os.Chmod(lockPath, 0o600); err != nil {
		_ = lockFile.Close()
		return nil, fmt.Errorf("secure credential cache lock: %w", err)
	}
	if err := flockWithContext(ctx, int(lockFile.Fd()), unix.LOCK_EX); err != nil {
		_ = lockFile.Close()
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return nil, err
		}
		return nil, fmt.Errorf("lock credential cache: %w", err)
	}
	return lockFile, nil
}

func flockWithContext(ctx context.Context, fd, mode int) error {
	if mode&unix.LOCK_NB != 0 {
		return unix.Flock(fd, mode)
	}

	retryInterval := initialLockRetryInterval
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		err := unix.Flock(fd, mode|unix.LOCK_NB)
		if err == nil {
			return nil
		}
		if errors.Is(err, unix.EINTR) {
			continue
		}
		if !errors.Is(err, unix.EWOULDBLOCK) && !errors.Is(err, unix.EAGAIN) {
			return err
		}

		timer := time.NewTimer(retryInterval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
		retryInterval = min(retryInterval*2, maxLockRetryInterval)
	}
}
