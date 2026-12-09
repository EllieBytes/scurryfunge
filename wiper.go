/* Scurryfunge - A fast, parallel, secure wiping tool.
* Copyright (C) 2026 Ellie Johnston
*
* This program is free software: you can redistribute it and/or modify
* it under the terms of the GNU General Public License as published by
* the Free Software Foundation, either version 3 of the License, or
* (at your option) any later version.
*
* This program is distributed in the hope that it will be useful,
* but WITHOUT ANY WARRANTY; without even the implied warranty of
* MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
* GNU General Public License for more details.
*
* You should have received a copy of the GNU General Public License
* along with this program.  If not, see <https://www.gnu.org/licenses/>.
 */

package scurryfunge

import (
	"crypto/rand"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"golang.org/x/sync/errgroup"
)

func WipeFile(path string, passes int) error {
	info, err := os.Stat(path)

	if err != nil {
		return err
	}

	if info.IsDir() {
		return fmt.Errorf("Path `%s` is a directory, cannot wipe as file.", path)
	}

	size := info.Size()

	file, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		return err
	}

	for range passes {
		if _, err := file.Seek(0, io.SeekStart); err != nil {
			return err
		}

		if _, err := io.CopyN(file, rand.Reader, size); err != nil {
			return err
		}

		if err := file.Sync(); err != nil {
			return err
		}
	}

	if err := file.Close(); err != nil {
		return err
	}

	return os.Remove(path)
}

func WipeDirectory(root string, passes, depth int) error {
	var dirs []string
	var g errgroup.Group

	cleanRoot := filepath.Clean(root)
	rootDepth := strings.Count(cleanRoot, string(filepath.Separator))
	err := filepath.WalkDir(root, func(path string, dent fs.DirEntry, err error) error {
		if err != nil {
			return err // return fs.SkipDir instead maybe?
		}

		curDepth := strings.Count(path, string(filepath.Separator)) - rootDepth

		if dent.IsDir() {
			if curDepth >= depth {
				return fs.SkipDir
			}

			dirs = append(dirs, path)
			return nil
		}

		g.Go(func() error {
			return WipeFile(path, passes)
		})

		return nil
	})

	if err != nil {
		return nil
	}

	if err := g.Wait(); err != nil {
		return err
	}

	for _, dir := range slices.Backward(dirs) {
		if err := os.Remove(dir); err != nil {
			return err
		}
	}

	return nil
}

func WipePath(path string, passes, depth int) error {
	info, err := os.Stat(path)

	if err != nil {
		return err
	}

	if info.IsDir() {
		return WipeDirectory(path, passes, depth)
	}

	return WipeFile(path, passes)
}

func Wipe(path string, passes, depth int) error {
	matches, err := filepath.Glob(path)
	slog.Info(fmt.Sprintf("Found %d matches!\n", len(matches)))
	start := time.Now()

	if err != nil {
		return err
	}

	var g errgroup.Group

	for _, match := range matches {
		slog.Info(fmt.Sprintf("`%s'. passes: %d max_depth: %d\n", match, passes, depth))
		g.Go(func() error { return WipePath(match, passes, depth) }) // NOTE: This may be creating a wasted goroutine which can be a problem for lots of matches.
	}

	r := g.Wait()

	slog.Info(fmt.Sprintf("Wiped %d files, took %f seconds.", len(matches), time.Since(start).Seconds()))

	return r
}
