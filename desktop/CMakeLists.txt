cmake_minimum_required(VERSION 3.16)
project(design_desktop LANGUAGES CXX)

find_package(Qt6 6.5 REQUIRED COMPONENTS Quick QuickControls2)
qt_standard_project_setup(REQUIRES 6.5)

qt_add_executable(instruments main.cpp)
qt_add_qml_module(instruments
    URI Design.Preview
    QML_FILES Main.qml
)

target_compile_features(instruments PRIVATE cxx_std_17)
target_include_directories(instruments PRIVATE "${CMAKE_CURRENT_BINARY_DIR}")
target_link_libraries(instruments PRIVATE Qt6::Quick Qt6::QuickControls2)
