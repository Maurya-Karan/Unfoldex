================================================================================
UNFOLDEX - Instant Multi-Folder Preview for Windows File Explorer
================================================================================

Peek inside multiple folders at once on Windows 11 and Windows 10 without
opening extra File Explorer windows or tabs.

Unfoldex is a lightweight, native folder preview utility that works like
Quick-Look for folders. Highlight one or more folders in Windows File Explorer,
press Ctrl + Shift + Space (customizable), and instantly browse, traverse, and
search their contents side-by-side in a clean, keyboard-friendly overlay.

Built on a cross-platform Go and Gio core, Unfoldex is available for Windows
today, with macOS (Finder) and Linux support planned for future releases.


--------------------------------------------------------------------------------
FEATURES
--------------------------------------------------------------------------------

* Multi-Folder Side-by-Side Preview
  Select multiple folders in File Explorer and inspect all of them at once in
  an adaptive grid--no more clicking back and forth through nested directories.

* In-Overlay Folder Traversal & History
  Drill into subfolders directly inside any preview card without opening new
  Explorer windows, and step back or forward through each card's navigation
  history independently.

* Full Keyboard Navigation & Type-Ahead Jump
  Move across tiles with arrow keys, switch cards with Tab, jump to ends with
  Home/End, or start typing to jump straight to matching files and folders.

* Flexible Path & Name Copying
  Copy full file/folder paths with a single click or Ctrl + C, or hold Shift
  (Shift + Left-Click / Ctrl + Shift + C) to copy just the bare filename or
  folder name.

* Direct Opening
  Right-click any item (or press Shift + Enter) to launch a file in its default
  app or open a folder directly in File Explorer.

* Instant & Customizable Global Hotkey
  Trigger the overlay from any File Explorer window with Ctrl + Shift + Space,
  or remap the shortcut in config.json.

* Smart Quick Dismiss
  Press Esc once to clear an active Type-Ahead search, or press Esc / click
  outside the overlay to close it immediately.

* Native & Lightweight
  Written in Go with the GPU-accelerated Gio UI framework--single standalone
  executable, zero Electron bloat, and crisp scaling across high-DPI displays.

* 100% Offline & Private
  Runs entirely locally on your machine with no telemetry, accounts, or
  internet connection required.


--------------------------------------------------------------------------------
DOWNLOAD & INSTALLATION
--------------------------------------------------------------------------------

No installer or extra runtimes required.

1. Download the latest Unfoldex.exe from GitHub Releases:
   https://github.com/Maurya-Karan/Unfoldex/releases
2. Run Unfoldex.exe (it runs quietly in the background).
3. Highlight one or more folders in Windows File Explorer and press
   Ctrl + Shift + Space.

Optional: Run Automatically on Windows Startup
4. Right-click Unfoldex.exe and select "Create shortcut"
   (on Windows 11, click "Show more options" first).
5. Press Win + R, type "shell:startup", and press Enter to open your Windows
   Startup folder.
6. Move the shortcut into the Startup folder.

Unfoldex will now start automatically in the background whenever you sign in.
You can turn it off anytime in Task Manager -> Startup apps, or by deleting the
shortcut from shell:startup.


--------------------------------------------------------------------------------
HOW TO USE
--------------------------------------------------------------------------------

1. Open Windows File Explorer and select one or more folders.
2. Press Ctrl + Shift + Space to open the floating preview overlay.
3. Browse with your mouse or keyboard--click a folder icon (or press Enter) to
   explore subfolders right inside the card, or start typing to jump to an item.
4. Press Esc (or click outside the overlay) to dismiss.


--------------------------------------------------------------------------------
CUSTOMIZING THE HOTKEY
--------------------------------------------------------------------------------

To change the global shortcut, edit config.json at:

  C:\Users\Your_Username\AppData\Roaming\Unfoldex\config.json


--------------------------------------------------------------------------------
HOTKEYS & CONTROLS
--------------------------------------------------------------------------------

[Navigate tiles]
  Mouse    : Move cursor / Scroll wheel
  Keyboard : Up, Down, Left, Right arrow keys
  Behavior : Moves across the grid and auto-scrolls; Up from row 0 selects the
             section header pill.

[Jump to start / end]
  Mouse    : --
  Keyboard : Home / End
  Behavior : Selects the first or last item in the active section.

[Switch section / cycle]
  Mouse    : Move cursor onto another card
  Keyboard : Tab / Shift + Tab
  Behavior : Switches section cards in multi-folder mode; steps through tiles
             in single-folder mode.

[Type-Ahead jump]
  Mouse    : --
  Keyboard : Type any characters
  Behavior : Jumps to the first matching entry (repeat a single letter to cycle
             matches).

[Enter folder (in-overlay)]
  Mouse    : Left-click folder icon
  Keyboard : Enter on folder
  Behavior : Opens the subfolder inside the current section card.

[Copy full path]
  Mouse    : Left-click folder name, file tile, or header pill
  Keyboard : Ctrl + C (Cmd + C on macOS) or Enter on file / header
  Behavior : Copies the full path (Ctrl + C with nothing selected copies the
             active section's root path).

[Copy bare name only]
  Mouse    : Shift + Left-Click any tile or header pill
  Keyboard : Ctrl + Shift + C (Cmd + Shift + C on macOS)
  Behavior : Copies only the filename or folder name without its parent path.

[Open externally in OS]
  Mouse    : Right-click any tile or header pill
  Keyboard : Shift + Enter
  Behavior : Launches the file in its default app or opens the folder in
             Explorer / Finder / file manager.

[Go to parent folder]
  Mouse    : Middle-click or Mouse Back (Btn 4) on card
  Keyboard : Backspace
  Behavior : Navigates the active section up one level; keyboard mode restores
             selection to the exited folder.

[Go forward in history]
  Mouse    : Mouse Forward (Btn 5) on card
  Keyboard : Shift + Backspace
  Behavior : Steps forward through folders recently exited via Back.

[Clear search / Close]
  Mouse    : Click outside window
  Keyboard : Esc
  Behavior : First Esc clears an active Type-Ahead query; otherwise closes the
             overlay immediately.


--------------------------------------------------------------------------------
SUPPORTED PLATFORMS & ROADMAP
--------------------------------------------------------------------------------

Platform                        File Manager          Status
------------------------------  --------------------  --------------
Windows 11 / 10 (64-bit)        File Explorer         Available now
macOS (Apple Silicon & Intel)   Finder                Planned
Linux (64-bit)                  Native file managers  Planned


--------------------------------------------------------------------------------
FAQ
--------------------------------------------------------------------------------

Q: How is Unfoldex different from QuickLook or Seer?
A: Tools like QuickLook and Seer focus on previewing individual files one at a
   time. Unfoldex is built specifically for folders, letting you highlight
   several folders at once and inspect all of their contents side-by-side
   without losing your place.

Q: Does Unfoldex modify or index my files in the background?
A: No. Unfoldex only reads the contents of the folders you explicitly highlight
   when you press the shortcut. It does not build a background index or modify
   your files.

Q: Does it slow down my PC?
A: No. Because Unfoldex is compiled as a native Go executable with an
   event-driven UI, it uses near-zero CPU while idle in the background.


--------------------------------------------------------------------------------
LICENSE
--------------------------------------------------------------------------------

Copyright (C) 2026 Karan Maurya.

Unfoldex is licensed under the GNU General Public License v3.0 only (GPL-3.0-only). See the LICENSE file for the full text.

Note: This license applies to the source code and distributed binaries. The Unfoldex name and logo are not licensed under the GPL and may not be used to represent unofficial forks or modified builds as official releases.