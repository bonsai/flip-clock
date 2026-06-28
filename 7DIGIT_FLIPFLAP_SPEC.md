# 7-Digit Flip-Flap Clock Specification

**Version**: 2.0  
**Date**: 2026-04-18  
**Status**: Draft

---

## Overview

Simple vertical flip-flap clock showing HH and MM with flip indicator.

## Display Layout

```
┌──────────────────┐
│      14          │  ← HH (Hours)
│      10          │  ← MM (Minutes)
│                  │
│  FLIP ■/□        │  ← Flip indicator (animated)
└──────────────────┘
```

## Specifications

### Display
- **Inner width**: 18 characters
- **Inner height**: 16 rows
- **Digits**: 4 total (2 for HH, 2 for MM)
- **Layout**: Vertical stack (HH on top, MM below)

### Flip Behavior
- **HH**: Updates hourly
- **MM**: Flips once per second (60 flips per minute)
- **FLIP indicator**: Shows current flip state (■ = flipping, □ = resting)

### Color System
- **12-color gradient** (ANSI 256-color)
- **Cycle**: 12 seconds per full cycle

---

**Next**: Implementation
