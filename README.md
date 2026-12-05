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

- **Complete CPU Implementation**: Fetch-decode-execute cycle for CHIP-8 instructions
- **Memory Management**: 4KB memory space with fontset loading at 0x050-0x09F
- **Registers**: 16 general-purpose 8-bit registers (V0-VF) + Index Register (I) + Program Counter (PC)
- **Stack**: 16-level subroutine stack
- **Display**: 64×32 monochrome display buffer
- **Keypad**: 16-key hexadecimal keypad (0-F)
- **Fontset**: Built-in 4×5 pixel font for characters 0-F
- **ROM Loading**: Load CHIP-8 programs into memory at 0x200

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

### Basic Example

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
    c8.LoadROM(romData)

    // Run the emulation loop
    for {
        c8.Cycle()
        // Add timing control (typically 500-700 Hz for CPU)
        // Add display rendering
        // Add keypad input handling
    }
}
```

### Running the Emulator

Currently, the core emulation logic is implemented. To run actual games, you'll need to:

1. Implement a display renderer (SDL2, Ebiten, or terminal-based)
2. Add keyboard input handling for the 16-key keypad
3. Add timing control for CPU cycles (typically ~500-700 Hz)
4. Implement timer registers (delay timer and sound timer at 60 Hz)

Example with [Ebiten](https://ebiten.org/):

```go
// See examples/ebiten/main.go for a complete implementation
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

| Opcode | Instruction | Description | Status |
|--------|-------------|-------------|--------|
| `0x1NNN` | `JP addr` | Jump to address NNN | ✅ |
| `0x6XNN` | `LD Vx, byte` | Set Vx = NN | ✅ |
| `0x7XNN` | `ADD Vx, byte` | Set Vx = Vx + NN | ✅ |
| `0x8XY0` | `LD Vx, Vy` | Set Vx = Vy | ✅ |
| `0x8XY4` | `ADD Vx, Vy` | Set Vx = Vx + Vy, VF = carry | ✅ |
| `0xANNN` | `LD I, addr` | Set I = NNN | ✅ |

### Opcode Details

#### `0x1NNN` - Jump to address NNN
Sets the program counter to `NNN`.

#### `0x6XNN` - Load immediate
Sets register `Vx` to value `NN`.

#### `0x7XNN` - Add immediate
Adds value `NN` to register `Vx`. Does not affect carry flag (VF).

#### `0x8XY0` - Load register
Sets register `Vx` to the value of register `Vy`.

#### `0x8XY4` - Add register
Adds `Vy` to `Vx`. Sets `VF` to 1 if there's a carry (result > 255), 0 otherwise.

#### `0xANNN` - Load index register
Sets index register `I` to address `NNN`.

## Project Structure

```
chip8/
├── go.mod          # Go module definition
├── main.go         # Core CHIP-8 implementation
└── README.md       # This file
```

### Core Types

```go
type chip8 struct {
    memory  [4096]byte      // 4KB memory
    v       [16]byte        // V0-VF registers
    i       uint16          // Index register
    pc      uint16          // Program counter
    stack   [16]uint16      // Call stack
    sp      byte            // Stack pointer
    display [64 * 32]byte   // Display buffer (64x32)
    keypad  [16]bool        // Keypad state (0-F)
}
```

### Methods

- `NewChip8() *chip8` - Creates and initializes a new CHIP-8 instance
- `LoadROM(data []byte)` - Loads ROM data into memory starting at 0x200
- `Cycle()` - Executes a single fetch-decode-execute cycle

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

Currently, the project has no automated tests. Planned test coverage:

- [ ] Unit tests for each opcode
- [ ] Integration tests with known ROMs
- [ ] Display output verification
- [ ] Timer accuracy tests
- [ ] Keypad input tests

Example test structure:

```go
func TestOpcode6XNN(t *testing.T) {
    c8 := NewChip8()
    // Manually set up opcode 0x6142 (LD V1, 0x42)
    c8.memory[0x200] = 0x61
    c8.memory[0x201] = 0x42
    c8.Cycle()
    if c8.v[1] != 0x42 {
        t.Errorf("Expected V1=0x42, got 0x%X", c8.v[1])
    }
}
```

## Roadmap

### Phase 1: Core CPU (Current)
- [x] Basic CPU structure and memory
- [x] Fontset loading
- [x] ROM loading
- [x] Fetch-decode-execute cycle
- [x] Basic opcodes (JP, LD immediate, ADD immediate, LD register, ADD register, LD I)

### Phase 2: Complete Instruction Set
- [ ] `0x00E0` - CLS (Clear screen)
- [ ] `0x00EE` - RET (Return from subroutine)
- [ ] `0x2NNN` - CALL (Call subroutine)
- [ ] `0x3XNN` - SE Vx, byte (Skip if equal)
- [ ] `0x4XNN` - SNE Vx, byte (Skip if not equal)
- [ ] `0x5XY0` - SE Vx, Vy (Skip if equal)
- [ ] `0x8XY1` - OR Vx, Vy
- [ ] `0x8XY2` - AND Vx, Vy
- [ ] `0x8XY3` - XOR Vx, Vy
- [ ] `0x8XY5` - SUB Vx, Vy
- [ ] `0x8XY6` - SHR Vx {, Vy}
- [ ] `0x8XY7` - SUBN Vx, Vy
- [ ] `0x8XYE` - SHL Vx {, Vy}
- [ ] `0x9XY0` - SNE Vx, Vy
- [ ] `0xBNNN` - JP V0, addr
- [ ] `0xCXNN` - RND Vx, byte
- [ ] `0xDXYN` - DRW Vx, Vy, nibble (Draw sprite)
- [ ] `0xEX9E` - SKP Vx (Skip if key pressed)
- [ ] `0xEXA1` - SKNP Vx (Skip if key not pressed)
- [ ] `0xFX07` - LD Vx, DT
- [ ] `0xFX0A` - LD Vx, K (Wait for key)
- [ ] `0xFX15` - LD DT, Vx
- [ ] `0xFX18` - LD ST, Vx
- [ ] `0xFX1E` - ADD I, Vx
- [ ] `0xFX29` - LD F, Vx (Font sprite)
- [ ] `0xFX33` - LD B, Vx (BCD conversion)
- [ ] `0xFX55` - LD [I], Vx (Store registers)
- [ ] `0xFX65` - LD Vx, [I] (Load registers)

### Phase 3: Timers & Display
- [ ] Delay timer (60 Hz)
- [ ] Sound timer (60 Hz + beep)
- [ ] Display rendering (DRW instruction)
- [ ] Screen clearing (CLS instruction)

### Phase 4: Input & Frontend
- [ ] Keypad input handling
- [ ] SDL2/Ebiten/terminal frontend
- [ ] Configurable CPU speed
- [ ] Pause/resume/step debugging

### Phase 5: Polish
- [ ] Comprehensive test suite
- [ ] ROM validation
- [ ] Save/load state
- [ ] Disassembler/debugger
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