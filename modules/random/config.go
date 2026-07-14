package random

type Charset int

const (
	Alpha Charset = iota
	AlphaLower
	AlphaUpper
	Alphanumeric
	AlphanumericLower
	Digit
	HexChars
	URLSafe
)

var charsetTables = map[Charset]string{
	Alpha:             "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz",
	AlphaLower:        "abcdefghijklmnopqrstuvwxyz",
	AlphaUpper:        "ABCDEFGHIJKLMNOPQRSTUVWXYZ",
	Alphanumeric:      "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789",
	AlphanumericLower: "abcdefghijklmnopqrstuvwxyz0123456789",
	Digit:             "0123456789",
	HexChars:          "0123456789abcdef",
	URLSafe:           "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_",
}