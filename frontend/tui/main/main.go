package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
	"tui/schema"
)


func main(){
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	login_req := &schema.Login{
		Email: "123@gmail.com",
		PasswordHash: "123",
	}

	jsonData, err := json.Marshal(login_req)
	if err != nil{
		log.Fatalf("Failed to marshal JSON: %v", err)
	}


	req, err := http.NewRequest(http.MethodPost, "http://127.0.0.1:8000/login", bytes.NewBuffer(jsonData))
	if err != nil{
		log.Fatalf("Failed to create request: %v", err)
	}

	req.Header.Set("Content-Type","application/json")

	resp, err := client.Do(req)
	if err != nil{
		log.Fatalf("Request failed (is port 8000 open?): %v", err)
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Fatalf("Failed to read response: %v", err)
	}

	fmt.Printf("Status: %s\n", resp.Status)
	fmt.Printf("Body: %s\n", string(body))
}