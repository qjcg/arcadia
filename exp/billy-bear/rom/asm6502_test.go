package rom

import (
	"bytes"
	"testing"
)

func TestAsmBasicAndBranches(t *testing.T) {
	a := NewAsm(0x8000)
	a.SEI()
	a.CLD()
	a.LDXImm(0xFF)
	a.TXS()
	a.Label("loop")
	a.DEX()
	a.BNE("loop")
	a.JMP("done")
	a.Label("done")
	a.RTS()

	got, err := a.Resolve()
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	want := []byte{
		0x78,       // SEI
		0xD8,       // CLD
		0xA2, 0xFF, // LDX #$FF
		0x9A,       // TXS
		0xCA,       // DEX ($8005)
		0xD0, 0xFD, // BNE -3 ($8005)
		0x4C, 0x0B, 0x80, // JMP $800B
		0x60,       // RTS
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("got % X, want % X", got, want)
	}
}

func TestAsmBranchOutOfRange(t *testing.T) {
	a := NewAsm(0x8000)
	a.BNE("far")
	for range 200 {
		a.NOP()
	}
	a.Label("far")
	if _, err := a.Resolve(); err == nil {
		t.Fatal("expected branch out of range error")
	}
}
