package rom

// NES hardware registers
const (
	PPUCTRL   uint16 = 0x2000
	PPUMASK   uint16 = 0x2001
	PPUSTATUS uint16 = 0x2002
	OAMADDR   uint16 = 0x2003
	OAMDATA   uint16 = 0x2004
	PPUSCROLL uint16 = 0x2005
	PPUADDR   uint16 = 0x2006
	PPUDATA   uint16 = 0x2007

	SQ1_VOL   uint16 = 0x4000
	SQ1_SWEEP uint16 = 0x4001
	SQ1_LO    uint16 = 0x4002
	SQ1_HI    uint16 = 0x4003
	SQ2_VOL   uint16 = 0x4004
	SQ2_SWEEP uint16 = 0x4005
	SQ2_LO    uint16 = 0x4006
	SQ2_HI    uint16 = 0x4007
	TRI_LIN   uint16 = 0x4008
	TRI_LO    uint16 = 0x400A
	TRI_HI    uint16 = 0x400B
	NOISE_VOL uint16 = 0x400C
	NOISE_LO  uint16 = 0x400E
	NOISE_HI  uint16 = 0x400F
	OAMDMA    uint16 = 0x4014
	APU_STAT  uint16 = 0x4015
	JOY1      uint16 = 0x4016
	APU_FC    uint16 = 0x4017
)

// Controller button bits (standard NES shift order: A,B,Sel,Start,Up,Down,Left,Right)
const (
	BTN_A      byte = 0x80
	BTN_B      byte = 0x40
	BTN_SELECT byte = 0x20
	BTN_START  byte = 0x10
	BTN_UP     byte = 0x08
	BTN_DOWN   byte = 0x04
	BTN_LEFT   byte = 0x02
	BTN_RIGHT  byte = 0x01
)

// Game states
const (
	STATE_TITLE      byte = 0
	STATE_PLAY       byte = 1
	STATE_PAUSE      byte = 2
	STATE_STAGECLEAR byte = 3
	STATE_GAMEOVER   byte = 4
	STATE_VICTORY    byte = 5
)

// SFX IDs
const (
	SFX_NONE   byte = 0
	SFX_JUMP   byte = 1
	SFX_BOUNCE byte = 2
	SFX_PAN    byte = 3
	SFX_PICKUP byte = 4
	SFX_HURT   byte = 5
	SFX_CLEAR  byte = 6
)

// Zero Page addresses
const (
	zpPtr0Lo    byte = 0x00
	zpPtr0Hi    byte = 0x01
	zpPtr1Lo    byte = 0x02
	zpPtr1Hi    byte = 0x03
	zpTmp0      byte = 0x04
	zpTmp1      byte = 0x05
	zpTmp2      byte = 0x06
	zpTmp3      byte = 0x07
	zpTmp4      byte = 0x08
	zpTmp5      byte = 0x09

	zpNMIReady  byte = 0x10
	zpFrameLo   byte = 0x11
	zpFrameHi   byte = 0x12
	zpState     byte = 0x13
	zpStateTmr  byte = 0x14
	zpStageIdx  byte = 0x15
	zpStageIcy  byte = 0x16
	zpPadCur    byte = 0x17
	zpPadPrev   byte = 0x18
	zpPadNew    byte = 0x19
	zpCamXLo    byte = 0x1A
	zpCamXHi    byte = 0x1B
	zpStreamCol byte = 0x1C
	zpVramState byte = 0x1D // 0=idle, 1=blit col L, 2=blit col R, 3=blit attr
	zpVramLo    byte = 0x1E
	zpVramHi    byte = 0x1F

	// Billy Bear player state
	zpPXLo      byte = 0x20
	zpPXHi      byte = 0x21
	zpPY        byte = 0x22
	zpPVX       byte = 0x23 // signed 1/16 px/frame (-32..+32)
	zpPXSub     byte = 0x24
	zpPYSub     byte = 0x25
	zpPVY       byte = 0x26 // signed 1/16 px/frame (-64..+64)
	zpGrounded  byte = 0x27
	zpFacing    byte = 0x28 // 0=right, 1=left
	zpBelly     byte = 0x29 // 1=belly-bounce active
	zpPanTmr    byte = 0x2A // >0 frying pan swing active
	zpInvuln    byte = 0x2B // >0 invulnerable frames
	zpHP        byte = 0x2C // 1..3
	zpIdleTmr   byte = 0x2D // counts up when standing still (>=90 -> upside-down map!)
	zpAnimFrm   byte = 0x2E
	zpScoreD0   byte = 0x2F // hundreds
	zpScoreD1   byte = 0x30 // tens
	zpScoreD2   byte = 0x31 // ones
	zpHatY      byte = 0x32
	zpSparkTmr  byte = 0x33
	zpSparkX    byte = 0x34
	zpSparkY    byte = 0x35
	zpStagePtrL byte = 0x36
	zpStagePtrH byte = 0x37

	// Audio
	zpMusStep   byte = 0x40
	zpMusTick   byte = 0x41
	zpSfxID     byte = 0x42
	zpSfxTmr    byte = 0x43
	zpOamIdx    byte = 0x48

	// Projectiles (2 slots)
	zpProjAct0  byte = 0x4A // 0=off, 1=enemy, 2=deflected by Billy
	zpProjAct1  byte = 0x4B
	zpProjXLo0  byte = 0x4C
	zpProjXLo1  byte = 0x4D
	zpProjXHi0  byte = 0x4E
	zpProjXHi1  byte = 0x4F
	zpProjY0    byte = 0x50
	zpProjY1    byte = 0x51
	zpProjVX0   byte = 0x52
	zpProjVX1   byte = 0x53
)

// RAM page buffers
const (
	ramOAM      uint16 = 0x0200
	ramColL     uint16 = 0x0300 // 30 bytes
	ramColR     uint16 = 0x0320 // 30 bytes
	ramAttrCol  uint16 = 0x0340 // 8 bytes
	ramAttrAddr uint16 = 0x0348 // 2 bytes (lo, hi)

	// Entity arrays (6 enemies, 6 pickups)
	ramEnType   uint16 = 0x0400
	ramEnXLo    uint16 = 0x0406
	ramEnXHi    uint16 = 0x040C
	ramEnY      uint16 = 0x0412
	ramEnVX     uint16 = 0x0418
	ramEnHP     uint16 = 0x041E
	ramEnTmr    uint16 = 0x0424
	ramEnBaseY  uint16 = 0x042A

	ramPkType   uint16 = 0x0440
	ramPkXLo    uint16 = 0x0446
	ramPkXHi    uint16 = 0x044C
	ramPkY      uint16 = 0x0452
)

// BuildPRG assembles the complete 32 KB PRG-ROM ($8000-$FFFF) for Billy Bear.
func BuildPRG() ([]byte, error) {
	a := NewAsm(0x8000)

	emitResetAndNMI(a)
	emitMainLoop(a)
	emitScreens(a)
	emitStageLoader(a)
	emitColumnStreamer(a)
	emitGameplay(a)
	emitSpritesAndHUD(a)
	emitAudio(a)
	emitDataTables(a)

	// Pad to NES hardware vectors at $FFFA
	a.Org(0xFFFA, 0xFF)
	a.WordLabel("nmi_handler")
	a.WordLabel("reset_handler")
	a.WordLabel("irq_handler")

	prg, err := a.Resolve()
	if err != nil {
		return nil, err
	}
	return prg, nil
}

func emitResetAndNMI(a *Asm) {
	// =========================================================================
	// RESET HANDLER
	// =========================================================================
	a.Label("reset_handler")
	a.SEI()
	a.CLD()
	a.LDAImm(0x40)
	a.STAAbs(APU_FC) // disable APU frame IRQ
	a.LDXImm(0xFF)
	a.TXS()
	a.INX() // X = 0
	a.STXAbs(PPUCTRL)
	a.STXAbs(PPUMASK)
	a.STXAbs(0x4010) // disable DMC IRQs

	// Wait for first VBlank
	a.LDAAbs(PPUSTATUS)
	a.Label("vb1")
	a.BITAbs(PPUSTATUS)
	a.BPL("vb1")

	// Clear RAM $0000-$07FF (set OAM $0200-$02FF to $FE offscreen)
	a.LDAImm(0x00)
	a.LDXImm(0x00)
	a.Label("clr_ram")
	a.STAAbsX(0x0000)
	a.STAAbsX(0x0100)
	a.STAAbsX(0x0300)
	a.STAAbsX(0x0400)
	a.STAAbsX(0x0500)
	a.STAAbsX(0x0600)
	a.STAAbsX(0x0700)
	a.LDAImm(0xFE)
	a.STAAbsX(ramOAM)
	a.LDAImm(0x00)
	a.INX()
	a.BNE("clr_ram")

	// Wait for second VBlank
	a.Label("vb2")
	a.BITAbs(PPUSTATUS)
	a.BPL("vb2")

	// Enable APU channels (Pulse1, Pulse2, Triangle, Noise)
	a.LDAImm(0x0F)
	a.STAAbs(APU_STAT)
	a.LDAImm(0x08)
	a.STAAbs(SQ1_SWEEP)
	a.STAAbs(SQ2_SWEEP)

	// Load Title Screen
	a.JSR("load_title_screen")

	// Turn on NMI + rendering
	a.LDAImm(0x88) // NMI on, BG=$0000, Spr=$1000, NT0=$2000
	a.STAAbs(PPUCTRL)
	a.LDAImm(0x1E) // Show BG + Sprites, show leftmost 8px
	a.STAAbs(PPUMASK)

	a.JMP("main_loop")

	// =========================================================================
	// IRQ HANDLER (unused)
	// =========================================================================
	a.Label("irq_handler")
	a.RTI()

	// =========================================================================
	// NMI HANDLER (60 Hz VBlank)
	// =========================================================================
	a.Label("nmi_handler")
	a.PHA()
	a.TXA()
	a.PHA()
	a.TYA()
	a.PHA()

	// OAM DMA from $0200
	a.LDAImm(0x00)
	a.STAAbs(OAMADDR)
	a.LDAImm(0x02)
	a.STAAbs(OAMDMA)

	// Check if there is a VRAM column or attribute strip to blit
	a.LDAZP(zpVramState)
	a.BNE("nmi_has_vram")
	a.JMP("nmi_scroll")
	a.Label("nmi_has_vram")

	a.CMPImm(1)
	a.BEQ("nmi_blit_col_l")
	a.CMPImm(2)
	a.BEQ("nmi_blit_col_r")
	// State 3: blit 8 attribute bytes
	a.LDAImm(0x88) // +1 increment
	a.STAAbs(PPUCTRL)
	a.LDXImm(0)
	a.LDAAbs(ramAttrAddr)
	a.STAZP(zpTmp0)
	a.LDAAbs(ramAttrAddr + 1)
	a.STAZP(zpTmp1)
	a.Label("nmi_attr_lp")
	a.LDAAbs(PPUSTATUS)
	a.LDAZP(zpTmp1)
	a.STAAbs(PPUADDR)
	a.LDAZP(zpTmp0)
	a.STAAbs(PPUADDR)
	a.LDAAbsX(ramAttrCol)
	a.STAAbs(PPUDATA)
	a.CLC()
	a.LDAZP(zpTmp0)
	a.ADCImm(8)
	a.STAZP(zpTmp0)
	a.INX()
	a.CPXImm(8)
	a.BNE("nmi_attr_lp")
	a.LDAImm(0)
	a.STAZP(zpVramState)
	a.JMP("nmi_scroll")

	a.Label("nmi_blit_col_l")
	a.LDAImm(0x8C) // +32 vertical increment!
	a.STAAbs(PPUCTRL)
	a.LDAAbs(PPUSTATUS)
	a.LDAZP(zpVramHi)
	a.STAAbs(PPUADDR)
	a.LDAZP(zpVramLo)
	a.STAAbs(PPUADDR)
	a.LDXImm(0)
	a.Label("nmi_cl_lp")
	a.LDAAbsX(ramColL)
	a.STAAbs(PPUDATA)
	a.INX()
	a.CPXImm(30)
	a.BNE("nmi_cl_lp")
	a.LDAImm(2) // next NMI blits right half of this metatile column
	a.STAZP(zpVramState)
	a.JMP("nmi_scroll")

	a.Label("nmi_blit_col_r")
	a.LDAImm(0x8C) // +32 vertical increment!
	a.STAAbs(PPUCTRL)
	a.LDAAbs(PPUSTATUS)
	a.LDAZP(zpVramHi)
	a.STAAbs(PPUADDR)
	a.LDAZP(zpVramLo)
	a.CLC()
	a.ADCImm(1)
	a.STAAbs(PPUADDR)
	a.LDXImm(0)
	a.Label("nmi_cr_lp")
	a.LDAAbsX(ramColR)
	a.STAAbs(PPUDATA)
	a.INX()
	a.CPXImm(30)
	a.BNE("nmi_cr_lp")
	// Check if attribute update is pending (streamCol was even -> odd? we set ramAttrAddr+1 != 0)
	a.LDAAbs(ramAttrAddr + 1)
	a.BEQ("nmi_cr_done")
	a.LDAImm(3)
	a.STAZP(zpVramState)
	a.JMP("nmi_scroll")
	a.Label("nmi_cr_done")
	a.LDAImm(0)
	a.STAZP(zpVramState)

	// Set PPU scroll & control
	a.Label("nmi_scroll")
	a.LDAAbs(PPUSTATUS)
	a.LDAZP(zpCamXLo)
	a.STAAbs(PPUSCROLL)
	a.LDAImm(0x00)
	a.STAAbs(PPUSCROLL)
	a.LDAZP(zpCamXHi)
	a.ANDImm(0x01)
	a.ORAImm(0x88) // NMI on, BG=$0000, Spr=$1000, +1 inc
	a.STAAbs(PPUCTRL)

	// Update music & SFX at 60 Hz
	a.JSR("update_audio")

	// Signal main loop
	a.LDAImm(0x00)
	a.STAZP(zpNMIReady)

	a.PLA()
	a.TAY()
	a.PLA()
	a.TAX()
	a.PLA()
	a.RTI()
}

func emitMainLoop(a *Asm) {
	a.Label("main_loop")
	// Wait for NMI
	a.LDAImm(0x01)
	a.STAZP(zpNMIReady)
	a.Label("wait_nmi")
	a.LDAZP(zpNMIReady)
	a.BNE("wait_nmi")

	// Increment frame counter
	a.INCZP(zpFrameLo)
	a.BNE("no_fhi")
	a.INCZP(zpFrameHi)
	a.Label("no_fhi")

	// Read controller 1
	a.JSR("read_joy1")

	// Dispatch by game_state
	a.LDAZP(zpState)
	a.CMPImm(STATE_TITLE)
	a.BNE("chk_play")
	a.JSR("tick_title")
	a.JMP("main_loop")

	a.Label("chk_play")
	a.CMPImm(STATE_PLAY)
	a.BNE("chk_pause")
	a.JSR("tick_play")
	a.JMP("main_loop")

	a.Label("chk_pause")
	a.CMPImm(STATE_PAUSE)
	a.BNE("chk_clear")
	// Unpause on Start
	a.LDAZP(zpPadNew)
	a.ANDImm(BTN_START)
	a.BEQ("pause_done")
	a.LDAImm(STATE_PLAY)
	a.STAZP(zpState)
	a.Label("pause_done")
	a.JMP("main_loop")

	a.Label("chk_clear")
	a.CMPImm(STATE_STAGECLEAR)
	a.BNE("chk_over")
	a.JSR("tick_stage_clear")
	a.JMP("main_loop")

	a.Label("chk_over")
	a.CMPImm(STATE_GAMEOVER)
	a.BNE("chk_victory")
	a.JSR("tick_gameover")
	a.JMP("main_loop")

	a.Label("chk_victory")
	a.JSR("tick_victory")
	a.JMP("main_loop")

	// =========================================================================
	// READ JOYPAD 1
	// =========================================================================
	a.Label("read_joy1")
	a.LDAZP(zpPadCur)
	a.STAZP(zpPadPrev)
	a.LDAImm(0x01)
	a.STAAbs(JOY1)
	a.STAZP(zpPadCur) // ring counter bit
	a.LSRZP(zpPadCur) // nope, use classic ring counter:
	a.LDAImm(0x00)
	a.STAAbs(JOY1)
	a.LDXImm(8)
	a.Label("joy_lp")
	a.LDAAbs(JOY1)
	a.LSRA()
	a.ROLZP(zpPadCur)
	a.DEX()
	a.BNE("joy_lp")
	// pad_new = pad_cur & ~pad_prev
	a.LDAZP(zpPadPrev)
	a.EORImm(0xFF)
	a.ANDZP(zpPadCur)
	a.STAZP(zpPadNew)
	a.RTS()
}

func emitScreens(a *Asm) {
	// Helper: disable rendering safely
	a.Label("ppu_off")
	a.LDAImm(0x00)
	a.STAAbs(PPUCTRL)
	a.STAAbs(PPUMASK)
	a.RTS()

	// Helper: enable rendering cleanly
	a.Label("ppu_on")
	a.LDAAbs(PPUSTATUS)
	a.LDAZP(zpCamXLo)
	a.STAAbs(PPUSCROLL)
	a.LDAImm(0x00)
	a.STAAbs(PPUSCROLL)
	a.LDAZP(zpCamXHi)
	a.ANDImm(0x01)
	a.ORAImm(0x88)
	a.STAAbs(PPUCTRL)
	a.LDAImm(0x1E)
	a.STAAbs(PPUMASK)
	a.RTS()

	// Helper: clear all 64 OAM sprites (set Y = $FE)
	a.Label("clear_oam")
	a.LDAImm(0xFE)
	a.LDXImm(0x00)
	a.Label("coam_lp")
	a.STAAbsX(ramOAM)
	a.INX()
	a.INX()
	a.INX()
	a.INX()
	a.BNE("coam_lp")
	a.LDAImm(0x00)
	a.STAZP(zpOamIdx)
	a.RTS()

	// Helper: clear Nametable 0 ($2000-$23FF) with tile $00 & attr $00
	a.Label("clear_nt0")
	a.LDAAbs(PPUSTATUS)
	a.LDAImm(0x20)
	a.STAAbs(PPUADDR)
	a.LDAImm(0x00)
	a.STAAbs(PPUADDR)
	a.LDYImm(4)
	a.LDXImm(0)
	a.Label("cnt0_lp")
	a.STAAbs(PPUDATA)
	a.INX()
	a.BNE("cnt0_lp")
	a.DEY()
	a.BNE("cnt0_lp")
	a.RTS()

	// Helper: write null-terminated ASCII string at (zpPtr0Lo/Hi) to PPU address in (zpTmp1=hi, zpTmp0=lo)
	a.Label("ppu_puts")
	a.LDAAbs(PPUSTATUS)
	a.LDAZP(zpTmp1)
	a.STAAbs(PPUADDR)
	a.LDAZP(zpTmp0)
	a.STAAbs(PPUADDR)
	a.LDYImm(0)
	a.Label("puts_lp")
	a.LDAIndY(zpPtr0Lo)
	a.BEQ("puts_done")
	a.STAAbs(PPUDATA)
	a.INY()
	a.BNE("puts_lp")
	a.Label("puts_done")
	a.RTS()

	// Helper: load 32-byte palette from (zpPtr0Lo/Hi) into $3F00
	a.Label("load_palette")
	a.LDAAbs(PPUSTATUS)
	a.LDAImm(0x3F)
	a.STAAbs(PPUADDR)
	a.LDAImm(0x00)
	a.STAAbs(PPUADDR)
	a.LDYImm(0)
	a.Label("lpal_lp")
	a.LDAIndY(zpPtr0Lo)
	a.STAAbs(PPUDATA)
	a.INY()
	a.CPYImm(32)
	a.BNE("lpal_lp")
	a.RTS()

	// =========================================================================
	// LOAD TITLE SCREEN
	// =========================================================================
	a.Label("load_title_screen")
	a.JSR("ppu_off")
	a.LDAImm(0)
	a.STAZP(zpCamXLo)
	a.STAZP(zpCamXHi)
	a.STAZP(zpVramState)
	a.LDAImm(STATE_TITLE)
	a.STAZP(zpState)

	// Load title palette
	a.LDALo("pal_title")
	a.STAZP(zpPtr0Lo)
	a.LDAHi("pal_title")
	a.STAZP(zpPtr0Hi)
	a.JSR("load_palette")

	a.JSR("clear_nt0")
	a.JSR("clear_oam")

	// Draw decorative forest floor along bottom 3 rows of Title Screen (rows 26-29)
	a.LDAAbs(PPUSTATUS)
	a.LDAImm(0x23)
	a.STAAbs(PPUADDR)
	a.LDAImm(0x40) // row 26 ($2000 + 26*32 = $2340)
	a.STAAbs(PPUADDR)
	a.LDXImm(32)
	a.LDAImm(0x01) // grass top
	a.Label("t_grs")
	a.STAAbs(PPUDATA)
	a.DEX()
	a.BNE("t_grs")
	a.LDXImm(64)
	a.LDAImm(0x02) // earth fill
	a.Label("t_drt")
	a.STAAbs(PPUDATA)
	a.DEX()
	a.BNE("t_drt")

	// Draw decorative banner bars (row 5 & row 9)
	a.LDAAbs(PPUSTATUS)
	a.LDAImm(0x20)
	a.STAAbs(PPUADDR)
	a.LDAImm(0xA4) // row 5, col 4
	a.STAAbs(PPUADDR)
	a.LDXImm(24)
	a.LDAImm(0x0E)
	a.Label("t_bar1")
	a.STAAbs(PPUDATA)
	a.DEX()
	a.BNE("t_bar1")

	a.LDAAbs(PPUSTATUS)
	a.LDAImm(0x21)
	a.STAAbs(PPUADDR)
	a.LDAImm(0x24) // row 9, col 4
	a.STAAbs(PPUADDR)
	a.LDXImm(24)
	a.LDAImm(0x0E)
	a.Label("t_bar2")
	a.STAAbs(PPUDATA)
	a.DEX()
	a.BNE("t_bar2")

	// Draw clouds on Title Screen
	a.LDAAbs(PPUSTATUS)
	a.LDAImm(0x20)
	a.STAAbs(PPUADDR)
	a.LDAImm(0x63) // row 3, col 3
	a.STAAbs(PPUADDR)
	a.LDAImm(0x07)
	a.STAAbs(PPUDATA)
	a.LDAImm(0x08)
	a.STAAbs(PPUDATA)

	a.LDAAbs(PPUSTATUS)
	a.LDAImm(0x20)
	a.STAAbs(PPUADDR)
	a.LDAImm(0x7A) // row 3, col 26
	a.STAAbs(PPUADDR)
	a.LDAImm(0x07)
	a.STAAbs(PPUDATA)
	a.LDAImm(0x08)
	a.STAAbs(PPUDATA)

	// Draw title strings
	putStr := func(row, col int, label string) {
		addr := uint16(0x2000 + row*32 + col)
		a.LDALo(label)
		a.STAZP(zpPtr0Lo)
		a.LDAHi(label)
		a.STAZP(zpPtr0Hi)
		a.LDAImm(byte(addr & 0xFF))
		a.STAZP(zpTmp0)
		a.LDAImm(byte(addr >> 8))
		a.STAZP(zpTmp1)
		a.JSR("ppu_puts")
	}

	putStr(7, 11, "str_title")     // "BILLY BEAR"
	putStr(11, 5, "str_subtitle")  // "UNDERPREPARED EXPLORER"
	putStr(13, 6, "str_quest")     // "THE GOLDEN HONEYCOMB"
	putStr(17, 10, "str_press")    // "PRESS START!"
	putStr(20, 5, "str_ctrl1")     // "A:JUMP  DOWN+A:BOUNCE"
	putStr(22, 6, "str_ctrl2")     // "B:CAST-IRON FRY PAN"

	// Set attribute table for Title Screen so grass is green (Pal 0), banner/text golden (Pal 2), clouds white (Pal 3)
	a.LDAAbs(PPUSTATUS)
	a.LDAImm(0x23)
	a.STAAbs(PPUADDR)
	a.LDAImm(0xC0)
	a.STAAbs(PPUADDR)
	// Rows 0..3 (attr 0..7): clouds Pal 3 ($FF)
	a.LDAImm(0xFF)
	a.LDXImm(8)
	a.Label("ta_0")
	a.STAAbs(PPUDATA)
	a.DEX()
	a.BNE("ta_0")
	// Rows 4..11 (attr 8..23): golden title Pal 2 ($AA)
	a.LDAImm(0xAA)
	a.LDXImm(16)
	a.Label("ta_1")
	a.STAAbs(PPUDATA)
	a.DEX()
	a.BNE("ta_1")
	// Rows 12..23 (attr 24..47): crisp white text Pal 3 ($FF)
	a.LDAImm(0xFF)
	a.LDXImm(24)
	a.Label("ta_2")
	a.STAAbs(PPUDATA)
	a.DEX()
	a.BNE("ta_2")
	// Rows 24..29 (attr 48..63): forest green Pal 0 ($00)
	a.LDAImm(0x00)
	a.LDXImm(16)
	a.Label("ta_3")
	a.STAAbs(PPUDATA)
	a.DEX()
	a.BNE("ta_3")

	a.JSR("ppu_on")
	a.RTS()

	// =========================================================================
	// TICK TITLE SCREEN (animate Billy Bear + Giant Golden Honeycomb + Sterling!)
	// =========================================================================
	a.Label("tick_title")
	a.JSR("clear_oam")

	// Draw Billy Bear standing proudly on the title grass (X=96, Y=192, alternating map idle!)
	a.LDAZP(zpFrameLo)
	a.ANDImm(0x40)
	a.BEQ("tt_idle")
	a.LDAImm(0x14) // holding upside-down map!
	a.JMP("tt_draw_b")
	a.Label("tt_idle")
	a.LDAImm(0x00) // normal idle
	a.Label("tt_draw_b")
	a.STAZP(zpTmp0) // tile base
	a.LDAImm(96)
	a.STAZP(zpTmp1) // X
	a.LDAImm(192)
	a.STAZP(zpTmp2) // Y
	a.LDAImm(0x00)  // Pal 0, right
	a.STAZP(zpTmp3)
	a.JSR("draw_meta_2x2")

	// Draw floating Golden Honeycomb above Billy (X=120, Y=120 + bob)
	a.LDAImm(0x28)
	a.STAZP(zpTmp0)
	a.LDAImm(120)
	a.STAZP(zpTmp1)
	a.LDAZP(zpFrameLo)
	a.LSRA()
	a.LSRA()
	a.LSRA()
	a.ANDImm(0x03)
	a.CLC()
	a.ADCImm(110)
	a.STAZP(zpTmp2)
	a.LDAImm(0x01) // Pal 1 (gold)
	a.STAZP(zpTmp3)
	a.JSR("draw_meta_2x2")

	// Draw Sterling Fox glaring from the right (X=148, Y=192, flipped left)
	a.LDAImm(0x48)
	a.STAZP(zpTmp0)
	a.LDAImm(148)
	a.STAZP(zpTmp1)
	a.LDAImm(192)
	a.STAZP(zpTmp2)
	a.LDAImm(0x43) // H-flip + Pal 3
	a.STAZP(zpTmp3)
	a.JSR("draw_meta_2x2")

	// Start game on Start or A button!
	a.LDAZP(zpPadNew)
	a.ANDImm(BTN_START | BTN_A)
	a.BEQ("tt_ret")
	a.LDAImm(0)
	a.STAZP(zpStageIdx)
	a.STAZP(zpScoreD0)
	a.STAZP(zpScoreD1)
	a.STAZP(zpScoreD2)
	a.LDAImm(3)
	a.STAZP(zpHP)
	a.LDAImm(SFX_PICKUP)
	a.JSR("play_sfx")
	a.JSR("load_current_stage")
	a.Label("tt_ret")
	a.RTS()

	// =========================================================================
	// STAGE CLEAR / GAME OVER / VICTORY SCREENS
	// =========================================================================
	a.Label("enter_stage_clear")
	a.JSR("ppu_off")
	a.LDAImm(0)
	a.STAZP(zpCamXLo)
	a.STAZP(zpCamXHi)
	a.STAZP(zpVramState)
	a.JSR("clear_nt0")
	a.JSR("clear_oam")
	a.LDALo("pal_title")
	a.STAZP(zpPtr0Lo)
	a.LDAHi("pal_title")
	a.STAZP(zpPtr0Hi)
	a.JSR("load_palette")
	putStr(11, 10, "str_stage_clr") // "STAGE CLEAR!"
	putStr(14, 7, "str_next_msg")   // "ONWARD BILLY BEAR!"
	a.LDAImm(STATE_STAGECLEAR)
	a.STAZP(zpState)
	a.LDAImm(110)
	a.STAZP(zpStateTmr)
	a.LDAImm(SFX_CLEAR)
	a.JSR("play_sfx")
	a.JSR("ppu_on")
	a.RTS()

	a.Label("tick_stage_clear")
	a.JSR("clear_oam")
	// Happy jumping Billy Bear!
	a.LDAImm(0x0C)
	a.STAZP(zpTmp0)
	a.LDAImm(120)
	a.STAZP(zpTmp1)
	a.LDAImm(148)
	a.STAZP(zpTmp2)
	a.LDAImm(0x00)
	a.STAZP(zpTmp3)
	a.JSR("draw_meta_2x2")
	a.DECZP(zpStateTmr)
	a.BEQ("sc_next")
	a.LDAZP(zpPadNew)
	a.ANDImm(BTN_START | BTN_A)
	a.BEQ("sc_ret")
	a.Label("sc_next")
	a.INCZP(zpStageIdx)
	a.LDAZP(zpStageIdx)
	a.CMPImm(NumStages)
	a.BCS("sc_win")
	a.JSR("load_current_stage")
	a.RTS()
	a.Label("sc_win")
	a.JSR("enter_victory")
	a.Label("sc_ret")
	a.RTS()

	a.Label("enter_gameover")
	a.JSR("ppu_off")
	a.LDAImm(0)
	a.STAZP(zpCamXLo)
	a.STAZP(zpCamXHi)
	a.STAZP(zpVramState)
	a.JSR("clear_nt0")
	a.JSR("clear_oam")
	a.LDALo("pal_title")
	a.STAZP(zpPtr0Lo)
	a.LDAHi("pal_title")
	a.STAZP(zpPtr0Hi)
	a.JSR("load_palette")
	putStr(11, 11, "str_gameover") // "GAME OVER"
	putStr(14, 6, "str_tryagain")  // "FORGOT YOUR SNACKS!"
	putStr(18, 9, "str_press")     // "PRESS START!"
	a.LDAImm(STATE_GAMEOVER)
	a.STAZP(zpState)
	a.JSR("ppu_on")
	a.RTS()

	a.Label("tick_gameover")
	a.LDAZP(zpPadNew)
	a.ANDImm(BTN_START | BTN_A)
	a.BEQ("go_ret")
	a.JSR("load_title_screen")
	a.Label("go_ret")
	a.RTS()

	a.Label("enter_victory")
	a.JSR("ppu_off")
	a.LDAImm(0)
	a.STAZP(zpCamXLo)
	a.STAZP(zpCamXHi)
	a.STAZP(zpVramState)
	a.JSR("clear_nt0")
	a.JSR("clear_oam")
	a.LDALo("pal_title")
	a.STAZP(zpPtr0Lo)
	a.LDAHi("pal_title")
	a.STAZP(zpPtr0Hi)
	a.JSR("load_palette")
	putStr(8, 7, "str_vic1")   // "GOLDEN HONEYCOMB!"
	putStr(11, 5, "str_vic2")  // "BILLY BEAR WINS THE DAY"
	putStr(13, 5, "str_vic3")  // "STERLING FOX IS STUNNED"
	putStr(21, 9, "str_press") // "PRESS START!"
	a.LDAImm(STATE_VICTORY)
	a.STAZP(zpState)
	a.LDAImm(SFX_CLEAR)
	a.JSR("play_sfx")
	a.JSR("ppu_on")
	a.RTS()

	a.Label("tick_victory")
	a.JSR("clear_oam")
	// Billy holding up the Giant Golden Honeycomb!
	a.LDAImm(0x0C)
	a.STAZP(zpTmp0)
	a.LDAImm(120)
	a.STAZP(zpTmp1)
	a.LDAImm(138)
	a.STAZP(zpTmp2)
	a.LDAImm(0x00)
	a.STAZP(zpTmp3)
	a.JSR("draw_meta_2x2")

	a.LDAImm(0x28)
	a.STAZP(zpTmp0)
	a.LDAImm(120)
	a.STAZP(zpTmp1)
	a.LDAImm(118)
	a.STAZP(zpTmp2)
	a.LDAImm(0x01)
	a.STAZP(zpTmp3)
	a.JSR("draw_meta_2x2")

	a.LDAZP(zpPadNew)
	a.ANDImm(BTN_START | BTN_A)
	a.BEQ("vic_ret")
	a.JSR("load_title_screen")
	a.Label("vic_ret")
	a.RTS()
}

func emitStageLoader(a *Asm) {
	// =========================================================================
	// LOAD CURRENT STAGE (zpStageIdx = 0..3)
	// =========================================================================
	a.Label("load_current_stage")
	a.JSR("ppu_off")

	// Set stage pointer (zpStagePtrL/H)
	a.LDXZP(zpStageIdx)
	a.LDAAbsXL("stage_data_lo")
	a.STAZP(zpStagePtrL)
	a.LDAAbsXL("stage_data_hi")
	a.STAZP(zpStagePtrH)
	a.LDAAbsXL("stage_icy_tbl")
	a.STAZP(zpStageIcy)

	// Load stage palette
	a.LDAAbsXL("stage_pal_lo")
	a.STAZP(zpPtr0Lo)
	a.LDAAbsXL("stage_pal_hi")
	a.STAZP(zpPtr0Hi)
	a.JSR("load_palette")

	// Reset camera & streaming state
	a.LDAImm(0)
	a.STAZP(zpCamXLo)
	a.STAZP(zpCamXHi)
	a.STAZP(zpVramState)
	a.LDAImm(32)
	a.STAZP(zpStreamCol)

	// Reset Billy Bear spawn position (X=32, Y=192)
	a.LDAImm(32)
	a.STAZP(zpPXLo)
	a.LDAImm(0)
	a.STAZP(zpPXHi)
	a.LDAImm(192)
	a.STAZP(zpPY)
	a.LDAImm(0)
	a.STAZP(zpPVX)
	a.STAZP(zpPVY)
	a.STAZP(zpPXSub)
	a.STAZP(zpPYSub)
	a.STAZP(zpFacing)
	a.STAZP(zpBelly)
	a.STAZP(zpPanTmr)
	a.STAZP(zpInvuln)
	a.STAZP(zpIdleTmr)
	a.STAZP(zpSparkTmr)
	a.STAZP(zpProjAct0)
	a.STAZP(zpProjAct1)
	a.LDAImm(1)
	a.STAZP(zpGrounded)

	// Draw first 32 metatile columns (cols 0..15 -> NT0 $2000, cols 16..31 -> NT1 $2400)
	a.LDAImm(0)
	a.STAZP(zpTmp5) // col index 0..31
	a.Label("ls_col_lp")
	a.LDAZP(zpTmp5)
	a.JSR("build_col_buffers")

	// Blit ramColL to PPU (vertical +32 mode)
	a.LDAImm(0x04) // +32 inc, NMI off
	a.STAAbs(PPUCTRL)
	a.LDAAbs(PPUSTATUS)
	a.LDAZP(zpVramHi)
	a.STAAbs(PPUADDR)
	a.LDAZP(zpVramLo)
	a.STAAbs(PPUADDR)
	a.LDXImm(0)
	a.Label("ls_bl_l")
	a.LDAAbsX(ramColL)
	a.STAAbs(PPUDATA)
	a.INX()
	a.CPXImm(30)
	a.BNE("ls_bl_l")

	// Blit ramColR to PPU
	a.LDAAbs(PPUSTATUS)
	a.LDAZP(zpVramHi)
	a.STAAbs(PPUADDR)
	a.LDAZP(zpVramLo)
	a.CLC()
	a.ADCImm(1)
	a.STAAbs(PPUADDR)
	a.LDXImm(0)
	a.Label("ls_bl_r")
	a.LDAAbsX(ramColR)
	a.STAAbs(PPUDATA)
	a.INX()
	a.CPXImm(30)
	a.BNE("ls_bl_r")

	// If odd column, blit 8 attribute bytes too!
	a.LDAAbs(ramAttrAddr + 1)
	a.BEQ("ls_next_col")
	a.LDAImm(0x00) // +1 inc
	a.STAAbs(PPUCTRL)
	a.LDXImm(0)
	a.LDAAbs(ramAttrAddr)
	a.STAZP(zpTmp0)
	a.LDAAbs(ramAttrAddr + 1)
	a.STAZP(zpTmp1)
	a.Label("ls_bl_a")
	a.LDAAbs(PPUSTATUS)
	a.LDAZP(zpTmp1)
	a.STAAbs(PPUADDR)
	a.LDAZP(zpTmp0)
	a.STAAbs(PPUADDR)
	a.LDAAbsX(ramAttrCol)
	a.STAAbs(PPUDATA)
	a.CLC()
	a.LDAZP(zpTmp0)
	a.ADCImm(8)
	a.STAZP(zpTmp0)
	a.INX()
	a.CPXImm(8)
	a.BNE("ls_bl_a")

	a.Label("ls_next_col")
	a.INCZP(zpTmp5)
	a.LDAZP(zpTmp5)
	a.CMPImm(32)
	a.BNE("ls_col_lp")

	// Spawn stage enemies & pickups
	a.JSR("spawn_stage_entities")

	a.LDAImm(STATE_PLAY)
	a.STAZP(zpState)
	a.JSR("clear_oam")
	a.JSR("ppu_on")
	a.RTS()
}

func emitColumnStreamer(a *Asm) {
	// =========================================================================
	// BUILD COLUMN BUFFERS FOR METATILE COLUMN IN A (0..63)
	// Fills ramColL[0..29], ramColR[0..29], zpVramLo/Hi, and if A is odd, ramAttrCol[0..7]
	// =========================================================================
	a.Label("build_col_buffers")
	a.STAZP(zpTmp4) // save col (0..63)

	// Compute PPU nametable address for col:
	// Bit 4 (col & 16) picks NT0 ($20) vs NT1 ($24)
	a.ANDImm(0x10)
	a.BEQ("bcb_nt0")
	a.LDAImm(0x24)
	a.JMP("bcb_nt_set")
	a.Label("bcb_nt0")
	a.LDAImm(0x20)
	a.Label("bcb_nt_set")
	a.STAZP(zpVramHi)
	a.LDAZP(zpTmp4)
	a.ANDImm(0x0F)
	a.ASLA() // tile col 0..30 (even)
	a.STAZP(zpVramLo)

	// Compute pointer to column data: zpPtr0 = zpStagePtr + col*15
	a.LDXZP(zpTmp4)
	a.CLC()
	a.LDAZP(zpStagePtrL)
	a.ADCAbsXL("col15_lo")
	a.STAZP(zpPtr0Lo)
	a.LDAZP(zpStagePtrH)
	a.ADCAbsXL("col15_hi")
	a.STAZP(zpPtr0Hi)

	// Expand 15 metatiles into 30 left + 30 right BG tiles
	a.LDYImm(0) // metatile row 0..14
	a.LDXImm(0) // tile row 0..28 (step 2)
	a.Label("bcb_lp")
	a.LDAIndY(zpPtr0Lo) // metatile ID
	a.STAZP(zpTmp0)
	a.PHA()
	// Look up TL, TR, BL, BR tiles
	a.TYA()
	a.PHA()
	a.LDYZP(zpTmp0)
	a.LDAAbsYL("mt_tl")
	a.STAAbsX(ramColL)
	a.LDAAbsYL("mt_tr")
	a.STAAbsX(ramColR)
	a.INX()
	a.LDAAbsYL("mt_bl")
	a.STAAbsX(ramColL)
	a.LDAAbsYL("mt_br")
	a.STAAbsX(ramColR)
	a.INX()
	a.PLA()
	a.TAY()
	a.PLA()
	a.INY()
	a.CPYImm(15)
	a.BNE("bcb_lp")

	// If col is odd, compute 8 attribute bytes for the 32px strip (col-1, col)!
	a.LDAZP(zpTmp4)
	a.ANDImm(0x01)
	a.BNE("bcb_attr")
	a.LDAImm(0)
	a.STAAbs(ramAttrAddr + 1)
	a.RTS()

	a.Label("bcb_attr")
	// Attribute base address: NT0=$23C0, NT1=$27C0 + ((col & 15) >> 1)
	a.LDAZP(zpVramHi)
	a.CLC()
	a.ADCImm(0x03) // $20->$23, $24->$27
	a.STAAbs(ramAttrAddr + 1)
	a.LDAZP(zpTmp4)
	a.ANDImm(0x0F)
	a.LSRA()
	a.CLC()
	a.ADCImm(0xC0)
	a.STAAbs(ramAttrAddr)

	// zpPtr1 = col-1 data, zpPtr0 = col data (already set)
	a.LDXZP(zpTmp4)
	a.DEX()
	a.CLC()
	a.LDAZP(zpStagePtrL)
	a.ADCAbsXL("col15_lo")
	a.STAZP(zpPtr1Lo)
	a.LDAZP(zpStagePtrH)
	a.ADCAbsXL("col15_hi")
	a.STAZP(zpPtr1Hi)

	// For attrRow = 0..7 (metatile rows 2*r and 2*r+1):
	// attr byte = (TL) | (TR << 2) | (BL << 4) | (BR << 6)
	a.LDXImm(0) // attrRow 0..7
	a.LDYImm(0) // mtRow 0,2,4..14
	a.Label("bcb_at_lp")
	// TL = pal(col-1, mtRow)
	a.LDAIndY(zpPtr1Lo)
	a.STAZP(zpTmp0)
	a.TYA()
	a.PHA()
	a.LDYZP(zpTmp0)
	a.LDAAbsYL("mt_pal")
	a.STAZP(zpTmp2) // accum
	a.PLA()
	a.TAY()

	// TR = pal(col, mtRow) << 2
	a.LDAIndY(zpPtr0Lo)
	a.STAZP(zpTmp0)
	a.TYA()
	a.PHA()
	a.LDYZP(zpTmp0)
	a.LDAAbsYL("mt_pal")
	a.ASLA()
	a.ASLA()
	a.ORAZP(zpTmp2)
	a.STAZP(zpTmp2)
	a.PLA()
	a.TAY()

	a.INY()
	a.CPYImm(15)
	a.BCS("bcb_at_store") // last attr row only has row 14 (top half)

	// BL = pal(col-1, mtRow+1) << 4
	a.LDAIndY(zpPtr1Lo)
	a.STAZP(zpTmp0)
	a.TYA()
	a.PHA()
	a.LDYZP(zpTmp0)
	a.LDAAbsYL("mt_pal")
	a.ASLA()
	a.ASLA()
	a.ASLA()
	a.ASLA()
	a.ORAZP(zpTmp2)
	a.STAZP(zpTmp2)
	a.PLA()
	a.TAY()

	// BR = pal(col, mtRow+1) << 6
	a.LDAIndY(zpPtr0Lo)
	a.STAZP(zpTmp0)
	a.TYA()
	a.PHA()
	a.LDYZP(zpTmp0)
	a.LDAAbsYL("mt_pal")
	a.ASLA()
	a.ASLA()
	a.ASLA()
	a.ASLA()
	a.ASLA()
	a.ASLA()
	a.ORAZP(zpTmp2)
	a.STAZP(zpTmp2)
	a.PLA()
	a.TAY()

	a.INY()
	a.Label("bcb_at_store")
	a.LDAZP(zpTmp2)
	a.STAAbsX(ramAttrCol)
	a.INX()
	a.CPXImm(8)
	a.BNE("bcb_at_lp")
	a.RTS()
}
