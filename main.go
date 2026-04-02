package main

import (
	"bufio"
	"day-1/helper"
	"day-1/model"
	"day-1/service"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	shippingService := service.NewShippingService()
	shippingService.CreateOrder()

	for {
		tampilkanDashboard(shippingService)
		fmt.Print("Pilih menu: ")

		if !scanner.Scan() {
			fmt.Println("\nInput berhenti.\n")
			return
		}

		menu, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
		if err != nil {
			fmt.Println("Pilihan harus berupa angka.")
			continue
		}

		fmt.Println("")

		switch menu {
		case 1:
			tambahBarang(scanner, shippingService)
		case 2:
			pilihTipePengiriman(scanner, shippingService)
		case 3:
			hitungTotal(shippingService)
		case 4:
			if kirimOrder(shippingService) {
				return
			}
		case 5:
			fmt.Println("Program ditutup.")
			return
		default:
			fmt.Println("Menu tidak tersedia.")
		}
	}
}

func tampilkanDashboard(shippingService *service.ShippingService) {
	order := shippingService.GetOrder()

	fmt.Println()
	fmt.Println("Dashboard Order Pengiriman")
	fmt.Println(helper.Separator(50))
	fmt.Printf("Jumlah barang  : %d\n", len(order.PackageList))
	fmt.Printf("Total berat    : %d gram\n", shippingService.GetTotalWeight())

	if order.DeliveryType == model.Regular || order.DeliveryType == model.Express {
		fmt.Printf("Tipe kirim     : %s\n", order.DeliveryType.String())
	} else {
		fmt.Println("Tipe kirim     : Belum dipilih")
	}

	if len(order.PackageList) > 0 {
		fmt.Println("Daftar barang  :")
		for i, pkg := range order.PackageList {
			fmt.Printf("%d. %s (%d gram)\n", i+1, pkg.Name, pkg.Weight)
		}
	} else {
		fmt.Println("Daftar barang  : Belum ada")
	}

	fmt.Println(helper.Separator(50))
	fmt.Println("1. Tambah barang")
	fmt.Println("2. Pilih tipe pengiriman")
	fmt.Println("3. Hitung total biaya")
	fmt.Println("4. Kirim order")
	fmt.Println("5. Keluar")
}

func tambahBarang(scanner *bufio.Scanner, shippingService *service.ShippingService) {
	fmt.Print("Nama barang: ")
	if !scanner.Scan() {
		fmt.Println("\nInput berhenti.")
		os.Exit(0)
	}
	name := strings.TrimSpace(scanner.Text())

	fmt.Print("Berat barang (gram): ")
	if !scanner.Scan() {
		fmt.Println("\nInput berhenti.")
		os.Exit(0)
	}

	weight, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
	if err != nil {
		fmt.Println("Berat harus berupa angka.")
		return
	}

	if err := shippingService.AddPackage(name, weight); err != nil {
		fmt.Println("Gagal menambahkan barang:", err)
		return
	}

	fmt.Println("Barang berhasil ditambahkan.")
}

func pilihTipePengiriman(scanner *bufio.Scanner, shippingService *service.ShippingService) {
	fmt.Println("Pilih tipe pengiriman:")
	fmt.Println("1. Regular")
	fmt.Println("2. Express")
	fmt.Print("Tipe pengiriman: ")

	if !scanner.Scan() {
		fmt.Println("\nInput berhenti.")
		os.Exit(0)
	}

	deliveryNum, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
	if err != nil {
		fmt.Println("Pilihan tipe pengiriman harus berupa angka.")
		return
	}

	if err := shippingService.SelectDeliveryType(model.DeliveryType(deliveryNum)); err != nil {
		fmt.Println("Gagal memilih tipe pengiriman:", err)
		return
	}

	fmt.Println("Tipe pengiriman berhasil dipilih.")
}

func hitungTotal(shippingService *service.ShippingService) {
	totalCost, err := shippingService.CalculateTotalCost()
	if err != nil {
		fmt.Println("Gagal menghitung total biaya:", err)
		return
	}

	fmt.Printf("Total cost: %d\n", totalCost)
}

func kirimOrder(shippingService *service.ShippingService) bool {
	totalCost, err := shippingService.SendOrder()
	if err != nil {
		fmt.Println("Gagal mengirim order:", err)
		return false
	}

	fmt.Printf("Order sent, total cost: %d\n", totalCost)
	return true
}
