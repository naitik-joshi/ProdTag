//go:build !windows

package agentipc

import (
	"net"
	"os"
	"time"
)

// Listen replaces a socket left behind by a crash. The caller must hold the
// agent lock, which guarantees no live agent is using it.
func Listen(endpoint string) (net.Listener, error) {
	_ = os.Remove(endpoint)
	listener, err := net.Listen("unix", endpoint)
	if err != nil {
		return nil, err
	}
	if err := os.Chmod(endpoint, 0o600); err != nil {
		_ = listener.Close()
		return nil, err
	}
	return listener, nil
}

func dial(endpoint string, timeout time.Duration) (net.Conn, error) {
	return net.DialTimeout("unix", endpoint, timeout)
}

func Cleanup(endpoint string) { _ = os.Remove(endpoint) }
