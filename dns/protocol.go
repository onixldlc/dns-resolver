package dns

type DNS struct {
	Messages []*Message
}

func New() *DNS {
	return &DNS{
		Messages: []*Message{},
	}
}

func LoadMessage(data []byte) (*Message, error) {
	var message *Message = NewMessage()

	return message, nil
}

func CreateMessage(domain string) (*Message, error) {
	var message *Message = NewMessage()
	// setup header
	message.Header.ID = 0x241a
	message.Header.QDcount = 1
	message.Header.ANcount = 0
	message.Header.NScount = 0
	message.Header.ARcount = 0

	// setup flags
	message.Header.Flags.SetQuery()
	message.Header.Flags.SetAuthoritative(false)
	message.Header.Flags.SetTruncated(false)
	message.Header.Flags.SetRecursionDesired(true)
	message.Header.Flags.SetRecursionAvailable(false)
	message.Header.Flags.SetResponseCode(0)

	// setup question
	message.Question.SetDomainName(domain)
	message.Question.SetType(1)  // A record
	message.Question.SetClass(1) // IN class

	return message, nil
}
