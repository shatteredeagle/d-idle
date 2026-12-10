package logx

import (
	"bytes"
	"io"
	"regexp"
	"sync"
)

// The dashboard token travels in the login link (?t=<token>). It must not end up in any log that gets pasted into a
// bug report, whichever program printed it. Every log sink wraps its writer in a RedactWriter.
var tokenInLink = regexp.MustCompile(`(?i)([?&](?:t|token)=)[^\s&"'<>)\\]+`)

// RedactTokens replaces the value of a t= or token= query parameter with <token>.
func RedactTokens(b []byte) []byte { return tokenInLink.ReplaceAll(b, []byte("${1}<token>")) }

// RedactWriter passes whole lines through RedactTokens; a link split over two writes is still caught because nothing
// is forwarded before the newline. Flush writes a last unfinished line.
type RedactWriter struct {
	mu  sync.Mutex
	W   io.Writer
	buf []byte
}

// NewRedactWriter wraps w.
func NewRedactWriter(w io.Writer) *RedactWriter { return &RedactWriter{W: w} }

func (r *RedactWriter) Write(p []byte) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.buf = append(r.buf, p...)
	for {
		i := bytes.IndexByte(r.buf, '\n')
		if i < 0 {
			break
		}
		if _, err := r.W.Write(RedactTokens(r.buf[:i+1])); err != nil {
			return 0, err
		}
		r.buf = r.buf[i+1:]
	}
	if len(r.buf) > 1<<16 { // a line that never ends: forward it rather than grow without bound
		_, err := r.W.Write(RedactTokens(r.buf))
		r.buf = nil
		return len(p), err
	}
	return len(p), nil
}

// Flush writes the pending partial line.
func (r *RedactWriter) Flush() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.buf) > 0 {
		_, _ = r.W.Write(RedactTokens(r.buf))
		r.buf = nil
	}
}
