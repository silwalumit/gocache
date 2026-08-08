package protocol

import "strconv"

var (
	OkBytes   = []byte("+OK\r\n")
	NullBytes = []byte("$-1\r\n")
	CRLFBytes = []byte("\r\n")
)

func SerializeSimpleString(s string) []byte {
	buf := make([]byte, 0, 1+len(s)+2)
	buf = append(buf, SimpleString)
	buf = append(buf, s...)
	buf = append(buf, CRLFBytes...)
	return buf
}

func SerializeError(msg string) []byte {
	buf := make([]byte, 0, 1+len(msg)+2)
	buf = append(buf, Error)
	buf = append(buf, msg...)
	buf = append(buf, CRLFBytes...)
	return buf
}
func SerializeNull() []byte {
	return NullBytes
}

func SerializeBulkBytes(b []byte) []byte {
	if b == nil {
		return NullBytes
	}

	byteSize := 1 + 10 + 2 + len(b) + 2
	buf := make([]byte, 0, byteSize)
	buf = append(buf, BulkString)
	buf = strconv.AppendInt(buf, int64(len(b)), 10)
	buf = append(buf, CRLFBytes...)
	buf = append(buf, b...)
	buf = append(buf, CRLFBytes...)

	return buf
}

func SerializeInteger(n int64) []byte {
	buf := make([]byte, 0, 1+20+2)
	buf = append(buf, Integer)
	buf = strconv.AppendInt(buf, n, 10)
	buf = append(buf, CRLFBytes...)
	return buf
}
