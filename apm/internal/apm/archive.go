package apm

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const maxMetadataSize = 2 << 20

func Build(stageRoot, specPath, outputPath string) (Metadata, error) {
	absRoot, err := filepath.Abs(stageRoot)
	if err != nil {
		return Metadata{}, err
	}
	stageRoot = filepath.Clean(absRoot)
	if stageRoot == string(filepath.Separator) {
		return Metadata{}, fmt.Errorf("refusing to package the host root filesystem")
	}
	st, err := os.Lstat(stageRoot)
	if err != nil {
		return Metadata{}, fmt.Errorf("staging root: %w", err)
	}
	if st.Mode()&os.ModeSymlink != 0 || !st.IsDir() {
		return Metadata{}, fmt.Errorf("staging root must be a real directory, not a symlink")
	}
	resolved, err := filepath.EvalSymlinks(stageRoot)
	if err != nil {
		return Metadata{}, err
	}
	if filepath.Clean(resolved) != stageRoot {
		return Metadata{}, fmt.Errorf("staging root contains symlink components")
	}
	data, err := os.ReadFile(specPath)
	if err != nil {
		return Metadata{}, fmt.Errorf("read package spec: %w", err)
	}
	var spec Spec
	if err := json.Unmarshal(data, &spec); err != nil {
		return Metadata{}, fmt.Errorf("parse package spec: %w", err)
	}
	if spec.Architecture == "" {
		spec.Architecture = "x86_64"
	}
	meta := Metadata{SchemaVersion: SchemaVersion, Name: spec.Name, Version: spec.Version, Release: spec.Release, Architecture: spec.Architecture, Description: spec.Description, License: spec.License, Dependencies: spec.Dependencies}
	files, err := collectFiles(stageRoot)
	if err != nil {
		return Metadata{}, err
	}
	meta.Files = files
	if err := validateMetadata(meta); err != nil {
		return Metadata{}, err
	}
	if len(meta.Files) == 0 {
		return Metadata{}, fmt.Errorf("refusing to build an empty package")
	}
	if _, err := os.Lstat(outputPath); err == nil {
		return Metadata{}, fmt.Errorf("output already exists; refusing to overwrite: %s", outputPath)
	} else if !os.IsNotExist(err) {
		return Metadata{}, err
	}
	if err := writePackage(stageRoot, meta, outputPath); err != nil {
		return Metadata{}, err
	}
	if _, err := Verify(outputPath); err != nil {
		_ = os.Remove(outputPath)
		return Metadata{}, fmt.Errorf("built package did not pass verification: %w", err)
	}
	return meta, nil
}

func collectFiles(root string) ([]FileRecord, error) {
	var records []FileRecord
	err := filepath.WalkDir(root, func(full string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if full == root {
			return nil
		}
		rel, err := filepath.Rel(root, full)
		if err != nil {
			return err
		}
		pkgPath := "/" + filepath.ToSlash(rel)
		info, err := os.Lstat(full)
		if err != nil {
			return err
		}
		mode := uint32(info.Mode().Perm())
		switch {
		case info.IsDir():
			records = append(records, FileRecord{Path: pkgPath, Type: "directory", Mode: mode})
		case info.Mode().IsRegular():
			f, err := os.Open(full)
			if err != nil {
				return err
			}
			h := sha256.New()
			n, copyErr := io.Copy(h, f)
			closeErr := f.Close()
			if copyErr != nil {
				return copyErr
			}
			if closeErr != nil {
				return closeErr
			}
			records = append(records, FileRecord{Path: pkgPath, Type: "file", Mode: mode, Size: n, SHA256: hex.EncodeToString(h.Sum(nil))})
		case info.Mode()&os.ModeSymlink != 0:
			target, err := os.Readlink(full)
			if err != nil {
				return err
			}
			if err := validateLinkTarget(filepath.ToSlash(rel), target); err != nil {
				return fmt.Errorf("%s: %w", pkgPath, err)
			}
			records = append(records, FileRecord{Path: pkgPath, Type: "symlink", Mode: mode, LinkTarget: target})
		default:
			return fmt.Errorf("unsupported special file in staging tree: %s (%s)", full, info.Mode().String())
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("scan staging tree: %w", err)
	}
	sort.Slice(records, func(i, j int) bool { return records[i].Path < records[j].Path })
	return records, nil
}

func writePackage(stageRoot string, meta Metadata, outputPath string) error {
	if !strings.HasSuffix(outputPath, ".apkg") {
		return fmt.Errorf("output file must end in .apkg")
	}
	if err := os.MkdirAll(filepath.Dir(outputPath), 0755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(outputPath), ".apm-build-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	ok := false
	defer func() {
		tmp.Close()
		if !ok {
			os.Remove(tmpName)
		}
	}()

	gz, err := gzip.NewWriterLevel(tmp, gzip.BestCompression)
	if err != nil {
		return err
	}
	gz.Header = gzip.Header{ModTime: time.Unix(0, 0), OS: 255}
	tw := tar.NewWriter(gz)
	metaBytes, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return err
	}
	if err := tw.WriteHeader(&tar.Header{Name: "metadata.json", Mode: 0644, Size: int64(len(metaBytes)), Typeflag: tar.TypeReg, ModTime: time.Unix(0, 0), Format: tar.FormatPAX}); err != nil {
		return err
	}
	if _, err := tw.Write(metaBytes); err != nil {
		return err
	}

	for _, record := range meta.Files {
		rel, _ := packagePath(record.Path)
		full := filepath.Join(stageRoot, filepath.FromSlash(rel))
		h := &tar.Header{Name: "payload/" + rel, Mode: int64(record.Mode), ModTime: time.Unix(0, 0), Format: tar.FormatPAX}
		switch record.Type {
		case "directory":
			h.Typeflag, h.Size = tar.TypeDir, 0
		case "symlink":
			h.Typeflag, h.Size, h.Linkname = tar.TypeSymlink, 0, record.LinkTarget
		case "file":
			h.Typeflag, h.Size = tar.TypeReg, record.Size
		default:
			return fmt.Errorf("unsupported manifest file type %q", record.Type)
		}
		if err := tw.WriteHeader(h); err != nil {
			return fmt.Errorf("write %s header: %w", record.Path, err)
		}
		if record.Type == "file" {
			f, err := os.Open(full)
			if err != nil {
				return err
			}
			_, copyErr := io.Copy(tw, f)
			closeErr := f.Close()
			if copyErr != nil {
				return copyErr
			}
			if closeErr != nil {
				return closeErr
			}
		}
	}
	if err := tw.Close(); err != nil {
		return err
	}
	if err := gz.Close(); err != nil {
		return err
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Chmod(0644); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	// A hard link gives us atomic create-if-absent semantics on the same filesystem.
	if err := os.Link(tmpName, outputPath); err != nil {
		return fmt.Errorf("create package output without overwriting: %w", err)
	}
	if err := os.Remove(tmpName); err != nil {
		_ = os.Remove(outputPath)
		return err
	}
	ok = true
	return nil
}

func ReadMetadata(packagePath string) (Metadata, error) {
	f, err := os.Open(packagePath)
	if err != nil {
		return Metadata{}, err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return Metadata{}, fmt.Errorf("open package gzip stream: %w", err)
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	h, err := tr.Next()
	if err != nil {
		return Metadata{}, fmt.Errorf("read package metadata header: %w", err)
	}
	if h.Name != "metadata.json" || h.Typeflag != tar.TypeReg {
		return Metadata{}, fmt.Errorf("package must start with regular metadata.json")
	}
	if h.Size < 0 || h.Size > maxMetadataSize {
		return Metadata{}, fmt.Errorf("package metadata is too large")
	}
	b, err := io.ReadAll(io.LimitReader(tr, maxMetadataSize+1))
	if err != nil {
		return Metadata{}, err
	}
	if int64(len(b)) != h.Size {
		return Metadata{}, fmt.Errorf("metadata size mismatch")
	}
	if len(b) > maxMetadataSize {
		return Metadata{}, fmt.Errorf("package metadata is too large")
	}
	var meta Metadata
	if err := json.Unmarshal(b, &meta); err != nil {
		return Metadata{}, fmt.Errorf("invalid metadata JSON: %w", err)
	}
	if err := validateMetadata(meta); err != nil {
		return Metadata{}, err
	}
	return meta, nil
}

func Verify(packagePath string) (Metadata, error) {
	stage, err := os.MkdirTemp("", "apm-verify-*")
	if err != nil {
		return Metadata{}, err
	}
	defer os.RemoveAll(stage)
	return unpackPackage(packagePath, stage)
}

// unpackPackage extracts into a newly created private temporary directory while
// validating every payload entry against metadata. It never extracts to the target root.
func unpackPackage(packageFile, stage string) (Metadata, error) {
	f, err := os.Open(packageFile)
	if err != nil {
		return Metadata{}, err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return Metadata{}, fmt.Errorf("open package: %w", err)
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	h, err := tr.Next()
	if err != nil {
		return Metadata{}, fmt.Errorf("read metadata: %w", err)
	}
	if h.Name != "metadata.json" || h.Typeflag != tar.TypeReg || h.Size < 0 || h.Size > maxMetadataSize {
		return Metadata{}, fmt.Errorf("invalid metadata entry")
	}
	b, err := io.ReadAll(io.LimitReader(tr, maxMetadataSize+1))
	if err != nil {
		return Metadata{}, err
	}
	if int64(len(b)) != h.Size {
		return Metadata{}, fmt.Errorf("metadata size mismatch")
	}
	var meta Metadata
	if err := json.Unmarshal(b, &meta); err != nil {
		return Metadata{}, err
	}
	if err := validateMetadata(meta); err != nil {
		return Metadata{}, err
	}
	byPath := make(map[string]FileRecord, len(meta.Files))
	for _, rec := range meta.Files {
		rel, _ := packagePath(rec.Path)
		byPath[rel] = rec
	}
	seen := make(map[string]bool, len(meta.Files))
	dirModes := make(map[string]uint32)
	for {
		h, err = tr.Next()
		if err == io.EOF {
			if _, drainErr := io.Copy(io.Discard, gz); drainErr != nil {
				return Metadata{}, fmt.Errorf("gzip stream verification failed: %w", drainErr)
			}
			break
		}
		if err != nil {
			return Metadata{}, fmt.Errorf("read package payload: %w", err)
		}
		if !strings.HasPrefix(h.Name, "payload/") {
			return Metadata{}, fmt.Errorf("unexpected archive entry %q", h.Name)
		}
		rel := strings.TrimPrefix(h.Name, "payload/")
		rel = strings.TrimSuffix(rel, "/")
		if rel == "" || filepath.ToSlash(filepath.Clean(filepath.FromSlash(rel))) != rel {
			return Metadata{}, fmt.Errorf("unsafe archive entry %q", h.Name)
		}
		if seen[rel] {
			return Metadata{}, fmt.Errorf("duplicate archive entry %q", h.Name)
		}
		rec, ok := byPath[rel]
		if !ok {
			return Metadata{}, fmt.Errorf("unlisted archive entry %q", h.Name)
		}
		seen[rel] = true
		full := filepath.Join(stage, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0700); err != nil {
			return Metadata{}, err
		}
		switch rec.Type {
		case "directory":
			if h.Typeflag != tar.TypeDir {
				return Metadata{}, fmt.Errorf("type mismatch for %s", rec.Path)
			}
			if err := os.MkdirAll(full, 0700); err != nil {
				return Metadata{}, err
			}
			dirModes[full] = rec.Mode
		case "file":
			if h.Typeflag != tar.TypeReg || h.Size != rec.Size {
				return Metadata{}, fmt.Errorf("type or size mismatch for %s", rec.Path)
			}
			out, err := os.OpenFile(full, os.O_CREATE|os.O_EXCL|os.O_WRONLY, os.FileMode(rec.Mode)&0777)
			if err != nil {
				return Metadata{}, err
			}
			hash := sha256.New()
			n, copyErr := io.Copy(io.MultiWriter(out, hash), tr)
			closeErr := out.Close()
			if copyErr != nil {
				return Metadata{}, copyErr
			}
			if closeErr != nil {
				return Metadata{}, closeErr
			}
			if n != rec.Size || hex.EncodeToString(hash.Sum(nil)) != rec.SHA256 {
				return Metadata{}, fmt.Errorf("content verification failed for %s", rec.Path)
			}
			if err := os.Chmod(full, os.FileMode(rec.Mode)&0777); err != nil {
				return Metadata{}, err
			}
		case "symlink":
			if h.Typeflag != tar.TypeSymlink || h.Linkname != rec.LinkTarget {
				return Metadata{}, fmt.Errorf("symlink mismatch for %s", rec.Path)
			}
			if err := os.Symlink(rec.LinkTarget, full); err != nil {
				return Metadata{}, err
			}
		default:
			return Metadata{}, fmt.Errorf("unsupported entry type %q", rec.Type)
		}
	}
	if len(seen) != len(meta.Files) {
		return Metadata{}, fmt.Errorf("package payload incomplete: manifest has %d entries; archive has %d", len(meta.Files), len(seen))
	}
	stagedDirs := make([]string, 0, len(dirModes))
	for dir := range dirModes {
		stagedDirs = append(stagedDirs, dir)
	}
	sort.Slice(stagedDirs, func(i, j int) bool {
		return strings.Count(stagedDirs[i], string(filepath.Separator)) > strings.Count(stagedDirs[j], string(filepath.Separator))
	})
	for _, dir := range stagedDirs {
		if err := os.Chmod(dir, os.FileMode(dirModes[dir])&0777); err != nil {
			return Metadata{}, err
		}
	}
	return meta, nil
}
