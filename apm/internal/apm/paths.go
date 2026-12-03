package apm

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

var packageNameRE = regexp.MustCompile(`^[a-z0-9][a-z0-9+_.-]{0,127}$`)

func validateName(s string) error {
	if !packageNameRE.MatchString(s) {
		return fmt.Errorf("invalid package name %q", s)
	}
	return nil
}

func validateMetadata(m Metadata) error {
	if m.SchemaVersion != SchemaVersion {
		return fmt.Errorf("unsupported package schema version %d", m.SchemaVersion)
	}
	if err := validateName(m.Name); err != nil {
		return err
	}
	if strings.TrimSpace(m.Version) == "" || strings.ContainsAny(m.Version, "\x00/\\") {
		return fmt.Errorf("invalid package version")
	}
	if strings.TrimSpace(m.Release) == "" || strings.ContainsAny(m.Release, "\x00/\\") {
		return fmt.Errorf("invalid package release")
	}
	if m.Architecture != "x86_64" && m.Architecture != "noarch" {
		return fmt.Errorf("unsupported architecture %q (supported: x86_64, noarch)", m.Architecture)
	}
	for _, dep := range m.Dependencies {
		if err := validateName(dep); err != nil {
			return fmt.Errorf("invalid dependency: %w", err)
		}
		if dep == m.Name {
			return fmt.Errorf("package cannot depend on itself")
		}
	}
	if len(m.Files) > 100000 {
		return fmt.Errorf("package has too many filesystem entries")
	}
	if len(m.Dependencies) > 10000 {
		return fmt.Errorf("package has too many dependencies")
	}
	var totalBytes int64
	seen := make(map[string]bool, len(m.Files))
	for _, f := range m.Files {
		rel, err := packagePath(f.Path)
		if err != nil {
			return err
		}
		if seen[rel] {
			return fmt.Errorf("duplicate package path %q", f.Path)
		}
		seen[rel] = true
		switch f.Type {
		case "file":
			if f.SHA256 == "" || f.Size < 0 {
				return fmt.Errorf("file %q is missing size or SHA-256", f.Path)
			}
			if f.Size > (8<<30)-totalBytes {
				return fmt.Errorf("package payload exceeds the 8 GiB development limit")
			}
			totalBytes += f.Size
		case "directory":
		case "symlink":
			if err := validateLinkTarget(rel, f.LinkTarget); err != nil {
				return fmt.Errorf("symlink %q: %w", f.Path, err)
			}
		default:
			return fmt.Errorf("unsupported type %q for %q", f.Type, f.Path)
		}
		// A package must never be able to replace its own database.
		if rel == "var/lib/apm" || strings.HasPrefix(rel, "var/lib/apm/") {
			return fmt.Errorf("package path %q is reserved for APM state", f.Path)
		}
	}
	return nil
}

// packagePath requires an absolute target path, then returns its safe relative form.
func packagePath(p string) (string, error) {
	if p == "" || !strings.HasPrefix(p, "/") || strings.ContainsRune(p, '\x00') || strings.Contains(p, "\\") {
		return "", fmt.Errorf("package path must be an absolute POSIX path: %q", p)
	}
	clean := path.Clean(p)
	if clean == "/" || clean != p {
		return "", fmt.Errorf("non-canonical or root package path %q", p)
	}
	rel := strings.TrimPrefix(clean, "/")
	if rel == "" || rel == "." || strings.HasPrefix(rel, "../") {
		return "", fmt.Errorf("unsafe package path %q", p)
	}
	return rel, nil
}

func validateLinkTarget(linkPath, target string) error {
	if target == "" || filepath.IsAbs(target) || strings.ContainsRune(target, '\x00') || strings.Contains(target, "\\") {
		return fmt.Errorf("only non-empty relative symlink targets are supported")
	}
	resolved := path.Clean(path.Join(path.Dir(linkPath), target))
	if resolved == ".." || strings.HasPrefix(resolved, "../") || path.IsAbs(resolved) {
		return fmt.Errorf("symlink target escapes the package filesystem")
	}
	return nil
}

func isAstrynSystem() bool {
	b, err := os.ReadFile("/etc/os-release")
	if err != nil {
		return false
	}
	return strings.Contains(strings.ToLower(string(b)), "astryn")
}

func safeRoot(root string) (string, error) {
	if strings.TrimSpace(root) == "" {
		return "", fmt.Errorf("an explicit target root is required")
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	clean := filepath.Clean(abs)
	if clean == string(filepath.Separator) {
		if os.Geteuid() != 0 || !isAstrynSystem() {
			return "", fmt.Errorf("APM refuses to modify / on non-Astryn hosts or without root privileges; use --root TEST_ROOT")
		}
		return clean, nil
	}
	st, err := os.Lstat(clean)
	if err != nil {
		return "", fmt.Errorf("test root must already exist: %w", err)
	}
	if st.Mode()&os.ModeSymlink != 0 {
		return "", fmt.Errorf("test root itself may not be a symlink")
	}
	resolved, err := filepath.EvalSymlinks(clean)
	if err != nil {
		return "", err
	}
	if filepath.Clean(resolved) != clean {
		return "", fmt.Errorf("test root has symlink components; use a real directory path")
	}
	if !st.IsDir() {
		return "", fmt.Errorf("test root is not a directory")
	}
	return clean, nil
}

func rootPath(root, packageAbs string) (string, error) {
	rel, err := packagePath(packageAbs)
	if err != nil {
		return "", err
	}
	joined := filepath.Join(root, filepath.FromSlash(rel))
	r, err := filepath.Rel(root, joined)
	if err != nil || r == ".." || strings.HasPrefix(r, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("package path escapes test root")
	}
	return joined, nil
}

// ensureNoSymlinkParents prevents path traversal through an existing symlink.
// The leaf is handled separately by the caller.
func ensureNoSymlinkParents(root, packageAbs string) error {
	full, err := rootPath(root, packageAbs)
	if err != nil {
		return err
	}
	rel, _ := filepath.Rel(root, filepath.Dir(full))
	current := root
	if rel == "." {
		return nil
	}
	for _, part := range strings.Split(rel, string(filepath.Separator)) {
		current = filepath.Join(current, part)
		st, err := os.Lstat(current)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		if st.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("refusing to traverse symlink parent %s", current)
		}
		if !st.IsDir() {
			return fmt.Errorf("parent path is not a directory: %s", current)
		}
	}
	return nil
}
