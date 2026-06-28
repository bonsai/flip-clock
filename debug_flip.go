package main

import (
	"fmt"
	"time"
)

// 12-color gradient
var gradientColors = []int{196, 202, 208, 214, 220, 226, 190, 154, 87, 63, 57, 93}

// Digit patterns (5x7)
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

// FlipDigit - 60 秒かけてフリップ
type FlipDigit struct {
	Current    rune
	Next       rune
	FlipProgress int // 0-60
}

func main() {
	fmt.Print("\033[2J\033[?25l")
	defer fmt.Print("\033[?25h")

	// 初期化
	digits := []*FlipDigit{
		{Current: '0', Next: '0'},
		{Current: '0', Next: '0'},
		{Current: ':', Next: ':'},
		{Current: '0', Next: '0'},
		{Current: '0', Next: '0'},
	}

	now := time.Now()
	hh := fmt.Sprintf("%02d", now.Hour())
	mm := fmt.Sprintf("%02d", now.Minute())
	digits[0].Current, digits[0].Next = rune(hh[0]), rune(hh[0])
	digits[1].Current, digits[1].Next = rune(hh[1]), rune(hh[1])
	digits[3].Current, digits[3].Next = rune(mm[0]), rune(mm[0])
	digits[4].Current, digits[4].Next = rune(mm[1]), rune(mm[1])

	lastSecond := -1
	var colorIdx int

	for {
		now := time.Now()
		sec := now.Second()

		if sec != lastSecond {
			colorIdx = (sec / 12) % 12

			// 1 分後の時間を計算
			next := now.Add(1 * time.Minute)
			nextHH := fmt.Sprintf("%02d", next.Hour())
			nextMM := fmt.Sprintf("%02d", next.Minute())

			// 各桁の更新
			for i, d := range digits {
				if d.Current == ':' {
					continue
				}
				var target rune
				if i < 2 {
					target = rune(nextHH[i])
				} else {
					target = rune(nextMM[i-2])
				}
				if d.Next != target {
					d.Next = target
					d.FlipProgress = 0
				}
				if d.FlipProgress < 60 {
					d.FlipProgress++
				}
				if d.FlipProgress >= 60 {
					d.Current = d.Next
				}
			}
			lastSecond = sec
		}

		color := gradientColors[colorIdx]

		// フレーム描画
		fmt.Print("\033[H")
		fmt.Println("┌────────────────────────┐")

		// HH 表示
		for row := 0; row < 7; row++ {
			fmt.Print("│  ")
			for _, d := range digits[:2] {
				pattern := digitPatterns[d.Current]
				for _, ch := range pattern[row] {
					if ch == '■' {
						fmt.Printf("\033[38;5;%dm■\033[0m", color)
					} else {
						fmt.Print("□")
					}
				}
				fmt.Print(" ")
			}
			fmt.Println("            │")
		}

		fmt.Println("│                        │")

		// MM 表示
		for row := 0; row < 7; row++ {
			fmt.Print("│  ")
			for _, d := range digits[3:] {
				pattern := digitPatterns[d.Current]
				for _, ch := range pattern[row] {
					if ch == '■' {
						fmt.Printf("\033[38;5;%dm■\033[0m", color)
					} else {
						fmt.Print("□")
					}
				}
				fmt.Print(" ")
			}
			fmt.Println("            │")
		}

		fmt.Println("│                        │")

		// FLIP バー
		bar := "  FLIP "
		for i := 0; i < 10; i++ {
			if i*6 < digits[4].FlipProgress {
				bar += "■"
			} else {
				bar += "□"
			}
		}
		fmt.Printf("\033[38;5;%dm%s\033[0m│\n", color, bar)

		fmt.Println("└────────────────────────┘")
		fmt.Println("  [DEBUG] Progress:", digits[4].FlipProgress, "/60")

		time.Sleep(100 * time.Millisecond)
	}
}
