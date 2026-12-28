package script

import (
	"strings"
	"testing"
)

func TestHelp(t *testing.T) {
	help := Help()
	for _, o := range ops {
		if !strings.Contains(help, "\n  "+o.usage+"\n") {
			t.Errorf("help does not list %q", o.usage)
		}
	}
	for _, example := range []string{SymmetricExample, animationExample} {
		if !strings.Contains(help, example) {
			t.Error("help is missing an example")
		}
		if _, err := Run([]byte(example)); err != nil {
			t.Error(err)
		}
	}
}
