package apm

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// StorePaths defines the directories used for APM configuration, cache, and state.
// In production these default to /etc/apm, /var/cache/apm, and /var/lib/apm;
// tests and development workflows override them via flags or environment variables.
type StorePaths struct {
	ConfigDir string
	CacheDir  string
	StateDir  string
}

func DefaultStorePaths() StorePaths {
	cfg := os.Getenv("APM_CONFIG_DIR")
	if strings.TrimSpace(cfg) == "" {
		cfg = "/etc/apm"
	}
	cache := os.Getenv("APM_CACHE_DIR")
	if strings.TrimSpace(cache) == "" {
		cache = "/var/cache/apm"
	}
	state := os.Getenv("APM_STATE_DIR")
	if strings.TrimSpace(state) == "" {
		state = "/var/lib/apm"
	}
	return StorePaths{
		ConfigDir: filepath.Clean(cfg),
		CacheDir:  filepath.Clean(cache),
		StateDir:  filepath.Clean(state),
	}
}

func (p StorePaths) RepositoriesConfigPath() string {
	return filepath.Join(p.ConfigDir, "repositories.json")
}

func (p StorePaths) TrustedKeysDir() string {
	return filepath.Join(p.ConfigDir, "keys")
}

func (p StorePaths) TrustedKeyPath(repoName string) string {
	return filepath.Join(p.TrustedKeysDir(), repoName+".pub")
}

func (p StorePaths) IndexesDir() string {
	return filepath.Join(p.CacheDir, "indexes")
}

func (p StorePaths) CachedIndexPath(repoName string) string {
	return filepath.Join(p.IndexesDir(), repoName+".json")
}

func (p StorePaths) CachedSigPath(repoName string) string {
	return filepath.Join(p.IndexesDir(), repoName+".json.sig")
}

func (p StorePaths) PackagesDir() string {
	return filepath.Join(p.CacheDir, "packages")
}

func (p StorePaths) TemporaryDir() string {
	return filepath.Join(p.CacheDir, "temporary")
}

func (p StorePaths) StateReposDir() string {
	return filepath.Join(p.StateDir, "repositories")
}

func atomicWriteFile(destPath string, data []byte, mode os.FileMode) error {
	dir := filepath.Dir(destPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".apm-tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	ok := false
	defer func() {
		_ = tmp.Close()
		if !ok {
			_ = os.Remove(tmpName)
		}
	}()
	if err := tmp.Chmod(mode); err != nil {
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		return err
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, destPath); err != nil {
		return fmt.Errorf("atomic rename %s: %w", destPath, err)
	}
	ok = true
	return nil
}
