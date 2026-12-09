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
	"cmp"
	"fmt"
	"log/slog"
	"math"
	"path/filepath"
	"slices"
	"sync"

	"github.com/BurntSushi/toml"
)

type Target struct {
	ID       string   `toml:"id"`
	Message  string   `toml:"message"`
	Depth    int      `toml:"depth"`
	Priority int      `toml:"priority"`
	Paths    []string `toml:"paths"`
	Passes   int      `toml:"passes"`
}

func DefaultTarget() Target {
	return Target{
		ID:       "",
		Message:  "",
		Depth:    -1,
		Priority: 100,
		Paths:    nil,
		Passes:   -1,
	}
}

type Recipe struct {
	Name        string `toml:"name"`
	Description string `toml:"description"`
	Dangerous   bool   `toml:"dangerous"`
	Priority    int    `toml:"priority"`
	Passes      int    `toml:"passes"`

	Targets []Target `toml:"targets"`
}

type rawRecipe struct {
	Name        string `toml:"name"`
	Description string `toml:"description"`
	Dangerous   bool   `toml:"dangerous"`
	Priority    int    `toml:"priority"`
	Passes      int    `toml:"passes"`

	Targets []toml.Primitive `toml:"targets"`
}

func DefaultRecipie() Recipe {
	return Recipe{
		Name:        "",
		Description: "",
		Dangerous:   false,
		Priority:    100,
		Passes:      3,
		Targets:     nil,
	}
}

func (t *Target) Execute(parent *Recipe) {
	if t.Message != "" {
		slog.Info(t.Message)
	}

	for _, path := range t.Paths {
		slog.Debug(fmt.Sprintf("Target: %s, wiping %s", t.ID, path))

		var passes int
		var depth int
		if t.Passes <= 0 {
			if parent.Passes <= 0 {
				passes = 3
			} else {
				passes = parent.Passes
			}
		} else {
			passes = t.Passes
		}

		if t.Depth < 0 {
			depth = math.MaxInt
		} else {
			depth = t.Depth
		}

		err := Wipe(path, passes, depth)

		if err != nil {
			slog.Error(fmt.Sprintf("Plan %s: Failed to wipe `%s' (%s)", t.ID, path, err.Error()))
		}
	}
}

func (t *Target) ExecuteDryRun(parent *Recipe) {
	var passes int

	if t.Message != "" {
		fmt.Println(t.Message)
	}

	if t.Passes <= 0 {
		if parent.Passes <= 0 {
			passes = 3
		} else {
			passes = parent.Passes
		}
	} else {
		passes = t.Passes
	}

	fmt.Printf("[DRY RUN] Target `%s'. %d passes, priority %d...\n", t.ID, passes, t.Priority)

	for _, path := range t.Paths {

		matches, err := filepath.Glob(path)
		if err != nil {
			slog.Error(err.Error())
		}

		for _, match := range matches {
			fmt.Printf("- `%s'\n", match)
		}
	}
}

func (r *Recipe) Execute() error {
	slog.Info(fmt.Sprintf("EXECUTING %s...\n", r.Name))
	if len(r.Targets) < 1 {
		slog.Warn(fmt.Sprintf("Skipping recipie %s becasue it has no entries", r.Name))
		return nil
	}

	slices.SortStableFunc(r.Targets, func(a, b Target) int {
		return cmp.Compare(a.Priority, b.Priority)
	})

	currentPrio := r.Targets[0].Priority

	var wg sync.WaitGroup
	for _, target := range r.Targets {
		if target.Priority > currentPrio {
			wg.Wait()
			currentPrio = target.Priority
		}

		wg.Go(func() { target.Execute(r) })

	}

	wg.Wait()

	return nil
}

func (r *Recipe) ExecuteDryRun() error {
	if len(r.Targets) < 1 {
		slog.Warn(fmt.Sprintf("Skipping recipie %s because it has not targets.", r.Name))
		return nil
	}

	slices.SortStableFunc(r.Targets, func(a, b Target) int {
		return cmp.Compare(a.Priority, b.Priority)
	})

	currentPrio := r.Targets[0].Priority

	var wg sync.WaitGroup

	for _, target := range r.Targets {
		if target.Priority > currentPrio {
			wg.Wait()
			currentPrio = target.Priority
		}

		wg.Go(func() { target.ExecuteDryRun(r) })
	}

	wg.Wait()

	return nil
}

func LoadRecipe(path string) (Recipe, error) {
	rawRecipie := rawRecipe{}
	md, err := toml.DecodeFile(path, &rawRecipie)

	if err != nil {
		return Recipe{}, err
	}

	recipie := DefaultRecipie()
	recipie.Name = rawRecipie.Name
	recipie.Description = rawRecipie.Description
	recipie.Dangerous = rawRecipie.Dangerous
	recipie.Passes = rawRecipie.Passes
	recipie.Priority = rawRecipie.Priority

	recipie.Targets = make([]Target, len(rawRecipie.Targets))
	for i, prim := range rawRecipie.Targets {
		tgt := DefaultTarget()

		if err := md.PrimitiveDecode(prim, &tgt); err != nil {
			return DefaultRecipie(), nil
		}

		recipie.Targets[i] = tgt
	}

	return recipie, err
}
