package agentipc

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"time"
)

var ErrUnavailable = errors.New("prodtag agent unavailable")

func Send(endpoint string, request Request, timeout time.Duration) (Response, error) {
	if request.Version == 0 {
		request.Version = ProtocolVersion
	}
	conn, err := dial(endpoint, timeout)
	if err != nil {
		return Response{}, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(timeout))
	if err := json.NewEncoder(conn).Encode(request); err != nil {
		return Response{}, err
	}
	reader := bufio.NewReader(io.LimitReader(conn, MaxMessageBytes+1))
	data, err := reader.ReadBytes('\n')
	if err != nil {
		return Response{}, err
	}
	if len(data) > MaxMessageBytes {
		return Response{}, errors.New("agent response is too large")
	}
	var response Response
	if err := json.Unmarshal(data, &response); err != nil {
		return Response{}, fmt.Errorf("decode agent response: %w", err)
	}
	if response.Version != ProtocolVersion {
		return Response{}, errors.New("unsupported agent protocol version")
	}
	if !response.OK {
		return response, errors.New(response.Error)
	}
	return response, nil
}

func Ping(endpoint string) (*AgentStatus, error) {
	response, err := Send(endpoint, NewRequest(OpStatus), 350*time.Millisecond)
	if err != nil {
		return nil, err
	}
	return response.Status, nil
}

func serveConnection(conn net.Conn, handler func(Request) Response) {
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
	reader := bufio.NewReader(io.LimitReader(conn, MaxMessageBytes+1))
	data, err := reader.ReadBytes('\n')
	if err != nil || len(data) > MaxMessageBytes {
		_ = json.NewEncoder(conn).Encode(Response{Version: ProtocolVersion, OK: false, Error: "invalid or oversized request"})
		return
	}
	var request Request
	if err := json.Unmarshal(data, &request); err != nil || request.Version != ProtocolVersion {
		_ = json.NewEncoder(conn).Encode(Response{Version: ProtocolVersion, ID: request.ID, OK: false, Error: "invalid request"})
		return
	}
	response := handler(request)
	response.Version = ProtocolVersion
	response.ID = request.ID
	_ = json.NewEncoder(conn).Encode(response)
}
