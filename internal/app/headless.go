package app

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/JosiahRoss/aardwolf-go-client/internal/gmcp"
	"github.com/JosiahRoss/aardwolf-go-client/internal/telnet"
)

// RunHeadless performs a minimal integration-style smoke test:
// - connects
// - negotiates GMCP/NAWS/TTYPE
// - reads/parses bytes for a short duration
// - optionally sends username/password (flags) to get past login prompts
// - returns error if expectations aren't met
func RunHeadless(addr string, cfg Config) error {
	d := net.Dialer{Timeout: 10 * time.Second}
	ctx, cancel := context.WithTimeout(context.Background(), cfg.HeadlessDuration)
	defer cancel()

	conn, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("headless: dial %s: %w", addr, err)
	}
	defer conn.Close()
	if cfg.HeadlessVerbose {
		fmt.Printf("connected %s\n", addr)
	}

	// Basic negotiation requests.
	_, _ = conn.Write(telnet.Command(telnet.WILL, telnet.OPT_GMCP))
	_, _ = conn.Write(telnet.Command(telnet.WILL, telnet.OPT_NAWS))
	_, _ = conn.Write(telnet.Command(telnet.WILL, telnet.OPT_TTYPE))
	// NAWS best-effort: 120x40.
	_, _ = conn.Write(telnet.Subneg(telnet.OPT_NAWS, []byte{0, 120, 0, 40}))

	if cfg.Username != "" {
		_, _ = conn.Write([]byte(cfg.Username + "\r\n"))
		if cfg.Password != "" {
			_, _ = conn.Write([]byte(cfg.Password + "\r\n"))
		}
	}

	p := telnet.NewParser()
	r := bufio.NewReaderSize(conn, 64*1024)

	var gotData bool
	var gotGMCP bool
	var lines int

	var lineBuf strings.Builder

	for {
		select {
		case <-ctx.Done():
			if cfg.ExpectAnyData && !gotData {
				return fmt.Errorf("headless: no display data received from %s within %s", addr, cfg.HeadlessDuration)
			}
			// GMCP is optional: you may not be logged in.
			if cfg.HeadlessVerbose {
				fmt.Printf("ok data=%v gmcp=%v lines=%d dur=%s\n", gotData, gotGMCP, lines, cfg.HeadlessDuration)
			}
			return nil
		default:
		}

		_ = conn.SetReadDeadline(time.Now().Add(800 * time.Millisecond))
		chunk := make([]byte, 4096)
		n, rerr := r.Read(chunk)
		if n > 0 {
			data, events, perr := p.Feed(chunk[:n])
			if perr != nil {
				return fmt.Errorf("headless: telnet parse: %w", perr)
			}
			for _, ev := range events {
				if ev.Type == telnet.EventSubnegotiation && ev.SBOption == telnet.OPT_GMCP {
					msg := gmcp.Parse(ev.SBData)
					if msg.Module != "" {
						gotGMCP = true
					}
				}
			}

			if len(data) > 0 {
				gotData = true
				for _, b := range data {
					if b == '\r' {
						continue
					}
					if b == '\n' {
						_ = lineBuf.String()
						lineBuf.Reset()
						lines++
						continue
					}
					lineBuf.WriteByte(byte(b))
				}
			}
		}

		// Keep going on timeouts; exit handled by ctx deadline.
		if ne, ok := rerr.(net.Error); ok && ne.Timeout() {
			continue
		}
		if rerr != nil {
			// EOF or other read error after receiving something is acceptable.
			if cfg.ExpectAnyData && !gotData {
				return fmt.Errorf("headless: read error before any data: %w", rerr)
			}
			_ = lines
			return nil
		}
	}
}
