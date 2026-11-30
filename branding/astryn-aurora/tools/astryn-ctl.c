/*
 * astryn-ctl.c — Astryn Linux Unified CLI & GTK3 System Control Center
 *
 * CLI:
 *   astryn-ctl status
 *   astryn-ctl doctor
 *   astryn-ctl effects <low|normal>
 * GUI:
 *   astryn-ctl
 */
#include <gtk/gtk.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/statvfs.h>
#include <sys/utsname.h>
#include <unistd.h>

static void get_mem_info(unsigned long *used_mb, unsigned long *total_mb, double *frac) {
    unsigned long total_kb = 0, avail_kb = 0;
    FILE *f = fopen("/proc/meminfo", "r");
    if (f) {
        char k[64];
        unsigned long v;
        char u[16];
        while (fscanf(f, "%63s %lu %15s", k, &v, u) >= 2) {
            if (strcmp(k, "MemTotal:") == 0) total_kb = v;
            else if (strcmp(k, "MemAvailable:") == 0) avail_kb = v;
        }
        fclose(f);
    }
    *total_mb = total_kb / 1024;
    *used_mb = (total_kb > avail_kb) ? (total_kb - avail_kb) / 1024 : 0;
    *frac = (total_kb > 0) ? (double)(total_kb - avail_kb) / (double)total_kb : 0.0;
}

static int run_cli_status(void) {
    struct utsname u;
    uname(&u);
    unsigned long used = 0, total = 0;
    double frac = 0.0;
    get_mem_info(&used, &total, &frac);
    struct statvfs st;
    unsigned long disk_free_gb = 0, disk_tot_gb = 0;
    if (statvfs("/", &st) == 0) {
        disk_tot_gb = (unsigned long)((st.f_blocks * st.f_frsize) / (1024ULL * 1024ULL * 1024ULL));
        disk_free_gb = (unsigned long)((st.f_bavail * st.f_frsize) / (1024ULL * 1024ULL * 1024ULL));
    }
    printf("Astryn Linux — Midnight Aurora\n");
    printf("Host:   %s\n", u.nodename);
    printf("Kernel: %s (%s)\n", u.release, u.machine);
    printf("Memory: %lu / %lu MiB (%d%%)\n", used, total, (int)(frac * 100.0));
    printf("Disk /: %lu GiB free / %lu GiB total\n", disk_free_gb, disk_tot_gb);
    return 0;
}

static int run_cli_doctor(void) {
    const char *checks[] = {
        "/usr/local/bin/astryn-aurora-clock",
        "/usr/local/bin/astryn-aurora-widgets",
        "/usr/local/bin/astryn-power-menu",
        "/usr/local/libexec/astryn-power-helper",
        "/usr/bin/sudo",
        "/usr/bin/which",
        "/usr/sbin/mkfs.vfat",
        "/usr/local/sbin/astryn-install",
        "/usr/share/themes/Astryn-Aurora/gtk-3.0/gtk.css",
        "/usr/share/icons/Astryn-Aurora/icon-theme.cache",
    };
    int fail = 0;
    printf("Astryn System Doctor:\n");
    for (size_t i = 0; i < sizeof(checks) / sizeof(checks[0]); i++) {
        int ok = (access(checks[i], F_OK) == 0);
        printf("  [%s] %s\n", ok ? "OK" : "MISSING", checks[i]);
        if (!ok) fail++;
    }
    return fail > 0 ? 1 : 0;
}

static void launch_async(GtkWidget *w, gpointer cmd) {
    (void)w;
    g_spawn_command_line_async((const char *)cmd, NULL);
}

static void on_fx_switch(GtkSwitch *sw, GParamSpec *pspec, gpointer d) {
    (void)pspec; (void)d;
    gboolean on = gtk_switch_get_active(sw);
    g_spawn_command_line_async(on
        ? "xfconf-query -c xfwm4 -p /general/use_compositing -s true"
        : "xfconf-query -c xfwm4 -p /general/use_compositing -s false", NULL);
}

typedef struct {
    GtkLabel *mem_lbl;
    GtkProgressBar *mem_bar;
} CtlUI;

static gboolean tick_ui(gpointer data) {
    CtlUI *ui = (CtlUI *)data;
    unsigned long used = 0, total = 0;
    double frac = 0.0;
    get_mem_info(&used, &total, &frac);
    char buf[96];
    snprintf(buf, sizeof(buf), "Memory: %lu MiB / %lu MiB (%d%%)", used, total, (int)(frac * 100.0));
    gtk_label_set_text(ui->mem_lbl, buf);
    gtk_progress_bar_set_fraction(ui->mem_bar, frac);
    return G_SOURCE_CONTINUE;
}

static int run_gui(int argc, char **argv) {
    gtk_init(&argc, &argv);

    GtkWidget *win = gtk_window_new(GTK_WINDOW_TOPLEVEL);
    gtk_window_set_title(GTK_WINDOW(win), "Astryn Control Center");
    gtk_window_set_default_size(GTK_WINDOW(win), 460, 360);
    gtk_window_set_position(GTK_WINDOW(win), GTK_WIN_POS_CENTER);
    gtk_window_set_resizable(GTK_WINDOW(win), FALSE);

    GtkCssProvider *css = gtk_css_provider_new();
    gtk_css_provider_load_from_data(css,
        "window { background-color: #080F1D; color: #EDF7FF; }\n"
        ".c-title { color: #36DDF5; font-size: 18px; font-weight: 700; }\n"
        ".c-sub { color: #2CF5B4; font-size: 11px; font-weight: 600; }\n"
        ".c-info { color: #8DA4C4; font-size: 12px; }\n"
        "progressbar trough { background-color: #10233D; min-height: 10px; border-radius: 6px; }\n"
        "progressbar progress { background-image: linear-gradient(90deg, #2CF5B4, #36DDF5, #A47CFF); border-radius: 6px; }\n"
        "button.c-btn { background-image: linear-gradient(135deg, #10233D, #0C1A30); border: 1px solid #244466; border-radius: 10px; color: #EDF7FF; padding: 9px 14px; font-weight: 600; }\n"
        "button.c-btn:hover { border-color: #36DDF5; background-image: linear-gradient(135deg, #16375C, #122847); }\n",
        -1, NULL);
    gtk_style_context_add_provider_for_screen(gdk_screen_get_default(), GTK_STYLE_PROVIDER(css), GTK_STYLE_PROVIDER_PRIORITY_APPLICATION);

    GtkWidget *vbox = gtk_box_new(GTK_ORIENTATION_VERTICAL, 12);
    gtk_widget_set_margin_top(vbox, 18);
    gtk_widget_set_margin_bottom(vbox, 18);
    gtk_widget_set_margin_start(vbox, 22);
    gtk_widget_set_margin_end(vbox, 22);
    gtk_container_add(GTK_CONTAINER(win), vbox);

    GtkWidget *title = gtk_label_new("ASTRYN CONTROL CENTER");
    GtkWidget *sub = gtk_label_new("Midnight Aurora  •  Lightweight. Secure. Elegant.");
    gtk_style_context_add_class(gtk_widget_get_style_context(title), "c-title");
    gtk_style_context_add_class(gtk_widget_get_style_context(sub), "c-sub");
    gtk_box_pack_start(GTK_BOX(vbox), title, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(vbox), sub, FALSE, FALSE, 0);

    struct utsname u;
    uname(&u);
    char sys_txt[256];
    snprintf(sys_txt, sizeof(sys_txt), "Host: %s   |   Kernel: %s (%s)", u.nodename, u.release, u.machine);
    GtkWidget *info_lbl = gtk_label_new(sys_txt);
    gtk_style_context_add_class(gtk_widget_get_style_context(info_lbl), "c-info");
    gtk_box_pack_start(GTK_BOX(vbox), info_lbl, FALSE, FALSE, 2);

    GtkWidget *mem_lbl = gtk_label_new("");
    gtk_widget_set_halign(mem_lbl, GTK_ALIGN_START);
    GtkWidget *mem_bar = gtk_progress_bar_new();
    gtk_box_pack_start(GTK_BOX(vbox), mem_lbl, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(vbox), mem_bar, FALSE, FALSE, 0);

    GtkWidget *fx_row = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 10);
    GtkWidget *fx_lbl = gtk_label_new("Aurora Compositor & Window Shadows");
    gtk_widget_set_halign(fx_lbl, GTK_ALIGN_START);
    GtkWidget *fx_sw = gtk_switch_new();
    gtk_switch_set_active(GTK_SWITCH(fx_sw), TRUE);
    g_signal_connect(fx_sw, "notify::active", G_CALLBACK(on_fx_switch), NULL);
    gtk_box_pack_start(GTK_BOX(fx_row), fx_lbl, TRUE, TRUE, 0);
    gtk_box_pack_end(GTK_BOX(fx_row), fx_sw, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(vbox), fx_row, FALSE, FALSE, 4);

    GtkWidget *grid = gtk_grid_new();
    gtk_grid_set_row_spacing(GTK_GRID(grid), 8);
    gtk_grid_set_column_spacing(GTK_GRID(grid), 8);
    gtk_grid_set_column_homogeneous(GTK_GRID(grid), TRUE);

    struct { const char *lbl; const char *cmd; int c; int r; } btns[] = {
        {"Open Terminal", "xfce4-terminal --show-borders", 0, 0},
        {"XFCE Settings", "xfce4-settings-manager", 1, 0},
        {"Power Menu",    "/usr/local/bin/astryn-power-menu", 0, 1},
        {"Install OS",    "xfce4-terminal --show-borders -e 'su -c /usr/local/sbin/astryn-install'", 1, 1},
    };
    for (size_t i = 0; i < 4; i++) {
        GtkWidget *b = gtk_button_new_with_label(btns[i].lbl);
        gtk_style_context_add_class(gtk_widget_get_style_context(b), "c-btn");
        g_signal_connect(b, "clicked", G_CALLBACK(launch_async), (gpointer)btns[i].cmd);
        gtk_grid_attach(GTK_GRID(grid), b, btns[i].c, btns[i].r, 1, 1);
    }
    gtk_box_pack_start(GTK_BOX(vbox), grid, FALSE, FALSE, 4);

    GtkWidget *cred = gtk_label_new("Creator: Nilarpan Guha Niyogi");
    gtk_style_context_add_class(gtk_widget_get_style_context(cred), "c-info");
    gtk_box_pack_end(GTK_BOX(vbox), cred, FALSE, FALSE, 0);

    CtlUI ui = { GTK_LABEL(mem_lbl), GTK_PROGRESS_BAR(mem_bar) };
    tick_ui(&ui);
    g_timeout_add_seconds(2, tick_ui, &ui);
    g_signal_connect(win, "destroy", G_CALLBACK(gtk_main_quit), NULL);
    gtk_widget_show_all(win);
    gtk_main();
    return 0;
}

int main(int argc, char **argv) {
    if (argc > 1) {
        if (strcmp(argv[1], "status") == 0) return run_cli_status();
        if (strcmp(argv[1], "doctor") == 0) return run_cli_doctor();
        if (strcmp(argv[1], "effects") == 0 && argc > 2) {
            if (strcmp(argv[2], "low") == 0) return system("xfconf-query -c xfwm4 -p /general/use_compositing -s false");
            if (strcmp(argv[2], "normal") == 0) return system("xfconf-query -c xfwm4 -p /general/use_compositing -s true");
        }
        printf("Usage: astryn-ctl [status | doctor | effects <low|normal>]\n");
        return 0;
    }
    return run_gui(argc, argv);
}
