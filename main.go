package chip8

import "fmt"

type chip8 struct {
	memory  [4096]byte
	v       [16]byte
	i       uint16
	pc      uint16
	stack   [16]uint16
	sp      byte
	display [64 * 32]byte
	keypad  [16]bool
	delayTimer byte
	soundTimer byte
}

func NewChip8() *chip8 {
	c := &chip8{}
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

func (c *chip8) LoadROM(data []byte) {
	copy(c.memory[0x200:], data)
}

func (c *chip8) Cycle() {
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
	switch opcode & 0xF000 {
	case 0x1000: // 1NNN: Jump to address NNN
		c.pc = nnn

	case 0x6000: // 6XNN: Set Vx = NN
		c.v[x] = nn

	case 0x7000: // 7XNN: Set Vx = Vx + NN (carry flag unchanged)
		c.v[x] += nn

	case 0x8000: // Arithmetic / Logical Group
		switch n {
		case 0x0: // 8XY0: Set Vx = Vy
			c.v[x] = c.v[y]

		case 0x4: // 8XY4: Set Vx = Vx + Vy, set VF = carry
			sum := uint16(c.v[x]) + uint16(c.v[y])
			c.v[x] = byte(sum)
			if sum > 0xFF {
				c.v[0xF] = 1 // Carry flag set
			} else {
				c.v[0xF] = 0 // Carry flag cleared
			}

		default:
			fmt.Printf("Unhandled 0x8000 sub-opcode: 0x%X\n", opcode)
		}

	case 0xA000: // ANNN: Set Index Register I = NNN
		c.i = nnn

	default:
		fmt.Printf("Unknown opcode: 0x%X\n", opcode)
	}
}

func (c *chip8) TickTimers() {
	if c.delayTimer > 0 {
		c.delayTimer--
	}
	if c.soundTimer > 0 {
		c.soundTimer--
		// Trigger buzzer / beep audio while c.soundTimer > 0
	}
}