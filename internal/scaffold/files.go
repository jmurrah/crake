package scaffold

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// RequireNodeApp checks that the generated app has a regular package.json file.
func RequireNodeApp(destination string) error {
	info, err := os.Stat(filepath.Join(destination, appPackageFile))
	if err != nil {
		return fmt.Errorf("check generated app: %w", err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("expected %s in the generated app at %s", appPackageFile, destination)
	}
	return nil
}

// WriteStarterFile publishes complete files exclusively, so retries can reuse matching files.
func WriteStarterFile(destination, name, contents string) error {
	path := filepath.Join(destination, name)
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, scaffoldDirMode); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, starterTempPrefix)
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, writeErr := file.WriteString(contents)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return err
	}
	if err := os.Link(file.Name(), path); err != nil {
		if errors.Is(err, os.ErrExist) {
			info, statErr := os.Lstat(path)
			if statErr != nil {
				return statErr
			}
			if !info.Mode().IsRegular() {
				return fmt.Errorf("expected regular file: %s", path)
			}
			current, readErr := os.ReadFile(path)
			if readErr != nil {
				return readErr
			}
			if string(current) == contents {
				return nil
			}
			return fmt.Errorf("existing file differs: %s", path)
		}
		return err
	}
	return nil
}
