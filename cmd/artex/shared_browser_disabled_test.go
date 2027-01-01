package main

import (
	"flag"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestSharedBrowserDisabled(t *testing.T) {
	if os.Getenv("ARTEX_TEST_SHARED_BROWSER_CHILD") == "1" {
		flag.CommandLine = flag.NewFlagSet("artex", flag.ContinueOnError)
		os.Args = []string{"artex"}
		if os.Getenv("ARTEX_TEST_SHARED_BROWSER_FLAG") == "1" {
			os.Args = append(os.Args, "-shared-browser")
		}
		os.Exit(run())
	}
	for _, tc := range []struct {
		name, env, flag string
	}{
		{"environment", "true", "0"},
		{"flag", "false", "1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ARTEX_SHARED_BROWSER", tc.env)
			t.Setenv("ARTEX_TEST_SHARED_BROWSER_CHILD", "1")
			t.Setenv("ARTEX_TEST_SHARED_BROWSER_FLAG", tc.flag)
			cmd := exec.Command(os.Args[0], "-test.run=^TestSharedBrowserDisabled$")
			out, err := cmd.CombinedOutput()
			if err == nil || !strings.Contains(string(out), "shared browser is disabled") {
				t.Fatalf("expected startup refusal, got err=%v output=%s", err, out)
			}
		})
	}
}
