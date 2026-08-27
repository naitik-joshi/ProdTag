package agentipc

import (
	"net"
	"sync"
)

func Serve(listener net.Listener, stop <-chan struct{}, handler func(Request) Response) error {
	var once sync.Once
	go func() { <-stop; once.Do(func() { _ = listener.Close() }) }()
	for {
		conn, err := listener.Accept()
		if err != nil {
			select {
			case <-stop:
				return nil
			default:
				return err
			}
		}
		go serveConnection(conn, handler)
	}
}
