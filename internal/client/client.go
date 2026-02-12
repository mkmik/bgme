package client

import (
	"errors"
	"fmt"
	"net"

	"mkm.pub/bgme/internal/paths"
	"mkm.pub/bgme/internal/protocol"
)

// Client connects to the bgme daemon.
type Client struct {
	conn  net.Conn
	codec *protocol.Codec
}

// Connect establishes a connection to the daemon.
func Connect() (*Client, error) {
	sockPath, err := paths.ControlSocket()
	if err != nil {
		return nil, err
	}

	conn, err := net.Dial("unix", sockPath)
	if err != nil {
		return nil, fmt.Errorf("connect to daemon: %w", err)
	}

	return &Client{
		conn:  conn,
		codec: protocol.NewCodec(conn, conn),
	}, nil
}

// Close closes the connection.
func (c *Client) Close() error {
	return c.conn.Close()
}

// Conn returns the underlying connection (for attach mode).
func (c *Client) Conn() net.Conn {
	return c.conn
}

// Ping checks if the daemon is responsive.
func (c *Client) Ping() error {
	req := protocol.Request{Type: protocol.TypePing}
	if err := c.codec.Encode(req); err != nil {
		return err
	}

	var resp protocol.Response
	if err := c.codec.Decode(&resp); err != nil {
		return err
	}

	if !resp.OK {
		return fmt.Errorf("ping failed: %s", resp.Error)
	}
	return nil
}

// CreateSession creates a new session.
func (c *Client) CreateSession(name string, argv []string, cols, rows uint16) (string, string, error) {
	req := protocol.Request{
		Type: protocol.TypeCreateSession,
		Name: name,
		Argv: argv,
		Cols: cols,
		Rows: rows,
	}
	if err := c.codec.Encode(req); err != nil {
		return "", "", err
	}

	var resp protocol.Response
	if err := c.codec.Decode(&resp); err != nil {
		return "", "", err
	}

	if !resp.OK {
		return "", "", errors.New(resp.Error)
	}
	return resp.SessionID, resp.Name, nil
}

// ListSessions returns all active sessions.
func (c *Client) ListSessions() ([]protocol.SessionInfo, error) {
	req := protocol.Request{Type: protocol.TypeListSessions}
	if err := c.codec.Encode(req); err != nil {
		return nil, err
	}

	var resp protocol.Response
	if err := c.codec.Decode(&resp); err != nil {
		return nil, err
	}

	if !resp.OK {
		return nil, errors.New(resp.Error)
	}
	return resp.Sessions, nil
}

// Attach attaches to a session, returning after sending the attach request.
// Caller must handle I/O forwarding on the connection.
func (c *Client) Attach(sessionID string, cols, rows uint16) error {
	req := protocol.Request{
		Type:      protocol.TypeAttach,
		SessionID: sessionID,
		Cols:      cols,
		Rows:      rows,
	}
	if err := c.codec.Encode(req); err != nil {
		return err
	}

	var resp protocol.Response
	if err := c.codec.Decode(&resp); err != nil {
		return err
	}

	if !resp.OK {
		return errors.New(resp.Error)
	}
	return nil
}

// DetachSession forcibly detaches any client attached to a session.
func (c *Client) DetachSession(sessionID string) error {
	req := protocol.Request{
		Type:      protocol.TypeDetach,
		SessionID: sessionID,
	}
	if err := c.codec.Encode(req); err != nil {
		return err
	}

	var resp protocol.Response
	if err := c.codec.Decode(&resp); err != nil {
		return err
	}

	if !resp.OK {
		return errors.New(resp.Error)
	}
	return nil
}

// StopSession sends a signal to stop a session.
func (c *Client) StopSession(sessionID string, signal int) error {
	req := protocol.Request{
		Type:      protocol.TypeStopSession,
		SessionID: sessionID,
		Signal:    signal,
	}
	if err := c.codec.Encode(req); err != nil {
		return err
	}

	var resp protocol.Response
	if err := c.codec.Decode(&resp); err != nil {
		return err
	}

	if !resp.OK {
		return errors.New(resp.Error)
	}
	return nil
}
