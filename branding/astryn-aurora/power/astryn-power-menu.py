#!/usr/bin/env python3
"""Astryn Aurora — Power & Session Menu (GTK3)."""

import os
import shutil
import subprocess
import gi

gi.require_version("Gtk", "3.0")
from gi.repository import Gtk, Gdk  # noqa: E402

HELPER = "/usr/local/libexec/astryn-power-helper"


def suspend_supported() -> tuple[bool, str]:
    try:
        with open("/sys/power/state", "r", encoding="utf-8") as f:
            states = f.read().strip().split()
        if "mem" in states or "freeze" in states:
            return True, "Suspend to RAM"
        return False, "Kernel /sys/power/state has no mem/freeze"
    except OSError as exc:
        return False, str(exc)


class PowerWindow(Gtk.Window):
    def __init__(self) -> None:
        super().__init__(title="Astryn Session & Power")
        self.set_default_size(420, 290)
        self.set_position(Gtk.WindowPosition.CENTER)
        self.set_resizable(False)
        self.set_keep_above(True)

        css = Gtk.CssProvider()
        css.load_from_data(b"""
        window {
            background-color: #080F1D;
            border: 1px solid #36DDF5;
            border-radius: 14px;
        }
        .power-title {
            color: #EDF7FF;
            font-size: 16px;
            font-weight: 700;
        }
        .power-sub {
            color: #8DA4C4;
            font-size: 11px;
        }
        button.power-btn {
            background-image: linear-gradient(135deg, #10233D, #0C1A30);
            border: 1px solid #244466;
            border-radius: 10px;
            color: #EDF7FF;
            padding: 10px 16px;
            font-weight: 600;
        }
        button.power-btn:hover {
            border-color: #36DDF5;
            background-image: linear-gradient(135deg, #15365A, #122949);
        }
        button.power-danger:hover {
            border-color: #FF6B9D;
            background-image: linear-gradient(135deg, #3D1930, #291326);
        }
        """)
        Gtk.StyleContext.add_provider_for_screen(
            Gdk.Screen.get_default(), css, Gtk.STYLE_PROVIDER_PRIORITY_APPLICATION
        )

        outer = Gtk.Box(orientation=Gtk.Orientation.VERTICAL, spacing=12)
        outer.set_margin_top(18)
        outer.set_margin_bottom(18)
        outer.set_margin_start(22)
        outer.set_margin_end(22)
        self.add(outer)

        title = Gtk.Label(label="Astryn Midnight Aurora")
        title.get_style_context().add_class("power-title")
        subtitle = Gtk.Label(label="Select a power or session action")
        subtitle.get_style_context().add_class("power-sub")
        outer.pack_start(title, False, False, 0)
        outer.pack_start(subtitle, False, False, 0)

        susp_ok, susp_reason = suspend_supported()
        has_lock = shutil.which("xflock4") is not None

        actions = [
            ("Shut Down", "system-shutdown", True, lambda: self.run_power("--poweroff"), True, ""),
            ("Restart", "system-reboot", False, lambda: self.run_power("--reboot"), True, ""),
            ("Suspend", "system-suspend", False, lambda: self.run_power("--suspend"), susp_ok, susp_reason),
            ("Log Out", "system-log-out", False, self.run_logout, True, ""),
            ("Lock Screen", "system-lock-screen", False, self.run_lock, has_lock, "xflock4 not installed"),
        ]

        for label, icon_name, danger, cb, enabled, tip in actions:
            btn = Gtk.Button()
            btn.get_style_context().add_class("power-btn")
            if danger:
                btn.get_style_context().add_class("power-danger")
            box = Gtk.Box(orientation=Gtk.Orientation.HORIZONTAL, spacing=10)
            img = Gtk.Image.new_from_icon_name(icon_name, Gtk.IconSize.BUTTON)
            lbl = Gtk.Label(label=label, xalign=0)
            box.pack_start(img, False, False, 0)
            box.pack_start(lbl, True, True, 0)
            btn.add(box)
            btn.set_sensitive(enabled)
            if not enabled and tip:
                btn.set_tooltip_text(tip)
            btn.connect("clicked", lambda _w, fn=cb: fn())
            outer.pack_start(btn, False, False, 0)

        self.connect("key-press-event", self.on_key)
        self.connect("destroy", Gtk.main_quit)

    def on_key(self, _w, event) -> bool:
        if event.keyval == Gdk.KEY_Escape:
            Gtk.main_quit()
            return True
        return False

    def run_power(self, flag: str) -> None:
        self.hide()
        if os.path.exists(HELPER):
            subprocess.Popen([HELPER, flag])
        else:
            verb = flag.lstrip("-")
            subprocess.Popen(["systemctl", verb])
        Gtk.main_quit()

    def run_logout(self) -> None:
        self.hide()
        subprocess.Popen(["xfce4-session-logout", "--logout", "--fast"])
        Gtk.main_quit()

    def run_lock(self) -> None:
        self.hide()
        subprocess.Popen(["xflock4"])
        Gtk.main_quit()


if __name__ == "__main__":
    win = PowerWindow()
    win.show_all()
    Gtk.main()
