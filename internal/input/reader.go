package input

import (
	"os"
	"os/exec"
	"runtime"
)

func EnableRaw() {
	if runtime.GOOS == "windows" { return }
	cmd := exec.Command("stty", "raw", "-echo")
	cmd.Stdin = os.Stdin
	cmd.Run()
}

func DisableRaw() {
	if runtime.GOOS == "windows" { return }
	cmd := exec.Command("stty", "-raw", "echo")
	cmd.Stdin = os.Stdin
	cmd.Run()
}

func ReadKey() (string, error) {
	buf := make([]byte, 3)
	n, err := os.Stdin.Read(buf)
	if err != nil || n == 0 { return "", err }

	if n == 3 && buf[0] == 27 && buf[1] == 91 {
		switch buf[2] {
		case 65: return "up", nil
		case 66: return "down", nil
		case 67: return "right", nil
		case 68: return "left", nil
		}
	}

	switch buf[0] {
	case 3: return "ctrl+c", nil
	case 27: return "esc", nil
	case 13, 10: return "enter", nil
	case 'q', 'Q': return "q", nil
	case 't', 'T': return "t", nil
	case 'r', 'R': return "r", nil
	case 'w', 'W': return "up", nil
	case 's', 'S': return "down", nil
	case 'a', 'A': return "left", nil
	case 'd', 'D': return "right", nil
	}
	return string(buf[:1]), nil
}
