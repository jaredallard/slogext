// Copyright (C) 2026 slogext contributors
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// SPDX-License-Identifier: MPL-2.0

package slogext

import (
	"encoding"
	"fmt"
	"io"
	"log/slog"
)

// redacted is what is output in place of a [Secret]'s value.
const redacted = "[REDACTED]"

// Ensure [Secret] is redacted everywhere a value can be output.
var (
	_ fmt.Formatter          = Secret{}
	_ fmt.Stringer           = Secret{}
	_ slog.LogValuer         = Secret{}
	_ encoding.TextMarshaler = Secret{}
)

// Secret is a string that is always output as "[REDACTED]" when it is
// logged, formatted with [fmt], or encoded as JSON. Create one with
// [NewSecret] and use [Secret.Reveal] to get the original value.
//
// Only the wrapped value is protected. The result of [Secret.Reveal],
// and any other copy of the original string, is logged as is.
//
// JSON encoding is redacted everywhere, not only in logs, so a Secret
// cannot be used to store or transmit the original value.
//
// Comparing two Secrets with == does not compare their contents.
// Compare the results of [Secret.Reveal] instead.
type Secret struct {
	// value is a pointer because fmt is unable to call methods on values
	// stored in unexported struct fields and prints their contents
	// instead. For a pointer, that is only an address.
	value *string
}

// NewSecret returns a [Secret] wrapping the provided string.
func NewSecret(s string) Secret {
	return Secret{&s}
}

// Reveal returns the original, unredacted, value.
func (s Secret) Reveal() string {
	if s.value == nil {
		return ""
	}
	return *s.value
}

// String implements [fmt.Stringer], returning a redacted value.
func (s Secret) String() string {
	return redacted
}

// Format implements [fmt.Formatter], writing a redacted value for all
// verbs.
func (s Secret) Format(f fmt.State, _ rune) {
	//nolint:errcheck // Why: Formatters have no way to report errors.
	_, _ = io.WriteString(f, redacted)
}

// LogValue implements [slog.LogValuer], returning a redacted value.
func (s Secret) LogValue() slog.Value {
	return slog.StringValue(redacted)
}

// MarshalText implements [encoding.TextMarshaler], returning a redacted
// value. This is also used by [encoding/json].
func (s Secret) MarshalText() ([]byte, error) {
	return []byte(redacted), nil
}
