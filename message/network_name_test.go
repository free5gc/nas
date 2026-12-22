package message

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseGMMRejectsNetworkNameWithInvalidSpareBits(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		wire []byte
	}{
		{
			name: "Configuration Update Command - FullNameForNw",
			// EPD, SecHdr, MsgType; FullNameForNw TLV, IEI 0x43, length 1, value 0x07.
			wire: []byte{0x7e, 0x00, 0x54, 0x43, 0x01, 0x07},
		},
		{
			name: "Configuration Update Command - FullNameForNw with Ext bit set",
			// Ext bit set is the normal encoding of a network name; spare bits 7
			// with no text octets are still invalid.
			wire: []byte{0x7e, 0x00, 0x54, 0x43, 0x01, 0x87},
		},
		{
			name: "Configuration Update Command - ShortNameForNw",
			// ShortNameForNw TLV, IEI 0x45, length 1, value 0x07.
			wire: []byte{0x7e, 0x00, 0x54, 0x45, 0x01, 0x07},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseGMM(tc.wire)
			require.Error(t, err)
			require.NotContains(t, err.Error(), "panic")
			require.ErrorContains(t, err, "NwName")
		})
	}
}
