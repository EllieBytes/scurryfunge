package scurryfunge

import (
	"cmp"
	"fmt"
	"log/slog"
	"math"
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

type Recipie struct {
	Name        string `toml:"name"`
	Description string `toml:"description"`
	Dangerous   bool   `toml:"dangerous"`
	Priority    int    `toml:"priority"`
	Passes      int    `toml:"passes"`

	Targets []Target `toml:"targets"`
}

type rawRecipie struct {
	Name        string `toml:"name"`
	Description string `toml:"description"`
	Dangerous   bool   `toml:"dangerous"`
	Priority    int    `toml:"priority"`
	Passes      int    `toml:"passes"`

	Targets []toml.Primitive `toml:"targets"`
}

func DefaultRecipie() Recipie {
	return Recipie{
		Name:        "",
		Description: "",
		Dangerous:   false,
		Priority:    100,
		Passes:      3,
		Targets:     nil,
	}
}

func (t *Target) Execute(parent *Recipie) {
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

func (t *Target) ExecuteDryRun(parent *Recipie) {
	fmt.Printf("[DRY RUN] Target %s:\n", t.ID)
	if t.Message != "" {
		fmt.Println(t.Message)
	}

	for _, path := range t.Paths {
		var passes, depth int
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

		slog.Info(fmt.Sprintf("`%s'. passes: %d max_depth: %d priority: %d\n", path, passes, depth, t.Priority))
	}
}

func (r *Recipie) Execute() error {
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

func (r *Recipie) ExecuteDryRun() error {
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

func LoadRecipie(path string) (Recipie, error) {
	rawRecipie := rawRecipie{}
	md, err := toml.DecodeFile(path, &rawRecipie)

	if err != nil {
		return Recipie{}, err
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
