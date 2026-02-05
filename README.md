# bgme

A lightweight terminal backgrounding and reattachment system for Unix.

## Installation

```bash
go install ./cmd/bgme
```

## Usage

### Start a new session
```bash
bgme run -- htop
bgme run --name mywork -- vim project.go
```

### List sessions
```bash
bgme list
```

### Attach to a session
```bash
bgme attach mywork
bgme attach <session-id>
```

### Detach a session (from another shell)
```bash
bgme detach mywork
```

### Stop a session
```bash
bgme stop mywork
bgme stop --signal 9 mywork  # SIGKILL
```

### Run daemon in foreground (debugging)
```bash
bgme daemon
```

## Detaching

Press `Ctrl-\` to detach from an attached session. The session continues running in the background.

## How it works

- The daemon manages pseudo-terminals (PTYs) for backgrounded processes
- Sessions persist even when the client disconnects
- I/O is forwarded between your terminal and the session's PTY
- Window resize events are propagated to the background process

## Socket location

The daemon listens on a Unix socket at:
- `$XDG_RUNTIME_DIR/bgme/control.sock` (if `$XDG_RUNTIME_DIR` is set)
- `/tmp/bgme-$UID/bgme/control.sock` (fallback)
