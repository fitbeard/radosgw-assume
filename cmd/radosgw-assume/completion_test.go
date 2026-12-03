package main

import (
	"bytes"
	"os/exec"
	"strings"
	"testing"
)

func TestParseCompletionShell(t *testing.T) {
	for _, test := range []struct {
		input   string
		want    completionShell
		wantErr bool
	}{
		{input: "bash", want: completionShellBash},
		{input: "BASH", want: completionShellBash},
		{input: "zsh", want: completionShellZsh},
		{input: "fish", want: completionShellFish},
		{input: "powershell", wantErr: true},
		{input: "", wantErr: true},
	} {
		got, err := parseCompletionShell(test.input)
		if (err != nil) != test.wantErr {
			t.Errorf("parseCompletionShell(%q) error = %v, wantErr %v", test.input, err, test.wantErr)
		}
		if got != test.want {
			t.Errorf("parseCompletionShell(%q) = %q, want %q", test.input, got, test.want)
		}
	}
}

func TestFprintCompletionScript(t *testing.T) {
	tests := []struct {
		shell   completionShell
		markers []string
	}{
		{
			shell: completionShellBash,
			markers: []string{
				"complete -F _radosgw_assume_completions radosgw-assume",
				"radosgw-assume __complete-profiles",
				"posix fish dotenv json",
				"doctor",
				"status",
				"completion",
			},
		},
		{
			shell: completionShellZsh,
			markers: []string{
				"#compdef radosgw-assume",
				"compdef _radosgw_assume radosgw-assume",
				"radosgw-assume __complete-profiles",
				"(posix fish dotenv json)",
				"doctor",
				"status",
				"completion",
			},
		},
		{
			shell: completionShellFish,
			markers: []string{
				"complete -c radosgw-assume",
				"radosgw-assume __complete-profiles",
				"posix fish dotenv json",
				"doctor",
				"status",
				"completion",
			},
		},
	}

	for _, test := range tests {
		t.Run(string(test.shell), func(t *testing.T) {
			var out bytes.Buffer
			if err := fprintCompletionScript(&out, test.shell); err != nil {
				t.Fatalf("fprintCompletionScript(%s) error = %v", test.shell, err)
			}
			script := out.String()
			for _, marker := range test.markers {
				if !strings.Contains(script, marker) {
					t.Errorf("%s completion script missing %q", test.shell, marker)
				}
			}
		})
	}
}

func TestCompletionScriptsSyntax(t *testing.T) {
	shells := []struct {
		shell completionShell
		bin   string
		args  []string
	}{
		{shell: completionShellBash, bin: "bash", args: []string{"-n"}},
		{shell: completionShellZsh, bin: "zsh", args: []string{"-n"}},
		{shell: completionShellFish, bin: "fish", args: []string{"-n"}},
	}

	for _, tc := range shells {
		t.Run(string(tc.shell), func(t *testing.T) {
			path, err := exec.LookPath(tc.bin)
			if err != nil {
				t.Skipf("%s not installed in test environment", tc.bin)
			}
			var script bytes.Buffer
			if err := fprintCompletionScript(&script, tc.shell); err != nil {
				t.Fatalf("fprintCompletionScript(%s) error = %v", tc.shell, err)
			}
			cmd := exec.Command(path, tc.args...)
			cmd.Stdin = &script
			if output, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("%s %v failed: %v\n%s", tc.bin, tc.args, err, output)
			}
		})
	}
}
