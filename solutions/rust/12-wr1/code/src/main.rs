use serde_json::{Map, Value, json};
use std::env;
use std::fs;
use std::io::{self, BufRead};
use std::path::{Path, PathBuf};
use std::sync::LazyLock;

const PROTOCOL_VERSION: &str = "2025-11-25";

const PARSE_ERROR: i64 = -32700;
const INVALID_REQUEST: i64 = -32600;
const METHOD_NOT_FOUND: i64 = -32601;
const INVALID_PARAMS: i64 = -32602;
const INTERNAL_ERROR: i64 = -32603;
const RESOURCE_NOT_FOUND: i64 = -32002;

static TOOLS: LazyLock<Vec<Value>> = LazyLock::new(|| {
    vec![
        json!({
            "name": "read_text_file",
            "description": "Read the text of a file in the shared folder.",
            "inputSchema": {
                "type": "object",
                "properties": {
                    "path": {"type": "string", "description": "The file's path, relative to the shared folder."},
                },
                "required": ["path"],
            },
        }),
        json!({
            "name": "find_in_files",
            "description": "Find every line in the shared folder's files that contains a string.",
            "inputSchema": {
                "type": "object",
                "properties": {
                    "query": {"type": "string", "description": "The text to look for. Case-sensitive."},
                },
                "required": ["query"],
            },
        }),
    ]
});

static PROMPTS: LazyLock<Vec<Value>> = LazyLock::new(|| {
    vec![json!({
        "name": "summarize_file",
        "description": "Summarize a file in the shared folder.",
        "arguments": [
            {"name": "path", "description": "The file's path, relative to the shared folder.", "required": true},
        ],
    })]
});

struct RpcError {
    code: i64,
    message: String,
}

impl RpcError {
    fn new(code: i64, message: impl Into<String>) -> Self {
        RpcError {
            code,
            message: message.into(),
        }
    }
}

impl From<io::Error> for RpcError {
    fn from(error: io::Error) -> Self {
        RpcError::new(INTERNAL_ERROR, error.to_string())
    }
}

type Handler = fn(&Server, &Value) -> Result<Value, RpcError>;

fn send(message: Value) {
    println!("{message}");
}

fn send_error(id: Value, code: i64, message: &str) {
    let mut response = json!({"jsonrpc": "2.0", "error": {"code": code, "message": message}});
    // MCP doesn't allow a null id, so an error without one leaves it out.
    if !id.is_null() {
        response["id"] = id;
    }
    send(response);
}

fn has_type(value: &Value, json_type: &str) -> bool {
    match json_type {
        "string" => value.is_string(),
        "object" => value.is_object(),
        "array" => value.is_array(),
        "boolean" => value.is_boolean(),
        _ => true,
    }
}

fn validate_arguments(schema: &Value, arguments: &Map<String, Value>) -> Vec<String> {
    let mut problems = Vec::new();
    let required = schema["required"]
        .as_array()
        .map(Vec::as_slice)
        .unwrap_or_default();
    for name in required.iter().filter_map(Value::as_str) {
        if !arguments.contains_key(name) {
            problems.push(format!("Missing required argument: {name}"));
        }
    }
    for (name, value) in arguments {
        if let Some(expected_type) = schema["properties"][name]["type"].as_str()
            && !has_type(value, expected_type)
        {
            problems.push(format!("Argument {name} must be a {expected_type}"));
        }
    }
    problems
}

/// Reads a file as text. Bytes that aren't UTF-8 are replaced, so any file in the folder can be sent as JSON.
fn read_text(path: &Path) -> io::Result<String> {
    Ok(String::from_utf8_lossy(&fs::read(path)?).into_owned())
}

fn tool_result(text: String, is_error: bool) -> Value {
    json!({"content": [{"type": "text", "text": text}], "isError": is_error})
}

struct Server {
    root: PathBuf,
    answered_initialize: bool,
    initialized: bool,
}

impl Server {
    fn new(root: &str) -> io::Result<Self> {
        Ok(Server {
            root: fs::canonicalize(root)?,
            answered_initialize: false,
            initialized: false,
        })
    }

    fn handle_line(&mut self, line: &str) {
        let Ok(message) = serde_json::from_str::<Value>(line) else {
            send_error(Value::Null, PARSE_ERROR, "Parse error");
            return;
        };

        let Some(message) = message.as_object() else {
            send_error(
                Value::Null,
                INVALID_REQUEST,
                "Invalid Request: expected a JSON object",
            );
            return;
        };

        let id = match message.get("id") {
            Some(id) if id.is_string() || id.is_i64() || id.is_u64() => id.clone(),
            _ => Value::Null,
        };

        if message.get("jsonrpc").and_then(Value::as_str) != Some("2.0") {
            send_error(
                id,
                INVALID_REQUEST,
                r#"Invalid Request: "jsonrpc" must be "2.0""#,
            );
            return;
        }

        let Some(method) = message.get("method").and_then(Value::as_str) else {
            send_error(
                id,
                INVALID_REQUEST,
                r#"Invalid Request: "method" must be a string"#,
            );
            return;
        };

        if !message.contains_key("id") {
            self.handle_notification(method);
            return;
        }

        if id.is_null() {
            send_error(
                Value::Null,
                INVALID_REQUEST,
                r#"Invalid Request: "id" must be a string or an integer"#,
            );
            return;
        }

        let params = message.get("params").cloned().unwrap_or_else(|| json!({}));
        match self.dispatch(method, &params) {
            Ok(result) => {
                send(json!({"jsonrpc": "2.0", "id": id, "result": result}));
                self.answered_initialize |= method == "initialize";
            }
            Err(error) => send_error(id, error.code, &error.message),
        }
    }

    fn handle_notification(&mut self, method: &str) {
        if method == "notifications/initialized" && self.answered_initialize {
            self.initialized = true;
        }
    }

    fn dispatch(&self, method: &str, params: &Value) -> Result<Value, RpcError> {
        let handler: Handler = match method {
            "ping" => Self::ping,
            "initialize" => Self::initialize,
            "tools/list" => Self::list_tools,
            "tools/call" => Self::call_tool,
            "resources/list" => Self::list_resources,
            "resources/read" => Self::read_resource,
            "prompts/list" => Self::list_prompts,
            "prompts/get" => Self::get_prompt,
            _ => {
                return Err(RpcError::new(
                    METHOD_NOT_FOUND,
                    format!("Method not found: {method}"),
                ));
            }
        };
        if !self.initialized && !matches!(method, "initialize" | "ping") {
            return Err(RpcError::new(
                INVALID_REQUEST,
                "The server isn't initialized yet",
            ));
        }
        if !params.is_object() {
            return Err(RpcError::new(
                INVALID_PARAMS,
                r#""params" must be an object"#,
            ));
        }
        handler(self, params)
    }

    fn ping(&self, _params: &Value) -> Result<Value, RpcError> {
        Ok(json!({}))
    }

    fn initialize(&self, _params: &Value) -> Result<Value, RpcError> {
        Ok(json!({
            "protocolVersion": PROTOCOL_VERSION,
            "capabilities": {"tools": {}, "resources": {}, "prompts": {}},
            "serverInfo": {"name": "mcp-server", "version": "0.1.0"},
        }))
    }

    fn list_tools(&self, _params: &Value) -> Result<Value, RpcError> {
        Ok(json!({"tools": *TOOLS}))
    }

    fn call_tool(&self, params: &Value) -> Result<Value, RpcError> {
        let Some(name) = params["name"].as_str() else {
            return Err(RpcError::new(INVALID_PARAMS, r#""name" must be a string"#));
        };
        let Some(tool) = TOOLS.iter().find(|tool| tool["name"] == name) else {
            return Err(RpcError::new(
                INVALID_PARAMS,
                format!("Unknown tool: {name}"),
            ));
        };
        let empty = json!({});
        let arguments = params.get("arguments").unwrap_or(&empty);
        let Some(argument_map) = arguments.as_object() else {
            return Err(RpcError::new(
                INVALID_PARAMS,
                r#""arguments" must be an object"#,
            ));
        };

        let problems = validate_arguments(&tool["inputSchema"], argument_map);
        if !problems.is_empty() {
            return Ok(tool_result(problems.join("; "), true));
        }

        let output = match name {
            "read_text_file" => self.read_text_file(arguments["path"].as_str().unwrap_or_default()),
            "find_in_files" => self.find_in_files(arguments["query"].as_str().unwrap_or_default()),
            _ => unreachable!("every tool in TOOLS has a case here"),
        };
        Ok(match output {
            Ok(text) => tool_result(text, false),
            Err(message) => tool_result(message, true),
        })
    }

    fn resolve(&self, path: &str) -> Result<PathBuf, String> {
        let full_path = fs::canonicalize(self.root.join(path))
            .map_err(|error| format!("Can't read {path}: {error}"))?;
        // starts_with compares whole components, so a sibling folder like "<root>-private" doesn't match.
        if !full_path.starts_with(&self.root) {
            return Err(format!("{path} is outside the shared folder"));
        }
        Ok(full_path)
    }

    fn read_text_file(&self, path: &str) -> Result<String, String> {
        read_text(&self.resolve(path)?).map_err(|error| format!("Can't read {path}: {error}"))
    }

    fn file_names(&self) -> io::Result<Vec<String>> {
        let mut names = Vec::new();
        for entry in fs::read_dir(&self.root)? {
            let entry = entry?;
            // A link can lead outside the shared folder. This file type is the link's own, so it's left out.
            if entry.file_type()?.is_file() {
                names.push(entry.file_name().to_string_lossy().into_owned());
            }
        }
        names.sort();
        Ok(names)
    }

    fn find_in_files(&self, query: &str) -> Result<String, String> {
        let mut matches = Vec::new();
        let names = self
            .file_names()
            .map_err(|error| format!("Can't list the shared folder: {error}"))?;
        for name in names {
            let text = read_text(&self.root.join(&name))
                .map_err(|error| format!("Can't read {name}: {error}"))?;
            for (index, line) in text.split_terminator('\n').enumerate() {
                if line.contains(query) {
                    matches.push(format!("{name}:{}:{line}", index + 1));
                }
            }
        }
        Ok(matches.join("\n"))
    }

    /// Returns each file in the shared folder as its resource URI and its name.
    fn resources(&self) -> io::Result<Vec<(String, String)>> {
        let names = self.file_names()?;
        Ok(names
            .into_iter()
            .map(|name| (format!("file://{}", self.root.join(&name).display()), name))
            .collect())
    }

    fn list_resources(&self, _params: &Value) -> Result<Value, RpcError> {
        let resources: Vec<Value> = self
            .resources()?
            .into_iter()
            .map(|(uri, name)| json!({"uri": uri, "name": name, "mimeType": "text/plain"}))
            .collect();
        Ok(json!({"resources": resources}))
    }

    fn read_resource(&self, params: &Value) -> Result<Value, RpcError> {
        let uri = params["uri"].as_str().unwrap_or_default();
        let Some((_, name)) = self
            .resources()?
            .into_iter()
            .find(|(resource_uri, _)| resource_uri == uri)
        else {
            return Err(RpcError::new(
                RESOURCE_NOT_FOUND,
                format!("Resource not found: {uri}"),
            ));
        };
        let text = read_text(&self.root.join(name))?;
        Ok(json!({"contents": [{"uri": uri, "mimeType": "text/plain", "text": text}]}))
    }

    fn list_prompts(&self, _params: &Value) -> Result<Value, RpcError> {
        Ok(json!({"prompts": *PROMPTS}))
    }

    fn get_prompt(&self, params: &Value) -> Result<Value, RpcError> {
        let name = params["name"].as_str().unwrap_or_default();
        if name != "summarize_file" {
            return Err(RpcError::new(
                INVALID_PARAMS,
                format!("Unknown prompt: {name}"),
            ));
        }
        let Some(path) = params["arguments"]["path"].as_str() else {
            return Err(RpcError::new(
                INVALID_PARAMS,
                "Missing required argument: path",
            ));
        };
        let text = self
            .read_text_file(path)
            .map_err(|message| RpcError::new(INVALID_PARAMS, message))?;
        Ok(json!({
            "description": format!("Summarize {path}"),
            "messages": [
                {
                    "role": "user",
                    "content": {"type": "text", "text": format!("Please summarize the file {path}:\n\n{text}")},
                }
            ],
        }))
    }
}

fn main() -> io::Result<()> {
    // You can use print statements as follows for debugging, they'll be visible when running tests.
    eprintln!("Logs from your program will appear here!");

    let root = env::args()
        .nth(1)
        .expect("Usage: your_program.sh <shared folder>");
    let mut server = Server::new(&root)?;
    for line in io::stdin().lock().lines() {
        let line = line?;
        if !line.trim().is_empty() {
            server.handle_line(&line);
        }
    }
    Ok(())
}
