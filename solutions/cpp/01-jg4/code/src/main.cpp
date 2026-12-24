#include <iostream>
#include <string>

#include <nlohmann/json.hpp>

int main(int argc, char* argv[]) {
    std::string line;
    while (std::getline(std::cin, line)) {
        auto request = nlohmann::json::parse(line);
        nlohmann::json response = {
            {"jsonrpc", "2.0"},
            {"id", request["id"]},
            {"result", nlohmann::json::object()},
        };
        std::cout << response.dump() << std::endl;
    }

    return 0;
}
