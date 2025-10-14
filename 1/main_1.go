package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

func getType(v interface{}) string {
	return fmt.Sprintf("%T", v)
}

func convertToString(v interface{}) string {
	return fmt.Sprintf("%v", v)
}

func combineToString(vars ...interface{}) string {
	var result string
	for i, v := range vars {
		if i > 0 {
			result += " "
		}
		result += convertToString(v)
	}
	return result
}

func stringToRunes(s string) []rune {
	return []rune(s)
}

func hashWithSalt(runes []rune, salt string) string {
	str := string(runes)
	mid := len(str) / 2
	salted := str[:mid] + salt + str[mid:]
	hash := sha256.Sum256([]byte(salted))
	return hex.EncodeToString(hash[:])
}

func main() {
	var numDecimal int = 42
	var numOctal int = 052      
	var numHexadecimal int = 0x2A 
	var pi float64 = 3.14
	var name string = "Golang"
	var isActive bool = true
	var complexNum complex64 = 1 + 2i

	fmt.Printf("Type of numDecimal: %s\n", getType(numDecimal))
	fmt.Printf("Type of numOctal: %s\n", getType(numOctal))
	fmt.Printf("Type of numHexadecimal: %s\n", getType(numHexadecimal))
	fmt.Printf("Type of pi: %s\n", getType(pi))
	fmt.Printf("Type of name: %s\n", getType(name))
	fmt.Printf("Type of isActive: %s\n", getType(isActive))
	fmt.Printf("Type of complexNum: %s\n", getType(complexNum))

	combinedString := combineToString(
		numDecimal, numOctal, numHexadecimal, pi, name, isActive, complexNum,
	)
	fmt.Println("Combined string:", combinedString)

	runes := stringToRunes(combinedString)
	fmt.Printf("Runes: %v\n", runes)

	hash := hashWithSalt(runes, "go-2024")
	fmt.Printf("SHA256 hash: %s\n", hash)
}