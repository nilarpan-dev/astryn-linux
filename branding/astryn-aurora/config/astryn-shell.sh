# Astryn Linux — Midnight Aurora Shell Prompt & Startup Banner
# Sourced by interactive bash sessions via /etc/profile.d/astryn-aurora.sh

case "$-" in
    *i*) ;;
    *) return 0 2>/dev/null || exit 0 ;;
esac

__astryn_banner() {
    local c_reset=$'\033[0m'
    local c_cyan=$'\033[38;2;54;221;245m'
    local c_teal=$'\033[38;2;44;245;180m'
    local c_blue=$'\033[38;2;38;125;255m'
    local c_violet=$'\033[38;2;164;124;255m'
    local c_white=$'\033[1;38;2;237;247;255m'
    local c_muted=$'\033[38;2;141;164;196m'

    local os_name="Astryn Linux — Midnight Edition"
    if [[ -r /etc/os-release ]]; then
        local k v
        while IFS='=' read -r k v; do
            if [[ "$k" == "PRETTY_NAME" ]]; then
                v="${v%\"}"; v="${v#\"}"
                os_name="$v"
                break
            fi
        done < /etc/os-release
    fi

    local kernel arch shell_name mem_total="unknown" cpu_cores="1"
    kernel="$(uname -r)"
    arch="$(uname -m)"
    shell_name="${SHELL##*/}"

    if [[ -r /proc/meminfo ]]; then
        local m_kb
        while read -r k v _; do
            if [[ "$k" == "MemTotal:" ]]; then
                m_kb="$v"
                mem_total="$(( (m_kb + 524288) / 1048576 )) GiB"
                break
            fi
        done < /proc/meminfo
    fi

    if [[ -r /proc/cpuinfo ]]; then
        local n=0
        while read -r k _; do
            [[ "$k" == "processor" ]] && n=$((n + 1))
        done < /proc/cpuinfo
        [[ "$n" -gt 0 ]] && cpu_cores="$n"
    fi

    local logo=(
        "${c_cyan}         .   *   .        ${c_reset}"
        "${c_cyan}            / \\           ${c_reset}"
        "${c_teal}           /   \\          ${c_reset}"
        "${c_teal}          / /^\ \\         ${c_reset}"
        "${c_blue}         / /___\\ \\        ${c_reset}"
        "${c_blue}        /________ \\       ${c_reset}"
        "${c_violet}       /_/       \\_\\      ${c_reset}"
        "${c_white}      A S T R Y N         ${c_reset}"
        "${c_muted}    MIDNIGHT AURORA       ${c_reset}"
    )

    local info=(
        "${c_white}ASTRYN LINUX${c_reset} ${c_teal}— Midnight Edition${c_reset}"
        "${c_cyan}OS:${c_reset}       ${os_name}"
        "${c_cyan}Kernel:${c_reset}   ${kernel} (${arch})"
        "${c_cyan}CPU:${c_reset}      ${cpu_cores} vCPU(s) | ${mem_total} RAM"
        "${c_cyan}Desktop:${c_reset}  XFCE 4.20 (Astryn-Aurora)"
        "${c_cyan}Init:${c_reset}     systemd | Shell: ${shell_name}"
        "${c_violet}Tagline:${c_reset}  Lightweight. Secure. Elegant."
        "${c_teal}Creator:${c_reset}  ${c_white}Nilarpan Guha Niyogi${c_reset}"
        ""
    )

    printf '\n'
    local i
    for i in "${!logo[@]}"; do
        printf '  %s  %s\n' "${logo[$i]}" "${info[$i]:-}"
    done
    printf '\n'
}

if [[ -z "${ASTRYN_BANNER_SHOWN:-}" && -t 1 ]]; then
    export ASTRYN_BANNER_SHOWN=1
    __astryn_banner
fi

__astryn_prompt() {
    local rc=$?
    local c_reset='\[\033[0m\]'
    local c_cyan='\[\033[38;2;54;221;245m\]'
    local c_teal='\[\033[38;2;44;245;180m\]'
    local c_violet='\[\033[38;2;164;124;255m\]'
    local c_muted='\[\033[38;2;141;164;196m\]'
    local c_err='\[\033[38;2;255;107;157m\]'

    local user_col="$c_teal"
    local sym='$'
    if [[ "$EUID" -eq 0 ]]; then
        user_col="$c_err"
        sym='#'
    fi

    local status_str=""
    if [[ "$rc" -ne 0 ]]; then
        status_str=" ${c_err}[${rc}]${c_reset}"
    fi

    PS1="\n${user_col}\u${c_reset} ${c_muted}@${c_reset} ${c_cyan}\H${c_reset}${status_str}\n${c_violet}\w${c_reset}\n${c_teal}${sym}${c_reset} "
}

PROMPT_COMMAND="__astryn_prompt"
