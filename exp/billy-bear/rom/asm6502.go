package rom

import (
	"fmt"
)

// Asm is a two-pass 6502 assembler targeting NROM-256 PRG-ROM ($8000-$FFFF).
type Asm struct {
	origin uint16
	buf    []byte
	labels map[string]uint16
	fixups []fixup
	errs   []error
}

type fixupKind int

const (
	fixAbs16 fixupKind = iota
	fixRel8
	fixLo8
	fixHi8
)

type fixup struct {
	offset int
	pc     uint16 // PC of instruction end (for relative branches)
	label  string
	addend int
	kind   fixupKind
}

// NewAsm creates a 6502 assembler starting at origin (typically 0x8000).
func NewAsm(origin uint16) *Asm {
	return &Asm{
		origin: origin,
		buf:    make([]byte, 0, 32768),
		labels: make(map[string]uint16),
	}
}

// PC returns the current 16-bit program counter.
func (a *Asm) PC() uint16 {
	return a.origin + uint16(len(a.buf))
}

// Label defines a named address at the current PC.
func (a *Asm) Label(name string) {
	if _, exists := a.labels[name]; exists {
		a.errs = append(a.errs, fmt.Errorf("duplicate label %q", name))
		return
	}
	a.labels[name] = a.PC()
}

// Org pads with fill bytes until PC reaches addr.
func (a *Asm) Org(addr uint16, fill byte) {
	cur := a.PC()
	if addr < cur {
		a.errs = append(a.errs, fmt.Errorf("org $%04X behind current PC $%04X", addr, cur))
		return
	}
	for int(addr-cur) > 0 {
		a.buf = append(a.buf, fill)
		cur++
	}
}

// Bytes emits raw bytes.
func (a *Asm) Bytes(b ...byte) {
	a.buf = append(a.buf, b...)
}

// Word emits a 16-bit little-endian value.
func (a *Asm) Word(v uint16) {
	a.buf = append(a.buf, byte(v&0xFF), byte(v>>8))
}

// WordLabel emits a 16-bit little-endian label address (+ optional addend).
func (a *Asm) WordLabel(label string, addend ...int) {
	add := 0
	if len(addend) > 0 {
		add = addend[0]
	}
	a.fixups = append(a.fixups, fixup{
		offset: len(a.buf),
		label:  label,
		addend: add,
		kind:   fixAbs16,
	})
	a.buf = append(a.buf, 0, 0)
}

// LoLabel emits the low byte of a label address.
func (a *Asm) LoLabel(label string, addend ...int) {
	add := 0
	if len(addend) > 0 {
		add = addend[0]
	}
	a.fixups = append(a.fixups, fixup{offset: len(a.buf), label: label, addend: add, kind: fixLo8})
	a.buf = append(a.buf, 0)
}

// HiLabel emits the high byte of a label address.
func (a *Asm) HiLabel(label string, addend ...int) {
	add := 0
	if len(addend) > 0 {
		add = addend[0]
	}
	a.fixups = append(a.fixups, fixup{offset: len(a.buf), label: label, addend: add, kind: fixHi8})
	a.buf = append(a.buf, 0)
}

func (a *Asm) op(code byte)                    { a.buf = append(a.buf, code) }
func (a *Asm) op8(code, v byte)                { a.buf = append(a.buf, code, v) }
func (a *Asm) op16(code byte, addr uint16)     { a.buf = append(a.buf, code, byte(addr&0xFF), byte(addr>>8)) }
func (a *Asm) opAbsLabel(code byte, l string)  { a.buf = append(a.buf, code); a.WordLabel(l) }
func (a *Asm) opImmLo(code byte, l string)     { a.buf = append(a.buf, code); a.LoLabel(l) }
func (a *Asm) opImmHi(code byte, l string)     { a.buf = append(a.buf, code); a.HiLabel(l) }
func (a *Asm) opRel(code byte, l string) {
	a.buf = append(a.buf, code)
	off := len(a.buf)
	a.buf = append(a.buf, 0)
	a.fixups = append(a.fixups, fixup{
		offset: off,
		pc:     a.PC(),
		label:  l,
		kind:   fixRel8,
	})
}

// --- Load / Store ---
func (a *Asm) LDAImm(v byte)              { a.op8(0xA9, v) }
func (a *Asm) LDALo(l string)             { a.opImmLo(0xA9, l) }
func (a *Asm) LDAHi(l string)             { a.opImmHi(0xA9, l) }
func (a *Asm) LDAZP(zp byte)              { a.op8(0xA5, zp) }
func (a *Asm) LDAZPX(zp byte)             { a.op8(0xB5, zp) }
func (a *Asm) LDAAbs(addr uint16)         { a.op16(0xAD, addr) }
func (a *Asm) LDAAbsL(l string)           { a.opAbsLabel(0xAD, l) }
func (a *Asm) LDAAbsX(addr uint16)        { a.op16(0xBD, addr) }
func (a *Asm) LDAAbsXL(l string)          { a.opAbsLabel(0xBD, l) }
func (a *Asm) LDAAbsY(addr uint16)        { a.op16(0xB9, addr) }
func (a *Asm) LDAAbsYL(l string)          { a.opAbsLabel(0xB9, l) }
func (a *Asm) LDAIndY(zp byte)            { a.op8(0xB1, zp) }

func (a *Asm) LDXImm(v byte)              { a.op8(0xA2, v) }
func (a *Asm) LDXZP(zp byte)              { a.op8(0xA6, zp) }
func (a *Asm) LDXZPY(zp byte)             { a.op8(0xB6, zp) }
func (a *Asm) LDXAbs(addr uint16)         { a.op16(0xAE, addr) }
func (a *Asm) LDXAbsL(l string)           { a.opAbsLabel(0xAE, l) }
func (a *Asm) LDXAbsY(addr uint16)        { a.op16(0xBE, addr) }
func (a *Asm) LDXAbsYL(l string)          { a.opAbsLabel(0xBE, l) }

func (a *Asm) LDYImm(v byte)              { a.op8(0xA0, v) }
func (a *Asm) LDYZP(zp byte)              { a.op8(0xA4, zp) }
func (a *Asm) LDYZPX(zp byte)             { a.op8(0xB4, zp) }
func (a *Asm) LDYAbs(addr uint16)         { a.op16(0xAC, addr) }
func (a *Asm) LDYAbsX(addr uint16)        { a.op16(0xBC, addr) }
func (a *Asm) LDYAbsXL(l string)          { a.opAbsLabel(0xBC, l) }

func (a *Asm) STAZP(zp byte)              { a.op8(0x85, zp) }
func (a *Asm) STAZPX(zp byte)             { a.op8(0x95, zp) }
func (a *Asm) STAAbs(addr uint16)         { a.op16(0x8D, addr) }
func (a *Asm) STAAbsL(l string)           { a.opAbsLabel(0x8D, l) }
func (a *Asm) STAAbsX(addr uint16)        { a.op16(0x9D, addr) }
func (a *Asm) STAAbsY(addr uint16)        { a.op16(0x99, addr) }
func (a *Asm) STAIndY(zp byte)            { a.op8(0x91, zp) }

func (a *Asm) STXZP(zp byte)              { a.op8(0x86, zp) }
func (a *Asm) STXZPY(zp byte)             { a.op8(0x96, zp) }
func (a *Asm) STXAbs(addr uint16)         { a.op16(0x8E, addr) }

func (a *Asm) STYZP(zp byte)              { a.op8(0x84, zp) }
func (a *Asm) STYZPX(zp byte)             { a.op8(0x94, zp) }
func (a *Asm) STYAbs(addr uint16)         { a.op16(0x8C, addr) }

// --- Transfers & Stack ---
func (a *Asm) TAX() { a.op(0xAA) }
func (a *Asm) TXA() { a.op(0x8A) }
func (a *Asm) TAY() { a.op(0xA8) }
func (a *Asm) TYA() { a.op(0x98) }
func (a *Asm) TSX() { a.op(0xBA) }
func (a *Asm) TXS() { a.op(0x9A) }
func (a *Asm) PHA() { a.op(0x48) }
func (a *Asm) PLA() { a.op(0x68) }
func (a *Asm) PHP() { a.op(0x08) }
func (a *Asm) PLP() { a.op(0x28) }

// --- Arithmetic & Logic ---
func (a *Asm) ADCImm(v byte)              { a.op8(0x69, v) }
func (a *Asm) ADCZP(zp byte)              { a.op8(0x65, zp) }
func (a *Asm) ADCZPX(zp byte)             { a.op8(0x75, zp) }
func (a *Asm) ADCAbs(addr uint16)         { a.op16(0x6D, addr) }
func (a *Asm) ADCAbsX(addr uint16)        { a.op16(0x7D, addr) }
func (a *Asm) ADCAbsXL(l string)          { a.opAbsLabel(0x7D, l) }
func (a *Asm) ADCAbsY(addr uint16)        { a.op16(0x79, addr) }

func (a *Asm) SBCImm(v byte)              { a.op8(0xE9, v) }
func (a *Asm) SBCZP(zp byte)              { a.op8(0xE5, zp) }
func (a *Asm) SBCZPX(zp byte)             { a.op8(0xF5, zp) }
func (a *Asm) SBCAbs(addr uint16)         { a.op16(0xED, addr) }
func (a *Asm) SBCAbsX(addr uint16)        { a.op16(0xFD, addr) }
func (a *Asm) SBCAbsY(addr uint16)        { a.op16(0xF9, addr) }

func (a *Asm) ANDImm(v byte)              { a.op8(0x29, v) }
func (a *Asm) ANDZP(zp byte)              { a.op8(0x25, zp) }
func (a *Asm) ANDAbs(addr uint16)         { a.op16(0x2D, addr) }
func (a *Asm) ANDAbsX(addr uint16)        { a.op16(0x3D, addr) }

func (a *Asm) ORAImm(v byte)              { a.op8(0x09, v) }
func (a *Asm) ORAZP(zp byte)              { a.op8(0x05, zp) }
func (a *Asm) ORAAbs(addr uint16)         { a.op16(0x0D, addr) }
func (a *Asm) ORAAbsX(addr uint16)        { a.op16(0x1D, addr) }

func (a *Asm) EORImm(v byte)              { a.op8(0x49, v) }
func (a *Asm) EORZP(zp byte)              { a.op8(0x45, zp) }
func (a *Asm) EORAbs(addr uint16)         { a.op16(0x4D, addr) }

func (a *Asm) BITZP(zp byte)              { a.op8(0x24, zp) }
func (a *Asm) BITAbs(addr uint16)         { a.op16(0x2C, addr) }

// --- Compare ---
func (a *Asm) CMPImm(v byte)              { a.op8(0xC9, v) }
func (a *Asm) CMPZP(zp byte)              { a.op8(0xC5, zp) }
func (a *Asm) CMPZPX(zp byte)             { a.op8(0xD5, zp) }
func (a *Asm) CMPAbs(addr uint16)         { a.op16(0xCD, addr) }
func (a *Asm) CMPAbsX(addr uint16)        { a.op16(0xDD, addr) }
func (a *Asm) CMPAbsY(addr uint16)        { a.op16(0xD9, addr) }

func (a *Asm) CPXImm(v byte)              { a.op8(0xE0, v) }
func (a *Asm) CPXZP(zp byte)              { a.op8(0xE4, zp) }
func (a *Asm) CPYImm(v byte)              { a.op8(0xC0, v) }
func (a *Asm) CPYZP(zp byte)              { a.op8(0xC4, zp) }

// --- Inc / Dec ---
func (a *Asm) INCZP(zp byte)              { a.op8(0xE6, zp) }
func (a *Asm) INCZPX(zp byte)             { a.op8(0xF6, zp) }
func (a *Asm) INCAbs(addr uint16)         { a.op16(0xEE, addr) }
func (a *Asm) INCAbsX(addr uint16)        { a.op16(0xFE, addr) }
func (a *Asm) DECZP(zp byte)              { a.op8(0xC6, zp) }
func (a *Asm) DECZPX(zp byte)             { a.op8(0xD6, zp) }
func (a *Asm) DECAbs(addr uint16)         { a.op16(0xCE, addr) }
func (a *Asm) DECAbsX(addr uint16)        { a.op16(0xDE, addr) }
func (a *Asm) INX()                       { a.op(0xE8) }
func (a *Asm) DEX()                       { a.op(0xCA) }
func (a *Asm) INY()                       { a.op(0xC8) }
func (a *Asm) DEY()                       { a.op(0x88) }

// --- Shifts & Rotates ---
func (a *Asm) ASLA()                      { a.op(0x0A) }
func (a *Asm) ASLZP(zp byte)              { a.op8(0x06, zp) }
func (a *Asm) LSRA()                      { a.op(0x4A) }
func (a *Asm) LSRZP(zp byte)              { a.op8(0x46, zp) }
func (a *Asm) ROLA()                      { a.op(0x2A) }
func (a *Asm) ROLZP(zp byte)              { a.op8(0x26, zp) }
func (a *Asm) RORA()                      { a.op(0x6A) }
func (a *Asm) RORZP(zp byte)              { a.op8(0x66, zp) }

// --- Branches & Jumps ---
func (a *Asm) BPL(l string)               { a.opRel(0x10, l) }
func (a *Asm) BMI(l string)               { a.opRel(0x30, l) }
func (a *Asm) BVC(l string)               { a.opRel(0x50, l) }
func (a *Asm) BVS(l string)               { a.opRel(0x70, l) }
func (a *Asm) BCC(l string)               { a.opRel(0x90, l) }
func (a *Asm) BCS(l string)               { a.opRel(0xB0, l) }
func (a *Asm) BNE(l string)               { a.opRel(0xD0, l) }
func (a *Asm) BEQ(l string)               { a.opRel(0xF0, l) }

func (a *Asm) JMP(l string)               { a.opAbsLabel(0x4C, l) }
func (a *Asm) JMPAbs(addr uint16)         { a.op16(0x4C, addr) }
func (a *Asm) JSR(l string)               { a.opAbsLabel(0x20, l) }
func (a *Asm) RTS()                       { a.op(0x60) }
func (a *Asm) RTI()                       { a.op(0x40) }

// --- Flags & Control ---
func (a *Asm) CLC()                       { a.op(0x18) }
func (a *Asm) SEC()                       { a.op(0x38) }
func (a *Asm) CLI()                       { a.op(0x58) }
func (a *Asm) SEI()                       { a.op(0x78) }
func (a *Asm) CLV()                       { a.op(0xB8) }
func (a *Asm) CLD()                       { a.op(0xD8) }
func (a *Asm) SED()                       { a.op(0xF8) }
func (a *Asm) NOP()                       { a.op(0xEA) }

// Resolve applies all label fixups and returns the assembled machine code.
func (a *Asm) Resolve() ([]byte, error) {
	if len(a.errs) > 0 {
		return nil, a.errs[0]
	}
	out := make([]byte, len(a.buf))
	copy(out, a.buf)

	for _, f := range a.fixups {
		target, ok := a.labels[f.label]
		if !ok {
			return nil, fmt.Errorf("undefined label %q", f.label)
		}
		addr := int(target) + f.addend
		switch f.kind {
		case fixAbs16:
			out[f.offset] = byte(addr & 0xFF)
			out[f.offset+1] = byte((addr >> 8) & 0xFF)
		case fixLo8:
			out[f.offset] = byte(addr & 0xFF)
		case fixHi8:
			out[f.offset] = byte((addr >> 8) & 0xFF)
		case fixRel8:
			diff := addr - int(f.pc)
			if diff < -128 || diff > 127 {
				return nil, fmt.Errorf("branch to %q out of range (%d bytes from $%04X)", f.label, diff, f.pc)
			}
			out[f.offset] = byte(int8(diff))
		}
	}
	return out, nil
}
