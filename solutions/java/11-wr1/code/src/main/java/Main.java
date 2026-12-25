import java.io.BufferedReader;
import java.io.IOException;
import java.io.InputStreamReader;
import java.io.UncheckedIOException;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;
import java.nio.file.InvalidPathException;
import java.nio.file.LinkOption;
import java.nio.file.NoSuchFileException;
import java.nio.file.Path;
import java.util.ArrayList;
import java.util.LinkedHashMap;
import java.util.List;
import java.util.Map;
import java.util.function.Function;
import java.util.stream.Stream;

import tools.jackson.core.JacksonException;
import tools.jackson.databind.JsonNode;
import tools.jackson.databind.ObjectMapper;
import tools.jackson.databind.node.ArrayNode;
import tools.jackson.databind.node.JsonNodeType;
import tools.jackson.databind.node.NullNode;
import tools.jackson.databind.node.ObjectNode;

public class Main {
  static final ObjectMapper MAPPER = new ObjectMapper();

  static final String PROTOCOL_VERSION = "2025-11-25";

  static final int PARSE_ERROR = -32700;
  static final int INVALID_REQUEST = -32600;
  static final int METHOD_NOT_FOUND = -32601;
  static final int INVALID_PARAMS = -32602;
  static final int INTERNAL_ERROR = -32603;
  static final int RESOURCE_NOT_FOUND = -32002;

  static final JsonNode TOOLS = MAPPER.readTree("""
      [
        {
          "name": "read_text_file",
          "description": "Read the text of a file in the shared folder.",
          "inputSchema": {
            "type": "object",
            "properties": {
              "path": {"type": "string", "description": "The file's path, relative to the shared folder."}
            },
            "required": ["path"]
          }
        },
        {
          "name": "find_in_files",
          "description": "Find every line in the shared folder's files that contains a string.",
          "inputSchema": {
            "type": "object",
            "properties": {
              "query": {"type": "string", "description": "The text to look for. Case-sensitive."}
            },
            "required": ["query"]
          }
        }
      ]
      """);

  static final JsonNode PROMPTS = MAPPER.readTree("""
      [
        {
          "name": "summarize_file",
          "description": "Summarize a file in the shared folder.",
          "arguments": [
            {"name": "path", "description": "The file's path, relative to the shared folder.", "required": true}
          ]
        }
      ]
      """);

  static final Map<String, JsonNodeType> JSON_TYPES = Map.of(
      "string", JsonNodeType.STRING,
      "object", JsonNodeType.OBJECT,
      "array", JsonNodeType.ARRAY,
      "boolean", JsonNodeType.BOOLEAN);

  static class RpcError extends RuntimeException {
    final int code;

    RpcError(int code, String message) {
      super(message);
      this.code = code;
    }
  }

  static class ToolError extends RuntimeException {
    ToolError(String message) {
      super(message);
    }
  }

  static void send(JsonNode message) {
    System.out.println(MAPPER.writeValueAsString(message));
  }

  static void sendError(JsonNode requestId, int code, String message) {
    ObjectNode response = MAPPER.createObjectNode();
    response.put("jsonrpc", "2.0");
    // MCP doesn't allow a null id, so an error without one leaves it out.
    if (!requestId.isNull()) {
      response.set("id", requestId);
    }
    response.putObject("error").put("code", code).put("message", message);
    send(response);
  }

  static List<String> validateArguments(JsonNode schema, JsonNode arguments) {
    List<String> problems = new ArrayList<>();
    for (JsonNode required : schema.path("required")) {
      String name = required.stringValue();
      if (!arguments.has(name)) {
        problems.add("Missing required argument: " + name);
      }
    }
    for (Map.Entry<String, JsonNode> argument : arguments.properties()) {
      String name = argument.getKey();
      String expectedType = schema.path("properties").path(name).path("type").stringValue("");
      JsonNodeType jsonType = JSON_TYPES.get(expectedType);
      if (jsonType != null && argument.getValue().getNodeType() != jsonType) {
        problems.add("Argument " + name + " must be a " + expectedType);
      }
    }
    return problems;
  }

  static ObjectNode toolResult(String text, boolean isError) {
    ObjectNode result = MAPPER.createObjectNode();
    result.putArray("content").addObject().put("type", "text").put("text", text);
    result.put("isError", isError);
    return result;
  }

  static class Server {
    final Path root;
    boolean answeredInitialize = false;
    boolean initialized = false;
    final Map<String, Function<JsonNode, JsonNode>> methods = Map.of(
        "ping", this::ping,
        "initialize", this::initialize,
        "tools/list", this::listTools,
        "tools/call", this::callTool,
        "resources/list", this::listResources,
        "resources/read", this::readResource,
        "prompts/list", this::listPrompts,
        "prompts/get", this::getPrompt);
    final Map<String, Function<JsonNode, String>> tools = Map.of(
        "read_text_file", this::readTextFile,
        "find_in_files", this::findInFiles);

    Server(Path root) throws IOException {
      this.root = root.toRealPath();
    }

    void handleLine(String line) {
      JsonNode message;
      try {
        message = MAPPER.readTree(line);
      } catch (JacksonException e) {
        sendError(NullNode.getInstance(), PARSE_ERROR, "Parse error");
        return;
      }

      if (!message.isObject()) {
        sendError(NullNode.getInstance(), INVALID_REQUEST, "Invalid Request: expected a JSON object");
        return;
      }

      JsonNode requestId = message.path("id");
      if (!requestId.isString() && !requestId.isIntegralNumber()) {
        requestId = NullNode.getInstance();
      }

      if (!message.path("jsonrpc").stringValue("").equals("2.0")) {
        sendError(requestId, INVALID_REQUEST, "Invalid Request: \"jsonrpc\" must be \"2.0\"");
        return;
      }

      JsonNode method = message.path("method");
      if (!method.isString()) {
        sendError(requestId, INVALID_REQUEST, "Invalid Request: \"method\" must be a string");
        return;
      }

      if (!message.has("id")) {
        handleNotification(method.stringValue());
        return;
      }

      if (requestId.isNull()) {
        sendError(requestId, INVALID_REQUEST, "Invalid Request: \"id\" must be a string or an integer");
        return;
      }

      JsonNode params = message.has("params") ? message.get("params") : MAPPER.createObjectNode();
      JsonNode result;
      try {
        result = dispatch(method.stringValue(), params);
      } catch (RpcError e) {
        sendError(requestId, e.code, e.getMessage());
        return;
      } catch (RuntimeException e) {
        // Anything else that goes wrong, such as a file that can't be opened, must not stop the server.
        sendError(requestId, INTERNAL_ERROR, "Internal error: " + e.getMessage());
        return;
      }

      ObjectNode response = MAPPER.createObjectNode();
      response.put("jsonrpc", "2.0");
      response.set("id", requestId);
      response.set("result", result);
      send(response);
    }

    void handleNotification(String method) {
      if (method.equals("notifications/initialized") && answeredInitialize) {
        initialized = true;
      }
    }

    JsonNode dispatch(String method, JsonNode params) {
      Function<JsonNode, JsonNode> handler = methods.get(method);
      if (handler == null) {
        throw new RpcError(METHOD_NOT_FOUND, "Method not found: " + method);
      }
      if (!initialized && !method.equals("initialize") && !method.equals("ping")) {
        throw new RpcError(INVALID_REQUEST, "The server isn't initialized yet");
      }
      if (!params.isObject()) {
        throw new RpcError(INVALID_PARAMS, "\"params\" must be an object");
      }
      return handler.apply(params);
    }

    JsonNode ping(JsonNode params) {
      return MAPPER.createObjectNode();
    }

    JsonNode initialize(JsonNode params) {
      answeredInitialize = true;
      ObjectNode result = MAPPER.createObjectNode();
      result.put("protocolVersion", PROTOCOL_VERSION);
      ObjectNode capabilities = result.putObject("capabilities");
      capabilities.putObject("tools");
      capabilities.putObject("resources");
      capabilities.putObject("prompts");
      result.putObject("serverInfo").put("name", "mcp-server").put("version", "0.1.0");
      return result;
    }

    JsonNode listTools(JsonNode params) {
      ObjectNode result = MAPPER.createObjectNode();
      result.set("tools", TOOLS);
      return result;
    }

    JsonNode callTool(JsonNode params) {
      if (!params.path("name").isString()) {
        throw new RpcError(INVALID_PARAMS, "\"name\" must be a string");
      }
      String name = params.get("name").stringValue();
      JsonNode tool = TOOLS.valueStream()
          .filter(candidate -> candidate.get("name").stringValue().equals(name))
          .findFirst()
          .orElseThrow(() -> new RpcError(INVALID_PARAMS, "Unknown tool: " + name));
      JsonNode arguments = params.has("arguments") ? params.get("arguments") : MAPPER.createObjectNode();
      if (!arguments.isObject()) {
        throw new RpcError(INVALID_PARAMS, "\"arguments\" must be an object");
      }

      List<String> problems = validateArguments(tool.get("inputSchema"), arguments);
      if (!problems.isEmpty()) {
        return toolResult(String.join("; ", problems), true);
      }

      String text;
      try {
        text = tools.get(name).apply(arguments);
      } catch (ToolError e) {
        return toolResult(e.getMessage(), true);
      }
      return toolResult(text, false);
    }

    Path resolve(String path) throws IOException {
      Path fullPath = root.resolve(path).toRealPath();
      if (!fullPath.startsWith(root)) {
        throw new ToolError(path + " is outside the shared folder");
      }
      return fullPath;
    }

    // Bytes that aren't UTF-8 are replaced, so any file in the folder can be sent as JSON.
    String readText(Path path) throws IOException {
      return new String(Files.readAllBytes(path), StandardCharsets.UTF_8);
    }

    String readTextFile(JsonNode arguments) {
      String path = arguments.get("path").stringValue();
      try {
        return readText(resolve(path));
      } catch (NoSuchFileException e) {
        throw new ToolError("Can't read " + path + ": No such file or directory");
      } catch (InvalidPathException e) {
        throw new ToolError("Can't read " + path + ": " + e.getReason());
      } catch (IOException e) {
        throw new ToolError("Can't read " + path + ": " + e.getMessage());
      }
    }

    List<String> fileNames() {
      try (Stream<Path> entries = Files.list(root)) {
        return entries
            // A link can lead outside the shared folder, so links are left out.
            .filter(entry -> Files.isRegularFile(entry, LinkOption.NOFOLLOW_LINKS))
            .map(entry -> entry.getFileName().toString())
            .sorted()
            .toList();
      } catch (IOException e) {
        throw new UncheckedIOException(e);
      }
    }

    String readFile(String name) {
      try {
        return readText(root.resolve(name));
      } catch (IOException e) {
        throw new UncheckedIOException(e);
      }
    }

    String findInFiles(JsonNode arguments) {
      String query = arguments.get("query").stringValue();
      List<String> matches = new ArrayList<>();
      for (String name : fileNames()) {
        List<String> lines = new ArrayList<>(List.of(readFile(name).split("\n", -1)));
        // The text after a final newline isn't a line.
        if (lines.getLast().isEmpty()) {
          lines.removeLast();
        }
        for (int i = 0; i < lines.size(); i++) {
          if (lines.get(i).contains(query)) {
            matches.add(name + ":" + (i + 1) + ":" + lines.get(i));
          }
        }
      }
      return String.join("\n", matches);
    }

    Map<String, String> resourcePaths() {
      Map<String, String> paths = new LinkedHashMap<>();
      for (String name : fileNames()) {
        paths.put("file://" + root.resolve(name), name);
      }
      return paths;
    }

    JsonNode listResources(JsonNode params) {
      ObjectNode result = MAPPER.createObjectNode();
      ArrayNode resources = result.putArray("resources");
      for (Map.Entry<String, String> resource : resourcePaths().entrySet()) {
        resources.addObject()
            .put("uri", resource.getKey())
            .put("name", resource.getValue())
            .put("mimeType", "text/plain");
      }
      return result;
    }

    JsonNode readResource(JsonNode params) {
      String uri = params.path("uri").stringValue("");
      String name = resourcePaths().get(uri);
      if (name == null) {
        throw new RpcError(RESOURCE_NOT_FOUND, "Resource not found: " + uri);
      }
      ObjectNode result = MAPPER.createObjectNode();
      result.putArray("contents").addObject()
          .put("uri", uri)
          .put("mimeType", "text/plain")
          .put("text", readFile(name));
      return result;
    }

    JsonNode listPrompts(JsonNode params) {
      ObjectNode result = MAPPER.createObjectNode();
      result.set("prompts", PROMPTS);
      return result;
    }

    JsonNode getPrompt(JsonNode params) {
      String name = params.path("name").stringValue("");
      if (!name.equals("summarize_file")) {
        throw new RpcError(INVALID_PARAMS, "Unknown prompt: " + name);
      }
      JsonNode path = params.path("arguments").path("path");
      if (!path.isString()) {
        throw new RpcError(INVALID_PARAMS, "Missing required argument: path");
      }
      String text;
      try {
        text = readTextFile(MAPPER.createObjectNode().put("path", path.stringValue()));
      } catch (ToolError e) {
        throw new RpcError(INVALID_PARAMS, e.getMessage());
      }
      ObjectNode result = MAPPER.createObjectNode();
      result.put("description", "Summarize " + path.stringValue());
      ObjectNode message = result.putArray("messages").addObject();
      message.put("role", "user");
      message.putObject("content")
          .put("type", "text")
          .put("text", "Please summarize the file " + path.stringValue() + ":\n\n" + text);
      return result;
    }
  }

  public static void main(String[] args) throws IOException {
    // You can use print statements as follows for debugging, they'll be visible when running tests.
    System.err.println("Logs from your program will appear here!");

    Server server = new Server(Path.of(args[0]));
    BufferedReader reader = new BufferedReader(new InputStreamReader(System.in, StandardCharsets.UTF_8));
    String line;
    while ((line = reader.readLine()) != null) {
      if (!line.isBlank()) {
        server.handleLine(line);
      }
    }
  }
}
