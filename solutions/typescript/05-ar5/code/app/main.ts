import { createInterface } from "node:readline";

const PROTOCOL_VERSION = "2025-11-25";

const PARSE_ERROR = -32700;
const INVALID_REQUEST = -32600;
const METHOD_NOT_FOUND = -32601;

const TOOLS = [
  {
    name: "read_text_file",
    description: "Read the text of a file in the shared folder.",
    inputSchema: {
      type: "object",
      properties: {
        path: {
          type: "string",
          description: "The file's path, relative to the shared folder.",
        },
      },
      required: ["path"],
    },
  },
  {
    name: "find_in_files",
    description:
      "Find every line in the shared folder's files that contains a string.",
    inputSchema: {
      type: "object",
      properties: {
        query: {
          type: "string",
          description: "The text to look for. Case-sensitive.",
        },
      },
      required: ["query"],
    },
  },
];

type Id = string | number | null;
type Params = Record<string, unknown>;
type Handler = (params: Params) => unknown;

class RpcError extends Error {
  constructor(
    readonly code: number,
    message: string,
  ) {
    super(message);
  }
}

function send(message: object) {
  console.log(JSON.stringify(message));
}

function sendError(id: Id, code: number, message: string) {
  const error = { code, message };
  // MCP doesn't allow a null id, so an error without one leaves it out.
  send(id === null ? { jsonrpc: "2.0", error } : { jsonrpc: "2.0", id, error });
}

function isObject(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function requestId(message: Record<string, unknown>): Id {
  const { id } = message;
  if (
    typeof id === "string" ||
    (typeof id === "number" && Number.isInteger(id))
  ) {
    return id;
  }
  return null;
}

class Server {
  private methods = new Map<string, Handler>([
    ["ping", () => this.ping()],
    ["initialize", () => this.initialize()],
    ["tools/list", () => this.listTools()],
  ]);

  handleLine(line: string) {
    let message: unknown;
    try {
      message = JSON.parse(line);
    } catch {
      sendError(null, PARSE_ERROR, "Parse error");
      return;
    }

    if (!isObject(message)) {
      sendError(
        null,
        INVALID_REQUEST,
        "Invalid Request: expected a JSON object",
      );
      return;
    }

    const id = requestId(message);

    if (message.jsonrpc !== "2.0") {
      sendError(
        id,
        INVALID_REQUEST,
        'Invalid Request: "jsonrpc" must be "2.0"',
      );
      return;
    }

    const { method, params = {} } = message;
    if (typeof method !== "string") {
      sendError(
        id,
        INVALID_REQUEST,
        'Invalid Request: "method" must be a string',
      );
      return;
    }

    if (!("id" in message)) {
      this.handleNotification(method);
      return;
    }

    if (id === null) {
      sendError(
        null,
        INVALID_REQUEST,
        'Invalid Request: "id" must be a string or an integer',
      );
      return;
    }

    let result: unknown;
    try {
      result = this.dispatch(method, params);
    } catch (error) {
      if (!(error instanceof RpcError)) {
        throw error;
      }
      sendError(id, error.code, error.message);
      return;
    }

    send({ jsonrpc: "2.0", id, result });
  }

  private handleNotification(method: string) {
    // Notifications never get a response. None of them needs handling yet.
  }

  private dispatch(method: string, params: unknown) {
    const handler = this.methods.get(method);
    if (!handler) {
      throw new RpcError(METHOD_NOT_FOUND, `Method not found: ${method}`);
    }
    return handler(params as Params);
  }

  private ping() {
    return {};
  }

  private initialize() {
    return {
      protocolVersion: PROTOCOL_VERSION,
      capabilities: { tools: {} },
      serverInfo: { name: "mcp-server", version: "0.1.0" },
    };
  }

  private listTools() {
    return { tools: TOOLS };
  }
}

// You can use print statements as follows for debugging, they'll be visible when running tests.
console.error("Logs from your program will appear here!");

const server = new Server();
for await (const line of createInterface({ input: process.stdin })) {
  if (line.trim()) {
    server.handleLine(line);
  }
}
