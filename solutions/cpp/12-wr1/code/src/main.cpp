#include <algorithm>
#include <cerrno>
#include <filesystem>
#include <fstream>
#include <functional>
#include <iostream>
#include <iterator>
#include <map>
#include <sstream>
#include <stdexcept>
#include <string>
#include <system_error>
#include <vector>

#include <nlohmann/json.hpp>

using json = nlohmann::json;
namespace fs = std::filesystem;

constexpr const char* PROTOCOL_VERSION = "2025-11-25";

constexpr int PARSE_ERROR = -32700;
constexpr int INVALID_REQUEST = -32600;
constexpr int METHOD_NOT_FOUND = -32601;
constexpr int INVALID_PARAMS = -32602;
constexpr int INTERNAL_ERROR = -32603;
constexpr int RESOURCE_NOT_FOUND = -32002;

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

const json PROMPTS = json::array({
    {
        {"name", "summarize_file"},
        {"description", "Summarize a file in the shared folder."},
        {"arguments",
         json::array({
             {{"name", "path"}, {"description", "The file's path, relative to the shared folder."}, {"required", true}},
         })},
    },
});

// An error that's sent back to the client as a JSON-RPC error response.
class RpcError : public std::runtime_error {
public:
    RpcError(int code, const std::string& message) : std::runtime_error(message), code(code) {}

    int code;
};

// An error that's sent back to the client as a tool result with "isError": true.
class ToolError : public std::runtime_error {
public:
    using std::runtime_error::runtime_error;
};

void send(const json& message) {
    // Bytes that aren't UTF-8 are replaced, so any file in the folder can be sent as JSON.
    std::cout << message.dump(-1, ' ', false, json::error_handler_t::replace) << std::endl;
}

void send_error(const json& request_id, int code, const std::string& message) {
    json response = {{"jsonrpc", "2.0"}, {"error", {{"code", code}, {"message", message}}}};
    // MCP doesn't allow a null id, so an error without one leaves it out.
    if (!request_id.is_null()) {
        response["id"] = request_id;
    }
    send(response);
}

json tool_error(const std::string& message) {
    return {{"content", json::array({{{"type", "text"}, {"text", message}}})}, {"isError", true}};
}

std::string join(const std::vector<std::string>& parts, const std::string& separator) {
    std::string joined;
    for (const auto& part : parts) {
        if (!joined.empty()) {
            joined += separator;
        }
        joined += part;
    }
    return joined;
}

// Reads a whole file, byte for byte. Throws std::system_error if it can't be opened or is a folder.
std::string read_file(const fs::path& path) {
    if (fs::is_directory(path)) {
        throw std::system_error(std::make_error_code(std::errc::is_a_directory));
    }
    std::ifstream file(path, std::ios::binary);
    if (!file) {
        throw std::system_error(errno, std::generic_category());
    }
    return {std::istreambuf_iterator<char>(file), std::istreambuf_iterator<char>()};
}

bool has_type(const json& value, const std::string& type) {
    if (type == "string") return value.is_string();
    if (type == "object") return value.is_object();
    if (type == "array") return value.is_array();
    if (type == "boolean") return value.is_boolean();
    return true;
}

std::vector<std::string> validate_arguments(const json& schema, const json& arguments) {
    std::vector<std::string> problems;
    for (const auto& required : schema.value("required", json::array())) {
        std::string name = required;
        if (!arguments.contains(name)) {
            problems.push_back("Missing required argument: " + name);
        }
    }
    for (const auto& [name, value] : arguments.items()) {
        std::string expected_type = schema.at("properties").value(name, json::object()).value("type", "");
        if (!has_type(value, expected_type)) {
            problems.push_back("Argument " + name + " must be a " + expected_type);
        }
    }
    return problems;
}

class Server {
public:
    explicit Server(const fs::path& shared_folder) : root(fs::canonical(shared_folder)) {}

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
        } catch (const std::exception& error) {
            // Anything else that goes wrong, such as a file that can't be opened, must not stop the server.
            send_error(request_id, INTERNAL_ERROR, std::string("Internal error: ") + error.what());
            return;
        }

        send({{"jsonrpc", "2.0"}, {"id", request_id}, {"result", result}});
    }

private:
    using Handler = json (Server::*)(const json& params);
    using Tool = std::string (Server::*)(const json& arguments);

    fs::path root;
    bool answered_initialize = false;
    bool initialized = false;

    const std::map<std::string, Handler> methods = {
        {"ping", &Server::ping},
        {"initialize", &Server::initialize},
        {"tools/list", &Server::list_tools},
        {"tools/call", &Server::call_tool},
        {"resources/list", &Server::list_resources},
        {"resources/read", &Server::read_resource},
        {"prompts/list", &Server::list_prompts},
        {"prompts/get", &Server::get_prompt},
    };

    const std::map<std::string, Tool> tools = {
        {"read_text_file", &Server::read_text_file},
        {"find_in_files", &Server::find_in_files},
    };

    void handle_notification(const std::string& method) {
        if (method == "notifications/initialized" && answered_initialize) {
            initialized = true;
        }
    }

    json dispatch(const std::string& method, const json& params) {
        auto handler = methods.find(method);
        if (handler == methods.end()) {
            throw RpcError(METHOD_NOT_FOUND, "Method not found: " + method);
        }
        if (!initialized && method != "initialize" && method != "ping") {
            throw RpcError(INVALID_REQUEST, "The server isn't initialized yet");
        }
        if (!params.is_object()) {
            throw RpcError(INVALID_PARAMS, R"("params" must be an object)");
        }
        return std::invoke(handler->second, this, params);
    }

    json ping(const json& params) {
        return json::object();
    }

    json initialize(const json& params) {
        answered_initialize = true;
        return {
            {"protocolVersion", PROTOCOL_VERSION},
            {"capabilities", {{"tools", json::object()}, {"resources", json::object()}, {"prompts", json::object()}}},
            {"serverInfo", {{"name", "mcp-server"}, {"version", "0.1.0"}}},
        };
    }

    json list_tools(const json& params) {
        return {{"tools", TOOLS}};
    }

    json call_tool(const json& params) {
        if (!params.contains("name") || !params["name"].is_string()) {
            throw RpcError(INVALID_PARAMS, R"("name" must be a string)");
        }
        std::string name = params["name"];
        auto tool = std::find_if(TOOLS.begin(), TOOLS.end(), [&](const json& candidate) { return candidate["name"] == name; });
        if (tool == TOOLS.end()) {
            throw RpcError(INVALID_PARAMS, "Unknown tool: " + name);
        }
        json arguments = params.value("arguments", json::object());
        if (!arguments.is_object()) {
            throw RpcError(INVALID_PARAMS, R"("arguments" must be an object)");
        }

        auto problems = validate_arguments(tool->at("inputSchema"), arguments);
        if (!problems.empty()) {
            return tool_error(join(problems, "; "));
        }

        std::string text;
        try {
            text = std::invoke(tools.at(name), this, arguments);
        } catch (const ToolError& error) {
            return tool_error(error.what());
        }
        return {{"content", json::array({{{"type", "text"}, {"text", text}}})}, {"isError", false}};
    }

    fs::path resolve(const std::string& path) {
        fs::path full_path = fs::weakly_canonical(root / path);
        auto [root_end, _] = std::mismatch(root.begin(), root.end(), full_path.begin(), full_path.end());
        if (root_end != root.end()) {
            throw ToolError(path + " is outside the shared folder");
        }
        return full_path;
    }

    std::string read_text_file(const json& arguments) {
        std::string path = arguments.at("path");
        try {
            return read_file(resolve(path));
        } catch (const std::system_error& error) {
            throw ToolError("Can't read " + path + ": " + error.code().message());
        }
    }

    std::vector<std::string> file_names() {
        std::vector<std::string> names;
        for (const auto& entry : fs::directory_iterator(root)) {
            // A link can lead outside the shared folder, so links are left out.
            if (entry.is_regular_file() && !entry.is_symlink()) {
                names.push_back(entry.path().filename().string());
            }
        }
        std::ranges::sort(names);
        return names;
    }

    std::string find_in_files(const json& arguments) {
        std::string query = arguments.at("query");
        std::vector<std::string> matches;
        for (const auto& name : file_names()) {
            std::istringstream text(read_file(root / name));
            std::string line;
            for (int number = 1; std::getline(text, line); number++) {
                if (line.contains(query)) {
                    matches.push_back(name + ":" + std::to_string(number) + ":" + line);
                }
            }
        }
        return join(matches, "\n");
    }

    std::map<std::string, std::string> resource_paths() {
        std::map<std::string, std::string> paths;
        for (const auto& name : file_names()) {
            paths["file://" + (root / name).string()] = name;
        }
        return paths;
    }

    json list_resources(const json& params) {
        json resources = json::array();
        for (const auto& [uri, name] : resource_paths()) {
            resources.push_back({{"uri", uri}, {"name", name}, {"mimeType", "text/plain"}});
        }
        return {{"resources", resources}};
    }

    json read_resource(const json& params) {
        json uri = params.value("uri", json());
        auto paths = resource_paths();
        auto path = uri.is_string() ? paths.find(uri.get<std::string>()) : paths.end();
        if (path == paths.end()) {
            throw RpcError(RESOURCE_NOT_FOUND, "Resource not found: " + uri.dump());
        }
        std::string text = read_file(root / path->second);
        return {{"contents", json::array({{{"uri", uri}, {"mimeType", "text/plain"}, {"text", text}}})}};
    }

    json list_prompts(const json& params) {
        return {{"prompts", PROMPTS}};
    }

    json get_prompt(const json& params) {
        json name = params.value("name", json());
        if (name != "summarize_file") {
            throw RpcError(INVALID_PARAMS, "Unknown prompt: " + name.dump());
        }
        json arguments = params.value("arguments", json::object());
        json path = arguments.is_object() ? arguments.value("path", json()) : json();
        if (!path.is_string()) {
            throw RpcError(INVALID_PARAMS, "Missing required argument: path");
        }
        std::string text;
        try {
            text = read_text_file({{"path", path}});
        } catch (const ToolError& error) {
            throw RpcError(INVALID_PARAMS, error.what());
        }
        std::string file = path;
        return {
            {"description", "Summarize " + file},
            {"messages",
             json::array({
                 {
                     {"role", "user"},
                     {"content", {{"type", "text"}, {"text", "Please summarize the file " + file + ":\n\n" + text}}},
                 },
             })},
        };
    }
};

int main(int argc, char* argv[]) {
    // You can use print statements as follows for debugging, they'll be visible when running tests.
    std::cerr << "Logs from your program will appear here!" << std::endl;

    if (argc < 2) {
        std::cerr << "Usage: " << argv[0] << " <shared folder>" << std::endl;
        return 1;
    }

    Server server(argv[1]);
    std::string line;
    while (std::getline(std::cin, line)) {
        if (line.find_first_not_of(" \t\r\n") != std::string::npos) {
            server.handle_line(line);
        }
    }

    return 0;
}
