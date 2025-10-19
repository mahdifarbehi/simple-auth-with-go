package main

import (
	"fmt"
	"net/http"
	"time"
)

type Login struct {
	HashedPassword string
	SessionToken   string
	CSRFToken      string
}

var users = map[string]Login{}

func main() {
	fmt.Println("server started")
	http.HandleFunc("/register", register)
	http.HandleFunc("/login", login)
	http.HandleFunc("/logout", logout)
	http.HandleFunc("/protected", protected)
	http.ListenAndServe(":8080", nil)
}

func register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		err := http.StatusMethodNotAllowed
		http.Error(w, "Method not allowed", err)
		return
	}

	username := r.FormValue("username")
	password := r.FormValue("password")

	if _, exists := users[username]; exists {
		err := http.StatusConflict
		http.Error(w, "User already exists", err)
		return
	}

	hashedPassword, _ := hashPassword(password)
	users[username] = Login{
		HashedPassword: hashedPassword,
	}

	fmt.Fprintln(w, "User registered successfully")
}

func login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		err := http.StatusMethodNotAllowed
		http.Error(w, "Method not allowed", err)
		return
	}

	username := r.FormValue("username")
	password := r.FormValue("password")

	user, exists := users[username]
	if !exists || !checkPasswordHash(password, user.HashedPassword) {
		err := http.StatusUnauthorized
		http.Error(w, "invalid username or password", err)
		return
	}
	sessionToken := generateToken(32)
	csrfToken := generateToken(32)

	user.SessionToken = sessionToken
	user.CSRFToken = csrfToken

	users[username] = user

	http.SetCookie(w, &http.Cookie{
		Name:		"session_token",
		Value:		sessionToken,
		Expires: 	time.Now().Add(24 * time.Hour),
		HttpOnly: 	true,
	})

	http.SetCookie(w, &http.Cookie{
		Name:		"csrf_token",
		Value:		csrfToken,
		Expires: 	time.Now().Add(24 * time.Hour),
		HttpOnly: 	false,
	})

	fmt.Fprintln(w, "Login successful!")


}

func protected(w http.ResponseWriter, r *http.Request){
	if r.Method != http.MethodGet {
		err := http.StatusMethodNotAllowed
		http.Error(w, "Method not allowed", err)
		return
	}

	username, err := Authorize(r);
	if  err != nil {
		er := http.StatusUnauthorized
		http.Error(w, "Unauthorized", er)
		return
	}

	fmt.Fprintf(w, "hello %v", username)
}

func logout(w http.ResponseWriter, r *http.Request){
	if r.Method != http.MethodGet {
		err := http.StatusMethodNotAllowed
		http.Error(w, "Method not allowed", err)
		return
	}
	username, err := Authorize(r);
	if  err != nil {
		er := http.StatusUnauthorized
		http.Error(w, "Unauthorized", er)
	}

	user := users[username]
	user.SessionToken = ""
	user.CSRFToken = ""
	users[username] = user 

	http.SetCookie(w, &http.Cookie{
		Name:		"session_token",
		Value:		"",
		Expires: 	time.Now().Add(-time.Hour),
		HttpOnly: 	true,
	})

	http.SetCookie(w, &http.Cookie{
		Name:		"csrf_token",
		Value:		"",
		Expires: 	time.Now().Add(-time.Hour),
		HttpOnly: 	false,
	})

	fmt.Fprintf(w, "%v you logged out successfully", username)
}