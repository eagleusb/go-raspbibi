package smart

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type report struct {
	Model  string `json:"model_name"`
	Health struct {
		Passed *bool `json:"passed"`
	} `json:"smart_status"`
	Temperature struct {
		Current *int `json:"current"`
	} `json:"temperature"`
	PowerOnTime struct {
		Hours *uint64 `json:"hours"`
	} `json:"power_on_time"`
	ATAAttributes struct {
		Table []struct {
			ID  int `json:"id"`
			Raw struct {
				Value *uint64 `json:"value"`
			} `json:"raw"`
		} `json:"table"`
	} `json:"ata_smart_attributes"`
	Smartctl struct {
		ExitStatus int `json:"exit_status"`
		Messages   []struct {
			Text     string `json:"string"`
			Severity string `json:"severity"`
		} `json:"messages"`
	} `json:"smartctl"`
}

func Run(ctx context.Context, out io.Writer, devices []string, timeout time.Duration) error {
	if len(devices) == 0 {
		return errors.New("smart.devices must contain at least one device")
	}
	for _, device := range devices {
		name := filepath.Base(device)
		if device == "/dev" || device != filepath.Join("/dev", name) {
			return fmt.Errorf("invalid SMART device %q: expected a direct /dev path", device)
		}
	}

	var failures []string
	for _, device := range devices {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		name := filepath.Base(device)
		fmt.Fprintln(out, device)
		if !showDisk(ctx, out, filepath.Join("/sys/class/block", name), device, timeout) {
			failures = append(failures, device)
		}
	}
	if len(failures) != 0 {
		return fmt.Errorf("SMART overview incomplete for %s", strings.Join(failures, ", "))
	}
	return nil
}

func showDisk(ctx context.Context, out io.Writer, sysPath, device string, timeout time.Duration) bool {
	if _, err := os.Stat(sysPath); errors.Is(err, os.ErrNotExist) {
		fmt.Fprintln(out, "  Disk not detected")
		return false
	}

	model := readText(filepath.Join(sysPath, "device/model"))
	if model != "" {
		fmt.Fprintf(out, "  Model: %s\n", model)
	}
	if sectors, err := strconv.ParseUint(readText(filepath.Join(sysPath, "size")), 10, 64); err == nil {
		// The kernel reports size in 512-byte sectors regardless of sector format.
		fmt.Fprintf(out, "  Capacity: %.1f GiB\n", float64(sectors)/(1<<21))
	}

	queryCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(queryCtx, "smartctl", "-a", "-j", device)
	data, err := cmd.Output()
	if queryCtx.Err() != nil {
		fmt.Fprintf(out, "  SMART unavailable: %v\n", queryCtx.Err())
		return false
	}

	// smartctl uses a bitmask. Disk health warnings can accompany valid data.
	var exitErr *exec.ExitError
	if err != nil && !errors.As(err, &exitErr) {
		fmt.Fprintf(out, "  SMART unavailable: %v\n", err)
		return false
	}
	var info report
	if err := json.Unmarshal(data, &info); err != nil {
		fmt.Fprintf(out, "  SMART unavailable: invalid smartctl JSON (%v)\n", err)
		if exitErr != nil && len(exitErr.Stderr) > 0 {
			fmt.Fprintf(out, "  smartctl: %s\n", strings.TrimSpace(string(exitErr.Stderr)))
		}
		return false
	}
	if model == "" && info.Model != "" {
		fmt.Fprintf(out, "  Model: %s\n", info.Model)
	}
	info.write(out)

	status := info.Smartctl.ExitStatus
	if exitErr != nil {
		status = exitErr.ExitCode()
	}
	for _, message := range info.Smartctl.Messages {
		if message.Severity == "error" || message.Severity == "warning" {
			fmt.Fprintf(out, "  smartctl: %s\n", message.Text)
		}
	}
	for bit, warning := range []string{
		"Invalid smartctl arguments",
		"Disk could not be opened or identified",
		"At least one SMART command failed or returned invalid data",
		"Drive reports failing health",
		"A prefailure attribute is at or below its threshold",
		"An attribute was at or below its threshold in the past",
		"Drive error log contains errors",
		"Drive self-test log contains errors",
	} {
		if status >= 0 && status&(1<<bit) != 0 {
			fmt.Fprintf(out, "  Warning: %s\n", warning)
		}
	}
	return status >= 0 && status&7 == 0 && info.Health.Passed != nil
}

func (info report) write(out io.Writer) {
	health := "Unavailable"
	if info.Health.Passed != nil {
		health = "PASSED"
		if !*info.Health.Passed {
			health = "FAILED"
		}
	}
	fmt.Fprintf(out, "  SMART health: %s\n", health)
	if info.Temperature.Current != nil {
		fmt.Fprintf(out, "  Temperature: %d °C\n", *info.Temperature.Current)
	}
	if info.PowerOnTime.Hours != nil {
		fmt.Fprintf(out, "  Power-on time: %d hours\n", *info.PowerOnTime.Hours)
	}
	for _, attr := range info.ATAAttributes.Table {
		label := map[int]string{
			5:   "Reallocated sectors",
			197: "Pending sectors",
			198: "Offline uncorrectable sectors",
			199: "Interface CRC errors",
		}[attr.ID]
		if label != "" && attr.Raw.Value != nil {
			fmt.Fprintf(out, "  %s: %d\n", label, *attr.Raw.Value)
		}
	}
}

func readText(path string) string {
	data, _ := os.ReadFile(path)
	return strings.TrimSpace(string(data))
}
