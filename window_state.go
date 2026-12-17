package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

const (
	defaultWindowWidth  = 1120
	defaultWindowHeight = 800
	minWindowWidth      = 900
	minWindowHeight     = 600

	windowStateSaveDelay = 250 * time.Millisecond
)

// initialWindowSize compensates for the macOS Wails window creator, which
// initially creates the frame one pixel smaller than requested. Without this
// correction a remembered size would shrink by one pixel on every launch.
func initialWindowSize(width, height int) (int, int) {
	if runtime.GOOS == "darwin" {
		return width + 1, height + 1
	}
	return width, height
}

// windowState is the geometry remembered between launches. X/Y/Width/Height
// describe the *normal* (not maximised, not fullscreen) window frame, so
// restoring a maximised or fullscreen session still returns to the right
// normal size when the user leaves that state.
type windowState struct {
	X          int  `json:"x"`
	Y          int  `json:"y"`
	Width      int  `json:"width"`
	Height     int  `json:"height"`
	Maximised  bool `json:"maximised"`
	Fullscreen bool `json:"fullscreen"`
}

func (s windowState) valid() bool {
	return s.Width >= minWindowWidth && s.Height >= minWindowHeight &&
		s.Width <= 32000 && s.Height <= 32000
}

// windowStateStore persists the window geometry as a small JSON file in the
// per-user config directory (or MISTY_CONFIG_DIR when set).
type windowStateStore struct {
	path string
	mu   sync.Mutex
}

func windowStateFilePath() string {
	if dir := os.Getenv("MISTY_CONFIG_DIR"); dir != "" {
		return filepath.Join(dir, "window_state.json")
	}
	if dir, err := os.UserConfigDir(); err == nil {
		return filepath.Join(dir, "misty-camp", "window_state.json")
	}
	return filepath.Join(os.TempDir(), "misty-camp", "window_state.json")
}

func newWindowStateStore() *windowStateStore {
	return &windowStateStore{path: windowStateFilePath()}
}

// load returns the stored state. A missing or malformed file is treated as
// "no saved state" so a bad file never prevents the app from starting.
func (s *windowStateStore) load() (windowState, bool) {
	data, err := os.ReadFile(s.path)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			log.Printf("读取窗口状态失败：%v", err)
		}
		return windowState{}, false
	}
	var state windowState
	if err := json.Unmarshal(data, &state); err != nil {
		log.Printf("窗口状态文件已损坏，使用默认窗口：%v", err)
		return windowState{}, false
	}
	if !state.valid() {
		return windowState{}, false
	}
	return state, true
}

func (s *windowStateStore) save(state windowState) error {
	if !state.valid() {
		return fmt.Errorf("窗口尺寸无效：%dx%d", state.Width, state.Height)
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("创建窗口状态目录失败：%w", err)
	}
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')

	tmp, err := os.CreateTemp(dir, "window-state-*.json.tmp")
	if err != nil {
		return fmt.Errorf("创建窗口状态文件失败：%w", err)
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return fmt.Errorf("写入窗口状态失败：%w", err)
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return fmt.Errorf("保存窗口状态失败：%w", err)
	}
	if err := os.Rename(tmpName, s.path); err != nil {
		os.Remove(tmpName)
		return fmt.Errorf("保存窗口状态失败：%w", err)
	}
	return nil
}

// windowStateKeeper listens for window geometry events, debounces them, and
// records the last state in memory + on disk. Geometry reads are only done
// from goroutines (never from synchronous window event hooks), because Wails'
// accessors marshal to the main thread.
type windowStateKeeper struct {
	window *application.WebviewWindow
	store  *windowStateStore

	mu    sync.Mutex
	state windowState
	timer *time.Timer

	saveMu sync.Mutex
}

func newWindowStateKeeper(window *application.WebviewWindow, store *windowStateStore, initial windowState) *windowStateKeeper {
	return &windowStateKeeper{window: window, store: store, state: initial}
}

func (k *windowStateKeeper) watch(app *application.App) {
	for _, eventType := range []events.WindowEventType{
		events.Common.WindowDidMove,
		events.Common.WindowDidResize,
		events.Common.WindowMaximise,
		events.Common.WindowUnMaximise,
		events.Common.WindowFullscreen,
		events.Common.WindowUnFullscreen,
		events.Common.WindowRestore,
	} {
		k.window.OnWindowEvent(eventType, func(*application.WindowEvent) {
			k.scheduleCapture(windowStateSaveDelay)
		})
	}

	// Save the last known state just before the window is torn down. If the
	// native window is already destroyed the geometry read is skipped and the
	// previous valid state is flushed instead.
	k.window.OnWindowEvent(events.Common.WindowClosing, func(*application.WindowEvent) {
		k.captureAndSave()
		k.flush()
	})

	// Once the native window exists, pull a saved frame back onto a connected
	// display (for example after a monitor was removed) and take the first
	// snapshot so the very first save has a valid normal frame.
	k.window.OnWindowEvent(events.Common.WindowRuntimeReady, func(*application.WindowEvent) {
		fitWindowToScreens(k.window, app)
		k.scheduleCapture(300 * time.Millisecond)
	})
}

func (k *windowStateKeeper) scheduleCapture(delay time.Duration) {
	k.mu.Lock()
	if k.timer != nil {
		k.timer.Stop()
	}
	k.timer = time.AfterFunc(delay, k.captureAndSave)
	k.mu.Unlock()
}

// readGeometry reads the current window state. When the window is maximised
// or fullscreen we keep the previously saved normal-frame bounds intact.
func (k *windowStateKeeper) readGeometry() (windowState, bool) {
	width, height := k.window.Size()
	if width <= 0 || height <= 0 {
		return windowState{}, false
	}

	fullscreen := k.window.IsFullscreen()
	maximised := k.window.IsMaximised()

	k.mu.Lock()
	state := k.state
	k.mu.Unlock()

	if !fullscreen && !maximised {
		x, y := k.window.Position()
		state.X = x
		state.Y = y
		state.Width = width
		state.Height = height
	}
	if !state.valid() {
		// No normal bounds have ever been captured (for example the user
		// maximised the window immediately on a first launch).
		x, y := k.window.Position()
		state.X = x
		state.Y = y
		state.Width = width
		state.Height = height
	}
	state.Maximised = maximised
	state.Fullscreen = fullscreen
	return state, true
}

func (k *windowStateKeeper) captureAndSave() {
	state, ok := k.readGeometry()
	if !ok {
		return
	}
	k.mu.Lock()
	k.state = state
	k.mu.Unlock()
	k.save(state)
}

func (k *windowStateKeeper) save(state windowState) {
	k.saveMu.Lock()
	defer k.saveMu.Unlock()
	if err := k.store.save(state); err != nil {
		log.Printf("保存窗口状态失败：%v", err)
	}
}

// flush writes the last known state without reading the native window. It is
// safe to call on the shutdown path (and during WindowClosing).
func (k *windowStateKeeper) flush() {
	k.mu.Lock()
	if k.timer != nil {
		k.timer.Stop()
		k.timer = nil
	}
	state := k.state
	k.mu.Unlock()
	if !state.valid() {
		return
	}
	k.save(state)
}

// restoreWindowMode re-applies a saved maximised/fullscreen state once the
// application has started. Passing StartState in WebviewWindowOptions does
// not work together with InitialPosition=WindowXY on macOS: Wails applies the
// start state first and the saved position call immediately un-maximises the
// window again.
func restoreWindowMode(app *application.App, window *application.WebviewWindow, state windowState) {
	if !state.valid() || (!state.Maximised && !state.Fullscreen) {
		return
	}
	app.Event.OnApplicationEvent(events.Common.ApplicationStarted, func(*application.ApplicationEvent) {
		if state.Fullscreen {
			window.Fullscreen()
		} else {
			window.Maximise()
		}
	})
}

type screenArea struct {
	X       int
	Y       int
	Width   int
	Height  int
	Primary bool
}

// fitWindowState makes a saved window frame safe to restore on the current
// set of displays. A frame that no longer touches a display is centred on the
// primary display; oversized frames are shrunk to the screen's work area.
func fitWindowState(state windowState, screens []screenArea) windowState {
	if len(screens) == 0 {
		return state
	}
	if state.Width < minWindowWidth {
		state.Width = minWindowWidth
	}
	if state.Height < minWindowHeight {
		state.Height = minWindowHeight
	}

	primary := 0
	for index, screen := range screens {
		if screen.Primary {
			primary = index
			break
		}
	}

	best := -1
	bestOverlap := 0
	for index, screen := range screens {
		if area := overlapArea(state, screen); area > bestOverlap {
			best = index
			bestOverlap = area
		}
	}

	center := false
	if best < 0 {
		best = primary
		center = true
	}
	screen := screens[best]

	if state.Width > screen.Width {
		state.Width = screen.Width
	}
	if state.Height > screen.Height {
		state.Height = screen.Height
	}
	if state.Width < 1 {
		state.Width = 1
	}
	if state.Height < 1 {
		state.Height = 1
	}

	if center || bestOverlap == 0 {
		state.X = screen.X + (screen.Width-state.Width)/2
		state.Y = screen.Y + (screen.Height-state.Height)/2
		return state
	}

	state.X = clampInt(state.X, screen.X, screen.X+screen.Width-state.Width)
	state.Y = clampInt(state.Y, screen.Y, screen.Y+screen.Height-state.Height)
	return state
}

func overlapArea(state windowState, screen screenArea) int {
	left := max(state.X, screen.X)
	top := max(state.Y, screen.Y)
	right := min(state.X+state.Width, screen.X+screen.Width)
	bottom := min(state.Y+state.Height, screen.Y+screen.Height)
	if right <= left || bottom <= top {
		return 0
	}
	return (right - left) * (bottom - top)
}

func clampInt(value, low, high int) int {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}

func fitWindowToScreens(win *application.WebviewWindow, app *application.App) {
	if win == nil || app == nil || app.Screen == nil {
		return
	}
	if win.IsMaximised() || win.IsFullscreen() {
		return
	}

	areas := make([]screenArea, 0)
	for _, screen := range app.Screen.GetAll() {
		if screen == nil {
			continue
		}
		area := screen.WorkArea
		if area.Width <= 0 || area.Height <= 0 {
			area = screen.Bounds
		}
		if area.Width <= 0 || area.Height <= 0 {
			continue
		}
		areas = append(areas, screenArea{
			X:       area.X,
			Y:       area.Y,
			Width:   area.Width,
			Height:  area.Height,
			Primary: screen.IsPrimary,
		})
	}
	if len(areas) == 0 {
		return
	}

	x, y := win.Position()
	width, height := win.Size()
	current := windowState{X: x, Y: y, Width: width, Height: height}
	fitted := fitWindowState(current, areas)
	if fitted.X != current.X || fitted.Y != current.Y || fitted.Width != current.Width || fitted.Height != current.Height {
		win.SetBounds(application.Rect{
			X:      fitted.X,
			Y:      fitted.Y,
			Width:  fitted.Width,
			Height: fitted.Height,
		})
	}
}
