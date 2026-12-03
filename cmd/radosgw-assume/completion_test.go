package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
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

func TestBashCompletionBehavior(t *testing.T) {
	bashPath, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash not installed")
	}

	runBashComplete := func(t *testing.T, words []string, cword int) []string {
		t.Helper()
		var script bytes.Buffer
		if err := fprintCompletionScript(&script, completionShellBash); err != nil {
			t.Fatalf("fprintCompletionScript(bash) error = %v", err)
		}
		var quoted []string
		for _, w := range words {
			quoted = append(quoted, "'"+strings.ReplaceAll(w, "'", `'\''`)+"'")
		}
		harness := script.String() + "\n" +
			"COMP_WORDS=(" + strings.Join(quoted, " ") + ")\n" +
			"COMP_CWORD=" + strconv.Itoa(cword) + "\n" +
			"_radosgw_assume_completions\n" +
			"printf '%s\\n' \"${COMPREPLY[@]}\"\n"
		cmd := exec.Command(bashPath)
		cmd.Stdin = strings.NewReader(harness)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("bash completion harness failed: %v\n%s", err, out)
		}
		var results []string
		for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
			if line != "" {
				results = append(results, line)
			}
		}
		return results
	}

	contains := func(items []string, target string) bool {
		for _, item := range items {
			if item == target {
				return true
			}
		}
		return false
	}

	t.Run("first argument offers subcommands and root flags", func(t *testing.T) {
		got := runBashComplete(t, []string{"radosgw-assume", ""}, 1)
		if !contains(got, "shell") || !contains(got, "--profile") {
			t.Errorf("first-arg completions = %v, want shell and --profile", got)
		}
	})

	t.Run("flags before subcommand do not offer subcommands", func(t *testing.T) {
		got := runBashComplete(t, []string{"radosgw-assume", "--profile", "sunrise", ""}, 3)
		if contains(got, "shell") || contains(got, "exec") {
			t.Errorf("completions after --profile should not suggest subcommands: %v", got)
		}
		if !contains(got, "--qr") || !contains(got, "--format") {
			t.Errorf("completions after --profile missing export flags: %v", got)
		}
	})

	t.Run("shell subcommand completes --qr and --no-prompt after -p", func(t *testing.T) {
		got := runBashComplete(t, []string{"radosgw-assume", "shell", "-p", "sunrise", "--"}, 4)
		if !contains(got, "--qr") || !contains(got, "--no-prompt") {
			t.Errorf("shell completions after -p = %v, want --qr and --no-prompt", got)
		}
		if contains(got, "--format") || contains(got, "shell") {
			t.Errorf("shell completions unexpectedly included %v", got)
		}
	})

	t.Run("cache clear completes -p without repeating subcommands", func(t *testing.T) {
		got := runBashComplete(t, []string{"radosgw-assume", "cache", "clear", ""}, 3)
		if !contains(got, "-p") || !contains(got, "--profile") {
			t.Errorf("cache clear completions = %v, want -p and --profile", got)
		}
		if contains(got, "status") || contains(got, "clear") {
			t.Errorf("cache clear completions unexpectedly repeated subcommands: %v", got)
		}
	})
}

func TestZshFpathAutoload(t *testing.T) {
	zshPath, err := exec.LookPath("zsh")
	if err != nil {
		t.Skip("zsh not installed")
	}

	fpathDir := t.TempDir()
	compFile := filepath.Join(fpathDir, "_radosgw-assume")
	var script bytes.Buffer
	if err := fprintCompletionScript(&script, completionShellZsh); err != nil {
		t.Fatalf("fprintCompletionScript(zsh) error = %v", err)
	}
	if err := os.WriteFile(compFile, script.Bytes(), 0o644); err != nil {
		t.Fatalf("WriteFile(%q) error = %v", compFile, err)
	}

	zcompdump := filepath.Join(t.TempDir(), "zcompdump")
	zshCode := `
fpath=($1 $fpath)
autoload -Uz compinit
compinit -i -d $2
print "BEFORE:${_comps[radosgw-assume]}"
_arguments() { print "FIRST_CALL_OK"; }
_describe() { :; }
CURRENT=2
words=(radosgw-assume "")
_radosgw-assume
print "AFTER:${_comps[radosgw-assume]}"
`
	cmd := exec.Command(zshPath, "-f", "-c", zshCode, "--", fpathDir, zcompdump)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("zsh fpath autoload test failed: %v\n%s", err, out)
	}
	got := string(out)
	for _, want := range []string{
		"BEFORE:_radosgw-assume",
		"FIRST_CALL_OK",
		"AFTER:_radosgw_assume",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("zsh fpath autoload output missing %q:\n%s", want, got)
		}
	}
}
