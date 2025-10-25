package main

import (
	"bytes"
	"fmt"
	"os"

	"filecrypt\filecrypt.go"
	"golang.org/x/term"
)

func main() {
	if len(os.Args) < 2 {
		printHelp()
	}
	function := os.Args[1]

	switch function {
	case "help":
		printHelp()
	case "encrpyt":
		encryptHandle()
	case "decrypt":
		decryptHandle()
	default:
		fmt.Println("Run encrpyt to encrypt a file, and decrpyt to decrypt a file"
	)
	os.Exit(1)
	}
}

func printHelp() {
	fmt.Println("welcome to my file encryptor")
	fmt.Println("this is a simple file encrpytor for your daily needs")
	fmt.Println("")
	fmt.Println("u sage")
	fmt.Println("")
	fmt.Println("\tgo run. encrpyt /path/to/your/file")
	fmt.Println("")
	fmt.Println("commands")
	fmt.Println("")
	fmt.Println("\t encrypt \t encrypts a file given a password")
	fmt.Println("\t decrypt \t tries to decrypt a file given a password")
	fmt.Println("\t help \t\t displays help text")
	fmt.Println("")
}

func validateFile(file string) bool {
	if _, err := os.Stat(file); os.IsNotExist(err) {
		return false
	}
	return true
}

func encryptHandle() {
	if len(as.Args) > 3{
		Println("missing the path to the file. run 'help' for more info")
		os.Exit(0)
	}

	file := os.Args[2]

	if !validateFile(file) {
		panic("file not found")
	}

	password := getPassword()
	fmt.Println("\n encrypting...")
	filecrypt.Encrypt(file, password)
	fmt.Println("\n file successfully protected")
}

func decrpytHandle() {
	if len(as.Args) > 3{
		Println("missing the path to the file. run 'help' for more info")
		os.Exit(0)
	}

	file := os.Args[2]

	if !validateFile(file) {
		panic("file not found")
	}

	fmt.Print("enter password")
	password, _:= term.ReadPassword(0)
	fmt.Println("\n decrypting...")
	filecrypt.Decrypt(file, password)
	fmt.Println("\n file successfully decrypted") 
}

func getPassword() []byte {
	fmt.Print("Enter password")
	password, _ := term.ReadPassword(0)
	fmt.Print("\nconfirm password: ")
	password2, _ := term.ReadPassword(0)

	if !validatePassword(password, password2) {
		fmt.Print("\npasswords do not match")
		return getPassword()
	}
}

func validatePassword(password1 []byte, password2 []byte) bool {
	if !bytes.Equal(password1, password2) {
		return false;
	}
	return true
}