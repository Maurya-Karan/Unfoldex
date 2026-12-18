// SPDX-License-Identifier: GPL-3.0-only
// Copyright (C) 2026 Karan Maurya

package handlers

import (
	"dirread/internal/handlers/builds"
	"dirread/internal/scanner"
	"image/color"
	"path/filepath"

	"gioui.org/app"
	"gioui.org/io/system"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/widget/material"
)

type sectionHistory struct {
	back []string
	fwd  []string
}

func Overlay(w *app.Window, th *material.Theme, paths []string) error {
	var ops op.Ops
	var wasFocused, closing bool

	currentPaths := make([]string, len(paths))
	for i, p := range paths {
		currentPaths[i] = filepath.Clean(p)
	}

	closeOverlay := func() {
		if !closing {
			closing = true
			w.Perform(system.ActionClose)
		}
	}

	dirs := scanner.Scan(currentPaths)
	// Keep indices aligned with the paths scanner actually loaded
	currentPaths = make([]string, len(dirs.Paths))
	for i, p := range dirs.Paths {
		currentPaths[i] = filepath.Clean(p)
	}
	history := make([]sectionHistory, len(currentPaths))

	resizeToFit := func() {
		ww, wh := dirs.PreferredSize()
		// Clamp ww, wh against your monitor work-area bounds here
		w.Option(app.Size(ww, wh))
		// if center {
		w.Perform(system.ActionCenter)
		// }
		w.Invalidate()
	}

	var bindCallbacks func()
	applyNavigation := func(secIdx int, targetPath string) bool {
		if secIdx < 0 || secIdx >= len(currentPaths) || targetPath == "" {
			return false
		}
		targetPath = filepath.Clean(targetPath)
		if targetPath == currentPaths[secIdx] {
			return false
		}

		entries, err := scanner.ScanOne(targetPath)
		if err != nil {
			return false
		}

		currentPaths[secIdx] = targetPath
		dirs.UpdateSection(secIdx, targetPath, entries)
		resizeToFit()
		return true
	}

	bindCallbacks = func() {
		dirs.OnOpen = func(path string, isDir bool) {
			go func() {
				_ = builds.Open(path, isDir)
			}()
			closeOverlay()
		}

		dirs.OnTraverse = func(secIdx int, targetPath string) {
			if secIdx < 0 || secIdx >= len(currentPaths) {
				return
			}
			prev := currentPaths[secIdx]
			if applyNavigation(secIdx, targetPath) {
				history[secIdx].back = append(history[secIdx].back, prev)
				history[secIdx].fwd = nil
			}
		}

		dirs.OnBack = func(secIdx int, _ string) {
			if secIdx < 0 || secIdx >= len(currentPaths) {
				return
			}
			cur := currentPaths[secIdx]
			var target string
			fromStack := false

			if n := len(history[secIdx].back); n > 0 {
				target = history[secIdx].back[n-1]
				fromStack = true
			} else {
				parent := filepath.Dir(cur)
				if parent == cur {
					return // Already at root (e.g., C:\ or /)
				}
				target = parent
			}

			if applyNavigation(secIdx, target) {
				if fromStack {
					history[secIdx].back = history[secIdx].back[:len(history[secIdx].back)-1]
				}
				history[secIdx].fwd = append(history[secIdx].fwd, cur)
			}
		}

		dirs.OnForward = func(secIdx int, _ string) {
			if secIdx < 0 || secIdx >= len(currentPaths) {
				return
			}
			n := len(history[secIdx].fwd)
			if n == 0 {
				return
			}
			cur := currentPaths[secIdx]
			target := history[secIdx].fwd[n-1]

			if applyNavigation(secIdx, target) {
				history[secIdx].fwd = history[secIdx].fwd[:n-1]
				history[secIdx].back = append(history[secIdx].back, cur)
			}
		}

		dirs.OnClose = closeOverlay
	}

	bindCallbacks()
	resizeToFit()

	for {
		switch e := w.Event().(type) {
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			paint.FillShape(
				gtx.Ops,
				color.NRGBA{R: 26, G: 26, B: 28, A: 255},
				clip.Rect{Max: gtx.Constraints.Max}.Op(),
			)
			dirs.Draw(gtx, th)
			e.Frame(gtx.Ops)

		case app.ConfigEvent:
			if e.Config.Focused {
				wasFocused = true
			} else if wasFocused {
				closeOverlay()
			}

		case app.DestroyEvent:
			// Call RestoreParentFocus() here if needed on Windows/macOS
			return e.Err
		}
	}
}
