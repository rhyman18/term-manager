//go:build darwin || linux

package terminals

import "bytes"

const ringSize = 1 << 20

type ring struct {
	buf     []byte
	start   int
	wrapped bool
}

func newRing() *ring {
	return &ring{buf: make([]byte, 0, ringSize)}
}

func (r *ring) write(p []byte) {
	if len(p) >= ringSize {
		r.buf = append(r.buf[:0], p[len(p)-ringSize:]...)
		r.start, r.wrapped = 0, true
		return
	}

	if free := ringSize - len(r.buf); free > 0 {
		n := min(free, len(p))
		r.buf = append(r.buf, p[:n]...)
		p = p[n:]
	}
	for len(p) > 0 {
		n := copy(r.buf[r.start:], p)
		p = p[n:]
		r.start = (r.start + n) % ringSize
		r.wrapped = true
	}
}

func (r *ring) snapshot() []byte {
	if !r.wrapped {
		return bytes.Clone(r.buf)
	}

	out := make([]byte, 0, len(r.buf))
	out = append(out, r.buf[r.start:]...)
	out = append(out, r.buf[:r.start]...)
	if i := bytes.IndexByte(out, '\n'); i >= 0 {
		out = out[i+1:]
	}

	return out
}
