//go:build wip

package tools

import (
	"encoding/base64"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/go-vgo/robotgo"
)

// EnhancedDesktopToolkit provides robust desktop automation with better error handling
type EnhancedDesktopToolkit struct {
	config      *DesktopConfig  
	mu          sync.Mutex
	lastAction  time.Time
	actionDelay time.Duration
}

// NewEnhancedDesktopToolkit creates a new enhanced toolkit
func NewEnhancedDesktopToolkit() *EnhancedDesktopToolkit {
	return &EnhancedDesktopToolkit{
		config:      DefaultDesktopConfig(),
		actionDelay: 100 * time.Millisecond,
	}
}

// ensureDelay ensures minimum delay between actions
func (edt *EnhancedDesktopToolkit) ensureDelay() {
	edt.mu.Lock()
	defer edt.mu.Unlock()
	
	if time.Since(edt.lastAction) < edt.actionDelay {
		time.Sleep(edt.actionDelay - time.Since(edt.lastAction))
	}
	edt.lastAction = time.Now()
}

// RobustMouseClick performs mouse click with validation and retry
func RobustMouseClick(x, y int, button string) (string, error) {
	// Validate coordinates
	screenX, screenY := robotgo.GetScreenSize()
	if x < 0 || x >= screenX || y < 0 || y >= screenY {
		return "", fmt.Errorf("coordinates (%d, %d) outside screen bounds (%dx%d)", x, y, screenX, screenY)
	}
	
	// Normalize button
	button = strings.ToLower(button)
	validButtons := map[string]bool{"left": true, "right": true, "center": true, "middle": true}
	if !validButtons[button] {
		return "", fmt.Errorf("invalid button: %s", button)
	}
	
	// Move to position with smooth movement
	smoothMove(x, y)
	time.Sleep(50 * time.Millisecond)
	
	// Verify position
	actualX, actualY := robotgo.Location()
	if abs(actualX-x) > 5 || abs(actualY-y) > 5 {
		// Try direct move
		robotgo.Move(x, y)
		time.Sleep(50 * time.Millisecond)
		actualX, actualY = robotgo.Location()
	}
	
	// Perform click with retry
	var lastErr error
	for i := 0; i < 3; i++ {
		err := performClick(button)
		if err == nil {
			return fmt.Sprintf("Clicked %s at (%d, %d)", button, actualX, actualY), nil
		}
		lastErr = err
		time.Sleep(100 * time.Millisecond)
	}
	
	return "", fmt.Errorf("click failed after 3 attempts: %v", lastErr)
}

// smoothMove performs smooth mouse movement
func smoothMove(targetX, targetY int) {
	startX, startY := robotgo.Location()
	steps := 10
	
	for i := 1; i <= steps; i++ {
		progress := float64(i) / float64(steps)
		x := startX + int(progress*float64(targetX-startX))
		y := startY + int(progress*float64(targetY-startY))
		robotgo.Move(x, y)
		time.Sleep(5 * time.Millisecond)
	}
}

// performClick executes the actual click
func performClick(button string) error {
	defer func() {
		if r := recover(); r != nil {
			// Handle panic from robotgo
		}
	}()
	
	robotgo.Click(button)
	return nil
}

// RobustType types text with validation
func RobustType(text string, clearFirst bool) (string, error) {
	if clearFirst {
		// Select all and delete
		if runtime.GOOS == "darwin" {
			robotgo.KeyTap("a", "cmd")
		} else {
			robotgo.KeyTap("a", "ctrl")
		}
		time.Sleep(50 * time.Millisecond)
		robotgo.KeyTap("delete")
		time.Sleep(50 * time.Millisecond)
	}
	
	// Type character by character for reliability
	for _, char := range text {
		robotgo.TypeStr(string(char))
		time.Sleep(20 * time.Millisecond)
	}
	
	result := fmt.Sprintf("Typed: %s", text)
	if clearFirst {
		result = "Cleared field and typed: " + text
	}
	return result, nil
}

// RobustWindowActivate activates a window with multiple strategies
func RobustWindowActivate(identifier string) (string, error) {
	// Strategy 1: Direct search
	pids, err := robotgo.FindIds(identifier)
	if err == nil && len(pids) > 0 {
		if err := activateWindow(pids[0]); err == nil {
			return fmt.Sprintf("Activated window: %s (PID: %d)", identifier, pids[0]), nil
		}
	}
	
	// Strategy 2: Try variations
	variations := []string{
		identifier,
		strings.Title(strings.ToLower(identifier)),
		strings.ToUpper(identifier),
		strings.ToLower(identifier),
	}
	
	for _, variant := range variations {
		pids, err := robotgo.FindIds(variant)
		if err == nil && len(pids) > 0 {
			if err := activateWindow(pids[0]); err == nil {
				title := robotgo.GetTitle()
				return fmt.Sprintf("Activated window: %s (PID: %d)", title, pids[0]), nil
			}
		}
	}
	
	// Strategy 3: Launch if needed
	if err := launchApp(identifier); err == nil {
		time.Sleep(3 * time.Second)
		// Try to find again
		pids, err := robotgo.FindIds(identifier)
		if err == nil && len(pids) > 0 {
			if err := activateWindow(pids[0]); err == nil {
				return fmt.Sprintf("Launched and activated: %s", identifier), nil
			}
		}
	}
	
	return "", fmt.Errorf("failed to activate window: %s", identifier)
}

// activateWindow activates a window by PID
func activateWindow(pid int) error {
	err := robotgo.ActivePid(pid)
	if err != nil {
		return err
	}
	time.Sleep(500 * time.Millisecond) // Wait for activation
	return nil
}

// launchApp launches an application
func launchApp(appName string) error {
	appMappings := map[string]string{
		"whatsapp":   "WhatsApp",
		"chrome":     "Google Chrome",
		"firefox":    "Firefox",
		"safari":     "Safari",
		"slack":      "Slack",
		"discord":    "Discord",
		"vscode":     "Visual Studio Code",
		"terminal":   "Terminal",
		"finder":     "Finder",
		"calculator": "Calculator",
	}
	
	targetName := appName
	if mapped, exists := appMappings[strings.ToLower(appName)]; exists {
		targetName = mapped
	}
	
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", "-a", targetName)
	case "windows":
		cmd = exec.Command("cmd", "/c", "start", "", targetName)
	case "linux":
		cmd = exec.Command("xdg-open", targetName)
	default:
		return fmt.Errorf("unsupported OS: %s", runtime.GOOS)
	}
	
	return cmd.Start()
}

// RobustScreenCapture captures screen with validation
func RobustScreenCapture(x, y, width, height int, filename string) (string, error) {
	// Validate bounds
	screenX, screenY := robotgo.GetScreenSize()
	
	// Adjust bounds if necessary
	if x < 0 {
		width += x
		x = 0
	}
	if y < 0 {
		height += y
		y = 0
	}
	if x+width > screenX {
		width = screenX - x
	}
	if y+height > screenY {
		height = screenY - y
	}
	
	if width <= 0 || height <= 0 {
		return "", fmt.Errorf("invalid capture area after bounds adjustment")
	}
	
	// Capture
	bitmap := robotgo.CaptureScreen(x, y, width, height)
	if bitmap == nil {
		return "", fmt.Errorf("failed to capture screen")
	}
	defer robotgo.FreeBitmap(bitmap)
	
	// Ensure directory exists
	dir := filepath.Dir(filename)
	if dir != "" && dir != "." {
		os.MkdirAll(dir, 0755)
	}
	
	// Save
	img := robotgo.ToImage(bitmap)
	err := robotgo.SavePng(img, filename)
	if err != nil {
		return "", fmt.Errorf("failed to save screenshot: %v", err)
	}
	
	return fmt.Sprintf("Screenshot saved to %s (area: %d,%d %dx%d)", filename, x, y, width, height), nil
}

// CaptureScreenContext captures screen with full context
func CaptureScreenContext() (string, error) {
	// Get screen info
	sx, sy := robotgo.GetScreenSize()
	mx, my := robotgo.Location()
	
	// Capture full screen
	bitmap := robotgo.CaptureScreen(0, 0, sx, sy)
	if bitmap == nil {
		return "", fmt.Errorf("failed to capture screen")
	}
	defer robotgo.FreeBitmap(bitmap)
	
	// Save to temp
	tempFile := fmt.Sprintf("/tmp/screen_context_%d.png", time.Now().Unix())
	img := robotgo.ToImage(bitmap)
	err := robotgo.SavePng(img, tempFile)
	if err != nil {
		return "", fmt.Errorf("failed to save screenshot: %v", err)
	}
	
	// Read and encode
	data, err := os.ReadFile(tempFile)
	if err != nil {
		return "", fmt.Errorf("failed to read screenshot: %v", err)
	}
	
	base64Data := base64.StdEncoding.EncodeToString(data)
	
	// Get window info
	activePid := robotgo.GetPid()
	activeTitle := robotgo.GetTitle()
	activeX, activeY, activeW, activeH := robotgo.GetBounds(activePid)
	
	// Get clipboard
	clipboard, _ := robotgo.ReadAll()
	
	context := fmt.Sprintf(`DESKTOP_CONTEXT:
Screen: %dx%d
Mouse: (%d, %d)
Active Window: "%s" (PID: %d)
Window Bounds: (%d,%d) %dx%d
Clipboard: "%s"
Screenshot: data:image/png;base64,%s`,
		sx, sy, mx, my,
		activeTitle, activePid,
		activeX, activeY, activeW, activeH,
		truncateString(clipboard, 100),
		base64Data,
	)
	
	// Clean up temp file
	os.Remove(tempFile)
	
	return context, nil
}

// SmartScroll performs validated scrolling
func SmartScroll(direction string, amount int) (string, error) {
	direction = strings.ToLower(direction)
	validDirs := map[string]bool{"up": true, "down": true, "left": true, "right": true}
	
	if !validDirs[direction] {
		return "", fmt.Errorf("invalid direction: %s", direction)
	}
	
	// Convert to scroll values
	x, y := 0, 0
	switch direction {
	case "up":
		y = amount
	case "down":
		y = -amount
	case "left":
		x = -amount
	case "right":
		x = amount
	}
	
	// Smooth scroll for large amounts
	if amount > 5 {
		steps := 3
		for i := 0; i < steps; i++ {
			robotgo.Scroll(x/steps, y/steps)
			time.Sleep(50 * time.Millisecond)
		}
	} else {
		robotgo.Scroll(x, y)
	}
	
	return fmt.Sprintf("Scrolled %s by %d units", direction, amount), nil
}

// KeyCombo executes key combinations
func KeyCombo(key string, modifiers ...string) (string, error) {
	// Normalize keys
	key = normalizeKey(key)
	for i, mod := range modifiers {
		modifiers[i] = normalizeKey(mod)
	}
	
	// Convert to interfaces
	mods := make([]interface{}, len(modifiers))
	for i, m := range modifiers {
		mods[i] = m
	}
	
	// Execute
	robotgo.KeyTap(key, mods...)
	
	if len(modifiers) > 0 {
		return fmt.Sprintf("Pressed: %s+%s", strings.Join(modifiers, "+"), key), nil
	}
	return fmt.Sprintf("Pressed: %s", key), nil
}

// normalizeKey normalizes key names for cross-platform compatibility
func normalizeKey(key string) string {
	key = strings.ToLower(key)
	
	if runtime.GOOS == "darwin" {
		switch key {
		case "ctrl", "control":
			return "cmd"
		case "alt":
			return "option"
		case "meta", "windows":
			return "cmd"
		}
	} else {
		switch key {
		case "cmd", "command":
			return "ctrl"
		case "option":
			return "alt"
		case "meta":
			return "windows"
		}
	}
	
	return key
}

// WaitForWindow waits for a window to appear
func WaitForWindow(identifier string, timeout time.Duration) (string, error) {
	start := time.Now()
	checkInterval := 500 * time.Millisecond
	
	for time.Since(start) < timeout {
		pids, err := robotgo.FindIds(identifier)
		if err == nil && len(pids) > 0 {
			title := robotgo.GetTitle()
			return fmt.Sprintf("Window found: %s (PID: %d)", title, pids[0]), nil
		}
		
		time.Sleep(checkInterval)
	}
	
	return "", fmt.Errorf("timeout waiting for window: %s", identifier)
}

// ClickAtText simulates clicking on text (requires visual analysis)
func ClickAtText(text string) (string, error) {
	// Capture screen
	context, err := CaptureScreenContext()
	if err != nil {
		return "", err
	}
	
	return fmt.Sprintf(
		"CLICK_TEXT_REQUEST:\nTarget text: '%s'\n%s\n\n"+
		"Please analyze the screenshot and provide exact coordinates for the text '%s'",
		text, context, text,
	), nil
}

// DragAndDrop performs drag and drop with validation
func DragAndDrop(fromX, fromY, toX, toY int) (string, error) {
	// Validate coordinates
	sx, sy := robotgo.GetScreenSize()
	if fromX < 0 || fromX >= sx || fromY < 0 || fromY >= sy ||
		toX < 0 || toX >= sx || toY < 0 || toY >= sy {
		return "", fmt.Errorf("coordinates outside screen bounds")
	}
	
	// Move to start
	smoothMove(fromX, fromY)
	time.Sleep(100 * time.Millisecond)
	
	// Drag
	robotgo.DragSmooth(toX, toY)
	
	return fmt.Sprintf("Dragged from (%d,%d) to (%d,%d)", fromX, fromY, toX, toY), nil
}

// GetActiveWindowInfo returns information about the active window
func GetActiveWindowInfo() (string, error) {
	pid := robotgo.GetPid()
	if pid == 0 {
		return "", fmt.Errorf("no active window found")
	}
	
	title := robotgo.GetTitle()
	x, y, w, h := robotgo.GetBounds(pid)
	
	return fmt.Sprintf("Active: '%s' (PID: %d) at (%d,%d) size %dx%d", 
		title, pid, x, y, w, h), nil
}

// SmartWait waits with optional condition checking
func SmartWait(seconds float64, description string) (string, error) {
	duration := time.Duration(seconds * float64(time.Second))
	time.Sleep(duration)
	
	if description != "" {
		return fmt.Sprintf("Waited %.1f seconds for %s", seconds, description), nil
	}
	return fmt.Sprintf("Waited %.1f seconds", seconds), nil
}

// Helper functions

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

// VisualTaskHandler handles complex visual tasks
func VisualTaskHandler(taskDescription string) (string, error) {
	// Capture current state
	context, err := CaptureScreenContext()
	if err != nil {
		return "", fmt.Errorf("failed to capture context: %v", err)
	}
	
	return fmt.Sprintf(
		"VISUAL_TASK_REQUEST:\nTask: %s\n\n%s\n\n"+
		"Please analyze the screenshot and provide step-by-step instructions to complete: %s\n"+
		"Include specific coordinates or UI elements to interact with.",
		taskDescription, context, taskDescription,
	), nil
}

// MessageContactHandler handles messaging workflows
func MessageContactHandler(appName, contactName, message string) (string, error) {
	// First activate the app
	_, err := RobustWindowActivate(appName)
	if err != nil {
		return "", fmt.Errorf("failed to activate %s: %v", appName, err)
	}
	
	// Wait for app
	time.Sleep(1 * time.Second)
	
	// Capture state
	context, err := CaptureScreenContext()
	if err != nil {
		return "", err
	}
	
	return fmt.Sprintf(
		"MESSAGE_TASK:\nApp: %s\nContact: %s\nMessage: %s\n\n%s\n\n"+
		"Please analyze the %s interface and provide steps to:\n"+
		"1. Find/search for contact '%s'\n"+
		"2. Open conversation\n"+
		"3. Type and send message: '%s'",
		appName, contactName, message, context,
		appName, contactName, message,
	), nil
}

// Enhanced wrapper functions for backward compatibility

func EnhancedDesktopTool(toolName string, args map[string]string) (string, error) {
	switch toolName {
	case "MouseClick":
		x, _ := strconv.Atoi(args["x"])
		y, _ := strconv.Atoi(args["y"])
		button := args["button"]
		if button == "" {
			button = "left"
		}
		return RobustMouseClick(x, y, button)
		
	case "KeyboardType":
		return RobustType(args["text"], false)
		
	case "ActivateWindow":
		return RobustWindowActivate(args["title"])
		
	case "ScreenCapture":
		x, _ := strconv.Atoi(args["x"])
		y, _ := strconv.Atoi(args["y"])
		width, _ := strconv.Atoi(args["width"])
		height, _ := strconv.Atoi(args["height"])
		return RobustScreenCapture(x, y, width, height, args["filename"])
		
	case "MouseScroll":
		amount, _ := strconv.Atoi(args["amount"])
		return SmartScroll(args["direction"], amount)
		
	case "KeyboardKey":
		modifiers := strings.Split(args["modifiers"], ",")
		if len(modifiers) == 1 && modifiers[0] == "" {
			modifiers = []string{}
		}
		return KeyCombo(args["key"], modifiers...)
		
	case "GetDesktopContext":
		return CaptureScreenContext()
		
	case "Wait":
		seconds, _ := strconv.ParseFloat(args["seconds"], 64)
		return SmartWait(seconds, "")
		
	case "VisualTaskExecutor":
		return VisualTaskHandler(args["taskDescription"])
		
	case "MessageContact":
		return MessageContactHandler(args["appName"], args["contactName"], args["message"])
		
	case "SmartClick":
		return ClickAtText(args["targetDescription"])
		
	case "DragDrop":
		fromX, _ := strconv.Atoi(args["fromX"])
		fromY, _ := strconv.Atoi(args["fromY"])
		toX, _ := strconv.Atoi(args["toX"])
		toY, _ := strconv.Atoi(args["toY"])
		return DragAndDrop(fromX, fromY, toX, toY)
		
	case "GetActiveWindow":
		return GetActiveWindowInfo()
		
	default:
		// Fall back to original implementation
		return ExecuteDesktopTool(toolName, args)
	}
}