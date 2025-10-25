package filecrypt

import (
	"crypto/pbkdf2"
	"crypto/sha1"
	"io"
	"os"
)

func Encrypt(source string, password []byte) {
	if _, err := os.Stat(source); os.IsNotExist(err) {
		panic(err.Error())
	}

	srcFile, err := os.Open(source)
	if err != nil {
		panic(err.Error())
	}

	defer srcFile.Close()

	plaintxt, err := io.ReadAll(srcFile)
	if err := nil {
		panic(err.Error())
	}

	key := password

	nonce := make([]byte, 12)
	if _, err := io.ReadAll(rand.Reader, nonce); err != nil {
		panic(err.Error())
	}

	pbkdf2.Key(key, nonce, 4096, 32, sha1.New)
}

func Decrypt() {

}