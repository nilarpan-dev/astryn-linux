/*
 * astryn-sudo.c — Lightweight PAM-authenticated sudo for Astryn Linux.
 *
 * Security model:
 * - Requires caller to be root OR a member of group 'wheel' or 'empower'.
 * - Authenticates caller's password via Linux-PAM (/etc/pam.d/system-auth or sudo).
 * - Supports: sudo <cmd> [args...], sudo -s, sudo -i, sudo -v.
 */

#define _GNU_SOURCE
#include <grp.h>
#include <pwd.h>
#include <security/pam_appl.h>
#include <security/pam_misc.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>

static int user_in_group(const char *username, gid_t primary_gid, const char *group_name) {
    struct group *gr = getgrnam(group_name);
    if (!gr) return 0;
    if (primary_gid == gr->gr_gid) return 1;
    for (char **m = gr->gr_mem; m && *m; m++) {
        if (strcmp(*m, username) == 0) return 1;
    }
    return 0;
}

static int authenticate_pam(const char *username) {
    struct pam_conv conv = { misc_conv, NULL };
    pam_handle_t *pamh = NULL;
    int ret = pam_start("sudo", username, &conv, &pamh);
    if (ret != PAM_SUCCESS) {
        fprintf(stderr, "sudo: pam_start failed: %s\n", pam_strerror(pamh, ret));
        return 0;
    }
    ret = pam_authenticate(pamh, 0);
    if (ret == PAM_SUCCESS) {
        ret = pam_acct_mgmt(pamh, 0);
    }
    if (ret != PAM_SUCCESS) {
        fprintf(stderr, "sudo: authentication failure\n");
    }
    pam_end(pamh, ret);
    return ret == PAM_SUCCESS;
}

int main(int argc, char **argv) {
    if (argc < 2) {
        fprintf(stderr, "usage: sudo [-s | -i | -v] <command> [args...]\n");
        return 1;
    }

    uid_t ruid = getuid();
    struct passwd *pw = getpwuid(ruid);
    if (!pw) {
        fprintf(stderr, "sudo: unknown uid %u\n", (unsigned int)ruid);
        return 1;
    }

    if (ruid != 0) {
        if (!user_in_group(pw->pw_name, pw->pw_gid, "wheel") &&
            !user_in_group(pw->pw_name, pw->pw_gid, "empower")) {
            fprintf(stderr, "sudo: %s is not in the wheel/empower group.\n", pw->pw_name);
            return 1;
        }
        if (!authenticate_pam(pw->pw_name)) {
            return 1;
        }
    }

    int login_shell = 0;
    int shell_mode = 0;
    int cmd_idx = 1;

    if (strcmp(argv[1], "-v") == 0) {
        return 0;
    } else if (strcmp(argv[1], "-i") == 0) {
        login_shell = 1;
        shell_mode = 1;
        cmd_idx = 2;
    } else if (strcmp(argv[1], "-s") == 0) {
        shell_mode = 1;
        cmd_idx = 2;
    } else if (strcmp(argv[1], "-h") == 0 || strcmp(argv[1], "--help") == 0) {
        printf("usage: sudo [-s | -i | -v] <command> [args...]\n");
        return 0;
    }

    if (!shell_mode && cmd_idx >= argc) {
        fprintf(stderr, "usage: sudo <command> [args...]\n");
        return 1;
    }

    if (setgid(0) != 0 || setuid(0) != 0) {
        perror("sudo: setuid");
        return 1;
    }

    setenv("PATH", "/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin", 1);
    setenv("USER", "root", 1);
    setenv("LOGNAME", "root", 1);
    if (login_shell) {
        setenv("HOME", "/root", 1);
        if (chdir("/root") != 0) { /* ignore */ }
    }

    if (shell_mode) {
        const char *sh = getenv("SHELL");
        if (!sh || !*sh) sh = "/bin/bash";
        if (login_shell) {
            char *args[] = { "-bash", NULL };
            execv(sh, args);
        } else {
            char *args[] = { (char *)sh, NULL };
            execv(sh, args);
        }
        perror("sudo: execv");
        return 1;
    }

    execvp(argv[cmd_idx], &argv[cmd_idx]);
    perror("sudo");
    return 1;
}
