# Flip-Flap Clock 3-File Architecture

**Version**: 1.0  
**Date**: 2026-04-18  

---

## Overview

3-file modular architecture for the flip-flap clock IDE-like experience.

## File Structure

```
flip-clock/
├── 01_filer.go      # File browser (IDE-style layout)
├── 02_watcher.go    # File change watcher (hot reload)
├── 03_wrapper.go    # Qwen Code CLI wrapper (orchestrator)
├── main.go          # Flip-flap clock display
└── README.md
```

---

## 01_filer.go - File Browser

**Role**: IDE-style file tree display

### Features
- Directory tree visualization
- File selection/navigation
- ASCII art tree format
- Integration with wrapper

### Display Example
```
├─ flip-clock/
│  ├─ 01_filer.go
│  ├─ 02_watcher.go
│  ├─ 03_wrapper.go
│  └─ main.go
```

---

## 02_watcher.go - File Watcher

**Role**: Monitor file changes, trigger hot reload

### Features
- File system monitoring
- Change detection
- Hot reload signal to wrapper
- Debounce support

### Events
- `FILE_CHANGED` - Source modified
- `REBUILD_REQUESTED` - Trigger rebuild

---

## 03_wrapper.go - Wrapper

**Role**: Qwen Code CLI orchestrator

### Features
- Launch filer in side panel
- Launch watcher in background
- Coordinate flip-clock display
- CLI command passthrough

### Layout
```
┌─ Filer ─┬─ Flip Clock ─┐
│         │              │
│ file    │   □□■□□      │
│ tree    │   ■■■■■      │
│         │              │
│         │  FLIP ■□     │
└─────────┴──────────────┘
```

---

## Execution Flow

1. **03_wrapper.go** starts
2. Spawns **01_filer.go** (left panel)
3. Spawns **02_watcher.go** (background)
4. Launches **main.go** (right panel - flip clock)
5. Watcher detects changes → signals wrapper → rebuild → hot reload

---

## Implementation Order

1. ✅ main.go - Flip-flap clock (done)
2. ⏳ 01_filer.go - File browser
3. ⏳ 02_watcher.go - File watcher
4. ⏳ 03_wrapper.go - Orchestrator

---

**Next**: Implement 01_filer.go, 02_watcher.go, 03_wrapper.go
