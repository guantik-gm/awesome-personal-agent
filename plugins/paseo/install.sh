#!/bin/sh
# Link paseo-apa and paseo-apa-usage from <dir> (default: the directory of this script) into the bin directory
# (default ~/.local/bin), printing each link it sets. The Paseo declaration names <bin>/paseo-apa by absolute path.
# Usage: install.sh [--if-linked] [<dir>]
#   --if-linked  only re-point the links this host already has; with none, do nothing. deploy/launchd/update.sh
#                uses this, so a host that does not use these wrappers (or runs them from elsewhere) is left untouched.
# Takes effect for the next run: no process to restart.
set -eu

if_linked=
if [ "${1:-}" = --if-linked ]; then
	if_linked=1
	shift
fi
src=$(cd "${1:-$(dirname "$0")}" && pwd -P)
bin=${PASEO_APA_BIN_DIR:-$HOME/.local/bin}
[ -n "$if_linked" ] || mkdir -p "$bin"
for name in paseo-apa paseo-apa-usage; do
	link=$bin/$name
	if [ -n "$if_linked" ] && [ ! -L "$link" ]; then
		continue
	fi
	ln -sfn "$src/$name" "$link"
	echo "$link"
done
