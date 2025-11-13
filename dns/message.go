package dns

import "encoding/binary"

type Message struct {
	Header   *Header
	Question *Question
	Answer   *ResourceRecord
	NS       *ResourceRecord
	AR       *ResourceRecord
}

func NewMessage() *Message {
	return &Message{
		Header:   NewHeader(),
		Question: NewQuestion(),
		Answer:   NewResourceRecord(),
		NS:       NewResourceRecord(),
		AR:       NewResourceRecord(),
	}
}

func (m *Message) _setupHeader() []byte {
	var result = []byte{}
	var buffer []byte

	// setup header
	// |-- setup ID
	buffer = make([]byte, 2)
	binary.BigEndian.PutUint16(buffer, m.Header.GetID())
	result = append(result, buffer...)
	// |-- setup flags
	buffer = make([]byte, 2)
	binary.BigEndian.PutUint16(buffer, m.Header.Flags.ToUint16())
	result = append(result, buffer...)
	// |-- setup QDcount
	buffer = make([]byte, 2)
	binary.BigEndian.PutUint16(buffer, m.Header.QDcount)
	result = append(result, buffer...)
	// |-- setup ANcount
	buffer = make([]byte, 2)
	binary.BigEndian.PutUint16(buffer, m.Header.ANcount)
	result = append(result, buffer...)
	// |-- setup NScount
	buffer = make([]byte, 2)
	binary.BigEndian.PutUint16(buffer, m.Header.NScount)
	result = append(result, buffer...)
	// |-- setup ARcount
	buffer = make([]byte, 2)
	binary.BigEndian.PutUint16(buffer, m.Header.ARcount)
	result = append(result, buffer...)

	return result
}

func (m Message) _setupQuestion() []byte {
	var result = []byte{}
	var buffer []byte

	// setup question
	// |-- setup QNAME
	buffer = m.Question.GetName()
	result = append(result, buffer...)
	// |-- setup QTYPE
	buffer = make([]byte, 2)
	binary.BigEndian.PutUint16(buffer, m.Question.GetType())
	result = append(result, buffer...)
	// |-- setup QCLASS
	buffer = make([]byte, 2)
	binary.BigEndian.PutUint16(buffer, m.Question.GetClass())
	result = append(result, buffer...)

	return result
}

func (m Message) ToBytes() []byte {
	var result = []byte{}

	// setup header
	result = append(result, m._setupHeader()...)

	// setup question
	result = append(result, m._setupQuestion()...)

	return result
}
