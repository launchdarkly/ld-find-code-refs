package helpers

import (
	"errors"
	"os"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/launchdarkly/ld-find-code-refs/v2/internal/ld"
	"github.com/launchdarkly/ld-find-code-refs/v2/internal/log"
)

// FatalServiceError ends the process, so each case runs in a child process.
func TestFatalServiceError(t *testing.T) {
	const childEnv = "TEST_FATAL_SERVICE_ERROR"

	specs := []struct {
		name     string
		err      error
		ignore   bool
		exitCode int
		output   string
	}{
		{"transient error", errors.New("service is down"), false, 1, "Add the --ignoreServiceErrors flag"},
		{"ignored transient error", errors.New("service is down"), true, 0, "Ignoring error and exiting"},
		{"configuration error is never ignored", ld.UnauthorizedErr, true, 1, "check your LaunchDarkly access token"},
	}

	for _, tt := range specs {
		if os.Getenv(childEnv) == tt.name {
			log.Init(false)
			FatalServiceError(tt.err, tt.ignore)
			return
		}
	}

	for _, tt := range specs {
		t.Run(tt.name, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], "-test.run=^TestFatalServiceError$") //nolint:gosec
			cmd.Env = append(os.Environ(), childEnv+"="+tt.name)
			out, err := cmd.CombinedOutput()
			if err != nil {
				var exitErr *exec.ExitError
				require.ErrorAs(t, err, &exitErr)
			}
			require.Equal(t, tt.exitCode, cmd.ProcessState.ExitCode(), string(out))
			require.Contains(t, string(out), tt.err.Error())
			require.Contains(t, string(out), tt.output)
		})
	}
}
