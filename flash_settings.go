package main

import (
	"fmt"

	"fyne.io/fyne/v2/data/binding"
)

const (
	fmcMHz   = 200
	marginNS = 12
)

// Nanoseconds for the slowest listed speed grade. See TIMINGS.md.
// tAS is zero for these devices. All six allow zero write data hold.
type NOR_TimingSpec struct {
	TRC, TACC, TOE, TDF           uint16
	TWC, TAS, TAH, TWP, TWPH, TDS uint16
	TCEPH                         uint16 // CE high for polling, where specified
}

// FSMC_TimingRegs holds the actual register values to write.
// These are sent over serial — STM just applies them directly.
type FSMC_TimingRegs struct {
	AddressSetupTime      uint8 // ADDSET [0..15]
	AddressHoldTime       uint8 // ADDHLD [1..15]
	DataSetupTime         uint8 // DATAST [1..255]
	BusTurnAroundDuration uint8 // BUSTURN [0..15]
}

type NOR_Flash struct {
	Name           string
	ManufacturerID string // hex string without "0x", e.g. "01"
	DeviceID       string // hex string, e.g. "227E"
	DeviceID2      string //For spansion memory
	DeviceID3      string //For spansion memory
	Capacity       int    //NOR memory size bytes
	Specs          NOR_TimingSpec
}

const (
	_  = iota
	KB = 1 << (10 * iota) // 1 << (10*1) = 1024
	MB                    // 1 << (10*2) = 1048576
)

var CurrentFlash = binding.NewItem[*NOR_Flash](func(n1, n2 *NOR_Flash) bool {
	if n1 == nil && n2 == nil {
		return true
	}
	if n1 == nil || n2 == nil {
		return false
	}
	return n1.Name == n2.Name
})

const (
	SpansionManID string = "01"
	SpansionDevID string = "227E"
)

var FlashSpecs = map[string]NOR_Flash{
	"S29GL128P": {
		Name: "Spansion S29GL128P", ManufacturerID: SpansionManID,
		DeviceID: SpansionDevID, DeviceID2: "2221", DeviceID3: "2201",
		Capacity: 16 * MB,
		Specs: NOR_TimingSpec{
			TRC: 110, TACC: 110, TOE: 25, TDF: 20, TWC: 110,
			TAH: 45, TWP: 35, TWPH: 30, TDS: 30, TCEPH: 20,
		},
	},
	"S29GL064N": {
		Name: "Spansion S29GL064N", ManufacturerID: SpansionManID,
		DeviceID: SpansionDevID, DeviceID2: "2210", DeviceID3: "2200",
		Capacity: 8 * MB,
		Specs: NOR_TimingSpec{
			TRC: 110, TACC: 110, TOE: 30, TDF: 20, TWC: 110,
			TAH: 45, TWP: 35, TWPH: 30, TDS: 35, TCEPH: 20,
		},
	},
	"S29AL016M": {
		Name: "Spansion S29AL016M", ManufacturerID: SpansionManID,
		DeviceID: "2249",
		Capacity: 2 * MB,
		Specs: NOR_TimingSpec{
			TRC: 100, TACC: 100, TOE: 25, TDF: 20, TWC: 100,
			TAH: 45, TWP: 35, TWPH: 30, TDS: 35, TCEPH: 0,
		},
	},
	"MX29LV400BT": {
		Name: "Macronix MX29LV400BT", ManufacturerID: "C2",
		DeviceID: "22B9",
		Capacity: 512 * KB,
		Specs: NOR_TimingSpec{
			TRC: 90, TACC: 90, TOE: 35, TDF: 30, TWC: 90,
			TAH: 45, TWP: 35, TWPH: 30, TDS: 45, TCEPH: 0,
		},
	},
	"ES29LV800DB": {
		Name: "Excel Semiconductor ES29LV800DB", ManufacturerID: "004A",
		DeviceID: "005B",
		Capacity: 1 * MB,
		Specs: NOR_TimingSpec{
			TRC: 120, TACC: 120, TOE: 50, TDF: 16, TWC: 120,
			TAH: 50, TWP: 50, TWPH: 30, TDS: 50, TCEPH: 0,
		},
	},
	"TV005700002": {
		Name: "Toshiba TV005700002", ManufacturerID: "0098",
		DeviceID: "0003",
		Capacity: 16 * MB,
		Specs: NOR_TimingSpec{
			TRC: 70, TACC: 70, TOE: 25, TDF: 25, TWC: 70,
			TAH: 30, TWP: 30, TWPH: 20, TDS: 30, TCEPH: 20,
		},
	},
}

// Round the entire timing requirement up once. FMC kernel clock = D1HCLK.
func nsToCycles(ns uint32) uint32 {
	return (ns*fmcMHz + 999) / 1000
}

// RM0468, tables 187-189: NOR, MUXEN=0, EXTMOD=0 selects mode 2.
// One BTR serves reads and writes. Do not count turnarounds as access time.
func CalcFSMCTimings(s *NOR_TimingSpec) (FSMC_TimingRegs, string, error) {
	guarded := func(ns uint16) uint32 { return nsToCycles(uint32(ns) + marginNS) }
	// No programmed turnaround between consecutive writes to the same bank.
	// Reserve the WE-high interval in ADDSET. Also allow DQ release before a write.
	setup := max(nsToCycles(20), guarded(max(s.TAS, s.TWPH, s.TDF)))
	// tAH starts at WE falling, not rising. ADDHLD is unused in mode 2.
	data := max(nsToCycles(100), guarded(max(s.TOE, s.TWP, s.TDS, s.TAH)))
	total := guarded(max(s.TRC, s.TACC, s.TWC))
	if setup+data < total {
		data = total - setup
	}
	turn := max(nsToCycles(30), guarded(s.TCEPH))
	if setup > 15 || data > 255 || turn > 15 {
		return FSMC_TimingRegs{}, "", fmt.Errorf("FMC timing out of range: ADDSET=%d DATAST=%d BUSTURN=%d", setup, data, turn)
	}
	regs := FSMC_TimingRegs{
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

// LookupFlash finds a flash by the 4 IDs returned from the READ_ID command.
// Returns nil if not found.
func LookupFlash(manufID, devID, devID2, devID3 string) *NOR_Flash {
	for i := range FlashSpecs {
		f := FlashSpecs[i]
		if f.ManufacturerID != manufID || f.DeviceID != devID {
			continue
		}
		// Spansion S29GL family: same ManID+DevID, need DevID2+DevID3 to tell apart
		if manufID == SpansionManID && devID == SpansionDevID {
			if f.DeviceID2 == devID2 && f.DeviceID3 == devID3 {
				return &f
			}
			continue
		}
		// Everyone else: ManID+DevID is sufficient
		return &f
	}
	return nil
}
