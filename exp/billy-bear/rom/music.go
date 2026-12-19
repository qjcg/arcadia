package rom

// NES NTSC APU timer periods for musical notes (CPU = 1789773 Hz):
// timer = round(1789773 / (16 * freq)) - 1
// Note index 0 = rest (silence).
var NotePeriodLo = []byte{
	0x00, // 0: rest
	0xAB, // 1: C3  (130.81 Hz -> 854 -> $356? wait: 1789773/(16*130.81)-1 = 854 = $0356)
	0xF1, // 2: D3  (146.83 -> 761 = $02F9)
	0x9C, // 3: E3  (164.81 -> 678 = $02A6)
	0x63, // 4: F3  (174.61 -> 640 = $0280)
	0xFE, // 5: G3  (196.00 -> 570 = $023A)
	0xAA, // 6: A3  (220.00 -> 507 = $01FB)
	0x68, // 7: B3  (246.94 -> 452 = $01C4)
	0xAA, // 8: C4  (261.63 -> 427 = $01AB)
	0x7C, // 9: D4  (293.66 -> 380 = $017C)
	0x53, // 10: E4 (329.63 -> 338 = $0152)
	0x3F, // 11: F4 (349.23 -> 319 = $013F)
	0x1D, // 12: G4 (392.00 -> 284 = $011C)
	0xFD, // 13: A4 (440.00 -> 253 = $00FD)
	0xE1, // 14: B4 (493.88 -> 225 = $00E1)
	0xD5, // 15: C5 (523.25 -> 213 = $00D5)
	0xBE, // 16: D5 (587.33 -> 190 = $00BE)
	0xA9, // 17: E5 (659.25 -> 169 = $00A9)
	0x9F, // 18: F5 (698.46 -> 159 = $009F)
	0x8E, // 19: G5 (783.99 -> 142 = $008E)
	0x7E, // 20: A5 (880.00 -> 126 = $007E)
}

var NotePeriodHi = []byte{
	0x00, // 0: rest
	0x03, // 1: C3
	0x02, // 2: D3
	0x02, // 3: E3
	0x02, // 4: F3
	0x02, // 5: G3
	0x01, // 6: A3
	0x01, // 7: B3
	0x01, // 8: C4
	0x01, // 9: D4
	0x01, // 10: E4
	0x01, // 11: F4
	0x01, // 12: G4
	0x00, // 13: A4
	0x00, // 14: B4
	0x00, // 15: C5
	0x00, // 16: D5
	0x00, // 17: E5
	0x00, // 18: F5
	0x00, // 19: G5
	0x00, // 20: A5
}

func init() {
	// Fix exact low bytes for C3..B3 so tuning is spot-on.
	periods := []uint16{
		0,
		854, 761, 678, 640, 570, 507, 452, // C3..B3
		427, 380, 338, 319, 284, 253, 225, // C4..B4
		213, 190, 169, 159, 142, 126, // C5..A5
	}
	for i, p := range periods {
		NotePeriodLo[i] = byte(p & 0xFF)
		NotePeriodHi[i] = byte((p >> 8) & 0x07)
	}
}

const (
	N_R  = 0
	N_C3 = 1
	N_D3 = 2
	N_E3 = 3
	N_F3 = 4
	N_G3 = 5
	N_A3 = 6
	N_B3 = 7
	N_C4 = 8
	N_D4 = 9
	N_E4 = 10
	N_F4 = 11
	N_G4 = 12
	N_A4 = 13
	N_B4 = 14
	N_C5 = 15
	N_D5 = 16
	N_E5 = 17
	N_F5 = 18
	N_G5 = 19
	N_A5 = 20
)

// Upbeat 32-step Billy Bear adventure melody (Pulse 1) & bouncy bassline (Triangle).
// Each step lasts 8 frames (~7.5 steps/sec -> jaunty 112 BPM eighth notes!).
var MainMelody = [32]byte{
	N_C5, N_R, N_E5, N_G5, N_A5, N_G5, N_E5, N_R,
	N_F5, N_R, N_D5, N_B4, N_C5, N_R, N_G4, N_R,
	N_A4, N_C5, N_E5, N_R, N_G5, N_E5, N_D5, N_C5,
	N_D5, N_E5, N_F5, N_D5, N_E5, N_R, N_C5, N_R,
}

var MainHarmony = [32]byte{
	N_E4, N_R, N_G4, N_C5, N_C5, N_C5, N_G4, N_R,
	N_A4, N_R, N_G4, N_G4, N_E4, N_R, N_E4, N_R,
	N_F4, N_A4, N_C5, N_R, N_C5, N_G4, N_G4, N_E4,
	N_G4, N_G4, N_B4, N_G4, N_G4, N_R, N_E4, N_R,
}

var MainBass = [32]byte{
	N_C3, N_G3, N_C3, N_G3, N_A3, N_E3, N_A3, N_E3,
	N_F3, N_C3, N_G3, N_D3, N_C3, N_G3, N_C3, N_G3,
	N_F3, N_C3, N_F3, N_C3, N_C3, N_G3, N_A3, N_E3,
	N_D3, N_A3, N_G3, N_D3, N_C3, N_G3, N_C3, N_R,
}
