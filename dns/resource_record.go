package dns

// #######################################
// ## 4.1.3 resource record format     ##
// #######################################
type ResourceRecord struct {
	Name     []byte
	Type     uint16
	Class    uint16
	TTL      uint32
	RDlength uint16
	Rdata    []byte
}

func NewResourceRecord() *ResourceRecord {
	return &ResourceRecord{}
}

func (rr *ResourceRecord) SetName(name []byte) {
	rr.Name = name
}

func (rr *ResourceRecord) GetName() []byte {
	return rr.Name
}

func (rr *ResourceRecord) SetType(rrtype uint16) {
	rr.Type = rrtype
}

func (rr *ResourceRecord) GetType() uint16 {
	return rr.Type
}

func (rr *ResourceRecord) SetClass(class uint16) {
	rr.Class = class
}

func (rr *ResourceRecord) GetClass() uint16 {
	return rr.Class
}

func (rr *ResourceRecord) SetTTL(ttl uint32) {
	rr.TTL = ttl
}

func (rr *ResourceRecord) GetTTL() uint32 {
	return rr.TTL
}

func (rr *ResourceRecord) SetData(data []byte) {
	rr.Rdata = data
	rr.RDlength = uint16(len(data))
}

func (rr *ResourceRecord) GetData() []byte {
	return rr.Rdata
}
