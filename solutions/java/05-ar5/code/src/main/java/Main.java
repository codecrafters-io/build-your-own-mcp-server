import java.io.BufferedReader;
import java.io.IOException;
import java.io.InputStreamReader;
import java.nio.charset.StandardCharsets;
import java.util.Map;
import java.util.function.Function;

import tools.jackson.core.JacksonException;
import tools.jackson.databind.JsonNode;
import tools.jackson.databind.ObjectMapper;
import tools.jackson.databind.node.NullNode;
import tools.jackson.databind.node.ObjectNode;

public class Main {
  static final ObjectMapper MAPPER = new ObjectMapper();

  static final String PROTOCOL_VERSION = "2025-11-25";

  static final int PARSE_ERROR = -32700;
  static final int INVALID_REQUEST = -32600;
  static final int METHOD_NOT_FOUND = -32601;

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

  static class RpcError extends RuntimeException {
    final int code;

    RpcError(int code, String message) {
      super(message);
      this.code = code;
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

  static class Server {
    final Map<String, Function<JsonNode, JsonNode>> methods = Map.of(
        "ping", this::ping,
        "initialize", this::initialize,
        "tools/list", this::listTools);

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
      }

      ObjectNode response = MAPPER.createObjectNode();
      response.put("jsonrpc", "2.0");
      response.set("id", requestId);
      response.set("result", result);
      send(response);
    }

    void handleNotification(String method) {
      // Notifications never get a response. None of them needs handling yet.
    }

    JsonNode dispatch(String method, JsonNode params) {
      Function<JsonNode, JsonNode> handler = methods.get(method);
      if (handler == null) {
        throw new RpcError(METHOD_NOT_FOUND, "Method not found: " + method);
      }
      return handler.apply(params);
    }

    JsonNode ping(JsonNode params) {
      return MAPPER.createObjectNode();
    }

    JsonNode initialize(JsonNode params) {
      ObjectNode result = MAPPER.createObjectNode();
      result.put("protocolVersion", PROTOCOL_VERSION);
      ObjectNode capabilities = result.putObject("capabilities");
      capabilities.putObject("tools");
      result.putObject("serverInfo").put("name", "mcp-server").put("version", "0.1.0");
      return result;
    }

    JsonNode listTools(JsonNode params) {
      ObjectNode result = MAPPER.createObjectNode();
      result.set("tools", TOOLS);
      return result;
    }
  }

  public static void main(String[] args) throws IOException {
    // You can use print statements as follows for debugging, they'll be visible when running tests.
    System.err.println("Logs from your program will appear here!");

    Server server = new Server();
    BufferedReader reader = new BufferedReader(new InputStreamReader(System.in, StandardCharsets.UTF_8));
    String line;
    while ((line = reader.readLine()) != null) {
      if (!line.isBlank()) {
        server.handleLine(line);
      }
    }
  }
}
