#!/bin/sh
set -eu

set --
cache=qt/.build/CMakeCache.txt
if [ -f "$cache" ]; then
  source=$(sed -n 's/^CMAKE_HOME_DIRECTORY:INTERNAL=//p' "$cache")
  build=$(sed -n 's/^CMAKE_CACHEFILE_DIR:INTERNAL=//p' "$cache")
  if ! [ "$source" -ef qt ] || ! [ "$build" -ef qt/.build ]; then
    echo "Refreshing CMake cache after workspace move"
    set -- --fresh
  fi
fi

if [ "$(uname -s)" = Darwin ]; then
  sdk=${SDKROOT:-$(xcrun --sdk macosx --show-sdk-path)}
  set -- "$@" "-DCMAKE_OSX_SYSROOT=$sdk"
fi

cmake "$@" -S qt -B qt/.build
cmake --build qt/.build
