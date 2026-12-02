package credentialcache

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

// EntrySummary describes non-secret metadata for a single cached credential entry.
type EntrySummary struct {
	ProfileName string
	EndpointURL string
	Expiration  time.Time
	Remaining   time.Duration
	Expired     bool
}

// Summary describes credential cache contents without exposing credentials or
// configuration-derived cache keys.
type Summary struct {
	Directory string
	Valid     int
	Expired   int
	Invalid   int
	Entries   []EntrySummary
}

// Total returns the number of credential data entries in the cache.
func (summary Summary) Total() int {
	return summary.Valid + summary.Expired + summary.Invalid
}

// ClearResult describes a completed credential cache cleanup.
type ClearResult struct {
	Directory string
	Removed   int
}

// Inspect returns a non-secret summary of the default credential cache.
func Inspect() (Summary, error) {
	directory, err := defaultDirectory()
	if err != nil {
		return Summary{}, err
	}
	return newStore(directory, time.Now, 0).inspect()
}

// Clear removes all cached temporary credentials and orphaned temporary files.
func Clear() (ClearResult, error) {
	directory, err := defaultDirectory()
	if err != nil {
		return ClearResult{}, err
	}
	return newStore(directory, time.Now, 0).clear()
}

// ClearProfile removes cached temporary credentials belonging to profileName.
func ClearProfile(profileName string) (ClearResult, error) {
	if profileName == "" {
		return ClearResult{}, fmt.Errorf("profile name cannot be empty")
	}
	directory, err := defaultDirectory()
	if err != nil {
		return ClearResult{}, err
	}
	return newStore(directory, time.Now, 0).clearProfile(profileName)
}

func (store *Store) inspect() (Summary, error) {
	summary := Summary{Directory: store.directory}
	exists, err := store.directoryExists()
	if err != nil || !exists {
		return summary, err
	}

	cacheLock, err := store.lockCacheReadOnly()
	if err != nil {
		return Summary{}, err
	}
	if cacheLock != nil {
		defer unlockFile(cacheLock)
	}

	entries, err := os.ReadDir(store.directory)
	if err != nil {
		return Summary{}, fmt.Errorf("read credential cache directory: %w", err)
	}
	now := store.now()
	for _, entry := range entries {
		if entry.IsDir() || !isCredentialDataFile(entry.Name()) {
			continue
		}
		state, metadata := store.inspectEntry(entry, now)
		switch state {
		case entryValid:
			summary.Valid++
			summary.Entries = append(summary.Entries, metadata)
		case entryExpired:
			summary.Expired++
			summary.Entries = append(summary.Entries, metadata)
		case entryInvalid:
			summary.Invalid++
		}
	}
	slices.SortFunc(summary.Entries, compareEntrySummaries)
	return summary, nil
}

func compareEntrySummaries(a, b EntrySummary) int {
	if a.Expired != b.Expired {
		if !a.Expired {
			return -1
		}
		return 1
	}
	if diff := cmp.Compare(a.ProfileName, b.ProfileName); diff != 0 {
		return diff
	}
	if diff := a.Expiration.Compare(b.Expiration); diff != 0 {
		return diff
	}
	return cmp.Compare(a.EndpointURL, b.EndpointURL)
}

func (store *Store) clear() (ClearResult, error) {
	result := ClearResult{Directory: store.directory}
	exists, err := store.directoryExists()
	if err != nil || !exists {
		return result, err
	}

	cacheLock, err := store.lockCache(unix.LOCK_EX)
	if err != nil {
		return ClearResult{}, err
	}
	defer unlockFile(cacheLock)

	entries, err := os.ReadDir(store.directory)
	if err != nil {
		return ClearResult{}, fmt.Errorf("read credential cache directory: %w", err)
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if isCredentialDataFile(name) {
			if err := os.Remove(filepath.Join(store.directory, name)); err != nil && !errors.Is(err, os.ErrNotExist) {
				return ClearResult{}, fmt.Errorf("remove credential cache entry: %w", err)
			}
			result.Removed++
			continue
		}
		if isPerKeyLockFile(name) {
			if err := os.Remove(filepath.Join(store.directory, name)); err != nil && !errors.Is(err, os.ErrNotExist) {
				return ClearResult{}, fmt.Errorf("remove credential cache lock: %w", err)
			}
		}
	}
	return result, nil
}

func (store *Store) clearProfile(profileName string) (ClearResult, error) {
	if profileName == "" {
		return ClearResult{}, fmt.Errorf("profile name cannot be empty")
	}
	result := ClearResult{Directory: store.directory}
	exists, err := store.directoryExists()
	if err != nil || !exists {
		return result, err
	}

	cacheLock, err := store.lockCache(unix.LOCK_EX)
	if err != nil {
		return ClearResult{}, err
	}
	defer unlockFile(cacheLock)

	entries, err := os.ReadDir(store.directory)
	if err != nil {
		return ClearResult{}, fmt.Errorf("read credential cache directory: %w", err)
	}
	for _, entry := range entries {
		if entry.IsDir() || entry.Type()&os.ModeSymlink != 0 {
			continue
		}
		key, found := strings.CutSuffix(entry.Name(), ".json")
		if !found || validateKey(key) != nil {
			continue
		}
		info, err := entry.Info()
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		encoded, err := os.ReadFile(filepath.Join(store.directory, entry.Name()))
		if err != nil {
			continue
		}
		var record cacheRecord
		if err := json.Unmarshal(encoded, &record); err != nil || record.Version != cacheVersion {
			continue
		}
		if record.Credentials.ProfileName != profileName {
			continue
		}

		if err := os.Remove(filepath.Join(store.directory, entry.Name())); err != nil && !errors.Is(err, os.ErrNotExist) {
			return ClearResult{}, fmt.Errorf("remove credential cache entry: %w", err)
		}
		result.Removed++

		lockPath := filepath.Join(store.directory, key+".lock")
		if err := os.Remove(lockPath); err != nil && !errors.Is(err, os.ErrNotExist) {
			return ClearResult{}, fmt.Errorf("remove credential cache lock: %w", err)
		}
	}
	return result, nil
}

func (store *Store) prune() error {
	cacheLock, err := store.lockCache(unix.LOCK_EX | unix.LOCK_NB)
	if errors.Is(err, unix.EWOULDBLOCK) || errors.Is(err, unix.EAGAIN) {
		// Another cache operation is active. Cleanup is opportunistic and the
		// accessed key is still validated under its own lock below.
		return nil
	}
	if err != nil {
		return err
	}
	defer unlockFile(cacheLock)

	entries, err := os.ReadDir(store.directory)
	if err != nil {
		return fmt.Errorf("read credential cache directory: %w", err)
	}
	validKeys := make(map[string]struct{})
	var perKeyLocks []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if isPerKeyLockFile(name) {
			perKeyLocks = append(perKeyLocks, name)
			continue
		}
		if !isCredentialDataFile(name) {
			continue
		}
		state := store.entryState(entry)
		if state == entryValid {
			if key, found := strings.CutSuffix(name, ".json"); found {
				validKeys[key] = struct{}{}
			}
			continue
		}
		if err := os.Remove(filepath.Join(store.directory, name)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("remove stale credential cache entry: %w", err)
		}
	}
	for _, lockName := range perKeyLocks {
		key, _ := strings.CutSuffix(lockName, ".lock")
		if _, active := validKeys[key]; active {
			continue
		}
		if err := os.Remove(filepath.Join(store.directory, lockName)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("remove orphaned credential cache lock: %w", err)
		}
	}
	return nil
}

func (store *Store) directoryExists() (bool, error) {
	info, err := os.Lstat(store.directory)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("inspect credential cache directory: %w", err)
	}
	if !info.IsDir() {
		return false, fmt.Errorf("credential cache path is not a directory")
	}
	return true, nil
}

type cacheEntryState int

const (
	entryInvalid cacheEntryState = iota
	entryExpired
	entryValid
)

func (store *Store) entryState(entry os.DirEntry) cacheEntryState {
	state, _ := store.inspectEntry(entry, store.now())
	return state
}

func (store *Store) inspectEntry(entry os.DirEntry, now time.Time) (cacheEntryState, EntrySummary) {
	if entry.Type()&os.ModeSymlink != 0 || isTemporaryCacheFile(entry.Name()) {
		return entryInvalid, EntrySummary{}
	}
	key, found := strings.CutSuffix(entry.Name(), ".json")
	if !found || validateKey(key) != nil {
		return entryInvalid, EntrySummary{}
	}
	info, err := entry.Info()
	if err != nil || !info.Mode().IsRegular() {
		return entryInvalid, EntrySummary{}
	}

	encoded, err := os.ReadFile(filepath.Join(store.directory, entry.Name()))
	if err != nil {
		return entryInvalid, EntrySummary{}
	}
	var record cacheRecord
	if err := json.Unmarshal(encoded, &record); err != nil || record.Version != cacheVersion {
		return entryInvalid, EntrySummary{}
	}
	expiration, valid := credentialExpiration(&record.Credentials)
	if !valid {
		return entryInvalid, EntrySummary{}
	}

	metadata := EntrySummary{
		ProfileName: record.Credentials.ProfileName,
		EndpointURL: record.Credentials.EndpointURL,
		Expiration:  expiration.UTC(),
	}
	if !expiration.After(now) {
		metadata.Expired = true
		return entryExpired, metadata
	}
	metadata.Remaining = expiration.Sub(now)
	return entryValid, metadata
}

func isCredentialDataFile(name string) bool {
	if isTemporaryCacheFile(name) {
		return true
	}
	return strings.HasSuffix(name, ".json")
}

func isTemporaryCacheFile(name string) bool {
	return strings.HasPrefix(name, ".credentials-") && strings.HasSuffix(name, ".tmp")
}

func isPerKeyLockFile(name string) bool {
	key, found := strings.CutSuffix(name, ".lock")
	return found && validateKey(key) == nil
}
