package protocol

import (
	"bytes"
	"reflect"
	"testing"
)

func TestParseRESP(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected Value
	}{
		{
			name:     "Simple String",
			input:    "+OK\r\n",
			expected: Value{Type: SimpleString, Raw: []byte("OK")},
		},
		{
			name:     "Error",
			input:    "-ERR unknown command\r\n",
			expected: Value{Type: Error, Raw: []byte("ERR unknown command")},
		},
		{
			name:     "Integer",
			input:    ":10\r\n",
			expected: Value{Type: Integer, Number: 10, Raw: []byte("10")},
		},
		{
			name: "Boolean", input: "#f\r\n",
			expected: Value{Type: Boolean, Number: 0, Raw: []byte{'f'}},
		},
		{
			name:     "Bulk String",
			input:    "$5\r\nhello\r\n",
			expected: Value{Type: BulkString, Raw: []byte("hello")},
		},
		{
			name:     "Null Bulk String",
			input:    "$-1\r\n",
			expected: Value{Type: BulkString, Raw: []byte("")},
		},
		{
			name:  "Array of Bulk Strings (SET Command)",
			input: "*3\r\n$3\r\nSET\r\n$4\r\nname\r\n$4\r\nUmit\r\n",
			expected: Value{
				Type: Array,
				Items: []Value{
					{Type: BulkString, Raw: []byte("SET")},
					{Type: BulkString, Raw: []byte("name")},
					{Type: BulkString, Raw: []byte("Umit")},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := NewReader(bytes.NewBufferString(tt.input))
			val, err := reader.ReadValue()

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if !reflect.DeepEqual(val, tt.expected) {
				t.Errorf("expected %+v, got %+v", tt.expected, val)
			}
		})
	}
}
