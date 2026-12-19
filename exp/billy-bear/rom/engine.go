package rom

import "fmt"

// Zero-page variable layout ($00-$7F)
const (
	zpNMIReady   = 0x00 // set to 1 by NMI
	zpFrameLo    = 0x01 // frame counter
	zpFrameHi    = 0x02
	zpPad1       = 0x03 // Controller 1 held bits (A,B,Sel,Start,Up,Down,Left,Right -> bit7..bit0)
	zpPad1Prev   = 0x04
	zpPad1New    = 0x05 // newly pressed this frame
	zpPad2       = 0x06 // Controller 2 held bits (used for direct Q/E & mobile CAM CCW/CW)
	zpGameState  = 0x07 // 0=Title, 1=Playing, 2=Victory
	zpViewIdx    = 0x08 // 0..31 current camera angle
	zpViewDirty  = 0x09 // 1 = upload new 3D view in NMI
	zpHUDDirty   = 0x0A // 1 = upload HUD in NMI
	zpCamDelay   = 0x0B // throttle continuous camera orbit

	// Billy Bear 3D state
	zpBillyX     = 0x10 // 0..255 (128 = 0.0)
	zpBillyZ     = 0x11 // 0..255 (128 = 0.0)
	zpBillyY     = 0x12 // 0..127 (elevation in game units)
	zpBillyGndY  = 0x13 // terrain height under Billy
	zpBillyVY    = 0x14 // signed vertical velocity (sub-pixel/frame)
	zpBillyAir   = 0x15 // 1 if airborne
	zpBillyBelly = 0x16 // 1 if belly-bouncing in midair
	zpBillyFace  = 0x17 // 0 = right, 1 = left (OAM H-flip)
	zpBillyWalk  = 0x18 // walk anim counter
	zpBillyIdle  = 0x19 // idle counter (triggers upside-down map at >= 90)
	zpBillyPan   = 0x1A // frying-pan swing timer (>0 = swinging)
	zpBillyHurt  = 0x1B // hurt/invuln timer (>0 = flashing, >35 = hat-pop pose)
	zpBillyScale = 0x1C // 0..7 current sprite scale for $5120
	zpBillyHP    = 0x1D // 1..3 hearts
	zpHoneyCount = 0x1E // 0..6 collected
	zpHoneyMask  = 0x1F // bitmask of collected honeycombs (bits 0..5)

	// Score (0..9999 stored as 4 decimal digits for instant HUD rendering)
	zpScore0     = 0x20 // thousands
	zpScore1     = 0x21 // hundreds
	zpScore2     = 0x22 // tens
	zpScore3     = 0x23 // ones

	// Sterling Fox 3D state
	zpFoxX       = 0x24
	zpFoxZ       = 0x25
	zpFoxY       = 0x26
	zpFoxWay     = 0x27 // 0..3 current patrol waypoint
	zpFoxStun    = 0x28 // >0 = bonked/dizzy timer
	zpFoxScale   = 0x29 // 0..7 current sprite scale for $5121
	zpFoxFace    = 0x2A

	// 3 Forest Critters (3 bytes each)
	zpCritX      = 0x2C // $2C,$2D,$2E
	zpCritZ      = 0x2F // $2F,$30,$31
	zpCritStun   = 0x32 // $32,$33,$34
	zpCritDir    = 0x35 // $35,$36,$37

	// 3D Projection & math scratch
	zpProjX      = 0x40
	zpProjY      = 0x41
	zpProjZ      = 0x42
	zpScrX       = 0x43
	zpScrY       = 0x44
	zpProjDepth  = 0x45
	zpProjScale  = 0x46
	zpDX         = 0x47
	zpDZ         = 0x48
	zpDY         = 0x49
	zpRX         = 0x4A
	zpRZ         = 0x4B
	zpCY         = 0x4C
	zpMulA       = 0x4D
	zpMulB       = 0x4E
	zpMulSign    = 0x4F

	// Pointers & loop temps
	zpPtrLo      = 0x50
	zpPtrHi      = 0x51
	zpPtr2Lo     = 0x52
	zpPtr2Hi     = 0x53
	zpOAMIdx     = 0x54 // current OAM byte offset ($00..$FC)
	zpTmp0       = 0x55
	zpTmp1       = 0x56
	zpTmp2       = 0x57
	zpTmp3       = 0x58
	zpTmp4       = 0x59
	zpTmp5       = 0x5A
	zpLoopIdx    = 0x5B // preserved across project3D / addScoreDigit
	zpPoseBase   = 0x5C // preserved across emitOAMChecked

	// Audio state
	zpMusicTimer = 0x60
	zpMusicStep  = 0x61
	zpSFXTimer   = 0x62
	zpSFXType    = 0x63 // 1=jump, 2=pan, 3=honey, 4=hurt, 5=bonk, 6=cam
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
	// BANK $9E ($C000-$DFFF): Math, 3D Projection, Gameplay, Sprite Renderer, Audio
	// =========================================================================

	// --- mulS7: signed(zpMulA) * signed(zpMulB) >> 7 -> A (signed) ---
	// Uses MMC5 hardware multiplier $5205/$5206!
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
	// Product in $5205 (lo), $5206 (hi). Shift left 1 -> hi becomes (prod >> 7)!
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

	// --- mulSU6: signed(zpMulA) * unsigned(zpMulB) >> 6 -> A (signed) ---
	a.Label("mulSU6")
	a.LDAZP(zpMulA)
	a.STAZP(zpMulSign)
	a.BPL("mulSU6_pos")
	a.EORImm(0xFF)
	a.CLC()
	a.ADCImm(1)
	a.Label("mulSU6_pos")
	a.STAAbs(0x5205)
	a.LDAZP(zpMulB)
	a.STAAbs(0x5206)
	// Shift 16-bit product left 2 -> hi becomes (prod >> 6)
	a.LDAAbs(0x5205)
	a.STAZP(zpTmp5)
	a.LDAAbs(0x5206)
	a.ASLZP(zpTmp5)
	a.ROLA()
	a.ASLZP(zpTmp5)
	a.ROLA()
	a.BITZP(zpMulSign)
	a.BPL("mulSU6_done")
	a.EORImm(0xFF)
	a.CLC()
	a.ADCImm(1)
	a.Label("mulSU6_done")
	a.RTS()

	// --- sampleHeight: given X=gameX, Y=gameZ -> A=heightmap value (0=water, >0=land) ---
	// Index = (Y>>2)*64 + (X>>2) in $A000-$AFFF.
	a.Label("sampleHeight")
	a.TYA()
	a.LSRA(); a.LSRA() // zi = 0..63
	a.STAZP(zpTmp0)
	// hi = $A0 + (zi >> 2), lo = ((zi & 3) << 6) | (X >> 2)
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

	// --- project3D: projects (zpProjX, zpProjY, zpProjZ) -> (zpScrX, zpScrY, zpProjDepth, zpProjScale) ---
	a.Label("project3D")
	// dx = projX - 128, dz = projZ - 128, dy = projY - 17
	a.LDAZP(zpProjX)
	a.SEC()
	a.SBCImm(128)
	a.STAZP(zpDX)
	a.LDAZP(zpProjZ)
	a.SEC()
	a.SBCImm(128)
	a.STAZP(zpDZ)
	a.LDAZP(zpProjY)
	a.SEC()
	a.SBCImm(17)
	a.STAZP(zpDY)

	// Load cosT & sinT for current viewIdx
	a.LDXZP(zpViewIdx)
	a.LDAAbsX(AddrCosTable)
	a.STAZP(zpTmp2) // cosT
	a.LDAAbsX(AddrSinTable)
	a.STAZP(zpTmp3) // sinT

	// rx = mulS7(dx, cosT) - mulS7(dz, sinT)
	a.LDAZP(zpDX); a.STAZP(zpMulA)
	a.LDAZP(zpTmp2); a.STAZP(zpMulB)
	a.JSR("mulS7")
	a.STAZP(zpTmp4)
	a.LDAZP(zpDZ); a.STAZP(zpMulA)
	a.LDAZP(zpTmp3); a.STAZP(zpMulB)
	a.JSR("mulS7")
	a.STAZP(zpTmp5)
	a.LDAZP(zpTmp4)
	a.SEC()
	a.SBCZP(zpTmp5)
	a.STAZP(zpRX)

	// rz = mulS7(dx, sinT) + mulS7(dz, cosT)
	a.LDAZP(zpDX); a.STAZP(zpMulA)
	a.LDAZP(zpTmp3); a.STAZP(zpMulB)
	a.JSR("mulS7")
	a.STAZP(zpTmp4)
	a.LDAZP(zpDZ); a.STAZP(zpMulA)
	a.LDAZP(zpTmp2); a.STAZP(zpMulB)
	a.JSR("mulS7")
	a.CLC()
	a.ADCZP(zpTmp4)
	a.STAZP(zpRZ)

	// depthByte = 131 - (mulS7(rz, 75) + mulS7(dy, 32))
	a.LDAZP(zpRZ); a.STAZP(zpMulA)
	a.LDAImm(75); a.STAZP(zpMulB)
	a.JSR("mulS7")
	a.STAZP(zpTmp4)
	a.LDAZP(zpDY); a.STAZP(zpMulA)
	a.LDAImm(32); a.STAZP(zpMulB)
	a.JSR("mulS7")
	a.CLC()
	a.ADCZP(zpTmp4)
	a.STAZP(zpTmp5)
	a.LDAImm(131)
	a.SEC()
	a.SBCZP(zpTmp5)
	// Clamp depthByte >= 48
	a.CMPImm(48)
	a.BCS("proj_d_ok")
	a.LDAImm(48)
	a.Label("proj_d_ok")
	a.STAZP(zpProjDepth)

	// Lookup invDepth & scale
	a.TAX()
	a.LDAAbsX(AddrScaleTable)
	a.STAZP(zpProjScale)
	a.LDAAbsX(AddrInvDepthTable)
	a.STAZP(zpTmp4) // invDepth

	// scrX = 128 + mulSU6(rx, invDepth)
	a.LDAZP(zpRX); a.STAZP(zpMulA)
	a.LDAZP(zpTmp4); a.STAZP(zpMulB)
	a.JSR("mulSU6")
	a.CLC()
	a.ADCImm(128)
	a.STAZP(zpScrX)

	// cy = mulS7(dy, 118) - mulS7(rz, 50)
	a.LDAZP(zpDY); a.STAZP(zpMulA)
	a.LDAImm(118); a.STAZP(zpMulB)
	a.JSR("mulS7")
	a.STAZP(zpTmp5)
	a.LDAZP(zpRZ); a.STAZP(zpMulA)
	a.LDAImm(50); a.STAZP(zpMulB)
	a.JSR("mulS7")
	a.STAZP(zpTmp0)
	a.LDAZP(zpTmp5)
	a.SEC()
	a.SBCZP(zpTmp0)
	a.STAZP(zpCY)

	// scrY = 128 - mulSU6(cy, invDepth)
	a.LDAZP(zpCY); a.STAZP(zpMulA)
	a.LDAZP(zpTmp4); a.STAZP(zpMulB)
	a.JSR("mulSU6")
	a.STAZP(zpTmp0)
	a.LDAImm(128)
	a.SEC()
	a.SBCZP(zpTmp0)
	a.STAZP(zpScrY)
	a.RTS()

	// --- emitOAMChecked: emits one 8x16 OAM sprite IF not occluded by 3D terrain! ---
	// Inputs: zpTmp0=screenX, zpTmp1=screenY, zpTmp2=tileID, zpTmp3=attr, zpProjDepth=objDepth
	a.Label("emitOAMChecked")
	// Check OAM space
	a.LDXZP(zpOAMIdx)
	a.CPXImm(0xFC)
	a.BCC("emit_space_ok")
	a.RTS()
	a.Label("emit_space_ok")
	// Check vertical playfield bounds [16..230]
	a.LDAZP(zpTmp1)
	a.CMPImm(16)
	a.BCC("emit_skip")
	a.CMPImm(230)
	a.BCS("emit_skip")

	// Sample depth buffer at center of this 8x16 sprite: (x+4, y+8)
	// tileRow = ((y + 8) - 16) >> 3 = (y - 8) >> 3
	a.SEC()
	a.SBCImm(8)
	a.LSRA(); a.LSRA(); a.LSRA() // row 0..27
	a.CMPImm(28)
	a.BCC("emit_row_ok")
	a.LDAImm(27)
	a.Label("emit_row_ok")
	// Offset = row*32 + (x+4)>>3
	// hi = baseDepthHi + (row >> 3), lo = ((row & 7) << 5) | ((x+4)>>3)
	a.STAZP(zpTmp4)
	a.LSRA(); a.LSRA(); a.LSRA()
	a.STAZP(zpTmp5)
	// baseDepthHi: $88 if viewIdx even, $98 if viewIdx odd
	a.LDAZP(zpViewIdx)
	a.ANDImm(0x01)
	a.BEQ("emit_even")
	a.LDAImm(0x98)
	a.JMP("emit_set_hi")
	a.Label("emit_even")
	a.LDAImm(0x88)
	a.Label("emit_set_hi")
	a.CLC()
	a.ADCZP(zpTmp5)
	a.STAZP(zpPtrHi)

	a.LDAZP(zpTmp4)
	a.ANDImm(0x07)
	a.ASLA(); a.ASLA(); a.ASLA(); a.ASLA(); a.ASLA()
	a.STAZP(zpTmp5)
	a.LDAZP(zpTmp0)
	a.CLC()
	a.ADCImm(4)
	a.LSRA(); a.LSRA(); a.LSRA()
	a.ORAZP(zpTmp5)
	a.STAZP(zpPtrLo)

	a.LDYImm(0)
	a.LDAIndY(zpPtrLo) // bgDepth
	a.CLC()
	a.ADCImm(14) // tolerance so standing on slopes never self-occludes, while hills/trees occlude cleanly
	a.BCS("emit_visible") // overflow means bgDepth >= 248 (sky!) -> always visible
	a.CMPZP(zpProjDepth)
	a.BCC("emit_skip") // bgDepth + 8 < objDepth -> OCCLUDED behind hill/tree!

	a.Label("emit_visible")
	a.LDXZP(zpOAMIdx)
	a.LDAZP(zpTmp1)
	a.STAAbsX(0x0200) // Y
	a.LDAZP(zpTmp2)
	a.STAAbsX(0x0201) // Tile
	a.LDAZP(zpTmp3)
	a.STAAbsX(0x0202) // Attr
	a.LDAZP(zpTmp0)
	a.STAAbsX(0x0203) // X
	a.TXA()
	a.CLC()
	a.ADCImm(4)
	a.STAZP(zpOAMIdx)
	a.Label("emit_skip")
	a.RTS()

	// --- addScore: adds A (1..9) to tens or hundreds digit (X=2 for tens, X=1 for hundreds) ---
	a.Label("addScoreDigit")
	// Add A to zpScore0+X with decimal carry
	a.CLC()
	a.ADCZPX(zpScore0)
	a.Label("asd_loop")
	a.CMPImm(10)
	a.BCC("asd_store")
	a.SEC()
	a.SBCImm(10)
	a.STAZPX(zpScore0)
	a.DEX()
	a.BMI("asd_done")
	a.INCZPX(zpScore0)
	a.LDAZPX(zpScore0)
	a.JMP("asd_loop")
	a.Label("asd_store")
	a.STAZPX(zpScore0)
	a.Label("asd_done")
	a.LDAImm(1)
	a.STAZP(zpHUDDirty)
	a.RTS()

	// --- startGame: resets Billy, Honeycombs, Fox, Critters, Score ---
	a.Label("startGame")
	a.LDAImm(1)
	a.STAZP(zpGameState)
	// Billy starts near campsite (-0.18, 0.28) -> (110, 156)
	a.LDAImm(132); a.STAZP(zpBillyX)
	a.LDAImm(166); a.STAZP(zpBillyZ)
	a.LDXZP(zpBillyX); a.LDYZP(zpBillyZ)
	a.JSR("sampleHeight")
	a.STAZP(zpBillyGndY)
	a.STAZP(zpBillyY)
	a.LDAImm(0)
	a.STAZP(zpBillyVY)
	a.STAZP(zpBillyAir)
	a.STAZP(zpBillyBelly)
	a.STAZP(zpBillyIdle)
	a.STAZP(zpBillyPan)
	a.STAZP(zpBillyHurt)
	a.STAZP(zpHoneyCount)
	a.STAZP(zpHoneyMask)
	a.STAZP(zpScore0); a.STAZP(zpScore1); a.STAZP(zpScore2); a.STAZP(zpScore3)
	a.LDAImm(3); a.STAZP(zpBillyHP)
	a.LDAImm(0); a.STAZP(zpViewIdx)

	// Sterling Fox starts at waypoint 0
	a.LDAAbs(AddrFoxWayX); a.STAZP(zpFoxX)
	a.LDAAbs(AddrFoxWayZ); a.STAZP(zpFoxZ)
	a.LDAImm(1); a.STAZP(zpFoxWay)
	a.LDAImm(0); a.STAZP(zpFoxStun)

	// 3 Forest Critters
	a.LDXImm(2)
	a.Label("sg_crit")
	a.LDAAbsX(AddrCritInitX); a.STAZPX(zpCritX)
	a.LDAAbsX(AddrCritInitZ); a.STAZPX(zpCritZ)
	a.LDAImm(0); a.STAZPX(zpCritStun)
	a.LDAImm(1); a.STAZPX(zpCritDir)
	a.DEX()
	a.BPL("sg_crit")

	a.LDAImm(1)
	a.STAZP(zpViewDirty)
	a.STAZP(zpHUDDirty)
	a.RTS()

	// --- updatePlaying: handles camera orbit, Billy 3D physics, enemies, honeycombs ---
	a.Label("updatePlaying")
	// 1. Camera orbit: Select (Pad1) or Right (Pad2) -> CW; Select+Left (Pad1) or Left (Pad2) -> CCW
	a.LDAZP(zpCamDelay)
	a.BEQ("cam_ready")
	a.DECZP(zpCamDelay)
	a.JMP("cam_done")
	a.Label("cam_ready")
	// Check Pad2 Left (CCW) or Pad1 (Select + Left)
	a.LDAZP(zpPad2)
	a.ANDImm(btnLeft)
	a.BNE("cam_ccw")
	a.LDAZP(zpPad1)
	a.ANDImm(btnSelect | btnLeft)
	a.CMPImm(btnSelect | btnLeft)
	a.BEQ("cam_ccw")
	// Check Pad1 Select or Pad2 Right (CW)
	a.LDAZP(zpPad1)
	a.ANDImm(btnSelect)
	a.BNE("cam_cw")
	a.LDAZP(zpPad2)
	a.ANDImm(btnRight)
	a.BNE("cam_cw")
	a.JMP("cam_done")

	a.Label("cam_cw")
	a.INCZP(zpViewIdx)
	a.LDAZP(zpViewIdx)
	a.ANDImm(0x1F)
	a.STAZP(zpViewIdx)
	a.JMP("cam_changed")

	a.Label("cam_ccw")
	a.DECZP(zpViewIdx)
	a.LDAZP(zpViewIdx)
	a.ANDImm(0x1F)
	a.STAZP(zpViewIdx)

	a.Label("cam_changed")
	a.LDAImm(4); a.STAZP(zpCamDelay)
	a.LDAImm(1); a.STAZP(zpViewDirty); a.STAZP(zpHUDDirty)
	a.LDAImm(6); a.STAZP(zpSFXType)
	a.LDAImm(4); a.STAZP(zpSFXTimer)
	a.Label("cam_done")

	// 2. Camera-relative 3D movement for Billy Bear!
	// Input vector in camera plane: inR (-1,0,+1), inF (-1,0,+1)
	// World delta: dX = inR*cosT - inF*sinT, dZ = -inR*sinT - inF*cosT
	// (Note: Up = into screen = -camPos direction = (-sinT, -cosT)!)
	a.LDAImm(0)
	a.STAZP(zpTmp0) // inR
	a.STAZP(zpTmp1) // inF
	a.LDAZP(zpPad1)
	a.ANDImm(btnRight)
	a.BEQ("mv_no_r")
	a.LDAImm(2); a.STAZP(zpTmp0)
	a.LDAImm(0); a.STAZP(zpBillyFace)
	a.Label("mv_no_r")
	a.LDAZP(zpPad1)
	a.ANDImm(btnLeft)
	a.BEQ("mv_no_l")
	a.LDAImm(0xFE); a.STAZP(zpTmp0) // -2
	a.LDAImm(1); a.STAZP(zpBillyFace)
	a.Label("mv_no_l")
	a.LDAZP(zpPad1)
	a.ANDImm(btnUp)
	a.BEQ("mv_no_u")
	a.LDAImm(2); a.STAZP(zpTmp1)
	a.Label("mv_no_u")
	a.LDAZP(zpPad1)
	a.ANDImm(btnDown)
	a.BEQ("mv_no_d")
	// Only move toward camera if NOT holding Down in midair for belly-bounce
	a.LDAZP(zpBillyAir)
	a.BNE("mv_no_d")
	a.LDAImm(0xFE); a.STAZP(zpTmp1)
	a.Label("mv_no_d")

	// Check if moving
	a.LDAZP(zpTmp0)
	a.ORAZP(zpTmp1)
	a.BNE("mv_active")
	// Idle! Increment idle counter up to 120
	a.LDAZP(zpBillyIdle)
	a.CMPImm(120)
	a.BCS("mv_idle_cap")
	a.INCZP(zpBillyIdle)
	a.Label("mv_idle_cap")
	a.JMP("mv_done")

	a.Label("mv_active")
	a.LDAImm(0); a.STAZP(zpBillyIdle)
	a.INCZP(zpBillyWalk)

	// Rotate (inR, inF) by camera angle viewIdx
	// Scale by 64 so mulS7 gives ~1..2 game units per frame
	a.LDXZP(zpViewIdx)
	a.LDAAbsX(AddrCosTable); a.STAZP(zpTmp2) // cosT
	a.LDAAbsX(AddrSinTable); a.STAZP(zpTmp3) // sinT

	// Compute dX = (inR*cosT - inF*sinT) >> 7 (with inR/inF multiplied by 64 -> <<6)
	// Actually shift inR/inF left 5 (*32 -> 2*32=64 -> speed ~1.0 unit/frame, smooth!)
	a.LDAZP(zpTmp0)
	a.ASLA(); a.ASLA(); a.ASLA(); a.ASLA(); a.ASLA()
	a.STAZP(zpTmp0)
	a.LDAZP(zpTmp1)
	a.ASLA(); a.ASLA(); a.ASLA(); a.ASLA(); a.ASLA()
	a.STAZP(zpTmp1)

	// dX = mulS7(inR*32, cosT) - mulS7(inF*32, sinT)
	a.LDAZP(zpTmp0); a.STAZP(zpMulA)
	a.LDAZP(zpTmp2); a.STAZP(zpMulB)
	a.JSR("mulS7")
	a.STAZP(zpTmp4)
	a.LDAZP(zpTmp1); a.STAZP(zpMulA)
	a.LDAZP(zpTmp3); a.STAZP(zpMulB)
	a.JSR("mulS7")
	a.STAZP(zpTmp5)
	a.LDAZP(zpTmp4)
	a.SEC()
	a.SBCZP(zpTmp5)
	// Move every frame -> shift right 0 (speed ~1..1.5 units/frame = snappy!)
	a.CLC()
	a.ADCZP(zpBillyX)
	a.STAZP(zpDX) // candidate newX

	// dZ = -mulS7(inR*32, sinT) - mulS7(inF*32, cosT)
	a.LDAZP(zpTmp0); a.STAZP(zpMulA)
	a.LDAZP(zpTmp3); a.STAZP(zpMulB)
	a.JSR("mulS7")
	a.STAZP(zpTmp4)
	a.LDAZP(zpTmp1); a.STAZP(zpMulA)
	a.LDAZP(zpTmp2); a.STAZP(zpMulB)
	a.JSR("mulS7")
	a.CLC()
	a.ADCZP(zpTmp4)
	// Negate
	a.EORImm(0xFF)
	a.CLC()
	a.ADCImm(1)
	a.CLC()
	a.ADCZP(zpBillyZ)
	a.STAZP(zpDZ) // candidate newZ

	// Test heightmap at (newX, newZ): only allow walking onto land (height > 0)!
	a.LDXZP(zpDX)
	a.LDYZP(zpDZ)
	a.JSR("sampleHeight")
	a.BEQ("mv_try_x_only")
	a.STAZP(zpBillyGndY)
	a.LDAZP(zpDX); a.STAZP(zpBillyX)
	a.LDAZP(zpDZ); a.STAZP(zpBillyZ)
	a.JMP("mv_done")

	// Slide along shoreline: try X only, then Z only
	a.Label("mv_try_x_only")
	a.LDXZP(zpDX); a.LDYZP(zpBillyZ)
	a.JSR("sampleHeight")
	a.BEQ("mv_try_z_only")
	a.STAZP(zpBillyGndY)
	a.LDAZP(zpDX); a.STAZP(zpBillyX)
	a.JMP("mv_done")

	a.Label("mv_try_z_only")
	a.LDXZP(zpBillyX); a.LDYZP(zpDZ)
	a.JSR("sampleHeight")
	a.BEQ("mv_done")
	a.STAZP(zpBillyGndY)
	a.LDAZP(zpDZ); a.STAZP(zpBillyZ)

	a.Label("mv_done")

	// 3. Jump (A) & Belly-Bounce (Down in midair) & Gravity
	a.LDAZP(zpPad1New)
	a.ANDImm(btnA)
	a.BEQ("jmp_no_start")
	a.LDAZP(zpBillyAir)
	a.BNE("jmp_no_start")
	a.LDAImm(1); a.STAZP(zpBillyAir)
	a.LDAImm(0); a.STAZP(zpBillyBelly); a.STAZP(zpBillyIdle)
	a.LDAImm(7); a.STAZP(zpBillyVY)
	a.LDAImm(1); a.STAZP(zpSFXType)
	a.LDAImm(8); a.STAZP(zpSFXTimer)
	a.Label("jmp_no_start")

	// Belly-bounce activation if airborne & holding Down
	a.LDAZP(zpBillyAir)
	a.BEQ("phys_on_ground")
	a.LDAZP(zpPad1)
	a.ANDImm(btnDown)
	a.BEQ("phys_gravity")
	a.LDAImm(1); a.STAZP(zpBillyBelly)

	a.Label("phys_gravity")
	// Apply VY every 2 frames for smooth NES arc
	a.LDAZP(zpFrameLo)
	a.ANDImm(0x01)
	a.BNE("phys_done")
	a.LDAZP(zpBillyY)
	a.CLC()
	a.ADCZP(zpBillyVY)
	// Prevent underflow if negative
	a.BPL("phys_y_pos")
	a.LDAImm(0)
	a.Label("phys_y_pos")
	a.STAZP(zpBillyY)
	// Gravity: VY -= 1 (clamp >= -6)
	a.LDAZP(zpBillyVY)
	a.CMPImm(0xFA) // -6
	a.BEQ("phys_chk_land")
	a.DECZP(zpBillyVY)
	a.Label("phys_chk_land")
	// Did Billy land on terrain?
	a.LDAZP(zpBillyY)
	a.CMPZP(zpBillyGndY)
	a.BCS("phys_done")
	a.LDAZP(zpBillyGndY)
	a.STAZP(zpBillyY)
	// If belly-bouncing, rebound once slightly!
	a.LDAZP(zpBillyBelly)
	a.BEQ("phys_landed")
	a.LDAImm(0); a.STAZP(zpBillyBelly)
	a.LDAImm(4); a.STAZP(zpBillyVY) // fun belly rebound!
	a.LDAImm(5); a.STAZP(zpSFXType)
	a.LDAImm(6); a.STAZP(zpSFXTimer)
	a.JMP("phys_done")
	a.Label("phys_landed")
	a.LDAImm(0)
	a.STAZP(zpBillyAir)
	a.STAZP(zpBillyVY)
	a.JMP("phys_done")

	a.Label("phys_on_ground")
	a.LDAZP(zpBillyGndY)
	a.STAZP(zpBillyY)
	a.Label("phys_done")

	// 4. Frying-Pan Swing (B button)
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

	// Decrement hurt timer
	a.LDAZP(zpBillyHurt)
	a.BEQ("hurt_done")
	a.DECZP(zpBillyHurt)
	a.Label("hurt_done")

	// 5. Update Sterling Fox patrol & collision
	a.LDAZP(zpFoxStun)
	a.BEQ("fox_move")
	a.DECZP(zpFoxStun)
	a.JMP("fox_col_done")
	a.Label("fox_move")
	// Move every 3rd frame toward waypoint
	a.LDAZP(zpFrameLo)
	a.ANDImm(0x03)
	a.BNE("fox_col")
	a.LDXZP(zpFoxWay)
	a.LDAAbsX(AddrFoxWayX)
	a.CMPZP(zpFoxX)
	a.BEQ("fox_chk_z")
	a.BCC("fox_dec_x")
	a.INCZP(zpFoxX)
	a.LDAImm(0); a.STAZP(zpFoxFace)
	a.JMP("fox_chk_z")
	a.Label("fox_dec_x")
	a.DECZP(zpFoxX)
	a.LDAImm(1); a.STAZP(zpFoxFace)
	a.Label("fox_chk_z")
	a.LDXZP(zpFoxWay)
	a.LDAAbsX(AddrFoxWayZ)
	a.CMPZP(zpFoxZ)
	a.BEQ("fox_reached")
	a.BCC("fox_dec_z")
	a.INCZP(zpFoxZ)
	a.JMP("fox_col")
	a.Label("fox_dec_z")
	a.DECZP(zpFoxZ)
	a.JMP("fox_col")
	a.Label("fox_reached")
	a.LDAAbsX(AddrFoxWayX)
	a.CMPZP(zpFoxX)
	a.BNE("fox_col")
	a.INCZP(zpFoxWay)
	a.LDAZP(zpFoxWay)
	a.ANDImm(0x03)
	a.STAZP(zpFoxWay)

	a.Label("fox_col")
	// Distance check between Billy and Sterling Fox (< 14 units in X and Z)
	a.LDAZP(zpBillyX); a.SEC(); a.SBCZP(zpFoxX)
	a.BPL("fcol_x_pos"); a.EORImm(0xFF); a.CLC(); a.ADCImm(1)
	a.Label("fcol_x_pos")
	a.CMPImm(15); a.BCS("fox_col_done")
	a.LDAZP(zpBillyZ); a.SEC(); a.SBCZP(zpFoxZ)
	a.BPL("fcol_z_pos"); a.EORImm(0xFF); a.CLC(); a.ADCImm(1)
	a.Label("fcol_z_pos")
	a.CMPImm(15); a.BCS("fox_col_done")

	// Hit! If Billy is swinging frying pan OR belly-bouncing -> bonk Sterling Fox!
	a.LDAZP(zpBillyPan)
	a.ORAZP(zpBillyBelly)
	a.BEQ("fox_hurt_billy")
	a.LDAImm(90); a.STAZP(zpFoxStun)
	a.LDAImm(5); a.STAZP(zpSFXType); a.LDAImm(10); a.STAZP(zpSFXTimer)
	// Bounce Billy if belly-bouncing
	a.LDAZP(zpBillyBelly)
	a.BEQ("fox_score")
	a.LDAImm(6); a.STAZP(zpBillyVY)
	a.Label("fox_score")
	a.LDAImm(5); a.LDXImm(2); a.JSR("addScoreDigit") // +50 pts
	a.JMP("fox_col_done")

	a.Label("fox_hurt_billy")
	a.JSR("hurtBilly")
	a.Label("fox_col_done")

	// 6. Update 3 Forest Critters (patrol + pan/belly bonk + collision)
	a.LDXImm(2)
	a.Label("crit_loop")
	a.STXZP(zpTmp2)
	a.LDAZPX(zpCritStun)
	a.BEQ("crit_move")
	a.DECZPX(zpCritStun)
	a.JMP("crit_next")
	a.Label("crit_move")
	a.LDAZP(zpFrameLo)
	a.ANDImm(0x03)
	a.BNE("crit_col")
	// Oscillate X around initial X +/- 16
	a.LDAZPX(zpCritDir)
	a.BEQ("crit_left")
	a.INCZPX(zpCritX)
	a.LDAZPX(zpCritX)
	a.SEC()
	a.SBCZPX(zpCritDir) // unused, check against init+16
	a.LDAZPX(zpCritX)
	a.SEC()
	a.SBCAbsX(AddrCritInitX)
	a.CMPImm(16)
	a.BCC("crit_col")
	a.LDAImm(0); a.STAZPX(zpCritDir)
	a.JMP("crit_col")
	a.Label("crit_left")
	a.DECZPX(zpCritX)
	a.LDAAbsX(AddrCritInitX)
	a.SEC()
	a.SBCZPX(zpCritX)
	a.CMPImm(16)
	a.BCC("crit_col")
	a.LDAImm(1); a.STAZPX(zpCritDir)

	a.Label("crit_col")
	a.LDAZP(zpBillyX); a.SEC(); a.SBCZPX(zpCritX)
	a.BPL("ccol_xp"); a.EORImm(0xFF); a.CLC(); a.ADCImm(1)
	a.Label("ccol_xp")
	a.CMPImm(13); a.BCS("crit_next")
	a.LDAZP(zpBillyZ); a.SEC(); a.SBCZPX(zpCritZ)
	a.BPL("ccol_zp"); a.EORImm(0xFF); a.CLC(); a.ADCImm(1)
	a.Label("ccol_zp")
	a.CMPImm(13); a.BCS("crit_next")

	a.LDAZP(zpBillyPan)
	a.ORAZP(zpBillyBelly)
	a.BEQ("crit_hurt")
	a.LDAImm(80); a.STAZPX(zpCritStun)
	a.LDAImm(5); a.STAZP(zpSFXType); a.LDAImm(8); a.STAZP(zpSFXTimer)
	a.LDAImm(2); a.LDXImm(2); a.JSR("addScoreDigit") // +20 pts
	a.LDXZP(zpTmp2)
	a.JMP("crit_next")
	a.Label("crit_hurt")
	a.JSR("hurtBilly")
	a.LDXZP(zpTmp2)
	a.Label("crit_next")
	a.DEX()
	a.BMI("crit_done")
	a.JMP("crit_loop")
	a.Label("crit_done")

	// 7. Check 6 Golden Honeycombs collection!
	a.LDXImm(5)
	a.Label("honey_loop")
	// Check if already collected (bit X of zpHoneyMask)
	a.LDAImm(1)
	a.STAZP(zpTmp0)
	a.TXA()
	a.TAY()
	a.BEQ("honey_bit_done")
	a.Label("honey_bit_sh")
	a.ASLZP(zpTmp0)
	a.DEY()
	a.BNE("honey_bit_sh")
	a.Label("honey_bit_done")
	a.LDAZP(zpHoneyMask)
	a.ANDZP(zpTmp0)
	a.BNE("honey_next")

	// Proximity check (< 14 units in X and Z)
	a.LDAZP(zpBillyX); a.SEC(); a.SBCAbsX(AddrHoneyInitX)
	a.BPL("hcol_xp"); a.EORImm(0xFF); a.CLC(); a.ADCImm(1)
	a.Label("hcol_xp")
	a.CMPImm(14); a.BCS("honey_next")
	a.LDAZP(zpBillyZ); a.SEC(); a.SBCAbsX(AddrHoneyInitZ)
	a.BPL("hcol_zp"); a.EORImm(0xFF); a.CLC(); a.ADCImm(1)
	a.Label("hcol_zp")
	a.CMPImm(14); a.BCS("honey_next")

	// Collect Golden Honeycomb!
	a.LDAZP(zpHoneyMask)
	a.ORAZP(zpTmp0)
	a.STAZP(zpHoneyMask)
	a.INCZP(zpHoneyCount)
	a.LDAImm(3); a.STAZP(zpSFXType); a.LDAImm(14); a.STAZP(zpSFXTimer)
	a.STXZP(zpTmp2)
	a.LDAImm(1); a.LDXImm(1); a.JSR("addScoreDigit") // +100 pts!
	a.LDXZP(zpTmp2)
	// Victory if all 6 collected!
	a.LDAZP(zpHoneyCount)
	a.CMPImm(6)
	a.BCC("honey_next")
	a.LDAImm(2); a.STAZP(zpGameState)
	a.LDAImm(1); a.STAZP(zpViewDirty); a.STAZP(zpHUDDirty)
	a.RTS()
	a.Label("honey_next")
	a.DEX()
	a.BPL("honey_loop")
	a.RTS()

	// --- hurtBilly: hat-pop hurt, -1 HP, respawn if 0 ---
	a.Label("hurtBilly")
	a.LDAZP(zpBillyHurt)
	a.BNE("hb_ret")
	a.LDAImm(60); a.STAZP(zpBillyHurt)
	a.LDAImm(4); a.STAZP(zpSFXType); a.LDAImm(12); a.STAZP(zpSFXTimer)
	a.DECZP(zpBillyHP)
	a.LDAImm(1); a.STAZP(zpHUDDirty)
	a.LDAZP(zpBillyHP)
	a.BNE("hb_ret")
	// Respawn at campsite with 3 hearts (keep honeycombs so it stays fun!)
	a.LDAImm(3); a.STAZP(zpBillyHP)
	a.LDAImm(132); a.STAZP(zpBillyX)
	a.LDAImm(166); a.STAZP(zpBillyZ)
	a.Label("hb_ret")
	a.RTS()

	// --- renderSprites: projects & emits all 3D entities with shadows & depth occlusion! ---
	a.Label("renderSprites")
	// Clear OAM $0200-$02FF to $F8 (offscreen)
	a.LDXImm(0)
	a.LDAImm(0xF8)
	a.Label("rs_clr")
	a.STAAbsX(0x0200)
	a.INX()
	a.BNE("rs_clr")
	a.LDAImm(0); a.STAZP(zpOAMIdx)

	// 1. Billy Bear's Ground Shadow (projected at billyX, billyGndY, billyZ)
	a.LDAZP(zpBillyX); a.STAZP(zpProjX)
	a.LDAZP(zpBillyGndY); a.STAZP(zpProjY)
	a.LDAZP(zpBillyZ); a.STAZP(zpProjZ)
	a.JSR("project3D")
	// Emit ground shadow (Bank $F0 -> tiles $90..$96, SP3 palette = 3)
	a.LDAZP(zpScrX); a.SEC(); a.SBCImm(4); a.STAZP(zpTmp0)
	a.LDAZP(zpScrY); a.SEC(); a.SBCImm(13); a.STAZP(zpTmp1)
	a.LDAZP(zpProjScale); a.LSRA(); a.ASLA(); a.CLC(); a.ADCImm(0x90); a.STAZP(zpTmp2)
	a.LDAImm(0x03); a.STAZP(zpTmp3) // SP3 (black oval)
	a.JSR("emitOAMChecked")

	// 2. Billy Bear 16x32 scaled sprite (projected at billyX, billyY, billyZ)
	a.LDAZP(zpBillyX); a.STAZP(zpProjX)
	a.LDAZP(zpBillyY); a.STAZP(zpProjY)
	a.LDAZP(zpBillyZ); a.STAZP(zpProjZ)
	a.JSR("project3D")
	a.LDAZP(zpProjScale); a.STAZP(zpBillyScale) // selects 1KB bank $E0+scale in NMI!

	// Flash during hurt invuln
	a.LDAZP(zpBillyHurt)
	a.BEQ("rs_billy_pose")
	a.ANDImm(0x04)
	a.BEQ("rs_billy_pose")
	a.JMP("rs_billy_done")

	a.Label("rs_billy_pose")
	// Pick pose base tile ($00, $08, $10, $18, $20, $28)
	a.LDAZP(zpBillyHurt)
	a.CMPImm(30)
	a.BCC("pose_chk_pan")
	a.LDAImm(0x28); a.JMP("pose_set") // Pose 5: Hat-Pop Hurt!
	a.Label("pose_chk_pan")
	a.LDAZP(zpBillyPan)
	a.BEQ("pose_chk_air")
	a.LDAImm(0x18); a.JMP("pose_set") // Pose 3: Frying Pan Swing!
	a.Label("pose_chk_air")
	a.LDAZP(zpBillyAir)
	a.BEQ("pose_chk_idle")
	a.LDAImm(0x10); a.JMP("pose_set") // Pose 2: Jump / Belly-Bounce!
	a.Label("pose_chk_idle")
	a.LDAZP(zpBillyIdle)
	a.CMPImm(90)
	a.BCC("pose_walk")
	a.LDAImm(0x20); a.JMP("pose_set") // Pose 4: Upside-Down Map Idle!
	a.Label("pose_walk")
	a.LDAZP(zpBillyWalk)
	a.ANDImm(0x08)
	a.BEQ("pose_w0")
	a.LDAImm(0x08); a.JMP("pose_set") // Pose 1: Walk 2
	a.Label("pose_w0")
	a.LDAImm(0x00) // Pose 0: Walk 1

	a.Label("pose_set")
	a.STAZP(zpPoseBase) // base tile in $00..$28
	// Emit 2x2 grid of 8x16 sprites anchored at bottom-center (scrX, scrY):
	// Top-left at (scrX-8, scrY-31), Top-right at (scrX, scrY-31)
	// Bot-left at (scrX-8, scrY-15), Bot-right at (scrX, scrY-15)
	// If facing left (zpBillyFace != 0), swap left/right columns and set H-flip ($40)!
	a.LDAZP(zpBillyFace)
	a.BNE("billy_flip")

	// Normal (facing right): attr = $00 (SP0)
	a.LDAImm(0x00); a.STAZP(zpTmp3)
	// TL
	a.LDAZP(zpScrX); a.SEC(); a.SBCImm(8); a.STAZP(zpTmp0)
	a.LDAZP(zpScrY); a.SEC(); a.SBCImm(31); a.STAZP(zpTmp1)
	a.LDAZP(zpPoseBase); a.STAZP(zpTmp2)
	a.JSR("emitOAMChecked")
	// TR
	a.LDAZP(zpScrX); a.STAZP(zpTmp0)
	a.LDAZP(zpScrY); a.SEC(); a.SBCImm(31); a.STAZP(zpTmp1)
	a.LDAZP(zpPoseBase); a.CLC(); a.ADCImm(2); a.STAZP(zpTmp2)
	a.JSR("emitOAMChecked")
	// BL
	a.LDAZP(zpScrX); a.SEC(); a.SBCImm(8); a.STAZP(zpTmp0)
	a.LDAZP(zpScrY); a.SEC(); a.SBCImm(15); a.STAZP(zpTmp1)
	a.LDAZP(zpPoseBase); a.CLC(); a.ADCImm(4); a.STAZP(zpTmp2)
	a.JSR("emitOAMChecked")
	// BR
	a.LDAZP(zpScrX); a.STAZP(zpTmp0)
	a.LDAZP(zpScrY); a.SEC(); a.SBCImm(15); a.STAZP(zpTmp1)
	a.LDAZP(zpPoseBase); a.CLC(); a.ADCImm(6); a.STAZP(zpTmp2)
	a.JSR("emitOAMChecked")
	a.JMP("billy_pan_overlay")

	a.Label("billy_flip")
	// Facing left: attr = $40 (H-flip + SP0), swap L/R tile columns
	a.LDAImm(0x40); a.STAZP(zpTmp3)
	// TL gets right col (+2)
	a.LDAZP(zpScrX); a.SEC(); a.SBCImm(8); a.STAZP(zpTmp0)
	a.LDAZP(zpScrY); a.SEC(); a.SBCImm(31); a.STAZP(zpTmp1)
	a.LDAZP(zpPoseBase); a.CLC(); a.ADCImm(2); a.STAZP(zpTmp2)
	a.JSR("emitOAMChecked")
	// TR gets left col (+0)
	a.LDAZP(zpScrX); a.STAZP(zpTmp0)
	a.LDAZP(zpScrY); a.SEC(); a.SBCImm(31); a.STAZP(zpTmp1)
	a.LDAZP(zpPoseBase); a.STAZP(zpTmp2)
	a.JSR("emitOAMChecked")
	// BL gets right col (+6)
	a.LDAZP(zpScrX); a.SEC(); a.SBCImm(8); a.STAZP(zpTmp0)
	a.LDAZP(zpScrY); a.SEC(); a.SBCImm(15); a.STAZP(zpTmp1)
	a.LDAZP(zpPoseBase); a.CLC(); a.ADCImm(6); a.STAZP(zpTmp2)
	a.JSR("emitOAMChecked")
	// BR gets left col (+4)
	a.LDAZP(zpScrX); a.STAZP(zpTmp0)
	a.LDAZP(zpScrY); a.SEC(); a.SBCImm(15); a.STAZP(zpTmp1)
	a.LDAZP(zpPoseBase); a.CLC(); a.ADCImm(4); a.STAZP(zpTmp2)
	a.JSR("emitOAMChecked")

	a.Label("billy_pan_overlay")
	// Emit Cast-Iron Frying Pan sprite next to Billy when swinging! (tile $D8 in Bank $F1, SP3)
	a.LDAZP(zpBillyPan)
	a.BEQ("rs_billy_done")
	a.LDAZP(zpBillyFace)
	a.BNE("pan_left")
	a.LDAZP(zpScrX); a.CLC(); a.ADCImm(7); a.STAZP(zpTmp0)
	a.LDAImm(0x03); a.STAZP(zpTmp3)
	a.JMP("pan_emit")
	a.Label("pan_left")
	a.LDAZP(zpScrX); a.SEC(); a.SBCImm(15); a.STAZP(zpTmp0)
	a.LDAImm(0x43); a.STAZP(zpTmp3)
	a.Label("pan_emit")
	a.LDAZP(zpScrY); a.SEC(); a.SBCImm(20); a.STAZP(zpTmp1)
	a.LDAImm(0xD8); a.STAZP(zpTmp2)
	a.JSR("emitOAMChecked")
	a.Label("rs_billy_done")

	// 3. Sterling Fox (only in Playing state)
	a.LDAZP(zpGameState)
	a.CMPImm(1)
	a.BEQ("rs_play_ents")
	a.JMP("rs_done_jmp")
	a.Label("rs_play_ents")
	a.LDXZP(zpFoxX); a.LDYZP(zpFoxZ)
	a.JSR("sampleHeight")
	a.STAZP(zpFoxY)
	a.LDAZP(zpFoxX); a.STAZP(zpProjX)
	a.LDAZP(zpFoxY); a.STAZP(zpProjY)
	a.LDAZP(zpFoxZ); a.STAZP(zpProjZ)
	a.JSR("project3D")
	a.LDAZP(zpProjScale); a.STAZP(zpFoxScale) // selects 1KB bank $E8+scale in NMI!

	// Pick Fox pose ($40, $48, $50)
	a.LDAZP(zpFoxStun)
	a.BEQ("fox_p_walk")
	a.LDAImm(0x50); a.JMP("fox_p_set")
	a.Label("fox_p_walk")
	a.LDAZP(zpFrameLo); a.ANDImm(0x08)
	a.BEQ("fox_p0")
	a.LDAImm(0x48); a.JMP("fox_p_set")
	a.Label("fox_p0")
	a.LDAImm(0x40)
	a.Label("fox_p_set")
	a.STAZP(zpPoseBase)
	a.LDAImm(0x02); a.STAZP(zpTmp3) // SP2 (Sterling Fox orange/white)
	// TL
	a.LDAZP(zpScrX); a.SEC(); a.SBCImm(8); a.STAZP(zpTmp0)
	a.LDAZP(zpScrY); a.SEC(); a.SBCImm(31); a.STAZP(zpTmp1)
	a.LDAZP(zpPoseBase); a.STAZP(zpTmp2)
	a.JSR("emitOAMChecked")
	// TR
	a.LDAZP(zpScrX); a.STAZP(zpTmp0)
	a.LDAZP(zpScrY); a.SEC(); a.SBCImm(31); a.STAZP(zpTmp1)
	a.LDAZP(zpPoseBase); a.CLC(); a.ADCImm(2); a.STAZP(zpTmp2)
	a.JSR("emitOAMChecked")
	// BL
	a.LDAZP(zpScrX); a.SEC(); a.SBCImm(8); a.STAZP(zpTmp0)
	a.LDAZP(zpScrY); a.SEC(); a.SBCImm(15); a.STAZP(zpTmp1)
	a.LDAZP(zpPoseBase); a.CLC(); a.ADCImm(4); a.STAZP(zpTmp2)
	a.JSR("emitOAMChecked")
	// BR
	a.LDAZP(zpScrX); a.STAZP(zpTmp0)
	a.LDAZP(zpScrY); a.SEC(); a.SBCImm(15); a.STAZP(zpTmp1)
	a.LDAZP(zpPoseBase); a.CLC(); a.ADCImm(6); a.STAZP(zpTmp2)
	a.JSR("emitOAMChecked")

	// 4. Uncollected Golden Honeycombs (6 total, bobbing + scaled!)
	a.LDXImm(5)
	a.Label("rs_h_loop")
	a.STXZP(zpLoopIdx)
	// Test bit X in zpHoneyMask
	a.LDAImm(1); a.STAZP(zpTmp0)
	a.TXA(); a.TAY()
	a.BEQ("rsh_bit_ok")
	a.Label("rsh_bit_sh")
	a.ASLZP(zpTmp0); a.DEY(); a.BNE("rsh_bit_sh")
	a.Label("rsh_bit_ok")
	a.LDAZP(zpHoneyMask); a.ANDZP(zpTmp0)
	a.BNE("rs_h_next")

	a.LDXZP(zpLoopIdx)
	a.LDAAbsX(AddrHoneyInitX); a.STAZP(zpProjX); a.TAX()
	a.LDYZP(zpLoopIdx)
	a.LDAAbsY(AddrHoneyInitZ); a.STAZP(zpProjZ); a.TAY()
	a.JSR("sampleHeight")
	a.CLC(); a.ADCImm(6) // hover slightly above ground
	a.STAZP(zpProjY)
	a.JSR("project3D")

	// Emit Golden Honeycomb sprite (Bank $F0 -> tiles $80..$8E, SP1 palette = 1)
	a.LDAZP(zpScrX); a.SEC(); a.SBCImm(4); a.STAZP(zpTmp0)
	a.LDAZP(zpScrY); a.SEC(); a.SBCImm(14); a.STAZP(zpTmp1)
	// Tile = $80 + (scale>>1)*4 + ((frame>>4)&1)*2
	a.LDAZP(zpProjScale); a.ANDImm(0x06); a.ASLA()
	a.STAZP(zpTmp5)
	a.LDAZP(zpFrameLo); a.LSRA(); a.LSRA(); a.LSRA(); a.ANDImm(0x02)
	a.ORAZP(zpTmp5)
	a.CLC(); a.ADCImm(0x80)
	a.STAZP(zpTmp2)
	a.LDAImm(0x01); a.STAZP(zpTmp3) // SP1 (Gold!)
	a.JSR("emitOAMChecked")

	a.Label("rs_h_next")
	a.LDXZP(zpLoopIdx)
	a.DEX()
	a.BMI("rs_h_done")
	a.JMP("rs_h_loop")
	a.Label("rs_h_done")

	// 5. 3 Forest Critters (Bank $F1 -> tiles $C0..$C6, SP3 palette = 3)
	a.LDXImm(2)
	a.Label("rs_c_loop")
	a.STXZP(zpLoopIdx)
	a.LDAZPX(zpCritStun)
	a.ANDImm(0x04)
	a.BNE("rs_c_next") // flash when stunned
	a.LDAZPX(zpCritX); a.STAZP(zpProjX)
	a.LDAZPX(zpCritZ); a.STAZP(zpProjZ)
	a.LDXZP(zpProjX); a.LDYZP(zpProjZ)
	a.JSR("sampleHeight")
	a.STAZP(zpProjY)
	a.JSR("project3D")
	a.LDAZP(zpScrX); a.SEC(); a.SBCImm(4); a.STAZP(zpTmp0)
	a.LDAZP(zpScrY); a.SEC(); a.SBCImm(14); a.STAZP(zpTmp1)
	// Near vs far critter tile
	a.LDAZP(zpProjScale)
	a.CMPImm(3)
	a.BCC("rsc_far")
	a.LDAZP(zpFrameLo); a.LSRA(); a.LSRA(); a.ANDImm(0x02)
	a.CLC(); a.ADCImm(0xC4)
	a.JMP("rsc_emit")
	a.Label("rsc_far")
	a.LDAImm(0xC0)
	a.Label("rsc_emit")
	a.STAZP(zpTmp2)
	a.LDAImm(0x03); a.STAZP(zpTmp3) // SP3 (Raccoon grey/white)
	a.JSR("emitOAMChecked")
	a.Label("rs_c_next")
	a.LDXZP(zpLoopIdx)
	a.DEX()
	a.BMI("rs_c_done")
	a.JMP("rs_c_loop")
	a.Label("rs_c_done")

	a.Label("rs_done_jmp")
	a.RTS()

	// --- updateAudio: 60Hz NES APU Chiptune Music (Pulse 1+2, Triangle) + SFX ---
	a.Label("updateAudio")
	// SFX on Pulse 2 (overrides harmony while active)
	a.LDAZP(zpSFXTimer)
	a.BNE("aud_sfx_go")
	a.JMP("aud_music")
	a.Label("aud_sfx_go")
	a.DECZP(zpSFXTimer)
	a.LDAZP(zpSFXType)
	a.CMPImm(1); a.BEQ("sfx_jump")
	a.CMPImm(2); a.BEQ("sfx_pan")
	a.CMPImm(3); a.BEQ("sfx_honey")
	a.CMPImm(4); a.BEQ("sfx_hurt")
	a.CMPImm(5); a.BEQ("sfx_bonk")
	// 6 = subtle camera click
	a.LDAImm(0x34); a.STAAbs(0x4004)
	a.LDAImm(0x70); a.STAAbs(0x4006)
	a.LDAImm(0x08); a.STAAbs(0x4007)
	a.JMP("aud_music")

	a.Label("sfx_jump")
	a.LDAImm(0x78); a.STAAbs(0x4004)
	a.LDAImm(0x00); a.STAAbs(0x4005)
	a.LDAZP(zpSFXTimer); a.ASLA(); a.ASLA(); a.ASLA(); a.CLC(); a.ADCImm(0x60)
	a.STAAbs(0x4006)
	a.LDAImm(0x08); a.STAAbs(0x4007)
	a.JMP("aud_music")

	a.Label("sfx_pan")
	a.LDAImm(0x3A); a.STAAbs(0x400C) // noise swoosh
	a.LDAImm(0x06); a.STAAbs(0x400E)
	a.LDAImm(0x08); a.STAAbs(0x400F)
	a.JMP("aud_music")

	a.Label("sfx_honey")
	a.LDAImm(0xB8); a.STAAbs(0x4004)
	a.LDAZP(zpSFXTimer); a.ASLA(); a.ASLA(); a.EORImm(0x7F); a.CLC(); a.ADCImm(0x40)
	a.STAAbs(0x4006)
	a.LDAImm(0x08); a.STAAbs(0x4007)
	a.JMP("aud_music")

	a.Label("sfx_hurt")
	a.LDAImm(0x3C); a.STAAbs(0x4004)
	a.LDAImm(0xF0); a.STAAbs(0x4006)
	a.LDAImm(0x0A); a.STAAbs(0x4007)
	a.JMP("aud_music")

	a.Label("sfx_bonk")
	a.LDAImm(0x3C); a.STAAbs(0x400C)
	a.LDAImm(0x0B); a.STAAbs(0x400E)
	a.LDAImm(0x08); a.STAAbs(0x400F)

	a.Label("aud_music")
	a.INCZP(zpMusicTimer)
	a.LDAZP(zpMusicTimer)
	a.CMPImm(9)
	a.BCS("aud_step")
	a.RTS()
	a.Label("aud_step")
	a.LDAImm(0); a.STAZP(zpMusicTimer)
	a.LDXZP(zpMusicStep)

	// Pulse 1: MainMelody
	a.LDAAbsX(AddrMainMelody)
	a.BEQ("aud_p1_rest")
	a.TAY()
	a.LDAImm(0x76); a.STAAbs(0x4000) // 25% duty, vol 6
	a.LDAImm(0x00); a.STAAbs(0x4001)
	a.LDAAbsY(AddrNotePeriodLo); a.STAAbs(0x4002)
	a.LDAAbsY(AddrNotePeriodHi); a.ORAImm(0x08); a.STAAbs(0x4003)
	a.JMP("aud_p2")
	a.Label("aud_p1_rest")
	a.LDAImm(0x30); a.STAAbs(0x4000)

	// Pulse 2: MainHarmony (only if no SFX playing)
	a.Label("aud_p2")
	a.LDAZP(zpSFXTimer)
	a.BNE("aud_tri")
	a.LDAAbsX(AddrMainHarmony)
	a.BEQ("aud_p2_rest")
	a.TAY()
	a.LDAImm(0x34); a.STAAbs(0x4004)
	a.LDAImm(0x00); a.STAAbs(0x4005)
	a.LDAAbsY(AddrNotePeriodLo); a.STAAbs(0x4006)
	a.LDAAbsY(AddrNotePeriodHi); a.ORAImm(0x08); a.STAAbs(0x4007)
	a.JMP("aud_tri")
	a.Label("aud_p2_rest")
	a.LDAImm(0x30); a.STAAbs(0x4004)

	// Triangle: MainBass
	a.Label("aud_tri")
	a.LDAAbsX(AddrMainBass)
	a.BEQ("aud_tri_rest")
	a.TAY()
	a.LDAImm(0xB0); a.STAAbs(0x4008)
	a.LDAAbsY(AddrNotePeriodLo); a.STAAbs(0x400A)
	a.LDAAbsY(AddrNotePeriodHi); a.ORAImm(0x08); a.STAAbs(0x400B)
	a.JMP("aud_next")
	a.Label("aud_tri_rest")
	a.LDAImm(0x00); a.STAAbs(0x4008)

	a.Label("aud_next")
	a.INCZP(zpMusicStep)
	a.LDAZP(zpMusicStep)
	a.ANDImm(0x1F)
	a.STAZP(zpMusicStep)
	a.RTS()

	// =========================================================================
	// BANK $9F ($E000-$FFFF): Fixed Boot Bank, Reset, NMI, PPU Upload, Main Loop
	// =========================================================================
	a.Org(0xE000, 0xFF)

	// --- RESET ($E000) ---
	a.Label("reset")
	a.SEI()
	a.CLD()
	a.LDXImm(0xFF)
	a.TXS()
	a.LDAImm(0x00)
	a.STAAbs(0x2000)
	a.STAAbs(0x2001)
	a.STAAbs(0x4010)

	// Wait 2 VBlanks for PPU warmup
	a.Label("vb1")
	a.BITAbs(0x2002)
	a.BPL("vb1")
	a.Label("vb2")
	a.BITAbs(0x2002)
	a.BPL("vb2")

	// MMC5 Initialization
	a.LDAImm(0x03); a.STAAbs(0x5100) // PRG mode 3 (4 x 8KB)
	a.LDAImm(0x03); a.STAAbs(0x5101) // CHR mode 3 (8 x 1KB sprites)
	a.LDAImm(0x02); a.STAAbs(0x5104) // ExRAM CPU R/W during setup
	a.LDAImm(0x00); a.STAAbs(0x5105) // single-screen NT0
	a.STAAbs(0x5130)                 // upper CHR bits = 0
	a.STAAbs(0x5204)                 // disable scanline IRQ
	a.LDAImm(0x80); a.STAAbs(0x5114) // $8000 = view 0 bank
	a.LDAImm(0x90); a.STAAbs(0x5115) // $A000 = fixed data bank
	a.LDAImm(0x9E); a.STAAbs(0x5116) // $C000 = engine bank 1

	// Sprite CHR banks ($5120-$5123) and BG fallback ($5128-$512B)
	a.LDAImm(SpriteBankBillyBase + 4); a.STAAbs(0x5120)
	a.LDAImm(SpriteBankFoxBase + 4); a.STAAbs(0x5121)
	a.LDAImm(SpriteBankItems); a.STAAbs(0x5122)
	a.LDAImm(SpriteBankCritters); a.STAAbs(0x5123)
	for i := 4; i < 8; i++ {
		a.LDAImm(0); a.STAAbs(uint16(0x5120 + i))
	}
	for i := 0; i < 4; i++ {
		a.LDAImm(byte(i)); a.STAAbs(uint16(0x5128 + i))
	}

	// Clear zero page $00-$FF
	a.LDXImm(0)
	a.LDAImm(0)
	a.Label("clr_zp")
	a.STAZPX(0x00)
	a.INX()
	a.BNE("clr_zp")

	// Clear OAM $0200-$02FF to $F8
	a.LDAImm(0xF8)
	a.Label("clr_oam")
	a.STAAbsX(0x0200)
	a.INX()
	a.BNE("clr_oam")

	// Load BG + Sprite Palettes ($3F00-$3F1F)
	a.BITAbs(0x2002)
	a.LDAImm(0x3F); a.STAAbs(0x2006)
	a.LDAImm(0x00); a.STAAbs(0x2006)
	for p := 0; p < 4; p++ {
		for c := 0; c < 4; c++ {
			a.LDAImm(BGPalettes[p][c])
			a.STAAbs(0x2007)
		}
	}
	for p := 0; p < 4; p++ {
		for c := 0; c < 4; c++ {
			a.LDAImm(SpritePalettes[p][c])
			a.STAAbs(0x2007)
		}
	}

	// Enable APU channels (Pulse 1, Pulse 2, Triangle, Noise)
	a.LDAImm(0x0F); a.STAAbs(0x4015)

	// Initial Title Screen setup: Billy standing near campsite on orbiting island
	a.LDAImm(0); a.STAZP(zpGameState); a.STAZP(zpViewIdx)
	a.LDAImm(3); a.STAZP(zpBillyHP)
	a.LDAImm(132); a.STAZP(zpBillyX)
	a.LDAImm(166); a.STAZP(zpBillyZ)
	a.LDXZP(zpBillyX); a.LDYZP(zpBillyZ)
	a.JSR("sampleHeight")
	a.STAZP(zpBillyGndY); a.STAZP(zpBillyY)

	// Upload initial view & HUD while PPU is off
	a.JSR("uploadHUD")
	a.JSR("uploadView")

	// Enable ExGraph mode, reset scroll, enable NMI + 8x16 sprites + rendering
	a.LDAImm(0x01); a.STAAbs(0x5104)
	a.BITAbs(0x2002)
	a.LDAImm(0x00); a.STAAbs(0x2005); a.STAAbs(0x2005)
	a.LDAImm(0xA0); a.STAAbs(0x2000) // NMI on, 8x16 sprites
	a.LDAImm(0x1E); a.STAAbs(0x2001) // Show BG + sprites

	// --- MAIN LOOP ---
	a.Label("mainLoop")
	a.LDAZP(zpNMIReady)
	a.BEQ("mainLoop")
	a.LDAImm(0); a.STAZP(zpNMIReady)

	a.INCZP(zpFrameLo)
	a.BNE("ml_f_ok")
	a.INCZP(zpFrameHi)
	a.Label("ml_f_ok")

	a.JSR("readControllers")

	a.LDAZP(zpGameState)
	a.BEQ("state_title")
	a.CMPImm(1)
	a.BEQ("state_play")

	// State 2: Victory Screen (auto-orbit + happy jumping Billy, Press Start to replay)
	a.LDAZP(zpFrameLo)
	a.ANDImm(0x0F)
	a.BNE("vic_chk_start")
	a.INCZP(zpViewIdx)
	a.LDAZP(zpViewIdx); a.ANDImm(0x1F); a.STAZP(zpViewIdx)
	a.LDAImm(1); a.STAZP(zpViewDirty); a.STAZP(zpHUDDirty)
	a.Label("vic_chk_start")
	// Happy bounce
	a.LDAZP(zpFrameLo); a.ANDImm(0x08); a.CLC(); a.ADCZP(zpBillyGndY); a.STAZP(zpBillyY)
	a.LDAImm(1); a.STAZP(zpBillyAir)
	a.LDAZP(zpPad1New)
	a.ANDImm(btnStart | btnA)
	a.BEQ("ml_render")
	a.JSR("startGame")
	a.JMP("ml_render")

	// State 0: Title Screen (auto-orbit Honeycomb Island, Press Start or A to play!)
	a.Label("state_title")
	a.LDAZP(zpFrameLo)
	a.ANDImm(0x0F)
	a.BNE("ttl_chk_start")
	a.INCZP(zpViewIdx)
	a.LDAZP(zpViewIdx); a.ANDImm(0x1F); a.STAZP(zpViewIdx)
	a.LDAImm(1); a.STAZP(zpViewDirty); a.STAZP(zpHUDDirty)
	a.Label("ttl_chk_start")
	a.LDAZP(zpPad1New)
	a.ANDImm(btnStart | btnA)
	a.BEQ("ml_render")
	a.JSR("startGame")
	a.JMP("ml_render")

	// State 1: Playing
	a.Label("state_play")
	a.JSR("updatePlaying")

	a.Label("ml_render")
	a.JSR("renderSprites")
	a.JMP("mainLoop")

	// --- NMI Handler ---
	a.Label("nmi")
	a.PHA(); a.TXA(); a.PHA(); a.TYA(); a.PHA()

	// OAM DMA
	a.LDAImm(0x00); a.STAAbs(0x2003)
	a.LDAImm(0x02); a.STAAbs(0x4014)

	// Update scaled sprite CHR banks for Billy & Sterling Fox!
	a.LDAZP(zpBillyScale)
	a.CLC(); a.ADCImm(SpriteBankBillyBase)
	a.STAAbs(0x5120)
	a.LDAZP(zpFoxScale)
	a.CLC(); a.ADCImm(SpriteBankFoxBase)
	a.STAAbs(0x5121)

	// Upload new 3D view if requested
	a.LDAZP(zpViewDirty)
	a.BEQ("nmi_chk_hud")
	a.LDAImm(0x20); a.STAAbs(0x2000) // disable NMI during full view copy
	a.LDAImm(0x00); a.STAAbs(0x2001) // disable rendering
	a.JSR("uploadView")
	a.JSR("uploadHUD")
	a.LDAImm(0); a.STAZP(zpViewDirty); a.STAZP(zpHUDDirty)
	// Wait for clean VBlank boundary before re-enabling rendering
	a.Label("nmi_wait_vb")
	a.BITAbs(0x2002)
	a.BPL("nmi_wait_vb")
	a.JMP("nmi_restore")

	a.Label("nmi_chk_hud")
	a.LDAZP(zpHUDDirty)
	a.BEQ("nmi_restore")
	a.JSR("uploadHUD")
	a.LDAImm(0); a.STAZP(zpHUDDirty)

	a.Label("nmi_restore")
	a.LDAImm(0x01); a.STAAbs(0x5104) // ExGraph mode ON!
	a.BITAbs(0x2002)
	a.LDAImm(0x00); a.STAAbs(0x2005); a.STAAbs(0x2005)
	a.LDAImm(0xA0); a.STAAbs(0x2000)
	a.LDAImm(0x1E); a.STAAbs(0x2001)

	// Tick 60Hz APU music & SFX
	a.JSR("updateAudio")

	a.LDAImm(1); a.STAZP(zpNMIReady)
	a.PLA(); a.TAY(); a.PLA(); a.TAX(); a.PLA()
	a.RTI()

	// --- readControllers: reads Pad 1 ($4016) and Pad 2 ($4017) ---
	a.Label("readControllers")
	a.LDAZP(zpPad1); a.STAZP(zpPad1Prev)
	a.LDAImm(1); a.STAAbs(0x4016)
	a.LDAImm(0); a.STAAbs(0x4016)
	a.LDXImm(8)
	a.Label("rc_p1")
	a.LDAAbs(0x4016)
	a.LSRA()
	a.ROLZP(zpPad1)
	a.DEX()
	a.BNE("rc_p1")

	a.LDXImm(8)
	a.Label("rc_p2")
	a.LDAAbs(0x4017)
	a.LSRA()
	a.ROLZP(zpPad2)
	a.DEX()
	a.BNE("rc_p2")

	// pad1New = pad1 & ~pad1Prev
	a.LDAZP(zpPad1Prev)
	a.EORImm(0xFF)
	a.ANDZP(zpPad1)
	a.STAZP(zpPad1New)
	a.RTS()

	// --- uploadView: copies 896 nametable tiles ($2040) & 896 ExRAM bytes ($5C40) for zpViewIdx ---
	// Caller has PPUMASK = 0. Sets $5104 = 2 during write.
	a.Label("uploadView")
	a.LDAImm(0x02); a.STAAbs(0x5104) // ExRAM CPU R/W

	// Switch $5114 to bank $80 + (viewIdx >> 1)
	a.LDAZP(zpViewIdx)
	a.LSRA()
	a.ORAImm(0x80)
	a.STAAbs(0x5114)

	// Base high byte: $80 if even view, $90 if odd view
	a.LDAZP(zpViewIdx)
	a.ANDImm(0x01)
	a.BEQ("uv_even")
	a.LDAImm(0x90)
	a.JMP("uv_go")
	a.Label("uv_even")
	a.LDAImm(0x80)
	a.Label("uv_go")
	a.STAZP(zpPtrHi)
	a.LDAImm(0x00); a.STAZP(zpPtrLo)

	// 1. Copy 896 tile bytes -> $2040..$23BF (3 full pages + 128 bytes)
	a.BITAbs(0x2002)
	a.LDAImm(0x20); a.STAAbs(0x2006)
	a.LDAImm(0x40); a.STAAbs(0x2006)
	a.LDXImm(3)
	a.LDYImm(0)
	a.Label("uv_nt_pg")
	a.LDAIndY(zpPtrLo)
	a.STAAbs(0x2007)
	a.INY()
	a.BNE("uv_nt_pg")
	a.INCZP(zpPtrHi)
	a.DEX()
	a.BNE("uv_nt_pg")
	// Final 128 bytes
	a.Label("uv_nt_rem")
	a.LDAIndY(zpPtrLo)
	a.STAAbs(0x2007)
	a.INY()
	a.CPYImm(128)
	a.BNE("uv_nt_rem")

	// 2. Copy 896 ExRAM bytes -> $5C40..$5FBF
	// Source starts at base + $0400 ($8400 or $9400)
	a.LDAZP(zpViewIdx)
	a.ANDImm(0x01)
	a.BEQ("uv_ex_even")
	a.LDAImm(0x94)
	a.JMP("uv_ex_go")
	a.Label("uv_ex_even")
	a.LDAImm(0x84)
	a.Label("uv_ex_go")
	a.STAZP(zpPtrHi)
	a.LDAImm(0x00); a.STAZP(zpPtrLo)
	a.LDAImm(0x40); a.STAZP(zpPtr2Lo)
	a.LDAImm(0x5C); a.STAZP(zpPtr2Hi)

	a.LDXImm(3)
	a.LDYImm(0)
	a.Label("uv_ex_pg")
	a.LDAIndY(zpPtrLo)
	a.STAIndY(zpPtr2Lo)
	a.INY()
	a.BNE("uv_ex_pg")
	a.INCZP(zpPtrHi)
	a.INCZP(zpPtr2Hi)
	a.DEX()
	a.BNE("uv_ex_pg")
	a.Label("uv_ex_rem")
	a.LDAIndY(zpPtrLo)
	a.STAIndY(zpPtr2Lo)
	a.INY()
	a.CPYImm(128)
	a.BNE("uv_ex_rem")

	// 3. If Title (0) or Victory (2), overlay crisp banner on rows 26-27 ($2340..$237F) in Bank 0, Pal 3!
	a.LDAZP(zpGameState)
	a.CMPImm(1)
	a.BEQ("uv_done")
	a.BITAbs(0x2002)
	a.LDAImm(0x23); a.STAAbs(0x2006)
	a.LDAImm(0x40); a.STAAbs(0x2006)
	a.LDAZP(zpGameState)
	a.BEQ("uv_title_ban")
	// Victory banner (64 bytes)
	a.LDXImm(0)
	a.Label("uv_vic_lp")
	a.LDAAbsXL("bannerVictory")
	a.STAAbs(0x2007)
	a.LDAImm(0xC0) // Pal 3, Bank 0
	a.STAAbsX(0x5F40)
	a.INX()
	a.CPXImm(64)
	a.BNE("uv_vic_lp")
	a.RTS()

	a.Label("uv_title_ban")
	a.LDXImm(0)
	a.Label("uv_ttl_lp")
	a.LDAAbsXL("bannerTitle")
	a.STAAbs(0x2007)
	a.LDAImm(0xC0) // Pal 3, Bank 0
	a.STAAbsX(0x5F40)
	a.INX()
	a.CPXImm(64)
	a.BNE("uv_ttl_lp")

	a.Label("uv_done")
	a.RTS()

	// --- uploadHUD: writes top 2 rows ($2000..$203F and ExRAM $5C00..$5C3F = $C0) ---
	a.Label("uploadHUD")
	a.LDAImm(0x02); a.STAAbs(0x5104)
	// Set ExRAM $5C00..$5C3F = $C0 (Palette 3, 4KB Bank 0)
	a.LDXImm(63)
	a.LDAImm(0xC0)
	a.Label("uh_ex")
	a.STAAbsX(0x5C00)
	a.DEX()
	a.BPL("uh_ex")

	// Write static template for rows 0-1 (64 chars)
	a.BITAbs(0x2002)
	a.LDAImm(0x20); a.STAAbs(0x2006)
	a.LDAImm(0x00); a.STAAbs(0x2006)
	a.LDXImm(0)
	a.Label("uh_tpl")
	a.LDAAbsXL("hudTemplate")
	a.STAAbs(0x2007)
	a.INX()
	a.CPXImm(64)
	a.BNE("uh_tpl")

	// Patch dynamic Honey count at $2023 ("0/6" on Row 1)
	a.LDAImm(0x20); a.STAAbs(0x2006)
	a.LDAImm(0x23); a.STAAbs(0x2006)
	a.LDAZP(zpHoneyCount); a.CLC(); a.ADCImm('0')
	a.STAAbs(0x2007)

	// Patch 3 Hearts at $202B..$202D (Row 1)
	a.LDAImm(0x20); a.STAAbs(0x2006)
	a.LDAImm(0x2B); a.STAAbs(0x2006)
	a.LDXImm(1)
	a.Label("uh_hp")
	a.TXA()
	a.CMPZP(zpBillyHP)
	a.BEQ("uh_hp_full")
	a.BCC("uh_hp_full")
	a.LDAImm(0x61); a.JMP("uh_hp_w") // empty heart
	a.Label("uh_hp_full")
	a.LDAImm(0x60) // filled red heart
	a.Label("uh_hp_w")
	a.STAAbs(0x2007)
	a.INX()
	a.CPXImm(4)
	a.BNE("uh_hp")

	// Patch 4-digit Score at $2033..$2036 (Row 1)
	a.LDAImm(0x20); a.STAAbs(0x2006)
	a.LDAImm(0x33); a.STAAbs(0x2006)
	a.LDXImm(0)
	a.Label("uh_sc")
	a.LDAZPX(zpScore0)
	a.CLC(); a.ADCImm('0')
	a.STAAbs(0x2007)
	a.INX()
	a.CPXImm(4)
	a.BNE("uh_sc")

	// Patch Camera Angle (00..31) at $203D..$203E (Row 1)
	a.LDAImm(0x20); a.STAAbs(0x2006)
	a.LDAImm(0x3D); a.STAAbs(0x2006)
	a.LDAZP(zpViewIdx)
	a.LDXImm(0)
	a.Label("uh_div10")
	a.CMPImm(10)
	a.BCC("uh_div_done")
	a.SEC(); a.SBCImm(10)
	a.INX()
	a.JMP("uh_div10")
	a.Label("uh_div_done")
	a.STAZP(zpTmp0)
	a.TXA(); a.CLC(); a.ADCImm('0'); a.STAAbs(0x2007)
	a.LDAZP(zpTmp0); a.CLC(); a.ADCImm('0'); a.STAAbs(0x2007)
	a.RTS()

	// --- Static HUD & Banner Strings (64 bytes each, ASCII matches Bank 0 tiles!) ---
	a.Label("hudTemplate")
	// Row 0 (overscan) blank black; Row 1 (visible y=8..15) holds full crisp HUD!
	row0 := "                                "
	row1 := " b 0/6  HP ```  SC 0000  CAM 00 "
	if len(row0) != 32 || len(row1) != 32 {
		return nil, fmt.Errorf("hud row lengths: %d, %d", len(row0), len(row1))
	}
	a.Bytes([]byte(row0)...)
	a.Bytes([]byte(row1)...)

	a.Label("bannerTitle")
	t0 := "         BILLY BEAR 3D!         "
	t1 := "  HONEYCOMB ISLAND - PRESS START"
	a.Bytes([]byte(t0)...)
	a.Bytes([]byte(t1)...)

	a.Label("bannerVictory")
	v0 := "   ALL 6 HONEYCOMBS FOUND!!     "
	v1 := "  BILLY WINS! PRESS START AGAIN "
	a.Bytes([]byte(v0)...)
	a.Bytes([]byte(v1)...)

	// --- IRQ stub ---
	a.Label("irq")
	a.RTI()

	// --- 6502 Interrupt Vectors ($FFFA-$FFFF) ---
	a.Org(0xFFFA, 0xFF)
	a.WordLabel("nmi")
	a.WordLabel("reset")
	a.WordLabel("irq")

	return a.Resolve()
}
