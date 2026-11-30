#!/usr/bin/env python3
"""Astryn Aurora — macOS-style Transparent Desktop Digital Clock Widget (GTK3)."""

import time
import gi

gi.require_version("Gtk", "3.0")
from gi.repository import Gtk, Gdk, GLib  # noqa: E402


class DesktopClock(Gtk.Window):
    def __init__(self) -> None:
        super().__init__(type=Gtk.WindowType.TOPLEVEL)
        self.set_title("Astryn Desktop Clock")
        self.set_decorated(False)
        self.set_skip_taskbar_hint(True)
        self.set_skip_pager_hint(True)
        self.set_keep_below(True)
        self.set_accept_focus(False)
        self.set_focus_on_map(False)
        self.set_type_hint(Gdk.WindowTypeHint.DESKTOP)
        self.set_app_paintable(True)

        screen = self.get_screen()
        visual = screen.get_rgba_visual()
        if visual is not None:
            self.set_visual(visual)

        css = Gtk.CssProvider()
        css.load_from_data(b"""
        window {
            background-color: rgba(0, 0, 0, 0);
        }
        .clock-card {
            background-color: rgba(8, 15, 29, 0.28);
            border: 1px solid rgba(255, 255, 255, 0.10);
            border-radius: 22px;
            padding: 14px 34px;
        }
        .clock-date {
            color: rgba(215, 238, 255, 0.88);
            font-family: "DejaVu Sans", sans-serif;
            font-size: 16px;
            font-weight: 600;
            letter-spacing: 1px;
        }
        .clock-time {
            color: rgba(237, 247, 255, 0.94);
            font-family: "DejaVu Sans", sans-serif;
            font-size: 68px;
            font-weight: 700;
        }
        .clock-sub {
            color: rgba(44, 245, 180, 0.82);
            font-family: "DejaVu Sans", sans-serif;
            font-size: 11px;
            font-weight: 600;
            letter-spacing: 2px;
        }
        """)
        Gtk.StyleContext.add_provider_for_screen(
            screen, css, Gtk.STYLE_PROVIDER_PRIORITY_APPLICATION
        )

        card = Gtk.Box(orientation=Gtk.Orientation.VERTICAL, spacing=2)
        card.get_style_context().add_class("clock-card")
        self.add(card)

        self.date_lbl = Gtk.Label()
        self.date_lbl.get_style_context().add_class("clock-date")
        self.time_lbl = Gtk.Label()
        self.time_lbl.get_style_context().add_class("clock-time")
        self.sub_lbl = Gtk.Label(label="ASTRYN MIDNIGHT AURORA")
        self.sub_lbl.get_style_context().add_class("clock-sub")

        card.pack_start(self.date_lbl, False, False, 0)
        card.pack_start(self.time_lbl, False, False, 0)
        card.pack_start(self.sub_lbl, False, False, 2)

        self.update_time()
        self.show_all()
        self.center_top()
        GLib.timeout_add_seconds(1, self.update_time)
        self.connect("destroy", Gtk.main_quit)

    def center_top(self) -> None:
        display = Gdk.Display.get_default()
        mon = display.get_primary_monitor() or display.get_monitor(0)
        geom = mon.get_geometry()
        alloc = self.get_allocation()
        w = max(alloc.width, 340)
        x = geom.x + (geom.width - w) // 2
        y = geom.y + 72
        self.move(x, y)

    def update_time(self) -> bool:
        self.date_lbl.set_text(time.strftime("%A, %B %d"))
        self.time_lbl.set_text(time.strftime("%H:%M"))
        return True


if __name__ == "__main__":
    win = DesktopClock()
    Gtk.main()
