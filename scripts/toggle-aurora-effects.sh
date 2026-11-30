#!/usr/bin/env bash
# Toggle XFCE compositor effects for weaker hardware (--low) or full Aurora visuals (--normal).

set -euo pipefail

MODE="${1:---normal}"

if ! command -v xfconf-query >/dev/null 2>&1; then
    echo "xfconf-query not found. Run inside an XFCE session." >&2
    exit 1
fi

case "$MODE" in
    --low)
        xfconf-query -c xfwm4 -p /general/use_compositing -s false || true
        xfconf-query -c xfwm4 -p /general/show_frame_shadow -s false || true
        xfconf-query -c xfwm4 -p /general/inactive_opacity -s 100 || true
        echo "Aurora low-effects mode enabled (compositing disabled)."
        ;;
    --normal)
        xfconf-query -c xfwm4 -p /general/use_compositing -s true || true
        xfconf-query -c xfwm4 -p /general/show_frame_shadow -s true || true
        xfconf-query -c xfwm4 -p /general/inactive_opacity -s 96 || true
        echo "Aurora normal-effects mode enabled (compositing and shadows enabled)."
        ;;
    *)
        echo "Usage: $(basename "$0") [--low | --normal]" >&2
        exit 1
        ;;
esac
