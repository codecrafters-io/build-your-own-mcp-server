import java.io.BufferedReader;
import java.io.IOException;
import java.io.InputStreamReader;
import java.nio.charset.StandardCharsets;

import tools.jackson.databind.JsonNode;
import tools.jackson.databind.ObjectMapper;
import tools.jackson.databind.node.ObjectNode;

public class Main {
  public static void main(String[] args) throws IOException {
    // You can use print statements as follows for debugging, they'll be visible when running tests.
    System.err.println("Logs from your program will appear here!");

    // TODO: Uncomment the code below to pass the first stage
    // ObjectMapper mapper = new ObjectMapper();
    // BufferedReader reader = new BufferedReader(new InputStreamReader(System.in, StandardCharsets.UTF_8));
    // String line;
    // while ((line = reader.readLine()) != null) {
    //   JsonNode request = mapper.readTree(line);
    //   ObjectNode response = mapper.createObjectNode();
    //   response.put("jsonrpc", "2.0");
    //   response.set("id", request.get("id"));
    //   response.putObject("result");
    //   System.out.println(mapper.writeValueAsString(response));
    // }
  }
}
