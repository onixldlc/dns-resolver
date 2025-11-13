package dns

import "strings"

// ###################################
// ## 4.1.2 question section format ##
// ###################################
type Question struct {
	QNAME  []byte
	QTYPE  uint16
	QCLASS uint16
}

func NewQuestion() *Question {
	return &Question{}
}

// EncodeDomainName encodes a domain name into DNS wire format
// Example: "www.google.com" -> [3]www[6]google[3]com[0]
func EncodeDomainName(domain string) []byte {
	var encoded []byte
	labels := strings.Split(domain, ".")

	for _, label := range labels {
		if len(label) > 0 {
			encoded = append(encoded, byte(len(label)))
			encoded = append(encoded, []byte(label)...)
		}
	}
	// Add null terminator
	encoded = append(encoded, 0)

	return encoded
}

func (q *Question) SetName(name []byte) {
	q.QNAME = name
}

func (q *Question) SetDomainName(domain string) {
	q.QNAME = EncodeDomainName(domain)
}

func (q *Question) GetName() []byte {
	return q.QNAME
}

func (q *Question) SetType(qtype uint16) {
	q.QTYPE = qtype
}

func (q *Question) GetType() uint16 {
	return q.QTYPE
}

func (q *Question) SetClass(qclass uint16) {
	q.QCLASS = qclass
}

func (q *Question) GetClass() uint16 {
	return q.QCLASS
}
