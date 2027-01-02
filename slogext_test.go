package slogext_test

import (
	"bytes"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"go.rgst.io/jaredallard/slogext/v2"
	"gotest.tools/v3/assert"
)

func TestGetHandlerReturnsProvidedHandler(t *testing.T) {
	var buf bytes.Buffer
	log := slogext.NewWithHandler(slog.NewJSONHandler(&buf, nil))
	slog.New(log.GetHandler()).Info("hi")

	assert.Assert(t, strings.Contains(buf.String(), `"msg":"hi"`), buf.String())
}

func TestGetHandlerKeepsAttributes(t *testing.T) {
	log, buf := slogext.NewCapturedLogger()
	slog.New(log.With("a", 1).WithError(errors.New("boom")).GetHandler()).Info("hi")

	assert.Assert(t, strings.Contains(buf.String(), `"a":1`), buf.String())
	assert.Assert(t, strings.Contains(buf.String(), `"error":"boom"`), buf.String())
}

func TestSetLevelOnlyChangesDerivedLogger(t *testing.T) {
	tests := map[string]func(slogext.Logger) slogext.Logger{
		"With":              func(l slogext.Logger) slogext.Logger { return l.With("a", 1) },
		"With without args": func(l slogext.Logger) slogext.Logger { return l.With() },
		"WithError":         func(l slogext.Logger) slogext.Logger { return l.WithError(errors.New("boom")) },
	}
	for name, derive := range tests {
		t.Run(name, func(t *testing.T) {
			parent, buf := slogext.NewCapturedLogger()
			child := derive(parent)
			child.SetLevel(slogext.DebugLevel)

			parent.Debug("from parent")
			assert.Equal(t, buf.String(), "")

			child.Debug("from child")
			assert.Assert(t, strings.Contains(buf.String(), "from child"), buf.String())
		})
	}
}

func TestDerivedLoggerInheritsLevel(t *testing.T) {
	log, buf := slogext.NewCapturedLogger()
	log.SetLevel(slogext.DebugLevel)
	log.With("a", 1).Debug("hi")

	assert.Assert(t, strings.Contains(buf.String(), `"msg":"hi"`), buf.String())
}

func TestSetLevelIsNoopWithCustomHandler(t *testing.T) {
	var buf bytes.Buffer
	log := slogext.NewWithHandler(slog.NewJSONHandler(&buf, nil))
	for _, l := range []slogext.Logger{log, log.With(), log.With("a", 1)} {
		buf.Reset()
		l.SetLevel(slogext.ErrorLevel)
		l.Info("hi")
		assert.Assert(t, strings.Contains(buf.String(), `"msg":"hi"`), buf.String())
	}
}
