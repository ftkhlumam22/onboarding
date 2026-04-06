package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"day-2-factory-design-pattern/factory"
	"day-2-factory-design-pattern/model"
	"day-2-factory-design-pattern/usecase"
)

func main() {
	if err := run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(in io.Reader, out io.Writer) error {
	scanner := bufio.NewScanner(in)

	validatorFactory := factory.NewRoleValidatorFactory()
	accessChecker := usecase.NewAccessChecker(validatorFactory)

	name, err := prompt(scanner, out, "Masukkan nama user: ")
	if err != nil {
		return err
	}

	role, err := prompt(scanner, out, "Masukkan role user (A/B): ")
	if err != nil {
		return err
	}

	if _, err := fmt.Fprintln(out, "Daftar module:"); err != nil {
		return err
	}

	for _, module := range model.AvailableModules {
		if _, err := fmt.Fprintf(out, "- %d: %s\n", module.ID, module.Name); err != nil {
			return err
		}
	}

	moduleInput, err := prompt(scanner, out, "Masukkan module (contoh 1,2,3): ")
	if err != nil {
		return err
	}

	modules, err := accessChecker.ParseModules(moduleInput)
	if err != nil {
		return err
	}

	user := model.User{
		Name: strings.TrimSpace(name),
		Role: strings.TrimSpace(role),
	}

	moduleWithoutAccess, valid, err := accessChecker.ValidateUserAccess(user, modules)
	if err != nil {
		return err
	}

	if !valid {
		_, err = fmt.Fprintf(out, "user %s tidak memiliki akses ke module %d\n", user.Name, moduleWithoutAccess)
		return err
	}

	_, err = fmt.Fprintf(out, "user %s berhasil mengakses module\n", user.Name)
	return err
}

func prompt(scanner *bufio.Scanner, out io.Writer, message string) (string, error) {
	if _, err := fmt.Fprint(out, message); err != nil {
		return "", err
	}

	if !scanner.Scan() {
		if err := scanner.Err(); err != nil {
			return "", err
		}
		return "", errors.New("input dihentikan")
	}

	return scanner.Text(), nil
}
