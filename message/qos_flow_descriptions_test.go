package message

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseGSMRejectsTruncatedQosFlowDescs(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		input []byte
	}{
		{
			name: "PDU session modification request, truncated GFBR downlink",
			input: []byte{
				0x2e, 0x05, 0x01, 0xc9,
				0x79, 0x00, 0x06,
				0x01, 0x20, 0x41, 0x03, 0x03, 0xff,
			},
		},
		{
			name: "PDU session modification request, truncated averaging window",
			input: []byte{
				0x2e, 0x05, 0x01, 0xc9,
				0x79, 0x00, 0x06,
				0x01, 0x20, 0x41, 0x06, 0x02, 0x00,
			},
		},
		{
			name: "PDU session modification request, fuzzer-found truncated payload",
			input: []byte{
				0x2e, 0x05, 0x01, 0xc9,
				0x79, 0x00, 0x06,
				0x9d, 0x04, 0x01, 0x03, 0x03, 0xff,
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			msg, err := ParseGSM(tc.input)
			require.Error(t, err)
			require.Nil(t, msg)
			require.NotContains(t, err.Error(), "panic")
			require.Contains(t, err.Error(), "QosFlowDescs")
		})
	}
}
