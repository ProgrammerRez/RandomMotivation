package schema

import (
	"time"
)

// Response from chat endpoint
type APIResponse struct{
	Content string
	Tokens int
}

// Sign In Request to Login Endpoint
type Login struct{
	Email 			string `json:"email"`
	PasswordHash 	string `json:"password_hash"`
}

// Sign In Response from Login Endpoint 
type TokenDetails struct{
	AccessToken string
	TokenType string
}

// Sign up Request to sign up Endpoint
type SignUp struct{
	Username string 
	Email string
	PasswordHash string
	CreatedAt *time.Time 
	UpdatedAt *time.Time
}