package random

import (
	"fmt"
	"math/rand"
	"time"
)

func GenerateRandomString(length int) string {
	characters := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	rand.Seed(time.Now().UnixNano())

	randomString := make([]byte, length)
	for i := 0; i < length; i++ {
		randomString[i] = characters[rand.Intn(len(characters))]
	}

	timestamp := time.Now().Unix()
	randomString = append(randomString, []byte(fmt.Sprintf("%d", timestamp))...)

	return string(randomString)

}

func main() {
	randomString := GenerateRandomString(30)

	fmt.Println("Random String:", randomString)
}
