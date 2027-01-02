package scaffold

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Destination returns the absolute app directory and the initializer's relative target.
func Destination(root, name string) (string, string, error) {
	if len(name) > maxProjectNameLength || !projectName.MatchString(name) || windowsDeviceName.MatchString(name) {
		return "", "", fmt.Errorf("invalid project name %q: use a portable npm name with lowercase letters, digits, and single hyphens", name)
	}
	target := filepath.Join(appParent(root), name)
	destination, err := filepath.Abs(filepath.Join(root, target))
	return destination, target, err
}

func appParent(root string) string {
	module, err := os.ReadFile(filepath.Join(root, goModuleFile))
	if err != nil {
		return "."
	}
	fields := strings.Fields(string(module))
	if len(fields) >= 2 && fields[0] == "module" && fields[1] == crakeModulePath {
		return LocalTestAppsDir
	}
	return "."
}
