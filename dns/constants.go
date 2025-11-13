package dns

const (
	// DNS Types
	TYPE_A     = 1
	TYPE_NS    = 2
	TYPE_CNAME = 5
	TYPE_MX    = 15
	TYPE_AAAA  = 28

	// DNS Classes
	CLASS_IN = 1

	// Response Codes
	RCODE_NO_ERROR        = 0
	RCODE_FORMAT_ERROR    = 1
	RCODE_SERVER_FAILURE  = 2
	RCODE_NAME_ERROR      = 3
	RCODE_NOT_IMPLEMENTED = 4
	RCODE_REFUSED         = 5

	OPCODE_QUERY  = 0
	OPCODE_IQUERY = 1
	OPCODE_STATUS = 2
)
