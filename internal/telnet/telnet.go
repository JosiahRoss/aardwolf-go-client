package telnet

// Minimal telnet parsing and negotiation helpers.
//
// We decode IAC command sequences and subnegotiations, and return "data"
// bytes that are intended for the terminal display. Negotiation decisions
// are handled by the caller by inspecting Events.

import "fmt"

const (
	IAC  = 255
	DONT = 254
	DO   = 253
	WONT = 252
	WILL = 251
	SB   = 250
	SE   = 240
)

const (
	OPT_ECHO              = 1
	OPT_SUPPRESS_GO_AHEAD = 3
	OPT_TTYPE             = 24
	OPT_NAWS              = 31
	OPT_LINEMODE          = 34
	OPT_NEW_ENVIRON       = 39
	OPT_GMCP              = 201
)

type EventType int

const (
	EventCommand EventType = iota
	EventSubnegotiation
)

type Event struct {
	Type EventType

	// For EventCommand
	Command byte
	Option  byte

	// For EventSubnegotiation
	SBOption byte
	SBData   []byte
}

type Parser struct {
	// State machine for IAC decoding.
	inIAC      bool
	seenCmd    bool
	cmd        byte
	inSB       bool
	sbOptSet   bool
	sbOpt      byte
	sbBuf      []byte
	sbIAC      bool
	maxSBBytes int
}

func NewParser() *Parser {
	return &Parser{
		maxSBBytes: 1024 * 1024, // hard cap for safety
	}
}

func (p *Parser) Feed(in []byte) (data []byte, events []Event, err error) {
	out := make([]byte, 0, len(in))
	var evs []Event

	for i := 0; i < len(in); i++ {
		b := in[i]

		if p.inSB {
			// Inside subnegotiation: look for IAC SE.
			if p.sbIAC {
				p.sbIAC = false
				if b == SE {
					// End SB
					evs = append(evs, Event{
						Type:     EventSubnegotiation,
						SBOption: p.sbOpt,
						SBData:   append([]byte(nil), p.sbBuf...),
					})
					p.inSB = false
					p.sbOptSet = false
					p.sbOpt = 0
					p.sbBuf = p.sbBuf[:0]
					continue
				}
				if b == IAC {
					// Escaped 0xFF within SB.
					if !p.sbOptSet {
						return nil, nil, fmt.Errorf("telnet: SB missing option")
					}
					p.sbBuf = append(p.sbBuf, IAC)
					continue
				}
				// Any other byte after IAC within SB: treat it as literal. (Conservative)
				if !p.sbOptSet {
					return nil, nil, fmt.Errorf("telnet: SB missing option")
				}
				p.sbBuf = append(p.sbBuf, IAC, b)
				continue
			}

			if !p.sbOptSet {
				p.sbOpt = b
				p.sbOptSet = true
				continue
			}

			if b == IAC {
				p.sbIAC = true
				continue
			}

			if len(p.sbBuf) >= p.maxSBBytes {
				return nil, nil, fmt.Errorf("telnet: SB too large")
			}
			p.sbBuf = append(p.sbBuf, b)
			continue
		}

		if p.inIAC {
			if !p.seenCmd {
				p.seenCmd = true
				p.cmd = b
				if b == IAC {
					// Escaped 0xFF in data.
					out = append(out, IAC)
					p.inIAC = false
					p.seenCmd = false
					p.cmd = 0
				} else if b == SB {
					p.inSB = true
					p.inIAC = false
					p.seenCmd = false
					p.cmd = 0
					p.sbOptSet = false
					p.sbOpt = 0
					p.sbBuf = p.sbBuf[:0]
					p.sbIAC = false
				} else if b == SE {
					// Unexpected SE in data stream; ignore.
					p.inIAC = false
					p.seenCmd = false
					p.cmd = 0
				} else if b == DO || b == DONT || b == WILL || b == WONT {
					// Next byte is option.
				} else {
					// Other 2-byte commands: ignore for now.
					p.inIAC = false
					p.seenCmd = false
					p.cmd = 0
				}
				continue
			}

			// cmd was DO/DONT/WILL/WONT and this is option.
			evs = append(evs, Event{
				Type:    EventCommand,
				Command: p.cmd,
				Option:  b,
			})
			p.inIAC = false
			p.seenCmd = false
			p.cmd = 0
			continue
		}

		if b == IAC {
			p.inIAC = true
			p.seenCmd = false
			p.cmd = 0
			continue
		}

		out = append(out, b)
	}

	return out, evs, nil
}

func Command(cmd, opt byte) []byte {
	return []byte{IAC, cmd, opt}
}

// SB constructs a subnegotiation packet: IAC SB opt data... IAC SE.
func Subneg(opt byte, data []byte) []byte {
	out := make([]byte, 0, 5+len(data))
	out = append(out, IAC, SB, opt)
	for _, b := range data {
		if b == IAC {
			out = append(out, IAC, IAC)
		} else {
			out = append(out, b)
		}
	}
	out = append(out, IAC, SE)
	return out
}
