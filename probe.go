package main

import (
	"errors"
	"fmt"
	"strings"

	"github.com/binaryify/MonitorBar/internal/display"
)

// probe prints what the app can see and control, without UI (--probe).
func probe() {
	monitors := display.All()
	builtin := false
	if len(monitors) == 0 {
		monitors = []display.Monitor{display.Target()}
		builtin = true
	}
	for i, m := range monitors {
		if i > 0 {
			fmt.Println()
		}
		heading := fmt.Sprintf("显示器 %d/%d: %s", i+1, len(monitors), m.Name)
		if builtin {
			heading = "显示器: " + or(m.Name, "内屏")
		}
		fmt.Printf("%s  接口: %s  身份: %s%s\n", heading, or(m.Connection, "未知"), m.Identity, positionNote(m.Identity))
		probeModes(m)
		probeDDC(m)
	}
}

func probeModes(m display.Monitor) {
	if mode, ok := m.CurrentMode(); ok {
		hidpi := ""
		if mode.HiDPI() {
			hidpi = " HiDPI"
		}
		fmt.Printf("当前模式: %s%s %dHz\n", mode.Title(), hidpi, mode.RefreshRate)
	}
	modes := m.Modes()
	current, _ := m.CurrentMode()
	w, h := m.NativeSize(modes, current)
	fmt.Printf("原生分辨率: %d × %d（%s）\n", w, h, display.SizeLabel(w, h))
	fmt.Printf("可用模式: %d 个  亮屏: %v  空闲: %.0f 秒\n", len(modes), !m.Asleep(), display.IdleSeconds())
}

func probeDDC(m display.Monitor) {
	d, err := m.OpenDDC()
	if err != nil {
		switch {
		case errors.Is(err, display.ErrNoHardwareControl):
			fmt.Printf("DDC/CI: 无硬件通道（%v）\n", err)
		default:
			fmt.Println("DDC/CI: 显示器未响应")
		}
		return
	}
	defer d.Close()
	for _, v := range []struct {
		code byte
		name string
	}{{display.VCPBrightness, "亮度"}, {display.VCPContrast, "对比度"}, {display.VCPVolume, "音量"}, {display.VCPInput, "输入源"}} {
		if cur, max, ok := d.Get(v.code); ok {
			fmt.Printf("DDC/CI %s: %d / %d\n", v.name, cur, max)
		}
	}
	caps := d.Capabilities()
	fmt.Println("DDC/CI 能力:", or(caps, "（未提供）"))
	if ids := display.ParseCapabilities(caps)[display.VCPInput]; len(ids) > 0 {
		fmt.Print("DDC/CI 输入源列表:")
		for _, id := range ids {
			fmt.Printf(" %s=0x%02X", display.InputNameFor(m.Name, id), id)
		}
		fmt.Println()
	}
}

// positionNote says whether the identity needed the port's location.
func positionNote(identity string) string {
	if identity == "builtin" {
		return "（内屏）"
	}
	if strings.Contains(identity, "@") {
		return "（位置键）"
	}
	return "（EDID）"
}

func or(s, fallback string) string {
	if s == "" {
		return fallback
	}
	return s
}
