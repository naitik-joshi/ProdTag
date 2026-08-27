//go:build windows

package agentipc

import (
	"github.com/Microsoft/go-winio"
	"net"
	"time"
)

func Listen(endpoint string) (net.Listener, error) {
	return winio.ListenPipe(endpoint, &winio.PipeConfig{SecurityDescriptor: "D:P(A;;GA;;;OW)", MessageMode: true, InputBufferSize: MaxMessageBytes, OutputBufferSize: MaxMessageBytes})
}

func dial(endpoint string, timeout time.Duration) (net.Conn, error) {
	return winio.DialPipe(endpoint, &timeout)
}

func Cleanup(string) {}
