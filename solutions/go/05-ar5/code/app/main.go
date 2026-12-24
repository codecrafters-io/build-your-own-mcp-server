package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

const protocolVersion = "2025-11-25"

const (
	parseError     = -32700
	invalidRequest = -32600
	methodNotFound = -32601
	internalError  = -32603
)

type tool struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	InputSchema schema `json:"inputSchema"`
}

type schema struct {
	Type       string              `json:"type"`
	Properties map[string]property `json:"properties"`
	Required   []string            `json:"required"`
}

type property struct {
	Type        string `json:"type"`
	Description string `json:"description"`
}

var tools = []tool{
	{
		Name:        "read_text_file",
		Description: "Read the text of a file in the shared folder.",
		InputSchema: schema{
			Type: "object",
			Properties: map[string]property{
				"path": {Type: "string", Description: "The file's path, relative to the shared folder."},
			},
			Required: []string{"path"},
		},
	},
	{
		Name:        "find_in_files",
		Description: "Find every line in the shared folder's files that contains a string.",
		InputSchema: schema{
			Type: "object",
			Properties: map[string]property{
				"query": {Type: "string", Description: "The text to look for. Case-sensitive."},
			},
			Required: []string{"query"},
		},
	},
}

// MCP doesn't allow a null id, so an error without one leaves it out.
type response struct {
	JSONRPC string    `json:"jsonrpc"`
	ID      any       `json:"id,omitempty"`
	Result  any       `json:"result,omitempty"`
	Error   *rpcError `json:"error,omitempty"`
}

// rpcError is an error that's sent back to the client as a JSON-RPC error.
type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *rpcError) Error() string {
	return e.Message
}

func send(message response) {
	if err := json.NewEncoder(os.Stdout).Encode(message); err != nil {
		fmt.Fprintln(os.Stderr, "Error writing response:", err)
		os.Exit(1)
	}
}

func sendError(id any, code int, message string) {
	send(response{JSONRPC: "2.0", ID: id, Error: &rpcError{Code: code, Message: message}})
}

// parseJSON parses a line holding exactly one JSON value. Numbers are kept as json.Number, so that ids are sent
// back exactly as they came.
func parseJSON(line string) (any, error) {
	decoder := json.NewDecoder(strings.NewReader(line))
	decoder.UseNumber()

	var value any
	if err := decoder.Decode(&value); err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil, errors.New("found more data after the JSON value")
	}
	return value, nil
}

type handler func(params map[string]any) (any, error)

type server struct {
	methods map[string]handler
}

func newServer() *server {
	s := &server{}
	s.methods = map[string]handler{
		"ping":       s.ping,
		"initialize": s.initialize,
		"tools/list": s.listTools,
	}
	return s
}

func (s *server) handleLine(line string) {
	value, err := parseJSON(line)
	if err != nil {
		sendError(nil, parseError, "Parse error")
		return
	}

	message, ok := value.(map[string]any)
	if !ok {
		sendError(nil, invalidRequest, "Invalid Request: expected a JSON object")
		return
	}

	id, hasID := message["id"]
	switch value := id.(type) {
	case string:
	case json.Number:
		if _, err := value.Int64(); err != nil {
			id = nil
		}
	default:
		id = nil
	}

	if message["jsonrpc"] != "2.0" {
		sendError(id, invalidRequest, `Invalid Request: "jsonrpc" must be "2.0"`)
		return
	}

	method, ok := message["method"].(string)
	if !ok {
		sendError(id, invalidRequest, `Invalid Request: "method" must be a string`)
		return
	}

	if !hasID {
		s.handleNotification(method)
		return
	}

	if id == nil {
		sendError(nil, invalidRequest, `Invalid Request: "id" must be a string or an integer`)
		return
	}

	params, _ := message["params"].(map[string]any)
	result, err := s.dispatch(method, params)
	if err != nil {
		var rpcErr *rpcError
		if !errors.As(err, &rpcErr) {
			rpcErr = &rpcError{Code: internalError, Message: err.Error()}
		}
		sendError(id, rpcErr.Code, rpcErr.Message)
		return
	}

	send(response{JSONRPC: "2.0", ID: id, Result: result})
}

func (s *server) handleNotification(method string) {
	// Notifications never get a response. None of them needs handling yet.
}

func (s *server) dispatch(method string, params map[string]any) (any, error) {
	handler, ok := s.methods[method]
	if !ok {
		return nil, &rpcError{Code: methodNotFound, Message: "Method not found: " + method}
	}
	return handler(params)
}

func (s *server) ping(params map[string]any) (any, error) {
	return map[string]any{}, nil
}

func (s *server) initialize(params map[string]any) (any, error) {
	return map[string]any{
		"protocolVersion": protocolVersion,
		"capabilities":    map[string]any{"tools": map[string]any{}},
		"serverInfo":      map[string]any{"name": "mcp-server", "version": "0.1.0"},
	}, nil
}

func (s *server) listTools(params map[string]any) (any, error) {
	return map[string]any{"tools": tools}, nil
}

func main() {
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Fprintln(os.Stderr, "Logs from your program will appear here!")

	server := newServer()

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		if line := scanner.Text(); strings.TrimSpace(line) != "" {
			server.handleLine(line)
		}
	}
}
