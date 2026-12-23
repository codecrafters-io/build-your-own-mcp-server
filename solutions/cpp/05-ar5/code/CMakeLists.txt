cmake_minimum_required(VERSION 3.13)

project(codecrafters-mcp-server)

set(CMAKE_CXX_STANDARD 23) # Enable the C++23 standard

file(GLOB_RECURSE SOURCE_FILES src/*.cpp src/*.hpp)

add_executable(mcp-server ${SOURCE_FILES})

find_package(nlohmann_json CONFIG REQUIRED)
target_link_libraries(mcp-server PRIVATE nlohmann_json::nlohmann_json)
