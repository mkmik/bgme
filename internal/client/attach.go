package client

import (
	"io"
	"os"

	"mkm.pub/bgme/internal/protocol"
)

// AttachSession handles I/O forwarding for an attached session.
// Returns when detach is requested or the session ends.
func AttachSession(client *Client, term *Terminal) error {
	conn := client.Conn()
	ioCodec := protocol.NewIOCodec(conn, conn)

	// Set up resize handling
	resizeCh := term.WatchResize()
	defer term.StopWatchResize(resizeCh)

	done := make(chan struct{})
	errCh := make(chan error, 2)

	// Daemon -> Stdout
	go func() {
		for {
			pkt, err := ioCodec.ReadPacket()
			if err != nil {
				if err != io.EOF {
					errCh <- err
				}
				close(done)
				return
			}

			switch pkt.Type {
			case protocol.PacketData:
				os.Stdout.Write(pkt.Payload)
			case protocol.PacketEOF:
				close(done)
				return
			}
		}
	}()

	// Stdin -> Daemon
	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := os.Stdin.Read(buf)
			if n > 0 {
				// Check for detach sequence (Ctrl-\)
				for i := 0; i < n; i++ {
					if buf[i] == 0x1c { // SIGQUIT / Ctrl-\
						ioCodec.WriteDetach()
						return
					}
				}
				if err := ioCodec.WriteData(buf[:n]); err != nil {
					return
				}
			}
			if err != nil {
				ioCodec.WriteEOF()
				return
			}
		}
	}()

	// Resize handler
	go func() {
		for {
			select {
			case <-done:
				return
			case <-resizeCh:
				cols, rows, err := term.GetSize()
				if err == nil {
					ioCodec.WriteResize(cols, rows)
				}
			}
		}
	}()

	// Wait for completion
	<-done

	select {
	case err := <-errCh:
		return err
	default:
		return nil
	}
}
