package apm

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func buildTestPkg(t *testing.T, base, name, version, arch string, deps []string, fileRel, content string) string {
	t.Helper()
	stage := filepath.Join(base, "stage-"+name)
	fullFile := filepath.Join(stage, filepath.FromSlash(strings.TrimPrefix(fileRel, "/")))
	if err := os.MkdirAll(filepath.Dir(fullFile), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(fullFile, []byte(content), 0755); err != nil {
		t.Fatal(err)
	}
	specPath := filepath.Join(base, name+"-spec.json")
	spec := Spec{
		Name:         name,
		Version:      version,
		Release:      "1",
		Architecture: arch,
		Description:  "Test package " + name,
		License:      "MIT",
		Dependencies: deps,
	}
	b, err := json.Marshal(spec)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(specPath, b, 0644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(base, name+"-"+version+"-1-"+arch+".apkg")
	if _, err := Build(stage, specPath, out); err != nil {
		t.Fatal(err)
	}
	return out
}

func testStorePaths(t *testing.T, base string) StorePaths {
	t.Helper()
	return StorePaths{
		ConfigDir: filepath.Join(base, "etc-apm"),
		CacheDir:  filepath.Join(base, "var-cache-apm"),
		StateDir:  filepath.Join(base, "var-lib-apm"),
	}
}

func TestRepoKeygenSignVerifyAndTamperRejection(t *testing.T) {
	base := t.TempDir()
	priv := filepath.Join(base, "repo.key")
	pub := filepath.Join(base, "repo.pub")
	kf, err := GenerateKeyPair(priv, pub)
	if err != nil {
		t.Fatal(err)
	}
	if kf.KeyID == "" {
		t.Fatal("expected non-empty key_id")
	}
	st, err := os.Stat(priv)
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm() != 0600 {
		t.Fatalf("expected 0600 private key permissions, got %o", st.Mode().Perm())
	}
	pubBytes, err := os.ReadFile(pub)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(pubBytes), "private_key") {
		t.Fatal("public key file must not contain private_key")
	}

	repoDir := filepath.Join(base, "repo")
	pkgDir := filepath.Join(repoDir, "x86_64", "base")
	if err := os.MkdirAll(pkgDir, 0755); err != nil {
		t.Fatal(err)
	}
	pkg := buildTestPkg(t, base, "hello-astryn", "0.1.0", "noarch", nil, "/usr/bin/hello-astryn", "#!/bin/sh\necho ok\n")
	if err := os.Rename(pkg, filepath.Join(pkgDir, filepath.Base(pkg))); err != nil {
		t.Fatal(err)
	}

	if _, err := GenerateRepoIndex(repoDir, "astryn", "", DefaultRepoTTL); err != nil {
		t.Fatal(err)
	}
	idxPath := filepath.Join(repoDir, "repository.json")
	sigPath := filepath.Join(repoDir, "repository.json.sig")
	if err := SignFile(idxPath, priv, sigPath); err != nil {
		t.Fatal(err)
	}
	if err := VerifyFileSignature(idxPath, sigPath, pub); err != nil {
		t.Fatalf("expected valid signature, got: %v", err)
	}

	// Unknown public key rejection
	priv2 := filepath.Join(base, "other.key")
	pub2 := filepath.Join(base, "other.pub")
	if _, err := GenerateKeyPair(priv2, pub2); err != nil {
		t.Fatal(err)
	}
	if err := VerifyFileSignature(idxPath, sigPath, pub2); err == nil {
		t.Fatal("expected unknown public key to be rejected")
	}

	// Modified index rejection
	orig, _ := os.ReadFile(idxPath)
	tampered := strings.Replace(string(orig), "hello-astryn", "evil-pkg", 1)
	if err := os.WriteFile(idxPath, []byte(tampered), 0644); err != nil {
		t.Fatal(err)
	}
	if err := VerifyFileSignature(idxPath, sigPath, pub); err == nil {
		t.Fatal("expected tampered index to fail verification")
	}
}

func TestDeterministicRepoIndexAndFreshness(t *testing.T) {
	base := t.TempDir()
	repoDir := filepath.Join(base, "repo")
	if err := os.MkdirAll(filepath.Join(repoDir, "noarch"), 0755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"zlib-test", "alpha-test"} {
		p := buildTestPkg(t, base, name, "1.0.0", "noarch", nil, "/usr/bin/"+name, "ok\n")
		if err := os.Rename(p, filepath.Join(repoDir, "noarch", filepath.Base(p))); err != nil {
			t.Fatal(err)
		}
	}

	idx1, err := GenerateRepoIndex(repoDir, "astryn", "https://example.invalid", 24*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	idx2, err := GenerateRepoIndex(repoDir, "astryn", "https://example.invalid", 24*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	if len(idx1.Packages) != 2 || idx1.Packages[0].Name != "alpha-test" || idx1.Packages[1].Name != "zlib-test" {
		t.Fatalf("expected deterministic sorted packages, got %#v", idx1.Packages)
	}
	if idx1.Packages[0].SHA256 != idx2.Packages[0].SHA256 {
		t.Fatal("expected deterministic package hashes")
	}
	if err := ValidateRepoIndex(idx1, time.Now().UTC()); err != nil {
		t.Fatalf("expected fresh index to pass validation: %v", err)
	}
	// Expired index rejection
	if err := ValidateRepoIndex(idx1, time.Now().UTC().Add(48*time.Hour)); err == nil {
		t.Fatal("expected expired repository index to be rejected")
	}
}

func TestEndToEndRepoUpdateSearchDownloadAndInstallWithDeps(t *testing.T) {
	base := t.TempDir()
	repoDir := filepath.Join(base, "repo")
	pkgDir := filepath.Join(repoDir, "x86_64", "base")
	if err := os.MkdirAll(pkgDir, 0755); err != nil {
		t.Fatal(err)
	}

	depPkg := buildTestPkg(t, base, "base-lib", "1.0.0", "noarch", nil, "/usr/lib/base-lib.txt", "libdata\n")
	appPkg := buildTestPkg(t, base, "hello-astryn", "0.1.0", "x86_64", []string{"base-lib"}, "/usr/bin/hello-astryn", "#!/bin/sh\necho hello\n")
	if err := os.Rename(depPkg, filepath.Join(pkgDir, filepath.Base(depPkg))); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(appPkg, filepath.Join(pkgDir, filepath.Base(appPkg))); err != nil {
		t.Fatal(err)
	}

	priv := filepath.Join(base, "repo.key")
	pub := filepath.Join(base, "repo.pub")
	if _, err := GenerateKeyPair(priv, pub); err != nil {
		t.Fatal(err)
	}

	srv := httptest.NewServer(http.FileServer(http.Dir(repoDir)))
	defer srv.Close()

	if _, err := GenerateRepoIndex(repoDir, "astryn", srv.URL, DefaultRepoTTL); err != nil {
		t.Fatal(err)
	}
	if err := SignFile(filepath.Join(repoDir, "repository.json"), priv, filepath.Join(repoDir, "repository.json.sig")); err != nil {
		t.Fatal(err)
	}

	paths := testStorePaths(t, base)
	// Non-loopback HTTP must be rejected
	if err := AddRepo(paths, "bad", "http://packages.astrynlinux.org", pub, true); err == nil {
		t.Fatal("expected non-loopback HTTP repo to be rejected")
	}
	// Loopback HTTP explicitly allowed for test server
	if err := AddRepo(paths, "astryn", srv.URL, pub, true); err != nil {
		t.Fatal(err)
	}

	results, err := UpdateRepos(paths)
	if err != nil {
		t.Fatalf("UpdateRepos failed: %v", err)
	}
	if len(results) != 1 || results[0].PackageCount != 2 {
		t.Fatalf("unexpected update results: %#v", results)
	}

	matches, err := SearchPackages(paths, "HELLO")
	if err != nil || len(matches) != 1 || matches[0].Package.Name != "hello-astryn" {
		t.Fatalf("unexpected search matches: %#v, err=%v", matches, err)
	}

	// Download and verify cache hit
	cached1, _, err := DownloadPackage(paths, "hello-astryn")
	if err != nil {
		t.Fatalf("DownloadPackage failed: %v", err)
	}
	cached2, _, err := DownloadPackage(paths, "hello-astryn")
	if err != nil || cached1 != cached2 {
		t.Fatalf("expected cached package reuse, got %s vs %s (%v)", cached1, cached2, err)
	}

	// Install hello-astryn into disposable root -> should auto-install base-lib first!
	targetRoot := filepath.Join(base, "target-root")
	if err := os.Mkdir(targetRoot, 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("APM_TEST_ARCH", "x86_64")
	installedNow, err := InstallFromStore(targetRoot, "hello-astryn", paths)
	if err != nil {
		t.Fatalf("InstallFromStore failed: %v", err)
	}
	if len(installedNow) != 2 || installedNow[0].Name != "base-lib" || installedNow[1].Name != "hello-astryn" {
		t.Fatalf("expected [base-lib, hello-astryn], got %#v", installedNow)
	}

	// Removing base-lib while hello-astryn depends on it must fail
	if err := Remove(targetRoot, "base-lib"); err == nil {
		t.Fatal("expected reverse-dependency removal block")
	}
	if err := Remove(targetRoot, "hello-astryn"); err != nil {
		t.Fatal(err)
	}
	if err := Remove(targetRoot, "base-lib"); err != nil {
		t.Fatal(err)
	}
}

func TestDownloadRejectsTamperedHashAndTruncatedBody(t *testing.T) {
	base := t.TempDir()
	repoDir := filepath.Join(base, "repo")
	if err := os.MkdirAll(repoDir, 0755); err != nil {
		t.Fatal(err)
	}
	pkg := buildTestPkg(t, base, "bad-hash", "1.0.0", "noarch", nil, "/usr/bin/bad-hash", "original\n")
	destPkg := filepath.Join(repoDir, filepath.Base(pkg))
	if err := os.Rename(pkg, destPkg); err != nil {
		t.Fatal(err)
	}
	priv := filepath.Join(base, "repo.key")
	pub := filepath.Join(base, "repo.pub")
	if _, err := GenerateKeyPair(priv, pub); err != nil {
		t.Fatal(err)
	}
	if _, err := GenerateRepoIndex(repoDir, "astryn", "", DefaultRepoTTL); err != nil {
		t.Fatal(err)
	}
	if err := SignFile(filepath.Join(repoDir, "repository.json"), priv, filepath.Join(repoDir, "repository.json.sig")); err != nil {
		t.Fatal(err)
	}

	// Tamper with the .apkg on the server after signing the index
	if err := os.WriteFile(destPkg, []byte("truncated"), 0644); err != nil {
		t.Fatal(err)
	}

	srv := httptest.NewServer(http.FileServer(http.Dir(repoDir)))
	defer srv.Close()

	paths := testStorePaths(t, base)
	if err := AddRepo(paths, "astryn", srv.URL, pub, true); err != nil {
		t.Fatal(err)
	}
	if _, err := UpdateRepos(paths); err != nil {
		t.Fatal(err)
	}
	if _, _, err := DownloadPackage(paths, "bad-hash"); err == nil {
		t.Fatal("expected tampered/truncated download to be rejected")
	}
}

func TestResolverDetectsCyclesAndWrongArch(t *testing.T) {
	avail := []RepoPackageResult{
		{Package: RepoPackage{Name: "pkg-a", Version: "1", Release: "1", Architecture: "noarch", Dependencies: []string{"pkg-b"}, RelativePath: "a.apkg", Size: 10, SHA256: strings.Repeat("a", 64)}},
		{Package: RepoPackage{Name: "pkg-b", Version: "1", Release: "1", Architecture: "noarch", Dependencies: []string{"pkg-a"}, RelativePath: "b.apkg", Size: 10, SHA256: strings.Repeat("b", 64)}},
		{Package: RepoPackage{Name: "arm-only", Version: "1", Release: "1", Architecture: "arm64", RelativePath: "arm.apkg", Size: 10, SHA256: strings.Repeat("c", 64)}},
	}
	if _, err := ResolveInstallOrder("pkg-a", nil, avail); err == nil || !strings.Contains(err.Error(), "cycle") {
		t.Fatalf("expected dependency cycle error, got: %v", err)
	}
	t.Setenv("APM_TEST_ARCH", "x86_64")
	if _, err := selectCompatiblePackage("arm-only", avail); err == nil {
		t.Fatal("expected wrong architecture error")
	}
}

func TestSafeRepoRelativePathRejectsTraversal(t *testing.T) {
	for _, bad := range []string{"", "/etc/passwd.apkg", "../evil.apkg", "a/../../evil.apkg", "not-an-archive.tar"} {
		if err := safeRepoRelativePath(bad); err == nil {
			t.Fatalf("expected unsafe path %q to be rejected", bad)
		}
	}
}
