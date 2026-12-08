# Scurryfunge.

A declarative, fast, and secure wipe tool written in Golang.

> *Scurryfunge*
>
> *- A hasty tidying of the house between the time you see the neighbour coming and the time they knock on the door.*

This project is pretty new and not super strict in its checks yet. Use it at your own risk for now.

## Features.

* Wipe plans
  * Follows a declarative plan to wipe a device. Allowing you to change priorities, random pass amounts, and specify paths.
* Parallel wipes.
  * Each file being wiped gets its own goroutine, the order of wipes are handled by changing their priority.

## Usage.

```
scurryfunge [OPTIONS...] [wipe|list|test|help] [ARGS...]

Subcommands:
  - wipe    : wipes based on a plan. Plans can be specified by absolute path, file name within the config path, or the name specified in the plan.
  - list    : lists all available plans and their targets.
  - test    : Preforms a dry run of a target.
  - help    : Prints the usage.
  - version : Prints version/licensing information

  If no subcommand is specified, it will run in `wipe` mode. however YOU CANNOT EXECUTE PLANS MARKED DANGEROUS IN THIS MODE

Options:
  -C, --config <PATH> : Path to search for plans.

Options for `wipe`:
  -y, --yes : Don't ask before wiping plans that are marked as dangerous.

```
A hasty tidying of the house between the time you see the neighbour coming and the time they knock on the door.
## Writing plans.

Plans are expressed as `.toml` files.
