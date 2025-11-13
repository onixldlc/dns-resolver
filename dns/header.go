package dns

import "encoding/binary"

// #################################
// ## 4.1.1 header section format ##
// #################################
type Header struct {
	ID      uint16
	Flags   *Flags
	QDcount uint16
	ANcount uint16
	NScount uint16
	ARcount uint16
}

func NewHeader() *Header {
	return &Header{
		Flags: NewFlags(),
	}
}

func (h *Header) SetID(id uint16) {
	h.ID = id
}

func (h *Header) GetID() uint16 {
	return h.ID
}

func (h *Header) ToBytes() []byte {
	buf := make([]byte, 12)
	binary.BigEndian.PutUint16(buf[0:2], h.ID)
	binary.BigEndian.PutUint16(buf[2:4], h.Flags.ToUint16())
	binary.BigEndian.PutUint16(buf[4:6], h.QDcount)
	binary.BigEndian.PutUint16(buf[6:8], h.ANcount)
	binary.BigEndian.PutUint16(buf[8:10], h.NScount)
	binary.BigEndian.PutUint16(buf[10:12], h.ARcount)
	return buf
}

type Flags struct {
	QR    bool  // Query/Response
	OP    uint8 // Opcode (4 bits)
	AA    bool  // Authoritative Answer
	TC    bool  // Truncated
	RD    bool  // Recursion Desired
	RA    bool  // Recursion Available
	Z     uint8 // Reserved (3 bits)
	Rcode uint8 // Response Code (4 bits)
}

func NewFlags() *Flags {
	return &Flags{}
}

func (f *Flags) SetQuery() {
	f.QR = false
}

func (f *Flags) SetResponse() {
	f.QR = true
}

func (f *Flags) IsQuery() bool {
	return !f.QR
}

func (f *Flags) IsResponse() bool {
	return f.QR
}

func (f *Flags) SetAuthoritative(auth bool) {
	f.AA = auth
}

func (f *Flags) IsAuthoritative() bool {
	return f.AA
}

func (f *Flags) SetTruncated(trunc bool) {
	f.TC = trunc
}

func (f *Flags) IsTruncated() bool {
	return f.TC
}

func (f *Flags) SetRecursionDesired(rd bool) {
	f.RD = rd
}

func (f *Flags) IsRecursionDesired() bool {
	return f.RD
}

func (f *Flags) SetRecursionAvailable(ra bool) {
	f.RA = ra
}

func (f *Flags) IsRecursionAvailable() bool {
	return f.RA
}

func (f *Flags) SetResponseCode(code uint8) {
	f.Rcode = code & 0x0F // Ensure only 4 bits
}

func (f *Flags) GetResponseCode() uint8 {
	return f.Rcode
}

func (f *Flags) ToUint16() uint16 {
	var flags uint16
	if f.QR {
		flags |= 1 << 15
	}
	flags |= uint16(f.OP&0x0F) << 11
	if f.AA {
		flags |= 1 << 10
	}
	if f.TC {
		flags |= 1 << 9
	}
	if f.RD {
		flags |= 1 << 8
	}
	if f.RA {
		flags |= 1 << 7
	}
	flags |= uint16(f.Z&0x07) << 4
	flags |= uint16(f.Rcode & 0x0F)
	return flags
}
