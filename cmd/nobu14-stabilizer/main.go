//go:build windows

// Command nobu14-stabilizer writes verified display settings for Nobu14.
// See README.md for usage, registry values, crash findings, and build steps.
// Distribution, signing, and false-positive reporting plan:
// see .agents/skills/distribution/SKILL.md.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/kamaslau/fun-nobunaga/internal/win32"
)

const (
	version        = "0.1.1"
	repoURL        = "https://github.com/kamaslau/fun-nobunaga"
	legalCopyright = "Copyright (C) kamaslau · AGPL-3.0"
	launcherExe    = "n14pklauncher.exe"
	gameExe        = `C:\Program Files (x86)\Steam\steamapps\common\Nobunaga's Ambition Souzou\NOBU14PK.exe`
	keyGPU         = `Software\Microsoft\DirectX\UserGpuPreferences`
	keyCompat      = `Software\Microsoft\Windows NT\CurrentVersion\AppCompatFlags\Layers`
)

var registrySubKeys = []string{
	`Software\TecmoKoei\NOBU14PK_TC\Configs`,
	`Software\TecmoKoei\NOBU14_TC\Configs`,
}

type dwordSetting struct {
	name  string
	value uint32
}

// Value encoding and rationale: see README.md ("Stable settings").
var displayValues = []dwordSetting{
	{"WINDOW_MODE", 1},
	{"WIDTH", 1920},
	{"HEIGHT", 1080},
	{"CG_QUALITY", 2},
	{"HW_CURSOR", 1},
}

// Timing rationale: see README.md ("Stable settings").
const (
	launcherInitDelay = 3500 * time.Millisecond
	processWaitLimit  = 120 * time.Second
	pollInterval      = 300 * time.Millisecond
	secondPassDelay   = 800 * time.Millisecond
)

// Baseline values restored by 'clean'; see README.md ("Startup crash").
const (
	origGlobalDX = "SwapEffectUpgradeEnable=1;AutoHDREnable=1;"
	origCompat   = "HIGHDPIAWARE"
	origMovie    = uint32(1)
)

type originalState struct {
	GPUPrefGlobal string `json:"gpuPrefGlobal"`
	GPUPrefGame   string `json:"gpuPrefGame"`
	CompatGame    string `json:"compatGame"`
	MoviePK       uint32 `json:"moviePK"`
	MovieTC       uint32 `json:"movieTC"`
	SavedAt       string `json:"savedAt"`
}

var backupPath = filepath.Join(os.Getenv("USERPROFILE"), "Documents", "TecmoKoei", "NOBU14PK_TC", "stability-backup.json")

func mustOpen(path string) *win32.RegKey {
	k, err := win32.OpenKey(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		os.Exit(1)
	}
	return k
}

func capture() *originalState {
	gpu := mustOpen(keyGPU)
	defer gpu.Close()
	comp := mustOpen(keyCompat)
	defer comp.Close()
	pk := mustOpen(registrySubKeys[0])
	defer pk.Close()
	tc := mustOpen(registrySubKeys[1])
	defer tc.Close()
	g, _ := gpu.GetString("DirectXUserGlobalSettings")
	gg, _ := gpu.GetString(gameExe)
	cg, _ := comp.GetString(gameExe)
	mpk, _ := pk.GetDword("MOVIE_PLAY")
	mtc, _ := tc.GetDword("MOVIE_PLAY")
	return &originalState{g, gg, cg, mpk, mtc, time.Now().Format(time.RFC3339)}
}

func ensureBackup() {
	if _, e := os.Stat(backupPath); e == nil {
		return
	}
	s := capture()
	if b, e := json.MarshalIndent(s, "", "  "); e == nil {
		_ = os.WriteFile(backupPath, b, 0o644)
		fmt.Println("Original settings backed up:", backupPath)
	}
}

// applyDisplay writes the five display values to both keys and verifies them.
func applyDisplay() bool {
	allOK := true
	for _, subKey := range registrySubKeys {
		key, err := win32.OpenKey(subKey)
		if err != nil {
			fmt.Fprintf(os.Stderr, "  ERROR opening %s: %v\n", subKey, err)
			allOK = false
			continue
		}
		for _, s := range displayValues {
			if err := key.SetDword(s.name, s.value); err != nil {
				fmt.Fprintf(os.Stderr, "  ERROR writing %s in %s: %v\n", s.name, subKey, err)
				allOK = false
			}
		}
		for _, s := range displayValues {
			actual, err := key.GetDword(s.name)
			if err != nil || actual != s.value {
				fmt.Fprintf(os.Stderr, "  MISMATCH %s in %s: expected %d, got %d\n", s.name, subKey, s.value, actual)
				allOK = false
			}
		}
		key.Close()
	}
	return allOK
}

// doApply waits for the launcher reset window, then applies display values.
func doApply() bool {
	info := win32.FindProcess(launcherExe)
	if info == nil {
		fmt.Println("Launcher not running. Waiting for it to start...")
		fmt.Println("(Start the game from Steam when ready. Timeout: 120s)")
		deadline := time.Now().Add(processWaitLimit)
		for info == nil && time.Now().Before(deadline) {
			time.Sleep(pollInterval)
			info = win32.FindProcess(launcherExe)
		}
		if info == nil {
			fmt.Fprintln(os.Stderr, "ERROR: launcher did not start within the timeout.")
			return false
		}
	}
	fmt.Printf("Launcher detected (PID %d).\n", info.PID)
	elapsed := time.Since(info.StartedAt)
	remaining := launcherInitDelay - elapsed
	if remaining > 0 {
		fmt.Printf("Waiting %.1fs for launcher initialization...\n", remaining.Seconds())
		time.Sleep(remaining + 200*time.Millisecond)
	}

	fmt.Println("Applying display settings...")
	firstOK := applyDisplay()
	time.Sleep(secondPassDelay)
	fmt.Println("Verifying again...")
	secondOK := applyDisplay()
	if firstOK && secondOK {
		fmt.Println()
		fmt.Println("SUCCESS: Stable display settings applied and verified.")
		fmt.Println("  Startup mode: Windowed (launching in fullscreen crashes)")
		fmt.Println("  Resolution  : 1920x1080")
		fmt.Println("  CG Quality  : Highest")
		fmt.Println("  Cursor      : Hardware")
		fmt.Println()
		fmt.Println("You can now click the game start button as usual.")
		fmt.Println("After the menu loads, switching to fullscreen in Display Settings is safe.")
		return true
	}
	fmt.Fprintln(os.Stderr, "ERROR: some values could not be verified. Run again with launcher open.")
	return false
}

// doClean restores all crash-mitigation settings to their original values.
// See README.md ("Startup crash") for experiment history and backup location.
func doClean() {
	ensureBackup()
	gpu := mustOpen(keyGPU)
	comp := mustOpen(keyCompat)
	defer gpu.Close()
	defer comp.Close()

	if err := gpu.SetString("DirectXUserGlobalSettings", origGlobalDX); err != nil {
		fmt.Fprintln(os.Stderr, "WARN:", err)
	}
	if err := gpu.DeleteValue(gameExe); err != nil {
		fmt.Fprintln(os.Stderr, "WARN:", err)
	}
	if err := comp.SetString(gameExe, origCompat); err != nil {
		fmt.Fprintln(os.Stderr, "WARN:", err)
	}
	for _, path := range registrySubKeys {
		k := mustOpen(path)
		if err := k.SetDword("MOVIE_PLAY", origMovie); err != nil {
			fmt.Fprintln(os.Stderr, "WARN:", err)
		}
		k.Close()
	}
	fmt.Println("Cleaned: all crash-mitigation settings restored to original values.")
	fmt.Println("  - Global DX overrides:", origGlobalDX)
	fmt.Println("  - GPU pin: removed")
	fmt.Println("  - Compatibility:", origCompat)
	fmt.Println("  - MOVIE_PLAY:", origMovie, "(opening movie enabled)")
}

func showStatus() {
	gpu := mustOpen(keyGPU)
	comp := mustOpen(keyCompat)
	defer gpu.Close()
	defer comp.Close()

	fmt.Println("=== Current settings ===")
	g, ok := gpu.GetString("DirectXUserGlobalSettings")
	if !ok {
		g = "(missing)"
	}
	fmt.Printf("  Global DX       : %s\n", g)
	gg, ok := gpu.GetString(gameExe)
	if !ok {
		gg = "(none / system default)"
	}
	fmt.Printf("  GPU preference  : %s\n", gg)
	cg, ok := comp.GetString(gameExe)
	if !ok {
		cg = "(none)"
	}
	fmt.Printf("  Compatibility   : %s\n", cg)
	for _, path := range registrySubKeys {
		k := mustOpen(path)
		mp, _ := k.GetDword("MOVIE_PLAY")
		wm, _ := k.GetDword("WINDOW_MODE")
		w, _ := k.GetDword("WIDTH")
		h, _ := k.GetDword("HEIGHT")
		cq, _ := k.GetDword("CG_QUALITY")
		hw, _ := k.GetDword("HW_CURSOR")
		fmt.Printf("  %-22s : MOVIE_PLAY=%d  WM=%d  %dx%d  CG=%d  HW=%d\n",
			filepath.Base(filepath.Dir(path))+"\\"+filepath.Base(path), mp, wm, w, h, cq, hw)
		k.Close()
	}
}

func printBanner() {
	fmt.Println()
	fmt.Printf("Nobu14 Stabilizer v%s\n", version)
	fmt.Println("=========================")
	fmt.Printf("Repository: %s\n", repoURL)
	fmt.Printf("Copyright:  %s\n", legalCopyright)
}

func usage() {
	printBanner()
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  Nobu14 Stabilizer.exe            interactive menu")
	fmt.Println("  Nobu14 Stabilizer.exe version    print version")
	fmt.Println("  Nobu14 Stabilizer.exe apply      apply display settings (waits for launcher)")
	fmt.Println("  Nobu14 Stabilizer.exe clean      restore crash-mitigation settings to original")
	fmt.Println("  Nobu14 Stabilizer.exe status     show current settings")
	fmt.Println("  Nobu14 Stabilizer.exe all        clean, then apply display settings")
	fmt.Println()
	fmt.Println("Note: launching in fullscreen crashes. Start windowed at 1920x1080,")
	fmt.Println("then switch to fullscreen in-game if desired. 'clean' undoes experiments.")
}

func interactiveMenu() {
	reader := bufio.NewReader(os.Stdin)
	printBanner()
	for {
		fmt.Println()
		fmt.Println("  1) Apply stable settings (windowed / 1920x1080 / highest / hardware)")
		fmt.Println("  2) Clean up crash-mitigation settings (restore originals)")
		fmt.Println("  3) Show current status")
		fmt.Println("  4) All (clean + apply display settings)")
		fmt.Println("  0) Exit")
		fmt.Print("\nChoose [0-4] (Enter = 1): ")
		line, err := reader.ReadString('\n')
		choice := strings.TrimSpace(line)
		if err != nil && choice == "" {
			return
		}
		if choice == "" {
			choice = "1"
		}
		switch choice {
		case "1":
			doApply()
		case "2":
			doClean()
		case "3":
			showStatus()
		case "4":
			doClean()
			fmt.Println()
			doApply()
		case "0":
			return
		default:
			fmt.Println("Invalid choice.")
		}
	}
}

func main() {
	if len(os.Args) < 2 {
		interactiveMenu()
		return
	}
	cmd := strings.ToLower(os.Args[1])
	switch cmd {
	case "apply":
		doApply()
	case "clean":
		doClean()
	case "status":
		showStatus()
	case "version":
		fmt.Printf("Nobu14 Stabilizer v%s\n", version)
	case "all":
		doClean()
		fmt.Println()
		doApply()
	default:
		usage()
	}
}
