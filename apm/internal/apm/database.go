package apm

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

type InstalledRecord struct {
	Metadata           Metadata `json:"metadata"`
	CreatedDirectories []string `json:"created_directories,omitempty"`
}

func databaseDir(root string) string        { return filepath.Join(root, "var", "lib", "apm", "installed") }
func databasePath(root, name string) string { return filepath.Join(databaseDir(root), name+".json") }

// apmStateDir walks each state-directory component with Lstat, refusing symlinks.
func apmStateDir(root string, create bool) (string, error) {
	current := root
	for _, part := range []string{"var", "lib", "apm"} {
		current = filepath.Join(current, part)
		st, err := os.Lstat(current)
		if os.IsNotExist(err) {
			if !create {
				return filepath.Join(root, "var", "lib", "apm"), nil
			}
			if err := os.Mkdir(current, 0755); err != nil && !os.IsExist(err) {
				return "", err
			}
			st, err = os.Lstat(current)
		}
		if err != nil {
			return "", err
		}
		if st.Mode()&os.ModeSymlink != 0 || !st.IsDir() {
			return "", fmt.Errorf("unsafe APM state directory: %s", current)
		}
	}
	return current, nil
}

func acquireLock(root string) (func(), error) {
	dir, err := apmStateDir(root, true)
	if err != nil {
		return nil, err
	}
	lock := filepath.Join(dir, "transaction.lock")
	f, err := os.OpenFile(lock, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		if os.IsExist(err) {
			return nil, fmt.Errorf("another APM transaction appears to be running (lock: %s); check for an active process before removing it", lock)
		}
		return nil, err
	}
	_, writeErr := fmt.Fprintf(f, "pid=%d\n", os.Getpid())
	closeErr := f.Close()
	if writeErr != nil {
		_ = os.Remove(lock)
		return nil, writeErr
	}
	if closeErr != nil {
		_ = os.Remove(lock)
		return nil, closeErr
	}
	return func() { _ = os.Remove(lock) }, nil
}

func readInstalled(root string) ([]InstalledRecord, error) {
	state, err := apmStateDir(root, false)
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(state, "installed")
	st, err := os.Lstat(dir)
	if os.IsNotExist(err) {
		return []InstalledRecord{}, nil
	}
	if err != nil {
		return nil, err
	}
	if st.Mode()&os.ModeSymlink != 0 || !st.IsDir() {
		return nil, fmt.Errorf("unsafe APM installed database directory")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var result []InstalledRecord
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		recordPath := filepath.Join(dir, entry.Name())
		st, err := os.Lstat(recordPath)
		if err != nil {
			return nil, err
		}
		if st.Mode()&os.ModeSymlink != 0 || !st.Mode().IsRegular() {
			return nil, fmt.Errorf("unsafe APM database record: %s", entry.Name())
		}
		b, err := os.ReadFile(recordPath)
		if err != nil {
			return nil, err
		}
		var record InstalledRecord
		if err := json.Unmarshal(b, &record); err != nil {
			return nil, fmt.Errorf("invalid installed database record %s: %w", entry.Name(), err)
		}
		if err := validateMetadata(record.Metadata); err != nil {
			return nil, fmt.Errorf("invalid installed package %s: %w", entry.Name(), err)
		}
		if entry.Name() != record.Metadata.Name+".json" {
			return nil, fmt.Errorf("database filename does not match package name: %s", entry.Name())
		}
		knownDirs := map[string]bool{}
		for _, f := range record.Metadata.Files {
			if f.Type == "directory" {
				knownDirs[f.Path] = true
			}
		}
		for _, d := range record.CreatedDirectories {
			if !knownDirs[d] {
				return nil, fmt.Errorf("database record contains unowned created directory %q", d)
			}
		}
		result = append(result, record)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Metadata.Name < result[j].Metadata.Name })
	return result, nil
}

func writeInstalled(root string, record InstalledRecord) error {
	state, err := apmStateDir(root, true)
	if err != nil {
		return err
	}
	dir := filepath.Join(state, "installed")
	if err := os.Mkdir(dir, 0755); err != nil && !os.IsExist(err) {
		return err
	}
	st, err := os.Lstat(dir)
	if err != nil {
		return err
	}
	if st.Mode()&os.ModeSymlink != 0 || !st.IsDir() {
		return fmt.Errorf("unsafe APM installed database directory")
	}
	b, err := json.MarshalIndent(record, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".apm-record-*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	dest := databasePath(root, record.Metadata.Name)
	if err := os.Link(name, dest); err != nil {
		return fmt.Errorf("create installed package record without overwriting: %w", err)
	}
	if err := os.Remove(name); err != nil {
		_ = os.Remove(dest)
		return err
	}
	return nil
}

func List(root string) ([]Metadata, error) {
	r, err := safeRoot(root)
	if err != nil {
		return nil, err
	}
	records, err := readInstalled(r)
	if err != nil {
		return nil, err
	}
	result := make([]Metadata, 0, len(records))
	for _, record := range records {
		result = append(result, record.Metadata)
	}
	return result, nil
}
