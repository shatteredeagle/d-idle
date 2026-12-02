package main

import (
	"bytes"
	"io"
	"regexp"
	"sync"
)

// The dashboard token travels in the login link (?t=<token>). It must not end up in a log file that gets pasted into a
// bug report, whichever program printed it (d2bot does, once, when it creates the token file).
var tokenInLink = regexp.MustCompile(`([?&]t=)[^\s&"'<>)]+`)

func redactTokens(b []byte) []byte { return tokenInLink.ReplaceAll(b, []byte("${1}<token>")) }

// redactWriter passes whole lines through redactTokens; a link split over two writes is still caught because nothing
// is forwarded before the newline. Flush writes a last unfinished line.
type redactWriter struct {
	mu  sync.Mutex
	w   io.Writer
	buf []byte
}

func (r *redactWriter) Write(p []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.buf = append(r.buf, p...)
	for {
		i := bytes.IndexByte(r.buf, '\n')
		if i < 0 {
			break
		}
		if _, err := r.w.Write(redactTokens(r.buf[:i+1])); err != nil {
			return 0, err
		}
		r.buf = r.buf[i+1:]
	}
	if len(r.buf) > 1<<16 { // a line that never ends: forward it rather than grow without bound
		_, err := r.w.Write(redactTokens(r.buf))
		r.buf = nil
		return len(p), err
	}
	return len(p), nil
}

func (r *redactWriter) Flush() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.buf) > 0 {
		_, _ = r.w.Write(redactTokens(r.buf))
		r.buf = nil
	}
}
