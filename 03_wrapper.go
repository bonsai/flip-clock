package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// 12-color gradient (ANSI 256-color palette)
var gradientColors = []int{196, 202, 208, 214, 220, 226, 190, 154, 87, 63, 57, 93}

// Digit patterns (5x7 bitmap)
var digitPatterns = map[rune][]string{
	'0': {"■■■■■", "■□□□■", "■□□□■", "■□□□■", "■□□□■", "■□□□■", "■■■■■"},
	'1': {"□□■□□", "□■■□□", "□□■□□", "□□■□□", "□□■□□", "□□■□□", "□■■■□"},
	'2': {"■■■■■", "□□□□■", "□□□□■", "■■■■■", "■□□□□", "■□□□□", "■■■■■"},
	'3': {"■■■■■", "□□□□■", "□□□□■", "■■■■■", "□□□□■", "□□□□■", "■■■■■"},
	'4': {"■□□□■", "■□□□■", "■□□□■", "■■■■■", "□□□□■", "□□□□■", "□□□□■"},
	'5': {"■■■■■", "■□□□□", "■□□□□", "■■■■■", "□□□□■", "□□□□■", "■■■■■"},
	'6': {"■■■■■", "■□□□□", "■□□□□", "■■■■■", "■□□□■", "■□□□■", "■■■■■"},
	'7': {"■■■■■", "□□□□■", "□□□□■", "□□□□■", "□□□□■", "□□□□■", "□□□□■"},
	'8': {"■■■■■", "■□□□■", "■□□□■", "■■■■■", "■□□□■", "■□□□■", "■■■■■"},
	'9': {"■■■■■", "■□□□■", "■□□□■", "■■■■■", "□□□□■", "□□□□■", "■■■■■"},
}

// FlipDigit represents a digit that flips over 60 seconds
type FlipDigit struct {
	Current      rune
	Next         rune
	FlipProgress int
}

// Wrapper orchestrates filer, watcher, and flip-clock
type Wrapper struct {
	filer       *Filer
	fileWatcher *FileWatcher
	exeViewer   *ExeViewer
	hhDigits    []*FlipDigit
	mmDigits    []*FlipDigit
	lastSecond  int
	colorIdx    int
	rootDir     string
	width       int
	height      int
	winX        int
	winY        int
}

func NewWrapper(root string, winX, winY, width, height int) *Wrapper {
	w := &Wrapper{
		rootDir: root,
		width:   width,
		height:  height,
		winX:    winX,
		winY:    winY,
	}

	w.filer = NewFiler(root)
	w.fileWatcher = NewFileWatcher(root, w.onFileChange)
	w.exeViewer = NewExeViewer(root)

	// Initialize flip digits
	initialTime := time.Now()
	hh := fmt.Sprintf("%02d", initialTime.Hour())
	mm := fmt.Sprintf("%02d", initialTime.Minute())
	w.hhDigits = []*FlipDigit{
		{Current: rune(hh[0]), Next: rune(hh[0]), FlipProgress: 0},
		{Current: rune(hh[1]), Next: rune(hh[1]), FlipProgress: 0},
	}
	w.mmDigits = []*FlipDigit{
		{Current: rune(mm[0]), Next: rune(mm[0]), FlipProgress: 0},
		{Current: rune(mm[1]), Next: rune(mm[1]), FlipProgress: 0},
	}
	w.lastSecond = -1

	return w
}

func (w *Wrapper) onFileChange(file string) {
	fmt.Printf("\033[2J\033[H")
	fmt.Printf("🔄 File changed: %s\n", file)
	fmt.Println("Rebuilding...")

	cmd := exec.Command("go", "build", "-o", "flip-clock.exe", "main.go")
	cmd.Dir = w.rootDir
	if err := cmd.Run(); err != nil {
		fmt.Printf("Build error: %v\n", err)
	} else {
		fmt.Println("✅ Build successful!")
		w.exeViewer.Refresh()
		time.Sleep(500 * time.Millisecond)
	}
}

// MoveConsoleWindow moves the console window using PowerShell script
func (w *Wrapper) MoveConsoleWindow() {
	script := fmt.Sprintf(
		"$console = (Get-Process -Id $PID).MainWindowHandle; "+
			"Add-Type -Namespace Win32 -Name Functions -MemberDefinition '[DllImport(\\\"user32.dll\\\")]] public static extern bool MoveWindow(IntPtr hWnd, int X, int Y, int nWidth, int nHeight, bool bRepaint)'; "+
			"[Win32.Functions]::MoveWindow($console, %d, %d, %d, %d, $true)",
		w.winX, w.winY, w.width, w.height)

	cmd := exec.Command("powershell", "-Command", script)
	cmd.Start()
}

func (w *Wrapper) Start() {
	w.fileWatcher.Start()
	w.MoveConsoleWindow()
	fmt.Print("\033[2J\033[H")
	fmt.Print("\033[?25l")
	defer fmt.Print("\033[?25h")

	// Layout
	filerWidth := 30
	leftX := 1
	rightX := filerWidth + 2
	rightWidth := w.width - filerWidth - 2

	filerTop := 1
	watcherTop := 12
	clockHeight := w.height - 2

	for {
		fmt.Print("\033[H")

		// Update flip clock logic
		w.updateFlipClock()

		// Header
		fmt.Printf("\033[1;1H╔══════════════════════════════════════════════════════════════════════════════╗\n")
		fmt.Printf("║ Flip-Flap Clock [X:%d Y:%d] W:%d H:%d                                    ║\n", w.winX, w.winY, w.width, w.height)
		fmt.Printf("╠══════════════════════════════════════════════════════════════════════════════╣\n")

		// LEFT PANE - UPPER: Filer
		fmt.Printf("\033[%d;%dH╠─ 📁 Filer %s╬", filerTop+4, leftX, strings.Repeat("═", filerWidth-10))
		fmt.Printf("─ 🕐 Flip Clock %s╗\n", strings.Repeat("─", rightWidth-15))

		maxItems := watcherTop - filerTop - 2
		start := w.filer.scrollOffset
		if start > len(w.filer.files)-maxItems {
			start = len(w.filer.files) - maxItems
		}
		if start < 0 {
			start = 0
		}

		for i := start; i < len(w.filer.files) && i < start+maxItems; i++ {
			file := w.filer.files[i]
			prefix := "  "
			if i == w.filer.selected {
				prefix = "► "
			}

			depth := strings.Count(file, string(filepath.Separator))
			indent := ""
			if depth > 0 {
				indent = strings.Repeat("│  ", depth-1) + "├─ "
			}

			line := fmt.Sprintf("%s%s", prefix, indent+filepath.Base(file))
			if len(line) > filerWidth-2 {
				line = line[:filerWidth-5] + "..."
			}
			fmt.Printf("\033[%d;%dH│%-"+fmt.Sprint(filerWidth-2)+"s│", filerTop+5+i-start, leftX, line)
		}

		for i := len(w.filer.files) - start; i < maxItems; i++ {
			fmt.Printf("\033[%d;%dH│%"+fmt.Sprint(filerWidth-1)+"s│\n", filerTop+5+i-start, leftX, "")
		}

		// LEFT PANE - LOWER: FileWatcher
		watcherY := filerTop + maxItems + 6
		fmt.Printf("\033[%d;%dH╠─ 👁️ Watcher %s╬", watcherY, leftX, strings.Repeat("═", filerWidth-12))
		fmt.Printf("\033[%d;%dH│ %-"+fmt.Sprint(filerWidth-3)+"s│", watcherY+1, leftX, w.fileWatcher.Status())
		fmt.Printf("\033[%d;%dH│ %-"+fmt.Sprint(filerWidth-3)+"s│", watcherY+2, leftX, w.exeViewer.Status())

		// Controls hint
		fmt.Printf("\033[%d;%dH╠─ 🎮 Controls %s╬", watcherY+4, leftX, strings.Repeat("═", filerWidth-13))
		fmt.Printf("\033[%d;%dH│ ● Running  ║", watcherY+5, leftX)
		fmt.Printf("\033[%d;%dH│ ↑↓:Move    ║", watcherY+6, leftX)
		fmt.Printf("\033[%d;%dH│ Q:Quit     ║", watcherY+7, leftX)
		fmt.Printf("\033[%d;%dH╚%s", watcherY+9, leftX, strings.Repeat("═", filerWidth-1))

		// RIGHT PANE - Flip Clock
		for row := filerTop + 5; row < filerTop+clockHeight; row++ {
			fmt.Printf("\033[%d;%dH│%"+fmt.Sprint(rightWidth-1)+"s│", row, rightX, "")
		}
		w.drawFlipClock(rightX, rightWidth, filerTop+6)

		// EXE list at bottom right
		exeList := w.exeViewer.GetExeList()
		exeStart := filerTop + clockHeight - 5
		fmt.Printf("\033[%d;%dH├─ ⚙️ Builds %s┤\n", exeStart, rightX, strings.Repeat("─", rightWidth-11))
		for i, exe := range exeList {
			if i >= 2 {
				break
			}
			exeName := filepath.Base(exe)
			fmt.Printf("\033[%d;%dH│ ● %-"+fmt.Sprint(rightWidth-5)+"s│\n", exeStart+1+i, rightX, exeName)
		}

		// Bottom border
		fmt.Printf("\033[%d;%dH╚%s╝", filerTop+clockHeight, leftX, strings.Repeat("═", w.width-2))

		time.Sleep(100 * time.Millisecond)
	}
}

func (w *Wrapper) updateFlipClock() {
	now := time.Now()
	currentSecond := now.Second()

	if currentSecond != w.lastSecond {
		w.colorIdx = (currentSecond / 12) % 12

		nextTime := now.Add(1 * time.Minute)
		nextHH := fmt.Sprintf("%02d", nextTime.Hour())
		nextMM := fmt.Sprintf("%02d", nextTime.Minute())

		for i, d := range w.hhDigits {
			target := rune(nextHH[i])
			if d.Next != target {
				d.Next = target
				d.FlipProgress = 0
			}
			d.FlipProgress++
			if d.FlipProgress >= 60 {
				d.FlipProgress = 60
				d.Current = d.Next
			}
		}

		for i, d := range w.mmDigits {
			target := rune(nextMM[i])
			if d.Next != target {
				d.Next = target
				d.FlipProgress = 0
			}
			d.FlipProgress++
			if d.FlipProgress >= 60 {
				d.FlipProgress = 60
				d.Current = d.Next
			}
		}

		w.lastSecond = currentSecond
	}
}

func (w *Wrapper) drawFlipClock(x, width, startY int) {
	innerWidth := width - 4
	hhSectionHeight := 7
	mmSectionHeight := 7

	topLeft := "┌"
	topRight := "┐"
	bottomLeft := "└"
	bottomRight := "┘"
	horizontal := "─"
	vertical := "│"

	colorCode := gradientColors[w.colorIdx]

	// Draw frame
	fmt.Printf("\033[%d;%dH%s", startY, x, topLeft)
	for i := 0; i < innerWidth; i++ {
		fmt.Printf("%s", horizontal)
	}
	fmt.Printf("%s\n", topRight)

	// HH section
	for row := 0; row < hhSectionHeight; row++ {
		fmt.Printf("\033[%d;%dH%s", startY+1+row, x, vertical)
		startCol := (innerWidth - 11) / 2
		for col := 0; col < innerWidth; col++ {
			if col >= startCol && col < startCol+11 {
				w.renderDigitRow(row, col-startCol, colorCode)
			} else {
				fmt.Print(" ")
			}
		}
		fmt.Printf("%s", vertical)
	}

	// Separator
	fmt.Printf("\033[%d;%dH%s", startY+1+hhSectionHeight, x, vertical)
	for i := 0; i < innerWidth; i++ {
		fmt.Print(" ")
	}
	fmt.Printf("%s\n", vertical)

	// MM section
	for row := 0; row < mmSectionHeight; row++ {
		fmt.Printf("\033[%d;%dH%s", startY+2+hhSectionHeight+row, x, vertical)
		startCol := (innerWidth - 11) / 2
		for col := 0; col < innerWidth; col++ {
			if col >= startCol && col < startCol+11 {
				w.renderDigitRowMM(row, col-startCol, colorCode)
			} else {
				fmt.Print(" ")
			}
		}
		fmt.Printf("%s", vertical)
	}

	// FLIP indicator
	flipBar := "  FLIP "
	for i := 0; i < 10; i++ {
		if i*6 < w.mmDigits[1].FlipProgress {
			flipBar += "■"
		} else {
			flipBar += "□"
		}
	}
	for len(flipBar) < innerWidth {
		flipBar += " "
	}
	fmt.Printf("\033[%d;%dH%s\033[38;5;%dm%s\033[0m%s\n", startY+2+hhSectionHeight+mmSectionHeight, x, vertical, colorCode, flipBar, vertical)

	// Bottom border
	fmt.Printf("\033[%d;%dH%s", startY+3+hhSectionHeight+mmSectionHeight, x, bottomLeft)
	for i := 0; i < innerWidth; i++ {
		fmt.Printf("%s", horizontal)
	}
	fmt.Printf("%s", bottomRight)
}

func (w *Wrapper) renderDigitRow(row, colOffset, colorCode int) {
	digitIdx := colOffset / 6
	colInDigit := colOffset % 6

	if digitIdx >= len(w.hhDigits) {
		fmt.Print(" ")
		return
	}

	d := w.hhDigits[digitIdx]

	if colInDigit == 5 {
		fmt.Print(" ")
		return
	}

	currentPixel := digitPatterns[d.Current][row][colInDigit]
	nextPixel := digitPatterns[d.Next][row][colInDigit]

	blendRatio := float64(d.FlipProgress) / 60.0

	if blendRatio > 0.5 && string(nextPixel) == "■" {
		fmt.Printf("\033[38;5;%dm■\033[0m", colorCode)
	} else if string(currentPixel) == "■" {
		fmt.Printf("\033[38;5;%dm■\033[0m", colorCode)
	} else {
		fmt.Print("□")
	}
}

func (w *Wrapper) renderDigitRowMM(row, colOffset, colorCode int) {
	digitIdx := colOffset / 6
	colInDigit := colOffset % 6

	if digitIdx >= len(w.mmDigits) {
		fmt.Print(" ")
		return
	}

	d := w.mmDigits[digitIdx]

	if colInDigit == 5 {
		fmt.Print(" ")
		return
	}

	currentPixel := digitPatterns[d.Current][row][colInDigit]
	nextPixel := digitPatterns[d.Next][row][colInDigit]

	blendRatio := float64(d.FlipProgress) / 60.0

	if blendRatio > 0.5 && string(nextPixel) == "■" {
		fmt.Printf("\033[38;5;%dm■\033[0m", colorCode)
	} else if string(currentPixel) == "■" {
		fmt.Printf("\033[38;5;%dm■\033[0m", colorCode)
	} else {
		fmt.Print("□")
	}
}

func main() {
	rootDir, _ := os.Getwd()

	// Parse command line args for window position
	winX, winY, width, height := 100, 100, 80, 24

	if len(os.Args) > 1 {
		winX, _ = strconv.Atoi(os.Args[1])
	}
	if len(os.Args) > 2 {
		winY, _ = strconv.Atoi(os.Args[2])
	}
	if len(os.Args) > 3 {
		width, _ = strconv.Atoi(os.Args[3])
	}
	if len(os.Args) > 4 {
		height, _ = strconv.Atoi(os.Args[4])
	}

	wrapper := NewWrapper(rootDir, winX, winY, width, height)
	wrapper.Start()
}
