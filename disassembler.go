package chip8

import "fmt"

// Disassemble returns the mnemonic for a given opcode
func Disassemble(opcode uint16) string {
	switch opcode {
	case 0x00E0:
		return "CLS"
	case 0x00EE:
		return "RET"
	}

	nibble := opcode & 0xF000
	switch nibble {
	case 0x1000:
		return fmt.Sprintf("JP 0x%03X", opcode&0x0FFF)
	case 0x2000:
		return fmt.Sprintf("CALL 0x%03X", opcode&0x0FFF)
	case 0x3000:
		return fmt.Sprintf("SE V%X, 0x%02X", (opcode&0x0F00)>>8, opcode&0x00FF)
	case 0x4000:
		return fmt.Sprintf("SNE V%X, 0x%02X", (opcode&0x0F00)>>8, opcode&0x00FF)
	case 0x5000:
		if opcode&0x000F == 0x0000 {
			return fmt.Sprintf("SE V%X, V%X", (opcode&0x0F00)>>8, (opcode&0x00F0)>>4)
		}
		return fmt.Sprintf("UNKNOWN 0x%04X", opcode)
	case 0x6000:
		return fmt.Sprintf("LD V%X, 0x%02X", (opcode&0x0F00)>>8, opcode&0x00FF)
	case 0x7000:
		return fmt.Sprintf("ADD V%X, 0x%02X", (opcode&0x0F00)>>8, opcode&0x00FF)
	case 0x8000:
		n := opcode & 0x000F
		x := (opcode & 0x0F00) >> 8
		y := (opcode & 0x00F0) >> 4
		switch n {
		case 0x0:
			return fmt.Sprintf("LD V%X, V%X", x, y)
		case 0x1:
			return fmt.Sprintf("OR V%X, V%X", x, y)
		case 0x2:
			return fmt.Sprintf("AND V%X, V%X", x, y)
		case 0x3:
			return fmt.Sprintf("XOR V%X, V%X", x, y)
		case 0x4:
			return fmt.Sprintf("ADD V%X, V%X", x, y)
		case 0x5:
			return fmt.Sprintf("SUB V%X, V%X", x, y)
		case 0x6:
			return fmt.Sprintf("SHR V%X", x)
		case 0x7:
			return fmt.Sprintf("SUBN V%X, V%X", x, y)
		case 0xE:
			return fmt.Sprintf("SHL V%X", x)
		default:
			return fmt.Sprintf("UNKNOWN 0x%04X", opcode)
		}
	case 0x9000:
		if opcode&0x000F == 0x0000 {
			return fmt.Sprintf("SNE V%X, V%X", (opcode&0x0F00)>>8, (opcode&0x00F0)>>4)
		}
		return fmt.Sprintf("UNKNOWN 0x%04X", opcode)
	case 0xA000:
		return fmt.Sprintf("LD I, 0x%03X", opcode&0x0FFF)
	case 0xB000:
		return fmt.Sprintf("JP V0, 0x%03X", opcode&0x0FFF)
	case 0xC000:
		return fmt.Sprintf("RND V%X, 0x%02X", (opcode&0x0F00)>>8, opcode&0x00FF)
	case 0xD000:
		return fmt.Sprintf("DRW V%X, V%X, %X", (opcode&0x0F00)>>8, (opcode&0x00F0)>>4, opcode&0x000F)
	case 0xE000:
		nn := byte(opcode & 0x00FF)
		x := (opcode & 0x0F00) >> 8
		switch nn {
		case 0x9E:
			return fmt.Sprintf("SKP V%X", x)
		case 0xA1:
			return fmt.Sprintf("SKNP V%X", x)
		default:
			return fmt.Sprintf("UNKNOWN 0x%04X", opcode)
		}
	case 0xF000:
		nn := byte(opcode & 0x00FF)
		x := (opcode & 0x0F00) >> 8
		switch nn {
		case 0x07:
			return fmt.Sprintf("LD V%X, DT", x)
		case 0x0A:
			return fmt.Sprintf("LD V%X, K", x)
		case 0x15:
			return fmt.Sprintf("LD DT, V%X", x)
		case 0x18:
			return fmt.Sprintf("LD ST, V%X", x)
		case 0x1E:
			return fmt.Sprintf("ADD I, V%X", x)
		case 0x29:
			return fmt.Sprintf("LD F, V%X", x)
		case 0x33:
			return fmt.Sprintf("LD B, V%X", x)
		case 0x55:
			return fmt.Sprintf("LD [I], V%X", x)
		case 0x65:
			return fmt.Sprintf("LD V%X, [I]", x)
		default:
			return fmt.Sprintf("UNKNOWN 0x%04X", opcode)
		}
	default:
		return fmt.Sprintf("UNKNOWN 0x%04X", opcode)
	}
}

// DisassembleMemory disassembles a range of memory addresses
func (c *Chip8) DisassembleMemory(start, end uint16) []string {
	var result []string
	for pc := start; pc < end; pc += 2 {
		opcode := uint16(c.memory[pc])<<8 | uint16(c.memory[pc+1])
		mnemonic := Disassemble(opcode)
		result = append(result, fmt.Sprintf("0x%04X: %s", pc, mnemonic))
	}
	return result
}
