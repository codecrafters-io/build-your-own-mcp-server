#[allow(unused_imports)]
use serde_json::{Value, json};
#[allow(unused_imports)]
use std::io::{self, BufRead};

fn main() {
    // You can use print statements as follows for debugging, they'll be visible when running tests.
    eprintln!("Logs from your program will appear here!");

    // TODO: Uncomment the code below to pass the first stage
    // for line in io::stdin().lock().lines() {
    //     let request: Value = serde_json::from_str(&line.unwrap()).unwrap();
    //     let response = json!({"jsonrpc": "2.0", "id": request["id"], "result": {}});
    //     println!("{response}");
    // }
}
