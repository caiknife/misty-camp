package storages

import (
	"encoding/json"
	"errors"
	"sync"

	"github.com/caiknife/misty-camp/backend/types"
)

// PreferenceStorage reads and writes ~/.misty/pref.json. All callers share a
// single instance so the mutex also guards concurrent service calls.
type PreferenceStorage struct {
	storage *localStorage
	mu      sync.RWMutex
}

var (
	sharedPreferenceOnce sync.Once
	sharedPreference     *PreferenceStorage
)

func NewPreferenceStorage() *PreferenceStorage {
	sharedPreferenceOnce.Do(func() {
		sharedPreference = &PreferenceStorage{storage: newLocalStorage("pref.json")}
	})
	return sharedPreference
}

func (ps *PreferenceStorage) DefaultPreference() *types.Preference {
	return types.DefaultPreference()
}

// Get returns a fresh Preference value with defaults applied. A missing,
// unreadable or malformed file falls back to the defaults instead of breaking
// application startup.
func (ps *PreferenceStorage) Get() *types.Preference {
	ps.mu.RLock()
	defer ps.mu.RUnlock()

	data, err := ps.storage.load()
	if err != nil {
		return types.DefaultPreference()
	}
	return decodePreference(data)
}

func decodePreference(data []byte) *types.Preference {
	pref := types.DefaultPreference()
	if err := json.Unmarshal(data, pref); err != nil {
		return types.DefaultPreference()
	}
	pref.Normalize()
	return pref
}

// Set validates and persists a copy of pref. Passing nil is rejected rather
// than panicking inside the Wails binding.
func (ps *PreferenceStorage) Set(pref *types.Preference) error {
	if pref == nil {
		return errors.New("preference is nil")
	}

	normalized := *pref
	normalized.Normalize()

	data, err := json.MarshalIndent(&normalized, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	ps.mu.Lock()
	defer ps.mu.Unlock()
	return ps.storage.store(data)
}
