package storages

import (
	"os"
	"path"
	"path/filepath"

	"github.com/duke-git/lancet/v2/fileutil"
)

type localStorage struct {
	ConfPath string
}

func NewLocalStorage(fileName string) *localStorage {
	dir, _ := os.UserHomeDir()
	return &localStorage{ConfPath: filepath.Join(dir, ".misty", fileName)}
}

func (l *localStorage) Load() ([]byte, error) {
	file, err := os.ReadFile(l.ConfPath)
	if err != nil {
		return nil, err
	}
	return file, nil
}

func (l *localStorage) Store(data []byte) error {
	dir := path.Dir(l.ConfPath)
	if err := ensureDirExists(dir); err != nil {
		return err
	}
	if !fileutil.IsExist(l.ConfPath) {
		fileutil.CreateFile(l.ConfPath)
	}
	if err := os.WriteFile(l.ConfPath, data, 0777); err != nil {
		return err
	}
	return nil
}

func ensureDirExists(path string) error {
	exist := fileutil.IsExist(path)
	if !exist {
		err := fileutil.CreateDir(path)
		if err != nil {
			return err
		}
	}
	return nil
}
