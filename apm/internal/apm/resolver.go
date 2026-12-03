package apm

import (
	"fmt"
	"strings"
)

// ResolveInstallOrder resolves targetName and any uninstalled dependencies from
// available verified repository packages, returning them in topological install
// order (dependencies before dependents) while detecting cycles and missing deps.
func ResolveInstallOrder(targetName string, installed []InstalledRecord, available []RepoPackageResult) ([]RepoPackageResult, error) {
	if err := validateName(targetName); err != nil {
		return nil, err
	}

	installedSet := make(map[string]bool, len(installed))
	for _, rec := range installed {
		installedSet[rec.Metadata.Name] = true
	}
	if installedSet[targetName] {
		return nil, fmt.Errorf("package %s is already installed; upgrades are not supported in APM 0.2", targetName)
	}

	const (
		unvisited = 0
		visiting  = 1
		visited   = 2
	)
	state := make(map[string]int)
	var stack []string
	var order []RepoPackageResult

	var visit func(name string) error
	visit = func(name string) error {
		if installedSet[name] {
			return nil
		}
		switch state[name] {
		case visited:
			return nil
		case visiting:
			cycle := append(append([]string(nil), stack...), name)
			return fmt.Errorf("dependency cycle detected: %s", strings.Join(cycle, " -> "))
		}

		pkgRes, err := selectCompatiblePackage(name, available)
		if err != nil {
			return err
		}

		state[name] = visiting
		stack = append(stack, name)
		for _, dep := range pkgRes.Package.Dependencies {
			if err := visit(dep); err != nil {
				return err
			}
		}
		stack = stack[:len(stack)-1]
		state[name] = visited
		order = append(order, pkgRes)
		return nil
	}

	if err := visit(targetName); err != nil {
		return nil, err
	}
	return order, nil
}
