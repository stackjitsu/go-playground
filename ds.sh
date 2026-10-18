#!/bin/bash

echo "===== SESSION ====="
echo "XDG_SESSION_TYPE=$XDG_SESSION_TYPE"
echo "DESKTOP_SESSION=$DESKTOP_SESSION"
echo "XDG_CURRENT_DESKTOP=$XDG_CURRENT_DESKTOP"

echo
echo "===== WINDOW MANAGER ====="
wmctrl -m 2>/dev/null || echo "wmctrl not available"

echo
echo "===== MONITORS ====="
xrandr --query 2>/dev/null || echo "xrandr unavailable (probably Wayland)"

echo
echo "===== WAYLAND ====="
command -v hyprctl >/dev/null && hyprctl version
command -v swaymsg >/dev/null && swaymsg -t get_version
command -v wayland-info >/dev/null && wayland-info | head -20

echo
echo "===== DISPLAY PACKAGES ====="
pacman -Q | grep -Ei \
'wayland|xorg|hyprland|sway|i3|bspwm|awesome|kwin|mutter|plasma|gnome|xfce|wmctrl|xdotool|picom'

echo
echo "===== GPU ====="
lspci | grep -Ei 'vga|3d|display'

echo
echo "===== KERNEL ====="
uname -r
