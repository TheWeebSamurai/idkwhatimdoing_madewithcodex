#!/data/data/com.termux/files/usr/bin/sh
# Put this file in ~/.termux/boot/ after installing Termux:Boot, then chmod +x it.
# Keep the compiled pocket-agent binary in $PREFIX/bin.
termux-wake-lock
exec pocket-agent run >>"$HOME/.local/state/pocketgrid-agent.log" 2>&1
