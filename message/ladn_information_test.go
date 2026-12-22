package message

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseGMMRejectsMalformedLADNInfo(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		wire []byte
	}{
		{
			name: "Configuration Update Command - DNN length wraps",
			// EPD, SecHdr, MsgType; LADNInfo TLV-E (0x79), length 1, value 0xff.
			wire: []byte{0x7e, 0x00, 0x54, 0x79, 0x00, 0x01, 0xff},
		},
		{
			name: "Configuration Update Command - missing TAI length",
			// EPD, SecHdr, MsgType; LADNInfo TLV-E (0x79), length 3, DNN only.
			wire: []byte{0x7e, 0x00, 0x54, 0x79, 0x00, 0x03, 0x02, 0x01, 0x61},
		},
		{
			name: "Registration Accept - DNN length wraps",
			// EPD, SecHdr, MsgType; RegResult5GS LV (0x01, 0x01);
			// LADNInfo TLV-E (0x79), length 1, value 0xff.
			wire: []byte{0x7e, 0x00, 0x42, 0x01, 0x01, 0x79, 0x00, 0x01, 0xff},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseGMM(tc.wire)
			require.Error(t, err)
			require.NotContains(t, err.Error(), "panic")
			require.ErrorContains(t, err, "LADNInfo")
		})
	}
}

func TestParseGMMAcceptsLongLADNInfo(t *testing.T) {
	t.Parallel()

	entry := []byte{
		0x04,
		0x03, 0x61, 0x62, 0x63,
		0x07,
		0x00, 0x13, 0x00, 0x13, 0x00, 0x00, 0x01,
	}
	payload := bytes.Repeat(entry, 20) // 260 octets, above 255
	ieLen := []byte{0x01, 0x04}        // TLV-E length 260

	t.Run("Configuration Update Command", func(t *testing.T) {
		wire := append([]byte{0x7e, 0x00, 0x54, 0x79}, ieLen...)
		wire = append(wire, payload...)

		m, err := ParseGMM(wire)
		require.NoError(t, err)
		msg, ok := m.(*CfgUpdateCmd)
		require.True(t, ok)
		require.NotNil(t, msg.LADNInfo)
		require.Len(t, msg.LADNInfo.DnnTai, 20)
	})

	t.Run("Registration Accept", func(t *testing.T) {
		wire := append([]byte{0x7e, 0x00, 0x42, 0x01, 0x01, 0x79}, ieLen...)
		wire = append(wire, payload...)

		m, err := ParseGMM(wire)
		require.NoError(t, err)
		msg, ok := m.(*RegAccept)
		require.True(t, ok)
		require.NotNil(t, msg.LADNInfo)
		require.Len(t, msg.LADNInfo.DnnTai, 20)
	})
}
