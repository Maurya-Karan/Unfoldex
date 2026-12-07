# Unfoldex — Instant Multi-Folder Preview for Windows File Explorer

**Peek inside multiple folders at once on Windows 11 and Windows 10 — without opening extra File Explorer windows or tabs.**

Unfoldex is a lightweight, native folder preview utility that works like **Quick-Look for folders**. Highlight one or more folders in Windows File Explorer, press `Ctrl + Shift + Space`, and instantly browse their contents side-by-side in a clean, scrollable overlay. Built on a cross-platform Go and Gio core, Unfoldex is available for Windows today with **macOS (Finder)** and **Linux** support planned for future releases.

<!-- Replace with a 10–15s GIF or screenshot of Unfoldex previewing everyday folders -->
<!-- ![Unfoldex previewing multiple folders side-by-side in Windows 11 File Explorer](assets/demo.gif) -->

---

## Features

- **Multi-Folder Side-by-Side Preview:** Select multiple folders in File Explorer and inspect all of them at once in an adaptive grid—no more clicking back and forth through nested directories.
- **Instant Global Hotkey:** Press `Ctrl + Shift + Space` from any File Explorer window to trigger the preview overlay immediately.
- **Customizable Hotkey:** Not a fan of `Ctrl+Shift+Space`? You can remap the global hotkey in your `config.json` file.
- **One-Click Path Copy:** Left-click any file, subfolder, or folder header inside the preview to copy its full path straight to your clipboard.
- **Direct File Explorer Navigation:** Right-click any folder in the overlay to navigate your active File Explorer window directly into it, or right-click any file to open it in its default app.
- **Quick Dismiss:** Press `Esc` or click anywhere outside the overlay to close it instantly.
- **Native & Lightweight:** Written in Go with the GPU-accelerated Gio UI framework—single standalone executable, zero Electron bloat, and crisp scaling across high-DPI displays.
- **100% Offline & Private:** Runs entirely locally on your machine with no telemetry, accounts, or internet connection required.

---

## How to Use

1. Open **Windows File Explorer** and select one or more folders.
2. Press **`Ctrl + Shift + Space`**.
3. Scroll through the contents of each selected folder inside the floating preview overlay.
4. Use the quick actions below, or press **`Esc`** / click outside to dismiss.
5. If you want to change the hotkey, follow the path below and edit the config.json file.
**`C:\Users\Your_Username\AppData\Roaming\Unfoldex`**
6. To change the hotkey, edit `config.json`. Your shortcut must include at least one **modifier key** (e.g., `Ctrl`, `Shift`, `Alt`) and one **key** (e.g., `Space`, `A`–`Z`).


| Action | Control |
| :--- | :--- |
| Preview selected folder(s) | `Ctrl + Shift + Space` |
| Copy full file or folder path | **Left-click** any item or folder path header |
| Open file / navigate Explorer into folder | **Right-click** any item or folder path header |
| Dismiss preview | `Esc` or click outside the overlay |

---

## Download & Installation

No installer or extra runtimes required.

1. Download the latest `Unfoldex.exe` from the [GitHub Releases](https://github.com/Maurya-Karan/Unfoldex/releases) page.
2. Run `Unfoldex.exe` (it runs quietly in the background).
3. Highlight one or more folders in Windows File Explorer and press `Ctrl + Shift + Space`.

---

## Supported Platforms & Roadmap

| Platform | File Manager | Status |
| :--- | :--- | :--- |
| **Windows 11 / 10** (64-bit) | File Explorer | Available now |
| **macOS** (Apple Silicon & Intel) | Finder | Planned |
| **Linux** (64-bit) | Native file managers | Planned |

---

## FAQ

**How is Unfoldex different from QuickLook or Seer?**
Tools like QuickLook and Seer focus on previewing individual files one at a time. Unfoldex is built specifically for **folders**, letting you highlight several folders at once and inspect all of their contents side-by-side without losing your place.

**Will Unfoldex support macOS and Linux?**
Yes. Unfoldex currently supports Windows 10 and Windows 11, with native macOS (Finder integration) and Linux builds planned for future updates. Because the UI and core are written in Go and Gio, adding new platforms keeps the same native performance and low memory footprint.

**Does Unfoldex modify or index my files in the background?**
No. Unfoldex only reads the contents of the folders you explicitly highlight when you press the shortcut. It does not build a background index or modify your files.

**Does it slow down my PC?**
No. Because Unfoldex is compiled as a native Go executable with an event-driven UI, it uses near-zero CPU while idle in the background.

---

## License

This project is licensed under the [PolyForm Noncommercial License 1.0.0](LICENSE).
Free for personal and noncommercial use; commercial use and resale are prohibited.