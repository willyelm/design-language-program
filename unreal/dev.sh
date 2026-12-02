#!/bin/sh
set -eu

case "$(uname -s)" in
  Darwin)
    platform=Mac
    editor_path=Engine/Binaries/Mac/UnrealEditor.app/Contents/MacOS/UnrealEditor
    ;;
  Linux)
    platform=Linux
    editor_path=Engine/Binaries/Linux/UnrealEditor
    ;;
  *)
    printf '%s\n' 'The Unreal launcher supports macOS and Linux.' >&2
    exit 1
    ;;
esac

build_path="Engine/Build/BatchFiles/$platform/Build.sh"
if [ -z "${UE_ROOT:-}" ]; then
  for candidate in '/Users/Shared/Epic Games'/UE_5.* \
    "$HOME/Epic Games"/UE_5.* "$HOME/Unreal"/UE_5.* \
    "$HOME"/UnrealEngine "$HOME"/UnrealEngine-* /opt/UnrealEngine /opt/UnrealEngine-*; do
    if [ -x "$candidate/$editor_path" ] && [ -x "$candidate/$build_path" ]; then
      UE_ROOT="$candidate"
      break
    fi
  done
fi
if [ -z "${UE_ROOT:-}" ]; then
  printf '%s\n' 'Unreal Engine 5 was not found. Install it in a standard location or set UE_ROOT to your installation.' >&2
  exit 1
fi

editor="$UE_ROOT/$editor_path"
build="$UE_ROOT/$build_path"
if [ ! -x "$editor" ] || [ ! -x "$build" ]; then
  printf 'UnrealEditor or Build.sh was not found under %s\n' "$UE_ROOT" >&2
  exit 1
fi

project="$(cd "$(dirname "$0")" && pwd -P)/DesignPreview.uproject"
"$build" DesignPreviewEditor "$platform" Development "-Project=$project"
exec "$editor" "$project" -game -windowed -ResX=840 -ResY=460
