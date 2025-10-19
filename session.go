package main

import (
	"errors"
	"fmt"
	"net/http"
)

var ErrAuth = errors.New("Unauthorized")

func Authorize(r *http.Request) (string, error) {
	
	st, err := r.Cookie("session_token")
	if err != nil || st.Value == ""{
		return "", ErrAuth
	}

	fmt.Println("this")
	
	username, err := getUsernameByToken(st.Value)
	if err != nil {
		return "", ErrAuth
	}
	
	fmt.Println("that")
	
	return username, err
}