package daemon

import (
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"sync"
	"syscall"

	"mkm.pub/bgme/internal/protocol"
	"mkm.pub/bgme/internal/session"
)

// Server handles client connections on the control socket.
type Server struct {
	listener net.Listener
	manager  *session.Manager
	wg       sync.WaitGroup
	done     chan struct{}

	// Track attached connections by session ID
	attachMu   sync.Mutex
	attachConn map[string]net.Conn
}

// NewServer creates a new daemon server.
func NewServer(listener net.Listener, manager *session.Manager) *Server {
	return &Server{
		listener:   listener,
		manager:    manager,
		done:       make(chan struct{}),
		attachConn: make(map[string]net.Conn),
	}
}

// Serve accepts connections until Close is called.
func (s *Server) Serve() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			select {
			case <-s.done:
				return
			default:
				continue
			}
		}
		s.wg.Add(1)
		go func() {
			defer s.wg.Done()
			s.handleConnection(conn)
		}()
	}
}

// Close stops accepting new connections and waits for existing ones.
func (s *Server) Close() {
	close(s.done)
	s.listener.Close()
	s.wg.Wait()
}

func (s *Server) handleConnection(conn net.Conn) {
	defer conn.Close()
	codec := protocol.NewCodec(conn, conn)

	var req protocol.Request
	if err := codec.Decode(&req); err != nil {
		return
	}

	var resp protocol.Response
	switch req.Type {
	case protocol.TypePing:
		resp = protocol.Response{OK: true}

	case protocol.TypeCreateSession:
		resp = s.handleCreate(&req)

	case protocol.TypeListSessions:
		resp = s.handleList()

	case protocol.TypeStopSession:
		resp = s.handleStop(&req)

	case protocol.TypeDetach:
		resp = s.handleDetach(&req)

	case protocol.TypeAttach:
		resp = s.handleAttach(&req, conn, codec)
		if !resp.OK {
			codec.Encode(resp)
		}
		return // Attach handles its own response

	default:
		resp = protocol.Response{OK: false, Error: "unknown request type"}
	}

	codec.Encode(resp)
}

func (s *Server) handleCreate(req *protocol.Request) protocol.Response {
	if len(req.Argv) == 0 {
		return protocol.Response{OK: false, Error: "no command specified"}
	}

	sess, err := s.manager.Create(req.Name, req.Argv)
	if err != nil {
		return protocol.Response{OK: false, Error: err.Error()}
	}

	// Set up environment
	env := req.Env
	if len(env) == 0 {
		env = os.Environ()
	}

	cwd := req.Cwd
	if cwd == "" {
		cwd, _ = os.Getwd()
	}

	term := req.Term
	if term == "" {
		term = os.Getenv("TERM")
		if term == "" {
			term = "xterm-256color"
		}
	}

	cols := req.Cols
	rows := req.Rows
	if cols == 0 {
		cols = 80
	}
	if rows == 0 {
		rows = 24
	}

	if err := sess.Start(env, cwd, term, cols, rows); err != nil {
		s.manager.Remove(sess.ID)
		return protocol.Response{OK: false, Error: err.Error()}
	}

	// Clean up session when it exits
	go func() {
		<-sess.Done()
		sess.Close()
		s.manager.Remove(sess.ID)
	}()

	return protocol.Response{
		OK:        true,
		SessionID: sess.ID,
		Name:      sess.Name,
	}
}

func (s *Server) handleList() protocol.Response {
	sessions := s.manager.List()
	infos := make([]protocol.SessionInfo, len(sessions))
	for i, sess := range sessions {
		infos[i] = protocol.SessionInfo{
			ID:      sess.ID,
			Name:    sess.Name,
			Argv:    strings.Join(sess.Argv, " "),
			Running: sess.Running(),
			Pid:     sess.Pid,
		}
	}
	return protocol.Response{OK: true, Sessions: infos}
}

func (s *Server) handleStop(req *protocol.Request) protocol.Response {
	sess := s.manager.Find(req.SessionID)
	if sess == nil {
		return protocol.Response{OK: false, Error: "session not found"}
	}

	sig := syscall.Signal(req.Signal)
	if sig == 0 {
		sig = syscall.SIGTERM
	}

	if err := sess.Stop(sig); err != nil {
		return protocol.Response{OK: false, Error: err.Error()}
	}

	return protocol.Response{OK: true}
}

func (s *Server) handleDetach(req *protocol.Request) protocol.Response {
	sess := s.manager.Find(req.SessionID)
	if sess == nil {
		return protocol.Response{OK: false, Error: "session not found"}
	}

	s.attachMu.Lock()
	conn, ok := s.attachConn[sess.ID]
	s.attachMu.Unlock()

	if !ok {
		return protocol.Response{OK: false, Error: "session not attached"}
	}

	// Close the connection to force detach
	conn.Close()
	return protocol.Response{OK: true}
}

func (s *Server) handleAttach(req *protocol.Request, conn net.Conn, codec *protocol.Codec) protocol.Response {
	sess := s.manager.Find(req.SessionID)
	if sess == nil {
		return protocol.Response{OK: false, Error: "session not found"}
	}

	if !sess.Running() {
		return protocol.Response{OK: false, Error: "session has exited"}
	}

	// Check if already attached and detach existing connection
	s.attachMu.Lock()
	if existingConn, ok := s.attachConn[sess.ID]; ok {
		existingConn.Close()
	}
	s.attachConn[sess.ID] = conn
	s.attachMu.Unlock()

	// Force a redraw by resizing, resuming, then resizing to correct size
	// Process is stopped, so we set wrong size first, then resume (it sees wrong size
	// and redraws), then resize to correct size (redraws again)
	if req.Cols > 0 && req.Rows > 0 {
		sess.Resize(req.Cols-1, req.Rows)
		sess.Resume()
		sess.Resize(req.Cols, req.Rows)
	} else {
		sess.Resume()
	}

	// Send OK response before switching to I/O mode
	if err := codec.Encode(protocol.Response{OK: true}); err != nil {
		return protocol.Response{OK: false, Error: err.Error()}
	}

	// I/O forwarding loop
	s.forwardIO(sess, conn)

	// Pause the session when detached
	sess.Pause()

	// Clean up attachment tracking
	s.attachMu.Lock()
	delete(s.attachConn, sess.ID)
	s.attachMu.Unlock()

	return protocol.Response{OK: true}
}

func (s *Server) forwardIO(sess *session.Session, conn net.Conn) {
	pty := sess.Pty()
	ioCodec := protocol.NewIOCodec(conn, conn)

	done := make(chan struct{})

	// PTY -> Client
	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := pty.Read(buf)
			if n > 0 {
				if err := ioCodec.WriteData(buf[:n]); err != nil {
					break
				}
			}
			if err != nil {
				ioCodec.WriteEOF()
				break
			}
		}
		close(done)
	}()

	// Client -> PTY
	go func() {
		for {
			pkt, err := ioCodec.ReadPacket()
			if err != nil {
				if err != io.EOF {
					fmt.Fprintf(os.Stderr, "read packet: %v\n", err)
				}
				return
			}

			switch pkt.Type {
			case protocol.PacketData:
				pty.Write(pkt.Payload)

			case protocol.PacketResize:
				cols, rows, err := protocol.ParseResize(pkt.Payload)
				if err == nil {
					sess.Resize(cols, rows)
				}

			case protocol.PacketDetach:
				return

			case protocol.PacketEOF:
				return
			}
		}
	}()

	// Wait for session exit or disconnect
	select {
	case <-done:
	case <-sess.Done():
		ioCodec.WriteEOF()
	}
}
