package runner

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"text/template"

	"scriptman/internal/registry"
)

func Render(s registry.Script, values map[string]string) (string, error) {
	t, err := template.New(s.ID).Option("missingkey=error").Parse(s.Script)
	if err != nil {
		return "", fmt.Errorf("%s: шаблон: %w", s.ID, err)
	}

	var buf bytes.Buffer
	if err := t.Execute(&buf, values); err != nil {
		return "", fmt.Errorf("%s: шаблон: %w", s.ID, err)
	}
	return buf.String(), nil
}

func Run(s registry.Script, values map[string]string) error {
	body, err := Render(s, values)
	if err != nil {
		return err
	}

	shell := s.Shell
	if shell == "" {
		shell = "bash"
	}
	if shell == "bash" || shell == "sh" {
		body = "set -euo pipefail\n" + body
	}

	f, err := os.CreateTemp("", "scriptman-*.sh")
	if err != nil {
		return fmt.Errorf("tempfile: %w", err)
	}
	defer os.Remove(f.Name())

	if err := f.Chmod(0o700); err != nil {
		f.Close()
		return fmt.Errorf("chmod: %w", err)
	}
	if _, err := f.WriteString(body); err != nil {
		return fmt.Errorf("write: %w", err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("close: %w", err)
	}

	cmd := exec.Command(shell, f.Name())
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func RunCapture(s registry.Script, values map[string]string) (string, error) {
	body, err := Render(s, values)
	if err != nil {
		return "", err
	}

	shell := s.Shell
	if shell == "" {
		shell = "bash"
	}
	if shell == "bash" || shell == "sh" {
		body = "set -euo pipefail\n" + body
	}

	f, err := os.CreateTemp("", "scriptman-*.sh")
	if err != nil {
		return "", fmt.Errorf("tempfile: %w", err)
	}
	defer os.Remove(f.Name())

	if err := f.Chmod(0o700); err != nil {
		f.Close()
		return "", fmt.Errorf("chmod: %w", err)
	}
	if _, err := f.WriteString(body); err != nil {
		f.Close()
		return "", fmt.Errorf("write: %w", err)
	}
	if err := f.Close(); err != nil {
		return "", fmt.Errorf("close: %w", err)
	}

	cmd := exec.Command(shell, f.Name())
	// Stdout и Stderr — в буфер, не в терминал (иначе TUI поедет)
	var out strings.Builder
	cmd.Stdout = &out
	cmd.Stderr = &out
	// Stdin оставляем на терминал — для интерактивных скриптов
	cmd.Stdin = os.Stdin

	err = cmd.Run()
	return out.String(), err
}
