package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/EllieBytes/scurryfunge"
)

func recipieByName(in string, name string) (scurryfunge.Recipie, error) {
	also := filepath.Join(in, name+".toml")

	path := filepath.Join(in, "*.toml")
	matches, err := filepath.Glob(path)

	if err != nil {
		return scurryfunge.Recipie{}, err
	}

	for _, match := range matches {
		rcp, err := scurryfunge.LoadRecipie(match)

		if err != nil {
			continue
		}

		if rcp.Name == name {
			return rcp, nil
		}
	}

	if _, err := os.Stat(also); err == nil {
		return scurryfunge.LoadRecipie(also)
	}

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
