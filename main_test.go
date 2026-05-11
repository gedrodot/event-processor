package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestCompleteSuccess(t *testing.T) {
	cfg := Config{
		Floors:   2,
		Monsters: 2,
		OpenAt:   "14:00:00",
		Duration: 2,
	}

	events := `[14:00:00] 1 1
[14:05:00] 1 2
[14:10:00] 1 3
[14:15:00] 1 3
[14:20:00] 1 4
[14:25:00] 1 6
[14:30:00] 1 7
[14:35:00] 1 8`

	var output bytes.Buffer
	processChallenge(cfg, strings.NewReader(events), &output)
	result := output.String()

	if !strings.Contains(result, "[SUCCESS] 1") {
		t.Error("Expected SUCCESS")
	}
}

func TestPlayerDeath(t *testing.T) {
	cfg := Config{
		Floors:   2,
		Monsters: 2,
		OpenAt:   "14:00:00",
		Duration: 2,
	}

	events := `[14:00:00] 1 1
				[14:05:00] 1 2
				[14:10:00] 1 11 100`

	var output bytes.Buffer
	processChallenge(cfg, strings.NewReader(events), &output)
	result := output.String()

	if !strings.Contains(result, "is dead") {
		t.Error("Expected death")
	}
}

func TestDisqualification(t *testing.T) {
	cfg := Config{
		Floors:   2,
		Monsters: 2,
		OpenAt:   "14:00:00",
		Duration: 2,
	}

	events := `[14:05:00] 1 2`

	var output bytes.Buffer
	processChallenge(cfg, strings.NewReader(events), &output)
	result := output.String()

	if !strings.Contains(result, "disqualified") {
		t.Error("Expected disqualification")
	}
}

func TestImpossibleMoves(t *testing.T) {
	cfg := Config{
		Floors:   2,
		Monsters: 2,
		OpenAt:   "14:00:00",
		Duration: 2,
	}

	events := ` [14:00:00] 1 1
				[14:05:00] 1 2
				[14:10:00] 1 5`

	var output bytes.Buffer
	processChallenge(cfg, strings.NewReader(events), &output)
	result := output.String()

	if !strings.Contains(result, "imposible move") {
		t.Error("Expected impossible move")
	}
}

func TestHealthCap(t *testing.T) {
	cfg := Config{
		Floors:   2,
		Monsters: 2,
		OpenAt:   "14:00:00",
		Duration: 2,
	}

	events := `[14:00:00] 1 1
				[14:05:00] 1 2
				[14:10:00] 1 11 60
				[14:15:00] 1 10 80
				[14:20:00] 1 8`

	var output bytes.Buffer
	processChallenge(cfg, strings.NewReader(events), &output)
	result := output.String()

	if !strings.Contains(result, "HP:100") {
		t.Error("HP should cap at 100")
	}
}

func TestBossFloor(t *testing.T) {
	cfg := Config{
		Floors:   2,
		Monsters: 2,
		OpenAt:   "14:00:00",
		Duration: 2,
	}

	events := `[14:00:00] 1 1
[14:05:00] 1 2
[14:10:00] 1 3
[14:15:00] 1 3
[14:20:00] 1 4
[14:25:00] 1 6
[14:30:00] 1 7`

	var output bytes.Buffer
	processChallenge(cfg, strings.NewReader(events), &output)
	result := output.String()

	if !strings.Contains(result, "killed the boss") {
		t.Error("Expected boss kill")
	}
}

func TestMultiplePlayers(t *testing.T) {
	cfg := Config{
		Floors:   2,
		Monsters: 2,
		OpenAt:   "14:00:00",
		Duration: 2,
	}

	events := `[14:00:00] 1 1
[14:00:00] 2 1
[14:05:00] 1 2
[14:05:00] 2 2
[14:10:00] 1 3
[14:10:00] 2 11 100
[14:15:00] 1 3
[14:20:00] 1 4
[14:25:00] 1 6
[14:30:00] 1 7
[14:35:00] 1 8`

	var output bytes.Buffer
	processChallenge(cfg, strings.NewReader(events), &output)
	result := output.String()

	if !strings.Contains(result, "[SUCCESS] 1") || !strings.Contains(result, "[FAIL] 2") {
		t.Error("Expected different statuses")
	}
}
