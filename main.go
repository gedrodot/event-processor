package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Floors   int    `json:"Floors"`
	Monsters int    `json:"Monsters"`
	OpenAt   string `json:"OpenAt"`
	Duration int    `json:"Duration"`
}

type Player struct {
	ID                  int
	Status              string
	Registered          bool
	Entered             bool
	HP                  int
	CurrentFloor        int
	MonstersKilled      map[int]int
	FloorTimes          map[int]time.Duration
	LastFloorEnterTime  time.Time
	ClearedNormalFloors int
	BossFloorEntered    bool
	BossDefeated        bool
	BossTime            time.Duration
	LastBossEnterTime   time.Time
	EnterTime           time.Time
	LeaveTime           time.Time
}

func main() {
	configPath := flag.String("config", "config.json", "Path to config file")
	eventsPath := flag.String("events", "", "Path to events file (empty for stdin)")
	flag.Parse()

	config, err := loadConfig(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		os.Exit(1)
	}

	var input io.Reader = os.Stdin
	if *eventsPath != "" {
		file, err := os.Open(*eventsPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error opening events file: %v\n", err)
			os.Exit(1)
		}
		defer file.Close()
		input = file
	}

	processChallenge(config, input, os.Stdout)
}

func loadConfig(path string) (Config, error) {
	var cfg Config
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, err
	}
	err = json.Unmarshal(data, &cfg)
	return cfg, err
}

func processChallenge(cfg Config, input io.Reader, output io.Writer) {
	players := make(map[int]*Player)

	openTime, _ := time.Parse("15:04:05", cfg.OpenAt)
	closeTime := openTime.Add(time.Duration(cfg.Duration) * time.Hour)

	var currentDayOffset int
	var lastParsedTime time.Time
	dungeonClosed := false

	scanner := bufio.NewScanner(input)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		parts := strings.SplitN(line, "] ", 2)
		if len(parts) != 2 || !strings.HasPrefix(parts[0], "[") {
			continue
		}

		timeStr := parts[0][1:]
		parsedTime, _ := time.Parse("15:04:05", timeStr)
		parsedTime = parsedTime.AddDate(0, 0, currentDayOffset)

		if !lastParsedTime.IsZero() && parsedTime.Before(lastParsedTime) {
			currentDayOffset++
			parsedTime = parsedTime.AddDate(0, 0, 1)
		}
		lastParsedTime = parsedTime
		eventTime := parsedTime

		if !dungeonClosed && (eventTime.After(closeTime) || eventTime.Equal(closeTime)) {
			expireDungeon(players, closeTime, cfg)
			dungeonClosed = true
		}

		args := strings.SplitN(parts[1], " ", 3)
		if len(args) < 2 {
			continue
		}

		playerID, _ := strconv.Atoi(args[0])
		eventID, _ := strconv.Atoi(args[1])
		extraParam := ""
		if len(args) == 3 {
			extraParam = args[2]
		}

		player, exists := players[playerID]
		if !exists {
			player = &Player{
				ID:             playerID,
				Status:         "UNREGISTERED",
				HP:             100,
				MonstersKilled: make(map[int]int),
				FloorTimes:     make(map[int]time.Duration),
			}
			players[playerID] = player
		}

		if dungeonClosed {
			if player.Status == "UNREGISTERED" {
				player.Status = "DISQUAL"
			}
			continue
		}

		if player.Status == "FAIL" || player.Status == "SUCCESS" {
			fmt.Fprintf(output, "[%s] Player [%d] makes imposible move [%d]\n", timeStr, playerID, eventID)
			continue
		}
		if player.Status == "DISQUAL" {
			continue
		}

		if player.Status == "UNREGISTERED" && eventID != 1 {
			fmt.Fprintf(output, "[%s] Player [%d] is disqualified\n", timeStr, playerID)
			player.Status = "DISQUAL"
			continue
		}

		processEvent(cfg, player, eventID, extraParam, timeStr, eventTime, openTime, output)
	}

	if !dungeonClosed {
		expireDungeon(players, closeTime, cfg)
	}

	fmt.Fprintf(output, "\nFinal report:\n")

	var pIDs []int
	for id := range players {
		pIDs = append(pIDs, id)
	}
	sort.Ints(pIDs)

	for _, id := range pIDs {
		p := players[id]
		timeSpent := time.Duration(0)
		if p.Entered && !p.EnterTime.IsZero() && !p.LeaveTime.IsZero() {
			timeSpent = p.LeaveTime.Sub(p.EnterTime)
		}

		var totalClearedTime time.Duration
		for floor, count := range p.MonstersKilled {
			if count == cfg.Monsters {
				totalClearedTime += p.FloorTimes[floor]
			}
		}

		var avgFloorTime time.Duration
		if p.ClearedNormalFloors > 0 {
			avgFloorTime = totalClearedTime / time.Duration(p.ClearedNormalFloors)
		}

		fmt.Fprintf(output, "[%s] %d [%s, %s, %s] HP:%d\n",
			p.Status,
			p.ID,
			formatDuration(timeSpent),
			formatDuration(avgFloorTime),
			formatDuration(p.BossTime),
			p.HP,
		)
	}
}

func printEventOutput(p *Player, eventID int, extra string, timeStr string, out io.Writer) {
	switch eventID {
	case 1:
		fmt.Fprintf(out, "[%s] Player [%d] registered\n", timeStr, p.ID)
	case 2:
		fmt.Fprintf(out, "[%s] Player [%d] entered the dungeon\n", timeStr, p.ID)
	case 3:
		fmt.Fprintf(out, "[%s] Player [%d] killed the monster\n", timeStr, p.ID)
	case 4:
		fmt.Fprintf(out, "[%s] Player [%d] went to the next floor\n", timeStr, p.ID)
	case 5:
		fmt.Fprintf(out, "[%s] Player [%d] went to the previous floor\n", timeStr, p.ID)
	case 6:
		fmt.Fprintf(out, "[%s] Player [%d] entered the boss's floor\n", timeStr, p.ID)
	case 7:
		fmt.Fprintf(out, "[%s] Player [%d] killed the boss\n", timeStr, p.ID)
	case 8:
		fmt.Fprintf(out, "[%s] Player [%d] left the dungeon\n", timeStr, p.ID)
	case 9:
		fmt.Fprintf(out, "[%s] Player [%d] cannot continue due to [%s]\n", timeStr, p.ID, extra)
	case 10:
		fmt.Fprintf(out, "[%s] Player [%d] has restored [%s] of health\n", timeStr, p.ID, extra)
	case 11:
		fmt.Fprintf(out, "[%s] Player [%d] recieved [%s] of damage\n", timeStr, p.ID, extra)
	}
}

func processEvent(cfg Config, p *Player, eventID int, extra string, timeStr string, eventTime time.Time, openTime time.Time, out io.Writer) {
	impossible := func() {
		fmt.Fprintf(out, "[%s] Player [%d] makes imposible move [%d]\n", timeStr, p.ID, eventID)
	}

	switch eventID {
	case 1:
		if p.Status != "UNREGISTERED" {
			impossible()
			return
		}
		p.Status = "ACTIVE"
		p.Registered = true
		printEventOutput(p, eventID, extra, timeStr, out)

	case 2:
		if p.Entered || eventTime.Before(openTime) {
			impossible()
			return
		}
		p.Entered = true
		p.CurrentFloor = 1
		p.EnterTime = eventTime
		p.LastFloorEnterTime = eventTime
		if cfg.Floors == 1 {
			p.LastBossEnterTime = eventTime
		}
		printEventOutput(p, eventID, extra, timeStr, out)

	case 3:
		if !p.Entered || p.CurrentFloor == cfg.Floors || p.MonstersKilled[p.CurrentFloor] >= cfg.Monsters {
			impossible()
			return
		}
		p.MonstersKilled[p.CurrentFloor]++
		printEventOutput(p, eventID, extra, timeStr, out)

		if p.MonstersKilled[p.CurrentFloor] == cfg.Monsters {
			p.FloorTimes[p.CurrentFloor] += eventTime.Sub(p.LastFloorEnterTime)
			p.ClearedNormalFloors++
		}

	case 4:
		if !p.Entered || p.CurrentFloor >= cfg.Floors {
			impossible()
			return
		}
		if p.MonstersKilled[p.CurrentFloor] < cfg.Monsters {
			p.FloorTimes[p.CurrentFloor] += eventTime.Sub(p.LastFloorEnterTime)
		}
		p.CurrentFloor++
		p.LastFloorEnterTime = eventTime
		if p.CurrentFloor == cfg.Floors {
			p.LastBossEnterTime = eventTime
		}
		printEventOutput(p, eventID, extra, timeStr, out)

	case 5:
		if !p.Entered || p.CurrentFloor == 1 {
			impossible()
			return
		}
		if p.CurrentFloor < cfg.Floors {
			if p.MonstersKilled[p.CurrentFloor] < cfg.Monsters {
				p.FloorTimes[p.CurrentFloor] += eventTime.Sub(p.LastFloorEnterTime)
			}
		} else {
			if !p.BossDefeated && !p.LastBossEnterTime.IsZero() {
				p.BossTime += eventTime.Sub(p.LastBossEnterTime)
			}
			p.BossFloorEntered = false
		}
		p.CurrentFloor--
		p.LastFloorEnterTime = eventTime
		printEventOutput(p, eventID, extra, timeStr, out)

	case 6:
		if !p.Entered || p.CurrentFloor != cfg.Floors {
			impossible()
			return
		}
		if p.BossFloorEntered && p.BossDefeated {
			impossible()
			return
		}
		p.BossFloorEntered = true
		printEventOutput(p, eventID, extra, timeStr, out)

	case 7:
		if !p.Entered || p.CurrentFloor != cfg.Floors || p.BossDefeated || !p.BossFloorEntered {
			impossible()
			return
		}
		p.BossDefeated = true
		p.BossTime += eventTime.Sub(p.LastBossEnterTime)
		printEventOutput(p, eventID, extra, timeStr, out)

	case 8:
		if !p.Entered {
			impossible()
			return
		}
		printEventOutput(p, eventID, extra, timeStr, out)
		endChallengeActivePlayer(p, eventTime, cfg)

	case 9:
		if p.Entered {
			p.LeaveTime = eventTime
		}
		p.Status = "DISQUAL"
		printEventOutput(p, eventID, extra, timeStr, out)

	case 10:
		if !p.Entered {
			impossible()
			return
		}
		printEventOutput(p, eventID, extra, timeStr, out)
		amount, _ := strconv.Atoi(extra)
		p.HP += amount
		if p.HP > 100 {
			p.HP = 100
		}

	case 11:
		if !p.Entered {
			impossible()
			return
		}
		printEventOutput(p, eventID, extra, timeStr, out)
		amount, _ := strconv.Atoi(extra)
		p.HP -= amount
		if p.HP <= 0 {
			p.HP = 0
			fmt.Fprintf(out, "[%s] Player [%d] is dead\n", timeStr, p.ID)
			p.LeaveTime = eventTime
			p.Status = "FAIL"
		}
	default:
		impossible()
	}
}

func endChallengeActivePlayer(p *Player, endTime time.Time, cfg Config) {
	if p.CurrentFloor < cfg.Floors {
		if p.MonstersKilled[p.CurrentFloor] < cfg.Monsters {
			p.FloorTimes[p.CurrentFloor] += endTime.Sub(p.LastFloorEnterTime)
		}
	} else {
		if !p.BossDefeated && !p.LastBossEnterTime.IsZero() {
			p.BossTime += endTime.Sub(p.LastBossEnterTime)
		}
	}

	p.LeaveTime = endTime

	if p.ClearedNormalFloors == (cfg.Floors-1) && p.BossDefeated {
		p.Status = "SUCCESS"
	} else {
		p.Status = "FAIL"
	}
}

func expireDungeon(players map[int]*Player, closeTime time.Time, cfg Config) {
	for _, p := range players {
		if p.Status == "ACTIVE" {
			if p.Entered {
				endChallengeActivePlayer(p, closeTime, cfg)
			} else {
				p.Status = "FAIL"
			}
		}
	}
}

func formatDuration(d time.Duration) string {
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	s := int(d.Seconds()) % 60
	return fmt.Sprintf("%02d:%02d:%02d", h, m, s)
}
