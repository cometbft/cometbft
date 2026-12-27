package scripts_test

import (
	"bytes"
	"os"
	"os/exec"
	"testing"
)

func TestTrackedFileNamesPreserveTrailingCharactersOnWindows(t *testing.T) {
	if _, err := os.Stat("../.git"); os.IsNotExist(err) {
		t.Skip("checking tracked filenames requires a Git checkout")
	} else if err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command("git", "ls-files", "-z")
	cmd.Dir = ".."
	paths, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}

	for _, path := range bytes.Split(paths, []byte{0}) {
		for _, component := range bytes.Split(path, []byte{'/'}) {
			if !bytes.Equal(component, bytes.TrimRight(component, ". ")) {
				t.Errorf("tracked path %q has a component Windows would normalize", path)
			}
		}
	}
}
