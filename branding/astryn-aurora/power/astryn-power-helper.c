/*
 * astryn-power-helper.c — Strictly scoped power-action helper for Astryn Linux.
 *
 * Security model:
 * - Verifies the calling real UID owns an ACTIVE session on local seat0
 *   by inspecting /run/systemd/seats/seat0 and /run/systemd/users/<uid>.
 * - Rejects remote/SSH-only or inactive callers.
 * - Accepts only a single hardcoded action: --poweroff | --reboot | --suspend.
 * - Executes /usr/bin/systemctl directly with a sanitized environment.
 */

#define _GNU_SOURCE
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>
#include <sys/types.h>

static int has_active_local_session(uid_t uid) {
    char user_path[128];
    snprintf(user_path, sizeof(user_path), "/run/systemd/users/%u", (unsigned int)uid);
    FILE *uf = fopen(user_path, "r");
    if (!uf) return 0;

    char line[512];
    int active = 0;
    char active_session[128] = {0};
    while (fgets(line, sizeof(line), uf)) {
        if (strncmp(line, "STATE=active", 12) == 0) {
            active = 1;
        } else if (strncmp(line, "DISPLAY=", 8) == 0) {
            size_t len = strcspn(line + 8, "\r\n");
            if (len > 0 && len < sizeof(active_session)) {
                memcpy(active_session, line + 8, len);
                active_session[len] = '\0';
            }
        }
    }
    fclose(uf);
    if (!active) return 0;

    FILE *sf = fopen("/run/systemd/seats/seat0", "r");
    if (!sf) return 0;
    int on_seat0 = 0;
    while (fgets(line, sizeof(line), sf)) {
        if (strncmp(line, "SESSIONS=", 9) == 0 || strncmp(line, "ACTIVE=", 7) == 0) {
            if (active_session[0] != '\0' && strstr(line, active_session) != NULL) {
                on_seat0 = 1;
                break;
            }
        }
    }
    fclose(sf);
    return on_seat0;
}

int main(int argc, char **argv) {
    if (argc != 2) {
        fprintf(stderr, "Usage: %s <--poweroff|--reboot|--suspend>\n", argv[0]);
        return 1;
    }

    const char *verb = NULL;
    if (strcmp(argv[1], "--poweroff") == 0) {
        verb = "poweroff";
    } else if (strcmp(argv[1], "--reboot") == 0) {
        verb = "reboot";
    } else if (strcmp(argv[1], "--suspend") == 0) {
        verb = "suspend";
    } else {
        fprintf(stderr, "Invalid action.\n");
        return 1;
    }

    uid_t ruid = getuid();
    if (ruid != 0 && !has_active_local_session(ruid)) {
        fprintf(stderr, "Access denied: an active local seat0 session is required.\n");
        return 1;
    }

    if (setgid(0) != 0 || setuid(0) != 0) {
        perror("setuid");
        return 1;
    }

    char *const clean_env[] = {"PATH=/usr/bin:/bin:/usr/sbin:/sbin", NULL};
    char *const cmd_args[] = {"/usr/bin/systemctl", (char *)verb, NULL};
    execve("/usr/bin/systemctl", cmd_args, clean_env);
    perror("execve");
    return 1;
}
