package entity

import (
	"fmt"
)

const (
	fmcMHz   = 200
	marginNS = 12
)

// Round the entire timing requirement up once. FMC kernel clock = D1HCLK.
func CyclesForNS(ns uint32) uint32 {
	return (ns*fmcMHz + 999) / 1000
}

// RM0468, tables 187-189: NOR, MUXEN=0, EXTMOD=0 selects mode 2.
// One BTR serves reads and writes. Do not count turnarounds as access time.
func CalcFSMCTimings(s *TimingSpec) (TimingRegs, string, error) {
	guarded := func(ns uint16) uint32 { return CyclesForNS(uint32(ns) + marginNS) }
	// No programmed turnaround between consecutive writes to the same bank.
	// Reserve the WE-high interval in ADDSET. Also allow DQ release before a write.
	setup := max(CyclesForNS(20), guarded(max(s.TAS, s.TWPH, s.TDF)))
	// tAH starts at WE falling, not rising. ADDHLD is unused in mode 2.
	data := max(CyclesForNS(100), guarded(max(s.TOE, s.TWP, s.TDS, s.TAH)))
	total := guarded(max(s.TRC, s.TACC, s.TWC))
	if setup+data < total {
		data = total - setup
	}
	turn := max(CyclesForNS(30), guarded(s.TCEPH))
	if setup > 15 || data > 255 || turn > 15 {
		return TimingRegs{}, "", fmt.Errorf("FMC timing out of range: ADDSET=%d DATAST=%d BUSTURN=%d", setup, data, turn)
	}
	regs := TimingRegs{
		AddressSetupTime:      uint8(setup),
		AddressHoldTime:       6, // Retain the tested valid HAL value.
		DataSetupTime:         uint8(data),
		BusTurnAroundDuration: uint8(turn),
	}
	const tick = 1000.0 / fmcMHz
	summary := fmt.Sprintf("ADDSET=%d ADDHLD=%d DATAST=%d BUSTURN=%d | FMC=%dMHz read=%.1fns data=%.1fns",
		setup, regs.AddressHoldTime, data, turn, fmcMHz, float64(setup+data)*tick, float64(data)*tick)
	return regs, summary, nil
}
