package client

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

// Client Connection Object
type Connection struct{
	client http.Client
	token string
	
}

func NewConnection(time time.Duration) Connection{
	return Connection{
		client: http.Client{Timeout: time},
	}
}

func (conn Connection) SetSession(token string){
	conn.token = token
}

func (c Connection) HandleQuery(endpoint string, input_var, output_var any, auth, post bool) error{


	// Marshalling the Request into Json

	var input io.Reader

	token := c.token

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

	
