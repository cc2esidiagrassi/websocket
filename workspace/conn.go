package websocket

import (
	"errors"
	"net"
	"sync"
	"time"
)

// ErrClosed is returned when performing operations on a closed connection.
var ErrClosed = errors.New("websocket: connection is closed")

// Conn represents a WebSocket connection.
type Conn struct {
	mu     sync.Mutex
	conn   net.Conn
	closed bool
}

// NewConn creates a new Conn wrapping the underlying net.Conn.
func NewConn(conn net.Conn) *Conn {
	return &Conn{
		conn: conn,
	}
}

// Close closes the underlying network connection.
func (c *Conn) Close() error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return ErrClosed
	}
	c.closed = true
	conn := c.conn
	c.mu.Unlock()

	if conn == nil {
		return ErrClosed
	}
	return conn.Close()
}

// SetReadDeadline sets the read deadline on the underlying network connection.
func (c *Conn) SetReadDeadline(t time.Time) error {
	c.mu.Lock()
	closed := c.closed
	conn := c.conn
	c.mu.Unlock()

	if closed || conn == nil {
		return ErrClosed
	}
	return conn.SetReadDeadline(t)
}

// SetWriteDeadline sets the write deadline on the underlying network connection.
func (c *Conn) SetWriteDeadline(t time.Time) error {
	c.mu.Lock()
	closed := c.closed
	conn := c.conn
	c.mu.Unlock()

	if closed || conn == nil {
		return ErrClosed
	}
	return conn.SetWriteDeadline(t)
}
