package iorw

import (
	"testing"
)

type readWriteTest struct {
	sizeWritten  *bool
	sizeRead     *bool
	sizeBytes    []byte
	messageBytes []byte
}

func (rwt readWriteTest) Write(b []byte) (n int, err error) {
	if !*rwt.sizeWritten {
		copy(rwt.sizeBytes, b)
		*rwt.sizeWritten = true
	} else {
		copy(rwt.messageBytes, b)
	}

	return len(b), nil
}

func (rwt readWriteTest) Read(b []byte) (n int, err error) {
	if !*rwt.sizeRead {
		copy(b, rwt.sizeBytes)
		*rwt.sizeRead = true
	} else {
		copy(b, rwt.messageBytes)
	}
	return len(b), nil
}

func TestReadWrite(t *testing.T) {
	t.Parallel()

	var (
		message     = "Hello world!"
		sizeWritten = false
		sizeRead    = false
	)

	rwt := readWriteTest{
		sizeWritten:  &sizeWritten,
		sizeRead:     &sizeRead,
		sizeBytes:    make([]byte, 8),
		messageBytes: make([]byte, len([]byte(message))),
	}

	if err := WriteStr(rwt, message); err != nil {
		t.Errorf(err.Error())
	}

	response, err := ReadStr(rwt)
	if err != nil {
		t.Errorf(err.Error())
	}

	if response != message {
		t.Errorf("Expected response '%s' to be equal to original message '%s'!",
			response, message)
	}
}
