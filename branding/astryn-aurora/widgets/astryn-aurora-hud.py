#!/usr/bin/env python3
"""Astryn Aurora — Live System HUD & Quick Control Widget (GTK3)."""

import os
import platform
import subprocess
import gi

gi.require_version("Gtk", "3.0")
from gi.repository import Gtk, Gdk, GLib  # noqa: E402


def read_mem() -> tuple[int, int, float]:
    total = avail = 0
    try:
        with open("/proc/meminfo", "r", encoding="utf-8") as f:
            for line in f:
                if line.startswith("MemTotal:"):
                    total = int(line.split()[1])
                elif line.startswith("MemAvailable:"):
                    avail = int(line.split()[1])
    except OSError:
        pass
    used = max(0, total - avail)
    frac = (used / total) if total > 0 else 0.0
    return used // 1024, total // 1024, frac


def read_uptime() -> str:
    try:
        with open("/proc/uptime", "r", encoding="utf-8") as f:
            secs = int(float(f.read().split()[0]))
        h, rem = divmod(secs, 3600)
        m, _ = divmod(rem, 60)
        return f"{h}h {m}m"
    except OSError:
        return "unknown"


class AuroraHUD(Gtk.Window):
    def __init__(self) -> None:
        super().__init__(title="Astryn Aurora HUD")
        self.set_default_size(380, 320)
        self.set_position(Gtk.WindowPosition.CENTER)
        self.set_resizable(False)
        self.set_keep_above(True)

        css = Gtk.CssProvider()
        css.load_from_data(b"""
        window {
            background-color: #080F1D;
            border: 1px solid #36DDF5;
            border-radius: 16px;
        }
        .hud-title { color: #EDF7FF; font-size: 16px; font-weight: 700; }
        .hud-sub { color: #2CF5B4; font-size: 11px; font-weight: 600; }
        .hud-key { color: #8DA4C4; font-size: 12px; }
        .hud-val { color: #EDF7FF; font-size: 12px; font-weight: 600; }
        .hud-credit { color: #A47CFF; font-size: 11px; }
        progressbar trough { background-color: #10233D; min-height: 10px; border-radius: 6px; }
        progressbar progress { background-image: linear-gradient(90deg, #2CF5B4, #36DDF5, #A47CFF); border-radius: 6px; }
        button.hud-btn {
            background-image: linear-gradient(135deg, #10233D, #0C1A30);
            border: 1px solid #244466;
            border-radius: 9px;
            color: #EDF7FF;
            padding: 8px 12px;
            font-weight: 600;
        }
        button.hud-btn:hover {
            border-color: #36DDF5;
            background-image: linear-gradient(135deg, #16375C, #122847);
        }
        """)
        Gtk.StyleContext.add_provider_for_screen(
            Gdk.Screen.get_default(), css, Gtk.STYLE_PROVIDER_PRIORITY_APPLICATION
        )

        root = Gtk.Box(orientation=Gtk.Orientation.VERTICAL, spacing=10)
        root.set_margin_top(16)
        root.set_margin_bottom(16)
        root.set_margin_start(20)
        root.set_margin_end(20)
        self.add(root)

        hdr = Gtk.Label(label="ASTRYN AURORA HUD")
        hdr.get_style_context().add_class("hud-title")
        sub = Gtk.Label(label="Midnight Edition • Lightweight. Secure. Elegant.")
        sub.get_style_context().add_class("hud-sub")
        root.pack_start(hdr, False, False, 0)
        root.pack_start(sub, False, False, 0)

        self.mem_label = Gtk.Label(xalign=0)
        self.mem_label.get_style_context().add_class("hud-val")
        self.mem_bar = Gtk.ProgressBar()
        root.pack_start(self.mem_label, False, False, 0)
        root.pack_start(self.mem_bar, False, False, 0)

        self.info_label = Gtk.Label(xalign=0)
        self.info_label.get_style_context().add_class("hud-key")
        root.pack_start(self.info_label, False, False, 4)

        # Effects toggle row
        fx_box = Gtk.Box(orientation=Gtk.Orientation.HORIZONTAL, spacing=8)
        fx_lbl = Gtk.Label(label="Aurora Compositor Effects", xalign=0)
        fx_lbl.get_style_context().add_class("hud-val")
        self.fx_switch = Gtk.Switch()
        self.fx_switch.set_active(True)
        self.fx_switch.connect("notify::active", self.on_fx_toggle)
        fx_box.pack_start(fx_lbl, True, True, 0)
        fx_box.pack_end(self.fx_switch, False, False, 0)
        root.pack_start(fx_box, False, False, 4)

        # Quick action buttons
        btn_row = Gtk.Box(orientation=Gtk.Orientation.HORIZONTAL, spacing=8)
        for label, cmd in [
            ("Terminal", ["xfce4-terminal", "--show-borders"]),
            ("Settings", ["xfce4-settings-manager"]),
            ("Power", ["/usr/local/bin/astryn-power-menu"]),
        ]:
            b = Gtk.Button(label=label)
            b.get_style_context().add_class("hud-btn")
            b.connect("clicked", lambda _w, c=cmd: self.launch(c))
            btn_row.pack_start(b, True, True, 0)
        root.pack_start(btn_row, False, False, 4)

        credit = Gtk.Label(label="Creator: Nilarpan Guha Niyogi")
        credit.get_style_context().add_class("hud-credit")
        root.pack_end(credit, False, False, 0)

        self.refresh()
        GLib.timeout_add_seconds(2, self.refresh)
        self.connect("key-press-event", lambda _w, e: Gtk.main_quit() if e.keyval == Gdk.KEY_Escape else False)
        self.connect("destroy", Gtk.main_quit)

    def launch(self, cmd: list[str]) -> None:
        subprocess.Popen(cmd)
        Gtk.main_quit()

    def on_fx_toggle(self, switch: Gtk.Switch, _param) -> None:
        val = "true" if switch.get_active() else "false"
        subprocess.Popen(["xfconf-query", "-c", "xfwm4", "-p", "/general/use_compositing", "-s", val])

    def refresh(self) -> bool:
        used, total, frac = read_mem()
        self.mem_label.set_text(f"Memory: {used} MiB / {total} MiB ({int(frac * 100)}%)")
        self.mem_bar.set_fraction(frac)
        self.info_label.set_text(
            f"Kernel: {platform.release()} ({platform.machine()})\n"
            f"Uptime: {read_uptime()}  •  Host: {platform.node()}"
        )
        return True


if __name__ == "__main__":
    win = AuroraHUD()
    win.show_all()
    Gtk.main()
