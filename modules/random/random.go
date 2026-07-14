package random

import (
	"crypto/rand"
	"encoding/hex"
	"math/big"
)

func String(length int, cs Charset) string {
	table := charsetTables[cs]
	tableLen := big.NewInt(int64(len(table)))
	out := make([]byte, length)
	for i := 0; i < length; i++ {
		n, err := rand.Int(rand.Reader, tableLen)
		if err != nil {
			panic("random: crypto/rand failed: " + err.Error())
		}
		out[i] = table[n.Int64()]
	}
	return string(out)
}

func Hex(byteLen int) string {
	b := Bytes(byteLen)
	return hex.EncodeToString(b)
}

func Bytes(n int) []byte {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic("random: crypto/rand failed: " + err.Error())
	}
	return b
}