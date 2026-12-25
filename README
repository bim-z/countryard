Countryard
==========

Flash isohybrid OS images to SD cards or USB flash drives.

Simple as Etcher or dd. No settings. Fast native writes.

Platforms
---------

macOS, Linux, Windows: GUI and CLI/TUI.
Android: Lynx.

Layout
------

src/      Rust + GPUI desktop GUI.
cmd/      Go + Cobra + Bubble Tea CLI/TUI.
android/  Lynx Android app.

Install
-------

Linux/macOS CLI::

    curl -fsSL https://raw.githubusercontent.com/bim-z/countryard/main/install.sh | bash

Add ``--gui`` to install the desktop GUI too.

Windows (PowerShell)::

    irm https://raw.githubusercontent.com/bim-z/countryard/main/install.ps1 | iex

Add ``-Gui`` to install the desktop GUI too.

Homebrew::

    brew install --HEAD ./Formula/countryard.rb
    brew install --HEAD ./Formula/countryard-gui.rb

Usage
-----

Desktop GUI::

    countryard-gui

Full TUI (no arguments)::

    countryard

CLI::

    countryard flash <image> <device> --confirm <device>

Development: ``cargo run`` (GUI), ``go run ./cmd`` (TUI).

Rules
-----

- Isohybrid images only.
- Removable drives only.
- Explicit target confirmation before any write.
- No configuration options.
