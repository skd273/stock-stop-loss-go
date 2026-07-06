package notify

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func Notify(title, subtitle, message string) error {
	script := fmt.Sprintf(
		`display notification "%s" with title "%s" subtitle "%s"`,
		escapeAppleScript(message),
		escapeAppleScript(title),
		escapeAppleScript(subtitle),
	)

	cmd := exec.Command("osascript", "-e", script)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("send notification: %w: %s", err, strings.TrimSpace(string(output)))
	}
	return nil
}

func PlaySound(path string) error {
	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf("sound file %q: %w", path, err)
	}

	cmd := exec.Command("afplay", path)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("play sound: %w", err)
	}
	return nil
}

func escapeAppleScript(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	return strings.ReplaceAll(value, `"`, `\"`)
}
