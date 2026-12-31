package entity

// Nanoseconds for the slowest listed speed grade. See TIMINGS.md.
// tAS is zero for these devices. All six allow zero write data hold.
type TimingSpec struct {
	TRC, TACC, TOE, TDF           uint16
	TWC, TAS, TAH, TWP, TWPH, TDS uint16
	TCEPH                         uint16 // CE high for polling, where specified
}

// TimingRegs holds the actual register values to write.
// These are sent over serial — STM just applies them directly.
type TimingRegs struct {
	AddressSetupTime      uint8 // ADDSET [0..15]
	AddressHoldTime       uint8 // ADDHLD [1..15]
	DataSetupTime         uint8 // DATAST [1..255]
	BusTurnAroundDuration uint8 // BUSTURN [0..15]
}

type Flash struct {
	Name           string
	ManufacturerID string // hex string without "0x", e.g. "01"
	DeviceID       string // hex string, e.g. "227E"
	DeviceID2      string //For spansion memory
	DeviceID3      string //For spansion memory
	Capacity       int    //NOR memory size bytes
	Specs          TimingSpec
	WriteTimings   *TimingRegs // Optional override during programming, including word verification.
}

const (
	_  = iota
	KB = 1 << (10 * iota) // 1 << (10*1) = 1024
	MB                    // 1 << (10*2) = 1048576
)

const (
	SpansionManID string = "01"
	SpansionDevID string = "227E"
)

var FlashSpecs = map[string]Flash{
	"S29GL128P": {
		Name: "Spansion S29GL128P", ManufacturerID: SpansionManID,
		DeviceID: SpansionDevID, DeviceID2: "2221", DeviceID3: "2201",
		Capacity: 16 * MB,
		Specs: TimingSpec{
			TRC: 110, TACC: 110, TOE: 25, TDF: 20, TWC: 110,
			TAH: 45, TWP: 35, TWPH: 30, TDS: 30, TCEPH: 20,
		},
	},
	"S29GL064N": {
		Name: "Spansion S29GL064N", ManufacturerID: SpansionManID,
		DeviceID: SpansionDevID, DeviceID2: "2210", DeviceID3: "2200",
		Capacity: 8 * MB,
		Specs: TimingSpec{
			TRC: 110, TACC: 110, TOE: 30, TDF: 20, TWC: 110,
			TAH: 45, TWP: 35, TWPH: 30, TDS: 35, TCEPH: 20,
		},
	},
	"S29AL016M": {
		Name: "Spansion S29AL016M", ManufacturerID: SpansionManID,
		DeviceID: "2249",
		Capacity: 2 * MB,
		Specs: TimingSpec{
			TRC: 100, TACC: 100, TOE: 25, TDF: 20, TWC: 100,
			TAH: 45, TWP: 35, TWPH: 30, TDS: 35, TCEPH: 0,
		},
	},
	"MX29LV400BT": {
		Name: "Macronix MX29LV400BT", ManufacturerID: "C2",
		DeviceID: "22B9",
		Capacity: 512 * KB,
		Specs: TimingSpec{
			TRC: 90, TACC: 90, TOE: 35, TDF: 30, TWC: 90,
			TAH: 45, TWP: 35, TWPH: 30, TDS: 45, TCEPH: 0,
		},
	},
	"ES29LV800DB": {
		Name: "Excel Semiconductor ES29LV800DB", ManufacturerID: "4A",
		DeviceID: "005B",
		Capacity: 1 * MB,
		Specs: TimingSpec{
			TRC: 120, TACC: 120, TOE: 50, TDF: 16, TWC: 120,
			TAH: 50, TWP: 50, TWPH: 30, TDS: 50, TCEPH: 0,
		},
	},
	"TV00570002CDGB": {
		Name: "Toshiba TV00570002CDGB", ManufacturerID: "98",
		DeviceID: "0003",
		Capacity: 16 * MB,
		WriteTimings: &TimingRegs{
			AddressSetupTime: 15, AddressHoldTime: 15,
			DataSetupTime: 80, BusTurnAroundDuration: 15,
		},
		Specs: TimingSpec{
			TRC: 70, TACC: 70, TOE: 25, TDF: 25, TWC: 70,
			TAH: 30, TWP: 30, TWPH: 20, TDS: 30, TCEPH: 20,
		},
	},
}

// LookupFlash finds a flash by the 4 IDs returned from the READ_ID command.
// Returns nil if not found.
func LookupFlash(manufID, devID, devID2, devID3 string) *Flash {
	// Firmware sends the low byte. Accept zero-padded datasheet IDs too.
	if len(manufID) == 4 && manufID[:2] == "00" {
		manufID = manufID[2:]
	}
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
