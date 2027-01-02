package slogext_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"go.rgst.io/jaredallard/slogext/v2"
	"gotest.tools/v3/assert"
)

const (
	rawSecret = "hunter2"
	redacted  = "[REDACTED]"
)

// assertRedacted asserts that out contains a redacted value and not
// [rawSecret].
func assertRedacted(t *testing.T, out string) {
	t.Helper()
	assert.Assert(t, !strings.Contains(out, rawSecret), "secret leaked: %s", out)
	assert.Assert(t, strings.Contains(out, redacted), "expected redacted value: %s", out)
}

func TestSecretIsRedactedInLogs(t *testing.T) {
	type config struct{ Token slogext.Secret }
	secret := slogext.NewSecret(rawSecret)

	loggers := map[string]func(*testing.T) (slogext.Logger, *bytes.Buffer){
		"charm json": func(*testing.T) (slogext.Logger, *bytes.Buffer) {
			return slogext.NewCapturedLogger()
		},
		"charm text": func(t *testing.T) (slogext.Logger, *bytes.Buffer) {
			t.Setenv("CLICOLOR_FORCE", "1")
			return slogext.NewCapturedLogger()
		},
		"slog json": func(*testing.T) (slogext.Logger, *bytes.Buffer) {
			buf := new(bytes.Buffer)
			return slogext.NewWithHandler(slog.NewJSONHandler(buf, nil)), buf
		},
		"slog text": func(*testing.T) (slogext.Logger, *bytes.Buffer) {
			buf := new(bytes.Buffer)
			return slogext.NewWithHandler(slog.NewTextHandler(buf, nil)), buf
		},
	}
	logs := map[string]func(slogext.Logger){
		"attribute": func(l slogext.Logger) { l.Info("hi", "token", secret) },
		"pointer":   func(l slogext.Logger) { l.Info("hi", "token", &secret) },
		"with":      func(l slogext.Logger) { l.With("token", secret).Info("hi") },
		"group":     func(l slogext.Logger) { l.Info("hi", slog.Group("auth", "token", secret)) },
		"struct":    func(l slogext.Logger) { l.Info("hi", "config", config{secret}) },
		"formatted": func(l slogext.Logger) { l.Infof("token is %s", secret) },
	}
	for loggerName, newLogger := range loggers {
		for logName, log := range logs {
			t.Run(loggerName+"/"+logName, func(t *testing.T) {
				l, buf := newLogger(t)
				log(l)
				assertRedacted(t, buf.String())
			})
		}
	}
}

func TestSecretIsRedactedWhenFormatted(t *testing.T) {
	secret := slogext.NewSecret(rawSecret)
	for _, verb := range []string{"%s", "%v", "%+v", "%#v", "%q", "%x", "%d"} {
		assert.Equal(t, fmt.Sprintf(verb, secret), redacted, verb)
	}
	assert.Equal(t, secret.String(), redacted)
}

func TestSecretIsNotLeakedFromUnexportedField(t *testing.T) {
	v := struct{ token slogext.Secret }{slogext.NewSecret(rawSecret)}
	for _, verb := range []string{"%s", "%v", "%+v", "%#v", "%q"} {
		out := fmt.Sprintf(verb, v)
		assert.Assert(t, !strings.Contains(out, rawSecret), "secret leaked: %s", out)
	}
}

func TestSecretIsRedactedInJSON(t *testing.T) {
	secret := slogext.NewSecret(rawSecret)
	out, err := json.Marshal(map[slogext.Secret]slogext.Secret{secret: secret})
	assert.NilError(t, err)
	assert.Equal(t, string(out), `{"[REDACTED]":"[REDACTED]"}`)
}

func TestSecretReveal(t *testing.T) {
	assert.Equal(t, slogext.NewSecret(rawSecret).Reveal(), rawSecret)

	var zero slogext.Secret
	assert.Equal(t, zero.Reveal(), "")
	assert.Equal(t, zero.String(), redacted)
}
