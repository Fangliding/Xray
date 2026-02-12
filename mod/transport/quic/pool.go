package quic

import (
	"github.com/xtls/xray-core/common/bytespool"
)

func getBuffer() []byte {
	return bytespool.Alloc(2048)
}

func putBuffer(p []byte) {
	bytespool.Free(p)
}
