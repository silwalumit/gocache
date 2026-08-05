package protocol

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strconv"
)

const (
	SimpleString = '+'
	Error        = '-'
	Integer      = ':'
	Array        = '*'
	BulkString   = '$'
	Boolean      = '#'
)

type Value struct {
	Type   byte
	Str    string
	Number int
	Items  []Value
}

type Reader struct {
	reader *bufio.Reader
}

func NewReader(r io.Reader) *Reader {
	return &Reader{reader: bufio.NewReader(r)}
}

func (r *Reader) ReadLine() ([]byte, error) {
	line, err := r.reader.ReadBytes('\n')

	if err != nil {
		return nil, err
	}

	if len(line) < 2 || line[len(line)-2] != '\r' {
		return nil, errors.New("invalid line ending, expected CRLF")
	}
	return line[:len(line)-2], nil
}

func (r *Reader) ReadValue() (Value, error) {
	typeByte, err := r.reader.ReadByte()

	if err != nil {
		return Value{}, err
	}

	switch typeByte {
	case SimpleString:
		line, err := r.ReadLine()
		return Value{Type: SimpleString, Str: string(line)}, err
	case Boolean:
		return r.readBool()
	case Error:
		line, err := r.ReadLine()
		return Value{Type: Error, Str: string(line)}, err
	case Integer:
		line, err := r.ReadLine()
		num, _ := strconv.Atoi(string(line))
		return Value{Type: Integer, Number: num}, err

	case BulkString:
		return r.readBulkString()

	case Array:
		return r.readArray()

	default:
		return Value{}, fmt.Errorf("unknown RESP type: %c", typeByte)
	}
}

func (r *Reader) readBulkString() (Value, error) {
	line, err := r.ReadLine()
	if err != nil {
		return Value{}, err
	}

	size, err := strconv.Atoi(string(line))

	if err != nil {
		return Value{}, err
	}

	if size == -1 { // Null BulkString
		return Value{Type: BulkString, Str: ""}, nil
	}

	buff := make([]byte, size+2)
	if _, err := io.ReadFull(r.reader, buff); err != nil {
		return Value{}, err
	}

	return Value{Type: BulkString, Str: string(buff[:size])}, nil
}

func (r *Reader) readArray() (Value, error) {
	line, err := r.ReadLine()

	if err != nil {
		return Value{}, err
	}

	count, err := strconv.Atoi(string(line))
	if err != nil {
		return Value{}, err
	}

	val := Value{Type: Array, Items: make([]Value, count)}

	for i := 0; i < count; i++ {
		elem, err := r.ReadValue()
		if err != nil {
			return Value{}, nil
		}
		val.Items[i] = elem
	}

	return val, nil
}

func (r *Reader) readBool() (Value, error) {
	line, err := r.ReadLine()
	if err != nil {
		return Value{}, err
	}

	switch string(line) {
	case "f":
		return Value{Type: Boolean, Number: 0}, nil
	case "t":
		return Value{Type: Boolean, Number: 1}, nil
	default:
		return Value{}, fmt.Errorf("Unknow value: %s for type boolean", line)
	}
}
