package core

// DCType — phân loại data channel theo quy ước 3GPP.
type DCType int

const (
	DCBootstrap   DCType = iota // BDC (Nhóm 3)
	DCApplication               // ADC (Nhóm 4)
)

func (t DCType) String() string {
	if t == DCBootstrap {
		return "BDC"
	}
	return "ADC"
}

// BootstrapStreamIDMax — 3GPP: stream-id < 1000 là BDC, >= 1000 là ADC.
const BootstrapStreamIDMax uint16 = 1000

func ClassifyStream(id uint16) DCType {
	if id < BootstrapStreamIDMax {
		return DCBootstrap
	}
	return DCApplication
}