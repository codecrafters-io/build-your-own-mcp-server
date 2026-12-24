package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
)

const methodNotFound = -32601

type request struct {
	ID     json.RawMessage `json:"id"`
	Method string          `json:"method"`
}

type response struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func handle(request request) response {
	if request.Method == "ping" {
		return response{JSONRPC: "2.0", ID: request.ID, Result: map[string]any{}}
	}
	return response{
		JSONRPC: "2.0",
		ID:      request.ID,
		Error:   &rpcError{Code: methodNotFound, Message: "Method not found: " + request.Method},
	}
}

func main() {
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Fprintln(os.Stderr, "Logs from your program will appear here!")

	scanner := bufio.NewScanner(os.Stdin)
	encoder := json.NewEncoder(os.Stdout)
	for scanner.Scan() {
		var request request
		if err := json.Unmarshal(scanner.Bytes(), &request); err != nil {
			fmt.Fprintln(os.Stderr, "Error parsing request:", err)
			os.Exit(1)
		}

		if err := encoder.Encode(handle(request)); err != nil {
			fmt.Fprintln(os.Stderr, "Error writing response:", err)
			os.Exit(1)
		}
	}
}
