package shortener

import (
	"crypto/md5"
	"fmt"
)

const base62Chars = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
const hashLength = 7

/*
"https://google.com"
    ↓  md5.Sum
[16 raw bytes of MD5]
    ↓  take first 8 bytes, pack into uint64
13850368776078770419
    ↓  base62Encode
"aB3x9Qz"
*/

func GenerateHash(url string, attempt int) string {
	input := url
	if attempt > 0 {
		// appending -1, -2 produces a different MD5 each time
		input = fmt.Sprintf("%s-%d", url, attempt)
	}

	sum := md5.Sum([]byte(input))

	// take the first 8 bytes of the MD5 output and pack them into one uint64.
	// each iteration shifts the existing bits left by 8 positions (making room), then ORs in the next byte.
	var num uint64
	for i := range 8 {
		num = num<<8 | uint64(sum[i])
	}

	return base62Encode(num, hashLength)
}

// same algorithm as converting a decimal number to another base
func base62Encode(num uint64, length int) string {
	result := make([]byte, length)
	for i := length - 1; i >= 0; i-- {
		result[i] = base62Chars[num%62]
		num /= 62
	}
	return string(result)
}
