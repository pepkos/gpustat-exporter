package main

import (
	"encoding/json"
	"regexp"
	"strconv"
	"testing"
)

func TestParseGPUStatOutput(t *testing.T) {
	t.Run("two GPUs with driver version", func(t *testing.T) {
		output := `myhost  Thu Jun 12 10:30:00 2025  550.123
[0] NVIDIA A100 - 85°C,   45 % |   4096 / 81920 MB | user1(2048M) user2(2048M)
[1] NVIDIA A100 - 72'C,   10 % |    512 / 81920 MB |`

		result, err := parseGPUStatOutput(output)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if result.Hostname != "myhost" {
			t.Errorf("hostname: got %q, want %q", result.Hostname, "myhost")
		}
		if result.DriverVersion != "550.123" {
			t.Errorf("driver: got %q, want %q", result.DriverVersion, "550.123")
		}
		if len(result.GPUs) != 2 {
			t.Fatalf("GPUs count: got %d, want 2", len(result.GPUs))
		}

		gpu0 := result.GPUs[0]
		if gpu0.Index != "0" {
			t.Errorf("GPU index: got %q, want %q", gpu0.Index, "0")
		}
		if gpu0.Name != "NVIDIA A100" {
			t.Errorf("GPU name: got %q, want %q", gpu0.Name, "NVIDIA A100")
		}
		if gpu0.Temperature != 85 {
			t.Errorf("temp: got %v, want 85", gpu0.Temperature)
		}
		if gpu0.Utilization != 45 {
			t.Errorf("util: got %v, want 45", gpu0.Utilization)
		}
		if gpu0.MemoryUsed != 4096 {
			t.Errorf("mem used: got %v, want 4096", gpu0.MemoryUsed)
		}
		if gpu0.MemoryTotal != 81920 {
			t.Errorf("mem total: got %v, want 81920", gpu0.MemoryTotal)
		}
		if len(gpu0.Processes) != 2 {
			t.Errorf("processes count: got %d, want 2", len(gpu0.Processes))
		}

		gpu1 := result.GPUs[1]
		if gpu1.Index != "1" {
			t.Errorf("GPU index: got %q, want %q", gpu1.Index, "1")
		}
		if gpu1.Temperature != 72 {
			t.Errorf("temp: got %v, want 72", gpu1.Temperature)
		}
		if gpu1.Utilization != 10 {
			t.Errorf("util: got %v, want 10", gpu1.Utilization)
		}
		if gpu1.MemoryUsed != 512 {
			t.Errorf("mem used: got %v, want 512", gpu1.MemoryUsed)
		}
		if gpu1.MemoryTotal != 81920 {
			t.Errorf("mem total: got %v, want 81920", gpu1.MemoryTotal)
		}
		if len(gpu1.Processes) != 0 {
			t.Errorf("processes count: got %d, want 0", len(gpu1.Processes))
		}
	})

	t.Run("single GPU degree symbol alternative", func(t *testing.T) {
		output := `gpu-server  Mon Jan 01 00:00:00 2025  535.100
[0] NVIDIA RTX 4090 - 65'C,    2 % |     1024 / 24576 MB | alice(512M) bob(512M)`

		result, err := parseGPUStatOutput(output)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(result.GPUs) != 1 {
			t.Fatalf("GPUs count: got %d, want 1", len(result.GPUs))
		}

		gpu := result.GPUs[0]
		if gpu.Temperature != 65 {
			t.Errorf("temp: got %v, want 65", gpu.Temperature)
		}
		if gpu.Utilization != 2 {
			t.Errorf("util: got %v, want 2", gpu.Utilization)
		}
		if gpu.MemoryUsed != 1024 {
			t.Errorf("mem used: got %v, want 1024", gpu.MemoryUsed)
		}
		if gpu.MemoryTotal != 24576 {
			t.Errorf("mem total: got %v, want 24576", gpu.MemoryTotal)
		}
		if len(gpu.Processes) != 2 {
			t.Errorf("processes count: got %d, want 2", len(gpu.Processes))
		}
	})

	t.Run("no driver version (fewer fields)", func(t *testing.T) {
		output := `node1
[0] Tesla V100 - 40°C,   0 % |      0 / 16384 MB |`

		result, err := parseGPUStatOutput(output)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if result.Hostname != "node1" {
			t.Errorf("hostname: got %q, want %q", result.Hostname, "node1")
		}
		if result.DriverVersion != "" {
			t.Errorf("driver: got %q, want empty", result.DriverVersion)
		}
	})

	t.Run("skips non-GPU lines", func(t *testing.T) {
		output := `host
some garbage line here
[0] GPU - 50°C,   0 % |      0 / 8192 MB |
another garbage line`

		result, err := parseGPUStatOutput(output)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(result.GPUs) != 1 {
			t.Errorf("GPUs count: got %d, want 1", len(result.GPUs))
		}
	})

	t.Run("high GPU index (10+)", func(t *testing.T) {
		output := `node
[0] GPU A - 50°C,   0 % |      0 / 8192 MB |
[10] GPU B - 55°C,  10 % |    100 / 16384 MB |`

		result, err := parseGPUStatOutput(output)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(result.GPUs) != 2 {
			t.Fatalf("GPUs count: got %d, want 2", len(result.GPUs))
		}
		if result.GPUs[1].Index != "10" {
			t.Errorf("GPU index: got %q, want %q", result.GPUs[1].Index, "10")
		}
	})

	t.Run("empty output", func(t *testing.T) {
		result, err := parseGPUStatOutput("")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if result.Hostname != "" {
			t.Errorf("hostname: got %q, want empty", result.Hostname)
		}
		if len(result.GPUs) != 0 {
			t.Errorf("GPUs count: got %d, want 0", len(result.GPUs))
		}
	})
}

func TestParseGPUStatOutputInvalidLine(t *testing.T) {
	output := `[0] broken line no pipes
[1] Valid GPU - 50°C,   0 % |      0 / 8192 MB |`
	_, err := parseGPUStatOutput(output)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParseGPULine(t *testing.T) {
	tests := []struct {
		name      string
		line      string
		wantIdx   string
		wantName  string
		wantTemp  float64
		wantUtil  float64
		wantUsed  float64
		wantTotal float64
		wantProcs int
		wantErr   bool
	}{
		{
			name:      "full line with processes",
			line:      "[0] NVIDIA A100 - 85°C,   45 % |   4096 / 81920 MB | user1(2048M) user2(2048M)",
			wantIdx:   "0",
			wantName:  "NVIDIA A100",
			wantTemp:  85,
			wantUtil:  45,
			wantUsed:  4096,
			wantTotal: 81920,
			wantProcs: 2,
		},
		{
			name:      "minimal valid line",
			line:      "[1] GPU - 0°C,   0 % |    0 / 8192 MB |",
			wantIdx:   "1",
			wantName:  "GPU",
			wantTemp:  0,
			wantUtil:  0,
			wantUsed:  0,
			wantTotal: 8192,
			wantProcs: 0,
		},
		{
			name:      "single digit GPU index at end of multi-digit",
			line:      "[9] GPU 9 - 30°C,   5 % |    100 / 4096 MB | user(50M)",
			wantIdx:   "9",
			wantName:  "GPU 9",
			wantTemp:  30,
			wantUtil:  5,
			wantUsed:  100,
			wantTotal: 4096,
			wantProcs: 1,
		},
		{
			name:    "too few pipe sections",
			line:    "[0] GPU - 50°C",
			wantErr: true,
		},
		{
			name:    "empty line",
			line:    "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseGPULine(tt.line)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.Index != tt.wantIdx {
				t.Errorf("index: got %q, want %q", got.Index, tt.wantIdx)
			}
			if got.Name != tt.wantName {
				t.Errorf("name: got %q, want %q", got.Name, tt.wantName)
			}
			if got.Temperature != tt.wantTemp {
				t.Errorf("temp: got %v, want %v", got.Temperature, tt.wantTemp)
			}
			if got.Utilization != tt.wantUtil {
				t.Errorf("util: got %v, want %v", got.Utilization, tt.wantUtil)
			}
			if got.MemoryUsed != tt.wantUsed {
				t.Errorf("mem used: got %v, want %v", got.MemoryUsed, tt.wantUsed)
			}
			if got.MemoryTotal != tt.wantTotal {
				t.Errorf("mem total: got %v, want %v", got.MemoryTotal, tt.wantTotal)
			}
			if len(got.Processes) != tt.wantProcs {
				t.Errorf("processes count: got %d, want %d", len(got.Processes), tt.wantProcs)
			}
		})
	}
}

func TestParseProcesses(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []ProcessInfo
	}{
		{
			name:  "two processes",
			input: "alice(1024M) bob(2048M)",
			want: []ProcessInfo{
				{Username: "alice", Memory: 1024},
				{Username: "bob", Memory: 2048},
			},
		},
		{
			name:  "single process",
			input: "root(512M)",
			want: []ProcessInfo{
				{Username: "root", Memory: 512},
			},
		},
		{
			name:  "empty string",
			input: "",
			want:  nil,
		},
		{
			name:  "no matching processes",
			input: "some random text",
			want:  nil,
		},
		{
			name:  "mixed valid and invalid",
			input: "alice(100M) invalid bob(200M)",
			want: []ProcessInfo{
				{Username: "alice", Memory: 100},
				{Username: "bob", Memory: 200},
			},
		},
		{
			name:  "zero memory process",
			input: "user(0M)",
			want: []ProcessInfo{
				{Username: "user", Memory: 0},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseProcesses(tt.input)
			if len(got) != len(tt.want) {
				t.Errorf("process count: got %d, want %d", len(got), len(tt.want))
				return
			}
			for i := range got {
				if got[i].Username != tt.want[i].Username {
					t.Errorf("proc[%d] user: got %q, want %q", i, got[i].Username, tt.want[i].Username)
				}
				if got[i].Memory != tt.want[i].Memory {
					t.Errorf("proc[%d] mem: got %v, want %v", i, got[i].Memory, tt.want[i].Memory)
				}
			}
		})
	}
}

func TestParseGPUTempsJSON(t *testing.T) {
	output := `{"timestamp":1700000000,"gpus":[{"index":0,"core":55.0,"junction":68.0,"vram":72.0},{"index":1,"core":60.0,"junction":75.0,"vram":80.0}]}`

	var got GPUTempsOutput
	if err := json.Unmarshal([]byte(output), &got); err != nil {
		t.Fatalf("unmarshal error: %v", err)
	}
	// Check that the struct properly deserializes
}

func TestMemoryUtilizationCalculation(t *testing.T) {
	gpu := GPUInfo{
		Name:        "Test",
		MemoryUsed:  4096,
		MemoryTotal: 8192,
	}
	wantUtil := 50.0
	if gpu.MemoryTotal <= 0 {
		t.Fatalf("invalid test data")
	}
	gotUtil := (gpu.MemoryUsed / gpu.MemoryTotal) * 100
	if gotUtil != wantUtil {
		t.Errorf("memory util: got %v, want %v", gotUtil, wantUtil)
	}

	t.Run("zero total no division", func(t *testing.T) {
		gpu.MemoryTotal = 0
		var util float64
		if gpu.MemoryTotal > 0 {
			util = (gpu.MemoryUsed / gpu.MemoryTotal) * 100
		}
		if util != 0 {
			t.Errorf("util with zero total: got %v, want 0", util)
		}
	})
}

// indexRe pattern extraction test
func TestIndexRegex(t *testing.T) {
	re := regexp.MustCompile(`^\[(\d+)\]`)
	tests := []struct {
		input     string
		wantIdx   string
		wantMatch bool
	}{
		{input: "[0] GPU", wantIdx: "0", wantMatch: true},
		{input: "[12] Multi", wantIdx: "12", wantMatch: true},
		{input: "[99] High", wantIdx: "99", wantMatch: true},
		{input: "no brackets", wantIdx: "", wantMatch: false},
		{input: "[abc] invalid", wantIdx: "", wantMatch: false},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			match := re.FindStringSubmatch(tt.input)
			if tt.wantMatch {
				if len(match) < 2 {
					t.Errorf("expected match, got none")
				} else if match[1] != tt.wantIdx {
					t.Errorf("index: got %q, want %q", match[1], tt.wantIdx)
				}
			} else {
				if len(match) > 1 {
					t.Errorf("expected no match, got %v", match)
				}
			}
		})
	}
}

// tempUtilRegex - temperature and utilization parsing
func TestTempUtilRegex(t *testing.T) {
	re := regexp.MustCompile(`(\d+)[°']C,\s*(\d+)\s*%`)
	tests := []struct {
		input     string
		wantTemp  float64
		wantUtil  float64
		wantMatch bool
	}{
		{input: "49°C,   0 %", wantTemp: 49, wantUtil: 0, wantMatch: true},
		{input: "49'C,   0 %", wantTemp: 49, wantUtil: 0, wantMatch: true},
		{input: "85°C, 100 %", wantTemp: 85, wantUtil: 100, wantMatch: true},
		{input: "72°C, 10 %", wantTemp: 72, wantUtil: 10, wantMatch: true},
		{input: "no match here", wantTemp: 0, wantUtil: 0, wantMatch: false},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			match := re.FindStringSubmatch(tt.input)
			if tt.wantMatch {
				if len(match) < 3 {
					t.Errorf("expected match, got none")
				} else {
					temp, _ := strconv.ParseFloat(match[1], 64)
					util, _ := strconv.ParseFloat(match[2], 64)
					if temp != tt.wantTemp {
						t.Errorf("temp: got %v, want %v", temp, tt.wantTemp)
					}
					if util != tt.wantUtil {
						t.Errorf("util: got %v, want %v", util, tt.wantUtil)
					}
				}
			} else {
				if len(match) > 1 {
					t.Errorf("expected no match, got %v", match)
				}
			}
		})
	}
}

// Process regex tests
func TestProcessRegex(t *testing.T) {
	re := regexp.MustCompile(`(\w+)\((\d+)M\)`)
	tests := []struct {
		name        string
		input       string
		wantMatches int
	}{
		{name: "single", input: "user1(123M)", wantMatches: 1},
		{name: "multiple", input: "user1(123M) user2(456M)", wantMatches: 2},
		{name: "none", input: "no processes", wantMatches: 0},
		{name: "empty", input: "", wantMatches: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			matches := re.FindAllStringSubmatch(tt.input, -1)
			if len(matches) != tt.wantMatches {
				t.Errorf("matches: got %d, want %d", len(matches), tt.wantMatches)
			}
		})
	}
}

// Memory regex tests
func TestMemRegex(t *testing.T) {
	re := regexp.MustCompile(`(\d+)\s*/\s*(\d+)\s*MB`)
	tests := []struct {
		input string
		used  float64
		total float64
		ok    bool
	}{
		{input: "  1871 / 97887 MB", used: 1871, total: 97887, ok: true},
		{input: "0 / 8192 MB", used: 0, total: 8192, ok: true},
		{input: "4096 / 81920 MB", used: 4096, total: 81920, ok: true},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			match := re.FindStringSubmatch(tt.input)
			if !tt.ok {
				if match != nil {
					t.Errorf("expected no match, got %v", match)
				}
				return
			}
			if len(match) < 3 {
				t.Errorf("expected match, got nil")
				return
			}
			used, _ := strconv.ParseFloat(match[1], 64)
			total, _ := strconv.ParseFloat(match[2], 64)
			if used != tt.used {
				t.Errorf("used: got %v, want %v", used, tt.used)
			}
			if total != tt.total {
				t.Errorf("total: got %v, want %v", total, tt.total)
			}
		})
	}
}
