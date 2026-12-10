package main

import "d2lod-bot/internal/logx"

// The login link (?t=<token>) must not end up in a log file that gets pasted into a bug report; the shared filter
// lives in internal/logx so every log sink uses the same one.
type redactWriter = logx.RedactWriter

func redactTokens(b []byte) []byte { return logx.RedactTokens(b) }
