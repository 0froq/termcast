#!/bin/sh
# Build termcast from this checkout and install it into a user-local prefix.
set -eu

usage() {
  cat <<'EOF'
Usage: scripts/install.sh [options]

Build termcast from this checkout and install it locally.

Options:
  --prefix DIR    Install under DIR (default: $HOME/.local)
  --bin-dir DIR   Put the termcast binary in DIR (default: <prefix>/bin)
  --no-shell      Skip installing or removing the shell integration
  --uninstall     Remove the installed binary and shell integration
  -h, --help      Show this help

Environment:
  PREFIX, BINDIR, GO

The default install runs `termcast shell install`, which writes the managed
shell integration snippet for your current shell (zsh, bash or fish) and adds a
managed block to its startup file. Existing file content is preserved. Re-run
this script to update the binary and snippet.
EOF
}

die() {
  printf 'install.sh: %s\n' "$*" >&2
  exit 1
}

PREFIX=${PREFIX:-}
BINDIR=${BINDIR:-}
GO=${GO:-go}
NO_SHELL=0
UNINSTALL=0

while [ "$#" -gt 0 ]; do
  case "$1" in
    --prefix)
      [ "$#" -ge 2 ] && [ -n "$2" ] || die "--prefix requires a directory"
      PREFIX=$2
      shift 2
      ;;
    --prefix=*)
      PREFIX=${1#*=}
      [ -n "$PREFIX" ] || die "--prefix requires a directory"
      shift
      ;;
    --bin-dir)
      [ "$#" -ge 2 ] && [ -n "$2" ] || die "--bin-dir requires a directory"
      BINDIR=$2
      shift 2
      ;;
    --bin-dir=*)
      BINDIR=${1#*=}
      [ -n "$BINDIR" ] || die "--bin-dir requires a directory"
      shift
      ;;
    --no-shell)
      NO_SHELL=1
      shift
      ;;
    --uninstall)
      UNINSTALL=1
      shift
      ;;
    -h|--help)
      usage
      exit 0
      ;;
    *)
      printf 'install.sh: unknown option: %s\n\n' "$1" >&2
      usage >&2
      exit 2
      ;;
  esac
done

if [ -n "$PREFIX" ] && [ "${PREFIX#/}" = "$PREFIX" ]; then
  PREFIX=$PWD/$PREFIX
fi
if [ -n "$BINDIR" ] && [ "${BINDIR#/}" = "$BINDIR" ]; then
  BINDIR=$PWD/$BINDIR
fi

if [ -z "$BINDIR" ]; then
  if [ -z "$PREFIX" ]; then
    [ -n "${HOME:-}" ] || die "HOME is not set; pass --prefix or --bin-dir"
    PREFIX=$HOME/.local
  fi
  BINDIR=$PREFIX/bin
fi
BINDIR=${BINDIR%/}
[ -n "$BINDIR" ] || BINDIR=/
BINARY=$BINDIR/termcast

shell_integration_present() {
  [ -n "${HOME:-}" ] || return 1
  if [ -e "$HOME/.config/termcast/shell.zsh" ]; then
    return 0
  fi
  [ -f "$HOME/.zshrc" ] && grep -Fq '# >>> termcast shell integration >>>' "$HOME/.zshrc"
}

if [ "$UNINSTALL" -eq 1 ]; then
  shell_removed=0
  if [ "$NO_SHELL" -eq 0 ]; then
    if [ -x "$BINARY" ]; then
      "$BINARY" shell uninstall || die "failed to remove zsh shell integration"
      shell_removed=1
    elif shell_integration_present; then
      die "termcast binary not found at $BINARY, but zsh shell integration is still installed; restore the binary or remove the managed block and $HOME/.config/termcast/shell.zsh manually"
    fi
  fi

  if [ -e "$BINARY" ] || [ -L "$BINARY" ]; then
    rm -f "$BINARY" || die "cannot remove $BINARY"
    printf 'Removed %s\n' "$BINARY"
  else
    printf 'No binary found at %s\n' "$BINARY"
  fi
  if [ "$NO_SHELL" -eq 1 ]; then
    printf 'Left zsh shell integration unchanged (--no-shell)\n'
  elif [ "$shell_removed" -eq 1 ]; then
    printf 'Removed zsh shell integration\n'
  else
    printf 'zsh shell integration not installed (nothing to remove)\n'
  fi
  printf 'Config and data files were left unchanged.\n'
  exit 0
fi

if ! command -v "$GO" >/dev/null 2>&1; then
  die "$GO not found in PATH; install Go 1.26 or newer"
fi

SCRIPT_DIR=$(CDPATH= cd "$(dirname "$0")" && pwd)
REPO_ROOT=$(CDPATH= cd "$SCRIPT_DIR/.." && pwd)

tmpdir=$(mktemp -d "${TMPDIR:-/tmp}/termcast-install.XXXXXX") || die "cannot create temporary directory"
staged=''
cleanup() {
  if [ -n "$staged" ]; then
    rm -f "$staged"
  fi
  rm -rf "$tmpdir"
}
trap cleanup EXIT HUP INT TERM

printf 'Building termcast from %s\n' "$REPO_ROOT"
( cd "$REPO_ROOT" && "$GO" build -trimpath -o "$tmpdir/termcast" ./cmd/termcast ) ||
  die "go build failed"

if ! mkdir -p "$BINDIR"; then
  die "cannot create $BINDIR"
fi
[ -d "$BINARY" ] && die "$BINARY is a directory"
[ -w "$BINDIR" ] || die "$BINDIR is not writable; choose another --prefix or --bin-dir"

staged=$BINDIR/.termcast.install.$$
install -m 0755 "$tmpdir/termcast" "$staged" || die "cannot copy binary into $BINDIR"
mv -f "$staged" "$BINARY" || die "cannot replace $BINARY"
staged=''
printf 'Installed %s\n' "$BINARY"

if [ "$NO_SHELL" -eq 1 ]; then
  printf 'Skipped zsh shell integration (--no-shell)\n'
else
  if ! "$BINARY" shell install; then
    printf 'install.sh: binary installed, but zsh shell integration failed.\n' >&2
    printf 'Re-run with --no-shell, or run "%s shell install" from a zsh environment.\n' "$BINARY" >&2
    exit 1
  fi
fi

case ":${PATH:-}:" in
  *":$BINDIR:"*) ;;
  *) printf 'Note: %s is not on PATH. Add it to your shell profile to run termcast directly.\n' "$BINDIR" ;;
esac
printf 'Update: run scripts/install.sh again (or make install).\n'
printf 'Uninstall: scripts/install.sh --uninstall\n'
