package storages

import (
	"sync"

	"github.com/caiknife/mp3lister/lib/fjson"

	"github.com/caiknife/misty-camp/backend/types"
)

type PreferenceStorage struct {
	storage *localStorage
	mutex   sync.Mutex
}

func NewPreferenceStorage() *PreferenceStorage {
	storage := NewLocalStorage("pref.json")
	// log.Printf("preferences path: %s\n", storage.ConfPath)
	return &PreferenceStorage{
		storage: storage,
	}
}

func (ps *PreferenceStorage) DefaultPreference() *types.Preference {
	return types.DefaultPreference()
}

func (ps *PreferenceStorage) get() (ret *types.Preference) {
	ret = ps.DefaultPreference()
	load, err := ps.storage.Load()
	if err != nil {
		return ret
	}
	if err = fjson.Unmarshal(load, ret); err != nil {
		ret = ps.DefaultPreference()
		return ret
	}
	return ret
}

func (ps *PreferenceStorage) Get() (ret *types.Preference) {
	ps.mutex.Lock()
	defer ps.mutex.Unlock()
	return ps.get()
}

func (ps *PreferenceStorage) set(pref *types.Preference) error {
	b, err := fjson.MarshalIndent(pref, "", "  ")
	if err != nil {
		return err
	}
	return ps.storage.Store(b)
}

func (ps *PreferenceStorage) Set(pref *types.Preference) error {
	ps.mutex.Lock()
	defer ps.mutex.Unlock()
	return ps.set(pref)
}
