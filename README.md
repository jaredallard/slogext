# slogext

Small wrapper around the `slog` package primarily for CLIs.

## Usage

### Testing

A testing logger is provided as `slogext.NewTestLogger`. It
automatically logs with test specific information.

### Capturing Output for Testing

See `captured.go`

### Redacting Secrets

Wrap sensitive strings with `slogext.NewSecret` to have them always
output as `[REDACTED]`. This works with every logger and handler, as
well as `fmt` and `encoding/json`:

```go
token := slogext.NewSecret(os.Getenv("API_TOKEN"))

log.Info("logging in", "token", token) // token=[REDACTED]
log.Infof("using token %s", token)     // using token [REDACTED]

client.Login(token.Reveal()) // The original value
```

Only wrapped values are redacted. The result of `Reveal()`, or any other
copy of the original string, is logged as is.

## Documentation

See our [go docs (pkg.go.dev)](https://pkg.go.dev/go.rgst.io/jaredallard/slogext)

## License

MPL-2.0
