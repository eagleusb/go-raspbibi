package smart

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestShowDisk(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("requires a Linux shell")
	}
	for _, tc := range []struct {
		name, json, exit string
		complete         bool
		want             []string
	}{
		{
			name:     "health failure still returns a report",
			json:     `{"smart_status":{"passed":false},"temperature":{"current":34},"ata_smart_attributes":{"table":[{"id":197,"raw":{"value":0}}]}}`,
			exit:     "8",
			complete: true,
			want:     []string{"SMART health: FAILED", "Temperature: 34 °C", "Pending sectors: 0", "Drive reports failing health"},
		},
		{
			name: "device permission error",
			json: `{"smartctl":{"messages":[{"string":"Permission denied","severity":"error"}]}}`,
			exit: "2",
			want: []string{"SMART health: Unavailable", "Permission denied"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("PATH", dir)
			script := "#!/bin/sh\nprintf '%s' '" + tc.json + "'\nexit " + tc.exit + "\n"
			if err := os.WriteFile(filepath.Join(dir, "smartctl"), []byte(script), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "size"), []byte("2097152\n"), 0644); err != nil {
				t.Fatal(err)
			}
			var out bytes.Buffer
			if got := showDisk(t.Context(), &out, dir, "/dev/sda", time.Second); got != tc.complete {
				t.Errorf("complete = %v, want %v; output: %s", got, tc.complete, &out)
			}
			for _, want := range append(tc.want, "Capacity: 1.0 GiB") {
				if !strings.Contains(out.String(), want) {
					t.Errorf("output missing %q: %s", want, &out)
				}
			}
		})
	}
}
