package dbusmini

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

// Message types and flags.
const (
	TypeMethodCall   = 1
	TypeMethodReturn = 2
	TypeError        = 3
	TypeSignal       = 4

	FlagNoReply = 0x1

	maxMessage = 1 << 24 // the specification allows 128 MiB; nothing here sends or wants more than this
)

// Message is one D-Bus message with its body decoded.
type Message struct {
	Type, Flags byte
	Serial      uint32
	ReplySerial uint32
	Path        ObjectPath
	Iface       string
	Member      string
	ErrName     string
	Dest        string
	Sender      string
	Sig         string
	Body        []any
}

const (
	fPath = 1 + iota
	fIface
	fMember
	fErrName
	fReplySerial
	fDest
	fSender
	fSig
)

// Marshal encodes m little endian. Sig is derived from the body when empty and a body is given as a Variant-less
// list: callers set Sig explicitly (the Go values do not say whether an int is an i or a u).
func (m *Message) Marshal() ([]byte, error) {
	switch m.Type {
	case TypeMethodCall:
		if m.Path == "" || m.Member == "" {
			return nil, errors.New("dbus: a method call needs a path and a member")
		}
	case TypeSignal:
		if m.Path == "" || m.Member == "" || m.Iface == "" {
			return nil, errors.New("dbus: a signal needs a path, an interface and a member")
		}
	case TypeMethodReturn:
		if m.ReplySerial == 0 {
			return nil, errors.New("dbus: a reply needs a reply serial")
		}
	case TypeError:
		if m.ReplySerial == 0 || m.ErrName == "" {
			return nil, errors.New("dbus: an error needs a reply serial and a name")
		}
	default:
		return nil, fmt.Errorf("dbus: message type %d", m.Type)
	}
	if m.Serial == 0 {
		return nil, errors.New("dbus: serial 0")
	}
	var fields []any
	add := func(code byte, sig string, v any) { fields = append(fields, Struct{code, Variant{sig, v}}) }
	if m.Path != "" {
		add(fPath, "o", m.Path)
	}
	if m.Iface != "" {
		add(fIface, "s", m.Iface)
	}
	if m.Member != "" {
		add(fMember, "s", m.Member)
	}
	if m.ErrName != "" {
		add(fErrName, "s", m.ErrName)
	}
	if m.ReplySerial != 0 {
		add(fReplySerial, "u", m.ReplySerial)
	}
	if m.Dest != "" {
		add(fDest, "s", m.Dest)
	}
	if m.Sender != "" {
		add(fSender, "s", m.Sender)
	}
	if m.Sig != "" {
		add(fSig, "g", Signature(m.Sig))
	}
	// the fixed part is 12 bytes, so the fields' length word is at 12 and the body starts at the next multiple of 8
	hdr, err := marshalAt("a(yv)", []any{fields}, 12)
	if err != nil {
		return nil, err
	}
	bodyStart := 12 + len(hdr)
	pad := (8 - bodyStart%8) % 8
	body, err := marshalAt(m.Sig, m.Body, bodyStart+pad)
	if err != nil {
		return nil, err
	}
	if len(body) > maxMessage {
		return nil, errors.New("dbus: message too large")
	}
	out := make([]byte, 0, bodyStart+pad+len(body))
	out = append(out, 'l', m.Type, m.Flags, 1)
	out = binary.LittleEndian.AppendUint32(out, uint32(len(body)))
	out = binary.LittleEndian.AppendUint32(out, m.Serial)
	out = append(out, hdr...)
	out = append(out, make([]byte, pad)...)
	return append(out, body...), nil
}

// ReadMessage reads and decodes one message from r.
func ReadMessage(r io.Reader) (*Message, error) {
	fixed := make([]byte, 16)
	if _, err := io.ReadFull(r, fixed); err != nil {
		return nil, err
	}
	var order binary.ByteOrder
	switch fixed[0] {
	case 'l':
		order = binary.LittleEndian
	case 'B':
		order = binary.BigEndian
	default:
		return nil, errors.New("dbus: bad byte order marker")
	}
	if fixed[3] != 1 {
		return nil, fmt.Errorf("dbus: protocol version %d", fixed[3])
	}
	bodyLen := order.Uint32(fixed[4:])
	fieldsLen := order.Uint32(fixed[12:])
	if bodyLen > maxMessage || fieldsLen > maxArray {
		return nil, errors.New("dbus: message too large")
	}
	pad := (8 - (16+int(fieldsLen))%8) % 8
	rest := make([]byte, int(fieldsLen)+pad+int(bodyLen))
	if _, err := io.ReadFull(r, rest); err != nil {
		return nil, err
	}
	m := &Message{Type: fixed[1], Flags: fixed[2], Serial: order.Uint32(fixed[8:])}
	big := fixed[0] == 'B'
	// decode the field array with its length word: re-assemble it so alignment (offset 12) stays right
	hdr := append(append([]byte{}, fixed[12:]...), rest[:fieldsLen]...)
	vals, err := unmarshalAt("a(yv)", hdr, big, 12)
	if err != nil {
		return nil, err
	}
	for _, f := range vals[0].([]any) {
		st := f.(Struct)
		code, v := st[0].(byte), st[1].(Variant).Val
		switch code {
		case fPath:
			m.Path, _ = v.(ObjectPath)
		case fIface:
			m.Iface, _ = v.(string)
		case fMember:
			m.Member, _ = v.(string)
		case fErrName:
			m.ErrName, _ = v.(string)
		case fReplySerial:
			m.ReplySerial, _ = v.(uint32)
		case fDest:
			m.Dest, _ = v.(string)
		case fSender:
			m.Sender, _ = v.(string)
		case fSig:
			s, _ := v.(Signature)
			m.Sig = string(s)
		}
	}
	if bodyLen > 0 {
		if m.Sig == "" {
			return nil, errors.New("dbus: a body without a signature")
		}
		bodyStart := 16 + int(fieldsLen) + pad
		if m.Body, err = unmarshalAt(m.Sig, rest[int(fieldsLen)+pad:], big, bodyStart); err != nil {
			return nil, err
		}
	}
	return m, nil
}
