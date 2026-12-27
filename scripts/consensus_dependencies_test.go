package scripts_test

import (
	"os/exec"
	"strings"
	"testing"
)

func TestConsensusExcludesTestOnlyDependencies(t *testing.T) {
	cmd := exec.Command("go", "list", "-deps", "../consensus")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("listing production consensus dependencies: %v\n%s", err, output)
	}

	for _, dependency := range strings.Fields(string(output)) {
		switch dependency {
		case "github.com/cometbft/cometbft/internal/test",
			"github.com/cometbft/cometbft/privval":
			t.Errorf("production consensus imports test-only dependency %s", dependency)
		}
	}
}
