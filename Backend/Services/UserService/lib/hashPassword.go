package lib

import (
	"golang.org/x/crypto/bcrypt"
)

func HashPassword(passwordInput string)(string, error){
	bytes, err := bcrypt.GenerateFromPassword([]byte(passwordInput), 12)
	return string(bytes), err
}

func VerifyPassword(passwordInput string, hashString string) bool{
	err := bcrypt.CompareHashAndPassword([]byte(hashString), []byte(passwordInput))
	if err == nil{
		return true
	}
	return false
}