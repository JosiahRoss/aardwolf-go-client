package app

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
	"time"

	"github.com/JosiahRoss/aardwolf-go-client/internal/gmcp"
	"github.com/JosiahRoss/aardwolf-go-client/internal/telnet"
)

// RunPlain is a minimal interactive mode without a TUI.
// It exists mainly to verify connectivity/parsing in terminals where full-screen UIs are problematic.
func RunPlain(addr string, cfg Config) error {
	d := net.Dialer{Timeout: 10 * time.Second}
	conn, err := d.Dial("tcp", addr)
	if err != nil {
		return err
	}
	defer conn.Close()

	var conLog *os.File
	if cfg.ConLog != "" {
		f, ferr := os.OpenFile(cfg.ConLog, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o600)
		if ferr != nil {
			return ferr
		}
		conLog = f
		defer conLog.Close()
	}

	fmt.Printf("connected %s (plain mode)\n", addr)
	fmt.Printf("type /quit to exit\n\n")

	// Basic negotiation requests.
	_, _ = conn.Write(telnet.Command(telnet.WILL, telnet.OPT_GMCP))
	_, _ = conn.Write(telnet.Command(telnet.WILL, telnet.OPT_NAWS))
	_, _ = conn.Write(telnet.Command(telnet.WILL, telnet.OPT_TTYPE))
	_, _ = conn.Write(telnet.Subneg(telnet.OPT_NAWS, []byte{0, 120, 0, 40}))

	done := make(chan error, 2)

	// Reader
	go func() {
		p := telnet.NewParser()
		r := bufio.NewReaderSize(conn, 64*1024)
		var lineBuf strings.Builder

		for {
			_ = conn.SetReadDeadline(time.Now().Add(250 * time.Millisecond))
			chunk := make([]byte, 4096)
			n, err := r.Read(chunk)
			if n > 0 {
				data, events, perr := p.Feed(chunk[:n])
				if perr != nil {
					fmt.Fprintf(os.Stderr, "parse error: %v\n", perr)
				}
				for _, ev := range events {
					if ev.Type == telnet.EventSubnegotiation && ev.SBOption == telnet.OPT_GMCP {
						msg := gmcp.Parse(ev.SBData)
						if msg.Module != "" {
							// keep it lightweight; print only module name
							_ = msg
						}
					}
				}

				for _, b := range data {
					if b == '\r' {
						continue
					}
					if b == '\n' {
						line := lineBuf.String()
						fmt.Println(line)
						if conLog != nil {
							_, _ = conLog.Write([]byte(line + "\n"))
						}
						lineBuf.Reset()
						continue
					}
					lineBuf.WriteByte(byte(b))
				}
			}
			if err != nil {
				if ne, ok := err.(net.Error); ok && ne.Timeout() {
					if lineBuf.Len() > 0 {
						line := lineBuf.String()
						fmt.Println(line)
						if conLog != nil {
							_, _ = conLog.Write([]byte(line + "\n"))
						}
						lineBuf.Reset()
					}
					continue
				}
				done <- err
				return
			}
		}
	}()

	// Writer (stdin)
	go func() {
		in := bufio.NewScanner(os.Stdin)
		for in.Scan() {
			s := strings.TrimSpace(in.Text())
			if s == "" {
				continue
			}
			if strings.EqualFold(s, "/quit") || strings.EqualFold(s, "/exit") {
				done <- nil
				return
			}
			_, werr := conn.Write([]byte(s + "\r\n"))
			if werr != nil {
				done <- werr
				return
			}
		}
		done <- in.Err()
	}()

	err = <-done
	return err
}
