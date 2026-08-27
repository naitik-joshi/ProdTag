package agentipc

import (
	"bufio"
	"encoding/json"
	"net"
	"strings"
	"testing"
)

func TestServeConnectionParsesRequest(t *testing.T) {
	server, client := net.Pipe()
	defer client.Close()
	go serveConnection(server, func(request Request) Response {
		if request.Op != "status" {
			t.Errorf("op=%q", request.Op)
		}
		return Response{OK: true, Status: &AgentStatus{Running: true}}
	})
	request := NewRequest("status")
	if err := json.NewEncoder(client).Encode(request); err != nil {
		t.Fatal(err)
	}
	var response Response
	if err := json.NewDecoder(client).Decode(&response); err != nil {
		t.Fatal(err)
	}
	if !response.OK || response.Status == nil || !response.Status.Running || response.ID != request.ID {
		t.Fatalf("response=%+v", response)
	}
}

func TestServeConnectionRejectsMalformedAndOversizedMessages(t *testing.T) {
	for name, payload := range map[string]string{"malformed": "{bad}\n", "oversized": strings.Repeat("x", MaxMessageBytes+1) + "\n"} {
		t.Run(name, func(t *testing.T) {
			server, client := net.Pipe()
			defer client.Close()
			go serveConnection(server, func(Request) Response { t.Fatal("handler must not run"); return Response{} })
			writeDone := make(chan error, 1)
			go func() { _, err := client.Write([]byte(payload)); writeDone <- err }()
			line, err := bufio.NewReader(client).ReadBytes('\n')
			if err != nil {
				t.Fatal(err)
			}
			var response Response
			if json.Unmarshal(line, &response) != nil || response.OK {
				t.Fatalf("response=%s", line)
			}
			_ = client.Close()
			<-writeDone
		})
	}
}
