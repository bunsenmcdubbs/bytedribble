package internal

import (
	"log/slog"
	"net"
)

const defaultPrintLimit = 50

type Eavesdropper struct {
	net.Conn
	limit int
}

func NewEavesdropper(conn net.Conn) *Eavesdropper {
	return &Eavesdropper{
		Conn:  conn,
		limit: defaultPrintLimit,
	}
}

func (e Eavesdropper) Read(buf []byte) (n int, err error) {
	n, err = e.Conn.Read(buf)
	if e.limit != -1 && n > e.limit {
		slog.Debug("Read raw bytes", "buffer", buf[:e.limit], "elided_bytes", n-e.limit)
	} else {
		slog.Debug("Read raw bytes", "buffer", buf)
	}
	return n, err
}

func (e Eavesdropper) Write(buf []byte) (n int, err error) {
	n, err = e.Conn.Write(buf)
	if e.limit != -1 && n > e.limit {
		slog.Debug("Wrote raw bytes", "buffer", buf[:e.limit], "elided_bytes", n-e.limit)
	} else {
		slog.Debug("Read raw bytes", "buffer", buf)
	}
	return n, err
}
