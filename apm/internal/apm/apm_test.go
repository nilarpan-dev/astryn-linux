package apm

import (
	"os"
	"path/filepath"
	"testing"
)

func makePackage(t *testing.T, base string) (string, string) {
	t.Helper()
	stage := filepath.Join(base, "stage")
	if err := os.MkdirAll(filepath.Join(stage, "usr", "bin"), 0755); err != nil {
		t.Fatal(err)
	}
	script := "#!/bin/sh\necho Astryn package test\n"
	if err := os.WriteFile(filepath.Join(stage, "usr", "bin", "hello-astryn"), []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	spec := filepath.Join(base, "hello.json")
	if err := os.WriteFile(spec, []byte(`{"name":"hello-astryn","version":"0.1.0","release":"1","architecture":"noarch","description":"APM sandbox test program","license":"MIT"}`), 0644); err != nil {
		t.Fatal(err)
	}
	pkg := filepath.Join(base, "hello-astryn-0.1.0-1-noarch.apkg")
	if _, err := Build(stage, spec, pkg); err != nil {
		t.Fatal(err)
	}
	return pkg, stage
}

func TestBuildVerifyInstallListRemove(t *testing.T) {
	base := t.TempDir()
	pkg, _ := makePackage(t, base)
	meta, err := Verify(pkg)
	if err != nil {
		t.Fatal(err)
	}
	if meta.Name != "hello-astryn" || len(meta.Files) != 3 {
		t.Fatalf("unexpected metadata: %#v", meta)
	}

	root := filepath.Join(base, "target-root")
	if err := os.Mkdir(root, 0755); err != nil {
		t.Fatal(err)
	}
	if err := Install(root, pkg); err != nil {
		t.Fatal(err)
	}
	installed, err := List(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(installed) != 1 || installed[0].Name != "hello-astryn" {
		t.Fatalf("unexpected installed list: %#v", installed)
	}
	binary := filepath.Join(root, "usr", "bin", "hello-astryn")
	if _, err := os.Stat(binary); err != nil {
		t.Fatal(err)
	}
	if err := Remove(root, "hello-astryn"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(binary); !os.IsNotExist(err) {
		t.Fatalf("package binary still exists: %v", err)
	}
	installed, err = List(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(installed) != 0 {
		t.Fatalf("expected empty package database, got %d entries", len(installed))
	}
}

func TestInstallRefusesExistingFile(t *testing.T) {
	base := t.TempDir()
	pkg, _ := makePackage(t, base)
	root := filepath.Join(base, "target-root")
	if err := os.MkdirAll(filepath.Join(root, "usr", "bin"), 0755); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(root, "usr", "bin", "hello-astryn")
	if err := os.WriteFile(file, []byte("keep me"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := Install(root, pkg); err == nil {
		t.Fatal("expected file conflict")
	}
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "keep me" {
		t.Fatalf("existing file was changed: %q", b)
	}
}

func TestInstallChecksDependencies(t *testing.T) {
	base := t.TempDir()
	stage := filepath.Join(base, "stage")
	if err := os.MkdirAll(filepath.Join(stage, "usr", "bin"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stage, "usr", "bin", "needs-lib"), []byte("test\n"), 0755); err != nil {
		t.Fatal(err)
	}
	spec := filepath.Join(base, "spec.json")
	if err := os.WriteFile(spec, []byte(`{"name":"needs-lib","version":"1","release":"1","architecture":"noarch","description":"test","license":"MIT","dependencies":["base-lib"]}`), 0644); err != nil {
		t.Fatal(err)
	}
	pkg := filepath.Join(base, "needs-lib.apkg")
	if _, err := Build(stage, spec, pkg); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(base, "root")
	if err := os.Mkdir(root, 0755); err != nil {
		t.Fatal(err)
	}
	if err := Install(root, pkg); err == nil {
		t.Fatal("expected dependency failure")
	}
}

func TestSystemRootIsBlocked(t *testing.T) {
	if err := Install("/", "/does/not/matter.apkg"); err == nil {
		t.Fatal("expected system root to be blocked")
	}
}

func TestEscapingSymlinkIsRejected(t *testing.T) {
	base := t.TempDir()
	stage := filepath.Join(base, "stage")
	if err := os.MkdirAll(filepath.Join(stage, "usr", "bin"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../../../../etc/shadow", filepath.Join(stage, "usr", "bin", "evil")); err != nil {
		t.Fatal(err)
	}
	spec := filepath.Join(base, "spec.json")
	if err := os.WriteFile(spec, []byte(`{"name":"bad-link","version":"1","release":"1","architecture":"noarch","description":"test","license":"MIT"}`), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := Build(stage, spec, filepath.Join(base, "bad.apkg")); err == nil {
		t.Fatal("expected escaping symlink to be rejected")
	}
}

func TestRemoveRefusesModifiedFile(t *testing.T) {
	base := t.TempDir()
	pkg, _ := makePackage(t, base)
	root := filepath.Join(base, "root")
	if err := os.Mkdir(root, 0755); err != nil {
		t.Fatal(err)
	}
	if err := Install(root, pkg); err != nil {
		t.Fatal(err)
	}
	binary := filepath.Join(root, "usr", "bin", "hello-astryn")
	if err := os.WriteFile(binary, []byte("user modification"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := Remove(root, "hello-astryn"); err == nil {
		t.Fatal("expected modified-file removal to be refused")
	}
	installed, err := List(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(installed) != 1 {
		t.Fatal("package record should remain after refused removal")
	}
}

func TestRemovePreservesUnownedDirectoryContents(t *testing.T) {
	base := t.TempDir()
	stage := filepath.Join(base, "stage")
	if err := os.MkdirAll(filepath.Join(stage, "usr", "share", "apm-test"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stage, "usr", "share", "apm-test", "owned.txt"), []byte("package data"), 0644); err != nil {
		t.Fatal(err)
	}
	spec := filepath.Join(base, "spec.json")
	if err := os.WriteFile(spec, []byte(`{"name":"dir-test","version":"1","release":"1","architecture":"noarch","description":"test","license":"MIT"}`), 0644); err != nil {
		t.Fatal(err)
	}
	pkg := filepath.Join(base, "dir-test.apkg")
	if _, err := Build(stage, spec, pkg); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(base, "root")
	if err := os.Mkdir(root, 0755); err != nil {
		t.Fatal(err)
	}
	if err := Install(root, pkg); err != nil {
		t.Fatal(err)
	}
	userFile := filepath.Join(root, "usr", "share", "apm-test", "user.txt")
	if err := os.WriteFile(userFile, []byte("keep"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := Remove(root, "dir-test"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(userFile); err != nil {
		t.Fatalf("user file was not preserved: %v", err)
	}
}

func TestConcurrentTransactionLock(t *testing.T) {
	root := t.TempDir()
	release, err := acquireLock(root)
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	if _, err := acquireLock(root); err == nil {
		t.Fatal("expected a second transaction to be blocked")
	}
}

func TestRemovePreservesPreexistingEmptyDirectory(t *testing.T) {
	base := t.TempDir()
	pkg, _ := makePackage(t, base)
	root := filepath.Join(base, "root")
	if err := os.MkdirAll(filepath.Join(root, "usr"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := Install(root, pkg); err != nil {
		t.Fatal(err)
	}
	if err := Remove(root, "hello-astryn"); err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(filepath.Join(root, "usr"))
	if err != nil {
		t.Fatalf("pre-existing /usr directory was removed: %v", err)
	}
	if !st.IsDir() {
		t.Fatal("pre-existing /usr is no longer a directory")
	}
}

func TestBuildRefusesHostRoot(t *testing.T) {
	if _, err := Build("/", "missing-spec.json", filepath.Join(t.TempDir(), "bad.apkg")); err == nil {
		t.Fatal("expected host root packaging to be rejected")
	}
}

func TestVerifyRejectsCorruptGzipTrailer(t *testing.T) {
	base := t.TempDir()
	pkg, _ := makePackage(t, base)
	data, err := os.ReadFile(pkg)
	if err != nil {
		t.Fatal(err)
	}
	data[len(data)-1] ^= 0xff
	corrupt := filepath.Join(base, "corrupt.apkg")
	if err := os.WriteFile(corrupt, data, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := Verify(corrupt); err == nil {
		t.Fatal("expected gzip checksum failure")
	}
}

func TestInstallRejectsSymlinkParent(t *testing.T) {
	base := t.TempDir()
	pkg, _ := makePackage(t, base)
	root := filepath.Join(base, "root")
	outside := filepath.Join(base, "outside")
	if err := os.Mkdir(root, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(outside, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "usr")); err != nil {
		t.Fatal(err)
	}
	if err := Install(root, pkg); err == nil {
		t.Fatal("expected symlink parent to be rejected")
	}
	if _, err := os.Stat(filepath.Join(outside, "bin", "hello-astryn")); !os.IsNotExist(err) {
		t.Fatalf("installer wrote through symlink parent: %v", err)
	}
}

func TestPackagePathRejectsTraversal(t *testing.T) {
	for _, p := range []string{"relative", "/../etc/passwd", "/usr/../etc/passwd", "/usr//bin/tool", "/", "/usr/./bin/tool", "/usr\\bin\\tool"} {
		if _, err := packagePath(p); err == nil {
			t.Errorf("expected unsafe path %q to be rejected", p)
		}
	}
}
