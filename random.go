package main

import (
	"math/rand"
	"time"
)

var randomSrc = rand.NewSource(time.Now().UnixNano())

const (
	SOURCE_LOWERCASE string = "abcdefghijklmnopqrstuvwxyz"
	SOURCE_UPPERCASE string = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	SOURCE_NUMBER    string = "1234567890"
)

func getSource(source *selectSource) string {

	output := SOURCE_LOWERCASE

	switch source.Key {
	case WITH_NUMBER:
		output += SOURCE_NUMBER
	case WITH_UPPERCASE:
		output += SOURCE_UPPERCASE
	case WITH_UPPERCASE_NUMBER:
		output += SOURCE_UPPERCASE
		output += SOURCE_NUMBER
	}

	return output
}

func randStringBytesMaskImpr(sourceBytes string, n int) string {

	const (
		letterIdxBits = 6                    // 6 bits to represent a letter index
		letterIdxMask = 1<<letterIdxBits - 1 // All 1-bits, as many as letterIdxBits
		letterIdxMax  = 63 / letterIdxBits   // # of letter indices fitting in 63 bits
	)

	b := make([]byte, n)
	// A rand.Int63() generates 63 random bits, enough for letterIdxMax letters!
	for i, cache, remain := n-1, randomSrc.Int63(), letterIdxMax; i >= 0; {
		if remain == 0 {
			cache, remain = randomSrc.Int63(), letterIdxMax
		}
		if idx := int(cache & letterIdxMask); idx < len(sourceBytes) {
			b[i] = sourceBytes[idx]
			i--
		}
		cache >>= letterIdxBits
		remain--
	}

	return string(b)
}
