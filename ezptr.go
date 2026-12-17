package ezpwngo

import (
	"fmt"
	"strconv"
)

type Ptr64 int64

// NewPtr64FromString creates a 64-bit pointer from a hexadecimal string.
func NewPtr64FromString(s string) Ptr64 {
	v, _ := strconv.ParseInt(s, 16, 64)
	return Ptr64(v)
}

// ToBytes converts the pointer to an 8-byte little-endian byte slice.
func (p Ptr64) ToBytes() []byte {
	// Little Endian: least significant byte comes first
	r := make([]byte, 8)
	for i := 0; i < 8; i++ {
		r[i] = byte(p >> (uint(8 - i) * 8) & 0xFF)
	}
	return r
}

// ToString converts the pointer back to a hexadecimal string.
func (p Ptr64) ToString() string {
	return fmt.Sprintf("%x", p)
}
