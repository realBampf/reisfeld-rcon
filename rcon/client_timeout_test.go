package rcon

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"net"
	"strconv"
	"testing"
	"time"
)

func readTestRequest(conn net.Conn) (uint32, error) {
	header := make([]byte, HeaderSize)
	if _, err := io.ReadFull(conn, header); err != nil {
		return 0, err
	}
	_, err := io.CopyN(io.Discard, conn, int64(binary.LittleEndian.Uint32(header[8:12])))
	return binary.LittleEndian.Uint32(header[4:8]), err
}

func writeTestResponse(conn net.Conn, id uint32, body any) error {
	data, err := json.Marshal(Response{StatusCode: 200, ContentBody: body})
	if err != nil {
		return err
	}
	header := make([]byte, HeaderSize)
	binary.LittleEndian.PutUint32(header[:4], HeaderMagic)
	binary.LittleEndian.PutUint32(header[4:8], id)
	binary.LittleEndian.PutUint32(header[8:12], uint32(len(data)))
	_, err = conn.Write(append(header, data...))
	return err
}

func TestExchangeTimeouts(t *testing.T) {
	for _, phase := range []string{"write", "header", "partial-header", "body", "partial-body"} {
		t.Run(phase, func(t *testing.T) {
			local, remote := net.Pipe()
			t.Cleanup(func() { local.Close(); remote.Close() })
			client := NewClient("", 0, "", 40*time.Millisecond, 1<<20, 1<<20)
			client.conn = local
			client.authToken = "old-token"
			if phase != "write" {
				go func() {
					id, err := readTestRequest(remote)
					if err != nil {
						return
					}
					header := make([]byte, HeaderSize)
					binary.LittleEndian.PutUint32(header[:4], HeaderMagic)
					binary.LittleEndian.PutUint32(header[4:8], id)
					binary.LittleEndian.PutUint32(header[8:12], 100)
					switch phase {
					case "partial-header":
						remote.Write(header[:3])
					case "body":
						remote.Write(header)
					case "partial-body":
						remote.Write(append(header, '{'))
					}
				}()
			}
			// Safety stop makes the unfixed client fail rather than hang the suite.
			watchdog := time.AfterFunc(500*time.Millisecond, func() { local.Close() })
			defer watchdog.Stop()
			_, err := client.Execute("GetAdminLog", "")
			var timeout net.Error
			if !errors.As(err, &timeout) || !timeout.Timeout() {
				t.Fatalf("expected network timeout, got %v", err)
			}
			if client.conn != nil || client.authToken != "" || client.xorKey != nil {
				t.Fatal("failed session was not discarded")
			}
			if _, err := client.Execute("GetAdminLog", ""); err == nil {
				t.Fatal("failed connection was reused")
			}
			if err := client.Close(); err != nil {
				t.Fatalf("close after timeout: %v", err)
			}
		})
	}
}

func TestRequestDeadlineIsRenewed(t *testing.T) {
	local, remote := net.Pipe()
	defer remote.Close()
	client := NewClient("", 0, "", 200*time.Millisecond, 1<<20, 1<<20)
	client.conn = local
	defer client.Close()
	go func() {
		for {
			id, err := readTestRequest(remote)
			if err != nil {
				return
			}
			if writeTestResponse(remote, id, "ok") != nil {
				return
			}
		}
	}()
	for i := 0; i < 2; i++ {
		response, err := client.Execute("GetAdminLog", "")
		if err != nil || response.ContentBody != "ok" {
			t.Fatalf("request %d: response=%v error=%v", i, response, err)
		}
		if i == 0 {
			time.Sleep(250 * time.Millisecond)
		}
	}
}

func TestConnectTimeoutAndReconnect(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	host, portText, _ := net.SplitHostPort(listener.Addr().String())
	port, _ := strconv.Atoi(portText)
	client := NewClient(host, port, "test-password", 100*time.Millisecond, 1<<20, 1<<20)
	defer client.Close()
	serverDone := make(chan struct{})
	go func() {
		defer close(serverDone)
		// First connection deliberately stalls during ServerConnect.
		stalled, err := listener.Accept()
		if err != nil {
			return
		}
		defer stalled.Close()
		stalled.SetDeadline(time.Now().Add(2 * time.Second))
		readTestRequest(stalled)
		io.Copy(io.Discard, stalled)
		// The retry must authenticate with a clean session and execute a command.
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		conn.SetDeadline(time.Now().Add(2 * time.Second))
		for _, reply := range []string{"", "new-token", "logs"} {
			id, err := readTestRequest(conn)
			if err != nil || writeTestResponse(conn, id, reply) != nil {
				return
			}
		}
	}()
	watchdog := time.AfterFunc(time.Second, func() { listener.Close() })
	defer watchdog.Stop()
	// Old session state must not leak into a new ServerConnect exchange.
	client.authToken = "stale-token"
	client.xorKey = []byte{1, 2, 3}
	if err := client.Connect(); err == nil {
		t.Fatal("expected handshake timeout")
	} else {
		var timeout net.Error
		if !errors.As(err, &timeout) || !timeout.Timeout() {
			t.Fatalf("expected handshake timeout, got %v", err)
		}
	}
	if client.conn != nil || client.authToken != "" || client.xorKey != nil {
		t.Fatal("failed handshake left session state")
	}
	if err := client.Connect(); err != nil {
		t.Fatalf("reconnect: %v", err)
	}
	response, err := client.Execute("GetAdminLog", "")
	if err != nil || response.ContentBody != "logs" {
		t.Fatalf("request after reconnect: response=%v error=%v", response, err)
	}
	<-serverDone
}
