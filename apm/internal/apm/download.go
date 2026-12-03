package apm

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const maxPackageSize int64 = 2 << 30 // 2 GiB

type RepoPackageResult struct {
	Repo    RepoConfig
	Package RepoPackage
}

type VerifiedRepoIndex struct {
	Repo  RepoConfig
	Index RepositoryIndex
}

func loadVerifiedCachedIndexes(paths StorePaths) ([]VerifiedRepoIndex, error) {
	repos, err := ListRepos(paths)
	if err != nil {
		return nil, err
	}
	if len(repos) == 0 {
		return nil, fmt.Errorf("no repositories configured")
	}

	now := time.Now().UTC()
	var out []VerifiedRepoIndex
	for _, repo := range repos {
		idxPath := paths.CachedIndexPath(repo.Name)
		sigPath := paths.CachedSigPath(repo.Name)
		if _, err := os.Stat(idxPath); os.IsNotExist(err) {
			continue
		}
		if err := VerifyFileSignature(idxPath, sigPath, repo.PublicKeyPath); err != nil {
			return nil, fmt.Errorf("cached index for %s failed signature verification: %w (run 'apm update')", repo.Name, err)
		}
		idxBytes, err := readBoundedFile(idxPath, maxIndexSize)
		if err != nil {
			return nil, err
		}
		var idx RepositoryIndex
		if err := json.Unmarshal(idxBytes, &idx); err != nil {
			return nil, fmt.Errorf("cached index for %s invalid JSON: %w", repo.Name, err)
		}
		if idx.Name != repo.Name {
			return nil, fmt.Errorf("cached index name mismatch for %s", repo.Name)
		}
		if err := ValidateRepoIndex(idx, now); err != nil {
			return nil, fmt.Errorf("cached index for %s: %w (run 'apm update')", repo.Name, err)
		}
		out = append(out, VerifiedRepoIndex{Repo: repo, Index: idx})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no cached repository indexes found; run 'apm update' first")
	}
	return out, nil
}

func allAvailablePackages(indexes []VerifiedRepoIndex) []RepoPackageResult {
	var all []RepoPackageResult
	for _, v := range indexes {
		for _, p := range v.Index.Packages {
			all = append(all, RepoPackageResult{Repo: v.Repo, Package: p})
		}
	}
	return all
}

// SearchPackages performs case-insensitive partial matching against verified cached indexes.
func SearchPackages(paths StorePaths, query string) ([]RepoPackageResult, error) {
	indexes, err := loadVerifiedCachedIndexes(paths)
	if err != nil {
		return nil, err
	}
	q := strings.ToLower(strings.TrimSpace(query))
	var matches []RepoPackageResult
	for _, v := range indexes {
		for _, p := range v.Index.Packages {
			if q == "" ||
				strings.Contains(strings.ToLower(p.Name), q) ||
				strings.Contains(strings.ToLower(p.Description), q) {
				matches = append(matches, RepoPackageResult{Repo: v.Repo, Package: p})
			}
		}
	}
	sort.Slice(matches, func(i, j int) bool {
		if matches[i].Package.Name != matches[j].Package.Name {
			return matches[i].Package.Name < matches[j].Package.Name
		}
		return matches[i].Repo.Name < matches[j].Repo.Name
	})
	return matches, nil
}

func selectCompatiblePackage(name string, available []RepoPackageResult) (RepoPackageResult, error) {
	hostArch := hostArchitecture()
	var exactMatch *RepoPackageResult
	var noarchMatch *RepoPackageResult
	var wrongArch string

	for i := range available {
		cand := &available[i]
		if cand.Package.Name != name {
			continue
		}
		if cand.Package.Architecture == hostArch {
			if exactMatch == nil {
				exactMatch = cand
			}
		} else if cand.Package.Architecture == "noarch" {
			if noarchMatch == nil {
				noarchMatch = cand
			}
		} else {
			wrongArch = cand.Package.Architecture
		}
	}
	if exactMatch != nil {
		return *exactMatch, nil
	}
	if noarchMatch != nil {
		return *noarchMatch, nil
	}
	if wrongArch != "" {
		return RepoPackageResult{}, fmt.Errorf("package %q is available for architecture %s, which is incompatible with %s", name, wrongArch, hostArch)
	}
	return RepoPackageResult{}, fmt.Errorf("package %q not found in any verified repository", name)
}

// FindPackage locates a compatible package in the verified cached indexes.
func FindPackage(paths StorePaths, name string) (RepoPackageResult, error) {
	if err := validateName(name); err != nil {
		return RepoPackageResult{}, err
	}
	indexes, err := loadVerifiedCachedIndexes(paths)
	if err != nil {
		return RepoPackageResult{}, err
	}
	return selectCompatiblePackage(name, allAvailablePackages(indexes))
}

func cachedPackagePath(paths StorePaths, pkg RepoPackage) string {
	filename := fmt.Sprintf("%s-%s-%s-%s.apkg", pkg.Name, pkg.Version, pkg.Release, pkg.Architecture)
	return filepath.Join(paths.PackagesDir(), filename)
}

// DownloadPackage retrieves a compatible package from its verified repository,
// checks its SHA-256 against the signed index, runs apm.Verify, and caches it.
func DownloadPackage(paths StorePaths, name string) (string, RepoPackageResult, error) {
	res, err := FindPackage(paths, name)
	if err != nil {
		return "", RepoPackageResult{}, err
	}
	if err := safeRepoRelativePath(res.Package.RelativePath); err != nil {
		return "", RepoPackageResult{}, err
	}
	dest := cachedPackagePath(paths, res.Package)
	if st, err := os.Lstat(dest); err == nil && st.Mode().IsRegular() {
		if sum, hErr := hashFile(dest); hErr == nil && sum == res.Package.SHA256 {
			if _, vErr := Verify(dest); vErr == nil {
				return dest, res, nil
			}
		}
		_ = os.Remove(dest)
	}

	if err := os.MkdirAll(paths.TemporaryDir(), 0755); err != nil {
		return "", RepoPackageResult{}, err
	}
	if err := os.MkdirAll(paths.PackagesDir(), 0755); err != nil {
		return "", RepoPackageResult{}, err
	}

	tmp, err := os.CreateTemp(paths.TemporaryDir(), ".apm-dl-*.apkg.part")
	if err != nil {
		return "", RepoPackageResult{}, err
	}
	tmpPath := tmp.Name()
	ok := false
	defer func() {
		_ = tmp.Close()
		if !ok {
			_ = os.Remove(tmpPath)
		}
	}()

	pkgURL := res.Repo.URL + "/" + res.Package.RelativePath
	var reader io.ReadCloser
	if strings.HasPrefix(strings.ToLower(pkgURL), "file://") {
		f, err := os.Open(strings.TrimPrefix(pkgURL, "file://"))
		if err != nil {
			return "", RepoPackageResult{}, fmt.Errorf("open %s: %w", pkgURL, err)
		}
		reader = f
	} else {
		client := newHTTPClient(res.Repo.AllowInsecureHTTP)
		resp, err := client.Get(pkgURL)
		if err != nil {
			return "", RepoPackageResult{}, fmt.Errorf("download %s: %w", pkgURL, err)
		}
		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			return "", RepoPackageResult{}, fmt.Errorf("HTTP %d downloading %s", resp.StatusCode, pkgURL)
		}
		reader = resp.Body
	}
	defer reader.Close()

	h := sha256.New()
	mw := io.MultiWriter(tmp, h)
	limit := res.Package.Size
	if limit > maxPackageSize {
		return "", RepoPackageResult{}, fmt.Errorf("package %s exceeds maximum allowed size", res.Package.Name)
	}
	n, err := io.Copy(mw, io.LimitReader(reader, limit+1))
	if err != nil {
		return "", RepoPackageResult{}, fmt.Errorf("download %s: %w", pkgURL, err)
	}
	if n != res.Package.Size {
		return "", RepoPackageResult{}, fmt.Errorf("package %s size mismatch: got %d bytes, expected %d", res.Package.Name, n, res.Package.Size)
	}
	if err := tmp.Sync(); err != nil {
		return "", RepoPackageResult{}, err
	}
	if err := tmp.Close(); err != nil {
		return "", RepoPackageResult{}, err
	}

	gotHash := hex.EncodeToString(h.Sum(nil))
	if gotHash != res.Package.SHA256 {
		return "", RepoPackageResult{}, fmt.Errorf("package %s SHA-256 mismatch: got %s, expected %s", res.Package.Name, gotHash, res.Package.SHA256)
	}
	if _, err := Verify(tmpPath); err != nil {
		return "", RepoPackageResult{}, fmt.Errorf("downloaded package %s failed verification: %w", res.Package.Name, err)
	}
	if err := os.Rename(tmpPath, dest); err != nil {
		return "", RepoPackageResult{}, err
	}
	ok = true
	return dest, res, nil
}
