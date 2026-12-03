package apm

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	RepoIndexSchemaVersion = 1
	DefaultRepoTTL         = 7 * 24 * time.Hour
)

type RepoPackage struct {
	Name         string   `json:"name"`
	Version      string   `json:"version"`
	Release      string   `json:"release"`
	Architecture string   `json:"architecture"`
	Description  string   `json:"description"`
	License      string   `json:"license"`
	Dependencies []string `json:"dependencies,omitempty"`
	RelativePath string   `json:"relative_path"`
	Size         int64    `json:"size"`
	SHA256       string   `json:"sha256"`
}

type RepositoryIndex struct {
	SchemaVersion int           `json:"schema_version"`
	Name          string        `json:"name"`
	BaseURL       string        `json:"base_url,omitempty"`
	GeneratedAt   string        `json:"generated_at"`
	ExpiresAt     string        `json:"expires_at"`
	Packages      []RepoPackage `json:"packages"`
}

func safeRepoRelativePath(rel string) error {
	if rel == "" || strings.HasPrefix(rel, "/") || strings.ContainsRune(rel, '\x00') || strings.Contains(rel, "\\") {
		return fmt.Errorf("repository path must be a non-empty relative POSIX path: %q", rel)
	}
	clean := path.Clean(rel)
	if clean != rel || clean == "." || clean == ".." || strings.HasPrefix(clean, "../") {
		return fmt.Errorf("unsafe repository relative path: %q", rel)
	}
	if !strings.HasSuffix(clean, ".apkg") {
		return fmt.Errorf("repository package path must end in .apkg: %q", rel)
	}
	return nil
}

// GenerateRepoIndex scans repoDir for .apkg archives, verifies every archive,
// computes file sizes and SHA-256 hashes, checks for duplicates, and writes
// a deterministic repository.json atomically.
func GenerateRepoIndex(repoDir, repoName, baseURL string, ttl time.Duration) (RepositoryIndex, error) {
	if err := validateName(repoName); err != nil {
		return RepositoryIndex{}, fmt.Errorf("invalid repository name: %w", err)
	}
	if ttl <= 0 {
		ttl = DefaultRepoTTL
	}
	absDir, err := filepath.Abs(repoDir)
	if err != nil {
		return RepositoryIndex{}, err
	}
	st, err := os.Stat(absDir)
	if err != nil || !st.IsDir() {
		return RepositoryIndex{}, fmt.Errorf("repository directory does not exist: %s", repoDir)
	}

	var pkgs []RepoPackage
	seenPkgArch := make(map[string]string)

	err = filepath.WalkDir(absDir, func(full string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() || !strings.HasSuffix(d.Name(), ".apkg") {
			return nil
		}
		info, err := os.Lstat(full)
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			return fmt.Errorf("unsafe non-regular package file in repository: %s", full)
		}

		meta, err := Verify(full)
		if err != nil {
			return fmt.Errorf("package %s failed verification: %w", full, err)
		}
		rel, err := filepath.Rel(absDir, full)
		if err != nil {
			return err
		}
		relSlash := filepath.ToSlash(rel)
		if err := safeRepoRelativePath(relSlash); err != nil {
			return err
		}

		key := meta.Name + ":" + meta.Architecture
		if prev, dup := seenPkgArch[key]; dup {
			return fmt.Errorf("duplicate package %s (%s): %s and %s", meta.Name, meta.Architecture, prev, relSlash)
		}
		seenPkgArch[key] = relSlash

		sum, err := hashFile(full)
		if err != nil {
			return err
		}

		pkgs = append(pkgs, RepoPackage{
			Name:         meta.Name,
			Version:      meta.Version,
			Release:      meta.Release,
			Architecture: meta.Architecture,
			Description:  meta.Description,
			License:      meta.License,
			Dependencies: meta.Dependencies,
			RelativePath: relSlash,
			Size:         info.Size(),
			SHA256:       sum,
		})
		return nil
	})
	if err != nil {
		return RepositoryIndex{}, err
	}

	sort.Slice(pkgs, func(i, j int) bool {
		if pkgs[i].Name != pkgs[j].Name {
			return pkgs[i].Name < pkgs[j].Name
		}
		if pkgs[i].Architecture != pkgs[j].Architecture {
			return pkgs[i].Architecture < pkgs[j].Architecture
		}
		if pkgs[i].Version != pkgs[j].Version {
			return pkgs[i].Version < pkgs[j].Version
		}
		if pkgs[i].Release != pkgs[j].Release {
			return pkgs[i].Release < pkgs[j].Release
		}
		return pkgs[i].RelativePath < pkgs[j].RelativePath
	})

	now := time.Now().UTC().Truncate(time.Second)
	idx := RepositoryIndex{
		SchemaVersion: RepoIndexSchemaVersion,
		Name:          repoName,
		BaseURL:       strings.TrimRight(baseURL, "/"),
		GeneratedAt:   now.Format(time.RFC3339),
		ExpiresAt:     now.Add(ttl).Format(time.RFC3339),
		Packages:      pkgs,
	}

	b, err := json.MarshalIndent(idx, "", "  ")
	if err != nil {
		return RepositoryIndex{}, err
	}
	if err := atomicWriteFile(filepath.Join(absDir, "repository.json"), append(b, '\n'), 0644); err != nil {
		return RepositoryIndex{}, err
	}
	return idx, nil
}

func ValidateRepoIndex(idx RepositoryIndex, now time.Time) error {
	if idx.SchemaVersion != RepoIndexSchemaVersion {
		return fmt.Errorf("unsupported repository index schema version %d", idx.SchemaVersion)
	}
	if err := validateName(idx.Name); err != nil {
		return fmt.Errorf("invalid repository name in index: %w", err)
	}
	genAt, err := time.Parse(time.RFC3339, idx.GeneratedAt)
	if err != nil {
		return fmt.Errorf("invalid generated_at timestamp: %w", err)
	}
	expAt, err := time.Parse(time.RFC3339, idx.ExpiresAt)
	if err != nil {
		return fmt.Errorf("invalid expires_at timestamp: %w", err)
	}
	if !expAt.After(genAt) {
		return fmt.Errorf("repository index expires_at must be after generated_at")
	}
	if now.After(expAt) {
		return fmt.Errorf("repository index %q has expired (expired at %s)", idx.Name, idx.ExpiresAt)
	}
	if genAt.After(now.Add(1 * time.Hour)) {
		return fmt.Errorf("repository index %q generated_at is too far in the future (%s)", idx.Name, idx.GeneratedAt)
	}

	seen := make(map[string]bool, len(idx.Packages))
	for _, p := range idx.Packages {
		if err := validateName(p.Name); err != nil {
			return fmt.Errorf("invalid package name in index: %w", err)
		}
		if strings.TrimSpace(p.Version) == "" || strings.TrimSpace(p.Release) == "" {
			return fmt.Errorf("package %s has empty version or release", p.Name)
		}
		if p.Architecture != "x86_64" && p.Architecture != "noarch" {
			return fmt.Errorf("package %s has unsupported architecture %q", p.Name, p.Architecture)
		}
		if err := safeRepoRelativePath(p.RelativePath); err != nil {
			return fmt.Errorf("package %s: %w", p.Name, err)
		}
		if p.Size <= 0 || len(p.SHA256) != 64 {
			return fmt.Errorf("package %s has invalid size or sha256", p.Name)
		}
		for _, dep := range p.Dependencies {
			if err := validateName(dep); err != nil {
				return fmt.Errorf("package %s has invalid dependency %q: %w", p.Name, dep, err)
			}
		}
		k := p.Name + ":" + p.Architecture
		if seen[k] {
			return fmt.Errorf("duplicate package entry in index: %s (%s)", p.Name, p.Architecture)
		}
		seen[k] = true
	}
	return nil
}
