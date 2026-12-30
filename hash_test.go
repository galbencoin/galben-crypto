// Comparison of both functions with fixed SHA3 vectors.

package crypto

import (
	"fmt"
	"strings"
	"testing"
)

func TestSHA3Vectors(t *testing.T) {
	for _, tc := range []struct{ input, want384, want512 string }{
		{"", "0c63a75b845e4f7d01107d852e4c2485c51a50aaaa94fc61995e71bbee983a2ac3713831264adb47fb6bd1e058d5f004", "a69f73cca23a9ac5c8b567dc185a756e97c982164fe25859e0d1dcc1475c80a615b2123af1f5f94c11e3e9402c3ac558f500199d95b6d3e301758586281dcd26"},
		{"abc", "ec01498288516fc926459f58e2c6ad8df9b473cb0fc08c2596da7cf0e49be4b298d88cea927ac7f539f1edf228376d25", "b751850b1a57168a5693cd924b6b096e08f621827444f70d884f5d0240d2712e10e116e9192af3c91a7ec57647e3934057340b4cf408d5a56592f8274eec53f0"},
		{strings.Repeat("\xa3", 200), "1881de2ca7e41ef95dc4732b8f5f002b189cc1e42b74168ed1732649ce1dbcdd76197a31fd55ee989f2d7050dd473e8f", "e76dfad22084a8b1467fcf2ffa58361bec7628edf5f3fdc0e4805dc48caeeca81b7c13c30adf52a3659584739a2df46be589c51ca1a4a8416df6545a1ce8ba00"},
	} {
		data := []byte(tc.input)
		if fmt.Sprintf("%x", SHA3Sum384(data)) != tc.want384 {
			t.Errorf("SHA3-384: %q", tc.input)
		}
		if fmt.Sprintf("%x", SHA3Sum512(data)) != tc.want512 {
			t.Errorf("SHA3-512: %q", tc.input)
		}
	}
}
