package schema

import (
	"time"
)

// Response from chat endpoint
type APIResponse struct{
	Content 	string 	`json:"content"`
	Tokens 		int		`json:"tokens"`
}

type APIQuery struct{
	Query 	string 	`json:"query"`
}

// Sign In Request to Login Endpoint
type Login struct{
	Email 			string `json:"email"`
	PasswordHash 	string `json:"password_hash"`
}

// Sign In request for Parsing
type LoginResponse struct{
	AccessToken 	string `json:"access_token"`
	TokenType 		string `json:"token_type"`
}

// Sign up Request to sign up Endpoint
type SignUp struct{
	Username string 		`json:"username"`
	Email string			`json:"email"`
	PasswordHash string 	`json:"password_hash"`
	CreatedAt *time.Time 	`json:"created_at"`
	UpdatedAt *time.Time 	`json:"updated_at"`
}

// Health Check Endpoint
type HealthCheckInResponse struct{
	Health string `json:"health"`	
	DatabaseStatus string `json:"database_status"`
	LocalOffload string `json:"local_offload_status"`
	OnlineOffload string `json:"online_offload_status"`
}