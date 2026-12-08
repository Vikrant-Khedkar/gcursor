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

// Global toolkit instance for improved operations
var globalToolkit = &DesktopToolkit{
	mu:             sync.Mutex{},
	lastAction:     time.Now(),
	minActionDelay: 50 * time.Millisecond,
	retryAttempts:  3,
	retryDelay:     100 * time.Millisecond,
}

// DesktopToolkit provides thread-safe desktop operations
type DesktopToolkit struct {
	mu             sync.Mutex
	lastAction     time.Time
	minActionDelay time.Duration
	retryAttempts  int
	retryDelay     time.Duration
}

// ensureActionDelay ensures minimum delay between actions
func (dt *DesktopToolkit) ensureActionDelay() {
	dt.mu.Lock()
	defer dt.mu.Unlock()
	
	if elapsed := time.Since(dt.lastAction); elapsed < dt.minActionDelay {
		time.Sleep(dt.minActionDelay - elapsed)
	}
	dt.lastAction = time.Now()
}

// MouseClickTool performs mouse click at specified coordinates with validation
func MouseClickTool(x, y int, button string) (string, error) {
	globalToolkit.ensureActionDelay()
	
	// Validate coordinates
	screenX, screenY := robotgo.GetScreenSize()
	if x < 0 || x >= screenX || y < 0 || y >= screenY {
		return "", fmt.Errorf("coordinates (%d, %d) outside screen bounds (%dx%d)", x, y, screenX, screenY)
	}
	
	// Validate button type
	button = strings.ToLower(button)
	validButtons := map[string]bool{
		"left":   true,
		"right":  true,
		"center": true,
		"middle": true,
	}

	if !validButtons[button] {
		return "", fmt.Errorf("invalid button type: %s. Valid types: left, right, center, middle", button)
	}

	// Smooth move to position
	smoothMouseMove(x, y)
	time.Sleep(50 * time.Millisecond)
	
	// Verify position
	actualX, actualY := robotgo.Location()
	if absInt(actualX-x) > 5 || absInt(actualY-y) > 5 {
		// Try direct move
		robotgo.Move(x, y)
		time.Sleep(30 * time.Millisecond)
	}
	
	// Perform click with retry
	for i := 0; i < globalToolkit.retryAttempts; i++ {
		if err := safeClick(button); err == nil {
			return fmt.Sprintf("Mouse clicked at (%d, %d) with %s button", x, y, button), nil
		}
		time.Sleep(globalToolkit.retryDelay)
	}

	return fmt.Sprintf("Mouse clicked at (%d, %d) with %s button", x, y, button), nil
}

// MouseMoveTool moves mouse to specified coordinates with smooth movement
func MouseMoveTool(x, y int) (string, error) {
	globalToolkit.ensureActionDelay()
	
	// Validate coordinates
	screenX, screenY := robotgo.GetScreenSize()
	if x < 0 || x >= screenX || y < 0 || y >= screenY {
		return "", fmt.Errorf("coordinates (%d, %d) outside screen bounds (%dx%d)", x, y, screenX, screenY)
	}
	
	smoothMouseMove(x, y)
	return fmt.Sprintf("Mouse moved to (%d, %d)", x, y), nil
}

// MouseScrollTool scrolls mouse wheel
func MouseScrollTool(direction string, amount int) (string, error) {
	validDirections := map[string]bool{
		"up":    true,
		"down":  true,
		"left":  true,
		"right": true,
	}

	if !validDirections[strings.ToLower(direction)] {
		return "", fmt.Errorf("invalid direction: %s. Valid directions: up, down, left, right", direction)
	}

	// Convert direction to scroll parameters
	var x, y int
	switch strings.ToLower(direction) {
	case "up":
		y = amount
	case "down":
		y = -amount
	case "left":
		x = -amount
	case "right":
		x = amount
	}

	robotgo.Scroll(x, y)
	return fmt.Sprintf("Scrolled %s by %d units", direction, amount), nil
}

// KeyboardTypeTool types text with configurable speed for reliability
func KeyboardTypeTool(text string) (string, error) {
	globalToolkit.ensureActionDelay()
	
	// Type character by character for better reliability
	for _, char := range text {
		robotgo.TypeStr(string(char))
		time.Sleep(20 * time.Millisecond)
	}
	
	return fmt.Sprintf("Typed: %s", text), nil
}

// KeyboardKeyTool presses a key or key combination with cross-platform support
func KeyboardKeyTool(key string, modifiers ...string) (string, error) {
	globalToolkit.ensureActionDelay()
	
	// Normalize key names for cross-platform compatibility
	key = normalizeKeyName(key)
	for i, mod := range modifiers {
		modifiers[i] = normalizeKeyName(mod)
	}
	
	if len(modifiers) == 0 {
		robotgo.KeyTap(key)
		return fmt.Sprintf("Pressed key: %s", key), nil
	}

	// Handle key combinations - convert []string to []interface{}
	modifierInterfaces := make([]interface{}, len(modifiers))
	for i, mod := range modifiers {
		modifierInterfaces[i] = mod
	}

	robotgo.KeyTap(key, modifierInterfaces...)
	return fmt.Sprintf("Pressed key combination: %s + %s", strings.Join(modifiers, " + "), key), nil
}

// ScreenCaptureTool captures a screenshot with validation
func ScreenCaptureTool(x, y, width, height int, filename string) (string, error) {
	globalToolkit.ensureActionDelay()
	
	// Validate and adjust bounds
	screenX, screenY := robotgo.GetScreenSize()
	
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
	
	// Ensure directory exists
	dir := filepath.Dir(filename)
	if dir != "" && dir != "." {
		os.MkdirAll(dir, 0755)
	}
	
	// Capture the specified area
	bit := robotgo.CaptureScreen(x, y, width, height)
	if bit == nil {
		return "", fmt.Errorf("failed to capture screen")
	}
	defer robotgo.FreeBitmap(bit)

	// Convert to image and save
	img := robotgo.ToImage(bit)
	err := robotgo.SavePng(img, filename)
	if err != nil {
		return "", fmt.Errorf("failed to save screenshot: %v", err)
	}

	return fmt.Sprintf("Screenshot saved to %s (area: %d,%d %dx%d)", filename, x, y, width, height), nil
}

// ScreenFullCaptureTool captures full screen
func ScreenFullCaptureTool(filename string) (string, error) {
	// Get screen size
	sx, sy := robotgo.GetScreenSize()

	// Capture full screen
	bit := robotgo.CaptureScreen(0, 0, sx, sy)
	defer robotgo.FreeBitmap(bit)

	// Convert to image and save
	img := robotgo.ToImage(bit)
	err := robotgo.SavePng(img, filename)
	if err != nil {
		return "", fmt.Errorf("failed to save full screenshot: %v", err)
	}

	return fmt.Sprintf("Full screenshot saved to %s (%dx%d)", filename, sx, sy), nil
}

// ScreenSizeTool gets screen dimensions
func ScreenSizeTool() (string, error) {
	sx, sy := robotgo.GetScreenSize()
	return fmt.Sprintf("Screen size: %dx%d", sx, sy), nil
}

// MouseLocationTool gets current mouse position
func MouseLocationTool() (string, error) {
	x, y := robotgo.Location()
	return fmt.Sprintf("Mouse location: (%d, %d)", x, y), nil
}

// GetPixelColorTool gets pixel color at specified coordinates
func GetPixelColorTool(x, y int) (string, error) {
	color := robotgo.GetPixelColor(x, y)
	return fmt.Sprintf("Pixel color at (%d, %d): %s", x, y, color), nil
}

// LaunchApplicationTool launches an application with improved cross-platform support
func LaunchApplicationTool(appName string) (string, error) {
	globalToolkit.ensureActionDelay()
	
	// Create a mapping of common app names to their exact desktop app names
	desktopAppNames := map[string]string{
		"whatsapp":   "WhatsApp",
		"chrome":     "Google Chrome",
		"firefox":    "Firefox",
		"safari":     "Safari",
		"slack":      "Slack",
		"discord":    "Discord",
		"telegram":   "Telegram",
		"spotify":    "Spotify",
		"zoom":       "zoom.us",
		"teams":      "Microsoft Teams",
		"vscode":     "Visual Studio Code",
		"code":       "Visual Studio Code",
		"terminal":   "Terminal",
		"finder":     "Finder",
		"calculator": "Calculator",
		"calendar":   "Calendar",
		"mail":       "Mail",
		"notes":      "Notes",
		"photos":     "Photos",
		"music":      "Music",
		"messages":   "Messages",
		"facetime":   "FaceTime",
	}

	// Normalize the app name (lowercase for lookup)
	normalizedName := strings.ToLower(appName)

	// Use the exact desktop app name if we have a mapping
	var targetAppName string
	if exactName, exists := desktopAppNames[normalizedName]; exists {
		targetAppName = exactName
	} else {
		// Fall back to the original name (capitalize first letter)
		targetAppName = strings.Title(strings.ToLower(appName))
	}

	var cmd *exec.Cmd

	// Platform-specific launch commands
	switch runtime.GOOS {
	case "darwin":
		// macOS: Use open -a for applications
		cmd = exec.Command("open", "-a", targetAppName)
	case "windows":
		// Windows: Use start command
		cmd = exec.Command("cmd", "/c", "start", "", targetAppName)
	case "linux":
		// Linux: Try xdg-open first
		cmd = exec.Command("xdg-open", targetAppName)
	default:
		return "", fmt.Errorf("unsupported platform: %s", runtime.GOOS)
	}

	err := cmd.Start()
	if err != nil {
		// If the exact name fails, try some variations
		variations := []string{
			appName,                  // Original input
			strings.Title(appName),   // Title case
			strings.ToUpper(appName), // Upper case
		}

		var lastErr error
		for _, variation := range variations {
			switch runtime.GOOS {
			case "darwin":
				cmd = exec.Command("open", "-a", variation)
			case "windows":
				cmd = exec.Command("cmd", "/c", "start", "", variation)
			case "linux":
				cmd = exec.Command("xdg-open", variation)
			}
			
			if err := cmd.Start(); err == nil {
				targetAppName = variation
				lastErr = nil
				break
			} else {
				lastErr = err
			}
		}

		if lastErr != nil {
			return "", fmt.Errorf("failed to launch application %s (tried %s): %v", appName, targetAppName, lastErr)
		}
	}

	// Wait a moment for the application to start
	time.Sleep(2 * time.Second)

	return fmt.Sprintf("Launched desktop application: %s", targetAppName), nil
}

// FindWindowTool finds a window by title and returns its properties
func FindWindowTool(title string) (string, error) {
	pids, err := robotgo.FindIds(title)
	if err != nil {
		return "", fmt.Errorf("failed to find window: %v", err)
	}

	if len(pids) == 0 {
		return "", fmt.Errorf("no window found with title containing: %s", title)
	}

	// Get the first matching window
	pid := pids[0]
	x, y, w, h := robotgo.GetBounds(pid)

	return fmt.Sprintf("Found window '%s' (PID: %d) at position (%d, %d) with size %dx%d", title, pid, x, y, w, h), nil
}

// ActivateWindowTool activates/focuses a window with improved search
func ActivateWindowTool(title string) (string, error) {
	globalToolkit.ensureActionDelay()
	
	// Try multiple search strategies
	var pids []int
	var err error
	
	// Strategy 1: Direct search
	pids, err = robotgo.FindIds(title)
	
	// Strategy 2: Try case variations if no match
	if err != nil || len(pids) == 0 {
		variations := []string{
			title,
			strings.ToLower(title),
			strings.ToUpper(title),
			strings.Title(strings.ToLower(title)),
		}
		
		for _, variant := range variations {
			pids, err = robotgo.FindIds(variant)
			if err == nil && len(pids) > 0 {
				break
			}
		}
	}

	if err != nil {
		return "", fmt.Errorf("failed to find window: %v", err)
	}

	if len(pids) == 0 {
		return "", fmt.Errorf("no window found with title containing: %s", title)
	}

	// Activate the first matching window
	pid := pids[0]
	err = robotgo.ActivePid(pid)
	if err != nil {
		return "", fmt.Errorf("failed to activate window: %v", err)
	}
	
	// Wait for activation to complete
	time.Sleep(200 * time.Millisecond)

	return fmt.Sprintf("Activated window: %s (PID: %d)", title, pid), nil
}

// ClipboardCopyTool copies text to clipboard
func ClipboardCopyTool(text string) (string, error) {
	robotgo.WriteAll(text)
	return fmt.Sprintf("Copied to clipboard: %s", text), nil
}

// ClipboardPasteTool pastes from clipboard
func ClipboardPasteTool() (string, error) {
	text, err := robotgo.ReadAll()
	if err != nil {
		return "", fmt.Errorf("failed to read clipboard: %v", err)
	}

	robotgo.TypeStr(text)
	return fmt.Sprintf("Pasted from clipboard: %s", text), nil
}

// ClipboardGetTool gets clipboard content without pasting
func ClipboardGetTool() (string, error) {
	text, err := robotgo.ReadAll()
	if err != nil {
		return "", fmt.Errorf("failed to read clipboard: %v", err)
	}

	return fmt.Sprintf("Clipboard content: %s", text), nil
}

// DragDropTool performs drag and drop from one location to another
func DragDropTool(fromX, fromY, toX, toY int) (string, error) {
	// Move to start position
	robotgo.Move(fromX, fromY)
	time.Sleep(100 * time.Millisecond)

	// Start drag
	robotgo.DragSmooth(toX, toY)

	return fmt.Sprintf("Dragged from (%d, %d) to (%d, %d)", fromX, fromY, toX, toY), nil
}

// WaitTool waits for a specified duration
func WaitTool(seconds float64) (string, error) {
	duration := time.Duration(seconds * float64(time.Second))
	time.Sleep(duration)
	return fmt.Sprintf("Waited for %.2f seconds", seconds), nil
}

// FindImageTool finds an image on screen and returns its location
func FindImageTool(imagePath string) (string, error) {
	// Note: This is a simplified implementation
	// For full image recognition, additional libraries would be needed
	return "", fmt.Errorf("image search not implemented in this version - use coordinates instead")
}

// ClickImageTool finds an image and clicks on it
func ClickImageTool(imagePath string) (string, error) {
	// Note: This is a simplified implementation
	// For full image recognition, additional libraries would be needed
	return "", fmt.Errorf("image click not implemented in this version - use coordinates instead")
}

// GetActiveWindowTool gets information about the currently active window
func GetActiveWindowTool() (string, error) {
	pid := robotgo.GetPid()
	title := robotgo.GetTitle()
	x, y, w, h := robotgo.GetBounds(pid)

	return fmt.Sprintf("Active window: '%s' (PID: %d) at (%d, %d) size %dx%d", title, pid, x, y, w, h), nil
}

// MinimizeWindowTool minimizes a window by title
func MinimizeWindowTool(title string) (string, error) {
	pids, err := robotgo.FindIds(title)
	if err != nil {
		return "", fmt.Errorf("failed to find window: %v", err)
	}

	if len(pids) == 0 {
		return "", fmt.Errorf("no window found with title containing: %s", title)
	}

	// Minimize the first matching window
	pid := pids[0]
	robotgo.MinWindow(pid)

	return fmt.Sprintf("Minimized window: %s (PID: %d)", title, pid), nil
}

// MaximizeWindowTool maximizes a window by title
func MaximizeWindowTool(title string) (string, error) {
	pids, err := robotgo.FindIds(title)
	if err != nil {
		return "", fmt.Errorf("failed to find window: %v", err)
	}

	if len(pids) == 0 {
		return "", fmt.Errorf("no window found with title containing: %s", title)
	}

	// Maximize the first matching window
	pid := pids[0]
	robotgo.MaxWindow(pid)

	return fmt.Sprintf("Maximized window: %s (PID: %d)", title, pid), nil
}

// GetDesktopContextTool captures current desktop state for AI analysis
func GetDesktopContextTool() (string, error) {
	// Capture full screenshot
	sx, sy := robotgo.GetScreenSize()
	bit := robotgo.CaptureScreen(0, 0, sx, sy)
	defer robotgo.FreeBitmap(bit)

	// Convert to image and save temporarily
	img := robotgo.ToImage(bit)
	tempFile := "/tmp/gcursor_context.png"
	err := robotgo.SavePng(img, tempFile)
	if err != nil {
		return "", fmt.Errorf("failed to save context screenshot: %v", err)
	}

	// Read image and encode to base64
	imageData, err := os.ReadFile(tempFile)
	if err != nil {
		return "", fmt.Errorf("failed to read context screenshot: %v", err)
	}

	imageBase64 := base64.StdEncoding.EncodeToString(imageData)

	// Get current context information
	mouseX, mouseY := robotgo.Location()
	activePid := robotgo.GetPid()
	activeTitle := robotgo.GetTitle()
	clipboardText, _ := robotgo.ReadAll()

	// Get active window bounds
	winX, winY, winW, winH := robotgo.GetBounds(activePid)

	// Create structured context
	context := fmt.Sprintf(`DESKTOP_CONTEXT:
Screen Size: %dx%d
Mouse Position: (%d, %d)
Active Window: "%s" (PID: %d)
Active Window Bounds: (%d, %d) %dx%d
Clipboard Content: "%s"
Screenshot: data:image/png;base64,%s`,
		sx, sy, mouseX, mouseY, activeTitle, activePid,
		winX, winY, winW, winH, clipboardText, imageBase64)

	return context, nil
}

// GetDesktopContextCompactTool captures minimal desktop state without full screenshot
func GetDesktopContextCompactTool() (string, error) {
	// Get current context information without screenshot
	sx, sy := robotgo.GetScreenSize()
	mouseX, mouseY := robotgo.Location()
	activePid := robotgo.GetPid()
	activeTitle := robotgo.GetTitle()
	clipboardText, _ := robotgo.ReadAll()

	// Get active window bounds
	winX, winY, winW, winH := robotgo.GetBounds(activePid)

	// Create compact context
	context := fmt.Sprintf(`DESKTOP_CONTEXT_COMPACT:
Screen Size: %dx%d
Mouse Position: (%d, %d)
Active Window: "%s" (PID: %d)
Active Window Bounds: (%d, %d) %dx%d
Clipboard Content: "%s"`,
		sx, sy, mouseX, mouseY, activeTitle, activePid,
		winX, winY, winW, winH, clipboardText)

	return context, nil
}

// GetRegionContextTool captures a specific region of the screen for AI analysis
func GetRegionContextTool(x, y, width, height int) (string, error) {
	// Capture specified region
	bit := robotgo.CaptureScreen(x, y, width, height)
	defer robotgo.FreeBitmap(bit)

	// Convert to image and save temporarily
	img := robotgo.ToImage(bit)
	tempFile := "/tmp/gcursor_region_context.png"
	err := robotgo.SavePng(img, tempFile)
	if err != nil {
		return "", fmt.Errorf("failed to save region screenshot: %v", err)
	}

	// Read image and encode to base64
	imageData, err := os.ReadFile(tempFile)
	if err != nil {
		return "", fmt.Errorf("failed to read region screenshot: %v", err)
	}

	imageBase64 := base64.StdEncoding.EncodeToString(imageData)

	// Get current context information
	mouseX, mouseY := robotgo.Location()
	activePid := robotgo.GetPid()
	activeTitle := robotgo.GetTitle()

	// Create structured context
	context := fmt.Sprintf(`REGION_CONTEXT:
Captured Region: (%d, %d) %dx%d
Mouse Position: (%d, %d)
Active Window: "%s" (PID: %d)
Screenshot: data:image/png;base64,%s`,
		x, y, width, height, mouseX, mouseY, activeTitle, activePid, imageBase64)

	return context, nil
}

// InteractWithAppTool provides intelligent app interaction using visual feedback
func InteractWithAppTool(appName, action string) (string, error) {
	// First, try to activate the app
	activateResult, err := ActivateWindowTool(appName)
	if err != nil {
		// If activation fails, try to launch the app
		_, err := LaunchApplicationTool(appName)
		if err != nil {
			return "", fmt.Errorf("failed to launch %s: %v", appName, err)
		}

		// Wait for app to launch
		time.Sleep(2 * time.Second)

		// Try to activate again
		activateResult, err = ActivateWindowTool(appName)
		if err != nil {
			return "", fmt.Errorf("launched %s but failed to activate: %v", appName, err)
		}
	}

	// Give the app time to become active
	time.Sleep(1 * time.Second)

	// Capture current state for AI analysis
	contextResult, err := GetDesktopContextTool()
	if err != nil {
		return fmt.Sprintf("Activated %s but failed to capture context: %v", appName, err), nil
	}

	return fmt.Sprintf("Successfully activated %s. %s\n\nNEXT_ACTION_NEEDED: %s\n\nCURRENT_SCREEN_STATE:\n%s\n\nPLANNING_INSTRUCTION: Analyze the screen and determine the FIRST step needed to accomplish '%s'. This might require finding a search box, clicking a specific button, or navigating to a different section before proceeding.",
		appName, activateResult, action, contextResult, action), nil
}

// SmartClickTool performs intelligent clicking based on visual context and description
func SmartClickTool(targetDescription string) (string, error) {
	// First capture the current state
	contextResult, err := GetDesktopContextTool()
	if err != nil {
		return "", fmt.Errorf("failed to capture desktop context: %v", err)
	}

	// Return context for AI to analyze and determine click coordinates
	return fmt.Sprintf("SMART_CLICK_REQUEST('%s'):\n%s\n\nPlease analyze the screenshot and provide specific click coordinates for: %s",
		targetDescription, contextResult, targetDescription), nil
}

// TypeInActiveAppTool types text in the currently active application
func TypeInActiveAppTool(text string) (string, error) {
	// Get current active window info
	activeTitle := robotgo.GetTitle()

	// Type the text
	robotgo.TypeStr(text)

	return fmt.Sprintf("Typed '%s' in active window: %s", text, activeTitle), nil
}

// OpenUrlInBrowserTool opens a URL in the default browser
func OpenUrlInBrowserTool(url string) (string, error) {
	var cmd *exec.Cmd

	// Use open command on macOS to open URL in default browser
	cmd = exec.Command("open", url)

	err := cmd.Start()
	if err != nil {
		return "", fmt.Errorf("failed to open URL %s: %v", url, err)
	}

	// Wait a moment for browser to start
	time.Sleep(2 * time.Second)

	return fmt.Sprintf("Opened URL: %s in default browser", url), nil
}

// AnalyzeAndPlanNextStepTool analyzes current screen and suggests next action
func AnalyzeAndPlanNextStepTool(currentGoal string) (string, error) {
	// Capture current state for AI analysis
	contextResult, err := GetDesktopContextTool()
	if err != nil {
		return "", fmt.Errorf("failed to capture desktop context: %v", err)
	}

	return fmt.Sprintf("WORKFLOW_ANALYSIS_REQUEST:\nGOAL: %s\n\n%s\n\nINSTRUCTIONS: Based on the screenshot, determine the NEXT SPECIFIC ACTION needed to accomplish the goal. Provide:\n1. The exact UI element to interact with\n2. The specific coordinates or description\n3. The type of action (click, type, scroll, etc.)\n4. What this step accomplishes toward the goal\n\nIf the goal requires multiple steps (like finding a contact), identify just the FIRST step needed.",
		currentGoal, contextResult), nil
}

// ExecuteSequentialStepTool executes a step and captures the result for next planning
func ExecuteSequentialStepTool(stepDescription, actionType, target string) (string, error) {
	var result string
	var err error

	switch strings.ToLower(actionType) {
	case "click":
		result, err = SmartClickTool(target)
	case "type":
		result, err = TypeInActiveAppTool(target)
	case "scroll":
		// Parse scroll direction and amount
		parts := strings.Split(target, ",")
		direction := "down"
		amount := 3
		if len(parts) > 0 {
			direction = strings.TrimSpace(parts[0])
		}
		if len(parts) > 1 {
			if amt, parseErr := strconv.Atoi(strings.TrimSpace(parts[1])); parseErr == nil {
				amount = amt
			}
		}
		result, err = MouseScrollTool(direction, amount)
	case "wait":
		// Parse wait time
		waitTime := 1.0
		if time, parseErr := strconv.ParseFloat(target, 64); parseErr == nil {
			waitTime = time
		}
		result, err = WaitTool(waitTime)
	default:
		return "", fmt.Errorf("unknown action type: %s", actionType)
	}

	if err != nil {
		return "", fmt.Errorf("failed to execute step '%s': %v", stepDescription, err)
	}

	// Wait for UI to update
	time.Sleep(500 * time.Millisecond)

	// Capture new state after action
	newContextResult, err := GetDesktopContextTool()
	if err != nil {
		return fmt.Sprintf("Executed step '%s': %s\nFailed to capture new state: %v", stepDescription, result, err), nil
	}

	return fmt.Sprintf("STEP_COMPLETED: %s\nACTION_RESULT: %s\n\nNEW_SCREEN_STATE:\n%s\n\nNext, analyze if the goal is complete or if another step is needed.",
		stepDescription, result, newContextResult), nil
}

// LaunchDesktopAppTool specifically launches desktop applications (never web versions)
func LaunchDesktopAppTool(appName string) (string, error) {
	// Force desktop app launch by checking if app is installed first
	checkCmd := exec.Command("mdfind", fmt.Sprintf("kMDItemKind == 'Application' && kMDItemDisplayName == '%s'", appName))
	output, err := checkCmd.Output()

	if err == nil && len(output) > 0 {
		// App found, launch it directly
		cmd := exec.Command("open", "-a", appName)
		err := cmd.Start()
		if err != nil {
			return "", fmt.Errorf("failed to launch desktop app %s: %v", appName, err)
		}
		time.Sleep(2 * time.Second)
		return fmt.Sprintf("Launched desktop application: %s", appName), nil
	}

	// Fall back to the enhanced launch logic
	return LaunchApplicationTool(appName)
}

// VisualTaskExecutorTool handles any visual task using AI-powered screen analysis
func VisualTaskExecutorTool(taskDescription string) (string, error) {
	// Step 1: Capture current desktop state for AI analysis
	contextResult, err := GetDesktopContextTool()
	if err != nil {
		return "", fmt.Errorf("failed to capture desktop context: %v", err)
	}

	// Step 2: Analyze screen and plan the approach for the given task
	analysisResult, err := AnalyzeAndPlanNextStepTool(taskDescription)
	if err != nil {
		return "", fmt.Errorf("failed to analyze screen for task '%s': %v", taskDescription, err)
	}

	// Return the analysis and context for the AI to process and execute next steps
	return fmt.Sprintf("VISUAL_TASK_ANALYSIS: %s\n\nCURRENT_DESKTOP_STATE:\n%s\n\nNEXT_STEP_ANALYSIS:\n%s\n\nINSTRUCTIONS: The AI should now analyze the visual context and execute the necessary steps using available tools like SmartClick, TypeInActiveApp, KeyboardKey, MouseClick, etc. to complete the task: '%s'",
		taskDescription, contextResult, analysisResult, taskDescription), nil
}

// MessageContactTool handles the entire workflow of messaging a contact in an app like WhatsApp
func MessageContactTool(appName, contactName, message string) (string, error) {
	// Use the universal visual task executor for messaging
	taskDescription := fmt.Sprintf("Open %s, find contact '%s', and send message '%s'", appName, contactName, message)
	return VisualTaskExecutorTool(taskDescription)
}

// parseDesktopArgs parses string arguments to appropriate types for desktop tools
func parseDesktopArgs(args map[string]string, toolName string) (map[string]interface{}, error) {
	result := make(map[string]interface{})

	for k, v := range args {
		switch k {
		case "x", "y", "width", "height", "amount", "fromX", "fromY", "toX", "toY":
			// Convert to int
			val, err := strconv.Atoi(v)
			if err != nil {
				return nil, fmt.Errorf("invalid integer value for %s: %s", k, v)
			}
			result[k] = val
		case "seconds":
			// Convert to float64
			val, err := strconv.ParseFloat(v, 64)
			if err != nil {
				return nil, fmt.Errorf("invalid float value for %s: %s", k, v)
			}
			result[k] = val
		case "button", "direction", "key", "text", "filename", "appName", "title", "imagePath", "action", "targetDescription", "url", "currentGoal", "stepDescription", "actionType", "target", "taskDescription", "contactName", "message":
			// Keep as string
			result[k] = v
		case "modifiers":
			// Split comma-separated modifiers
			if v != "" {
				result[k] = strings.Split(v, ",")
			} else {
				result[k] = []string{}
			}
		default:
			result[k] = v
		}
	}

	return result, nil
}

// Helper functions for improved reliability

// smoothMouseMove performs smooth mouse movement
func smoothMouseMove(targetX, targetY int) {
	startX, startY := robotgo.Location()
	steps := 10
	
	for i := 1; i <= steps; i++ {
		progress := float64(i) / float64(steps)
		// Use easing for natural movement
		eased := easeInOutQuad(progress)
		
		x := startX + int(eased*float64(targetX-startX))
		y := startY + int(eased*float64(targetY-startY))
		
		robotgo.Move(x, y)
		time.Sleep(5 * time.Millisecond)
	}
}

// easeInOutQuad provides smooth acceleration/deceleration
func easeInOutQuad(t float64) float64 {
	if t < 0.5 {
		return 2 * t * t
	}
	return -1 + (4-2*t)*t
}

// safeClick performs click with panic recovery
func safeClick(button string) error {
	defer func() {
		if r := recover(); r != nil {
			// Handle panic from robotgo
		}
	}()
	
	robotgo.Click(button)
	return nil
}

// absInt returns absolute value of integer
func absInt(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// normalizeKeyName normalizes key names for cross-platform compatibility
func normalizeKeyName(key string) string {
	key = strings.ToLower(key)
	
	if runtime.GOOS == "darwin" {
		switch key {
		case "ctrl", "control":
			return "cmd"
		case "alt":
			return "option"
		case "meta", "windows", "win":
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

// executeDesktopTool executes a desktop automation tool
func ExecuteDesktopTool(toolName string, args map[string]string) (string, error) {
	parsedArgs, err := parseDesktopArgs(args, toolName)
	if err != nil {
		return "", err
	}

	switch toolName {
	case "MouseClick":
		x, ok1 := parsedArgs["x"].(int)
		y, ok2 := parsedArgs["y"].(int)
		button, ok3 := parsedArgs["button"].(string)

		if !ok1 || !ok2 || !ok3 {
			return "", fmt.Errorf("MouseClick requires x, y (int) and button (string) parameters")
		}
		return MouseClickTool(x, y, button)

	case "MouseMove":
		x, ok1 := parsedArgs["x"].(int)
		y, ok2 := parsedArgs["y"].(int)

		if !ok1 || !ok2 {
			return "", fmt.Errorf("MouseMove requires x and y (int) parameters")
		}
		return MouseMoveTool(x, y)

	case "MouseScroll":
		direction, ok1 := parsedArgs["direction"].(string)
		amount, ok2 := parsedArgs["amount"].(int)

		if !ok1 || !ok2 {
			return "", fmt.Errorf("MouseScroll requires direction (string) and amount (int) parameters")
		}
		return MouseScrollTool(direction, amount)

	case "KeyboardType":
		text, ok := parsedArgs["text"].(string)
		if !ok {
			return "", fmt.Errorf("KeyboardType requires text (string) parameter")
		}
		return KeyboardTypeTool(text)

	case "KeyboardKey":
		key, ok1 := parsedArgs["key"].(string)
		if !ok1 {
			return "", fmt.Errorf("KeyboardKey requires key (string) parameter")
		}

		modifiers, ok2 := parsedArgs["modifiers"].([]string)
		if !ok2 {
			modifiers = []string{}
		}

		return KeyboardKeyTool(key, modifiers...)

	case "ScreenCapture":
		x, ok1 := parsedArgs["x"].(int)
		y, ok2 := parsedArgs["y"].(int)
		width, ok3 := parsedArgs["width"].(int)
		height, ok4 := parsedArgs["height"].(int)
		filename, ok5 := parsedArgs["filename"].(string)

		if !ok1 || !ok2 || !ok3 || !ok4 || !ok5 {
			return "", fmt.Errorf("ScreenCapture requires x, y, width, height (int) and filename (string) parameters")
		}
		return ScreenCaptureTool(x, y, width, height, filename)

	case "ScreenFullCapture":
		filename, ok := parsedArgs["filename"].(string)
		if !ok {
			return "", fmt.Errorf("ScreenFullCapture requires filename (string) parameter")
		}
		return ScreenFullCaptureTool(filename)

	case "ScreenSize":
		return ScreenSizeTool()

	case "MouseLocation":
		return MouseLocationTool()

	case "GetPixelColor":
		x, ok1 := parsedArgs["x"].(int)
		y, ok2 := parsedArgs["y"].(int)

		if !ok1 || !ok2 {
			return "", fmt.Errorf("GetPixelColor requires x and y (int) parameters")
		}
		return GetPixelColorTool(x, y)

	case "LaunchApplication":
		appName, ok := parsedArgs["appName"].(string)
		if !ok {
			return "", fmt.Errorf("LaunchApplication requires appName (string) parameter")
		}
		return LaunchApplicationTool(appName)

	case "FindWindow":
		title, ok := parsedArgs["title"].(string)
		if !ok {
			return "", fmt.Errorf("FindWindow requires title (string) parameter")
		}
		return FindWindowTool(title)

	case "ActivateWindow":
		title, ok := parsedArgs["title"].(string)
		if !ok {
			return "", fmt.Errorf("ActivateWindow requires title (string) parameter")
		}
		return ActivateWindowTool(title)

	case "ClipboardCopy":
		text, ok := parsedArgs["text"].(string)
		if !ok {
			return "", fmt.Errorf("ClipboardCopy requires text (string) parameter")
		}
		return ClipboardCopyTool(text)

	case "ClipboardPaste":
		return ClipboardPasteTool()

	case "ClipboardGet":
		return ClipboardGetTool()

	case "DragDrop":
		fromX, ok1 := parsedArgs["fromX"].(int)
		fromY, ok2 := parsedArgs["fromY"].(int)
		toX, ok3 := parsedArgs["toX"].(int)
		toY, ok4 := parsedArgs["toY"].(int)

		if !ok1 || !ok2 || !ok3 || !ok4 {
			return "", fmt.Errorf("DragDrop requires fromX, fromY, toX, toY (int) parameters")
		}
		return DragDropTool(fromX, fromY, toX, toY)

	case "Wait":
		seconds, ok := parsedArgs["seconds"].(float64)
		if !ok {
			return "", fmt.Errorf("Wait requires seconds (float) parameter")
		}
		return WaitTool(seconds)

	case "FindImage":
		imagePath, ok := parsedArgs["imagePath"].(string)
		if !ok {
			return "", fmt.Errorf("FindImage requires imagePath (string) parameter")
		}
		return FindImageTool(imagePath)

	case "ClickImage":
		imagePath, ok := parsedArgs["imagePath"].(string)
		if !ok {
			return "", fmt.Errorf("ClickImage requires imagePath (string) parameter")
		}
		return ClickImageTool(imagePath)

	case "GetActiveWindow":
		return GetActiveWindowTool()

	case "MinimizeWindow":
		title, ok := parsedArgs["title"].(string)
		if !ok {
			return "", fmt.Errorf("MinimizeWindow requires title (string) parameter")
		}
		return MinimizeWindowTool(title)

	case "MaximizeWindow":
		title, ok := parsedArgs["title"].(string)
		if !ok {
			return "", fmt.Errorf("MaximizeWindow requires title (string) parameter")
		}
		return MaximizeWindowTool(title)

	case "GetDesktopContext":
		return GetDesktopContextTool()

	case "GetDesktopContextCompact":
		return GetDesktopContextCompactTool()

	case "GetRegionContext":
		x, ok1 := parsedArgs["x"].(int)
		y, ok2 := parsedArgs["y"].(int)
		width, ok3 := parsedArgs["width"].(int)
		height, ok4 := parsedArgs["height"].(int)

		if !ok1 || !ok2 || !ok3 || !ok4 {
			return "", fmt.Errorf("GetRegionContext requires x, y, width, height (int) parameters")
		}
		return GetRegionContextTool(x, y, width, height)

	case "InteractWithApp":
		appName, ok1 := parsedArgs["appName"].(string)
		action, ok2 := parsedArgs["action"].(string)

		if !ok1 || !ok2 {
			return "", fmt.Errorf("InteractWithApp requires appName and action (string) parameters")
		}
		return InteractWithAppTool(appName, action)

	case "SmartClick":
		targetDescription, ok := parsedArgs["targetDescription"].(string)
		if !ok {
			return "", fmt.Errorf("SmartClick requires targetDescription (string) parameter")
		}
		return SmartClickTool(targetDescription)

	case "TypeInActiveApp":
		text, ok := parsedArgs["text"].(string)
		if !ok {
			return "", fmt.Errorf("TypeInActiveApp requires text (string) parameter")
		}
		return TypeInActiveAppTool(text)

	case "OpenUrlInBrowser":
		url, ok := parsedArgs["url"].(string)
		if !ok {
			return "", fmt.Errorf("OpenUrlInBrowser requires url (string) parameter")
		}
		return OpenUrlInBrowserTool(url)

	case "LaunchDesktopApp":
		appName, ok := parsedArgs["appName"].(string)
		if !ok {
			return "", fmt.Errorf("LaunchDesktopApp requires appName (string) parameter")
		}
		return LaunchDesktopAppTool(appName)

	case "AnalyzeAndPlanNextStep":
		currentGoal, ok := parsedArgs["currentGoal"].(string)
		if !ok {
			return "", fmt.Errorf("AnalyzeAndPlanNextStep requires currentGoal (string) parameter")
		}
		return AnalyzeAndPlanNextStepTool(currentGoal)

	case "ExecuteSequentialStep":
		stepDescription, ok1 := parsedArgs["stepDescription"].(string)
		actionType, ok2 := parsedArgs["actionType"].(string)
		target, ok3 := parsedArgs["target"].(string)

		if !ok1 || !ok2 || !ok3 {
			return "", fmt.Errorf("ExecuteSequentialStep requires stepDescription, actionType, and target (string) parameters")
		}
		return ExecuteSequentialStepTool(stepDescription, actionType, target)

	case "MessageContact":
		appName, ok1 := parsedArgs["appName"].(string)
		contactName, ok2 := parsedArgs["contactName"].(string)
		message, ok3 := parsedArgs["message"].(string)

		if !ok1 || !ok2 || !ok3 {
			return "", fmt.Errorf("MessageContact requires appName, contactName, and message (string) parameters")
		}
		return MessageContactTool(appName, contactName, message)

	case "VisualTaskExecutor":
		taskDescription, ok := parsedArgs["taskDescription"].(string)
		if !ok {
			return "", fmt.Errorf("VisualTaskExecutor requires taskDescription (string) parameter")
		}
		return VisualTaskExecutorTool(taskDescription)

	default:
		return "", fmt.Errorf("unknown desktop tool: %s", toolName)
	}
}
