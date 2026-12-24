use serde_json::{Value, json};
use std::io::{self, BufRead};

const PROTOCOL_VERSION: &str = "2025-11-25";

const PARSE_ERROR: i64 = -32700;
const INVALID_REQUEST: i64 = -32600;
const METHOD_NOT_FOUND: i64 = -32601;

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

struct Server;

impl Server {
    fn handle_line(&self, line: &str) {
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
            Ok(result) => send(json!({"jsonrpc": "2.0", "id": id, "result": result})),
            Err(error) => send_error(id, error.code, &error.message),
        }
    }

    fn handle_notification(&self, _method: &str) {
        // Notifications never get a response. None of them needs handling yet.
    }

    fn dispatch(&self, method: &str, params: &Value) -> Result<Value, RpcError> {
        let handler: Handler = match method {
            "ping" => Self::ping,
            "initialize" => Self::initialize,
            _ => {
                return Err(RpcError::new(
                    METHOD_NOT_FOUND,
                    format!("Method not found: {method}"),
                ));
            }
        };
        handler(self, params)
    }

    fn ping(&self, _params: &Value) -> Result<Value, RpcError> {
        Ok(json!({}))
    }

    fn initialize(&self, _params: &Value) -> Result<Value, RpcError> {
        Ok(json!({
            "protocolVersion": PROTOCOL_VERSION,
            "capabilities": {},
            "serverInfo": {"name": "mcp-server", "version": "0.1.0"},
        }))
    }
}

fn main() -> io::Result<()> {
    // You can use print statements as follows for debugging, they'll be visible when running tests.
    eprintln!("Logs from your program will appear here!");

    let server = Server;
    for line in io::stdin().lock().lines() {
        let line = line?;
        if !line.trim().is_empty() {
            server.handle_line(&line);
        }
    }
    Ok(())
}
