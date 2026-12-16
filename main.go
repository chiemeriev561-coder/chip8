package chip8

import "fmt"

type chip8 struct {
	memory     [4096]byte
	v          [16]byte
	i          uint16
	pc         uint16
	stack      [16]uint16
	sp         byte
	display    [64 * 32]byte
	keypad     [16]bool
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
	_ = (opcode & 0x00F0) >> 4 // y - unused until more opcodes implemented
	_ = opcode & 0x000F        // n - unused until more opcodes implemented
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

	if opcode&0xF000 == 0x2000 { // CALL: Call subroutine at NNN
		c.stack[c.sp] = c.pc
		c.sp++
		c.pc = nnn
	}

	if opcode&0xF000 == 0xF000 {
		switch nn {
		case 0x07: // FX07: Set Vx = delay timer value
			c.v[x] = c.delayTimer

		case 0x15: // FX15: Set delay timer = Vx
			c.delayTimer = c.v[x]

		case 0x18: // FX18: Set sound timer = Vx
			c.soundTimer = c.v[x]

		default:
			fmt.Printf("Unhandled 0xF000 sub-opcode: 0x%X\n", opcode)
		}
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
