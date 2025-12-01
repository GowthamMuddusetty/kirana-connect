package utils

import (
	"encoding/hex"
	"fmt"
)

// ConvertBinaryToUUID converts a 16-byte binary UUID to string format.
func ConvertBinaryToUUID(binUUID []byte) string {
	if len(binUUID) != 16 {
		return ""
	}

	hexStr := hex.EncodeToString(binUUID)
	return fmt.Sprintf("%s-%s-%s-%s-%s",
		hexStr[0:8],
		hexStr[8:12],
		hexStr[12:16],
		hexStr[16:20],
		hexStr[20:],
	)
}
