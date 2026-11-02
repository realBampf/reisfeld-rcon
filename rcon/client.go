package rcon

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net"
	"strconv"
	"sync"
	"time"
)

type Client struct {
	host            string
	port            int
	password        string
	conn            net.Conn
	authToken       string
	xorKey          []byte
	mu              sync.Mutex
	dialTimeout     time.Duration
	requestTimeout  time.Duration
	maxRequestSize  int
	maxResponseSize int
	observer        func(string, error)
}

// SetObserver installs an activity observer before the client is used.
func (c *Client) SetObserver(observer func(string, error)) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.observer = observer
}

func (c *Client) Target() (string, int) { return c.host, c.port }

func (c *Client) observe(command string, err error) {
	if c.observer != nil {
		c.observer(command, err)
	}
}

func NewClient(host string, port int, password string, dialTimeout time.Duration, maxRequestSize, maxResponseSize int) *Client {
	requestTimeout := dialTimeout
	if requestTimeout <= 0 {
		requestTimeout = 10 * time.Second
	}
	return &Client{
		host:            host,
		port:            port,
		password:        password,
		dialTimeout:     dialTimeout,
		requestTimeout:  requestTimeout,
		maxRequestSize:  maxRequestSize,
		maxResponseSize: maxResponseSize,
	}
}

// Connect establishes connection and authenticates
func (c *Client) Connect() (connectErr error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	defer func() { c.observe("Login", connectErr) }()

	c.closeUnlocked()
	addr := net.JoinHostPort(c.host, strconv.Itoa(c.port))
	slog.Debug("Connecting to RCON")

	conn, err := net.DialTimeout("tcp", addr, c.dialTimeout)
	if err != nil {
		return fmt.Errorf("failed to connect: %w", err)
	}
	c.conn = conn
	authenticated := false
	defer func() {
		if !authenticated {
			c.closeUnlocked()
		}
	}()
	slog.Debug("TCP connection established")

	// Step 1: ServerConnect
	slog.Debug("Sending ServerConnect command")
	resp, err := c.exchangeUnlocked("ServerConnect", "")
	if err != nil {
		return fmt.Errorf("ServerConnect failed: %w", err)
	}

	if resp.StatusCode != 200 {
		return fmt.Errorf("ServerConnect failed: %s", resp.StatusMessage)
	}
	slog.Debug("ServerConnect successful")

	// Decode XOR key
	xorKeyStr, ok := resp.ContentBody.(string)
	if !ok {
		return fmt.Errorf("invalid XOR key type")
	}

	c.xorKey, err = DecodeXORKey(xorKeyStr)
	if err != nil {
		return fmt.Errorf("failed to decode XOR key: %w", err)
	}
	slog.Debug("XOR key decoded", "length", len(c.xorKey))

	// Step 2: Login
	slog.Debug("Sending Login command")
	resp, err = c.exchangeUnlocked("Login", c.password)
	if err != nil {
		return fmt.Errorf("login failed: %w", err)
	}

	if resp.StatusCode != 200 {
		return fmt.Errorf("login failed: %s", resp.StatusMessage)
	}

	// Save auth token
	authTokenStr, ok := resp.ContentBody.(string)
	if !ok {
		return fmt.Errorf("invalid auth token type")
	}
	c.authToken = authTokenStr
	authenticated = true
	slog.Info("RCON authentication successful")

	return nil
}

// Close closes the connection
func (c *Client) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.closeUnlocked()
}

// closeUnlocked discards the session; caller must hold mu.
func (c *Client) closeUnlocked() error {
	var err error
	if c.conn != nil {
		err = c.conn.Close()
	}
	c.conn = nil
	c.authToken = ""
	c.xorKey = nil
	return err
}

// Execute sends a command and returns the response
func (c *Client) Execute(command string, contentBody any) (*Response, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.conn == nil {
		err := fmt.Errorf("not connected")
		c.observe(command, err)
		return nil, err
	}

	slog.Debug("Executing RCON command", "command", command)
	resp, err := c.exchangeUnlocked(command, contentBody)
	if err != nil {
		// A partial response leaves framing uncertain. Never reuse this session.
		c.closeUnlocked()
		c.observe(command, err)
		slog.Error("RCON command failed", "command", command, "error", err)
		return nil, err
	}
	slog.Debug("RCON command completed", "command", command, "status", resp.StatusCode)
	if resp.StatusCode == 200 {
		c.observe(command, nil)
	} else {
		c.observe(command, fmt.Errorf("RCON status %d", resp.StatusCode))
	}
	return resp, nil
}

// exchangeUnlocked performs send/receive without locking (caller must hold lock)
func (c *Client) exchangeUnlocked(command string, contentBody any) (*Response, error) {
	// Pack request
	data, requestID, err := PackRequest(c.authToken, command, contentBody)
	if err != nil {
		return nil, err
	}

	// Validate request size
	if len(data) > c.maxRequestSize {
		return nil, fmt.Errorf("request size %d exceeds maximum %d bytes", len(data), c.maxRequestSize)
	}

	// XOR encrypt the body (not the header)
	if len(c.xorKey) > 0 {
		encryptedBody := XOR(data[HeaderSize:], c.xorKey)
		data = append(data[:HeaderSize], encryptedBody...)
	}

	// Bound the entire exchange, including writes and partial response reads.
	if err := c.conn.SetDeadline(time.Now().Add(c.requestTimeout)); err != nil {
		return nil, fmt.Errorf("failed to set request deadline: %w", err)
	}
	defer c.conn.SetDeadline(time.Time{})

	// Send request
	if _, err := c.conn.Write(data); err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}

	// Receive response header
	header := make([]byte, HeaderSize)
	if _, err := io.ReadFull(c.conn, header); err != nil {
		return nil, fmt.Errorf("failed to read response header: %w", err)
	}

	magic := binary.LittleEndian.Uint32(header[0:4])
	if magic != HeaderMagic {
		return nil, fmt.Errorf("invalid header magic: expected 0x%08X, got 0x%08X", HeaderMagic, magic)
	}
	respID := binary.LittleEndian.Uint32(header[4:8])
	contentLength := binary.LittleEndian.Uint32(header[8:12])

	// Validate response size
	if int(contentLength) > c.maxResponseSize {
		return nil, fmt.Errorf("response size %d exceeds maximum %d bytes", contentLength, c.maxResponseSize)
	}

	// Receive response body
	body := make([]byte, contentLength)
	if _, err := io.ReadFull(c.conn, body); err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// XOR decrypt the body
	if len(c.xorKey) > 0 {
		body = XOR(body, c.xorKey)
	}

	// Unmarshal response
	var resp Response
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	if respID != requestID {
		return nil, fmt.Errorf("response ID mismatch: expected %d, got %d", requestID, respID)
	}

	return &resp, nil
}
