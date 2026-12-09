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
	"flag"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/EllieBytes/scurryfunge"
)

var (
	version string = "dev"
	commit  string = "none"
	date    string = "unknow"
)

func printVersion() {
	fmt.Printf("Scurryfunge %s released: %s\n", version, date)

	fmt.Print("Scurryfunge Copyright (C) 2026 Ellie Johnston\n\n")
	fmt.Println("This program comes with ABSOLUTELY NO WARRANTY")
	fmt.Println("This is free software, and you are welcome to redistribute it under certain conditions")
	fmt.Print("See `https://www.gnu.org/licenses/gpl-3.0.html' for details.\n\n")
}

func main() {
	configPath := flag.String("config", "/etc/scurryfunge", "Path to the recipies folder.")
	flag.StringVar(configPath, "C", "/etc/scurryfunge", "shorthand for --config")

	wipeGroup := flag.NewFlagSet("wipe", flag.ExitOnError)
	dangerAccepted := wipeGroup.Bool("yes", false, "Run any `dangerous` recipies without asking.")
	wipeGroup.BoolVar(dangerAccepted, "v", false, "shorthand for --yes")

	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelWarn,
	}))

	slog.SetDefault(logger)

	slog.Info(fmt.Sprintf("Starting scurryfunge v%s at", version))
	abs, _ := filepath.Abs(*configPath)
	slog.Info(fmt.Sprintf("Current configuration path `%s'", abs))

	switch flag.Arg(0) {
	case "list":
		if flag.Arg(1) != "" {
			listRecipies(flag.Arg(1))
		} else {
			listRecipies(*configPath)
		}

		os.Exit(0)
	case "wipe":
		wipeGroup.Parse(flag.Args())
		var recipie scurryfunge.Recipe
		if flag.Arg(1) == "" {
			rcp, err := recipieByName(*configPath, "default")
			if err != nil {
				fmt.Printf("ERROR: %s\n", err)
				os.Exit(1)
			}

			recipie = rcp
		} else {
			rcp, err := recipieByName(*configPath, flag.Arg(1))
			if err != nil {
				fmt.Printf("ERROR: %s\n", err)
				os.Exit(1)
			}

			recipie = rcp
		}

		if !*dangerAccepted && recipie.Dangerous {
			yes := ""
			fmt.Printf("%s is labeled as dangerous, continue anyway [(y)es/(N)o] ", recipie.Name)
			if n, err := fmt.Scanln(&yes); n > 0 && err == nil {
				if yes == "y" || yes == "yes" {
					goto ok
				}

				os.Exit(0)
			} else {
				os.Exit(0)
			}
		}

	ok:

		if err := recipie.Execute(); err != nil {
			panic(err)
		}

		os.Exit(0)
	case "help":
		flag.Usage()
		os.Exit(0)
	case "test":
		var recipie scurryfunge.Recipe
		if flag.Arg(1) == "" {
			rcp, err := recipieByName(*configPath, "default")
			if err != nil {
				slog.Error(err.Error())
				os.Exit(1)
			}

			recipie = rcp
		} else {
			rcp, err := recipieByName(*configPath, flag.Arg(1))
			if err != nil {
				slog.Error(err.Error())
				os.Exit(1)
			}

			recipie = rcp
		}

		if err := recipie.ExecuteDryRun(); err != nil {
			panic(err)
		}
	case "version":
		printVersion()
		os.Exit(0)
	case "":
		printVersion()
		flag.Usage()
		os.Exit(1)
	default:
		slog.Info("No argument specified, running in `wipe' mode by default.")
		var recipe scurryfunge.Recipe
		rcp, err := recipieByName(*configPath, flag.Arg(0))
		if err != nil {
			slog.Error(err.Error())
			os.Exit(1)
		}

		recipe = rcp
		if rcp.Dangerous {
			slog.Error(fmt.Sprintf("Will not execute dangerous recipie `%s' in default mode. please explicitly run in wipe mode\n", rcp.Name))
			os.Exit(1)
		}

		if err := recipe.Execute(); err != nil {
			panic(err)
		}

		os.Exit(0)
	}
}
