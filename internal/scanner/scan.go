// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Karan Maurya

package scanner

import (
	"dirread/internal/view"
	"os"
)

func Scan(paths []string) *view.DirTree {
	validPaths := make([]string, 0, len(paths))
	sfolder := make([][]view.CompactEntry, 0, len(paths))

	for _, dir := range paths {
		compact, err := ScanOne(dir)
		if err != nil {
			continue
		}
		validPaths = append(validPaths, dir)
		sfolder = append(sfolder, compact)
	}

	return &view.DirTree{
		Paths: validPaths,
		Dirs:  sfolder,
	}
}

func ScanOne(dir string) ([]view.CompactEntry, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	compact := make([]view.CompactEntry, 0, len(entries))
	for _, entry := range entries {
		compact = append(compact, view.CompactEntry{
			Name:  entry.Name(),
			IsDir: entry.IsDir(),
		})
	}
	// Keep your existing directory-first sorting here if scanner handles it
	return compact, nil
}
