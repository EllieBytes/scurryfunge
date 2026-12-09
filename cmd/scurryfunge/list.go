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

package main

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"

	"github.com/EllieBytes/scurryfunge"
)

func recipieByName(in string, name string) (scurryfunge.Recipe, error) {
	also := filepath.Join(in, name+".toml")

	path := filepath.Join(in, "*.toml")
	matches, err := filepath.Glob(path)

	if err != nil {
		slog.Error("Could not glob recipie path, this is likely a fault of the user setting an invalid glob expression as the config path.")
		return scurryfunge.Recipe{}, err
	}

	for _, match := range matches {
		rcp, err := scurryfunge.LoadRecipe(match)

		if err != nil {
			slog.Warn(fmt.Sprintf("Failed to load `%s'... it likely isn't a recipie", match))
			continue
		}

		if rcp.Name == name {
			slog.Info("Resolving recipie by internal name")
			return rcp, nil
		}
	}

	if _, err := os.Stat(also); err == nil {
		slog.Info("Resolving recipie by file name")
		return scurryfunge.LoadRecipe(also)
	}

	slog.Info("Resolving recipie by file path")
	return scurryfunge.LoadRecipe(name)
}

func listRecipies(in string) {
	path := filepath.Join(in, "*.toml")
	matches, err := filepath.Glob(path)

	if err != nil {
		fmt.Println(err)
		os.Exit(0)
	}

	fmt.Printf("[Recipies in %s]\n", in)
	for _, match := range matches {
		rcp, err := scurryfunge.LoadRecipe(match)
		if err != nil {
			continue
		}

		fmt.Printf("| Recipie \"%s\"\n", rcp.Name)

		if rcp.Description != "" {
			fmt.Printf("| %s\n", rcp.Description)
		}

		for _, target := range rcp.Targets {
			var depth string
			if target.Depth < 0 {
				depth = "unlimited"
			} else {
				depth = strconv.Itoa(target.Depth)
			}

			fmt.Printf("| | Target \"%s\"\n", target.ID)
			fmt.Printf("| | - priority: %d, passes: %d, depth: %s\n", target.Priority, target.Passes, depth)
			for _, path := range target.Paths {
				fmt.Printf("| | L `%s'\n", path)
			}
		}
		fmt.Println("|")
	}
}
