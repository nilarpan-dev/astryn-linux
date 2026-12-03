package apm

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
)

func Install(root, packageFile string) error {
	r, err := safeRoot(root)
	if err != nil {
		return err
	}
	release, err := acquireLock(r)
	if err != nil {
		return err
	}
	defer release()
	stage, err := os.MkdirTemp("", "apm-install-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	meta, err := unpackPackage(packageFile, stage)
	if err != nil {
		return fmt.Errorf("package verification failed: %w", err)
	}
	if meta.Architecture != "noarch" && meta.Architecture != hostArchitecture() {
		return fmt.Errorf("package architecture %s does not match this APM build (%s)", meta.Architecture, hostArchitecture())
	}
	installed, err := readInstalled(r)
	if err != nil {
		return err
	}
	for _, record := range installed {
		p := record.Metadata
		if p.Name == meta.Name {
			return fmt.Errorf("package %s is already installed; upgrades are not supported in APM 0.1", meta.Name)
		}
	}
	installedNames := make(map[string]bool)
	owners := make(map[string]string)
	for _, record := range installed {
		p := record.Metadata
		installedNames[p.Name] = true
		for _, f := range p.Files {
			if f.Type != "directory" {
				owners[f.Path] = p.Name
			}
		}
	}
	for _, dep := range meta.Dependencies {
		if !installedNames[dep] {
			return fmt.Errorf("missing dependency %q; install it first", dep)
		}
	}
	for _, rec := range meta.Files {
		if owner, ok := owners[rec.Path]; ok {
			return fmt.Errorf("file conflict: %s is owned by installed package %s", rec.Path, owner)
		}
		if err := ensureNoSymlinkParents(r, rec.Path); err != nil {
			return err
		}
		full, _ := rootPath(r, rec.Path)
		st, statErr := os.Lstat(full)
		if statErr == nil {
			if rec.Type == "directory" && st.IsDir() && st.Mode()&os.ModeSymlink == 0 {
				continue
			}
			return fmt.Errorf("file conflict: destination already exists: %s", rec.Path)
		}
		if !os.IsNotExist(statErr) {
			return statErr
		}
	}

	var createdFiles []string
	var createdDirs []string
	rollback := func() {
		for _, dir := range createdDirs {
			_ = os.Chmod(dir, 0755)
		}
		for i := len(createdFiles) - 1; i >= 0; i-- {
			_ = os.Remove(createdFiles[i])
		}
		for i := len(createdDirs) - 1; i >= 0; i-- {
			_ = os.Remove(createdDirs[i])
		}
	}
	var ensureDir func(dir string, mode os.FileMode) error
	ensureDir = func(dir string, mode os.FileMode) error {
		if dir == r || dir == "." {
			return nil
		}
		if st, e := os.Lstat(dir); e == nil {
			if st.Mode()&os.ModeSymlink != 0 || !st.IsDir() {
				return fmt.Errorf("unsafe directory in target root: %s", dir)
			}
			return nil
		} else if !os.IsNotExist(e) {
			return e
		}
		parent := filepath.Dir(dir)
		if parent != r && parent != filepath.Dir(parent) {
			if err := ensureDir(parent, 0755); err != nil {
				return err
			}
		}
		if err := os.Mkdir(dir, mode); err != nil {
			return err
		}
		createdDirs = append(createdDirs, dir)
		return nil
	}

	// Create directory records first so files are installed after their parents.
	for _, rec := range meta.Files {
		if rec.Type != "directory" {
			continue
		}
		full, _ := rootPath(r, rec.Path)
		if err := ensureDir(full, 0755); err != nil {
			rollback()
			return err
		}
	}
	for _, rec := range meta.Files {
		if rec.Type == "directory" {
			continue
		}
		full, _ := rootPath(r, rec.Path)
		if err := ensureDir(filepath.Dir(full), 0755); err != nil {
			rollback()
			return err
		}
		rel, _ := packagePath(rec.Path)
		staged := filepath.Join(stage, filepath.FromSlash(rel))
		switch rec.Type {
		case "file":
			src, err := os.Open(staged)
			if err != nil {
				rollback()
				return err
			}
			dst, err := os.OpenFile(full, os.O_CREATE|os.O_EXCL|os.O_WRONLY, os.FileMode(rec.Mode)&0777)
			if err != nil {
				src.Close()
				rollback()
				return err
			}
			createdFiles = append(createdFiles, full)
			_, copyErr := io.Copy(dst, src)
			srcErr, dstErr := src.Close(), dst.Close()
			if copyErr != nil {
				rollback()
				return copyErr
			}
			if srcErr != nil {
				rollback()
				return srcErr
			}
			if dstErr != nil {
				rollback()
				return dstErr
			}
			if err := os.Chmod(full, os.FileMode(rec.Mode)&0777); err != nil {
				rollback()
				return err
			}
		case "symlink":
			if err := os.Symlink(rec.LinkTarget, full); err != nil {
				rollback()
				return err
			}
			createdFiles = append(createdFiles, full)
		}
	}
	createdSet := make(map[string]bool, len(createdDirs))
	createdDirectoryPaths := make([]string, 0, len(createdDirs))
	for _, dir := range createdDirs {
		createdSet[dir] = true
	}
	for _, rec := range meta.Files {
		if rec.Type != "directory" {
			continue
		}
		full, _ := rootPath(r, rec.Path)
		if createdSet[full] {
			createdDirectoryPaths = append(createdDirectoryPaths, rec.Path)
		}
	}
	// Apply packaged modes only to directories created by this package. Existing
	// system directories are shared and must never have their permissions changed.
	dirs := append([]FileRecord(nil), meta.Files...)
	sort.Slice(dirs, func(i, j int) bool { return strings.Count(dirs[i].Path, "/") > strings.Count(dirs[j].Path, "/") })
	for _, rec := range dirs {
		if rec.Type != "directory" {
			continue
		}
		full, _ := rootPath(r, rec.Path)
		if createdSet[full] {
			if err := os.Chmod(full, os.FileMode(rec.Mode)&0777); err != nil {
				rollback()
				return err
			}
		}
	}
	if err := writeInstalled(r, InstalledRecord{Metadata: meta, CreatedDirectories: createdDirectoryPaths}); err != nil {
		rollback()
		return fmt.Errorf("write package database: %w", err)
	}
	return nil
}

func hostArchitecture() string {
	if os.Getenv("APM_TEST_ARCH") == "" {
		return archName()
	}
	return os.Getenv("APM_TEST_ARCH")
}

func Remove(root, name string) error {
	r, err := safeRoot(root)
	if err != nil {
		return err
	}
	release, err := acquireLock(r)
	if err != nil {
		return err
	}
	defer release()
	if err := validateName(name); err != nil {
		return err
	}
	installed, err := readInstalled(r)
	if err != nil {
		return err
	}
	var target *InstalledRecord
	for i := range installed {
		if installed[i].Metadata.Name == name {
			target = &installed[i]
			break
		}
	}
	if target == nil {
		return fmt.Errorf("package %s is not installed", name)
	}
	for _, record := range installed {
		p := record.Metadata
		if p.Name == name {
			continue
		}
		for _, dep := range p.Dependencies {
			if dep == name {
				return fmt.Errorf("cannot remove %s: installed package %s depends on it", name, p.Name)
			}
		}
	}
	// Preflight the complete removal before changing anything. Modified files are
	// preserved by refusing removal; APM does not silently discard user changes.
	for _, rec := range target.Metadata.Files {
		full, _ := rootPath(r, rec.Path)
		if err := ensureNoSymlinkParents(r, rec.Path); err != nil {
			return err
		}
		st, err := os.Lstat(full)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		switch rec.Type {
		case "file":
			if !st.Mode().IsRegular() {
				return fmt.Errorf("refusing to remove changed file type: %s", rec.Path)
			}
			h, err := hashFile(full)
			if err != nil {
				return err
			}
			if h != rec.SHA256 {
				return fmt.Errorf("refusing to remove modified file %s; restore it or back it up manually first", rec.Path)
			}
		case "symlink":
			if st.Mode()&os.ModeSymlink == 0 {
				return fmt.Errorf("refusing to remove changed symlink type: %s", rec.Path)
			}
			to, err := os.Readlink(full)
			if err != nil {
				return err
			}
			if to != rec.LinkTarget {
				return fmt.Errorf("refusing to remove modified symlink %s", rec.Path)
			}
		case "directory":
			if !st.IsDir() || st.Mode()&os.ModeSymlink != 0 {
				return fmt.Errorf("refusing to remove changed directory type: %s", rec.Path)
			}
		}
	}
	// Remove files before directories, deepest paths first.
	files := append([]FileRecord(nil), target.Metadata.Files...)
	sort.Slice(files, func(i, j int) bool { return strings.Count(files[i].Path, "/") > strings.Count(files[j].Path, "/") })
	for _, rec := range files {
		if rec.Type == "directory" {
			continue
		}
		full, _ := rootPath(r, rec.Path)
		if err := os.Remove(full); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	sort.Slice(target.CreatedDirectories, func(i, j int) bool {
		return strings.Count(target.CreatedDirectories[i], "/") > strings.Count(target.CreatedDirectories[j], "/")
	})
	for _, dirPath := range target.CreatedDirectories {
		full, _ := rootPath(r, dirPath)
		if err := os.Remove(full); err != nil && !os.IsNotExist(err) && !errors.Is(err, syscall.ENOTEMPTY) && !os.IsExist(err) {
			return err
		}
	}
	if err := os.Remove(databasePath(r, name)); err != nil {
		return err
	}
	return nil
}

func hashFile(filename string) (string, error) {
	f, err := os.Open(filename)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// InstallFromStore installs either a local .apkg archive or a remote package
// (along with any missing dependencies from verified cached repositories) into root.
func InstallFromStore(root, target string, paths StorePaths) ([]Metadata, error) {
	if strings.HasSuffix(target, ".apkg") || strings.ContainsRune(target, '/') {
		if err := Install(root, target); err != nil {
			return nil, err
		}
		meta, err := ReadMetadata(target)
		if err != nil {
			return nil, err
		}
		return []Metadata{meta}, nil
	}

	r, err := safeRoot(root)
	if err != nil {
		return nil, err
	}
	if err := validateName(target); err != nil {
		return nil, err
	}
	indexes, err := loadVerifiedCachedIndexes(paths)
	if err != nil {
		return nil, err
	}
	installed, err := readInstalled(r)
	if err != nil {
		return nil, err
	}
	plan, err := ResolveInstallOrder(target, installed, allAvailablePackages(indexes))
	if err != nil {
		return nil, err
	}

	pkgFiles := make([]string, 0, len(plan))
	for _, item := range plan {
		pkgPath, _, err := DownloadPackage(paths, item.Package.Name)
		if err != nil {
			return nil, err
		}
		pkgFiles = append(pkgFiles, pkgPath)
	}

	var installedNow []Metadata
	for i, pkgPath := range pkgFiles {
		if err := Install(r, pkgPath); err != nil {
			// Roll back packages installed in this transaction in reverse order.
			for j := len(installedNow) - 1; j >= 0; j-- {
				_ = Remove(r, installedNow[j].Name)
			}
			return nil, fmt.Errorf("install %s: %w", plan[i].Package.Name, err)
		}
		meta, err := ReadMetadata(pkgPath)
		if err != nil {
			return nil, err
		}
		installedNow = append(installedNow, meta)
	}
	return installedNow, nil
}
