package launch

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// Vibe implements Runner for Mistral Vibe.
type Vibe struct{}

var _ Runner = (*Vibe)(nil)

var (
	vibeLookPath = exec.LookPath
	vibeCommand  = exec.Command
)

// String returns the display name used by the launcher.
func (v *Vibe) String() string { return "Mistral Vibe" }

// Run launches Mistral Vibe with the selected model and forwarded arguments.
func (v *Vibe) Run(model string, _ []LaunchModel, args []string) error {
	bin, err := findVibeBinary()
	if err != nil {
		return err
	}

	cmd := vibeCommand(bin, vibeLaunchArgs(model, args)...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = vibeLaunchEnv(model, os.Environ())
	return cmd.Run()
}

func findVibeBinary() (string, error) {
	// TODO: add fallback locations for uv tool installations if needed.
	path, err := vibeLookPath("vibe")
	if err != nil {
		return "", fmt.Errorf("vibe is not installed: %w", err)
	}
	return path, nil
}

// vibeLaunchArgs builds the arguments passed to vibe.
func vibeLaunchArgs(model string, args []string) []string {
	launchArgs := append([]string(nil), args...)
	if model == "" || vibeHasFlag(launchArgs, "--model") {
		return launchArgs
	}
	return append([]string{"--model", model}, launchArgs...)
}

// vibeHasFlag reports whether args already contain flag or flag=value.
func vibeHasFlag(args []string, flag string) bool {
	for _, arg := range args {
		if arg == flag || strings.HasPrefix(arg, flag+"=") {
			return true
		}
	}
	return false
}

// vibeLaunchEnv prepares the environment for a Vibe invocation.
func vibeLaunchEnv(_ string, env []string) []string {
	// TODO: configure the Ollama provider here when Runner-only launch needs it.
	return env
}
