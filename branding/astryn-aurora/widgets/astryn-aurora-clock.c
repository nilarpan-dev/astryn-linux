/*
 * astryn-aurora-clock.c — macOS-style Transparent Desktop Digital Clock (GTK3)
 */
#include <gtk/gtk.h>
#include <time.h>

typedef struct {
    GtkLabel *date_lbl;
    GtkLabel *time_lbl;
} ClockWidgets;

static gboolean update_clock(gpointer data) {
    ClockWidgets *cw = (ClockWidgets *)data;
    time_t now = time(NULL);
    struct tm *tm_now = localtime(&now);
    if (!tm_now) return G_SOURCE_CONTINUE;

    char date_buf[64];
    char time_buf[32];
    strftime(date_buf, sizeof(date_buf), "%A, %B %d", tm_now);
    strftime(time_buf, sizeof(time_buf), "%H:%M", tm_now);

    gtk_label_set_text(cw->date_lbl, date_buf);
    gtk_label_set_text(cw->time_lbl, time_buf);
    return G_SOURCE_CONTINUE;
}

static void position_clock(GtkWindow *win) {
    GdkDisplay *disp = gdk_display_get_default();
    GdkMonitor *mon = disp ? gdk_display_get_primary_monitor(disp) : NULL;
    if (!mon && disp) mon = gdk_display_get_monitor(disp, 0);
    if (!mon) return;

    GdkRectangle geom;
    gdk_monitor_get_geometry(mon, &geom);
    GtkAllocation alloc;
    gtk_widget_get_allocation(GTK_WIDGET(win), &alloc);
    int w = alloc.width > 320 ? alloc.width : 360;
    gtk_window_move(win, geom.x + (geom.width - w) / 2, geom.y + 68);
}

int main(int argc, char **argv) {
    gtk_init(&argc, &argv);

    GtkWidget *win = gtk_window_new(GTK_WINDOW_TOPLEVEL);
    gtk_window_set_title(GTK_WINDOW(win), "Astryn Desktop Clock");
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
        ".clock-card { background-color: rgba(8,15,29,0.34); border: 1px solid rgba(54,221,245,0.22); border-radius: 22px; padding: 14px 36px; }\n"
        ".clock-date { color: rgba(215,238,255,0.92); font-family: 'DejaVu Sans'; font-size: 16px; font-weight: 600; }\n"
        ".clock-time { color: rgba(237,247,255,0.96); font-family: 'DejaVu Sans'; font-size: 66px; font-weight: 700; }\n"
        ".clock-sub  { color: rgba(44,245,180,0.88); font-family: 'DejaVu Sans'; font-size: 11px; font-weight: 700; }\n",
        -1, NULL);
    gtk_style_context_add_provider_for_screen(screen, GTK_STYLE_PROVIDER(css), GTK_STYLE_PROVIDER_PRIORITY_APPLICATION);

    GtkWidget *card = gtk_box_new(GTK_ORIENTATION_VERTICAL, 2);
    gtk_style_context_add_class(gtk_widget_get_style_context(card), "clock-card");
    gtk_container_add(GTK_CONTAINER(win), card);

    GtkWidget *date_lbl = gtk_label_new("");
    GtkWidget *time_lbl = gtk_label_new("");
    GtkWidget *sub_lbl  = gtk_label_new("ASTRYN  MIDNIGHT  AURORA");

    gtk_style_context_add_class(gtk_widget_get_style_context(date_lbl), "clock-date");
    gtk_style_context_add_class(gtk_widget_get_style_context(time_lbl), "clock-time");
    gtk_style_context_add_class(gtk_widget_get_style_context(sub_lbl),  "clock-sub");

    gtk_box_pack_start(GTK_BOX(card), date_lbl, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(card), time_lbl, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(card), sub_lbl,  FALSE, FALSE, 2);

    ClockWidgets cw = { GTK_LABEL(date_lbl), GTK_LABEL(time_lbl) };
    update_clock(&cw);

    gtk_widget_show_all(win);
    position_clock(GTK_WINDOW(win));
    g_timeout_add_seconds(1, update_clock, &cw);
    g_signal_connect(win, "destroy", G_CALLBACK(gtk_main_quit), NULL);

    gtk_main();
    return 0;
}
