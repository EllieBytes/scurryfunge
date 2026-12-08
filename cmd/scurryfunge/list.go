package main

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/EllieBytes/scurryfunge"
)

func recipieByName(in string, name string) (scurryfunge.Recipie, error) {
	also := filepath.Join(in, name+".toml")

	path := filepath.Join(in, "*.toml")
	matches, err := filepath.Glob(path)

	if err != nil {
		slog.Error("Could not glob recipie path, this is likely a fault of the user setting an invalid glob expression as the config path.")
		return scurryfunge.Recipie{}, err
	}

	for _, match := range matches {
		rcp, err := scurryfunge.LoadRecipie(match)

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
		return scurryfunge.LoadRecipie(also)
	}

	slog.Info("Resolving recipie by file path")
	return scurryfunge.LoadRecipie(name)
}

func listRecipies(in string) {
	path := filepath.Join(in, "*.toml")
	matches, err := filepath.Glob(path)

	if err != nil {
		fmt.Println(err)
		os.Exit(0)
	}

	for _, match := range matches {
		rcp, err := scurryfunge.LoadRecipie(match)
		if err != nil {
			continue
		}

		fmt.Printf("|- Recipie \"%s\"\n", rcp.Name)
		fmt.Printf("|  %s\n", rcp.Description)

		for _, target := range rcp.Targets {
			fmt.Printf("> Target \"%s\"\n", target.ID)
			fmt.Printf("> priority: %d, passes: %d, depth: %d\n", target.Priority, target.Passes, target.Depth)
			for _, path := range target.Paths {
				fmt.Printf(">- `%s'\n", path)
			}
		}
		fmt.Println("-----------------")
	}
}
