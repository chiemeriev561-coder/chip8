package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"github.com/victor/chip8"
)

type Emulator struct {
	chip8           *chip8.Chip8
	romData         []byte
	cyclesPerSecond int
	paused          bool
	stepMode        bool
	running         bool
}

func main() {
	// Command line flags
	romPath := flag.String("rom", "", "Path to ROM file")
	cyclesPerSecond := flag.Int("speed", 500, "CPU cycles per second (default: 500)")
	debug := flag.Bool("debug", false, "Enable debug mode with step/pause controls")
	flag.Parse()

	if *romPath == "" {
		fmt.Println("Error: Please specify a ROM file with -rom flag")
		flag.Usage()
		os.Exit(1)
	}

	// Load ROM
	romData, err := os.ReadFile(*romPath)
	if err != nil {
		fmt.Printf("Error loading ROM: %v\n", err)
		os.Exit(1)
	}

	// Initialize emulator
	em := &Emulator{
		chip8:           chip8.NewChip8(),
		romData:         romData,
		cyclesPerSecond: *cyclesPerSecond,
		paused:          *debug,
		stepMode:        *debug,
		running:         true,
	}

	if err := em.chip8.LoadROM(romData); err != nil {
		fmt.Printf("Error loading ROM: %v\n", err)
		os.Exit(1)
	}

	// Setup signal handling for graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Start debug input handler if in debug mode
	if em.stepMode {
		go em.debugInputHandler()
	}

	fmt.Printf("CHIP-8 Emulator\n")
	fmt.Printf("ROM: %s (%d bytes)\n", *romPath, len(romData))
	fmt.Printf("Speed: %d cycles/sec\n", *cyclesPerSecond)
	if em.stepMode {
		fmt.Printf("Debug mode: ENABLED\n")
		fmt.Printf("Controls: [s]tep, [p]ause/resume, [q]uit, [r]un\n")
	}

	// Main emulation loop
	ticker := time.NewTicker(time.Second / time.Duration(em.cyclesPerSecond))
	defer ticker.Stop()

	timerTicker := time.NewTicker(time.Second / 60) // 60 Hz for timers
	defer timerTicker.Stop()

	for em.running {
		select {
		case <-sigChan:
			fmt.Println("\nShutting down...")
			em.running = false
		case <-ticker.C:
			if !em.paused {
				em.chip8.Cycle()
			}
		case <-timerTicker.C:
			em.chip8.TickTimers()
		}
	}
}

func (e *Emulator) debugInputHandler() {
	for e.running {
		var input string
		fmt.Scanln(&input)

		switch input {
		case "s":
			e.chip8.Cycle()
			fmt.Printf("PC: 0x%04X\n", e.chip8.GetPC())
		case "p":
			e.paused = !e.paused
			if e.paused {
				fmt.Println("Paused")
			} else {
				fmt.Println("Resumed")
			}
		case "r":
			e.paused = false
			e.stepMode = false
			fmt.Println("Running continuously")
		case "q":
			e.running = false
		default:
			fmt.Println("Unknown command. Available: s (step), p (pause/resume), r (run), q (quit)")
		}
	}
}

func init() {
	// Lock goroutine to main thread for potential GUI libraries in the future
	runtime.LockOSThread()
}
