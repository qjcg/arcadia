package rom

import "fmt"

// Zero-page variable layout ($00-$7F)
const (
	zpNMIReady    = 0x00 // set to 1 by NMI
	zpFrameLo     = 0x01 // frame counter
	zpFrameHi     = 0x02
	zpPad1        = 0x03 // Controller 1 held bits (A,B,Sel,Start,Up,Down,Left,Right -> bit7..bit0)
	zpPad1Prev    = 0x04
	zpPad1New     = 0x05 // newly pressed this frame
	zpPad2        = 0x06 // Controller 2 held bits (Q/E & mobile CAM CCW/CW)
	zpGameState   = 0x07 // 0=Title, 1=Playing, 2=Victory
	zpViewIdx     = 0x08 // 0..15 current camera angle
	zpViewDirty   = 0x09 // 1 = full viewport upload in NMI
	zpCamDelay    = 0x0A // throttle continuous camera orbit
	zpStreamFlags = 0x0B // bit0=stream column, bit1=stream row

	// 2D Hardware Scroll state
	zpCamX    = 0x0C // 0..248 viewport left pixel in 512px world
	zpCamY    = 0x0D // 0..136 viewport top pixel in 384px world
	zpLeftCol = 0x0E // 0..31 currently streamed (zpCamX >> 3)
	zpTopRow  = 0x0F // 0..17 currently streamed (zpCamY >> 3)

	// Billy Bear 3D state (8.8 fixed-point X and Z for silky-smooth subpixel movement!)
	zpBillyXLo   = 0x10
	zpBillyX     = 0x11 // 0..255 (128 = 0.0)
	zpBillyZLo   = 0x12
	zpBillyZ     = 0x13 // 0..255 (128 = 0.0)
	zpBillyY     = 0x14 // 0..127 (elevation in game units)
	zpBillyGndY  = 0x15 // terrain height under Billy
	zpBillyVY    = 0x16 // signed vertical velocity
	zpBillyAir   = 0x17 // 1 if airborne
	zpBillyBelly = 0x18 // 1 if belly-bouncing in midair
	zpBillyFace  = 0x19 // 0 = right, 1 = left (OAM H-flip)
	zpBillyWalk  = 0x1A // walk anim counter
	zpBillyIdle  = 0x1B // idle counter
	zpBillyPan   = 0x1C // frying-pan swing timer
	zpBillyHurt  = 0x1D // hurt/invuln timer
	zpBillyScale = 0x1E // 0..7 current sprite scale for $5120
	zpBillyHP    = 0x1F // 1..3 hearts
	zpHoneyCount = 0x20 // 0..7 collected
	zpHoneyMask  = 0x21 // bitmask of collected honeycombs (bits 0..6)
	zpStreamColW = 0x22 // world col (0..63) to stream in NMI
	zpStreamRowW = 0x23 // world row (0..47) to stream in NMI

	// Sterling Fox 3D state
	zpFoxX     = 0x24
	zpFoxZ     = 0x25
	zpFoxY     = 0x26
	zpFoxWay   = 0x27 // 0..3 current patrol waypoint
	zpFoxStun  = 0x28 // >0 = bonked/dizzy timer
	zpFoxScale = 0x29 // 0..7 current sprite scale for $5121
	zpFoxFace  = 0x2A
	zpStreamNT = 0x2B // target ntCol (0..31) or ntRow (0..29)

	// 3 Forest Critters (3 bytes each)
	zpCritX    = 0x2C // $2C,$2D,$2E
	zpCritZ    = 0x2F // $2F,$30,$31
	zpCritStun = 0x32 // $32,$33,$34
	zpCritDir  = 0x35 // $35,$36,$37

	// Target camera & streaming scratch
	zpTargetCamX = 0x38
	zpTargetCamY = 0x39
	zpStreamRowN = 0x3A // target ntRow for row stream
	zpSnapCam    = 0x3B // 1 = snap camera to Billy immediately (on view change/start)

	// 3D Projection & math scratch
	zpProjX     = 0x40
	zpProjY     = 0x41
	zpProjZ     = 0x42
	zpWorldXLo  = 0x43
	zpWorldXHi  = 0x44
	zpWorldYLo  = 0x45
	zpWorldYHi  = 0x46
	zpScrX      = 0x47
	zpScrY      = 0x48
	zpOnScreen  = 0x49
	zpProjDepth = 0x4A
	zpProjScale = 0x4B
	zpDX        = 0x4C
	zpDZ        = 0x4D
	zpDY        = 0x4E
	zpRX        = 0x4F
	zpRZ        = 0x50
	zpCY        = 0x51
	zpMulA      = 0x52
	zpMulB      = 0x53
	zpMulSign   = 0x54

	// Pointers & loop temps
	zpPtrLo    = 0x55
	zpPtrHi    = 0x56
	zpPtr2Lo   = 0x57
	zpPtr2Hi   = 0x58
	zpOAMIdx   = 0x59 // current OAM byte offset ($00..$FC)
	zpTmp0     = 0x5A
	zpTmp1     = 0x5B
	zpTmp2     = 0x5C
	zpTmp3     = 0x5D
	zpTmp4     = 0x5E
	zpTmp5     = 0x5F
	zpLoopIdx  = 0x60 // preserved across project3D
	zpPoseBase = 0x61 // preserved across emitOAMChecked

	// Audio & subpixel movement scratch
	zpMusicTimer = 0x62
	zpMusicStep  = 0x63
	zpSFXTimer   = 0x64
	zpSFXType    = 0x65 // 1=jump, 2=pan, 3=honey, 4=hurt, 5=bonk, 6=cam
	zpMoveDXLo   = 0x66
	zpMoveDXHi   = 0x67
	zpMoveDZLo   = 0x68
	zpMoveDZHi   = 0x69
	zpNewXLo     = 0x6A
	zpNewX       = 0x6B
	zpNewZLo     = 0x6C
	zpNewZ       = 0x6D
)

// Controller bit masks (standard NES shift order: A,B,Sel,Start,Up,Down,Left,Right)
const (
	btnA      = 0x80
	btnB      = 0x40
	btnSelect = 0x20
	btnStart  = 0x10
	btnUp     = 0x08
	btnDown   = 0x04
	btnLeft   = 0x02
	btnRight  = 0x01
)

// buildEngine assembles the 16KB 6502 MMC5 game engine ($C000-$FFFF).
func buildEngine() ([]byte, error) {
	a := NewAsm(0xC000)

	// =========================================================================
	// BANK $9E ($C000-$DFFF): Math, 3D Projection, Gameplay, Sprites, Audio
	// =========================================================================

	// --- mulS7: signed(zpMulA) * signed(zpMulB) >> 7 -> A (signed) ---
	a.Label("mulS7")
	a.LDAZP(zpMulA)
	a.EORZP(zpMulB)
	a.STAZP(zpMulSign)
	a.LDAZP(zpMulA)
	a.BPL("mulS7_a_pos")
	a.EORImm(0xFF)
	a.CLC()
	a.ADCImm(1)
	a.Label("mulS7_a_pos")
	a.STAAbs(0x5205)
	a.LDAZP(zpMulB)
	a.BPL("mulS7_b_pos")
	a.EORImm(0xFF)
	a.CLC()
	a.ADCImm(1)
	a.Label("mulS7_b_pos")
	a.STAAbs(0x5206)
	a.LDAAbs(0x5205)
	a.ASLA()
	a.LDAAbs(0x5206)
	a.ROLA()
	a.BITZP(zpMulSign)
	a.BPL("mulS7_done")
	a.EORImm(0xFF)
	a.CLC()
	a.ADCImm(1)
	a.Label("mulS7_done")
	a.RTS()

	// --- mulSU6_16: signed(zpMulA) * unsigned(zpMulB) >> 6 -> signed 16-bit (zpTmp0=lo, zpTmp1=hi) ---
	a.Label("mulSU6_16")
	a.LDAZP(zpMulA)
	a.STAZP(zpMulSign)
	a.BPL("msu16_pos")
	a.EORImm(0xFF)
	a.CLC()
	a.ADCImm(1)
	a.Label("msu16_pos")
	a.STAAbs(0x5205)
	a.LDAZP(zpMulB)
	a.STAAbs(0x5206)
	a.LDAImm(0)
	a.STAZP(zpTmp1)
	a.LDAAbs(0x5205)
	a.STAZP(zpTmp2)
	a.LDAAbs(0x5206)
	a.STAZP(zpTmp0)
	// Shift 24-bit (zpTmp2, zpTmp0, zpTmp1) left 2 -> (zpTmp0, zpTmp1) = prod >> 6
	a.ASLZP(zpTmp2); a.ROLZP(zpTmp0); a.ROLZP(zpTmp1)
	a.ASLZP(zpTmp2); a.ROLZP(zpTmp0); a.ROLZP(zpTmp1)
	a.BITZP(zpMulSign)
	a.BPL("msu16_done")
	// 16-bit two's complement negate (zpTmp0, zpTmp1)
	a.LDAZP(zpTmp0)
	a.EORImm(0xFF)
	a.CLC()
	a.ADCImm(1)
	a.STAZP(zpTmp0)
	a.LDAZP(zpTmp1)
	a.EORImm(0xFF)
	a.ADCImm(0)
	a.STAZP(zpTmp1)
	a.Label("msu16_done")
	a.RTS()

	// --- sampleHeight: given X=gameX, Y=gameZ -> A=heightmap value (0=water, >0=land) ---
	a.Label("sampleHeight")
	a.TYA()
	a.LSRA(); a.LSRA()
	a.STAZP(zpTmp0)
	a.LSRA(); a.LSRA()
	a.CLC()
	a.ADCImm(0xA0)
	a.STAZP(zpPtrHi)
	a.LDAZP(zpTmp0)
	a.ANDImm(0x03)
	a.ASLA(); a.ASLA(); a.ASLA(); a.ASLA(); a.ASLA(); a.ASLA()
	a.STAZP(zpTmp1)
	a.TXA()
	a.LSRA(); a.LSRA()
	a.ORAZP(zpTmp1)
	a.STAZP(zpPtrLo)
	a.LDYImm(0)
	a.LDAIndY(zpPtrLo)
	a.RTS()

	// --- project3D: projects (zpProjX, zpProjY, zpProjZ) -> 16-bit (zpWorldX, zpWorldY), (zpScrX, zpScrY, zpOnScreen), zpProjDepth, zpProjScale ---
	a.Label("project3D")
	a.LDAZP(zpProjX); a.SEC(); a.SBCImm(128); a.STAZP(zpDX)
	a.LDAZP(zpProjZ); a.SEC(); a.SBCImm(128); a.STAZP(zpDZ)
	a.LDAZP(zpProjY); a.SEC(); a.SBCImm(16); a.STAZP(zpDY)

	a.LDXZP(zpViewIdx)
	a.LDAAbsX(AddrCosTable); a.STAZP(zpTmp3) // cosT
	a.LDAAbsX(AddrSinTable); a.STAZP(zpTmp4) // sinT

	// rx = mulS7(dx, cosT) - mulS7(dz, sinT)
	a.LDAZP(zpDX); a.STAZP(zpMulA)
	a.LDAZP(zpTmp3); a.STAZP(zpMulB)
	a.JSR("mulS7")
	a.STAZP(zpTmp5)
	a.LDAZP(zpDZ); a.STAZP(zpMulA)
	a.LDAZP(zpTmp4); a.STAZP(zpMulB)
	a.JSR("mulS7")
	a.STAZP(zpTmp0)
	a.LDAZP(zpTmp5); a.SEC(); a.SBCZP(zpTmp0); a.STAZP(zpRX)

	// rz = mulS7(dx, sinT) + mulS7(dz, cosT)
	a.LDAZP(zpDX); a.STAZP(zpMulA)
	a.LDAZP(zpTmp4); a.STAZP(zpMulB)
	a.JSR("mulS7")
	a.STAZP(zpTmp5)
	a.LDAZP(zpDZ); a.STAZP(zpMulA)
	a.LDAZP(zpTmp3); a.STAZP(zpMulB)
	a.JSR("mulS7")
	a.CLC(); a.ADCZP(zpTmp5); a.STAZP(zpRZ)

	// depthByte = 145 - (mulS7(rz, 74) + mulS7(dy, 35))
	a.LDAZP(zpRZ); a.STAZP(zpMulA)
	a.LDAImm(74); a.STAZP(zpMulB)
	a.JSR("mulS7")
	a.STAZP(zpTmp5)
	a.LDAZP(zpDY); a.STAZP(zpMulA)
	a.LDAImm(35); a.STAZP(zpMulB)
	a.JSR("mulS7")
	a.CLC(); a.ADCZP(zpTmp5); a.STAZP(zpTmp0)
	a.LDAImm(145); a.SEC(); a.SBCZP(zpTmp0)
	a.CMPImm(68)
	a.BCS("proj_d_ok")
	a.LDAImm(68)
	a.Label("proj_d_ok")
	a.STAZP(zpProjDepth)

	// Lookup scale & invDepth
	a.TAX()
	a.LDAAbsX(AddrScaleTable); a.STAZP(zpProjScale)
	a.LDAAbsX(AddrInvDepthTable); a.STAZP(zpTmp4) // invDepth

	// worldX = 256 + mulSU6_16(rx, invDepth)
	a.LDAZP(zpRX); a.STAZP(zpMulA)
	a.LDAZP(zpTmp4); a.STAZP(zpMulB)
	a.JSR("mulSU6_16")
	a.LDAZP(zpTmp0); a.STAZP(zpWorldXLo)
	a.LDAZP(zpTmp1); a.CLC(); a.ADCImm(1); a.STAZP(zpWorldXHi)

	// cy = mulS7(dy, 116) - mulS7(rz, 54)
	a.LDAZP(zpDY); a.STAZP(zpMulA)
	a.LDAImm(116); a.STAZP(zpMulB)
	a.JSR("mulS7")
	a.STAZP(zpTmp5)
	a.LDAZP(zpRZ); a.STAZP(zpMulA)
	a.LDAImm(54); a.STAZP(zpMulB)
	a.JSR("mulS7")
	a.STAZP(zpTmp0)
	a.LDAZP(zpTmp5); a.SEC(); a.SBCZP(zpTmp0); a.STAZP(zpCY)

	// worldY = 192 - mulSU6_16(cy, invDepth)
	a.LDAZP(zpCY); a.STAZP(zpMulA)
	a.LDAZP(zpTmp4); a.STAZP(zpMulB)
	a.JSR("mulSU6_16")
	a.LDAImm(192); a.SEC(); a.SBCZP(zpTmp0); a.STAZP(zpWorldYLo)
	a.LDAImm(0); a.SBCZP(zpTmp1); a.STAZP(zpWorldYHi)

	// Convert worldX, worldY -> viewport scrX, scrY and zpOnScreen
	a.LDAImm(1); a.STAZP(zpOnScreen)
	a.LDAZP(zpWorldXLo); a.SEC(); a.SBCZP(zpCamX); a.STAZP(zpScrX)
	a.LDAZP(zpWorldXHi); a.SBCImm(0)
	a.BEQ("proj_x_ok")
	a.LDAImm(0); a.STAZP(zpOnScreen)
	a.Label("proj_x_ok")

	a.LDAZP(zpWorldYLo); a.SEC(); a.SBCZP(zpCamY); a.STAZP(zpScrY)
	a.LDAZP(zpWorldYHi); a.SBCImm(0)
	a.BEQ("proj_y_ok")
	a.LDAImm(0); a.STAZP(zpOnScreen)
	a.Label("proj_y_ok")
	a.RTS()

	// --- emitOAMRaw: emits one 8x16 OAM sprite WITHOUT depth check (used for HUD & Banners) ---
	// Inputs: zpTmp0=X, zpTmp1=Y, zpTmp2=tileID, zpTmp3=attr
	a.Label("emitOAMRaw")
	a.LDXZP(zpOAMIdx)
	a.CPXImm(0xFC)
	a.BCC("eraw_ok")
	a.RTS()
	a.Label("eraw_ok")
	a.LDAZP(zpTmp1); a.STAAbsX(0x0200)
	a.LDAZP(zpTmp2); a.STAAbsX(0x0201)
	a.LDAZP(zpTmp3); a.STAAbsX(0x0202)
	a.LDAZP(zpTmp0); a.STAAbsX(0x0203)
	a.TXA(); a.CLC(); a.ADCImm(4); a.STAZP(zpOAMIdx)
	a.RTS()

	// --- emitOAMChecked: emits one 8x16 OAM sprite IF inside playfield & not occluded by 3D terrain! ---
	// Inputs: zpTmp0=scrX, zpTmp1=scrY, zpTmp2=tileID, zpTmp3=attr, zpProjDepth=objDepth
	a.Label("emitOAMChecked")
	a.LDXZP(zpOAMIdx)
	a.CPXImm(0xFC)
	a.BCC("emit_space_ok")
	a.RTS()
	a.Label("emit_space_ok")
	// Check horizontal left-8px mask and vertical playfield bounds [16..228]
	a.LDAZP(zpTmp0)
	a.CMPImm(8)
	a.BCC("emit_early_ret")
	a.CMPImm(248)
	a.BCS("emit_early_ret")
	a.LDAZP(zpTmp1)
	a.CMPImm(16)
	a.BCC("emit_early_ret")
	a.CMPImm(228)
	a.BCC("emit_bounds_ok")
	a.Label("emit_early_ret")
	a.RTS()
	a.Label("emit_bounds_ok")

	// Sample 64x24 depth buffer at (camX + scrX + 4, camY + scrY + 8)
	// worldX = camX + scrX + 4 -> col8 = worldX >> 3 (0..63)
	a.LDAZP(zpCamX)
	a.CLC()
	a.ADCZP(zpTmp0)
	a.STAZP(zpTmp4)
	a.LDAImm(0)
	a.ROLA()
	a.STAZP(zpTmp5)
	a.LDAZP(zpTmp4)
	a.CLC()
	a.ADCImm(4)
	a.STAZP(zpTmp4)
	a.BCC("emit_wx_nc")
	a.INCZP(zpTmp5)
	a.Label("emit_wx_nc")
	// Shift 16-bit (zpTmp4, zpTmp5) right 3
	a.LSRZP(zpTmp5); a.RORZP(zpTmp4)
	a.LSRZP(zpTmp5); a.RORZP(zpTmp4)
	a.LSRZP(zpTmp5); a.RORZP(zpTmp4)
	a.LDAZP(zpTmp4)
	a.ANDImm(0x3F)
	a.STAZP(zpTmp4) // col8 (0..63)

	// worldY = camY + scrY + 8 -> row16 = worldY >> 4 (0..23)
	a.LDAZP(zpCamY)
	a.CLC()
	a.ADCZP(zpTmp1)
	a.STAZP(zpTmp5)
	a.LDAImm(0)
	a.ROLA()
	a.STAZP(zpPtrHi)
	a.LDAZP(zpTmp5)
	a.CLC()
	a.ADCImm(8)
	a.STAZP(zpTmp5)
	a.BCC("emit_wy_nc")
	a.INCZP(zpPtrHi)
	a.Label("emit_wy_nc")
	a.LSRZP(zpPtrHi); a.RORZP(zpTmp5)
	a.LSRZP(zpPtrHi); a.RORZP(zpTmp5)
	a.LSRZP(zpPtrHi); a.RORZP(zpTmp5)
	a.LSRZP(zpPtrHi); a.RORZP(zpTmp5)
	a.LDAZP(zpTmp5)
	a.CMPImm(24)
	a.BCC("emit_r16_ok")
	a.LDAImm(23)
	a.Label("emit_r16_ok")
	// offset = row16 * 64 + col8 inside $9800-$9DFF
	a.TAX()
	a.LDAAbsX(AddrWorldRowLo)
	a.ORAZP(zpTmp4)
	a.STAZP(zpPtrLo)
	a.LDAAbsX(AddrWorldRowHi)
	a.CLC()
	a.ADCImm(0x98)
	a.STAZP(zpPtrHi)

	a.LDYImm(0)
	a.LDAIndY(zpPtrLo) // bgDepth
	a.CLC()
	a.ADCImm(16) // slope tolerance
	a.BCS("emit_visible") // overflow -> sky/far -> always visible
	a.CMPZP(zpProjDepth)
	a.BCC("emit_skip") // bgDepth + 16 < objDepth -> OCCLUDED!

	a.Label("emit_visible")
	a.LDXZP(zpOAMIdx)
	a.LDAZP(zpTmp1); a.STAAbsX(0x0200)
	a.LDAZP(zpTmp2); a.STAAbsX(0x0201)
	a.LDAZP(zpTmp3); a.STAAbsX(0x0202)
	a.LDAZP(zpTmp0); a.STAAbsX(0x0203)
	a.TXA(); a.CLC(); a.ADCImm(4); a.STAZP(zpOAMIdx)
	a.Label("emit_skip")
	a.RTS()

	// --- updateCameraFollow: computes target (camX, camY) centered on Billy & pans smoothly ---
	a.Label("updateCameraFollow")
	a.LDAZP(zpBillyX); a.STAZP(zpProjX)
	a.LDAZP(zpBillyGndY); a.STAZP(zpProjY) // track ground elevation so jumping doesn't jerk camera!
	a.LDAZP(zpBillyZ); a.STAZP(zpProjZ)
	a.JSR("project3D")

	// targetCamX = clamp(worldX - 128, 0, 248)
	a.LDAZP(zpWorldXLo); a.SEC(); a.SBCImm(128); a.STAZP(zpTmp0)
	a.LDAZP(zpWorldXHi); a.SBCImm(0)
	a.BPL("ucf_x_nonneg")
	a.LDAImm(0); a.JMP("ucf_x_set")
	a.Label("ucf_x_nonneg")
	a.BEQ("ucf_x_chkmax")
	a.LDAImm(248); a.JMP("ucf_x_set")
	a.Label("ucf_x_chkmax")
	a.LDAZP(zpTmp0)
	a.CMPImm(248)
	a.BCC("ucf_x_set")
	a.LDAImm(248)
	a.Label("ucf_x_set")
	a.STAZP(zpTargetCamX)

	// targetCamY = clamp(worldY - 128, 0, 136)
	a.LDAZP(zpWorldYLo); a.SEC(); a.SBCImm(128); a.STAZP(zpTmp0)
	a.LDAZP(zpWorldYHi); a.SBCImm(0)
	a.BPL("ucf_y_nonneg")
	a.LDAImm(0); a.JMP("ucf_y_set")
	a.Label("ucf_y_nonneg")
	a.BEQ("ucf_y_chkmax")
	a.LDAImm(136); a.JMP("ucf_y_set")
	a.Label("ucf_y_chkmax")
	a.LDAZP(zpTmp0)
	a.CMPImm(136)
	a.BCC("ucf_y_set")
	a.LDAImm(136)
	a.Label("ucf_y_set")
	a.STAZP(zpTargetCamY)

	// If zpSnapCam != 0 (camera rotated or game started), snap immediately!
	a.LDAZP(zpSnapCam)
	a.BEQ("ucf_smooth")
	a.LDAImm(0); a.STAZP(zpSnapCam)
	a.LDAZP(zpTargetCamX); a.STAZP(zpCamX)
	a.LDAZP(zpTargetCamY); a.STAZP(zpCamY)
	a.RTS()

	// Smoothly pan camX toward targetCamX by up to 2 px/frame
	a.Label("ucf_smooth")
	a.LDXImm(2)
	a.Label("ucf_pan_x")
	a.LDAZP(zpCamX)
	a.CMPZP(zpTargetCamX)
	a.BEQ("ucf_pan_x_done")
	a.BCC("ucf_x_inc")
	a.DECZP(zpCamX)
	a.JMP("ucf_x_next")
	a.Label("ucf_x_inc")
	a.INCZP(zpCamX)
	a.Label("ucf_x_next")
	a.DEX()
	a.BNE("ucf_pan_x")
	a.Label("ucf_pan_x_done")

	// Smoothly pan camY toward targetCamY by up to 2 px/frame
	a.LDXImm(2)
	a.Label("ucf_pan_y")
	a.LDAZP(zpCamY)
	a.CMPZP(zpTargetCamY)
	a.BEQ("ucf_pan_y_done")
	a.BCC("ucf_y_inc")
	a.DECZP(zpCamY)
	a.JMP("ucf_y_next")
	a.Label("ucf_y_inc")
	a.INCZP(zpCamY)
	a.Label("ucf_y_next")
	a.DEX()
	a.BNE("ucf_pan_y")
	a.Label("ucf_pan_y_done")

	// Check if leftCol = camX >> 3 changed -> schedule 1-column VBlank stream!
	a.LDAZP(zpCamX)
	a.LSRA(); a.LSRA(); a.LSRA()
	a.CMPZP(zpLeftCol)
	a.BEQ("ucf_chk_row")
	a.BCC("ucf_col_dec")
	// Incremented: newLeftCol = old + 1 -> write worldCol = newLeftCol + 32 into ntCol = newLeftCol & 31
	a.INCZP(zpLeftCol)
	a.LDAZP(zpLeftCol)
	a.ANDImm(0x1F)
	a.STAZP(zpStreamNT)
	a.LDAZP(zpLeftCol)
	a.CLC(); a.ADCImm(32)
	a.STAZP(zpStreamColW)
	a.LDAZP(zpStreamFlags); a.ORAImm(0x01); a.STAZP(zpStreamFlags)
	a.JMP("ucf_chk_row")
	a.Label("ucf_col_dec")
	// Decremented: write worldCol = oldLeftCol into ntCol = oldLeftCol & 31, then dec leftCol
	a.LDAZP(zpLeftCol)
	a.STAZP(zpStreamColW)
	a.ANDImm(0x1F)
	a.STAZP(zpStreamNT)
	a.DECZP(zpLeftCol)
	a.LDAZP(zpStreamFlags); a.ORAImm(0x01); a.STAZP(zpStreamFlags)

	// Check if topRow = camY >> 3 changed -> schedule 1-row VBlank stream!
	a.Label("ucf_chk_row")
	a.LDAZP(zpCamY)
	a.LSRA(); a.LSRA(); a.LSRA()
	a.CMPZP(zpTopRow)
	a.BEQ("ucf_done")
	a.BCC("ucf_row_dec")
	// Incremented: newTopRow = old + 1 -> write worldRow = newTopRow + 30 into ntRow = newTopRow
	a.INCZP(zpTopRow)
	a.LDAZP(zpTopRow)
	a.STAZP(zpStreamRowN)
	a.CLC(); a.ADCImm(30)
	a.STAZP(zpStreamRowW)
	a.LDAZP(zpStreamFlags); a.ORAImm(0x02); a.STAZP(zpStreamFlags)
	a.RTS()
	a.Label("ucf_row_dec")
	// Decremented: write worldRow = oldTopRow into ntRow = oldTopRow, then dec topRow
	a.LDAZP(zpTopRow)
	a.STAZP(zpStreamRowN)
	a.STAZP(zpStreamRowW)
	a.DECZP(zpTopRow)
	a.LDAZP(zpStreamFlags); a.ORAImm(0x02); a.STAZP(zpStreamFlags)
	a.Label("ucf_done")
	a.RTS()

	// --- startGame: resets Billy, 7 Honeycombs, Fox, Critters ---
	a.Label("startGame")
	a.LDAImm(1); a.STAZP(zpGameState)
	// Billy spawns in bright sunny South Meadow (0.04, 0.34) -> (132, 162), right near first Honeycomb & South Bridge!
	a.LDAImm(0); a.STAZP(zpBillyXLo); a.STAZP(zpBillyZLo)
	a.LDAImm(132); a.STAZP(zpBillyX)
	a.LDAImm(162); a.STAZP(zpBillyZ)
	a.LDXZP(zpBillyX); a.LDYZP(zpBillyZ)
	a.JSR("sampleHeight")
	a.STAZP(zpBillyY); a.STAZP(zpBillyGndY)
	a.LDAImm(0)
	a.STAZP(zpBillyVY); a.STAZP(zpBillyAir); a.STAZP(zpBillyBelly)
	a.STAZP(zpBillyFace); a.STAZP(zpBillyWalk); a.STAZP(zpBillyIdle)
	a.STAZP(zpBillyPan); a.STAZP(zpBillyHurt)
	a.STAZP(zpHoneyCount); a.STAZP(zpHoneyMask)
	a.STAZP(zpViewIdx); a.STAZP(zpStreamFlags)
	a.LDAImm(3); a.STAZP(zpBillyHP)

	// Reset Sterling Fox
	a.LDAAbs(AddrFoxWayX); a.STAZP(zpFoxX)
	a.LDAAbs(AddrFoxWayZ); a.STAZP(zpFoxZ)
	a.LDXZP(zpFoxX); a.LDYZP(zpFoxZ)
	a.JSR("sampleHeight"); a.STAZP(zpFoxY)
	a.LDAImm(1); a.STAZP(zpFoxWay)
	a.LDAImm(0); a.STAZP(zpFoxStun); a.STAZP(zpFoxFace)

	// Reset 3 Forest Critters
	a.LDXImm(0)
	a.Label("sg_crit")
	a.LDAAbsX(AddrCritInitX); a.STAZPX(zpCritX)
	a.LDAAbsX(AddrCritInitZ); a.STAZPX(zpCritZ)
	a.LDAImm(0); a.STAZPX(zpCritStun)
	a.LDAImm(1); a.STAZPX(zpCritDir)
	a.INX(); a.CPXImm(3); a.BNE("sg_crit")

	// Snap camera to center on Billy and upload full viewport
	a.LDAImm(1); a.STAZP(zpSnapCam); a.STAZP(zpViewDirty)
	a.JSR("updateCameraFollow")
	a.RTS()

	// --- addSigned8To16(A=signed8, zpTmp0=lo, zpTmp1=hi) helper inline via macro ---
	addMove := func(loZP, hiZP byte, sub bool) {
		if !sub {
			a.STAZP(zpTmp5)
			a.CLC()
			a.ADCZP(loZP)
			a.STAZP(loZP)
			a.LDAZP(zpTmp5)
			a.BMI("am_neg_" + fmt.Sprintf("%d", a.PC()))
			lblDone := fmt.Sprintf("am_done_%d", a.PC())
			a.LDAZP(hiZP)
			a.ADCImm(0)
			a.STAZP(hiZP)
			a.JMP(lblDone)
			a.Label("am_neg_" + fmt.Sprintf("%d", a.PC()-10))
		}
		_ = sub
	}
	_ = addMove

	// --- addS8ToMoveDX: adds signed A to 16-bit (zpMoveDXLo, zpMoveDXHi) ---
	a.Label("addS8ToDX")
	a.STAZP(zpTmp5)
	a.CLC()
	a.ADCZP(zpMoveDXLo)
	a.STAZP(zpMoveDXLo)
	a.LDAZP(zpTmp5)
	a.BPL("adx_pos")
	a.LDAZP(zpMoveDXHi)
	a.ADCImm(0xFF)
	a.STAZP(zpMoveDXHi)
	a.RTS()
	a.Label("adx_pos")
	a.LDAZP(zpMoveDXHi)
	a.ADCImm(0x00)
	a.STAZP(zpMoveDXHi)
	a.RTS()

	// --- addS8ToMoveDZ: adds signed A to 16-bit (zpMoveDZLo, zpMoveDZHi) ---
	a.Label("addS8ToDZ")
	a.STAZP(zpTmp5)
	a.CLC()
	a.ADCZP(zpMoveDZLo)
	a.STAZP(zpMoveDZLo)
	a.LDAZP(zpTmp5)
	a.BPL("adz_pos")
	a.LDAZP(zpMoveDZHi)
	a.ADCImm(0xFF)
	a.STAZP(zpMoveDZHi)
	a.RTS()
	a.Label("adz_pos")
	a.LDAZP(zpMoveDZHi)
	a.ADCImm(0x00)
	a.STAZP(zpMoveDZHi)
	a.RTS()

	// --- updatePlaying: camera rotation, smooth subpixel 3D movement, jump/belly-bounce/pan, enemies, 7 honeycombs ---
	a.Label("updatePlaying")
	// 1. Camera orbit: Q/E (Pad2 Left/Right) or Select+Left/Right (Pad1)
	a.LDAZP(zpCamDelay)
	a.BEQ("cam_ready")
	a.DECZP(zpCamDelay)
	a.JMP("cam_done")
	a.Label("cam_ready")
	a.LDAZP(zpPad2)
	a.ANDImm(btnLeft)
	a.BNE("cam_ccw")
	a.LDAZP(zpPad1)
	a.ANDImm(btnSelect | btnLeft)
	a.CMPImm(btnSelect | btnLeft)
	a.BEQ("cam_ccw")
	a.LDAZP(zpPad2)
	a.ANDImm(btnRight)
	a.BNE("cam_cw")
	a.LDAZP(zpPad1)
	a.ANDImm(btnSelect | btnRight)
	a.CMPImm(btnSelect | btnRight)
	a.BEQ("cam_cw")
	a.LDAZP(zpPad1)
	a.ANDImm(btnSelect)
	a.BNE("cam_cw")
	a.JMP("cam_done")

	a.Label("cam_cw")
	a.INCZP(zpViewIdx)
	a.LDAZP(zpViewIdx)
	a.ANDImm(0x0F) // 16 views (0..15)
	a.STAZP(zpViewIdx)
	a.JMP("cam_changed")

	a.Label("cam_ccw")
	a.DECZP(zpViewIdx)
	a.LDAZP(zpViewIdx)
	a.ANDImm(0x0F)
	a.STAZP(zpViewIdx)

	a.Label("cam_changed")
	a.LDAImm(6); a.STAZP(zpCamDelay)
	a.LDAImm(1); a.STAZP(zpViewDirty); a.STAZP(zpSnapCam)
	a.LDAImm(0); a.STAZP(zpStreamFlags)
	a.LDAImm(6); a.STAZP(zpSFXType)
	a.LDAImm(4); a.STAZP(zpSFXTimer)
	a.Label("cam_done")

	// 2. Smooth 8.8 Subpixel Camera-Relative 3D Movement!
	// Right: dX += cosT, dZ -= sinT
	// Left:  dX -= cosT, dZ += sinT
	// Up:    dX -= sinT, dZ -= cosT
	// Down:  dX += sinT, dZ += cosT
	// (Adding +/-127 subpixels per frame = ~0.50 game units/frame = ~1.05 screen px/frame = silky 63 px/sec!)
	a.LDAImm(0)
	a.STAZP(zpMoveDXLo); a.STAZP(zpMoveDXHi)
	a.STAZP(zpMoveDZLo); a.STAZP(zpMoveDZHi)
	a.STAZP(zpTmp0) // moved flag

	// Skip movement if Select is held (used for Select+Left/Right camera rotation)
	a.LDAZP(zpPad1)
	a.ANDImm(btnSelect)
	a.BEQ("mv_read_dpad")
	a.JMP("mv_check_idle")

	a.Label("mv_read_dpad")
	a.LDXZP(zpViewIdx)
	a.LDAAbsX(AddrCosTable); a.STAZP(zpTmp2) // cosT
	a.LDAAbsX(AddrSinTable); a.STAZP(zpTmp3) // sinT

	// RIGHT
	a.LDAZP(zpPad1); a.ANDImm(btnRight)
	a.BEQ("mv_no_r")
	a.LDAImm(0); a.STAZP(zpBillyFace)
	a.LDAImm(1); a.STAZP(zpTmp0)
	a.LDAZP(zpTmp2); a.JSR("addS8ToDX") // +cosT
	a.LDAZP(zpTmp3); a.EORImm(0xFF); a.CLC(); a.ADCImm(1); a.JSR("addS8ToDZ") // -sinT
	a.Label("mv_no_r")

	// LEFT
	a.LDAZP(zpPad1); a.ANDImm(btnLeft)
	a.BEQ("mv_no_l")
	a.LDAImm(1); a.STAZP(zpBillyFace); a.STAZP(zpTmp0)
	a.LDAZP(zpTmp2); a.EORImm(0xFF); a.CLC(); a.ADCImm(1); a.JSR("addS8ToDX") // -cosT
	a.LDAZP(zpTmp3); a.JSR("addS8ToDZ") // +sinT
	a.Label("mv_no_l")

	// UP (into screen)
	a.LDAZP(zpPad1); a.ANDImm(btnUp)
	a.BEQ("mv_no_u")
	a.LDAImm(1); a.STAZP(zpTmp0)
	a.LDAZP(zpTmp3); a.EORImm(0xFF); a.CLC(); a.ADCImm(1); a.JSR("addS8ToDX") // -sinT
	a.LDAZP(zpTmp2); a.EORImm(0xFF); a.CLC(); a.ADCImm(1); a.JSR("addS8ToDZ") // -cosT
	a.Label("mv_no_u")

	// DOWN (toward camera)
	a.LDAZP(zpPad1); a.ANDImm(btnDown)
	a.BEQ("mv_no_d")
	a.LDAImm(1); a.STAZP(zpTmp0)
	a.LDAZP(zpTmp3); a.JSR("addS8ToDX") // +sinT
	a.LDAZP(zpTmp2); a.JSR("addS8ToDZ") // +cosT
	a.Label("mv_no_d")

	a.Label("mv_check_idle")
	a.LDAZP(zpTmp0)
	a.BNE("mv_active")
	a.LDAZP(zpBillyIdle)
	a.CMPImm(120)
	a.BCS("mv_idle_cap")
	a.INCZP(zpBillyIdle)
	a.Label("mv_idle_cap")
	a.JMP("mv_done")

	a.Label("mv_active")
	a.LDAImm(0); a.STAZP(zpBillyIdle)
	a.INCZP(zpBillyWalk)

	// Candidate newX = billyX + moveDX (16-bit 8.8)
	a.LDAZP(zpBillyXLo); a.CLC(); a.ADCZP(zpMoveDXLo); a.STAZP(zpNewXLo)
	a.LDAZP(zpBillyX); a.ADCZP(zpMoveDXHi); a.STAZP(zpNewX)
	// Candidate newZ = billyZ + moveDZ (16-bit 8.8)
	a.LDAZP(zpBillyZLo); a.CLC(); a.ADCZP(zpMoveDZLo); a.STAZP(zpNewZLo)
	a.LDAZP(zpBillyZ); a.ADCZP(zpMoveDZHi); a.STAZP(zpNewZ)

	// Clamp newX and newZ to [16..240]
	a.LDAZP(zpNewX); a.CMPImm(16); a.BCC("mv_clamp_x"); a.CMPImm(240); a.BCC("mv_x_ok")
	a.Label("mv_clamp_x")
	a.LDAZP(zpBillyX); a.STAZP(zpNewX)
	a.Label("mv_x_ok")
	a.LDAZP(zpNewZ); a.CMPImm(16); a.BCC("mv_clamp_z"); a.CMPImm(240); a.BCC("mv_z_ok")
	a.Label("mv_clamp_z")
	a.LDAZP(zpBillyZ); a.STAZP(zpNewZ)
	a.Label("mv_z_ok")

	// Check walkable heightmap at (newX, newZ)
	a.LDXZP(zpNewX); a.LDYZP(zpNewZ)
	a.JSR("sampleHeight")
	a.BEQ("mv_try_x")
	a.STAZP(zpBillyGndY)
	a.LDAZP(zpNewXLo); a.STAZP(zpBillyXLo)
	a.LDAZP(zpNewX); a.STAZP(zpBillyX)
	a.LDAZP(zpNewZLo); a.STAZP(zpBillyZLo)
	a.LDAZP(zpNewZ); a.STAZP(zpBillyZ)
	a.JMP("mv_done")

	// Shoreline sliding: try X-only, then Z-only
	a.Label("mv_try_x")
	a.LDXZP(zpNewX); a.LDYZP(zpBillyZ)
	a.JSR("sampleHeight")
	a.BEQ("mv_try_z")
	a.STAZP(zpBillyGndY)
	a.LDAZP(zpNewXLo); a.STAZP(zpBillyXLo)
	a.LDAZP(zpNewX); a.STAZP(zpBillyX)
	a.JMP("mv_done")

	a.Label("mv_try_z")
	a.LDXZP(zpBillyX); a.LDYZP(zpNewZ)
	a.JSR("sampleHeight")
	a.BEQ("mv_done")
	a.STAZP(zpBillyGndY)
	a.LDAZP(zpNewZLo); a.STAZP(zpBillyZLo)
	a.LDAZP(zpNewZ); a.STAZP(zpBillyZ)

	a.Label("mv_done")

	// 3. Jump (A) & Midair Belly-Bounce (press A again midair!) & Parabolic Gravity
	a.LDAZP(zpPad1New)
	a.ANDImm(btnA)
	a.BEQ("jmp_done")
	a.LDAZP(zpBillyAir)
	a.BNE("jmp_try_belly")
	// Start Jump!
	a.LDAImm(1); a.STAZP(zpBillyAir)
	a.LDAImm(0); a.STAZP(zpBillyBelly); a.STAZP(zpBillyIdle)
	a.LDAImm(9); a.STAZP(zpBillyVY)
	a.LDAImm(1); a.STAZP(zpSFXType)
	a.LDAImm(8); a.STAZP(zpSFXTimer)
	a.JMP("jmp_done")

	a.Label("jmp_try_belly")
	a.LDAZP(zpBillyBelly)
	a.BNE("jmp_done")
	// Activate Midair Belly-Bounce Slam!
	a.LDAImm(1); a.STAZP(zpBillyBelly)
	a.LDAImm(0xF9); a.STAZP(zpBillyVY) // -7 fast slam down
	a.LDAImm(2); a.STAZP(zpSFXType)
	a.LDAImm(6); a.STAZP(zpSFXTimer)
	a.Label("jmp_done")

	// Gravity & Landing
	a.LDAZP(zpBillyAir)
	a.BEQ("phys_on_ground")
	a.LDAZP(zpFrameLo)
	a.ANDImm(0x01)
	a.BNE("phys_done")
	a.LDAZP(zpBillyY)
	a.CLC()
	a.ADCZP(zpBillyVY)
	a.BPL("phys_y_pos")
	a.LDAImm(0)
	a.Label("phys_y_pos")
	a.STAZP(zpBillyY)
	a.LDAZP(zpBillyVY)
	a.CMPImm(0xF9) // -7 terminal velocity
	a.BEQ("phys_chk_land")
	a.DECZP(zpBillyVY)
	a.Label("phys_chk_land")
	a.LDAZP(zpBillyY)
	a.CMPZP(zpBillyGndY)
	a.BCS("phys_done")
	// Landed!
	a.LDAZP(zpBillyGndY)
	a.STAZP(zpBillyY)
	a.LDAZP(zpBillyBelly)
	a.BEQ("phys_land_norm")
	// Belly-bounce rebound!
	a.LDAImm(0); a.STAZP(zpBillyBelly)
	a.LDAImm(5); a.STAZP(zpBillyVY)
	a.LDAImm(5); a.STAZP(zpSFXType)
	a.LDAImm(8); a.STAZP(zpSFXTimer)
	a.JMP("phys_done")
	a.Label("phys_land_norm")
	a.LDAImm(0); a.STAZP(zpBillyAir); a.STAZP(zpBillyVY)
	a.JMP("phys_done")

	a.Label("phys_on_ground")
	a.LDAZP(zpBillyGndY)
	a.STAZP(zpBillyY)
	a.Label("phys_done")

	// 4. Frying Pan Swat (B)
	a.LDAZP(zpBillyPan)
	a.BEQ("pan_ready")
	a.DECZP(zpBillyPan)
	a.JMP("pan_done")
	a.Label("pan_ready")
	a.LDAZP(zpPad1New)
	a.ANDImm(btnB)
	a.BEQ("pan_done")
	a.LDAImm(14); a.STAZP(zpBillyPan)
	a.LDAImm(0); a.STAZP(zpBillyIdle)
	a.LDAImm(2); a.STAZP(zpSFXType)
	a.LDAImm(7); a.STAZP(zpSFXTimer)
	a.Label("pan_done")

	// 5. Decrement Hurt/Invuln timer
	a.LDAZP(zpBillyHurt)
	a.BEQ("hurt_done")
	a.DECZP(zpBillyHurt)
	a.Label("hurt_done")

	// 6. Update Sterling Fox patrol & collisions
	a.LDAZP(zpFoxStun)
	a.BEQ("fox_active")
	a.DECZP(zpFoxStun)
	a.JMP("fox_done")
	a.Label("fox_active")
	a.LDAZP(zpFrameLo)
	a.ANDImm(0x03)
	a.BNE("fox_col")

	a.LDXZP(zpFoxWay)
	a.LDAAbsX(AddrFoxWayX); a.STAZP(zpTmp0)
	a.LDAAbsX(AddrFoxWayZ); a.STAZP(zpTmp1)
	a.LDAZP(zpFoxX)
	a.CMPZP(zpTmp0)
	a.BEQ("fox_z")
	a.BCC("fox_x_inc")
	a.DECZP(zpFoxX); a.LDAImm(1); a.STAZP(zpFoxFace); a.JMP("fox_z")
	a.Label("fox_x_inc")
	a.INCZP(zpFoxX); a.LDAImm(0); a.STAZP(zpFoxFace)
	a.Label("fox_z")
	a.LDAZP(zpFoxZ)
	a.CMPZP(zpTmp1)
	a.BEQ("fox_chk_wp")
	a.BCC("fox_z_inc")
	a.DECZP(zpFoxZ); a.JMP("fox_chk_wp")
	a.Label("fox_z_inc")
	a.INCZP(zpFoxZ)
	a.Label("fox_chk_wp")
	a.LDAZP(zpFoxX); a.SEC(); a.SBCZP(zpTmp0); a.BPL("fwp_ax"); a.EORImm(0xFF); a.CLC(); a.ADCImm(1)
	a.Label("fwp_ax")
	a.CMPImm(4); a.BCS("fox_gnd")
	a.LDAZP(zpFoxZ); a.SEC(); a.SBCZP(zpTmp1); a.BPL("fwp_az"); a.EORImm(0xFF); a.CLC(); a.ADCImm(1)
	a.Label("fwp_az")
	a.CMPImm(4); a.BCS("fox_gnd")
	a.INCZP(zpFoxWay)
	a.LDAZP(zpFoxWay); a.ANDImm(0x03); a.STAZP(zpFoxWay)
	a.Label("fox_gnd")
	a.LDXZP(zpFoxX); a.LDYZP(zpFoxZ)
	a.JSR("sampleHeight")
	a.BEQ("fox_col")
	a.STAZP(zpFoxY)

	a.Label("fox_col")
	a.LDAZP(zpBillyX); a.SEC(); a.SBCZP(zpFoxX); a.BPL("fc_ax"); a.EORImm(0xFF); a.CLC(); a.ADCImm(1)
	a.Label("fc_ax")
	a.STAZP(zpTmp0)
	a.LDAZP(zpBillyZ); a.SEC(); a.SBCZP(zpFoxZ); a.BPL("fc_az"); a.EORImm(0xFF); a.CLC(); a.ADCImm(1)
	a.Label("fc_az")
	a.CLC(); a.ADCZP(zpTmp0)
	// Attack radius 24 if swinging pan or belly-bouncing
	a.CMPImm(24)
	a.BCS("fox_done")
	a.LDAZP(zpBillyPan)
	a.ORAZP(zpBillyBelly)
	a.BNE("fox_bonked")
	a.CMPImm(12)
	a.BCS("fox_done")
	a.LDAZP(zpBillyHurt)
	a.BNE("fox_done")
	a.JSR("hurtBilly")
	a.JMP("fox_done")

	a.Label("fox_bonked")
	a.LDAImm(120); a.STAZP(zpFoxStun)
	a.LDAImm(5); a.STAZP(zpSFXType); a.LDAImm(10); a.STAZP(zpSFXTimer)
	a.Label("fox_done")

	// 7. Update 3 Forest Critters (patrol & bonk)
	a.LDAImm(0); a.STAZP(zpLoopIdx)
	a.Label("crit_loop")
	a.LDXZP(zpLoopIdx)
	a.LDAZPX(zpCritStun)
	a.BEQ("crit_act")
	a.DECZPX(zpCritStun)
	a.JMP("crit_next")
	a.Label("crit_act")
	a.LDAZP(zpFrameLo); a.ANDImm(0x03); a.BNE("crit_col")
	a.LDAZPX(zpCritX)
	a.CLC(); a.ADCZPX(zpCritDir)
	a.STAZP(zpTmp0)
	a.LDYZPX(zpCritZ)
	a.TAX()
	a.JSR("sampleHeight")
	a.LDXZP(zpLoopIdx)
	a.BEQ("crit_flip")
	a.LDAZP(zpTmp0); a.STAZPX(zpCritX)
	a.JMP("crit_col")
	a.Label("crit_flip")
	a.LDAZPX(zpCritDir); a.EORImm(0xFF); a.CLC(); a.ADCImm(1); a.STAZPX(zpCritDir)

	a.Label("crit_col")
	a.LDXZP(zpLoopIdx)
	a.LDAZP(zpBillyX); a.SEC(); a.SBCZPX(zpCritX); a.BPL("cc_ax"); a.EORImm(0xFF); a.CLC(); a.ADCImm(1)
	a.Label("cc_ax")
	a.STAZP(zpTmp0)
	a.LDAZP(zpBillyZ); a.SEC(); a.SBCZPX(zpCritZ); a.BPL("cc_az"); a.EORImm(0xFF); a.CLC(); a.ADCImm(1)
	a.Label("cc_az")
	a.CLC(); a.ADCZP(zpTmp0)
	a.CMPImm(22)
	a.BCS("crit_next")
	a.LDAZP(zpBillyPan)
	a.ORAZP(zpBillyBelly)
	a.BNE("crit_bonked")
	a.CMPImm(10)
	a.BCS("crit_next")
	a.LDAZP(zpBillyHurt)
	a.BNE("crit_next")
	a.JSR("hurtBilly")
	a.JMP("crit_next")

	a.Label("crit_bonked")
	a.LDXZP(zpLoopIdx)
	a.LDAImm(120); a.STAZPX(zpCritStun)
	a.LDAImm(5); a.STAZP(zpSFXType); a.LDAImm(10); a.STAZP(zpSFXTimer)

	a.Label("crit_next")
	a.INCZP(zpLoopIdx)
	a.LDAZP(zpLoopIdx)
	a.CMPImm(3)
	a.BEQ("crit_done")
	a.JMP("crit_loop")
	a.Label("crit_done")

	// 8. Check 7 Golden Honeycombs collection!
	a.LDAImm(0); a.STAZP(zpLoopIdx)
	a.LDAImm(1); a.STAZP(zpTmp4) // bitmask 1<<i
	a.Label("hc_loop")
	a.LDAZP(zpHoneyMask)
	a.ANDZP(zpTmp4)
	a.BNE("hc_next")
	a.LDXZP(zpLoopIdx)
	a.LDAAbsX(AddrHoneyInitX)
	a.SEC(); a.SBCZP(zpBillyX); a.BPL("hc_ax"); a.EORImm(0xFF); a.CLC(); a.ADCImm(1)
	a.Label("hc_ax")
	a.STAZP(zpTmp0)
	a.LDAAbsX(AddrHoneyInitZ)
	a.SEC(); a.SBCZP(zpBillyZ); a.BPL("hc_az"); a.EORImm(0xFF); a.CLC(); a.ADCImm(1)
	a.Label("hc_az")
	a.CLC(); a.ADCZP(zpTmp0)
	a.CMPImm(18)
	a.BCS("hc_next")
	// Collected Golden Honeycomb!
	a.LDAZP(zpHoneyMask); a.ORAZP(zpTmp4); a.STAZP(zpHoneyMask)
	a.INCZP(zpHoneyCount)
	a.LDAImm(3); a.STAZP(zpSFXType); a.LDAImm(16); a.STAZP(zpSFXTimer)
	a.LDAZP(zpHoneyCount)
	a.CMPImm(NumHoneycombs)
	a.BCC("hc_next")
	a.LDAImm(2); a.STAZP(zpGameState) // Victory! 7/7!
	a.Label("hc_next")
	a.ASLZP(zpTmp4)
	a.INCZP(zpLoopIdx)
	a.LDAZP(zpLoopIdx)
	a.CMPImm(NumHoneycombs)
	a.BNE("hc_loop")

	// 9. Update smooth 2D scrolling camera to follow Billy!
	a.JSR("updateCameraFollow")
	a.RTS()

	// --- hurtBilly: gentle knockback + hat-pop hurt pose ---
	a.Label("hurtBilly")
	a.LDAImm(60); a.STAZP(zpBillyHurt)
	a.LDAImm(4); a.STAZP(zpSFXType); a.LDAImm(12); a.STAZP(zpSFXTimer)
	a.DECZP(zpBillyHP)
	a.BNE("hb_done")
	// Respawn at meadow with 3 hearts (keep collected honeycombs!)
	a.LDAImm(3); a.STAZP(zpBillyHP)
	a.LDAImm(132); a.STAZP(zpBillyX)
	a.LDAImm(162); a.STAZP(zpBillyZ)
	a.LDAImm(1); a.STAZP(zpSnapCam); a.STAZP(zpViewDirty)
	a.Label("hb_done")
	a.RTS()

	// --- renderHUD: emits crisp outlined 8x16 Sprite HUD in top 16px sky bar (7 sprites <= 8/scanline!) ---
	a.Label("renderHUD")
	// Left side: [Honeycomb] [count] / 7  (4 sprites at Y=2)
	a.LDAImm(12); a.STAZP(zpTmp0)
	a.LDAImm(10); a.STAZP(zpTmp1)
	a.LDAImm(0x16 | 1); a.STAZP(zpTmp2) // Honeycomb icon (bank $F2)
	a.LDAImm(0x01); a.STAZP(zpTmp3)     // SP1 gold
	a.JSR("emitOAMRaw")

	a.LDAImm(22); a.STAZP(zpTmp0)
	a.LDAZP(zpHoneyCount); a.ASLA(); a.ORAImm(1); a.STAZP(zpTmp2)
	a.LDAImm(0x03); a.STAZP(zpTmp3) // SP3 crisp white with black outline
	a.JSR("emitOAMRaw")

	a.LDAImm(31); a.STAZP(zpTmp0)
	a.LDAImm(0x14 | 1); a.STAZP(zpTmp2) // '/'
	a.JSR("emitOAMRaw")

	a.LDAImm(40); a.STAZP(zpTmp0)
	a.LDAImm((NumHoneycombs * 2) | 1); a.STAZP(zpTmp2) // '7'
	a.JSR("emitOAMRaw")

	// Right side: 3 Hearts at X = 212, 222, 232 (3 sprites at Y=2)
	a.LDAImm(0); a.STAZP(zpLoopIdx)
	a.LDAImm(212); a.STAZP(zpTmp0)
	a.Label("hud_hp")
	a.LDAImm(10); a.STAZP(zpTmp1)
	a.LDAZP(zpLoopIdx)
	a.CMPZP(zpBillyHP)
	a.BCS("hud_hp_empty")
	a.LDAImm(0x18 | 1); a.STAZP(zpTmp2) // Filled red heart
	a.LDAImm(0x02); a.STAZP(zpTmp3)     // SP2 red
	a.JMP("hud_hp_emit")
	a.Label("hud_hp_empty")
	a.LDAImm(0x1A | 1); a.STAZP(zpTmp2) // Empty heart
	a.LDAImm(0x03); a.STAZP(zpTmp3)
	a.Label("hud_hp_emit")
	a.JSR("emitOAMRaw")
	a.LDAZP(zpTmp0); a.CLC(); a.ADCImm(10); a.STAZP(zpTmp0)
	a.INCZP(zpLoopIdx)
	a.LDAZP(zpLoopIdx); a.CMPImm(3); a.BNE("hud_hp")
	a.RTS()

	// --- emitBannerWord: emits a small word of <= 8 sprites from Bank $F3 ($5125, tile = slot|0x41) ---
	// Inputs: X=startX, Y=Y, zpPtrLo/Hi=null-terminated table of slots, zpTmp3=attr
	a.Label("emitBannerWord")
	a.STXZP(zpTmp0)
	a.STYZP(zpTmp1)
	a.LDYImm(0)
	a.Label("ebw_loop")
	a.LDAIndY(zpPtrLo)
	a.CMPImm(0xFF)
	a.BEQ("ebw_done")
	a.CMPImm(0xFE) // space
	a.BEQ("ebw_sp")
	a.ORAImm(0x41)
	a.STAZP(zpTmp2)
	a.TYA(); a.PHA()
	a.JSR("emitOAMRaw")
	a.PLA(); a.TAY()
	a.Label("ebw_sp")
	a.LDAZP(zpTmp0); a.CLC(); a.ADCImm(10); a.STAZP(zpTmp0)
	a.INY()
	a.JMP("ebw_loop")
	a.Label("ebw_done")
	a.RTS()

	// --- renderSprites: emits HUD, optional Title/Victory banner, and all 3D entities ---
	a.Label("renderSprites")
	a.LDAImm(0); a.STAZP(zpOAMIdx)

	// Always draw clean top-bar Sprite HUD during Playing & Victory
	a.LDAZP(zpGameState)
	a.BEQ("rs_title_banner")
	a.JSR("renderHUD")
	a.LDAZP(zpGameState)
	a.CMPImm(2)
	a.BNE("rs_entities")
	// Victory Banner: "YOU WIN!" (8 sprites on 1 line at Y=36)
	a.LDALo("strWin"); a.STAZP(zpPtrLo)
	a.LDAHi("strWin"); a.STAZP(zpPtrHi)
	a.LDAImm(0x01); a.STAZP(zpTmp3) // SP1 gold
	a.LDXImm(88); a.LDYImm(36)
	a.JSR("emitBannerWord")
	a.JMP("rs_entities")

	a.Label("rs_title_banner")
	// Title line 1: "BILLY 3D" (8 sprites at Y=28)
	a.LDALo("strTitle"); a.STAZP(zpPtrLo)
	a.LDAHi("strTitle"); a.STAZP(zpPtrHi)
	a.LDAImm(0x01); a.STAZP(zpTmp3) // SP1 gold
	a.LDXImm(88); a.LDYImm(28)
	a.JSR("emitBannerWord")
	// Title line 2: "START" (5 sprites at Y=204, pulsing!)
	a.LDAZP(zpFrameLo); a.ANDImm(0x20); a.BNE("rs_entities")
	a.LDALo("strStart"); a.STAZP(zpPtrLo)
	a.LDAHi("strStart"); a.STAZP(zpPtrHi)
	a.LDAImm(0x03); a.STAZP(zpTmp3) // SP3 white
	a.LDXImm(104); a.LDYImm(204)
	a.JSR("emitBannerWord")

	a.Label("rs_entities")
	// 1. Billy Bear's Ground Shadow (at billyX, billyGndY, billyZ)
	a.LDAZP(zpBillyX); a.STAZP(zpProjX)
	a.LDAZP(zpBillyGndY); a.STAZP(zpProjY)
	a.LDAZP(zpBillyZ); a.STAZP(zpProjZ)
	a.JSR("project3D")
	a.LDAZP(zpOnScreen)
	a.BEQ("rs_billy_body")
	a.LDAZP(zpScrX); a.SEC(); a.SBCImm(4); a.STAZP(zpTmp0)
	a.LDAZP(zpScrY); a.SEC(); a.SBCImm(12); a.STAZP(zpTmp1)
	a.LDAZP(zpProjScale); a.LSRA(); a.ASLA(); a.CLC(); a.ADCImm(0x90); a.STAZP(zpTmp2)
	a.LDAImm(0x03); a.STAZP(zpTmp3)
	a.JSR("emitOAMChecked")

	// 2. Billy Bear 16x32 depth-scaled sprite (at billyX, billyY, billyZ)
	a.Label("rs_billy_body")
	a.LDAZP(zpBillyX); a.STAZP(zpProjX)
	a.LDAZP(zpBillyY); a.STAZP(zpProjY)
	a.LDAZP(zpBillyZ); a.STAZP(zpProjZ)
	a.JSR("project3D")
	a.LDAZP(zpProjScale); a.STAZP(zpBillyScale)
	a.LDAZP(zpOnScreen)
	a.BNE("rs_billy_vis")
	a.JMP("rs_billy_skip")
	a.Label("rs_billy_vis")

	// Flash during hurt invuln
	a.LDAZP(zpBillyHurt)
	a.BEQ("rs_billy_pose")
	a.ANDImm(0x04)
	a.BEQ("rs_billy_pose")
	a.JMP("rs_billy_skip")

	a.Label("rs_billy_pose")
	// Select pose: 0=idle, 8=walk1, 16=walk2, 24=jump, 32=belly, 40=pan/hurt
	a.LDAImm(0); a.STAZP(zpPoseBase)
	a.LDAZP(zpBillyHurt); a.CMPImm(36); a.BCC("rbp_pan")
	a.LDAImm(40); a.STAZP(zpPoseBase); a.JMP("rbp_go")
	a.Label("rbp_pan")
	a.LDAZP(zpBillyPan); a.BEQ("rbp_belly")
	a.LDAImm(40); a.STAZP(zpPoseBase); a.JMP("rbp_go")
	a.Label("rbp_belly")
	a.LDAZP(zpBillyBelly); a.BEQ("rbp_air")
	a.LDAImm(32); a.STAZP(zpPoseBase); a.JMP("rbp_go")
	a.Label("rbp_air")
	a.LDAZP(zpBillyAir); a.BEQ("rbp_walk")
	a.LDAImm(24); a.STAZP(zpPoseBase); a.JMP("rbp_go")
	a.Label("rbp_walk")
	a.LDAZP(zpBillyIdle); a.BNE("rbp_go")
	a.LDAZP(zpBillyWalk); a.ANDImm(0x08); a.BEQ("rbp_w1")
	a.LDAImm(16); a.STAZP(zpPoseBase); a.JMP("rbp_go")
	a.Label("rbp_w1")
	a.LDAImm(8); a.STAZP(zpPoseBase)

	a.Label("rbp_go")
	// Attr: SP0 (0), H-flip if zpBillyFace != 0
	a.LDAImm(0x00)
	a.LDXZP(zpBillyFace)
	a.BEQ("rbp_attr_ok")
	a.LDAImm(0x40)
	a.Label("rbp_attr_ok")
	a.STAZP(zpTmp3)

	// Emit 2x2 grid of 8x16 sprites (16x32 total, bottom-center at scrX, scrY)
	// Top-left / top-right swap when H-flipped
	a.LDAZP(zpBillyFace); a.BNE("rbp_flip")
	// Normal facing right: TL=+0, TR=+2, BL=+4, BR=+6
	a.LDAZP(zpScrX); a.SEC(); a.SBCImm(8); a.STAZP(zpTmp0)
	a.LDAZP(zpScrY); a.SEC(); a.SBCImm(32); a.STAZP(zpTmp1)
	a.LDAZP(zpPoseBase); a.STAZP(zpTmp2); a.JSR("emitOAMChecked")
	a.LDAZP(zpScrX); a.STAZP(zpTmp0)
	a.LDAZP(zpScrY); a.SEC(); a.SBCImm(32); a.STAZP(zpTmp1)
	a.LDAZP(zpPoseBase); a.CLC(); a.ADCImm(2); a.STAZP(zpTmp2); a.JSR("emitOAMChecked")
	a.LDAZP(zpScrX); a.SEC(); a.SBCImm(8); a.STAZP(zpTmp0)
	a.LDAZP(zpScrY); a.SEC(); a.SBCImm(16); a.STAZP(zpTmp1)
	a.LDAZP(zpPoseBase); a.CLC(); a.ADCImm(4); a.STAZP(zpTmp2); a.JSR("emitOAMChecked")
	a.LDAZP(zpScrX); a.STAZP(zpTmp0)
	a.LDAZP(zpScrY); a.SEC(); a.SBCImm(16); a.STAZP(zpTmp1)
	a.LDAZP(zpPoseBase); a.CLC(); a.ADCImm(6); a.STAZP(zpTmp2); a.JSR("emitOAMChecked")
	a.JMP("rbp_pan_ovl")

	a.Label("rbp_flip")
	a.LDAZP(zpScrX); a.SEC(); a.SBCImm(8); a.STAZP(zpTmp0)
	a.LDAZP(zpScrY); a.SEC(); a.SBCImm(32); a.STAZP(zpTmp1)
	a.LDAZP(zpPoseBase); a.CLC(); a.ADCImm(2); a.STAZP(zpTmp2); a.JSR("emitOAMChecked")
	a.LDAZP(zpScrX); a.STAZP(zpTmp0)
	a.LDAZP(zpScrY); a.SEC(); a.SBCImm(32); a.STAZP(zpTmp1)
	a.LDAZP(zpPoseBase); a.STAZP(zpTmp2); a.JSR("emitOAMChecked")
	a.LDAZP(zpScrX); a.SEC(); a.SBCImm(8); a.STAZP(zpTmp0)
	a.LDAZP(zpScrY); a.SEC(); a.SBCImm(16); a.STAZP(zpTmp1)
	a.LDAZP(zpPoseBase); a.CLC(); a.ADCImm(6); a.STAZP(zpTmp2); a.JSR("emitOAMChecked")
	a.LDAZP(zpScrX); a.STAZP(zpTmp0)
	a.LDAZP(zpScrY); a.SEC(); a.SBCImm(16); a.STAZP(zpTmp1)
	a.LDAZP(zpPoseBase); a.CLC(); a.ADCImm(4); a.STAZP(zpTmp2); a.JSR("emitOAMChecked")

	// Frying pan overlay when swinging
	a.Label("rbp_pan_ovl")
	a.LDAZP(zpBillyPan)
	a.BEQ("rs_billy_skip")
	a.LDAZP(zpBillyFace); a.BNE("rbp_pan_l")
	a.LDAZP(zpScrX); a.CLC(); a.ADCImm(6); a.STAZP(zpTmp0)
	a.LDAImm(0x03); a.STAZP(zpTmp3)
	a.JMP("rbp_pan_e")
	a.Label("rbp_pan_l")
	a.LDAZP(zpScrX); a.SEC(); a.SBCImm(14); a.STAZP(zpTmp0)
	a.LDAImm(0x43); a.STAZP(zpTmp3)
	a.Label("rbp_pan_e")
	a.LDAZP(zpScrY); a.SEC(); a.SBCImm(22); a.STAZP(zpTmp1)
	a.LDAImm(0xD8); a.STAZP(zpTmp2) // bank $F1 ($C0) + $18
	a.JSR("emitOAMChecked")
	a.Label("rs_billy_skip")

	// 3. Sterling Fox (shadow + 16x32 depth-scaled sprite)
	a.LDAZP(zpFoxX); a.STAZP(zpProjX)
	a.LDAZP(zpFoxY); a.STAZP(zpProjY)
	a.LDAZP(zpFoxZ); a.STAZP(zpProjZ)
	a.JSR("project3D")
	a.LDAZP(zpProjScale); a.STAZP(zpFoxScale)
	a.LDAZP(zpOnScreen)
	a.BNE("rs_fox_vis")
	a.JMP("rs_fox_skip")
	a.Label("rs_fox_vis")
	// Shadow
	a.LDAZP(zpScrX); a.SEC(); a.SBCImm(4); a.STAZP(zpTmp0)
	a.LDAZP(zpScrY); a.SEC(); a.SBCImm(12); a.STAZP(zpTmp1)
	a.LDAImm(0x94); a.STAZP(zpTmp2)
	a.LDAImm(0x03); a.STAZP(zpTmp3)
	a.JSR("emitOAMChecked")
	// Fox pose (bank $E8+scale -> tile base $40)
	a.LDAImm(0x40); a.STAZP(zpPoseBase)
	a.LDAZP(zpFoxStun); a.BEQ("rf_walk")
	a.LDAImm(0x50); a.STAZP(zpPoseBase); a.JMP("rf_draw")
	a.Label("rf_walk")
	a.LDAZP(zpFrameLo); a.ANDImm(0x08); a.BEQ("rf_draw")
	a.LDAImm(0x48); a.STAZP(zpPoseBase)
	a.Label("rf_draw")
	a.LDAImm(0x02); a.STAZP(zpTmp3) // SP2 fox red-orange
	a.LDAZP(zpScrX); a.SEC(); a.SBCImm(8); a.STAZP(zpTmp0)
	a.LDAZP(zpScrY); a.SEC(); a.SBCImm(32); a.STAZP(zpTmp1)
	a.LDAZP(zpPoseBase); a.STAZP(zpTmp2); a.JSR("emitOAMChecked")
	a.LDAZP(zpScrX); a.STAZP(zpTmp0)
	a.LDAZP(zpScrY); a.SEC(); a.SBCImm(32); a.STAZP(zpTmp1)
	a.LDAZP(zpPoseBase); a.CLC(); a.ADCImm(2); a.STAZP(zpTmp2); a.JSR("emitOAMChecked")
	a.LDAZP(zpScrX); a.SEC(); a.SBCImm(8); a.STAZP(zpTmp0)
	a.LDAZP(zpScrY); a.SEC(); a.SBCImm(16); a.STAZP(zpTmp1)
	a.LDAZP(zpPoseBase); a.CLC(); a.ADCImm(4); a.STAZP(zpTmp2); a.JSR("emitOAMChecked")
	a.LDAZP(zpScrX); a.STAZP(zpTmp0)
	a.LDAZP(zpScrY); a.SEC(); a.SBCImm(16); a.STAZP(zpTmp1)
	a.LDAZP(zpPoseBase); a.CLC(); a.ADCImm(6); a.STAZP(zpTmp2); a.JSR("emitOAMChecked")
	a.Label("rs_fox_skip")

	// 4. Seven Golden Honeycombs (floating, bobbing, with ground shadows!)
	a.LDAImm(0); a.STAZP(zpLoopIdx)
	a.Label("rs_hc_loop")
	// Check bitmask
	a.LDXZP(zpLoopIdx)
	a.LDAImm(1)
	a.Label("rs_hc_sh")
	a.CPXImm(0); a.BEQ("rs_hc_sh_done")
	a.ASLA(); a.DEX(); a.JMP("rs_hc_sh")
	a.Label("rs_hc_sh_done")
	a.ANDZP(zpHoneyMask)
	a.BEQ("rs_hc_notcol")
	a.JMP("rs_hc_next")
	a.Label("rs_hc_notcol")

	a.LDXZP(zpLoopIdx)
	a.LDAAbsX(AddrHoneyInitX); a.STAZP(zpProjX)
	a.LDAAbsX(AddrHoneyInitZ); a.STAZP(zpProjZ)
	a.LDXZP(zpProjX); a.LDYZP(zpProjZ)
	a.JSR("sampleHeight")
	a.STAZP(zpPoseBase) // reuse as gndY
	// Ground shadow
	a.STAZP(zpProjY)
	a.JSR("project3D")
	a.LDAZP(zpOnScreen)
	a.BNE("rs_hc_vis")
	a.JMP("rs_hc_next")
	a.Label("rs_hc_vis")
	a.LDAZP(zpScrX); a.SEC(); a.SBCImm(4); a.STAZP(zpTmp0)
	a.LDAZP(zpScrY); a.SEC(); a.SBCImm(12); a.STAZP(zpTmp1)
	a.LDAImm(0x92); a.STAZP(zpTmp2)
	a.LDAImm(0x03); a.STAZP(zpTmp3)
	a.JSR("emitOAMChecked")
	// Floating bobbing Honeycomb (gndY + 7 + bob)
	a.LDAZP(zpFrameLo); a.LSRA(); a.LSRA(); a.LSRA(); a.ANDImm(0x03)
	a.CLC(); a.ADCImm(6); a.ADCZP(zpPoseBase)
	a.STAZP(zpProjY)
	a.JSR("project3D")
	a.LDAZP(zpScrX); a.SEC(); a.SBCImm(4); a.STAZP(zpTmp0)
	a.LDAZP(zpScrY); a.SEC(); a.SBCImm(14); a.STAZP(zpTmp1)
	a.LDAZP(zpProjScale); a.LSRA(); a.ASLA(); a.ASLA()
	a.CLC(); a.ADCImm(0x80)
	a.STAZP(zpTmp2)
	a.LDAZP(zpFrameLo); a.ANDImm(0x10); a.BEQ("rs_hc_f0")
	a.INCZP(zpTmp2); a.INCZP(zpTmp2)
	a.Label("rs_hc_f0")
	a.LDAImm(0x01); a.STAZP(zpTmp3) // SP1 gold
	a.JSR("emitOAMChecked")

	a.Label("rs_hc_next")
	a.INCZP(zpLoopIdx)
	a.LDAZP(zpLoopIdx); a.CMPImm(NumHoneycombs); a.BEQ("rs_hc_done"); a.JMP("rs_hc_loop"); a.Label("rs_hc_done")

	// 5. Three Forest Critters (shadow + animated sprite)
	a.LDAImm(0); a.STAZP(zpLoopIdx)
	a.Label("rs_cr_loop")
	a.LDXZP(zpLoopIdx)
	a.LDAZPX(zpCritStun)
	a.BNE("rs_cr_next")
	a.LDAZPX(zpCritX); a.STAZP(zpProjX)
	a.LDAZPX(zpCritZ); a.STAZP(zpProjZ)
	a.LDXZP(zpProjX); a.LDYZP(zpProjZ)
	a.JSR("sampleHeight"); a.STAZP(zpProjY)
	a.JSR("project3D")
	a.LDAZP(zpOnScreen)
	a.BEQ("rs_cr_next")
	a.LDAZP(zpScrX); a.SEC(); a.SBCImm(4); a.STAZP(zpTmp0)
	a.LDAZP(zpScrY); a.SEC(); a.SBCImm(14); a.STAZP(zpTmp1)
	a.LDAImm(0xC4) // bank $F1 critter
	a.LDXZP(zpProjScale); a.CPXImm(3); a.BCS("rs_cr_big")
	a.LDAImm(0xC0)
	a.Label("rs_cr_big")
	a.STAZP(zpTmp2)
	a.LDAZP(zpFrameLo); a.ANDImm(0x08); a.BEQ("rs_cr_f0")
	a.INCZP(zpTmp2); a.INCZP(zpTmp2)
	a.Label("rs_cr_f0")
	a.LDAImm(0x03); a.STAZP(zpTmp3)
	a.JSR("emitOAMChecked")
	a.Label("rs_cr_next")
	a.INCZP(zpLoopIdx)
	a.LDAZP(zpLoopIdx); a.CMPImm(3); a.BNE("rs_cr_loop")

	// Clear remaining OAM entries off-screen (Y = $FE)
	a.LDXZP(zpOAMIdx)
	a.LDAImm(0xFE)
	a.Label("rs_clear")
	a.CPXImm(0)
	a.BEQ("rs_done")
	a.STAAbsX(0x0200)
	a.INX(); a.INX(); a.INX(); a.INX()
	a.JMP("rs_clear")
	a.Label("rs_done")
	a.RTS()

	// --- updateAudio: 60Hz APU chiptune + SFX ---
	a.Label("updateAudio")
	a.LDAZP(zpSFXTimer)
	a.BNE("aud_sfx")
	a.JMP("aud_music")
	a.Label("aud_sfx")
	a.DECZP(zpSFXTimer)
	a.LDAZP(zpSFXType)
	a.CMPImm(1); a.BEQ("sfx_jump")
	a.CMPImm(2); a.BEQ("sfx_pan")
	a.CMPImm(3); a.BEQ("sfx_honey")
	a.CMPImm(4); a.BEQ("sfx_hurt")
	a.CMPImm(5); a.BEQ("sfx_bonk")
	// 6 = subtle camera click
	a.LDAImm(0x84); a.STAAbs(0x4000)
	a.LDAImm(0x60); a.STAAbs(0x4002)
	a.LDAImm(0x08); a.STAAbs(0x4003)
	a.JMP("aud_music")
	a.Label("sfx_jump")
	a.LDAImm(0x98); a.STAAbs(0x4000)
	a.LDAImm(0x9A); a.STAAbs(0x4001)
	a.LDAImm(0xD0); a.STAAbs(0x4002)
	a.LDAImm(0x18); a.STAAbs(0x4003)
	a.JMP("aud_music")
	a.Label("sfx_pan")
	a.LDAImm(0x38); a.STAAbs(0x400C)
	a.LDAImm(0x04); a.STAAbs(0x400E)
	a.LDAImm(0x10); a.STAAbs(0x400F)
	a.JMP("aud_music")
	a.Label("sfx_honey")
	a.LDAImm(0x9C); a.STAAbs(0x4000)
	a.LDAImm(0x00); a.STAAbs(0x4001)
	a.LDAZP(zpSFXTimer); a.ASLA(); a.ASLA(); a.ASLA(); a.EORImm(0x7F); a.CLC(); a.ADCImm(0x40)
	a.STAAbs(0x4002)
	a.LDAImm(0x18); a.STAAbs(0x4003)
	a.JMP("aud_music")
	a.Label("sfx_hurt")
	a.LDAImm(0x9A); a.STAAbs(0x4000)
	a.LDAImm(0x8A); a.STAAbs(0x4001)
	a.LDAImm(0x80); a.STAAbs(0x4002)
	a.LDAImm(0x21); a.STAAbs(0x4003)
	a.JMP("aud_music")
	a.Label("sfx_bonk")
	a.LDAImm(0x9C); a.STAAbs(0x4000)
	a.LDAImm(0x00); a.STAAbs(0x4001)
	a.LDAImm(0x90); a.STAAbs(0x4002)
	a.LDAImm(0x10); a.STAAbs(0x4003)

	a.Label("aud_music")
	a.DECZP(zpMusicTimer)
	a.BPL("aud_done")
	a.LDAImm(8); a.STAZP(zpMusicTimer)
	a.LDXZP(zpMusicStep)
	// Pulse 2 melody (leaves Pulse 1 free for SFX!)
	a.LDAAbsX(AddrMainMelody)
	a.BEQ("aud_bass")
	a.TAY()
	a.LDAImm(0x94); a.STAAbs(0x4004)
	a.LDAImm(0x00); a.STAAbs(0x4005)
	a.LDAAbsY(AddrNotePeriodLo); a.STAAbs(0x4006)
	a.LDAAbsY(AddrNotePeriodHi); a.ORAImm(0x18); a.STAAbs(0x4007)
	a.Label("aud_bass")
	a.LDXZP(zpMusicStep)
	a.LDAAbsX(AddrMainBass)
	a.BEQ("aud_step")
	a.TAY()
	a.LDAImm(0xA0); a.STAAbs(0x4008)
	a.LDAAbsY(AddrNotePeriodLo); a.STAAbs(0x400A)
	a.LDAAbsY(AddrNotePeriodHi); a.ORAImm(0x18); a.STAAbs(0x400B)
	a.Label("aud_step")
	a.INCZP(zpMusicStep)
	a.LDAZP(zpMusicStep); a.ANDImm(0x1F); a.STAZP(zpMusicStep)
	a.Label("aud_done")
	a.RTS()

	// Banner strings (Bank $F3 slot bytes, $FE=space, $FF=end)
	// Slots: B=00,I=02,L=04,Y=06,3=08,D=0A,S=0C,T=0E,A=10,R=12,W=14,N=16,O=18,U=1A,!=1C
	a.Label("strTitle")
	a.Bytes(0x00, 0x02, 0x04, 0x04, 0x06, 0xFE, 0x08, 0x0A, 0xFF) // "BILLY 3D"
	a.Label("strStart")
	a.Bytes(0x0C, 0x0E, 0x10, 0x12, 0x0E, 0xFF) // "START"
	a.Label("strWin")
	a.Bytes(0x06, 0x18, 0x1A, 0xFE, 0x14, 0x02, 0x16, 0x1C, 0xFF) // "YOU WIN!"

	if a.PC() > 0xE000 {
		return nil, fmt.Errorf("bank $9E overflowed $E000 (PC=$%04X)", a.PC())
	}

	// =========================================================================
	// BANK $9F ($E000-$FFFF): Reset, Main Loop, NMI, Scanline IRQ, Scrolling Streamers
	// =========================================================================
	a.Org(0xE000, 0xFF)

	a.Label("reset")
	a.SEI()
	a.CLD()
	a.LDAImm(0x40); a.STAAbs(0x4017) // disable APU frame IRQ
	a.LDXImm(0xFF); a.TXS()
	a.LDAImm(0x00)
	a.STAAbs(0x2000) // NMI off
	a.STAAbs(0x2001) // Rendering off
	a.STAAbs(0x4010) // DMC off
	a.STAAbs(0x5204) // MMC5 IRQ off

	// Wait 2 VBlanks for PPU warmup
	a.BITAbs(0x2002)
	a.Label("vb1"); a.BITAbs(0x2002); a.BPL("vb1")
	a.Label("vb2"); a.BITAbs(0x2002); a.BPL("vb2")

	// Clear zero page & OAM shadow ($0200)
	a.LDXImm(0)
	a.Label("clr_ram")
	a.LDAImm(0); a.STAZPX(0x00)
	a.LDAImm(0xFE); a.STAAbsX(0x0200)
	a.INX(); a.BNE("clr_ram")

	// Configure MMC5 registers!
	a.LDAImm(0x03); a.STAAbs(0x5100) // PRG Mode 3 (8KB banks)
	a.LDAImm(0x03); a.STAAbs(0x5101) // CHR Mode 3 (1KB sprite banks)
	a.LDAImm(0x02); a.STAAbs(0x5104) // ExRAM CPU R/W during init
	a.LDAImm(0x00); a.STAAbs(0x5105) // SINGLE-SCREEN MIRRORING (all 4 nametables -> CIRAM page 0!)
	a.LDAImm(0x00); a.STAAbs(0x5130) // Upper CHR bits = 0

	// PRG banks: $8000=view 0 ($80), $A000=Data ($90), $C000=Engine ($9E)
	a.LDAImm(0x80); a.STAAbs(0x5114)
	a.LDAImm(0x90); a.STAAbs(0x5115)
	a.LDAImm(0x9E); a.STAAbs(0x5116)

	// Sprite 1KB CHR banks ($5120-$5125)
	a.LDAImm(SpriteBankBillyBase + 4); a.STAAbs(0x5120)
	a.LDAImm(SpriteBankFoxBase + 4); a.STAAbs(0x5121)
	a.LDAImm(SpriteBankItems); a.STAAbs(0x5122)
	a.LDAImm(SpriteBankCritters); a.STAAbs(0x5123)
	a.LDAImm(SpriteBankHUD); a.STAAbs(0x5124)
	a.LDAImm(SpriteBankBanner); a.STAAbs(0x5125)

	// Load BG & Sprite palettes ($3F00-$3F1F)
	a.BITAbs(0x2002)
	a.LDAImm(0x3F); a.STAAbs(0x2006)
	a.LDAImm(0x00); a.STAAbs(0x2006)
	a.LDXImm(0)
	a.Label("pal_loop")
	a.LDAAbsXL("paletteData")
	a.STAAbs(0x2007)
	a.INX(); a.CPXImm(32); a.BNE("pal_loop")

	// Enable APU Pulse 1, Pulse 2, Triangle, Noise
	a.LDAImm(0x0F); a.STAAbs(0x4015)

	// Initialize Title Screen: Billy standing in sunny South Meadow on orbiting island
	a.JSR("startGame")
	a.LDAImm(0); a.STAZP(zpGameState)
	a.LDAImm(0); a.STAZP(zpViewDirty)
	a.JSR("uploadViewport")

	// Switch ExRAM to ExGraph mode ($01) and enable NMI + rendering!
	a.LDAImm(0x01); a.STAAbs(0x5104)
	a.BITAbs(0x2002)
	a.LDAImm(0xA0); a.STAAbs(0x2000) // NMI ON, 8x16 sprites ($20), BG $0000
	a.LDAZP(zpCamX); a.STAAbs(0x2005)
	a.LDAZP(zpCamY); a.STAAbs(0x2005)
	a.LDAImm(0x1C); a.STAAbs(0x2001) // BG ON + Sprites ON + left-8px BG mask

	// --- Main 60Hz Game Loop ---
	a.Label("mainLoop")
	a.LDAZP(zpNMIReady)
	a.BEQ("mainLoop")
	a.LDAImm(0); a.STAZP(zpNMIReady)

	a.INCZP(zpFrameLo)
	a.BNE("ml_no_hi")
	a.INCZP(zpFrameHi)
	a.Label("ml_no_hi")

	a.JSR("readControllers")

	a.LDAZP(zpGameState)
	a.BEQ("ml_title")
	a.CMPImm(1)
	a.BEQ("ml_playing")

	// Victory state: gentle orbit, press START to play again
	a.LDAZP(zpPad1New); a.ANDImm(btnStart)
	a.BEQ("ml_vic_orb")
	a.JSR("startGame")
	a.JMP("ml_render")
	a.Label("ml_vic_orb")
	a.LDAZP(zpFrameLo); a.ANDImm(0x1F); a.BNE("ml_render")
	a.INCZP(zpViewIdx); a.LDAZP(zpViewIdx); a.ANDImm(0x0F); a.STAZP(zpViewIdx)
	a.LDAImm(1); a.STAZP(zpViewDirty); a.STAZP(zpSnapCam)
	a.JSR("updateCameraFollow")
	a.JMP("ml_render")

	a.Label("ml_title")
	a.LDAZP(zpPad1New); a.ANDImm(btnStart | btnA)
	a.BEQ("ml_title_orb")
	a.JSR("startGame")
	a.JMP("ml_render")
	a.Label("ml_title_orb")
	// Gentle auto-orbit on title screen every 32 frames
	a.LDAZP(zpFrameLo); a.ANDImm(0x1F); a.BNE("ml_render")
	a.INCZP(zpViewIdx); a.LDAZP(zpViewIdx); a.ANDImm(0x0F); a.STAZP(zpViewIdx)
	a.LDAImm(1); a.STAZP(zpViewDirty); a.STAZP(zpSnapCam)
	a.JSR("updateCameraFollow")
	a.JMP("ml_render")

	a.Label("ml_playing")
	a.JSR("updatePlaying")

	a.Label("ml_render")
	a.JSR("renderSprites")
	a.JMP("mainLoop")

	// --- MMC5 Scanline IRQ Handler (fires at scanline 15: turns BG ON for scrolling 3D playfield!) ---
	a.Label("irqHandler")
	a.PHA()
	a.LDAAbs(0x5204) // acknowledge MMC5 scanline IRQ
	a.LDAImm(0x1C)   // BG ON + Sprites ON + left-8px BG mask (eliminates horizontal scroll wrap seam!)
	a.STAAbs(0x2001)
	a.PLA()
	a.RTI()

	// --- NMI Handler: OAM DMA, incremental 2D scroll streaming or full view upload, PPU scroll, Audio ---
	a.Label("nmiHandler")
	a.PHA(); a.TXA(); a.PHA(); a.TYA(); a.PHA()

	// 1. OAM DMA ($0200 -> PPU OAM)
	a.LDAImm(0x00); a.STAAbs(0x2003)
	a.LDAImm(0x02); a.STAAbs(0x4014)

	// 2. Update Billy & Fox 1KB sprite scale banks
	a.LDAZP(zpBillyScale); a.CLC(); a.ADCImm(SpriteBankBillyBase); a.STAAbs(0x5120)
	a.LDAZP(zpFoxScale); a.CLC(); a.ADCImm(SpriteBankFoxBase); a.STAAbs(0x5121)

	// 3. Full viewport upload (on camera angle change) OR fast incremental row/column streaming!
	a.LDAZP(zpViewDirty)
	a.BEQ("nmi_stream")
	a.LDAImm(0); a.STAZP(zpViewDirty); a.STAZP(zpStreamFlags)
	a.LDAImm(0x20); a.STAAbs(0x2000) // Disable NMI during full viewport upload (prevents re-entry!)
	a.LDAImm(0x00); a.STAAbs(0x2001) // Rendering off briefly for full 32x30 upload
	a.JSR("uploadViewport")
	a.LDAImm(0x01); a.STAAbs(0x5104)
	a.BITAbs(0x2002)
	a.Label("uv_wait_vb")
	a.BITAbs(0x2002)
	a.BPL("uv_wait_vb")
	a.JMP("nmi_scroll")

	a.Label("nmi_stream")
	a.LDAZP(zpStreamFlags)
	a.BEQ("nmi_scroll")
	a.LDAImm(0x02); a.STAAbs(0x5104) // ExRAM CPU R/W during VBlank streaming
	a.LDAZP(zpStreamFlags); a.ANDImm(0x01)
	a.BEQ("nmi_str_row")
	a.JSR("streamColumn")
	a.LDAZP(zpStreamFlags); a.ANDImm(0xFE); a.STAZP(zpStreamFlags)
	a.JMP("nmi_str_done")
	a.Label("nmi_str_row")
	a.JSR("streamRow")
	a.LDAZP(zpStreamFlags); a.ANDImm(0xFD); a.STAZP(zpStreamFlags)
	a.Label("nmi_str_done")
	a.LDAImm(0x01); a.STAAbs(0x5104) // Restore ExGraph mode!

	// 4. Set PPU hardware 2D scroll & keep BG+Sprites ON!
	a.Label("nmi_scroll")
	a.BITAbs(0x2002)
	a.LDAImm(0xA0); a.STAAbs(0x2000) // NMI ON, 8x16 sprites, +1 inc, nametable $2000
	a.LDAZP(zpCamX); a.STAAbs(0x2005)
	a.LDAZP(zpCamY); a.STAAbs(0x2005) // camY in 0..136 < 240, directly valid PPU Y scroll!
	a.LDAImm(0x1C); a.STAAbs(0x2001) // BG ON + Sprites ON + left-8px BG mask

	// 5. Tick 60Hz APU audio
	a.JSR("updateAudio")

	a.LDAImm(1); a.STAZP(zpNMIReady)
	a.PLA(); a.TAY(); a.PLA(); a.TAX(); a.PLA()
	a.RTI()

	// --- readControllers ---
	a.Label("readControllers")
	a.LDAZP(zpPad1); a.STAZP(zpPad1Prev)
	a.LDAImm(1); a.STAAbs(0x4016)
	a.LDAImm(0); a.STAAbs(0x4016)
	a.LDXImm(8)
	a.Label("rc_p1")
	a.LDAAbs(0x4016); a.LSRA(); a.ROLZP(zpPad1); a.DEX(); a.BNE("rc_p1")
	a.LDXImm(8)
	a.Label("rc_p2")
	a.LDAAbs(0x4017); a.LSRA(); a.ROLZP(zpPad2); a.DEX(); a.BNE("rc_p2")
	a.LDAZP(zpPad1Prev); a.EORImm(0xFF); a.ANDZP(zpPad1); a.STAZP(zpPad1New)
	a.RTS()

	// --- streamRow: writes 32 tiles + 32 ExRAM bytes for worldRow=zpStreamRowW into ntRow=zpStreamRowN ---
	// Caller has $5104 = $02 and view bank active in $5114.
	a.Label("streamRow")
	// Caller ensures PPU +1 increment is active
	// PPU dest = $2000 + ntRow*32
	a.LDXZP(zpStreamRowN)
	a.BITAbs(0x2002)
	a.LDAAbsX(AddrNTRowHi); a.CLC(); a.ADCImm(0x20); a.STAAbs(0x2006)
	a.LDAAbsX(AddrNTRowLo); a.STAAbs(0x2006)
	// ExRAM dest ptr2 = $5C00 + ntRow*32
	a.LDAAbsX(AddrNTRowLo); a.STAZP(zpPtr2Lo)
	a.LDAAbsX(AddrNTRowHi); a.CLC(); a.ADCImm(0x5C); a.STAZP(zpPtr2Hi)

	// Source tile base = $8000 + worldRow*64 (+32 for first chunk ntCol 0..leftCol)
	a.LDXZP(zpStreamRowW)
	a.LDAAbsX(AddrWorldRowLo); a.CLC(); a.ADCImm(32); a.STAZP(zpPtrLo)
	a.LDAAbsX(AddrWorldRowHi); a.CLC(); a.ADCImm(0x80); a.STAZP(zpPtrHi)

	a.LDYImm(0)
	a.Label("sr_nt1")
	a.LDAIndY(zpPtrLo)
	a.STAAbs(0x2007)
	a.CPYZP(zpLeftCol)
	a.BEQ("sr_nt2_start")
	a.INY()
	a.BNE("sr_nt1")

	a.Label("sr_nt2_start")
	a.LDAAbsX(AddrWorldRowLo); a.STAZP(zpPtrLo) // restore base + 0
	a.INY()
	a.Label("sr_nt2")
	a.CPYImm(32)
	a.BEQ("sr_ex")
	a.LDAIndY(zpPtrLo)
	a.STAAbs(0x2007)
	a.INY()
	a.BNE("sr_nt2")

	// Write 32 ExRAM bytes (src = $8C00 + worldRow*64)
	a.Label("sr_ex")
	a.LDXZP(zpStreamRowW)
	a.LDAAbsX(AddrWorldRowLo); a.CLC(); a.ADCImm(32); a.STAZP(zpPtrLo)
	a.LDAAbsX(AddrWorldRowHi); a.CLC(); a.ADCImm(0x8C); a.STAZP(zpPtrHi)

	a.LDYImm(0)
	a.Label("sr_ex1")
	a.LDAIndY(zpPtrLo)
	a.STAIndY(zpPtr2Lo)
	a.CPYZP(zpLeftCol)
	a.BEQ("sr_ex2_start")
	a.INY()
	a.BNE("sr_ex1")

	a.Label("sr_ex2_start")
	a.LDAAbsX(AddrWorldRowLo); a.STAZP(zpPtrLo) // restore base + 0
	a.INY()
	a.Label("sr_ex2")
	a.CPYImm(32)
	a.BEQ("sr_done")
	a.LDAIndY(zpPtrLo)
	a.STAIndY(zpPtr2Lo)
	a.INY()
	a.BNE("sr_ex2")
	a.Label("sr_done")
	a.RTS()

	// --- streamColumn: writes 30 tiles + 30 ExRAM bytes for worldCol=zpStreamColW into ntCol=zpStreamNT ---
	// Caller has $5104 = $02 and view bank active in $5114.
	a.Label("streamColumn")
	// PPU +32 vertical increment!
	a.LDAImm(0xA4); a.STAAbs(0x2000)
	a.BITAbs(0x2002)
	a.LDAImm(0x20); a.STAAbs(0x2006)
	a.LDAZP(zpStreamNT); a.STAAbs(0x2006)

	// Fast 2-chunk column copy (no per-row table lookups! ~1,150 cycles total):
	// Chunk 1: ntRow = 0..topRow -> worldRow = 30..30+topRow (base = $8000 + 30*64 = $8780)
	a.LDAImm(0x80); a.ORAZP(zpStreamColW); a.STAZP(zpPtrLo)
	a.LDAImm(0x87); a.STAZP(zpPtrHi)
	a.LDXImm(0)
	a.LDYImm(0)
	a.Label("sc_nt1")
	a.LDAIndY(zpPtrLo)
	a.STAAbs(0x2007)
	a.LDAZP(zpPtrLo); a.CLC(); a.ADCImm(64); a.STAZP(zpPtrLo)
	a.BCC("sc_nt1_nc"); a.INCZP(zpPtrHi); a.Label("sc_nt1_nc")
	a.CPXZP(zpTopRow)
	a.BEQ("sc_nt2_init")
	a.INX()
	a.BNE("sc_nt1")
	// Chunk 2: ntRow = topRow+1..29 -> worldRow = topRow+1..29
	a.Label("sc_nt2_init")
	a.INX()
	a.LDAAbsX(AddrWorldRowLo); a.ORAZP(zpStreamColW); a.STAZP(zpPtrLo)
	a.LDAAbsX(AddrWorldRowHi); a.CLC(); a.ADCImm(0x80); a.STAZP(zpPtrHi)
	a.Label("sc_nt2")
	a.CPXImm(30)
	a.BEQ("sc_ex_init")
	a.LDAIndY(zpPtrLo)
	a.STAAbs(0x2007)
	a.LDAZP(zpPtrLo); a.CLC(); a.ADCImm(64); a.STAZP(zpPtrLo)
	a.BCC("sc_nt2_nc"); a.INCZP(zpPtrHi); a.Label("sc_nt2_nc")
	a.INX()
	a.BNE("sc_nt2")

	// Fast 2-chunk ExRAM copy ($8C00 + 30*64 = $9380 -> $5C00 + ntCol, stride +32)
	a.Label("sc_ex_init")
	a.LDAImm(0x80); a.ORAZP(zpStreamColW); a.STAZP(zpPtrLo)
	a.LDAImm(0x93); a.STAZP(zpPtrHi)
	a.LDAZP(zpStreamNT); a.STAZP(zpPtr2Lo)
	a.LDAImm(0x5C); a.STAZP(zpPtr2Hi)
	a.LDXImm(0)
	a.Label("sc_ex1")
	a.LDAIndY(zpPtrLo)
	a.STAIndY(zpPtr2Lo)
	a.LDAZP(zpPtrLo); a.CLC(); a.ADCImm(64); a.STAZP(zpPtrLo)
	a.BCC("sc_ex1_nc"); a.INCZP(zpPtrHi); a.Label("sc_ex1_nc")
	a.LDAZP(zpPtr2Lo); a.CLC(); a.ADCImm(32); a.STAZP(zpPtr2Lo)
	a.BCC("sc_ex1_dnc"); a.INCZP(zpPtr2Hi); a.Label("sc_ex1_dnc")
	a.CPXZP(zpTopRow)
	a.BEQ("sc_ex2_init")
	a.INX()
	a.BNE("sc_ex1")
	a.Label("sc_ex2_init")
	a.INX()
	a.LDAAbsX(AddrWorldRowLo); a.ORAZP(zpStreamColW); a.STAZP(zpPtrLo)
	a.LDAAbsX(AddrWorldRowHi); a.CLC(); a.ADCImm(0x8C); a.STAZP(zpPtrHi)
	a.Label("sc_ex2")
	a.CPXImm(30)
	a.BEQ("sc_ex_done")
	a.LDAIndY(zpPtrLo)
	a.STAIndY(zpPtr2Lo)
	a.LDAZP(zpPtrLo); a.CLC(); a.ADCImm(64); a.STAZP(zpPtrLo)
	a.BCC("sc_ex2_nc"); a.INCZP(zpPtrHi); a.Label("sc_ex2_nc")
	a.LDAZP(zpPtr2Lo); a.CLC(); a.ADCImm(32); a.STAZP(zpPtr2Lo)
	a.BCC("sc_ex2_dnc"); a.INCZP(zpPtr2Hi); a.Label("sc_ex2_dnc")
	a.INX()
	a.BNE("sc_ex2")
	a.Label("sc_ex_done")

	a.LDAImm(0xA0); a.STAAbs(0x2000) // Restore +1 increment
	a.RTS()

	// --- uploadViewport: uploads full 32x30 nametable + ExRAM for (zpViewIdx, zpCamX, zpCamY) ---
	// Caller has PPUMASK = 0.
	a.Label("uploadViewport")
	a.LDAImm(0x02); a.STAAbs(0x5104)
	a.LDAZP(zpViewIdx); a.ORAImm(0x80); a.STAAbs(0x5114) // 1 full 64x48 view per 8KB bank ($80..$8F)!

	a.LDAZP(zpCamX); a.LSRA(); a.LSRA(); a.LSRA(); a.STAZP(zpLeftCol)
	a.LDAZP(zpCamY); a.LSRA(); a.LSRA(); a.LSRA(); a.STAZP(zpTopRow)

	// Stream all 30 rows (ntRow = 0..29)
	a.LDAImm(0); a.STAZP(zpStreamRowN)
	a.Label("uv_loop")
	a.LDAZP(zpStreamRowN)
	a.CMPZP(zpTopRow)
	a.BCC("uv_w30")
	a.BEQ("uv_w30")
	a.JMP("uv_wgo")
	a.Label("uv_w30")
	a.CLC(); a.ADCImm(30)
	a.Label("uv_wgo")
	a.STAZP(zpStreamRowW)
	a.JSR("streamRow")
	a.INCZP(zpStreamRowN)
	a.LDAZP(zpStreamRowN); a.CMPImm(30); a.BNE("uv_loop")
	a.RTS()

	// --- Palette data ($3F00-$3F1F) ---
	a.Label("paletteData")
	for p := 0; p < 4; p++ {
		a.Bytes(BGPalettes[p][0], BGPalettes[p][1], BGPalettes[p][2], BGPalettes[p][3])
	}
	for p := 0; p < 4; p++ {
		a.Bytes(SpritePalettes[p][0], SpritePalettes[p][1], SpritePalettes[p][2], SpritePalettes[p][3])
	}

	if a.PC() > 0xFFFA {
		return nil, fmt.Errorf("bank $9F overflowed $FFFA (PC=$%04X)", a.PC())
	}

	// Hardware Vectors ($FFFA-$FFFF)
	a.Org(0xFFFA, 0xFF)
	a.WordLabel("nmiHandler")
	a.WordLabel("reset")
	a.WordLabel("irqHandler")

	return a.Resolve()
}
