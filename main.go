package main

type chip8 struct {
	memory  [4096]byte
	v       [16]byte
	i       uint16
	pc      uint16
	stack   [16]uint16
	sp      byte
	Display [64 * 32]byte
	keypad  [16]bool
}

func NewChip8() *chip8 {
	c := &chip8{}
	c.pc = 0x200 //finger starts at 0x200 where game starts
	// The 16 font pictures, 5 bytes each
	fontset := []byte{
		0xF0, 0x90, 0x90, 0x90, 0xF0, // 0
		0x20, 0x60, 0x20, 0x20, 0x70, // 1
		0xF0, 0x10, 0xF0, 0x80, 0xF0, // 2
		0xF0, 0x10, 0xF0, 0x10, 0xF0, // 3
		// ... and so on for 4, 5, 6, 7, 8, 9, A, B, C, D, E, F
	}

	// Copy them into Memory starting at 0x50
	copy(c.memory[0x50:], fontset)
	return c
}

func (c *chip8) LoadROM(data []byte) {
	copy(c.memory[0x200:], data)
}

func (c *chip8) Cycle() {
    // FETCH: Read 2 numbers at PC and combine them into one instruction
    opcode := uint16(c.memory[c.pc])<<8 | uint16(c.memory[c.pc+1])
    c.pc += 2


}


func (c *Chip8) Cycle() {
    // FETCH
    opcode := uint16(c.Memory[c.PC])<<8 | uint16(c.Memory[c.PC+1])
    c.PC += 2

    // DECODE
    x   := (opcode & 0x0F00) >> 8
    y   := (opcode & 0x00F0) >> 4
    n   := opcode & 0x000F
    nn  := byte(opcode & 0x00FF)
    nnn := opcode & 0x0FFF
}