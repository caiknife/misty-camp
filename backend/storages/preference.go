package storages

import (
	"sync"
)

type PreferenceStorage struct {
	storage *localStorage
	mutex   sync.Mutex
}
