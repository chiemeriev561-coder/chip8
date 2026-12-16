# CHIP-8 Emulator in Go

A simple CHIP-8 interpreter/emulator written in Go. This project implements the core CHIP-8 specification including CPU, memory, display, and keypad.

## Table of Contents

- [Overview](#overview)
- [Features](#features)
- [Architecture](#architecture)
- [Getting Started](#getting-started)
- [Usage](#usage)
- [CHIP-8 Technical Reference](#chip-8-technical-reference)
- [Implemented Opcodes](#implemented-opcodes)
- [Project Structure](#project-structure)
- [Building](#building)
- [Testing](#testing)
- [Roadmap](#roadmap)
- [References](#references)

---

## Overview

CHIP-8 is an interpreted programming language developed in the mid-1970s for creating video games on 8-bit microcomputers. It was originally used on the COSMAC VIP and Telmac 1800 computers. Many classic games like Pong, Breakout, and Tetris were written for CHIP-8.

This emulator implements the CHIP-8 virtual machine specification, allowing you to run CHIP-8 ROMs (games and programs) on modern hardware.

## Features

- **Complete CPU Implementation**: All 35 CHIP-8 opcodes implemented
- **Memory Management**: 4KB memory space with fontset loading at 0x050-0x09F
- **Registers**: 16 general-purpose 8-bit registers (V0-VF) + Index Register (I) + Program Counter (PC)
- **Stack**: 16-level subroutine stack
- **Display**: 64×32 monochrome display buffer with sprite drawing
- **Keypad**: 16-key hexadecimal keypad (0-F) with input handling
- **Timers**: Delay timer and sound timer at 60 Hz
- **Fontset**: Built-in 4×5 pixel font for characters 0-F
- **ROM Loading**: Load CHIP-8 programs into memory at 0x200 with validation
- **State Management**: Save and load emulator state to/from files
- **Disassembler**: Convert opcodes to human-readable mnemonics
- **CLI Frontend**: Terminal-based emulator with configurable speed and debug mode
- **Comprehensive Tests**: Full test suite for all opcodes and functionality

## Architecture

### Memory Map

```
0x000 - 0x1FF: Reserved for interpreter (fontset loaded at 0x050-0x09F)
0x200 - 0xFFF: Program ROM and work RAM
```

### Registers

| Register | Description |
|----------|-------------|
| V0-VE    | General purpose 8-bit registers |
| VF       | Carry/flag register |
| I        | 16-bit index register (memory address pointer) |
| PC       | 16-bit program counter (starts at 0x200) |
| SP       | 8-bit stack pointer |

### Display

- Resolution: 64 × 32 pixels
- Monochrome (on/off)
- Stored as a linear array of 2048 bytes

### Keypad Layout

```
┌───┬───┬───┬───┐
│ 1 │ 2 │ 3 │ C │
├───┼───┼───┼───┤
│ 4 │ 5 │ 6 │ D │
├───┼───┼───┼───┤
│ 7 │ 8 │ 9 │ E │
├───┼───┼───┼───┤
│ A │ 0 │ B │ F │
└───┴───┴───┴───┘
```

Mapped to CHIP-8 keys 0-F.

## Getting Started

### Prerequisites

- Go 1.21 or later

### Installation

```bash
git clone https://github.com/yourusername/chip8.git
cd chip8
go mod tidy
```

## Usage

### Running the CLI Emulator

```bash
# Build the emulator
go build ./cmd/chip8

# Run a ROM with default settings (500 cycles/sec)
./chip8 -rom path/to/rom.ch8

# Run with custom speed
./chip8 -rom path/to/rom.ch8 -speed 700

# Run in debug mode with step/pause controls
./chip8 -rom path/to/rom.ch8 -debug
```

#### Debug Mode Commands

- `s` - Step through one instruction
- `p` - Pause/resume execution
- `r` - Run continuously
- `q` - Quit emulator

### Library Usage

```go
package main

import (
    "fmt"
    "os"
    "github.com/victor/chip8"
)

func main() {
    // Create a new CHIP-8 instance
    c8 := chip8.NewChip8()

    // Load a ROM file
    romData, err := os.ReadFile("games/pong.ch8")
    if err != nil {
        fmt.Printf("Failed to load ROM: %v\n", err)
        return
    }
    if err := c8.LoadROM(romData); err != nil {
        fmt.Printf("Invalid ROM: %v\n", err)
        return
    }

    // Run the emulation loop
    for {
        c8.Cycle()
        c8.TickTimers() // Update timers at 60 Hz
        // Add display rendering using c8.GetDisplay()
        // Add keypad input handling using c8.KeyPressed() / c8.KeyReleased()
    }
}
```

### State Management

```go
// Save emulator state to file
c8.SaveStateToFile("save.state")

// Load emulator state from file
c8.LoadStateFromFile("save.state")
```

### Disassembly

```go
// Disassemble a single opcode
mnemonic := chip8.Disassemble(0x6142) // Returns "LD V1, 0x42"

// Disassemble a range of memory
instructions := c8.DisassembleMemory(0x200, 0x300)
for _, instr := range instructions {
    fmt.Println(instr)
}
```

## CHIP-8 Technical Reference

### Instruction Format

Each instruction is 2 bytes (16 bits), stored big-endian in memory.

```
First byte:  High nibble = opcode group, Low nibble = X register
Second byte: High nibble = Y register, Low nibble = N/NN/NNN
```

### Timing

- **CPU Clock**: ~500-700 Hz (varies by implementation)
- **Timers**: 60 Hz (delay timer and sound timer decrement at this rate)
- **Display Refresh**: 60 Hz

## Implemented Opcodes

All 35 CHIP-8 opcodes are implemented:

| Opcode | Instruction | Description |
|--------|-------------|-------------|
| `0x00E0` | `CLS` | Clear the display |
| `0x00EE` | `RET` | Return from subroutine |
| `0x1NNN` | `JP addr` | Jump to address NNN |
| `0x2NNN` | `CALL addr` | Call subroutine at NNN |
| `0x3XNN` | `SE Vx, byte` | Skip if Vx == NN |
| `0x4XNN` | `SNE Vx, byte` | Skip if Vx != NN |
| `0x5XY0` | `SE Vx, Vy` | Skip if Vx == Vy |
| `0x6XNN` | `LD Vx, byte` | Set Vx = NN |
| `0x7XNN` | `ADD Vx, byte` | Set Vx = Vx + NN |
| `0x8XY0` | `LD Vx, Vy` | Set Vx = Vy |
| `0x8XY1` | `OR Vx, Vy` | Set Vx = Vx OR Vy |
| `0x8XY2` | `AND Vx, Vy` | Set Vx = Vx AND Vy |
| `0x8XY3` | `XOR Vx, Vy` | Set Vx = Vx XOR Vy |
| `0x8XY4` | `ADD Vx, Vy` | Set Vx = Vx + Vy, VF = carry |
| `0x8XY5` | `SUB Vx, Vy` | Set Vx = Vx - Vy, VF = NOT borrow |
| `0x8XY6` | `SHR Vx` | Set Vx = Vx >> 1, VF = LSB |
| `0x8XY7` | `SUBN Vx, Vy` | Set Vx = Vy - Vx, VF = NOT borrow |
| `0x8XYE` | `SHL Vx` | Set Vx = Vx << 1, VF = MSB |
| `0x9XY0` | `SNE Vx, Vy` | Skip if Vx != Vy |
| `0xANNN` | `LD I, addr` | Set I = NNN |
| `0xBNNN` | `JP V0, addr` | Jump to NNN + V0 |
| `0xCXNN` | `RND Vx, byte` | Set Vx = random AND NN |
| `0xDXYN` | `DRW Vx, Vy, nibble` | Draw sprite at Vx, Vy |
| `0xEX9E` | `SKP Vx` | Skip if key Vx pressed |
| `0xEXA1` | `SKNP Vx` | Skip if key Vx not pressed |
| `0xFX07` | `LD Vx, DT` | Set Vx = delay timer |
| `0xFX0A` | `LD Vx, K` | Wait for key press |
| `0xFX15` | `LD DT, Vx` | Set delay timer = Vx |
| `0xFX18` | `LD ST, Vx` | Set sound timer = Vx |
| `0xFX1E` | `ADD I, Vx` | Set I = I + Vx |
| `0xFX29` | `LD F, Vx` | Set I = sprite location |
| `0xFX33` | `LD B, Vx` | Store BCD of Vx |
| `0xFX55` | `LD [I], Vx` | Store registers V0-Vx |
| `0xFX65` | `LD Vx, [I]` | Load registers V0-Vx |

## Project Structure

```
chip8/
├── go.mod              # Go module definition
├── chip8.go            # Core CHIP-8 implementation
├── disassembler.go     # Opcode disassembler
├── chip8_test.go       # Comprehensive test suite
├── cmd/
│   └── chip8/
│       └── main.go     # CLI frontend
└── README.md           # This file
```

### Core Types

```go
type Chip8 struct {
    memory     [4096]byte      // 4KB memory
    v          [16]byte        // V0-VF registers
    i          uint16          // Index register
    pc         uint16          // Program counter
    stack      [16]uint16      // Call stack
    sp         byte            // Stack pointer
    display    [64 * 32]byte   // Display buffer (64x32)
    keypad     [16]bool        // Keypad state (0-F)
    delayTimer byte            // Delay timer
    soundTimer byte            // Sound timer
    waitingForKey      bool    // Waiting for key press
    waitingKeyRegister byte   // Register to store key in
}
```

### Methods

- `NewChip8() *Chip8` - Creates and initializes a new CHIP-8 instance
- `LoadROM(data []byte) error` - Loads ROM data into memory starting at 0x200 with validation
- `Cycle()` - Executes a single fetch-decode-execute cycle
- `TickTimers()` - Decrements delay and sound timers (call at 60 Hz)
- `KeyPressed(key byte)` - Handle key press event
- `KeyReleased(key byte)` - Handle key release event
- `GetPC() uint16` - Get current program counter
- `GetDisplay() [64 * 32]byte` - Get display buffer
- `GetV(index byte) byte` - Get register value
- `SaveState() *State` - Get current emulator state
- `LoadState(state *State)` - Restore emulator from state
- `SaveStateToFile(filename string) error` - Save state to file
- `LoadStateFromFile(filename string) error` - Load state from file
- `DisassembleMemory(start, end uint16) []string` - Disassemble memory range

## Building

```bash
# Build the project
go build

# Run tests
go test ./...

# Format code
go fmt ./...

# Vet code
go vet ./...
```

## Testing

The project includes a comprehensive test suite covering all opcodes and functionality:

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run tests with verbose output
go test -v ./...
```

Test coverage includes:
- [x] Unit tests for each opcode
- [x] ROM validation tests
- [x] Timer tests
- [x] Keypad input tests
- [x] State save/load tests
- [x] Register operations tests

## Roadmap

### Phase 1: Core CPU (Current)
- [x] Basic CPU structure and memory
- [x] Fontset loading
- [x] ROM loading
- [x] Fetch-decode-execute cycle
- [x] Basic opcodes (JP, LD immediate, ADD immediate, LD register, ADD register, LD I)

### Phase 2: Complete Instruction Set
- [x] `0x00E0` - CLS (Clear screen)
- [x] `0x00EE` - RET (Return from subroutine)
- [x] `0x2NNN` - CALL (Call subroutine)
- [x] `0x3XNN` - SE Vx, byte (Skip if equal)
- [x] `0x4XNN` - SNE Vx, byte (Skip if not equal)
- [x] `0x5XY0` - SE Vx, Vy (Skip if equal)
- [x] `0x8XY1` - OR Vx, Vy
- [x] `0x8XY2` - AND Vx, Vy
- [x] `0x8XY3` - XOR Vx, Vy
- [x] `0x8XY5` - SUB Vx, Vy
- [x] `0x8XY6` - SHR Vx {, Vy}
- [x] `0x8XY7` - SUBN Vx, Vy
- [x] `0x8XYE` - SHL Vx {, Vy}
- [x] `0x9XY0` - SNE Vx, Vy
- [x] `0xBNNN` - JP V0, addr
- [x] `0xCXNN` - RND Vx, byte
- [x] `0xDXYN` - DRW Vx, Vy, nibble (Draw sprite)
- [x] `0xEX9E` - SKP Vx (Skip if key pressed)
- [x] `0xEXA1` - SKNP Vx (Skip if key not pressed)
- [x] `0xFX07` - LD Vx, DT
- [x] `0xFX0A` - LD Vx, K (Wait for key)
- [x] `0xFX15` - LD DT, Vx
- [x] `0xFX18` - LD ST, Vx
- [x] `0xFX1E` - ADD I, Vx
- [x] `0xFX29` - LD F, Vx (Font sprite)
- [x] `0xFX33` - LD B, Vx (BCD conversion)
- [x] `0xFX55` - LD [I], Vx (Store registers)
- [x] `0xFX65` - LD Vx, [I] (Load registers)

### Phase 3: Timers & Display
- [x] Delay timer (60 Hz)
- [x] Sound timer (60 Hz + beep)
- [x] Display rendering (DRW instruction)
- [x] Screen clearing (CLS instruction)

### Phase 4: Input & Frontend
- [x] Keypad input handling
- [x] SDL2/Ebiten/terminal frontend
- [x] Configurable CPU speed
- [x] Pause/resume/step debugging

### Phase 5: Polish
- [x] Comprehensive test suite
- [x] ROM validation
- [x] Save/load state
- [x] Disassembler/debugger
- [ ] Documentation website

## References

- [CHIP-8 Technical Reference (Cowgod)](http://devernay.free.fr/hacks/chip8/C8TECH10.HTM)
- [CHIP-8 Wikipedia](https://en.wikipedia.org/wiki/CHIP-8)
- [CHIP-8 Instruction Set](https://tobiasvl.github.io/blog/write-a-chip-8-emulator/)
- [Mastering CHIP-8](https://github.com/mattmikolay/chip-8/wiki)
- [Awesome CHIP-8](https://github.com/tobiasvl/awesome-chip8)

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

---

*Happy emulating! 🎮*