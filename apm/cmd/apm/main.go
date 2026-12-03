package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/nilarpan-dev/astryn-linux/apm/internal/apm"
)

const version = "0.2.0-dev"

func usage() {
	fmt.Fprintf(os.Stderr, `APM — Astryn Package Manager %s

Usage:
  apm version
  apm build    --root STAGING_DIR --spec package-spec.json --output FILE.apkg
  apm verify   FILE.apkg
  apm info     (FILE.apkg | PACKAGE_NAME)
  apm install  --root TEST_ROOT (FILE.apkg | PACKAGE_NAME)
  apm remove   --root TEST_ROOT PACKAGE_NAME
  apm list     --root TEST_ROOT

Repository & Online Commands:
  apm update
  apm search   [QUERY]
  apm download PACKAGE_NAME
  apm repo add    NAME URL --pubkey PUB_KEY [--allow-insecure-http]
  apm repo remove NAME
  apm repo list
  apm repo index  --dir REPO_DIR [--name NAME] [--base-url URL] [--ttl 168h]
  apm repo keygen --private PRIV_KEY --public PUB_KEY
  apm repo sign   --index repository.json --key PRIV_KEY [--output repository.json.sig]
  apm repo verify --index repository.json --sig repository.json.sig --pubkey PUB_KEY

Safety: APM %s only installs/removes packages inside an explicit test root.
The system root (/) is intentionally rejected.
`, version, version)
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "version":
		fmt.Printf("APM %s (%s/%s)\n", version, runtime.GOOS, runtime.GOARCH)
		return
	case "build":
		err = runBuild(os.Args[2:])
	case "verify":
		err = runVerify(os.Args[2:])
	case "info":
		err = runInfo(os.Args[2:])
	case "install":
		err = runInstall(os.Args[2:])
	case "remove":
		err = runRemove(os.Args[2:])
	case "list":
		err = runList(os.Args[2:])
	case "update":
		err = runUpdate(os.Args[2:])
	case "search":
		err = runSearch(os.Args[2:])
	case "download":
		err = runDownload(os.Args[2:])
	case "repo":
		err = runRepo(os.Args[2:])
	case "help", "--help", "-h":
		usage()
		return
	default:
		usage()
		err = fmt.Errorf("unknown command %q", os.Args[1])
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "apm:", err)
		os.Exit(1)
	}
}

func storeFlags(fs *flag.FlagSet) *apm.StorePaths {
	d := apm.DefaultStorePaths()
	p := &apm.StorePaths{}
	fs.StringVar(&p.ConfigDir, "config-dir", d.ConfigDir, "APM configuration directory")
	fs.StringVar(&p.CacheDir, "cache-dir", d.CacheDir, "APM cache directory")
	fs.StringVar(&p.StateDir, "state-dir", d.StateDir, "APM state directory")
	return p
}

// parseFlagsAnywhere reorders flags before positional arguments so Go's flag.FlagSet
// accepts flags both before and after positional arguments (e.g. `apm repo add NAME URL --pubkey KEY`).
func parseFlagsAnywhere(fs *flag.FlagSet, args []string) error {
	var flags, pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			pos = append(pos, args[i+1:]...)
			break
		}
		if strings.HasPrefix(a, "-") && len(a) > 1 {
			flags = append(flags, a)
			if !strings.Contains(a, "=") {
				name := strings.TrimLeft(a, "-")
				if f := fs.Lookup(name); f != nil {
					if bf, ok := f.Value.(interface{ IsBoolFlag() bool }); !ok || !bf.IsBoolFlag() {
						if i+1 < len(args) {
							flags = append(flags, args[i+1])
							i++
						}
					}
				}
			}
			continue
		}
		pos = append(pos, a)
	}
	return fs.Parse(append(flags, pos...))
}

func rootFlag(fs *flag.FlagSet) *string {
	return fs.String("root", "", "explicit test installation root (required; / is blocked)")
}

func runBuild(args []string) error {
	fs := flag.NewFlagSet("build", flag.ContinueOnError)
	root := fs.String("root", "", "package staging root (required)")
	spec := fs.String("spec", "", "package specification JSON (required)")
	output := fs.String("output", "", "output .apkg path (required)")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *root == "" || *spec == "" || *output == "" || fs.NArg() != 0 {
		return errors.New("build requires --root, --spec and --output")
	}
	meta, err := apm.Build(*root, *spec, *output)
	if err != nil {
		return err
	}
	fmt.Printf("Built %s-%s-%s-%s.apkg\n", meta.Name, meta.Version, meta.Release, meta.Architecture)
	fmt.Printf("Files recorded: %d\n", len(meta.Files))
	fmt.Printf("Output: %s\n", *output)
	return nil
}

func runVerify(args []string) error {
	if len(args) != 1 {
		return errors.New("usage: apm verify FILE.apkg")
	}
	meta, err := apm.Verify(args[0])
	if err != nil {
		return err
	}
	fmt.Printf("OK: %s %s-%s (%s); %d payload entries verified\n", meta.Name, meta.Version, meta.Release, meta.Architecture, len(meta.Files))
	return nil
}

func runInfo(args []string) error {
	fs := flag.NewFlagSet("info", flag.ContinueOnError)
	paths := storeFlags(fs)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return errors.New("usage: apm info (FILE.apkg | PACKAGE_NAME)")
	}
	target := fs.Arg(0)
	if strings.HasSuffix(target, ".apkg") || strings.ContainsRune(target, '/') {
		meta, err := apm.ReadMetadata(target)
		if err != nil {
			return err
		}
		fmt.Printf("Name:         %s\nVersion:      %s\nRelease:      %s\nArchitecture: %s\nDescription:  %s\nLicense:      %s\nDependencies: %v\nFiles:        %d\n",
			meta.Name, meta.Version, meta.Release, meta.Architecture, meta.Description, meta.License, meta.Dependencies, len(meta.Files))
		return nil
	}
	res, err := apm.FindPackage(*paths, target)
	if err != nil {
		return err
	}
	p := res.Package
	fmt.Printf("Name:         %s\nVersion:      %s\nRelease:      %s\nArchitecture: %s\nDescription:  %s\nLicense:      %s\nDependencies: %v\nSize:         %d bytes\nRepository:   %s\nDownload URL: %s/%s\nSHA-256:      %s\n",
		p.Name, p.Version, p.Release, p.Architecture, p.Description, p.License, p.Dependencies, p.Size, res.Repo.Name, res.Repo.URL, p.RelativePath, p.SHA256)
	return nil
}

func runInstall(args []string) error {
	fs := flag.NewFlagSet("install", flag.ContinueOnError)
	root := rootFlag(fs)
	paths := storeFlags(fs)
	if err := parseFlagsAnywhere(fs, args); err != nil {
		return err
	}
	if *root == "" || fs.NArg() != 1 {
		return errors.New("usage: apm install --root TEST_ROOT (FILE.apkg | PACKAGE_NAME)")
	}
	installed, err := apm.InstallFromStore(*root, fs.Arg(0), *paths)
	if err != nil {
		return err
	}
	if len(installed) == 1 {
		fmt.Printf("Package %s installed in test root.\n", installed[0].Name)
	} else {
		fmt.Printf("Installed %d packages in test root.\n", len(installed))
	}
	return nil
}

func runRemove(args []string) error {
	fs := flag.NewFlagSet("remove", flag.ContinueOnError)
	root := rootFlag(fs)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *root == "" || fs.NArg() != 1 {
		return errors.New("usage: apm remove --root TEST_ROOT PACKAGE_NAME")
	}
	if err := apm.Remove(*root, fs.Arg(0)); err != nil {
		return err
	}
	fmt.Println("Package removed from test root.")
	return nil
}

func runList(args []string) error {
	fs := flag.NewFlagSet("list", flag.ContinueOnError)
	root := rootFlag(fs)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *root == "" || fs.NArg() != 0 {
		return errors.New("usage: apm list --root TEST_ROOT")
	}
	packages, err := apm.List(*root)
	if err != nil {
		return err
	}
	if len(packages) == 0 {
		fmt.Println("No packages installed.")
		return nil
	}
	for _, p := range packages {
		fmt.Printf("%-24s %s-%s  %s\n", p.Name, p.Version, p.Release, p.Architecture)
	}
	return nil
}

func runUpdate(args []string) error {
	fs := flag.NewFlagSet("update", flag.ContinueOnError)
	paths := storeFlags(fs)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("usage: apm update")
	}
	results, err := apm.UpdateRepos(*paths)
	if err != nil {
		return err
	}
	for _, r := range results {
		fmt.Printf("Updated %-16s (%d packages, expires %s)\n", r.RepoName, r.PackageCount, r.ExpiresAt)
	}
	return nil
}

func runSearch(args []string) error {
	fs := flag.NewFlagSet("search", flag.ContinueOnError)
	paths := storeFlags(fs)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 1 {
		return errors.New("usage: apm search [QUERY]")
	}
	query := ""
	if fs.NArg() == 1 {
		query = fs.Arg(0)
	}
	matches, err := apm.SearchPackages(*paths, query)
	if err != nil {
		return err
	}
	if len(matches) == 0 {
		fmt.Println("No matching packages found.")
		return nil
	}
	for _, m := range matches {
		p := m.Package
		fmt.Printf("%-22s %-10s %-8s [%s] %s\n", p.Name, p.Version+"-"+p.Release, p.Architecture, m.Repo.Name, p.Description)
	}
	return nil
}

func runDownload(args []string) error {
	fs := flag.NewFlagSet("download", flag.ContinueOnError)
	paths := storeFlags(fs)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return errors.New("usage: apm download PACKAGE_NAME")
	}
	pkgPath, res, err := apm.DownloadPackage(*paths, fs.Arg(0))
	if err != nil {
		return err
	}
	fmt.Printf("Verified & cached %s (%s) -> %s\n", res.Package.Name, res.Package.Architecture, pkgPath)
	return nil
}

func runRepo(args []string) error {
	if len(args) < 1 {
		return errors.New("usage: apm repo <add|remove|list|index|keygen|sign|verify> ...")
	}
	switch args[0] {
	case "add":
		fs := flag.NewFlagSet("repo add", flag.ContinueOnError)
		paths := storeFlags(fs)
		pubkey := fs.String("pubkey", "", "path to repository Ed25519 public key (required)")
		insecure := fs.Bool("allow-insecure-http", false, "permit HTTP for loopback test servers only")
		if err := parseFlagsAnywhere(fs, args[1:]); err != nil {
			return err
		}
		if fs.NArg() != 2 || *pubkey == "" {
			return errors.New("usage: apm repo add NAME URL --pubkey PUB_KEY [--allow-insecure-http]")
		}
		if err := apm.AddRepo(*paths, fs.Arg(0), fs.Arg(1), *pubkey, *insecure); err != nil {
			return err
		}
		fmt.Printf("Repository %q added.\n", fs.Arg(0))
		return nil
	case "remove":
		fs := flag.NewFlagSet("repo remove", flag.ContinueOnError)
		paths := storeFlags(fs)
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if fs.NArg() != 1 {
			return errors.New("usage: apm repo remove NAME")
		}
		if err := apm.RemoveRepo(*paths, fs.Arg(0)); err != nil {
			return err
		}
		fmt.Printf("Repository %q removed.\n", fs.Arg(0))
		return nil
	case "list":
		fs := flag.NewFlagSet("repo list", flag.ContinueOnError)
		paths := storeFlags(fs)
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		repos, err := apm.ListRepos(*paths)
		if err != nil {
			return err
		}
		if len(repos) == 0 {
			fmt.Println("No repositories configured.")
			return nil
		}
		for _, r := range repos {
			fmt.Printf("%-16s %s (key: %s)\n", r.Name, r.URL, r.PublicKeyPath)
		}
		return nil
	case "index":
		fs := flag.NewFlagSet("repo index", flag.ContinueOnError)
		dir := fs.String("dir", "", "repository root directory (required)")
		name := fs.String("name", "astryn", "repository name")
		baseURL := fs.String("base-url", "", "optional repository base URL")
		ttl := fs.Duration("ttl", apm.DefaultRepoTTL, "index freshness lifetime")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if *dir == "" || fs.NArg() != 0 {
			return errors.New("usage: apm repo index --dir REPO_DIR [--name NAME] [--base-url URL] [--ttl 168h]")
		}
		idx, err := apm.GenerateRepoIndex(*dir, *name, *baseURL, *ttl)
		if err != nil {
			return err
		}
		fmt.Printf("Generated repository.json for %q (%d packages, expires %s)\n", idx.Name, len(idx.Packages), idx.ExpiresAt)
		return nil
	case "keygen":
		fs := flag.NewFlagSet("repo keygen", flag.ContinueOnError)
		priv := fs.String("private", "", "output private key path (required)")
		pub := fs.String("public", "", "output public key path (required)")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if *priv == "" || *pub == "" || fs.NArg() != 0 {
			return errors.New("usage: apm repo keygen --private PRIV_KEY --public PUB_KEY")
		}
		kf, err := apm.GenerateKeyPair(*priv, *pub)
		if err != nil {
			return err
		}
		fmt.Printf("Generated Ed25519 key pair (key_id: %s)\n", kf.KeyID)
		return nil
	case "sign":
		fs := flag.NewFlagSet("repo sign", flag.ContinueOnError)
		idxPath := fs.String("index", "", "path to repository.json (required)")
		keyPath := fs.String("key", "", "path to Ed25519 private key (required)")
		outPath := fs.String("output", "", "output signature path (defaults to <index>.sig)")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if *idxPath == "" || *keyPath == "" || fs.NArg() != 0 {
			return errors.New("usage: apm repo sign --index repository.json --key PRIV_KEY [--output repository.json.sig]")
		}
		sigOut := *outPath
		if sigOut == "" {
			sigOut = filepath.Clean(*idxPath) + ".sig"
		}
		if err := apm.SignFile(*idxPath, *keyPath, sigOut); err != nil {
			return err
		}
		fmt.Printf("Signed %s -> %s\n", *idxPath, sigOut)
		return nil
	case "verify":
		fs := flag.NewFlagSet("repo verify", flag.ContinueOnError)
		idxPath := fs.String("index", "", "path to repository.json (required)")
		sigPath := fs.String("sig", "", "path to repository.json.sig (required)")
		pubPath := fs.String("pubkey", "", "path to Ed25519 public key (required)")
		if err := fs.Parse(args[1:]); err != nil {
			return err
		}
		if *idxPath == "" || *sigPath == "" || *pubPath == "" || fs.NArg() != 0 {
			return errors.New("usage: apm repo verify --index repository.json --sig repository.json.sig --pubkey PUB_KEY")
		}
		if err := apm.VerifyFileSignature(*idxPath, *sigPath, *pubPath); err != nil {
			return err
		}
		fmt.Printf("OK: %s signature verified (%s)\n", *idxPath, time.Now().UTC().Format(time.RFC3339))
		return nil
	default:
		return fmt.Errorf("unknown repo subcommand %q", args[0])
	}
}
