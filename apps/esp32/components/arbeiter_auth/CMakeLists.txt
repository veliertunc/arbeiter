# Builds the C++ SDK from sdk/cpp without its libcurl transport and the C API that needs it.
# The app supplies an esp_http_client transport instead; see main/account/esp_transport.cpp.
set(sdk_dir "${CMAKE_CURRENT_LIST_DIR}/../../../../sdk/cpp")

idf_component_register(
    SRCS "${sdk_dir}/src/client.cpp"
    INCLUDE_DIRS "${sdk_dir}/include"
    REQUIRES nlohmann-json
)

# Leaves out nlohmann/json's iostream support, which costs flash and is not used by the SDK.
target_compile_definitions(${COMPONENT_LIB} PUBLIC JSON_NO_IO)
