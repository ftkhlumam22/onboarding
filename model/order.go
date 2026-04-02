package model

type Order struct {
	PackageList  []Package
	DeliveryType DeliveryType
	DeliveryCost int
	ShippingCost int
	TotalCost    int
}
