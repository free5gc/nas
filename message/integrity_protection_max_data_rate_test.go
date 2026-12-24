package message

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseGSMRejectsTruncatedIntegrityProtectionMaxDataRate(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		wire []byte
	}{
		{
			name: "PDU session establishment request without mandatory IE",
			// EPD, PDUSessId, PTI, MsgType; the mandatory V IE is missing.
			wire: []byte{0x2e, 0x05, 0x01, 0xc1},
		},
		{
			name: "PDU session establishment request with one of two octets",
			wire: []byte{0x2e, 0x05, 0x01, 0xc1, 0xd5},
		},
		{
			name: "PDU session modification request truncated after IEI",
			// EPD, PDUSessId, PTI, MsgType; TV IE 0x13 has no value octets.
			wire: []byte{0x2e, 0x05, 0x01, 0xc9, 0x13},
		},
		{
			name: "PDU session modification request truncated after one value octet",
			wire: []byte{0x2e, 0x05, 0x01, 0xc9, 0x13, 0x01},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseGSM(tc.wire)
			require.Error(t, err)
			require.NotContains(t, err.Error(), "panic")
			require.ErrorContains(t, err, "IntegrityProtectionMaxDataRate")
		})
	}
}
