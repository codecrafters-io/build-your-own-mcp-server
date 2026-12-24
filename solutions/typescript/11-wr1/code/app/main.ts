import { readdirSync, readFileSync, realpathSync } from "node:fs";
import { join, relative, sep } from "node:path";
import { createInterface } from "node:readline";

const PROTOCOL_VERSION = "2025-11-25";

const PARSE_ERROR = -32700;
const INVALID_REQUEST = -32600;
const METHOD_NOT_FOUND = -32601;
const INVALID_PARAMS = -32602;
const INTERNAL_ERROR = -32603;
const RESOURCE_NOT_FOUND = -32002;

type Tool = {
  name: string;
  description: string;
  inputSchema: {
    type: "object";
    properties: Record<string, { type: string; description: string }>;
    required: string[];
  };
};

const TOOLS: Tool[] = [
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

const PROMPTS = [
  {
    name: "summarize_file",
    description: "Summarize a file in the shared folder.",
    arguments: [
      {
        name: "path",
        description: "The file's path, relative to the shared folder.",
        required: true,
      },
    ],
  },
];

const JSON_TYPES: Record<string, (value: unknown) => boolean> = {
  string: (value) => typeof value === "string",
  object: isObject,
  array: Array.isArray,
  boolean: (value) => typeof value === "boolean",
};

type Id = string | number | null;
type Params = Record<string, unknown>;
type Handler = (params: Params) => unknown;
type ToolHandler = (args: Params) => string;

class RpcError extends Error {
  constructor(
    readonly code: number,
    message: string,
  ) {
    super(message);
  }
}

class ToolError extends Error {}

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

function validateArguments(schema: Tool["inputSchema"], args: Params) {
  const problems: string[] = [];
  for (const name of schema.required) {
    if (!(name in args)) {
      problems.push(`Missing required argument: ${name}`);
    }
  }
  for (const [name, value] of Object.entries(args)) {
    const expectedType = schema.properties[name]?.type;
    const matchesType = JSON_TYPES[expectedType];
    if (matchesType && !matchesType(value)) {
      problems.push(`Argument ${name} must be a ${expectedType}`);
    }
  }
  return problems;
}

function toolError(message: string) {
  return { content: [{ type: "text", text: message }], isError: true };
}

function isInside(folder: string, path: string) {
  const relativePath = relative(folder, path);
  return relativePath !== ".." && !relativePath.startsWith(`..${sep}`);
}

class Server {
  private root: string;
  private answeredInitialize = false;
  private initialized = false;
  private methods = new Map<string, Handler>([
    ["ping", () => this.ping()],
    ["initialize", () => this.initialize()],
    ["tools/list", () => this.listTools()],
    ["tools/call", (params) => this.callTool(params)],
    ["resources/list", () => this.listResources()],
    ["resources/read", (params) => this.readResource(params)],
    ["prompts/list", () => this.listPrompts()],
    ["prompts/get", (params) => this.getPrompt(params)],
  ]);
  private tools = new Map<string, ToolHandler>([
    ["read_text_file", (args) => this.readTextFile(args)],
    ["find_in_files", (args) => this.findInFiles(args)],
  ]);

  constructor(root: string) {
    this.root = realpathSync(root);
  }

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
      // Anything else that goes wrong, such as a file that can't be opened, must not stop the server.
      const code = error instanceof RpcError ? error.code : INTERNAL_ERROR;
      sendError(id, code, (error as Error).message);
      return;
    }

    send({ jsonrpc: "2.0", id, result });
  }

  private handleNotification(method: string) {
    if (method === "notifications/initialized" && this.answeredInitialize) {
      this.initialized = true;
    }
  }

  private dispatch(method: string, params: unknown) {
    const handler = this.methods.get(method);
    if (!handler) {
      throw new RpcError(METHOD_NOT_FOUND, `Method not found: ${method}`);
    }
    if (!this.initialized && method !== "initialize" && method !== "ping") {
      throw new RpcError(INVALID_REQUEST, "The server isn't initialized yet");
    }
    if (!isObject(params)) {
      throw new RpcError(INVALID_PARAMS, '"params" must be an object');
    }
    return handler(params);
  }

  private ping() {
    return {};
  }

  private initialize() {
    this.answeredInitialize = true;
    return {
      protocolVersion: PROTOCOL_VERSION,
      capabilities: { tools: {}, resources: {}, prompts: {} },
      serverInfo: { name: "mcp-server", version: "0.1.0" },
    };
  }

  private listTools() {
    return { tools: TOOLS };
  }

  private callTool(params: Params) {
    const { name, arguments: args = {} } = params;
    if (typeof name !== "string") {
      throw new RpcError(INVALID_PARAMS, '"name" must be a string');
    }
    const tool = TOOLS.find((tool) => tool.name === name);
    if (!tool) {
      throw new RpcError(INVALID_PARAMS, `Unknown tool: ${name}`);
    }
    if (!isObject(args)) {
      throw new RpcError(INVALID_PARAMS, '"arguments" must be an object');
    }

    const problems = validateArguments(tool.inputSchema, args);
    if (problems.length > 0) {
      return toolError(problems.join("; "));
    }

    let text: string;
    try {
      text = this.tools.get(name)!(args);
    } catch (error) {
      if (!(error instanceof ToolError)) {
        throw error;
      }
      return toolError(error.message);
    }
    return { content: [{ type: "text", text }], isError: false };
  }

  private resolve(path: string) {
    const fullPath = realpathSync(join(this.root, path));
    if (!isInside(this.root, fullPath)) {
      throw new ToolError(`${path} is outside the shared folder`);
    }
    return fullPath;
  }

  private readTextFile(args: Params) {
    const path = args.path as string;
    try {
      return readFileSync(this.resolve(path), "utf8");
    } catch (error) {
      if (error instanceof ToolError) {
        throw error;
      }
      throw new ToolError(`Can't read ${path}: ${(error as Error).message}`);
    }
  }

  private fileNames() {
    // A link can lead outside the shared folder. isFile() is false for one, so it's left out.
    return readdirSync(this.root, { withFileTypes: true })
      .filter((entry) => entry.isFile())
      .map((entry) => entry.name)
      .sort();
  }

  private findInFiles(args: Params) {
    const query = args.query as string;
    const matches: string[] = [];
    for (const name of this.fileNames()) {
      const lines = readFileSync(join(this.root, name), "utf8").split("\n");
      // The text after a final newline isn't a line.
      if (lines.at(-1) === "") {
        lines.pop();
      }
      lines.forEach((line, index) => {
        if (line.includes(query)) {
          matches.push(`${name}:${index + 1}:${line}`);
        }
      });
    }
    return matches.join("\n");
  }

  private resourcePaths() {
    return new Map(
      this.fileNames().map((name) => [`file://${join(this.root, name)}`, name]),
    );
  }

  private listResources() {
    const resources = [...this.resourcePaths()].map(([uri, name]) => ({
      uri,
      name,
      mimeType: "text/plain",
    }));
    return { resources };
  }

  private readResource(params: Params) {
    const { uri } = params;
    const name =
      typeof uri === "string" ? this.resourcePaths().get(uri) : undefined;
    if (name === undefined) {
      throw new RpcError(RESOURCE_NOT_FOUND, `Resource not found: ${uri}`);
    }
    const text = readFileSync(join(this.root, name), "utf8");
    return { contents: [{ uri, mimeType: "text/plain", text }] };
  }

  private listPrompts() {
    return { prompts: PROMPTS };
  }

  private getPrompt(params: Params) {
    const { name, arguments: args = {} } = params;
    if (name !== "summarize_file") {
      throw new RpcError(INVALID_PARAMS, `Unknown prompt: ${name}`);
    }
    const path = isObject(args) ? args.path : undefined;
    if (typeof path !== "string") {
      throw new RpcError(INVALID_PARAMS, "Missing required argument: path");
    }

    let text: string;
    try {
      text = this.readTextFile({ path });
    } catch (error) {
      if (!(error instanceof ToolError)) {
        throw error;
      }
      throw new RpcError(INVALID_PARAMS, error.message);
    }
    return {
      description: `Summarize ${path}`,
      messages: [
        {
          role: "user",
          content: {
            type: "text",
            text: `Please summarize the file ${path}:\n\n${text}`,
          },
        },
      ],
    };
  }
}

// You can use print statements as follows for debugging, they'll be visible when running tests.
console.error("Logs from your program will appear here!");

const server = new Server(process.argv[2]);
for await (const line of createInterface({ input: process.stdin })) {
  if (line.trim()) {
    server.handleLine(line);
  }
}
