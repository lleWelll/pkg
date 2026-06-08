package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: pkg <search-term>")
		os.Exit(2)
	}

	homeDir, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to resolve home directory: %v\n", err)
		os.Exit(1)
	}

	matches, err := findModules(filepath.Join(homeDir, "go", "pkg", "mod"), os.Args[1])
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to search modules: %v\n", err)
		os.Exit(1)
	}

	if len(matches) == 0 {
		fmt.Println("no modules found")
		return
	}

	for _, modulePath := range matches {
		fmt.Println(modulePath)
	}
}

func findModules(root, searchTerm string) ([]string, error) {
	searchTerm = strings.ToLower(searchTerm)
	if searchTerm == "" {
		return nil, nil
	}

	matches := make(map[string]struct{})

	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			if isPermissionError(err) {
				if entry != nil && entry.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			return err
		}

		if !entry.IsDir() {
			return nil
		}

		dirName := entry.Name()
		atVersion := strings.Index(dirName, "@v")
		if atVersion == -1 {
			return nil
		}

		packageName := dirName[:atVersion]
		decodedPackageName := unescapeModulePath(packageName)
		if !strings.Contains(strings.ToLower(decodedPackageName), searchTerm) {
			return filepath.SkipDir
		}

		modulePath, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}

		modulePath = strings.TrimSuffix(filepath.ToSlash(modulePath), dirName) + packageName
		modulePath = strings.TrimSuffix(modulePath, "/")
		matches[unescapeModulePath(modulePath)] = struct{}{}

		return filepath.SkipDir
	})
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}

	result := make([]string, 0, len(matches))
	for modulePath := range matches {
		result = append(result, modulePath)
	}

	sort.Strings(result)
	return result, nil
}

func isPermissionError(err error) bool {
	return errors.Is(err, fs.ErrPermission) || os.IsPermission(err)
}

func unescapeModulePath(modulePath string) string {
	var builder strings.Builder
	for i := 0; i < len(modulePath); i++ {
		if modulePath[i] == '!' && i+1 < len(modulePath) {
			next := modulePath[i+1]
			if next >= 'a' && next <= 'z' {
				builder.WriteByte(next - ('a' - 'A'))
				i++
				continue
			}
		}

		builder.WriteByte(modulePath[i])
	}

	return builder.String()
}
