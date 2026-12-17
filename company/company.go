package company

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (f FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Full time Employee, ID: %d. Name: %s, Monthly salary: %.2f", f.ID, f.Name, f.MonthlySalary)
}

func (p PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf("Part time Employee, ID: %d. Name: %s, Hourly rate: %.2f, Hours worked: %.2f", p.ID, p.Name, p.HourlyRate, p.HourlyRate)
}

type Company struct {
	employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{employees: make(map[uint64]Employee)}
}

func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}
	c.employees[id] = e
	return nil
}

func (c *Company) HasEmployee(id uint64) bool {
	_, ok := c.employees[id]
	return ok
}

func (c *Company) ListEmployees() {
	if len(c.employees) == 0 {
		fmt.Println("No employees")
		return
	}
	for _, e := range c.employees {
		fmt.Println(e.GetDetails())
	}
}

func RunMenu(scanner *bufio.Scanner) {
	company := NewCompany()

	for {
		fmt.Println("\n=== Company ===")
		fmt.Println("1. Add full-time   2. Add part-time   3. List employees   0. Back")
		fmt.Print("> ")

		if !scanner.Scan() {
			return
		}

		switch strings.TrimSpace(scanner.Text()) {
		case "1":
			fmt.Print("ID: ")
			if !scanner.Scan() {
				return
			}
			id, err := strconv.ParseUint(strings.TrimSpace(scanner.Text()), 10, 64)
			if company.HasEmployee(id) {
				fmt.Printf("Error: employee with ID %d already exists\n", id)
				continue
			}
			if err != nil {
				fmt.Println("Error: ID must be a positive number")
				continue
			}
			fmt.Print("Name: ")
			if !scanner.Scan() {
				return
			}
			name := strings.TrimSpace(scanner.Text())
			fmt.Print("Mountly salary: ")
			if !scanner.Scan() {
				return
			}
			salary, err := strconv.ParseFloat(strings.TrimSpace(scanner.Text()), 64)
			if err != nil {
				fmt.Println("Error: salary must be a number")
				continue
			}
			emp := FullTimeEmployee{ID: id, Name: name, MonthlySalary: salary}
			if err := company.AddEmployee(id, emp); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Employee added.")
			}

		case "2":
			fmt.Print("ID: ")
			if !scanner.Scan() {
				return
			}
			id, err := strconv.ParseUint(strings.TrimSpace(scanner.Text()), 10, 64)
			if company.HasEmployee(id) {
				fmt.Printf("Error: employee with ID %d already exists\n", id)
				continue
			}
			if err != nil {
				fmt.Println("Error: ID must be a positive number")
				continue
			}
			fmt.Print("Name: ")
			if !scanner.Scan() {
				return
			}
			name := strings.TrimSpace(scanner.Text())
			fmt.Print("Hourly rate: ")
			if !scanner.Scan() {
				return
			}
			rate, err := strconv.ParseFloat(strings.TrimSpace(scanner.Text()), 64)
			if err != nil {
				fmt.Println("Error: hourly rate must be a number")
				continue
			}
			fmt.Print("Hours worked: ")
			if !scanner.Scan() {
				return
			}
			worked, err := strconv.ParseFloat(strings.TrimSpace(scanner.Text()), 64)
			if err != nil {
				fmt.Println("Error: hours worked must be a number")
				continue
			}
			emp := PartTimeEmployee{ID: id, Name: name, HourlyRate: rate, HoursWorked: worked}
			if err := company.AddEmployee(id, emp); err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Employee added.")
			}

		case "3":
			company.ListEmployees()

		case "0":
			return

		default:
			fmt.Println("Invalid choice.")
		}
	}
}
