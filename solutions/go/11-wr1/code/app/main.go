package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const protocolVersion = "2025-11-25"

const (
	parseError       = -32700
	invalidRequest   = -32600
	methodNotFound   = -32601
	invalidParams    = -32602
	internalError    = -32603
	resourceNotFound = -32002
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

type prompt struct {
	Name        string           `json:"name"`
	Description string           `json:"description"`
	Arguments   []promptArgument `json:"arguments"`
}

type promptArgument struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Required    bool   `json:"required"`
}

var prompts = []prompt{
	{
		Name:        "summarize_file",
		Description: "Summarize a file in the shared folder.",
		Arguments: []promptArgument{
			{Name: "path", Description: "The file's path, relative to the shared folder.", Required: true},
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

// hasJSONType reports whether value has the JSON Schema type. Types it doesn't know are always allowed.
func hasJSONType(value any, jsonType string) bool {
	var ok bool
	switch jsonType {
	case "string":
		_, ok = value.(string)
	case "object":
		_, ok = value.(map[string]any)
	case "array":
		_, ok = value.([]any)
	case "boolean":
		_, ok = value.(bool)
	default:
		ok = true
	}
	return ok
}

func validateArguments(schema schema, arguments map[string]any) []string {
	var problems []string
	for _, name := range schema.Required {
		if _, ok := arguments[name]; !ok {
			problems = append(problems, "Missing required argument: "+name)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(arguments)) {
		expectedType := schema.Properties[name].Type
		if !hasJSONType(arguments[name], expectedType) {
			problems = append(problems, fmt.Sprintf("Argument %s must be a %s", name, expectedType))
		}
	}
	return problems
}

type handler func(params map[string]any) (any, error)

type server struct {
	root               string
	answeredInitialize bool
	initialized        bool
	methods            map[string]handler
	tools              map[string]func(arguments map[string]any) (string, error)
}

func newServer(root string) (*server, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return nil, err
	}

	s := &server{root: root}
	s.methods = map[string]handler{
		"ping":           s.ping,
		"initialize":     s.initialize,
		"tools/list":     s.listTools,
		"tools/call":     s.callTool,
		"resources/list": s.listResources,
		"resources/read": s.readResource,
		"prompts/list":   s.listPrompts,
		"prompts/get":    s.getPrompt,
	}
	s.tools = map[string]func(arguments map[string]any) (string, error){
		"read_text_file": s.readTextFile,
		"find_in_files":  s.findInFiles,
	}
	return s, nil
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

	params, hasParams := message["params"]
	if !hasParams {
		params = map[string]any{}
	}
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
	if method == "notifications/initialized" && s.answeredInitialize {
		s.initialized = true
	}
}

func (s *server) dispatch(method string, params any) (any, error) {
	handler, ok := s.methods[method]
	if !ok {
		return nil, &rpcError{Code: methodNotFound, Message: "Method not found: " + method}
	}
	if !s.initialized && method != "initialize" && method != "ping" {
		return nil, &rpcError{Code: invalidRequest, Message: "The server isn't initialized yet"}
	}
	paramsObject, ok := params.(map[string]any)
	if !ok {
		return nil, &rpcError{Code: invalidParams, Message: `"params" must be an object`}
	}
	return handler(paramsObject)
}

func (s *server) ping(params map[string]any) (any, error) {
	return map[string]any{}, nil
}

func (s *server) initialize(params map[string]any) (any, error) {
	s.answeredInitialize = true
	return map[string]any{
		"protocolVersion": protocolVersion,
		"capabilities":    map[string]any{"tools": map[string]any{}, "resources": map[string]any{}, "prompts": map[string]any{}},
		"serverInfo":      map[string]any{"name": "mcp-server", "version": "0.1.0"},
	}, nil
}

func (s *server) listTools(params map[string]any) (any, error) {
	return map[string]any{"tools": tools}, nil
}

func (s *server) callTool(params map[string]any) (any, error) {
	name, ok := params["name"].(string)
	if !ok {
		return nil, &rpcError{Code: invalidParams, Message: `"name" must be a string`}
	}
	index := slices.IndexFunc(tools, func(tool tool) bool { return tool.Name == name })
	if index == -1 {
		return nil, &rpcError{Code: invalidParams, Message: "Unknown tool: " + name}
	}
	arguments := map[string]any{}
	if value, ok := params["arguments"]; ok {
		if arguments, ok = value.(map[string]any); !ok {
			return nil, &rpcError{Code: invalidParams, Message: `"arguments" must be an object`}
		}
	}

	if problems := validateArguments(tools[index].InputSchema, arguments); len(problems) > 0 {
		return toolResult(strings.Join(problems, "; "), true), nil
	}

	text, err := s.tools[name](arguments)
	if err != nil {
		return toolResult(err.Error(), true), nil
	}
	return toolResult(text, false), nil
}

// resolve returns the real path of a file in the shared folder, or an error if the path leads outside it.
func (s *server) resolve(path string) (string, error) {
	fullPath := path
	if !filepath.IsAbs(path) {
		fullPath = filepath.Join(s.root, path)
	}
	fullPath, err := filepath.EvalSymlinks(fullPath)
	if err != nil {
		return "", fmt.Errorf("can't read %s: %w", path, err)
	}
	if relative, err := filepath.Rel(s.root, fullPath); err != nil || !filepath.IsLocal(relative) {
		return "", fmt.Errorf("%s is outside the shared folder", path)
	}
	return fullPath, nil
}

func (s *server) readTextFile(arguments map[string]any) (string, error) {
	path := arguments["path"].(string)
	fullPath, err := s.resolve(path)
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(fullPath)
	if err != nil {
		return "", fmt.Errorf("can't read %s: %w", path, err)
	}
	return string(data), nil
}

func (s *server) fileNames() ([]string, error) {
	entries, err := os.ReadDir(s.root)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, entry := range entries {
		// A link can lead outside the shared folder. It isn't a regular file, so it's left out.
		if entry.Type().IsRegular() {
			names = append(names, entry.Name())
		}
	}
	return names, nil
}

func (s *server) findInFiles(arguments map[string]any) (string, error) {
	query := arguments["query"].(string)
	names, err := s.fileNames()
	if err != nil {
		return "", err
	}
	var matches []string
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(s.root, name))
		if err != nil {
			return "", err
		}
		number := 0
		for line := range strings.Lines(string(data)) {
			number++
			line = strings.TrimSuffix(line, "\n")
			if strings.Contains(line, query) {
				matches = append(matches, fmt.Sprintf("%s:%d:%s", name, number, line))
			}
		}
	}
	return strings.Join(matches, "\n"), nil
}

func (s *server) resourceURI(name string) string {
	return "file://" + filepath.Join(s.root, name)
}

func (s *server) listResources(params map[string]any) (any, error) {
	names, err := s.fileNames()
	if err != nil {
		return nil, err
	}
	resources := []map[string]any{}
	for _, name := range names {
		resources = append(resources, map[string]any{"uri": s.resourceURI(name), "name": name, "mimeType": "text/plain"})
	}
	return map[string]any{"resources": resources}, nil
}

func (s *server) readResource(params map[string]any) (any, error) {
	uri, _ := params["uri"].(string)
	names, err := s.fileNames()
	if err != nil {
		return nil, err
	}
	index := slices.IndexFunc(names, func(name string) bool { return s.resourceURI(name) == uri })
	if index == -1 {
		return nil, &rpcError{Code: resourceNotFound, Message: "Resource not found: " + uri}
	}
	data, err := os.ReadFile(filepath.Join(s.root, names[index]))
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"contents": []map[string]any{{"uri": uri, "mimeType": "text/plain", "text": string(data)}},
	}, nil
}

func (s *server) listPrompts(params map[string]any) (any, error) {
	return map[string]any{"prompts": prompts}, nil
}

func (s *server) getPrompt(params map[string]any) (any, error) {
	if params["name"] != "summarize_file" {
		return nil, &rpcError{Code: invalidParams, Message: fmt.Sprintf("Unknown prompt: %v", params["name"])}
	}
	arguments, _ := params["arguments"].(map[string]any)
	path, ok := arguments["path"].(string)
	if !ok {
		return nil, &rpcError{Code: invalidParams, Message: "Missing required argument: path"}
	}
	text, err := s.readTextFile(map[string]any{"path": path})
	if err != nil {
		return nil, &rpcError{Code: invalidParams, Message: err.Error()}
	}
	return map[string]any{
		"description": "Summarize " + path,
		"messages": []map[string]any{
			{
				"role":    "user",
				"content": map[string]any{"type": "text", "text": fmt.Sprintf("Please summarize the file %s:\n\n%s", path, text)},
			},
		},
	}, nil
}

func toolResult(text string, isError bool) map[string]any {
	return map[string]any{"content": []map[string]any{{"type": "text", "text": text}}, "isError": isError}
}

func main() {
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Fprintln(os.Stderr, "Logs from your program will appear here!")

	server, err := newServer(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error opening the shared folder:", err)
		os.Exit(1)
	}

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		if line := scanner.Text(); strings.TrimSpace(line) != "" {
			server.handleLine(line)
		}
	}
}
