package websocket

import (
	"errors"
	"net"
	"sync"
	"testing"
	"time"
)

func TestConcurrentCloseAndDeadline(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to listen: %v", err)
	}
	defer l.Close()

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		conn, err := l.Accept()
		if err == nil {
			conn.Close()
		}
	}()

	conn, err := net.Dial("tcp", l.Addr().String())
	if err != nil {
		t.Fatalf("failed to dial: %v", err)
	}
	defer conn.Close()

	c := NewConn(conn)

	stop := make(chan struct{})
	var wgDeadline sync.WaitGroup
	wgDeadline.Add(2)

	go func() {
		defer wgDeadline.Done()
		for {
			select {
			case <-stop:
				return
			default:
				err := c.SetReadDeadline(time.Now().Add(time.Second))
				if err != nil && !errors.Is(err, ErrClosed) && !errors.Is(err, net.ErrClosed) {
					t.Errorf("unexpected error from SetReadDeadline: %v", err)
				}
			}
		}
	}()

	go func() {
		defer wgDeadline.Done()
		for {
			select {
			case <-stop:
				return
			default:
				err := c.SetWriteDeadline(time.Now().Add(time.Second))
				if err != nil && !errors.Is(err, ErrClosed) && !errors.Is(err, net.ErrClosed) {
					t.Errorf("unexpected error from SetWriteDeadline: %v", err)
				}
			}
		}
	}()

	go func() {
		time.Sleep(10 * time.Millisecond)
		_ = c.Close()
		close(stop)
	}()

	wgDeadline.Wait()
	wg.Wait()
}
