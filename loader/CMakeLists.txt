cmake_minimum_required(VERSION 3.20)
project(eaf_loader C)

add_library(powrprof SHARED powrprof_proxy.c)
set_target_properties(powrprof PROPERTIES OUTPUT_NAME powrprof PREFIX "")
target_compile_definitions(powrprof PRIVATE WIN32_LEAN_AND_MEAN NOMINMAX)

# Static CRT: the loader must not depend on a VC++ redist being in the (Proton) prefix.
if(MSVC)
    set_property(TARGET powrprof PROPERTY MSVC_RUNTIME_LIBRARY "MultiThreaded$<$<CONFIG:Debug>:Debug>")
    target_link_options(powrprof PRIVATE "/DEF:${CMAKE_CURRENT_SOURCE_DIR}/powrprof.def")
else()
    target_sources(powrprof PRIVATE powrprof.def)
    target_link_options(powrprof PRIVATE -static)
endif()

set(EAF_REPO_ROOT "${CMAKE_CURRENT_SOURCE_DIR}/..")

add_custom_command(TARGET powrprof POST_BUILD
    COMMAND ${CMAKE_COMMAND} -E copy_if_different
        $<TARGET_FILE:powrprof>
        "${EAF_REPO_ROOT}/dist/powrprof.dll")
