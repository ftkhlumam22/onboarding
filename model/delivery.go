package model

type DeliveryType int

const (
	Regular DeliveryType = iota + 1
	Express
)

func (d DeliveryType) String() string {
	switch d {
	case Regular:
		return "Regular"
	case Express:
		return "Express"
	default:
		return "Pengiriman Tidak Tersedia"
	}
}

type Delivery struct {
	DeliveryType DeliveryType
	Price        int
}
