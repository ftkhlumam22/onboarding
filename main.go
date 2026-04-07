package main

import (
	"bufio"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"
)

type PersonalData struct {
	FullName       string
	Address        string
	Age            *int
	ExpectedSalary *float64
	JobInterest    string
	Religion       string
	Gender         string
}

type PersonalBankData struct {
	BankName      string
	BankAccountNo string
}

type CompanyRegistration struct {
	PersonalData PersonalData
	BankData     PersonalBankData
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 0, 1024), 1024*1024)

	fmt.Println("=== Registrasi Karyawan ===")
	fmt.Println("Isi data di bawah ini. Kosongkan input untuk melihat nilai false.")
	fmt.Println()

	registration := CompanyRegistration{
		PersonalData: PersonalData{
			FullName:       readText(scanner, "Nama Lengkap"),
			Address:        readText(scanner, "Alamat"),
			Age:            readPositiveIntOptional(scanner, "Umur"),
			ExpectedSalary: readPositiveFloatOptional(scanner, "Expected Salary"),
			JobInterest:    readText(scanner, "Minat Pekerjaan"),
			Religion:       readText(scanner, "Agama"),
			Gender:         readText(scanner, "Gender"),
		},
		BankData: PersonalBankData{
			BankName:      readText(scanner, "Bank Name"),
			BankAccountNo: readText(scanner, "Bank Account"),
		},
	}

	printDetailedValidation(registration)
	printPersonalSummaryValidation(registration)
	printBankSummaryValidation(registration)
	printFinalValidation(registration)
}

func readText(scanner *bufio.Scanner, label string) string {
	fmt.Printf("%s: ", label)
	if !scanner.Scan() {
		return ""
	}
	return strings.TrimSpace(scanner.Text())
}

func readPositiveIntOptional(scanner *bufio.Scanner, label string) *int {
	for {
		raw := readText(scanner, label+" (angka, boleh kosong)")
		if raw == "" {
			return nil
		}

		value, err := strconv.Atoi(raw)
		if err != nil || value <= 0 {
			fmt.Println("Input tidak valid. Masukkan angka bulat lebih dari 0.")
			continue
		}

		return &value
	}
}

func readPositiveFloatOptional(scanner *bufio.Scanner, label string) *float64 {
	for {
		raw := readText(scanner, label+" (angka, boleh kosong)")
		if raw == "" {
			return nil
		}

		value, err := strconv.ParseFloat(raw, 64)
		if err != nil || value <= 0 {
			fmt.Println("Input tidak valid. Masukkan angka lebih dari 0.")
			continue
		}

		return &value
	}
}

func isFilled(value any) bool {
	return isFilledValue(reflect.ValueOf(value))
}

func isFilledValue(value reflect.Value) bool {
	if !value.IsValid() {
		return false
	}

	switch value.Kind() {
	case reflect.Interface, reflect.Pointer:
		if value.IsNil() {
			return false
		}
		return isFilledValue(value.Elem())
	case reflect.Struct:
		for i := 0; i < value.NumField(); i++ {
			if !isFilledValue(value.Field(i)) {
				return false
			}
		}
		return true
	case reflect.String:
		return strings.TrimSpace(value.String()) != ""
	case reflect.Slice, reflect.Array:
		if value.Len() == 0 {
			return false
		}
		for i := 0; i < value.Len(); i++ {
			if !isFilledValue(value.Index(i)) {
				return false
			}
		}
		return true
	case reflect.Map:
		return value.Len() > 0
	case reflect.Bool:
		return value.Bool()
	default:
		return !value.IsZero()
	}
}

func printDetailedValidation(data CompanyRegistration) {
	fmt.Println("\nRegistrasi Perusahaan :")
	fmt.Println("- Data Pribadi")
	fmt.Printf("- Nama Lengkap : %t\n", isFilled(data.PersonalData.FullName))
	fmt.Printf("- Alamat : %t\n", isFilled(data.PersonalData.Address))
	fmt.Printf("- Umur : %t\n", isFilled(data.PersonalData.Age))
	fmt.Printf("- Expected Salary : %t\n", isFilled(data.PersonalData.ExpectedSalary))
	fmt.Printf("- Minat Pekerjaan : %t\n", isFilled(data.PersonalData.JobInterest))
	fmt.Printf("- Agama : %t\n", isFilled(data.PersonalData.Religion))
	fmt.Printf("- Gender : %t\n", isFilled(data.PersonalData.Gender))
	fmt.Println("- Data Rekening Pribadi")
	fmt.Printf("- Bank Name : %t\n", isFilled(data.BankData.BankName))
	fmt.Printf("- Bank Account : %t\n", isFilled(data.BankData.BankAccountNo))
}

func printPersonalSummaryValidation(data CompanyRegistration) {
	fmt.Println("\nRegistrasi Perusahaan :")
	fmt.Printf("- Data Pribadi : %t\n", isFilled(data.PersonalData))
	fmt.Println("- Data Rekening Pribadi")
	fmt.Printf("- Bank Name : %t\n", isFilled(data.BankData.BankName))
	fmt.Printf("- Bank Account : %t\n", isFilled(data.BankData.BankAccountNo))
}

func printBankSummaryValidation(data CompanyRegistration) {
	fmt.Println("\nRegistrasi Perusahaan :")
	fmt.Println("- Data Pribadi")
	fmt.Printf("- Nama Lengkap : %t\n", isFilled(data.PersonalData.FullName))
	fmt.Printf("- Alamat : %t\n", isFilled(data.PersonalData.Address))
	fmt.Printf("- Umur : %t\n", isFilled(data.PersonalData.Age))
	fmt.Printf("- Expected Salary : %t\n", isFilled(data.PersonalData.ExpectedSalary))
	fmt.Printf("- Minat Pekerjaan : %t\n", isFilled(data.PersonalData.JobInterest))
	fmt.Printf("- Agama : %t\n", isFilled(data.PersonalData.Religion))
	fmt.Printf("- Gender : %t\n", isFilled(data.PersonalData.Gender))
	fmt.Printf("- Data Rekening Pribadi : %t\n", isFilled(data.BankData))
}

func printFinalValidation(data CompanyRegistration) {
	fmt.Printf("\nRegistrasi Perusahaan : %t\n", isFilled(data))
}
