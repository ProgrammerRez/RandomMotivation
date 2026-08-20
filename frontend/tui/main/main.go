package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
	"tui/schema"
)

// Client Connection Object
type Connection struct{
	client http.Client
	
}

func (c Connection) HandleQuery(endpoint , token string, input_var, output_var any, auth, post bool) error{


	// Marshalling the Request into Json

	var input io.Reader

	if input_var != nil{
		jsonData, err := json.Marshal(input_var)
		if err != nil{
			log.Fatalf("Failed to marshal JSON: %v", err)
			return errors.New("Failed to marshal JSON")
		}
		input = bytes.NewBuffer(jsonData)
	}


	
	// Creating the New Request
	method := http.MethodGet
	if post{
		method = http.MethodPost
	}

	req, err := http.NewRequest(method, 
							"http://127.0.0.1:8000"+endpoint, 
							input)
		
	if err != nil{
			log.Fatalf("Failed to create request: %v", err)
			return errors.New("Failed to create request")}


	// Setting Headers
	req.Header.Set("Content-Type","application/json")

	// TODO: Just add auth token attachments
	if auth && token != ""{
		req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))
	}
	// Make request to API
	resp, err := c.client.Do(req)
	
	if err != nil{
		log.Fatalf("Request failed (is port 8000 open?): %v", err)
		return errors.New("Request failed (is port 8000 open?)")
	}

	// Close the Request Stream
	defer resp.Body.Close()

	// Decipher the Response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatalf("Failed to read response: %v", err)
		return errors.New("Failed to read response:")
	}

	// Unmarshall according to 
	if err := json.Unmarshal(body, output_var); err != nil{
		log.Fatalf("Failed to unmarshal JSON response: %v", err)
		return errors.New("Failed to unmarshal JSON response")
	}
	
	// Print Debug Statements
	fmt.Printf("Status: %s\n", resp.Status)
	fmt.Printf("Body: %s\n", string(body))
	
	// Return Output
	return nil
	}	

	



func main(){
	conn := Connection{client: http.Client{Timeout: 120 * time.Second,},}
	data := &schema.Login{
		// Username: "Rez",
		Email: "1235@gmail.com",
		PasswordHash: "123",
	}
	
	var healthresp schema.LoginResponse

	// Pass pointer &healthresp so Unmarshal can populate it
	err := conn.HandleQuery("/login", "", data, &healthresp, false, true)
	if err != nil {
		log.Fatalf("Login error: %v", err)
	}

	// Access AccessToken directly on healthresp
	fmt.Printf("Access Token: %s\n", healthresp.AccessToken)


	var queryresp schema.APIResponse
	new_data := &schema.APIQuery{
		Query: "Hello",
	}
	err = conn.HandleQuery("/online_chat", healthresp.AccessToken, new_data, &queryresp, true, true)
	if err != nil {
		log.Fatalf("Chat error: %v", err)
	}
}