#!/bin/sh
set -eu

set --
cache=desktop/.build/CMakeCache.txt
if [ -f "$cache" ]; then
  source=$(sed -n 's/^CMAKE_HOME_DIRECTORY:INTERNAL=//p' "$cache")
  build=$(sed -n 's/^CMAKE_CACHEFILE_DIR:INTERNAL=//p' "$cache")
  if ! [ "$source" -ef desktop ] || ! [ "$build" -ef desktop/.build ]; then
    echo "Refreshing CMake cache after workspace move"
    set -- --fresh
  fi
fi

if [ "$(uname -s)" = Darwin ]; then
  sdk=${SDKROOT:-$(xcrun --sdk macosx --show-sdk-path)}
  set -- "$@" "-DCMAKE_OSX_SYSROOT=$sdk"
fi

cmake "$@" -S desktop -B desktop/.build
cmake --build desktop/.build
