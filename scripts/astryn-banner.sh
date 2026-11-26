#!/usr/bin/env bash
# Custom terminal banner for Astryn Linux — Midnight Edition.
# Uses Bash and standard system commands; no extra package is required.
set -eu

CYAN=$'\033[1;36m'
BOLD=$'\033[1m'
DIM=$'\033[2m'
RESET=$'\033[0m'

if [[ -r /etc/os-release ]]; then
    # shellcheck disable=SC1091
    . /etc/os-release
fi

OS_NAME=${PRETTY_NAME:-Astryn Linux}
KERNEL=$(uname -r)
ARCH=$(uname -m)
SHELL_NAME=${SHELL:-/bin/bash}
SHELL_NAME=${SHELL_NAME##*/}

logo=(
    '              .     *'
    '             / \'
    '            /___\'
    '           /|   |\'
    '          /_|___|_\'
    '            /___\'
    '           ASTRYN'
    '      MIDNIGHT EDITION'
    ''
    '  Lightweight. Secure. Elegant.'
)

info=(
    "${BOLD}ASTRYN LINUX${RESET}"
    "OS:       ${OS_NAME}"
    "Kernel:   ${KERNEL}"
    "Arch:     ${ARCH}"
    'Desktop:  XFCE 4.20'
    'Init:     systemd'
    "Shell:    ${SHELL_NAME}"
    ''
    "${DIM}Built with LFS / BLFS${RESET}"
    'Creator:  Nilarpan Guha Niyogi'
)

printf '\n'
for i in "${!logo[@]}"; do
    printf '%b%-36s%b  %s\n' "$CYAN" "${logo[$i]}" "$RESET" "${info[$i]:-}"
done
printf '\n'
