package main

import (
	"bytes"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// output runs a command that should succeed and returns what it printed.
func output(t *testing.T, args ...string) string {
	t.Helper()
	var stdout, stderr bytes.Buffer
	if code := run(args, &stdout, &stderr); code != exitOK {
		t.Fatalf("%v: exit %d: %s", args, code, stderr.String())
	}
	return stdout.String()
}

func TestCommandHelp(t *testing.T) {
	for _, cmd := range commands {
		long := output(t, "help", cmd.name)
		if cmd.help == "" || long != output(t, cmd.name, "-h") || !strings.Contains(long, cmd.usage) {
			t.Errorf("%s: help and -h should print the same usage and text, got %q", cmd.name, long)
		}
	}
}

func TestUnknownTopicListsTopics(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"help", "nope"}, &stdout, &stderr)
	if want := "topics: format, script, new, build, render, preview, tile, show"; code != exitUsage || !strings.Contains(stderr.String(), want) {
		t.Errorf("exit %d, stderr %q", code, stderr.String())
	}
}

// SKILL.md sends the reader to the built-in help, so check that every topic it
// names exists.
func TestSkill(t *testing.T) {
	data, err := os.ReadFile("../../SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	skill := string(data)
	for _, topic := range []string{"script", "format"} {
		if !strings.Contains(skill, "`motes help "+topic+"`") {
			t.Errorf("SKILL.md does not point to the %s help", topic)
		}
	}
	for _, match := range regexp.MustCompile("`motes help ([a-z]+)").FindAllStringSubmatch(skill, -1) {
		if !slices.Contains(topics(), match[1]) {
			t.Errorf("SKILL.md names a help topic that does not exist: %q", match[1])
		}
	}
}
