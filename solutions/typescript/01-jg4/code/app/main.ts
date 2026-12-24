import { createInterface } from "node:readline";

for await (const line of createInterface({ input: process.stdin })) {
  const request = JSON.parse(line);
  const response = { jsonrpc: "2.0", id: request.id, result: {} };
  console.log(JSON.stringify(response));
}
