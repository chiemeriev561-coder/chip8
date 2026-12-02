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
	return c
}
