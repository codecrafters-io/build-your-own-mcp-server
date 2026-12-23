import { createInterface } from "node:readline";

const METHOD_NOT_FOUND = -32601;

type Request = { jsonrpc: "2.0"; id: string | number; method: string };

function handle(request: Request) {
  if (request.method === "ping") {
    return { jsonrpc: "2.0", id: request.id, result: {} };
  }
  return {
    jsonrpc: "2.0",
    id: request.id,
    error: {
      code: METHOD_NOT_FOUND,
      message: `Method not found: ${request.method}`,
    },
  };
}

// You can use print statements as follows for debugging, they'll be visible when running tests.
console.error("Logs from your program will appear here!");

for await (const line of createInterface({ input: process.stdin })) {
  console.log(JSON.stringify(handle(JSON.parse(line))));
}
