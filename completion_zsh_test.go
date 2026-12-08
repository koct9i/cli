package cli

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestZshCompletionMatches(t *testing.T) {
	zsh, err := exec.LookPath(shellZsh)
	if err != nil {
		t.Skip("zsh is not installed")
	}
	if err := exec.CommandContext(t.Context(), zsh, "-f", "-c", "zmodload zsh/zpty").Run(); err != nil {
		t.Skip("zsh/zpty is not available")
	}

	const flags = "--profile:Profile\n--project:Project\n-h:Help\n"
	for _, mode := range []string{"source", "autoload"} {
		for _, tt := range []struct {
			name, input, reply, matches string
		}{
			{"flags", "test-tool -", flags, "3"},
			{"long flags", "test-tool --pro", flags, "2"},
			{"unique flag", "test-tool --prof", flags, "1"},
			{"value", "test-tool --profile de", "dev:Development\n", "1"},
		} {
			t.Run(mode+"/"+tt.name, func(t *testing.T) {
				dir := t.TempDir()
				handler := filepath.Join(dir, "handler")
				if err := os.WriteFile(handler, []byte("#!/bin/sh\nprintf '%s' \"$COMPLETION_TEST_REPLY\"\n"), 0o700); err != nil {
					t.Fatal(err)
				}
				_, script, err := generateCompletionScript(shellZsh, "test-tool", handler, false)
				if err != nil {
					t.Fatal(err)
				}
				scriptPath := filepath.Join(dir, "_test-tool")
				if err := os.WriteFile(scriptPath, []byte(script), 0o600); err != nil {
					t.Fatal(err)
				}
				resultPath := filepath.Join(dir, "matches")
				ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
				defer cancel()
				// Run the real completion system in ZLE; stubbing _describe misses
				// failures caused by the shell options used by its pattern matching.
				cmd := exec.CommandContext(ctx, zsh, "-f", "-c", `
zmodload zsh/zpty || exit
zpty cli "$COMPLETION_TEST_ZSH" -f
zpty -w cli '
if [[ "$COMPLETION_TEST_MODE" == autoload ]]; then
  fpath=("${COMPLETION_TEST_SCRIPT:h}" $fpath)
fi
autoload -Uz compinit
compinit -u -D
if [[ "$COMPLETION_TEST_MODE" == source ]]; then
  source "$COMPLETION_TEST_SCRIPT"
fi
_cli_test_complete() {
  _main_complete
  print -r -- "$compstate[nmatches]" > "$COMPLETION_TEST_RESULT"
  print -r -- "$COMPLETION_TEST_DONE"
}
zle -C cli-test-complete complete-word _cli_test_complete
bindkey "^I" cli-test-complete
'
zpty -w -n cli "$COMPLETION_TEST_INPUT"$'\t'
zpty -r cli output "*${COMPLETION_TEST_DONE}*"
zpty -d cli
`)
				cmd.Dir = dir
				cmd.Env = append(os.Environ(),
					"COMPLETION_TEST_ZSH="+zsh,
					"COMPLETION_TEST_MODE="+mode,
					"COMPLETION_TEST_SCRIPT="+scriptPath,
					"COMPLETION_TEST_REPLY="+tt.reply,
					"COMPLETION_TEST_INPUT="+tt.input,
					"COMPLETION_TEST_RESULT="+resultPath,
					"COMPLETION_TEST_DONE=__CLI_COMPLETION_DONE__",
				)
				if output, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("zsh completion: %v\n%s", err, output)
				}
				matches, err := os.ReadFile(resultPath)
				if err != nil {
					t.Fatal(err)
				}
				if got := strings.TrimSpace(string(matches)); got != tt.matches {
					t.Fatalf("completion of %q produced %s matches, want %s", tt.input, got, tt.matches)
				}
			})
		}
	}
}
