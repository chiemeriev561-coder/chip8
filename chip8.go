package chip8

import (
	"encoding/gob"
	"fmt"
	"math/rand/v2"
	"os"
)

type Chip8 struct {
	memory             [4096]byte
	v                  [16]byte
	i                  uint16
	pc                 uint16
	stack              [16]uint16
	sp                 byte
	display            [64 * 32]byte
	keypad             [16]bool
	delayTimer         byte
	soundTimer         byte
	waitingForKey      bool
	waitingKeyRegister byte
}

func NewChip8() *Chip8 {
	c := &Chip8{}
	c.pc = 0x200

	fontset := []byte{
		0xF0, 0x90, 0x90, 0x90, 0xF0, // 0
		0x20, 0x60, 0x20, 0x20, 0x70, // 1
		0xF0, 0x10, 0xF0, 0x80, 0xF0, // 2
		0xF0, 0x10, 0xF0, 0x10, 0xF0, // 3
		0x90, 0x90, 0xF0, 0x10, 0x10, // 4
		0xF0, 0x80, 0xF0, 0x10, 0xF0, // 5
		0xF0, 0x80, 0xF0, 0x90, 0xF0, // 6
		0xF0, 0x10, 0x20, 0x40, 0x40, // 7
		0xF0, 0x90, 0xF0, 0x90, 0xF0, // 8
		0xF0, 0x90, 0xF0, 0x10, 0xF0, // 9
		0xF0, 0x90, 0xF0, 0x90, 0x90, // A
		0xE0, 0x90, 0xE0, 0x90, 0xE0, // B
		0xF0, 0x80, 0x80, 0x80, 0xF0, // C
		0xE0, 0x90, 0x90, 0x90, 0xE0, // D
		0xF0, 0x80, 0xF0, 0x80, 0xF0, // E
		0xF0, 0x80, 0xF0, 0x80, 0x80, // F
	}

	copy(c.memory[0x50:], fontset)
	return c
}

func (c *Chip8) LoadROM(data []byte) error {
	maxROMSize := 4096 - 0x200
	if len(data) > maxROMSize {
		return fmt.Errorf("ROM too large: %d bytes (max %d bytes)", len(data), maxROMSize)
	}
	if len(data) == 0 {
		return fmt.Errorf("ROM is empty")
	}
	copy(c.memory[0x200:], data)
	return nil
}

func (c *Chip8) Cycle() {
	// FETCH
	opcode := uint16(c.memory[c.pc])<<8 | uint16(c.memory[c.pc+1])
	c.pc += 2

	// DECODE
	x := (opcode & 0x0F00) >> 8
	y := (opcode & 0x00F0) >> 4
	n := opcode & 0x000F
	nn := byte(opcode & 0x00FF)
	nnn := opcode & 0x0FFF

	// EXECUTE
	switch opcode {
	case 0x00E0: // CLS: Clear the display
		c.display = [64 * 32]byte{}
	case 0x00EE: // RET: Return from subroutine
		c.sp--
		c.pc = c.stack[c.sp]
	}

	if opcode&0xF000 == 0x1000 { // 1NNN: JP addr - Jump to address NNN
		c.pc = nnn
	}

	if opcode&0xF000 == 0x2000 { // CALL: Call subroutine at NNN
		c.stack[c.sp] = c.pc
		c.sp++
		c.pc = nnn
	}

	if opcode&0xF000 == 0x3000 { // 3XNN: SE Vx, byte - Skip if Vx == NN
		if c.v[x] == nn {
			c.pc += 2
		}
	}

	if opcode&0xF000 == 0x4000 { // 4XNN: SNE Vx, byte - Skip if Vx != NN
		if c.v[x] != nn {
			c.pc += 2
		}
	}

	if opcode&0xF000 == 0x5000 && opcode&0x000F == 0x0000 { // 5XY0: SE Vx, Vy - Skip if Vx == Vy
		if c.v[x] == c.v[y] {
			c.pc += 2
		}
	}

	if opcode&0xF000 == 0x6000 { // 6XNN: LD Vx, byte - Set Vx = NN
		c.v[x] = nn
	}

	if opcode&0xF000 == 0x7000 { // 7XNN: ADD Vx, byte - Set Vx = Vx + NN
		c.v[x] += nn
	}

	if opcode&0xF000 == 0x8000 {
		switch n {
		case 0x0: // 8XY0: LD Vx, Vy - Set Vx = Vy
			c.v[x] = c.v[y]
		case 0x1: // 8XY1: OR Vx, Vy - Set Vx = Vx OR Vy
			c.v[x] |= c.v[y]
		case 0x2: // 8XY2: AND Vx, Vy - Set Vx = Vx AND Vy
			c.v[x] &= c.v[y]
		case 0x3: // 8XY3: XOR Vx, Vy - Set Vx = Vx XOR Vy
			c.v[x] ^= c.v[y]
		case 0x4: // 8XY4: ADD Vx, Vy - Set Vx = Vx + Vy, VF = carry
			result := uint16(c.v[x]) + uint16(c.v[y])
			c.v[0xF] = 0
			if result > 255 {
				c.v[0xF] = 1
			}
			c.v[x] = byte(result)
		case 0x5: // 8XY5: SUB Vx, Vy - Set Vx = Vx - Vy, VF = NOT borrow
			if c.v[x] >= c.v[y] {
				c.v[0xF] = 1
			} else {
				c.v[0xF] = 0
			}
			c.v[x] -= c.v[y]
		case 0x6: // 8XY6: SHR Vx {, Vy} - Set Vx = Vx >> 1, VF = LSB
			c.v[0xF] = c.v[x] & 0x1
			c.v[x] >>= 1
		case 0x7: // 8XY7: SUBN Vx, Vy - Set Vx = Vy - Vx, VF = NOT borrow
			if c.v[y] >= c.v[x] {
				c.v[0xF] = 1
			} else {
				c.v[0xF] = 0
			}
			c.v[x] = c.v[y] - c.v[x]
		case 0xE: // 8XYE: SHL Vx {, Vy} - Set Vx = Vx << 1, VF = MSB
			c.v[0xF] = (c.v[x] & 0x80) >> 7
			c.v[x] <<= 1
		default:
			fmt.Printf("Unhandled 0x8000 sub-opcode: 0x%X\n", opcode)
		}
	}

	if opcode&0xF000 == 0x9000 && opcode&0x000F == 0x0000 { // 9XY0: SNE Vx, Vy - Skip if Vx != Vy
		if c.v[x] != c.v[y] {
			c.pc += 2
		}
	}

	if opcode&0xF000 == 0xA000 { // ANNN: LD I, addr - Set I = NNN
		c.i = nnn
	}

	if opcode&0xF000 == 0xB000 { // BNNN: JP V0, addr - Jump to NNN + V0
		c.pc = nnn + uint16(c.v[0])
	}

	if opcode&0xF000 == 0xC000 { // CXNN: RND Vx, byte - Set Vx = random AND NN
		c.v[x] = byte(rand.Uint32()) & nn
	}

	if opcode&0xF000 == 0xD000 { // DXYN: DRW Vx, Vy, nibble - Draw sprite
		c.v[0xF] = 0
		spriteHeight := n
		for row := uint16(0); row < spriteHeight; row++ {
			pixel := c.memory[c.i+row]
			for col := uint16(0); col < 8; col++ {
				if (pixel & (0x80 >> col)) != 0 {
					xPos := (uint16(c.v[x]) + col) % 64
					yPos := (uint16(c.v[y]) + row) % 32
					index := yPos*64 + xPos
					if c.display[index] == 1 {
						c.v[0xF] = 1
					}
					c.display[index] ^= 1
				}
			}
		}
	}

	if opcode&0xF000 == 0xE000 {
		switch nn {
		case 0x9E: // EX9E: SKP Vx - Skip if key Vx is pressed
			if c.keypad[c.v[x]] {
				c.pc += 2
			}
		case 0xA1: // EXA1: SKNP Vx - Skip if key Vx is not pressed
			if !c.keypad[c.v[x]] {
				c.pc += 2
			}
		default:
			fmt.Printf("Unhandled 0xE000 sub-opcode: 0x%X\n", opcode)
		}
	}

	if opcode&0xF000 == 0xF000 {
		switch nn {
		case 0x07: // FX07: Set Vx = delay timer value
			c.v[x] = c.delayTimer
		case 0x0A: // FX0A: LD Vx, K - Wait for key press
			c.waitingForKey = true
			c.waitingKeyRegister = byte(x)
			c.pc -= 2 // Don't advance PC until key is pressed
		case 0x15: // FX15: Set delay timer = Vx
			c.delayTimer = c.v[x]
		case 0x18: // FX18: Set sound timer = Vx
			c.soundTimer = c.v[x]
		case 0x1E: // FX1E: ADD I, Vx - Set I = I + Vx
			c.i += uint16(c.v[x])
		case 0x29: // FX29: LD F, Vx - Set I = location of sprite for digit Vx
			c.i = uint16(c.v[x]*5) + 0x50
		case 0x33: // FX33: LD B, Vx - Store BCD of Vx at I, I+1, I+2
			c.memory[c.i] = c.v[x] / 100
			c.memory[c.i+1] = (c.v[x] / 10) % 10
			c.memory[c.i+2] = c.v[x] % 10
		case 0x55: // FX55: LD [I], Vx - Store registers V0 through Vx in memory
			for i := uint16(0); i <= uint16(x); i++ {
				c.memory[c.i+i] = c.v[i]
			}
		case 0x65: // FX65: LD Vx, [I] - Load registers V0 through Vx from memory
			for i := uint16(0); i <= uint16(x); i++ {
				c.v[i] = c.memory[c.i+i]
			}
		default:
			fmt.Printf("Unhandled 0xF000 sub-opcode: 0x%X\n", opcode)
		}
	}
}

func (c *Chip8) TickTimers() {
	if c.delayTimer > 0 {
		c.delayTimer--
	}
	if c.soundTimer > 0 {
		c.soundTimer--
		// Trigger buzzer / beep audio while c.soundTimer > 0
	}
}

func (c *Chip8) KeyPressed(key byte) {
	c.keypad[key] = true
	if c.waitingForKey {
		c.v[c.waitingKeyRegister] = key
		c.waitingForKey = false
	}
}

func (c *Chip8) KeyReleased(key byte) {
	c.keypad[key] = false
}

func (c *Chip8) GetPC() uint16 {
	return c.pc
}

func (c *Chip8) GetDisplay() [64 * 32]byte {
	return c.display
}

func (c *Chip8) GetV(index byte) byte {
	return c.v[index]
}

// State represents the complete emulator state for save/load
type State struct {
	Memory             [4096]byte
	V                  [16]byte
	I                  uint16
	PC                 uint16
	Stack              [16]uint16
	SP                 byte
	Display            [64 * 32]byte
	Keypad             [16]bool
	DelayTimer         byte
	SoundTimer         byte
	WaitingForKey      bool
	WaitingKeyRegister byte
}

// SaveState returns the current emulator state
func (c *Chip8) SaveState() *State {
	return &State{
		Memory:             c.memory,
		V:                  c.v,
		I:                  c.i,
		PC:                 c.pc,
		Stack:              c.stack,
		SP:                 c.sp,
		Display:            c.display,
		Keypad:             c.keypad,
		DelayTimer:         c.delayTimer,
		SoundTimer:         c.soundTimer,
		WaitingForKey:      c.waitingForKey,
		WaitingKeyRegister: c.waitingKeyRegister,
	}
}

// LoadState restores the emulator from a saved state
func (c *Chip8) LoadState(state *State) {
	c.memory = state.Memory
	c.v = state.V
	c.i = state.I
	c.pc = state.PC
	c.stack = state.Stack
	c.sp = state.SP
	c.display = state.Display
	c.keypad = state.Keypad
	c.delayTimer = state.DelayTimer
	c.soundTimer = state.SoundTimer
	c.waitingForKey = state.WaitingForKey
	c.waitingKeyRegister = state.WaitingKeyRegister
}

// SaveStateToFile saves the emulator state to a file
func (c *Chip8) SaveStateToFile(filename string) error {
	state := c.SaveState()
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := gob.NewEncoder(file)
	return encoder.Encode(state)
}

// LoadStateFromFile loads the emulator state from a file
func (c *Chip8) LoadStateFromFile(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	var state State
	decoder := gob.NewDecoder(file)
	if err := decoder.Decode(&state); err != nil {
		return err
	}

	c.LoadState(&state)
	return nil
}
