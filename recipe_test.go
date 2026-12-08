package scurryfunge_test

import (
	"os"
	"testing"

	"github.com/EllieBytes/scurryfunge"
)

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func TestLoadRecipie(t *testing.T) {
	recipe, err := scurryfunge.LoadRecipe("./test/test.toml")

	if err != nil {
		t.Error(err)
	}

	if recipe.Name != "test" {
		t.Errorf("Name is not `test`, got %s", recipe.Name)
	}

	if recipe.Passes != 4 {
		t.Errorf("Passes is not `4`, got %d", recipe.Passes)
	}
}

func TestExecRecipie(t *testing.T) {
	recipe, err := scurryfunge.LoadRecipe("./test/test.toml")

	if err != nil {
		t.Error(err)
	}

	tmp := t.TempDir()
	t.Chdir(tmp)

	os.Create("./a")
	os.Create("./b")
	os.Create("./tests1")
	os.Create("./test(icles)")

	if err := recipe.Execute(); err != nil {
		t.Error(err)
	}

	if exists("./a") || exists("./b") || exists("./tests1") || exists("./test(icles)") {
		t.Error("recipie failed to remove all files")
	}
}
