/*
 * astryn-aurora-widgets.c — macOS-style Home Screen System Widgets (GTK3)
 */
#include <gtk/gtk.h>
#include <stdio.h>
#include <string.h>
#include <sys/utsname.h>
#include <unistd.h>

typedef struct {
    GtkLabel *mem_lbl;
    GtkProgressBar *mem_bar;
    GtkLabel *sys_lbl;
} HomeWidgets;

static gboolean refresh_widgets(gpointer data) {
    HomeWidgets *hw = (HomeWidgets *)data;

    unsigned long total_kb = 0, avail_kb = 0;
    FILE *mf = fopen("/proc/meminfo", "r");
    if (mf) {
        char key[64];
        unsigned long val;
        char unit[16];
        while (fscanf(mf, "%63s %lu %15s", key, &val, unit) >= 2) {
            if (strcmp(key, "MemTotal:") == 0) total_kb = val;
            else if (strcmp(key, "MemAvailable:") == 0) avail_kb = val;
        }
        fclose(mf);
    }
    unsigned long used_mb = (total_kb > avail_kb) ? (total_kb - avail_kb) / 1024 : 0;
    unsigned long total_mb = total_kb / 1024;
    double frac = (total_kb > 0) ? (double)(total_kb - avail_kb) / (double)total_kb : 0.0;

    char mem_buf[96];
    snprintf(mem_buf, sizeof(mem_buf), "Memory  %lu / %lu MiB (%d%%)", used_mb, total_mb, (int)(frac * 100.0));
    gtk_label_set_text(hw->mem_lbl, mem_buf);
    gtk_progress_bar_set_fraction(hw->mem_bar, frac);

    double up_sec = 0;
    FILE *uf = fopen("/proc/uptime", "r");
    if (uf) {
        if (fscanf(uf, "%lf", &up_sec) != 1) up_sec = 0;
        fclose(uf);
    }
    long secs = (long)up_sec;
    long hrs = secs / 3600;
    long mins = (secs % 3600) / 60;

    long cpus = sysconf(_SC_NPROCESSORS_ONLN);
    struct utsname uts;
    uname(&uts);

    char sys_buf[256];
    snprintf(sys_buf, sizeof(sys_buf),
             "Kernel: %s (%s)\nCPUs: %ld online  •  Uptime: %ldh %ldm",
             uts.release, uts.machine, cpus, hrs, mins);
    gtk_label_set_text(hw->sys_lbl, sys_buf);
    return G_SOURCE_CONTINUE;
}

static void launch_cmd(GtkWidget *w, gpointer cmd) {
    (void)w;
    g_spawn_command_line_async((const char *)cmd, NULL);
}

static void position_widgets(GtkWindow *win) {
    GdkDisplay *disp = gdk_display_get_default();
    GdkMonitor *mon = disp ? gdk_display_get_primary_monitor(disp) : NULL;
    if (!mon && disp) mon = gdk_display_get_monitor(disp, 0);
    if (!mon) return;

    GdkRectangle geom;
    gdk_monitor_get_geometry(mon, &geom);
    gtk_window_move(win, geom.x + geom.width - 330, geom.y + 68);
}

int main(int argc, char **argv) {
    gtk_init(&argc, &argv);

    GtkWidget *win = gtk_window_new(GTK_WINDOW_TOPLEVEL);
    gtk_window_set_title(GTK_WINDOW(win), "Astryn Home Widgets");
    gtk_window_set_default_size(GTK_WINDOW(win), 296, 210);
    gtk_window_set_decorated(GTK_WINDOW(win), FALSE);
    gtk_window_set_skip_taskbar_hint(GTK_WINDOW(win), TRUE);
    gtk_window_set_skip_pager_hint(GTK_WINDOW(win), TRUE);
    gtk_window_set_keep_below(GTK_WINDOW(win), TRUE);
    gtk_window_set_accept_focus(GTK_WINDOW(win), FALSE);
    gtk_window_set_focus_on_map(GTK_WINDOW(win), FALSE);
    gtk_window_set_type_hint(GTK_WINDOW(win), GDK_WINDOW_TYPE_HINT_DESKTOP);
    gtk_widget_set_app_paintable(win, TRUE);

    GdkScreen *screen = gtk_widget_get_screen(win);
    GdkVisual *visual = gdk_screen_get_rgba_visual(screen);
    if (visual) gtk_widget_set_visual(win, visual);

    GtkCssProvider *css = gtk_css_provider_new();
    gtk_css_provider_load_from_data(css,
        "window { background-color: rgba(0,0,0,0); }\n"
        ".w-card { background-color: rgba(8,15,29,0.55); border: 1px solid rgba(54,221,245,0.28); border-radius: 18px; padding: 14px 16px; }\n"
        ".w-hdr { color: #36DDF5; font-size: 12px; font-weight: 700; }\n"
        ".w-val { color: #EDF7FF; font-size: 12px; font-weight: 600; }\n"
        ".w-sub { color: #8DA4C4; font-size: 11px; }\n"
        ".w-credit { color: #2CF5B4; font-size: 10px; font-weight: 600; }\n"
        "progressbar trough { background-color: rgba(16,35,61,0.85); min-height: 8px; border-radius: 5px; }\n"
        "progressbar progress { background-image: linear-gradient(90deg, #2CF5B4, #36DDF5, #A47CFF); border-radius: 5px; }\n"
        "button.w-btn { background-color: rgba(16,35,61,0.80); border: 1px solid rgba(54,221,245,0.28); border-radius: 9px; color: #EDF7FF; padding: 5px 10px; font-size: 11px; font-weight: 600; }\n"
        "button.w-btn:hover { border-color: #2CF5B4; background-color: rgba(22,56,92,0.92); }\n",
        -1, NULL);
    gtk_style_context_add_provider_for_screen(screen, GTK_STYLE_PROVIDER(css), GTK_STYLE_PROVIDER_PRIORITY_APPLICATION);

    GtkWidget *card = gtk_box_new(GTK_ORIENTATION_VERTICAL, 8);
    gtk_style_context_add_class(gtk_widget_get_style_context(card), "w-card");
    gtk_container_add(GTK_CONTAINER(win), card);

    GtkWidget *hdr = gtk_label_new("SYSTEM MONITOR");
    gtk_widget_set_halign(hdr, GTK_ALIGN_START);
    gtk_style_context_add_class(gtk_widget_get_style_context(hdr), "w-hdr");
    gtk_box_pack_start(GTK_BOX(card), hdr, FALSE, FALSE, 0);

    GtkWidget *mem_lbl = gtk_label_new("");
    gtk_widget_set_halign(mem_lbl, GTK_ALIGN_START);
    gtk_style_context_add_class(gtk_widget_get_style_context(mem_lbl), "w-val");
    GtkWidget *mem_bar = gtk_progress_bar_new();
    gtk_box_pack_start(GTK_BOX(card), mem_lbl, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(card), mem_bar, FALSE, FALSE, 0);

    GtkWidget *sys_lbl = gtk_label_new("");
    gtk_widget_set_halign(sys_lbl, GTK_ALIGN_START);
    gtk_style_context_add_class(gtk_widget_get_style_context(sys_lbl), "w-sub");
    gtk_box_pack_start(GTK_BOX(card), sys_lbl, FALSE, FALSE, 2);

    GtkWidget *row = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 6);
    GtkWidget *b_term = gtk_button_new_with_label("Terminal");
    GtkWidget *b_files = gtk_button_new_with_label("Files");
    GtkWidget *b_pwr = gtk_button_new_with_label("Power");
    gtk_style_context_add_class(gtk_widget_get_style_context(b_term), "w-btn");
    gtk_style_context_add_class(gtk_widget_get_style_context(b_files), "w-btn");
    gtk_style_context_add_class(gtk_widget_get_style_context(b_pwr), "w-btn");
    g_signal_connect(b_term,  "clicked", G_CALLBACK(launch_cmd), (gpointer)"xfce4-terminal --show-borders");
    g_signal_connect(b_files, "clicked", G_CALLBACK(launch_cmd), (gpointer)"thunar");
    g_signal_connect(b_pwr,   "clicked", G_CALLBACK(launch_cmd), (gpointer)"/usr/local/bin/astryn-power-menu");
    gtk_box_pack_start(GTK_BOX(row), b_term,  TRUE, TRUE, 0);
    gtk_box_pack_start(GTK_BOX(row), b_files, TRUE, TRUE, 0);
    gtk_box_pack_start(GTK_BOX(row), b_pwr,   TRUE, TRUE, 0);
    gtk_box_pack_start(GTK_BOX(card), row, FALSE, FALSE, 2);

    GtkWidget *cred = gtk_label_new("Astryn Linux  •  Nilarpan Guha Niyogi");
    gtk_widget_set_halign(cred, GTK_ALIGN_START);
    gtk_style_context_add_class(gtk_widget_get_style_context(cred), "w-credit");
    gtk_box_pack_start(GTK_BOX(card), cred, FALSE, FALSE, 0);

    HomeWidgets hw = { GTK_LABEL(mem_lbl), GTK_PROGRESS_BAR(mem_bar), GTK_LABEL(sys_lbl) };
    refresh_widgets(&hw);

    gtk_widget_show_all(win);
    position_widgets(GTK_WINDOW(win));
    g_timeout_add_seconds(2, refresh_widgets, &hw);
    g_signal_connect(win, "destroy", G_CALLBACK(gtk_main_quit), NULL);

    gtk_main();
    return 0;
}
