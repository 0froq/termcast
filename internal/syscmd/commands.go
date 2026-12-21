package syscmd

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/0froq/termcast/internal/executil"
)

func osascript(lines ...string) Step {
	args := make([]string, 0, len(lines)*2)
	for _, line := range lines {
		args = append(args, "-e", line)
	}
	return Step{Name: "osascript", Args: args}
}

// All returns the built-in system command catalog in display order.
func All() []Command {
	return []Command{
		{
			ID:          "lock",
			Title:       "锁屏",
			Description: "锁定屏幕（模拟 Control+Command+Q）",
			Keywords:    []string{"lock", "lock screen", "lockscreen", "锁屏", "锁定屏幕", "锁定"},
			Hint:        "如未生效，请在 系统设置 → 隐私与安全性 → 辅助功能 中授权终端",
			Steps:       []Step{osascript(`tell application "System Events" to keystroke "q" using {command down, control down}`)},
		},
		{
			ID:          "sleep",
			Title:       "睡眠",
			Description: "让 Mac 进入睡眠",
			Keywords:    []string{"sleep", "sleep now", "suspend", "睡眠", "休眠"},
			Steps:       []Step{{Name: "pmset", Args: []string{"sleepnow"}}},
		},
		{
			ID:          "darkmode",
			Title:       "切换深浅色模式",
			Description: "在深色与浅色外观之间切换",
			Keywords:    []string{"dark mode", "light mode", "appearance", "toggle dark", "深色", "浅色", "外观", "切换深浅色", "深浅色"},
			Steps:       []Step{osascript(`tell application "System Events" to tell appearance preferences to set dark mode to not dark mode`)},
		},
		{
			ID:          "empty-trash",
			Title:       "清空废纸篓",
			Description: "永久清空废纸篓（不可恢复）",
			Keywords:    []string{"empty trash", "trash", "清空废纸篓", "废纸篓", "垃圾桶"},
			Destructive: true,
			Steps:       []Step{osascript(`tell application "Finder" to empty trash`)},
		},
		{
			ID:          "mute",
			Title:       "静音 / 取消静音",
			Description: "切换系统输出静音",
			Keywords:    []string{"mute", "unmute", "silence", "静音", "取消静音", "切换静音"},
			Steps:       []Step{osascript("set m to output muted of (get volume settings)", "set volume output muted (not m)")},
		},
		{
			ID:          "volume-up",
			Title:       "增大音量",
			Description: "输出音量提高 10%",
			Keywords:    []string{"volume up", "louder", "增大音量", "音量加", "调大音量"},
			Steps: []Step{osascript(
				"set v to (output volume of (get volume settings)) + 10",
				"if v > 100 then set v to 100",
				"set volume output volume v",
			)},
		},
		{
			ID:          "volume-down",
			Title:       "减小音量",
			Description: "输出音量降低 10%",
			Keywords:    []string{"volume down", "quieter", "减小音量", "音量减", "调小音量"},
			Steps: []Step{osascript(
				"set v to (output volume of (get volume settings)) - 10",
				"if v < 0 then set v to 0",
				"set volume output volume v",
			)},
		},
		{
			ID:          "wifi",
			Title:       "开关 Wi-Fi",
			Description: "打开或关闭 Wi-Fi",
			Keywords:    []string{"wifi", "wi-fi", "wireless", "无线", "开关wifi", "切换wifi"},
			Hint:        "如失败，请检查系统设置中的网络权限",
			Run:         toggleWiFi,
		},
		{
			ID:          "bluetooth",
			Title:       "开关蓝牙",
			Description: "打开或关闭蓝牙",
			Keywords:    []string{"bluetooth", "bt", "蓝牙", "开关蓝牙", "切换蓝牙"},
			Hint:        "需要安装 blueutil（brew install blueutil）",
			Run:         toggleBluetooth,
		},
		{
			ID:          "desktop-icons",
			Title:       "隐藏 / 显示桌面图标",
			Description: "切换桌面图标的显示",
			Keywords:    []string{"desktop icons", "hide desktop", "show desktop", "桌面图标", "隐藏桌面", "显示桌面"},
			Run:         toggleDesktopIcons,
		},
		{
			ID:          "restart-finder",
			Title:       "重启 Finder",
			Description: "重新启动 Finder",
			Keywords:    []string{"restart finder", "finder", "重启finder", "重启访达", "访达"},
			Steps:       []Step{{Name: "killall", Args: []string{"Finder"}}},
		},
		{
			ID:          "shutdown",
			Title:       "关机",
			Description: "关闭 Mac",
			Keywords:    []string{"shutdown", "shut down", "power off", "关机", "关闭电脑"},
			Destructive: true,
			Steps:       []Step{osascript(`tell application "System Events" to shut down`)},
		},
		{
			ID:          "restart",
			Title:       "重启电脑",
			Description: "重新启动 Mac",
			Keywords:    []string{"restart", "reboot", "重启", "重启电脑", "重新启动"},
			Destructive: true,
			Steps:       []Step{osascript(`tell application "System Events" to restart`)},
		},
	}
}

// ByID finds a catalog command.
func ByID(id string) (Command, bool) {
	for _, c := range All() {
		if c.ID == id {
			return c, true
		}
	}
	return Command{}, false
}

func toggleWiFi(ctx context.Context, r executil.Runner) error {
	out, err := r.Run(ctx, "networksetup", "-listallhardwareports")
	if err != nil {
		return err
	}
	device := parseWiFiDevice(string(out))
	if device == "" {
		return errors.New("未找到 Wi-Fi 网卡")
	}
	powerOut, err := r.Run(ctx, "networksetup", "-getairportpower", device)
	if err != nil {
		return err
	}
	next := "on"
	if parseAirportPower(string(powerOut)) {
		next = "off"
	}
	_, err = r.Run(ctx, "networksetup", "-setairportpower", device, next)
	return err
}

func parseWiFiDevice(out string) string {
	inWiFi := false
	for _, line := range strings.Split(out, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "Hardware Port:") {
			port := strings.TrimSpace(strings.TrimPrefix(trimmed, "Hardware Port:"))
			inWiFi = strings.EqualFold(port, "Wi-Fi") || strings.EqualFold(port, "AirPort")
			continue
		}
		if inWiFi && strings.HasPrefix(trimmed, "Device:") {
			return strings.TrimSpace(strings.TrimPrefix(trimmed, "Device:"))
		}
	}
	return ""
}

func parseAirportPower(out string) bool {
	fields := strings.Fields(strings.ToLower(out))
	if len(fields) == 0 {
		return false
	}
	return fields[len(fields)-1] == "on"
}

func toggleBluetooth(ctx context.Context, r executil.Runner) error {
	out, err := r.Run(ctx, "blueutil", "-p")
	if err != nil {
		return fmt.Errorf("需要安装 blueutil（brew install blueutil）: %w", err)
	}
	on := strings.TrimSpace(string(out)) == "1"
	next := "1"
	if on {
		next = "0"
	}
	_, err = r.Run(ctx, "blueutil", "-p", next)
	return err
}

func toggleDesktopIcons(ctx context.Context, r executil.Runner) error {
	out, err := r.Run(ctx, "defaults", "read", "com.apple.finder", "CreateDesktop")
	current := true
	if err == nil {
		s := strings.TrimSpace(string(out))
		current = !(s == "0" || strings.EqualFold(s, "false"))
	}
	value := "false"
	if !current {
		value = "true"
	}
	if _, err := r.Run(ctx, "defaults", "write", "com.apple.finder", "CreateDesktop", "-bool", value); err != nil {
		return err
	}
	_, err = r.Run(ctx, "killall", "Finder")
	return err
}
