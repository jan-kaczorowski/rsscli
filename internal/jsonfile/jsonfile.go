package jsonfile

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
)

var writeMu sync.Mutex

type CorruptError struct {
	Path       string
	BackupPath string
	Err        error
}

func (err *CorruptError) Error() string {
	if err.BackupPath != "" {
		return fmt.Sprintf("%s is corrupt (backup: %s): %v", err.Path, err.BackupPath, err.Err)
	}
	return fmt.Sprintf("%s is corrupt (backup failed): %v", err.Path, err.Err)
}

func (err *CorruptError) Unwrap() error {
	return err.Err
}

func Read(path string, destination any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, destination); err != nil {
		return BackupCorrupt(path, err)
	}
	return nil
}

func BackupCorrupt(path string, cause error) error {
	backupPath := path + ".corrupt"
	input, err := os.Open(path)
	if err != nil {
		return &CorruptError{Path: path, Err: errors.Join(cause, err)}
	}
	defer input.Close()
	output, err := os.OpenFile(backupPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, os.ErrExist) {
		return &CorruptError{Path: path, BackupPath: backupPath, Err: cause}
	}
	if err != nil {
		return &CorruptError{Path: path, Err: errors.Join(cause, err)}
	}
	_, copyErr := io.Copy(output, input)
	syncErr := output.Sync()
	closeErr := output.Close()
	if err := errors.Join(copyErr, syncErr, closeErr); err != nil {
		removeErr := os.Remove(backupPath)
		return &CorruptError{Path: path, Err: errors.Join(cause, err, removeErr)}
	}
	return &CorruptError{Path: path, BackupPath: backupPath, Err: cause}
}

func Write(path string, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return WriteFile(path, data)
}

func WriteIndented(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return WriteFile(path, append(data, '\n'))
}

func WriteFile(path string, data []byte) error {
	writeMu.Lock()
	defer writeMu.Unlock()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	temporary, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)
	if err := temporary.Chmod(0o600); err != nil {
		temporary.Close()
		return err
	}
	if _, err := temporary.Write(data); err != nil {
		temporary.Close()
		return err
	}
	if err := temporary.Sync(); err != nil {
		temporary.Close()
		return err
	}
	if err := temporary.Close(); err != nil {
		return err
	}
	if err := os.Rename(temporaryPath, path); err != nil {
		return err
	}
	directory, err := os.Open(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer directory.Close()
	return directory.Sync()
}
