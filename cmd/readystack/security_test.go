package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestTransferCommandsDisabled(t *testing.T) {
	for _, cmd := range []string{"pack-data", "restore-data", "send-file", "receive-file"} {
		err := run([]string{cmd, "a", "b"}, &bytes.Buffer{})
		if err == nil || !strings.Contains(err.Error(), "disabled") {
			t.Errorf("%s: %v", cmd, err)
		}
	}
}
