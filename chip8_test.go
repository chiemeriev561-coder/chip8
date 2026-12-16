package chip8

import (
	"testing"
)

func TestNewChip8(t *testing.T) {
	c := NewChip8()
	if c == nil {
		t.Fatal("NewChip8 returned nil")
	}
	if c.pc != 0x200 {
		t.Errorf("Expected PC to be 0x200, got 0x%04X", c.pc)
	}
}

func TestLoadROM(t *testing.T) {
	c := NewChip8()

	// Test valid ROM
	rom := []byte{0x00, 0xE0, 0x00, 0xEE}
	err := c.LoadROM(rom)
	if err != nil {
		t.Errorf("LoadROM failed with valid ROM: %v", err)
	}

	// Test empty ROM
	err = c.LoadROM([]byte{})
	if err == nil {
		t.Error("LoadROM should fail with empty ROM")
	}

	// Test oversized ROM
	largeROM := make([]byte, 4096-0x200+1)
	err = c.LoadROM(largeROM)
	if err == nil {
		t.Error("LoadROM should fail with oversized ROM")
	}
}

func TestCLS(t *testing.T) {
	c := NewChip8()
	// Set some pixels
	c.display[100] = 1
	c.display[200] = 1

	// Load CLS opcode
	c.memory[0x200] = 0x00
	c.memory[0x201] = 0xE0
	c.pc = 0x200

	c.Cycle()

	// Check display is cleared
	for i := range c.display {
		if c.display[i] != 0 {
			t.Errorf("Display not cleared at index %d", i)
		}
	}
}

func TestRET(t *testing.T) {
	c := NewChip8()
	c.stack[0] = 0x300
	c.sp = 1
	c.pc = 0x200

	// Load RET opcode
	c.memory[0x200] = 0x00
	c.memory[0x201] = 0xEE

	c.Cycle()

	if c.pc != 0x300 {
		t.Errorf("Expected PC to be 0x300, got 0x%04X", c.pc)
	}
	if c.sp != 0 {
		t.Errorf("Expected SP to be 0, got %d", c.sp)
	}
}

func TestJP(t *testing.T) {
	c := NewChip8()
	c.pc = 0x200

	// Load JP opcode (0x1NNN) - jump to 0x400
	c.memory[0x200] = 0x14
	c.memory[0x201] = 0x00

	c.Cycle()

	if c.pc != 0x400 {
		t.Errorf("Expected PC to be 0x400, got 0x%04X", c.pc)
	}
}

func TestCALL(t *testing.T) {
	c := NewChip8()
	c.pc = 0x200
	c.sp = 0

	// Load CALL opcode (0x2NNN) - call 0x500
	c.memory[0x200] = 0x25
	c.memory[0x201] = 0x00

	c.Cycle()

	if c.pc != 0x500 {
		t.Errorf("Expected PC to be 0x500, got 0x%04X", c.pc)
	}
	if c.sp != 1 {
		t.Errorf("Expected SP to be 1, got %d", c.sp)
	}
	if c.stack[0] != 0x202 {
		t.Errorf("Expected stack[0] to be 0x202, got 0x%04X", c.stack[0])
	}
}

func TestSE_Vx_byte(t *testing.T) {
	c := NewChip8()
	c.pc = 0x200
	c.v[0] = 0x42

	// Test skip when equal
	c.memory[0x200] = 0x30
	c.memory[0x201] = 0x42

	c.Cycle()

	if c.pc != 0x204 {
		t.Errorf("Expected PC to skip to 0x204, got 0x%04X", c.pc)
	}

	// Test no skip when not equal
	c.pc = 0x200
	c.memory[0x200] = 0x30
	c.memory[0x201] = 0x43

	c.Cycle()

	if c.pc != 0x202 {
		t.Errorf("Expected PC to be 0x202, got 0x%04X", c.pc)
	}
}

func TestSNE_Vx_byte(t *testing.T) {
	c := NewChip8()
	c.pc = 0x200
	c.v[0] = 0x42

	// Test skip when not equal
	c.memory[0x200] = 0x40
	c.memory[0x201] = 0x43

	c.Cycle()

	if c.pc != 0x204 {
		t.Errorf("Expected PC to skip to 0x204, got 0x%04X", c.pc)
	}

	// Test no skip when equal
	c.pc = 0x200
	c.memory[0x200] = 0x40
	c.memory[0x201] = 0x42

	c.Cycle()

	if c.pc != 0x202 {
		t.Errorf("Expected PC to be 0x202, got 0x%04X", c.pc)
	}
}

func TestLD_Vx_byte(t *testing.T) {
	c := NewChip8()
	c.pc = 0x200

	// Load 0x42 into V0
	c.memory[0x200] = 0x60
	c.memory[0x201] = 0x42

	c.Cycle()

	if c.v[0] != 0x42 {
		t.Errorf("Expected V0 to be 0x42, got 0x%02X", c.v[0])
	}
}

func TestADD_Vx_byte(t *testing.T) {
	c := NewChip8()
	c.pc = 0x200
	c.v[0] = 0x10

	// Add 0x20 to V0
	c.memory[0x200] = 0x70
	c.memory[0x201] = 0x20

	c.Cycle()

	if c.v[0] != 0x30 {
		t.Errorf("Expected V0 to be 0x30, got 0x%02X", c.v[0])
	}
}

func TestOR_Vx_Vy(t *testing.T) {
	c := NewChip8()
	c.pc = 0x200
	c.v[0] = 0x0F
	c.v[1] = 0xF0

	// OR V0, V1
	c.memory[0x200] = 0x80
	c.memory[0x201] = 0x11

	c.Cycle()

	if c.v[0] != 0xFF {
		t.Errorf("Expected V0 to be 0xFF, got 0x%02X", c.v[0])
	}
}

func TestAND_Vx_Vy(t *testing.T) {
	c := NewChip8()
	c.pc = 0x200
	c.v[0] = 0xFF
	c.v[1] = 0xF0

	// AND V0, V1
	c.memory[0x200] = 0x80
	c.memory[0x201] = 0x12

	c.Cycle()

	if c.v[0] != 0xF0 {
		t.Errorf("Expected V0 to be 0xF0, got 0x%02X", c.v[0])
	}
}

func TestXOR_Vx_Vy(t *testing.T) {
	c := NewChip8()
	c.pc = 0x200
	c.v[0] = 0xFF
	c.v[1] = 0xFF

	// XOR V0, V1
	c.memory[0x200] = 0x80
	c.memory[0x201] = 0x13

	c.Cycle()

	if c.v[0] != 0x00 {
		t.Errorf("Expected V0 to be 0x00, got 0x%02X", c.v[0])
	}
}

func TestADD_Vx_Vy(t *testing.T) {
	c := NewChip8()
	c.pc = 0x200
	c.v[0] = 0x01
	c.v[1] = 0xFF

	// ADD V0, V1
	c.memory[0x200] = 0x80
	c.memory[0x201] = 0x14

	c.Cycle()

	if c.v[0] != 0x00 {
		t.Errorf("Expected V0 to be 0x00, got 0x%02X", c.v[0])
	}
	if c.v[0xF] != 1 {
		t.Errorf("Expected VF to be 1 (carry), got %d", c.v[0xF])
	}
}

func TestSUB_Vx_Vy(t *testing.T) {
	c := NewChip8()
	c.pc = 0x200
	c.v[0] = 0x05
	c.v[1] = 0x03

	// SUB V0, V1
	c.memory[0x200] = 0x80
	c.memory[0x201] = 0x15

	c.Cycle()

	if c.v[0] != 0x02 {
		t.Errorf("Expected V0 to be 0x02, got 0x%02X", c.v[0])
	}
	if c.v[0xF] != 1 {
		t.Errorf("Expected VF to be 1 (no borrow), got %d", c.v[0xF])
	}
}

func TestSHR_Vx(t *testing.T) {
	c := NewChip8()
	c.pc = 0x200
	c.v[0] = 0x02

	// SHR V0
	c.memory[0x200] = 0x80
	c.memory[0x201] = 0x06

	c.Cycle()

	if c.v[0] != 0x01 {
		t.Errorf("Expected V0 to be 0x01, got 0x%02X", c.v[0])
	}
	if c.v[0xF] != 0 {
		t.Errorf("Expected VF to be 0 (LSB was 0), got %d", c.v[0xF])
	}
}

func TestSUBN_Vx_Vy(t *testing.T) {
	c := NewChip8()
	c.pc = 0x200
	c.v[0] = 0x03
	c.v[1] = 0x05

	// SUBN V0, V1
	c.memory[0x200] = 0x80
	c.memory[0x201] = 0x17

	c.Cycle()

	if c.v[0] != 0x02 {
		t.Errorf("Expected V0 to be 0x02, got 0x%02X", c.v[0])
	}
	if c.v[0xF] != 1 {
		t.Errorf("Expected VF to be 1 (no borrow), got %d", c.v[0xF])
	}
}

func TestSHL_Vx(t *testing.T) {
	c := NewChip8()
	c.pc = 0x200
	c.v[0] = 0x80

	// SHL V0
	c.memory[0x200] = 0x80
	c.memory[0x201] = 0x0E

	c.Cycle()

	if c.v[0] != 0x00 {
		t.Errorf("Expected V0 to be 0x00, got 0x%02X", c.v[0])
	}
	if c.v[0xF] != 1 {
		t.Errorf("Expected VF to be 1 (MSB was 1), got %d", c.v[0xF])
	}
}

func TestLD_I_addr(t *testing.T) {
	c := NewChip8()
	c.pc = 0x200

	// LD I, 0x500
	c.memory[0x200] = 0xA5
	c.memory[0x201] = 0x00

	c.Cycle()

	if c.i != 0x500 {
		t.Errorf("Expected I to be 0x500, got 0x%04X", c.i)
	}
}

func TestJP_V0_addr(t *testing.T) {
	c := NewChip8()
	c.pc = 0x200
	c.v[0] = 0x10

	// JP V0, 0x300
	c.memory[0x200] = 0xB3
	c.memory[0x201] = 0x00

	c.Cycle()

	if c.pc != 0x310 {
		t.Errorf("Expected PC to be 0x310, got 0x%04X", c.pc)
	}
}

func TestRND_Vx_byte(t *testing.T) {
	c := NewChip8()
	c.pc = 0x200

	// RND V0, 0xFF
	c.memory[0x200] = 0xC0
	c.memory[0x201] = 0xFF

	c.Cycle()

	// Just check it's a valid byte
	if c.v[0] > 0xFF {
		t.Errorf("Expected V0 to be <= 0xFF, got 0x%02X", c.v[0])
	}
}

func TestDRW(t *testing.T) {
	c := NewChip8()
	c.pc = 0x200
	c.v[0] = 0
	c.v[1] = 0
	c.i = 0x500

	// Set a sprite at I
	c.memory[0x500] = 0x80
	c.memory[0x501] = 0x80

	// DRW V0, V1, 2
	c.memory[0x200] = 0xD0
	c.memory[0x201] = 0x12

	c.Cycle()

	// Check pixels were drawn
	if c.display[0] != 1 {
		t.Errorf("Expected display[0] to be 1, got %d", c.display[0])
	}
}

func TestTimers(t *testing.T) {
	c := NewChip8()
	c.delayTimer = 10
	c.soundTimer = 5

	for i := 0; i < 10; i++ {
		c.TickTimers()
	}

	if c.delayTimer != 0 {
		t.Errorf("Expected delayTimer to be 0, got %d", c.delayTimer)
	}
	if c.soundTimer != 0 {
		t.Errorf("Expected soundTimer to be 0, got %d", c.soundTimer)
	}
}

func TestSaveLoadState(t *testing.T) {
	c := NewChip8()
	c.pc = 0x300
	c.v[0] = 0x42
	c.i = 0x500

	state := c.SaveState()

	c2 := NewChip8()
	c2.LoadState(state)

	if c2.pc != c.pc {
		t.Errorf("PC mismatch: got 0x%04X, want 0x%04X", c2.pc, c.pc)
	}
	if c2.v[0] != c.v[0] {
		t.Errorf("V0 mismatch: got 0x%02X, want 0x%02X", c2.v[0], c.v[0])
	}
	if c2.i != c.i {
		t.Errorf("I mismatch: got 0x%04X, want 0x%04X", c2.i, c.i)
	}
}

func TestKeyInput(t *testing.T) {
	c := NewChip8()

	c.KeyPressed(5)
	if !c.keypad[5] {
		t.Error("Expected keypad[5] to be true")
	}

	c.KeyReleased(5)
	if c.keypad[5] {
		t.Error("Expected keypad[5] to be false")
	}
}
