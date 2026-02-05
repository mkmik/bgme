package protocol

// Request types for the control API
const (
	TypeCreateSession = "create_session"
	TypeListSessions  = "list_sessions"
	TypeAttach        = "attach"
	TypeDetach        = "detach"
	TypeResize        = "resize"
	TypeStopSession   = "stop_session"
	TypePing          = "ping"
)

// Request is the envelope for all control API requests.
type Request struct {
	Type string `json:"type"`

	// CreateSession fields
	Name string   `json:"name,omitempty"`
	Argv []string `json:"argv,omitempty"`
	Env  []string `json:"env,omitempty"`
	Cwd  string   `json:"cwd,omitempty"`
	Term string   `json:"term,omitempty"`

	// Attach/Resize/Detach/Stop fields
	SessionID string `json:"session_id,omitempty"`
	Cols      uint16 `json:"cols,omitempty"`
	Rows      uint16 `json:"rows,omitempty"`

	// StopSession fields
	Signal int `json:"signal,omitempty"`
}

// Response is the envelope for all control API responses.
type Response struct {
	OK    bool   `json:"ok"`
	Error string `json:"error,omitempty"`

	// CreateSession response
	SessionID string `json:"session_id,omitempty"`
	Name      string `json:"name,omitempty"`

	// ListSessions response
	Sessions []SessionInfo `json:"sessions,omitempty"`
}

// SessionInfo describes a session in list responses.
type SessionInfo struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Argv    string `json:"argv"`
	Running bool   `json:"running"`
	Pid     int    `json:"pid"`
}
