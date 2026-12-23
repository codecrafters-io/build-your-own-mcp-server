package main

import (
	// TODO: Uncomment the code below to pass the first stage
	// "bufio"
	// "encoding/json"
	"fmt"
	"os"
)

func main() {
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Fprintln(os.Stderr, "Logs from your program will appear here!")

	// TODO: Uncomment the code below to pass the first stage
	// scanner := bufio.NewScanner(os.Stdin)
	// encoder := json.NewEncoder(os.Stdout)
	// for scanner.Scan() {
	// 	var request struct {
	// 		ID json.RawMessage `json:"id"`
	// 	}
	// 	if err := json.Unmarshal(scanner.Bytes(), &request); err != nil {
	// 		fmt.Fprintln(os.Stderr, "Error parsing request:", err)
	// 		os.Exit(1)
	// 	}
	//
	// 	response := map[string]any{"jsonrpc": "2.0", "id": request.ID, "result": map[string]any{}}
	// 	if err := encoder.Encode(response); err != nil {
	// 		fmt.Fprintln(os.Stderr, "Error writing response:", err)
	// 		os.Exit(1)
	// 	}
	// }
}
