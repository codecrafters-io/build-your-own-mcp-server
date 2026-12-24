#include <functional>
#include <iostream>
#include <map>
#include <stdexcept>
#include <string>

#include <nlohmann/json.hpp>

using json = nlohmann::json;

constexpr const char* PROTOCOL_VERSION = "2025-11-25";

constexpr int PARSE_ERROR = -32700;
constexpr int INVALID_REQUEST = -32600;
constexpr int METHOD_NOT_FOUND = -32601;

const json TOOLS = json::array({
    {
        {"name", "read_text_file"},
        {"description", "Read the text of a file in the shared folder."},
        {"inputSchema",
         {
             {"type", "object"},
             {"properties",
              {{"path", {{"type", "string"}, {"description", "The file's path, relative to the shared folder."}}}}},
             {"required", json::array({"path"})},
         }},
    },
    {
        {"name", "find_in_files"},
        {"description", "Find every line in the shared folder's files that contains a string."},
        {"inputSchema",
         {
             {"type", "object"},
             {"properties", {{"query", {{"type", "string"}, {"description", "The text to look for. Case-sensitive."}}}}},
             {"required", json::array({"query"})},
         }},
    },
});

// An error that's sent back to the client as a JSON-RPC error response.
class RpcError : public std::runtime_error {
public:
    RpcError(int code, const std::string& message) : std::runtime_error(message), code(code) {}

    int code;
};

void send(const json& message) {
    std::cout << message.dump() << std::endl;
}

void send_error(const json& request_id, int code, const std::string& message) {
    json response = {{"jsonrpc", "2.0"}, {"error", {{"code", code}, {"message", message}}}};
    // MCP doesn't allow a null id, so an error without one leaves it out.
    if (!request_id.is_null()) {
        response["id"] = request_id;
    }
    send(response);
}

class Server {
public:
    void handle_line(const std::string& line) {
        json message;
        try {
            message = json::parse(line);
        } catch (const json::parse_error&) {
            send_error(nullptr, PARSE_ERROR, "Parse error");
            return;
        }

        if (!message.is_object()) {
            send_error(nullptr, INVALID_REQUEST, "Invalid Request: expected a JSON object");
            return;
        }

        json request_id = message.value("id", json());
        if (!request_id.is_string() && !request_id.is_number_integer()) {
            request_id = nullptr;
        }

        if (message.value("jsonrpc", json()) != "2.0") {
            send_error(request_id, INVALID_REQUEST, R"(Invalid Request: "jsonrpc" must be "2.0")");
            return;
        }

        if (!message.contains("method") || !message["method"].is_string()) {
            send_error(request_id, INVALID_REQUEST, R"(Invalid Request: "method" must be a string)");
            return;
        }
        std::string method = message["method"];

        if (!message.contains("id")) {
            handle_notification(method);
            return;
        }

        if (request_id.is_null()) {
            send_error(nullptr, INVALID_REQUEST, R"(Invalid Request: "id" must be a string or an integer)");
            return;
        }

        json result;
        try {
            result = dispatch(method, message.value("params", json::object()));
        } catch (const RpcError& error) {
            send_error(request_id, error.code, error.what());
            return;
        }

        send({{"jsonrpc", "2.0"}, {"id", request_id}, {"result", result}});
    }

private:
    using Handler = json (Server::*)(const json& params);

    const std::map<std::string, Handler> methods = {
        {"ping", &Server::ping},
        {"initialize", &Server::initialize},
        {"tools/list", &Server::list_tools},
    };

    void handle_notification(const std::string& method) {
        // Notifications never get a response. None of them needs handling yet.
    }

    json dispatch(const std::string& method, const json& params) {
        auto handler = methods.find(method);
        if (handler == methods.end()) {
            throw RpcError(METHOD_NOT_FOUND, "Method not found: " + method);
        }
        return std::invoke(handler->second, this, params);
    }

    json ping(const json& params) {
        return json::object();
    }

    json initialize(const json& params) {
        return {
            {"protocolVersion", PROTOCOL_VERSION},
            {"capabilities", {{"tools", json::object()}}},
            {"serverInfo", {{"name", "mcp-server"}, {"version", "0.1.0"}}},
        };
    }

    json list_tools(const json& params) {
        return {{"tools", TOOLS}};
    }
};

int main(int argc, char* argv[]) {
    // You can use print statements as follows for debugging, they'll be visible when running tests.
    std::cerr << "Logs from your program will appear here!" << std::endl;

    Server server;
    std::string line;
    while (std::getline(std::cin, line)) {
        if (line.find_first_not_of(" \t\r\n") != std::string::npos) {
            server.handle_line(line);
        }
    }

    return 0;
}
