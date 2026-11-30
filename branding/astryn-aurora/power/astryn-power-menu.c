/*
 * astryn-power-menu.c — Astryn Aurora Power & Session Menu (GTK3)
 */
#include <gtk/gtk.h>
#include <stdio.h>
#include <string.h>
#include <unistd.h>

static void run_cmd_and_quit(GtkWidget *w, gpointer cmd) {
    (void)w;
    g_spawn_command_line_async((const char *)cmd, NULL);
    gtk_main_quit();
}

static gboolean on_key_press(GtkWidget *w, GdkEventKey *ev, gpointer data) {
    (void)w; (void)data;
    if (ev->keyval == GDK_KEY_Escape) {
        gtk_main_quit();
        return TRUE;
    }
    return FALSE;
}

static int has_suspend(void) {
    FILE *f = fopen("/sys/power/state", "r");
    if (!f) return 0;
    char buf[128] = {0};
    if (!fgets(buf, sizeof(buf), f)) { fclose(f); return 0; }
    fclose(f);
    return (strstr(buf, "mem") != NULL || strstr(buf, "freeze") != NULL);
}

int main(int argc, char **argv) {
    gtk_init(&argc, &argv);

    GtkWidget *win = gtk_window_new(GTK_WINDOW_TOPLEVEL);
    gtk_window_set_title(GTK_WINDOW(win), "Astryn Session & Power");
    gtk_window_set_default_size(GTK_WINDOW(win), 390, 290);
    gtk_window_set_position(GTK_WINDOW(win), GTK_WIN_POS_CENTER);
    gtk_window_set_resizable(GTK_WINDOW(win), FALSE);
    gtk_window_set_keep_above(GTK_WINDOW(win), TRUE);

    GtkCssProvider *css = gtk_css_provider_new();
    gtk_css_provider_load_from_data(css,
        "window { background-color: #080F1D; border: 1px solid #36DDF5; border-radius: 14px; }\n"
        ".p-title { color: #EDF7FF; font-size: 16px; font-weight: 700; }\n"
        ".p-sub   { color: #8DA4C4; font-size: 11px; }\n"
        "button.p-btn { background-image: linear-gradient(135deg, #10233D, #0C1A30); border: 1px solid #244466; border-radius: 10px; color: #EDF7FF; padding: 10px 16px; font-weight: 600; }\n"
        "button.p-btn:hover { border-color: #36DDF5; background-image: linear-gradient(135deg, #15365A, #122949); }\n"
        "button.p-danger:hover { border-color: #FF6B9D; background-image: linear-gradient(135deg, #3D1930, #291326); }\n",
        -1, NULL);
    gtk_style_context_add_provider_for_screen(gdk_screen_get_default(), GTK_STYLE_PROVIDER(css), GTK_STYLE_PROVIDER_PRIORITY_APPLICATION);

    GtkWidget *box = gtk_box_new(GTK_ORIENTATION_VERTICAL, 10);
    gtk_widget_set_margin_top(box, 18);
    gtk_widget_set_margin_bottom(box, 18);
    gtk_widget_set_margin_start(box, 22);
    gtk_widget_set_margin_end(box, 22);
    gtk_container_add(GTK_CONTAINER(win), box);

    GtkWidget *t = gtk_label_new("Astryn Midnight Aurora");
    GtkWidget *s = gtk_label_new("Select a power or session action");
    gtk_style_context_add_class(gtk_widget_get_style_context(t), "p-title");
    gtk_style_context_add_class(gtk_widget_get_style_context(s), "p-sub");
    gtk_box_pack_start(GTK_BOX(box), t, FALSE, FALSE, 0);
    gtk_box_pack_start(GTK_BOX(box), s, FALSE, FALSE, 2);

    struct {
        const char *label;
        const char *icon;
        const char *cmd;
        int danger;
        int enabled;
    } items[] = {
        {"Shut Down", "system-shutdown", "/usr/local/libexec/astryn-power-helper --poweroff", 1, 1},
        {"Restart",   "system-reboot",   "/usr/local/libexec/astryn-power-helper --reboot",   0, 1},
        {"Suspend",   "system-suspend",  "/usr/local/libexec/astryn-power-helper --suspend",  0, has_suspend()},
        {"Log Out",   "system-log-out",  "xfce4-session-logout --logout --fast",              0, 1},
    };

    for (size_t i = 0; i < sizeof(items)/sizeof(items[0]); i++) {
        GtkWidget *btn = gtk_button_new();
        gtk_style_context_add_class(gtk_widget_get_style_context(btn), "p-btn");
        if (items[i].danger) gtk_style_context_add_class(gtk_widget_get_style_context(btn), "p-danger");
        GtkWidget *row = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 10);
        GtkWidget *img = gtk_image_new_from_icon_name(items[i].icon, GTK_ICON_SIZE_BUTTON);
        GtkWidget *lbl = gtk_label_new(items[i].label);
        gtk_widget_set_halign(lbl, GTK_ALIGN_START);
        gtk_box_pack_start(GTK_BOX(row), img, FALSE, FALSE, 0);
        gtk_box_pack_start(GTK_BOX(row), lbl, TRUE, TRUE, 0);
        gtk_container_add(GTK_CONTAINER(btn), row);
        gtk_widget_set_sensitive(btn, items[i].enabled);
        g_signal_connect(btn, "clicked", G_CALLBACK(run_cmd_and_quit), (gpointer)items[i].cmd);
        gtk_box_pack_start(GTK_BOX(box), btn, FALSE, FALSE, 0);
    }

    g_signal_connect(win, "key-press-event", G_CALLBACK(on_key_press), NULL);
    g_signal_connect(win, "destroy", G_CALLBACK(gtk_main_quit), NULL);
    gtk_widget_show_all(win);
    gtk_main();
    return 0;
}
