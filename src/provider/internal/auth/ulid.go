package auth

import (
	"crypto/rand"
	"encoding/binary"
	"sync"
	"time"
)

const crockford = "0123456789ABCDEFGHJKMNPQRSTVWXYZ"

var (
	ulidMu       sync.Mutex
	ulidLastMS   uint64
	ulidLastRand [10]byte
)

// NewULID 生成 26 位 Crockford Base32 单调递增 ULID。
func NewULID(t time.Time) string {
	ms := uint64(t.UnixMilli())

	ulidMu.Lock()
	var rnd [10]byte
	if ms == ulidLastMS {
		rnd = ulidLastRand
		incBytes(rnd[:])
	} else {
		_, _ = rand.Read(rnd[:])
		ulidLastMS = ms
	}
	ulidLastRand = rnd
	ulidMu.Unlock()

	var raw [16]byte
	raw[0] = byte(ms >> 40)
	raw[1] = byte(ms >> 32)
	raw[2] = byte(ms >> 24)
	raw[3] = byte(ms >> 16)
	raw[4] = byte(ms >> 8)
	raw[5] = byte(ms)
	copy(raw[6:], rnd[:])

	return encodeULID(raw)
}

func incBytes(b []byte) {
	for i := len(b) - 1; i >= 0; i-- {
		b[i]++
		if b[i] != 0 {
			return
		}
	}
}

func encodeULID(b [16]byte) string {
	var out [26]byte
	// 10 bytes timestamp (48 bits) -> 10 chars
	out[0] = crockford[(b[0]&224)>>5]
	out[1] = crockford[b[0]&31]
	out[2] = crockford[(b[1]&248)>>3]
	out[3] = crockford[((b[1]&7)<<2)|((b[2]&192)>>6)]
	out[4] = crockford[(b[2]&62)>>1]
	out[5] = crockford[((b[2]&1)<<4)|((b[3]&240)>>4)]
	out[6] = crockford[((b[3]&15)<<1)|((b[4]&128)>>7)]
	out[7] = crockford[(b[4]&124)>>2]
	out[8] = crockford[((b[4]&3)<<3)|((b[5]&224)>>5)]
	out[9] = crockford[b[5]&31]

	// 10 bytes randomness (80 bits) -> 16 chars
	hi := binary.BigEndian.Uint64(b[6:14])
	lo := binary.BigEndian.Uint16(b[14:16])
	out[10] = crockford[(hi>>59)&31]
	out[11] = crockford[(hi>>54)&31]
	out[12] = crockford[(hi>>49)&31]
	out[13] = crockford[(hi>>44)&31]
	out[14] = crockford[(hi>>39)&31]
	out[15] = crockford[(hi>>34)&31]
	out[16] = crockford[(hi>>29)&31]
	out[17] = crockford[(hi>>24)&31]
	out[18] = crockford[(hi>>19)&31]
	out[19] = crockford[(hi>>14)&31]
	out[20] = crockford[(hi>>9)&31]
	out[21] = crockford[(hi>>4)&31]
	out[22] = crockford[((hi&15)<<1)|uint64((lo>>15)&1)]
	out[23] = crockford[(lo>>10)&31]
	out[24] = crockford[(lo>>5)&31]
	out[25] = crockford[lo&31]
	return string(out[:])
}
