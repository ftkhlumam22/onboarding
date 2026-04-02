package service

import (
	"day-1/model"
	"errors"
)

type ShippingService struct {
	order model.Order
}

func NewShippingService() *ShippingService {
	return &ShippingService{
		order: model.Order{
			PackageList: make([]model.Package, 0),
		},
	}
}

func (s *ShippingService) CreateOrder() {
	s.order = model.Order{
		PackageList: make([]model.Package, 0),
	}
}

func (s *ShippingService) AddPackage(name string, weight int) error {
	if name == "" || weight <= 0 {
		return errors.New("nama barang wajib diisi dan berat harus lebih dari 0")
	}

	s.order.PackageList = append(s.order.PackageList, model.Package{
		Name:   name,
		Weight: weight,
	})

	return nil
}

func (s *ShippingService) SelectDeliveryType(deliveryType model.DeliveryType) error {
	if deliveryType != model.Regular && deliveryType != model.Express {
		return errors.New("tipe pengiriman tidak tersedia")
	}

	s.order.DeliveryType = deliveryType
	return nil
}

func (s *ShippingService) CalculateTotalCost() (int, error) {
	if len(s.order.PackageList) == 0 {
		return 0, errors.New("order harus memiliki minimal 1 barang")
	}

	if s.order.DeliveryType != model.Regular && s.order.DeliveryType != model.Express {
		return 0, errors.New("tipe pengiriman wajib dipilih")
	}

	var totalWeight int
	for _, pkg := range s.order.PackageList {
		totalWeight += pkg.Weight
	}

	switch {
	case totalWeight < 500:
		s.order.ShippingCost = 10000
	case totalWeight <= 1000:
		s.order.ShippingCost = 15000
	default:
		s.order.ShippingCost = 20000
	}

	switch s.order.DeliveryType {
	case model.Regular:
		s.order.DeliveryCost = 10000
	case model.Express:
		s.order.DeliveryCost = 15000
	}

	s.order.TotalCost = s.order.ShippingCost + s.order.DeliveryCost
	return s.order.TotalCost, nil
}

func (s *ShippingService) SendOrder() (int, error) {
	totalCost, err := s.CalculateTotalCost()
	if err != nil {
		return 0, err
	}

	return totalCost, nil
}

func (s *ShippingService) GetOrder() model.Order {
	orderCopy := s.order
	orderCopy.PackageList = append([]model.Package(nil), s.order.PackageList...)
	return orderCopy
}

func (s *ShippingService) GetTotalWeight() int {
	var totalWeight int
	for _, pkg := range s.order.PackageList {
		totalWeight += pkg.Weight
	}

	return totalWeight
}
