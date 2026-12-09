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

package scurryfunge_test

import (
	"crypto/rand"
	"fmt"
	"os"
	"testing"
	"testing/synctest"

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

	const fileCount int = 300
	const fileSize int = 16384

	buf := make([]byte, fileSize)

	for i := range fileCount {
		f, err := os.Create(fmt.Sprintf("a-%d.bin", i))

		if err != nil {
			t.Fatal(err)
		}

		if _, err := rand.Read(buf); err != nil {
			t.Fatal(err)
		}

		if _, err := f.Write(buf); err != nil {
			f.Close()
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
	}

	synctest.Test(t, func(t *testing.T) {
		if err := recipe.Execute(); err != nil {
			t.Error(err)
		}
	})

	entries, err := os.ReadDir(tmp)
	if err != nil {
		t.Error("Couldn't read back `tmp`")
	}

	if len(entries) == 300 {
		t.Errorf("Noting was removed!!!")
	}

	t.Log("300 files in.")
	t.Logf("%d files remain.", len(entries))
}
