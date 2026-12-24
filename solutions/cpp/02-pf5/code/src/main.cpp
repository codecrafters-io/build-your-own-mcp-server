#include <iostream>
#include <string>

#include <nlohmann/json.hpp>

using json = nlohmann::json;

constexpr int METHOD_NOT_FOUND = -32601;

void send(const json& message) {
    std::cout << message.dump() << std::endl;
}

json handle(const json& request) {
    std::string method = request.at("method");
    if (method == "ping") {
        return {{"jsonrpc", "2.0"}, {"id", request.at("id")}, {"result", json::object()}};
    }
    return {
        {"jsonrpc", "2.0"},
        {"id", request.at("id")},
        {"error", {{"code", METHOD_NOT_FOUND}, {"message", "Method not found: " + method}}},
    };
}

int main(int argc, char* argv[]) {
    // You can use print statements as follows for debugging, they'll be visible when running tests.
    std::cerr << "Logs from your program will appear here!" << std::endl;

    std::string line;
    while (std::getline(std::cin, line)) {
        send(handle(json::parse(line)));
    }

    return 0;
}
