package main

import (
	"fmt"
	"math/rand"
	"time"
	"os"
	"strconv"
)

func passgen(l int) string {
	const chars = "abcdefghijklmnopqrstuvABCDEFGHIJKLMNOPQRSTUV1234567890@#&$%-_!;:.?"

	rand.Seed(time.Now().UnixNano())
	pass := make([]byte, l)

	for i := 0; i < l; i++ {
		ind := rand.Intn(len(chars))
		pass[i] = chars[ind]
	}
	return string(pass)
}

func help() {
	fmt.Println("passgo | a simple CLI password generator written in 🇬 🇴")
	fmt.Printf("\nusage:\n\n")
	fmt.Printf("passgo <password length>\n\n")
}

func main() {
	var password string = ""
	if len(os.Args) < 2 {
		password = passgen(12)
		fmt.Println(password)
		return
	} else {
		if os.Args[1] == "help" {
			help()
		} else {
			if i, err := strconv.Atoi(os.Args[1]); err != nil {
				password = "invalid input"
			} else {
				password = passgen(i)
			}
			fmt.Println(password)
		}

	}
}
