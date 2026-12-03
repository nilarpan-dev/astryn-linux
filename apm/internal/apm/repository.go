package apm

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"
)

const RepoConfigSchemaVersion = 1

type RepoConfig struct {
	Name              string `json:"name"`
	URL               string `json:"url"`
	PublicKeyPath     string `json:"public_key_path"`
	AllowInsecureHTTP bool   `json:"allow_insecure_http,omitempty"`
}

type RepositoriesFile struct {
	SchemaVersion int          `json:"schema_version"`
	Repositories  []RepoConfig `json:"repositories"`
}

type UpdateResult struct {
	RepoName     string
	PackageCount int
	GeneratedAt  string
	ExpiresAt    string
}

func isLoopbackHost(host string) bool {
	h := host
	if stripped, _, err := net.SplitHostPort(host); err == nil {
		h = stripped
	}
	if strings.EqualFold(h, "localhost") {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

func validateRepoURL(rawURL string, allowInsecureHTTP bool) (string, error) {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return "", fmt.Errorf("invalid repository URL %q: %w", rawURL, err)
	}
	switch strings.ToLower(u.Scheme) {
	case "https":
		if u.Host == "" {
			return "", fmt.Errorf("repository URL %q is missing a host", rawURL)
		}
	case "http":
		if !allowInsecureHTTP || !isLoopbackHost(u.Host) {
			return "", fmt.Errorf("repository URL %q must use HTTPS (HTTP is only allowed for explicitly enabled loopback test servers)", rawURL)
		}
		if u.Host == "" {
			return "", fmt.Errorf("repository URL %q is missing a host", rawURL)
		}
	case "file":
		if u.Path == "" || !strings.HasPrefix(u.Path, "/") {
			return "", fmt.Errorf("file repository URL %q must use an absolute path", rawURL)
		}
		u.RawQuery = ""
		u.Fragment = ""
		return strings.TrimRight(u.String(), "/"), nil
	default:
		return "", fmt.Errorf("unsupported repository URL scheme %q", u.Scheme)
	}
	u.RawQuery = ""
	u.Fragment = ""
	return strings.TrimRight(u.String(), "/"), nil
}

func loadRepositories(paths StorePaths) (RepositoriesFile, error) {
	cfgPath := paths.RepositoriesConfigPath()
	b, err := os.ReadFile(cfgPath)
	if os.IsNotExist(err) {
		return RepositoriesFile{SchemaVersion: RepoConfigSchemaVersion}, nil
	}
	if err != nil {
		return RepositoriesFile{}, err
	}
	var rf RepositoriesFile
	if err := json.Unmarshal(b, &rf); err != nil {
		return RepositoriesFile{}, fmt.Errorf("parse %s: %w", cfgPath, err)
	}
	if rf.SchemaVersion != RepoConfigSchemaVersion {
		return RepositoriesFile{}, fmt.Errorf("unsupported repositories config schema %d", rf.SchemaVersion)
	}
	return rf, nil
}

func saveRepositories(paths StorePaths, rf RepositoriesFile) error {
	rf.SchemaVersion = RepoConfigSchemaVersion
	sort.Slice(rf.Repositories, func(i, j int) bool {
		return rf.Repositories[i].Name < rf.Repositories[j].Name
	})
	b, err := json.MarshalIndent(rf, "", "  ")
	if err != nil {
		return err
	}
	return atomicWriteFile(paths.RepositoriesConfigPath(), append(b, '\n'), 0644)
}

// AddRepo registers a named repository and copies its trusted Ed25519 public key
// into the APM trusted keys directory.
func AddRepo(paths StorePaths, name, rawURL, pubKeyPath string, allowInsecureHTTP bool) error {
	if err := validateName(name); err != nil {
		return fmt.Errorf("invalid repository name: %w", err)
	}
	cleanURL, err := validateRepoURL(rawURL, allowInsecureHTTP)
	if err != nil {
		return err
	}
	pubBytes, err := readBoundedFile(pubKeyPath, maxKeySize)
	if err != nil {
		return fmt.Errorf("read public key: %w", err)
	}
	if _, _, err := parsePublicKey(pubBytes); err != nil {
		return fmt.Errorf("invalid public key %s: %w", pubKeyPath, err)
	}

	rf, err := loadRepositories(paths)
	if err != nil {
		return err
	}
	for _, r := range rf.Repositories {
		if r.Name == name {
			return fmt.Errorf("repository %q already exists; remove it explicitly before replacing", name)
		}
	}

	trustedKey := paths.TrustedKeyPath(name)
	if err := atomicWriteFile(trustedKey, pubBytes, 0644); err != nil {
		return err
	}

	rf.Repositories = append(rf.Repositories, RepoConfig{
		Name:              name,
		URL:               cleanURL,
		PublicKeyPath:     trustedKey,
		AllowInsecureHTTP: allowInsecureHTTP,
	})
	if err := saveRepositories(paths, rf); err != nil {
		_ = os.Remove(trustedKey)
		return err
	}
	return nil
}

func RemoveRepo(paths StorePaths, name string) error {
	if err := validateName(name); err != nil {
		return err
	}
	rf, err := loadRepositories(paths)
	if err != nil {
		return err
	}
	idx := -1
	for i, r := range rf.Repositories {
		if r.Name == name {
			idx = i
			break
		}
	}
	if idx < 0 {
		return fmt.Errorf("repository %q is not configured", name)
	}
	rf.Repositories = append(rf.Repositories[:idx], rf.Repositories[idx+1:]...)
	if err := saveRepositories(paths, rf); err != nil {
		return err
	}
	_ = os.Remove(paths.TrustedKeyPath(name))
	_ = os.Remove(paths.CachedIndexPath(name))
	_ = os.Remove(paths.CachedSigPath(name))
	return nil
}

func ListRepos(paths StorePaths) ([]RepoConfig, error) {
	rf, err := loadRepositories(paths)
	if err != nil {
		return nil, err
	}
	return rf.Repositories, nil
}

func newHTTPClient(allowInsecureHTTP bool) *http.Client {
	return &http.Client{
		Timeout: 30 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return fmt.Errorf("stopped after 5 redirects")
			}
			if _, err := validateRepoURL(req.URL.String(), allowInsecureHTTP); err != nil {
				return fmt.Errorf("unsafe redirect target: %w", err)
			}
			return nil
		},
	}
}

func fetchBoundedBytes(client *http.Client, targetURL string, maxBytes int64) ([]byte, error) {
	if strings.HasPrefix(strings.ToLower(targetURL), "file://") {
		u, err := url.Parse(targetURL)
		if err != nil {
			return nil, err
		}
		return readBoundedFile(u.Path, maxBytes)
	}
	resp, err := client.Get(targetURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d fetching %s", resp.StatusCode, targetURL)
	}
	lr := io.LimitReader(resp.Body, maxBytes+1)
	b, err := io.ReadAll(lr)
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > maxBytes {
		return nil, fmt.Errorf("response from %s exceeds maximum allowed size (%d bytes)", targetURL, maxBytes)
	}
	return b, nil
}

// UpdateRepos downloads, verifies Ed25519 signatures, validates freshness,
// and atomically caches all configured repository indexes.
// Existing valid cached indexes are preserved if an update fails.
func UpdateRepos(paths StorePaths) ([]UpdateResult, error) {
	repos, err := ListRepos(paths)
	if err != nil {
		return nil, err
	}
	if len(repos) == 0 {
		return nil, fmt.Errorf("no repositories configured; use 'apm repo add' first")
	}

	now := time.Now().UTC()
	results := make([]UpdateResult, 0, len(repos))
	for _, repo := range repos {
		if _, err := validateRepoURL(repo.URL, repo.AllowInsecureHTTP); err != nil {
			return nil, err
		}
		pubBytes, err := readBoundedFile(repo.PublicKeyPath, maxKeySize)
		if err != nil {
			return nil, fmt.Errorf("repository %s trusted public key: %w", repo.Name, err)
		}

		client := newHTTPClient(repo.AllowInsecureHTTP)
		idxBytes, err := fetchBoundedBytes(client, repo.URL+"/repository.json", maxIndexSize)
		if err != nil {
			return nil, fmt.Errorf("repository %s index download: %w", repo.Name, err)
		}
		sigBytes, err := fetchBoundedBytes(client, repo.URL+"/repository.json.sig", maxSigSize)
		if err != nil {
			return nil, fmt.Errorf("repository %s signature download: %w", repo.Name, err)
		}

		if err := VerifyBytesSignature(idxBytes, sigBytes, pubBytes); err != nil {
			return nil, fmt.Errorf("repository %s signature verification failed: %w", repo.Name, err)
		}

		var idx RepositoryIndex
		if err := json.Unmarshal(idxBytes, &idx); err != nil {
			return nil, fmt.Errorf("repository %s invalid index JSON: %w", repo.Name, err)
		}
		if idx.Name != repo.Name {
			return nil, fmt.Errorf("repository %s index name mismatch (got %q)", repo.Name, idx.Name)
		}
		if err := ValidateRepoIndex(idx, now); err != nil {
			return nil, err
		}

		if err := atomicWriteFile(paths.CachedIndexPath(repo.Name), idxBytes, 0644); err != nil {
			return nil, err
		}
		if err := atomicWriteFile(paths.CachedSigPath(repo.Name), sigBytes, 0644); err != nil {
			return nil, err
		}

		results = append(results, UpdateResult{
			RepoName:     repo.Name,
			PackageCount: len(idx.Packages),
			GeneratedAt:  idx.GeneratedAt,
			ExpiresAt:    idx.ExpiresAt,
		})
	}
	return results, nil
}
