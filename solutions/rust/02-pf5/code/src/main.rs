use serde_json::{Value, json};
use std::io::{self, BufRead};

const METHOD_NOT_FOUND: i64 = -32601;

fn send(message: Value) {
    println!("{message}");
}

fn handle(request: &Value) -> Value {
    let method = request["method"].as_str().unwrap_or_default();
    if method == "ping" {
        return json!({"jsonrpc": "2.0", "id": request["id"], "result": {}});
    }
    json!({
        "jsonrpc": "2.0",
        "id": request["id"],
        "error": {"code": METHOD_NOT_FOUND, "message": format!("Method not found: {method}")},
    })
}

fn main() {
    // You can use print statements as follows for debugging, they'll be visible when running tests.
    eprintln!("Logs from your program will appear here!");

    for line in io::stdin().lock().lines() {
        let request: Value = serde_json::from_str(&line.unwrap()).unwrap();
        send(handle(&request));
    }
}
