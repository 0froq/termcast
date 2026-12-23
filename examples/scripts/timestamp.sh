#!/bin/sh
# @termcast.title Timestamp
# @termcast.description Copy the current date and time
# @termcast.mode inline
# @termcast.icon 🕒
# @termcast.argument1 { "type": "text", "placeholder": "strftime format (default: %Y-%m-%d %H:%M)" }
set -eu

format=${1:-%Y-%m-%d %H:%M}
date "+$format"
