import java.io.BufferedReader;
import java.io.IOException;
import java.io.InputStreamReader;
import java.nio.charset.StandardCharsets;

import tools.jackson.databind.JsonNode;
import tools.jackson.databind.ObjectMapper;
import tools.jackson.databind.node.ObjectNode;

public class Main {
  static final ObjectMapper MAPPER = new ObjectMapper();

  static final int METHOD_NOT_FOUND = -32601;

  static void send(JsonNode message) {
    System.out.println(MAPPER.writeValueAsString(message));
  }

  static JsonNode handle(JsonNode request) {
    String method = request.get("method").stringValue();
    ObjectNode response = MAPPER.createObjectNode();
    response.put("jsonrpc", "2.0");
    response.set("id", request.get("id"));
    if (method.equals("ping")) {
      response.putObject("result");
    } else {
      response.putObject("error")
          .put("code", METHOD_NOT_FOUND)
          .put("message", "Method not found: " + method);
    }
    return response;
  }

  public static void main(String[] args) throws IOException {
    // You can use print statements as follows for debugging, they'll be visible when running tests.
    System.err.println("Logs from your program will appear here!");

    BufferedReader reader = new BufferedReader(new InputStreamReader(System.in, StandardCharsets.UTF_8));
    String line;
    while ((line = reader.readLine()) != null) {
      send(handle(MAPPER.readTree(line)));
    }
  }
}
