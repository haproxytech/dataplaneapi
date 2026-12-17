package log

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
)

func initLogTargets(t *testing.T, targets ...Target) {
	t.Helper()
	previous, app, access := config, appLogger, accessLogger
	t.Cleanup(func() { config, appLogger, accessLogger = previous, app, access })
	config, appLogger, accessLogger = targets, nil, nil
	require.NoError(t, Init())
}

func TestInvalidAccessFormat(t *testing.T) {
	var warnings bytes.Buffer
	previous := logrus.StandardLogger().Out
	logrus.SetOutput(&warnings)
	t.Cleanup(func() { logrus.SetOutput(previous) })

	bad := Target{LogTo: "stdout", LogTypes: []string{"access", "app"}, ACLFormat: "%{bad}Z"}
	good := Target{LogTo: "stdout", LogTypes: []string{"access"}, ACLFormat: "%m %>s"}
	initLogTargets(t, bad, good)
	access, err := AccessLogger()
	require.NoError(t, err)
	require.Len(t, access.Loggers(), 1)
	app, err := AppLogger()
	require.NoError(t, err)
	require.Len(t, app.Loggers(), 1)
	require.Equal(t, 1, strings.Count(warnings.String(), "invalid access log format"))
	require.Contains(t, warnings.String(), "stdout")
	require.Contains(t, warnings.String(), "failed to compile")

	var output bytes.Buffer
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusCreated)
	})
	req := httptest.NewRequest(http.MethodPost, "/v3/example", nil)
	access.Loggers()[0].ApacheLog.Wrap(handler, &output).ServeHTTP(httptest.NewRecorder(), req)
	require.Equal(t, "POST 201\n", output.String())
}

func TestInvalidAccessFormatDoesNotOpenFile(t *testing.T) {
	var warnings bytes.Buffer
	previous := logrus.StandardLogger().Out
	logrus.SetOutput(&warnings)
	t.Cleanup(func() { logrus.SetOutput(previous) })

	path := filepath.Join(t.TempDir(), "access.log")
	initLogTargets(t, Target{LogTo: "file", LogFile: path, LogTypes: []string{"access"}, ACLFormat: "%{bad}Z"})
	access, err := AccessLogger()
	require.NoError(t, err)
	require.Empty(t, access.Loggers())
	_, err = AppLogger()
	require.Error(t, err)
	require.NoFileExists(t, path)
	require.Equal(t, 1, strings.Count(warnings.String(), "invalid access log format"))
}

func TestSingleLogType(t *testing.T) {
	for _, kind := range []string{"access", "app"} {
		t.Run(kind, func(t *testing.T) {
			initLogTargets(t, Target{LogTo: "stdout", LogTypes: []string{kind}})
			// Middleware looks up both loggers even when only one is configured.
			access, accessErr := AccessLogger()
			app, appErr := AppLogger()
			if kind == "access" {
				require.NoError(t, accessErr)
				require.Error(t, appErr)
				require.Len(t, access.Loggers(), 1)
			} else {
				require.Error(t, accessErr)
				require.NoError(t, appErr)
				require.Len(t, app.Loggers(), 1)
			}
		})
	}
}
