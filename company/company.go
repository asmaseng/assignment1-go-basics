package company

import (
	"fmt"
)

type Employee interface {
	GetDetails() string
}

type FullTimeEmployee struct {
	ID            uint64
	Name          string
	MonthlySalary float64
}

func (e FullTimeEmployee) GetDetails() string {
	return fmt.Sprintf(
		"ID: %d | Name: %s | Monthly Salary: %.2f",
		e.ID, e.Name, e.MonthlySalary,
	)
}

type PartTimeEmployee struct {
	ID          uint64
	Name        string
	HourlyRate  float64
	HoursWorked float64
}

func (e PartTimeEmployee) GetDetails() string {
	return fmt.Sprintf(
		"ID: %d | Name: %s | Hourly Rate: %.2f | Hours Worked: %.2f",
		e.ID, e.Name, e.HourlyRate, e.HoursWorked,
	)
}

type Company struct {
	Employees map[uint64]Employee
}

func NewCompany() *Company {
	return &Company{
		Employees: make(map[uint64]Employee),
	}
}

func (c *Company) AddEmployee(id uint64, e Employee) error {
	if _, exists := c.Employees[id]; exists {
		return fmt.Errorf("employee with ID %d already exists", id)
	}

	c.Employees[id] = e
	return nil
}

func (c *Company) ListEmployees() {
	fmt.Println("\n=== Employees ===")

	if len(c.Employees) == 0 {
		fmt.Println("No employees found.")
		return
	}

	for _, employee := range c.Employees {
		fmt.Println(employee.GetDetails())
	}
}

func Run() {
	company := NewCompany()

	for {
		fmt.Println("\n=== Company ===")
		fmt.Println("1. Add Full-Time Employee")
		fmt.Println("2. Add Part-Time Employee")
		fmt.Println("3. List Employees")
		fmt.Println("0. Back")
		fmt.Print("Choose: ")

		var choice int
		fmt.Scanln(&choice)

		switch choice {
		case 1:
			var id uint64
			var name string
			var salary float64

			fmt.Print("ID: ")
			fmt.Scanln(&id)

			fmt.Print("Name: ")
			fmt.Scanln(&name)

			fmt.Print("Monthly Salary: ")
			fmt.Scanln(&salary)

			err := company.AddEmployee(id, FullTimeEmployee{
				ID:            id,
				Name:          name,
				MonthlySalary: salary,
			})

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Employee added!")
			}

		case 2:
			var id uint64
			var name string
			var rate, hours float64

			fmt.Print("ID: ")
			fmt.Scanln(&id)

			fmt.Print("Name: ")
			fmt.Scanln(&name)

			fmt.Print("Hourly Rate: ")
			fmt.Scanln(&rate)

			fmt.Print("Hours Worked: ")
			fmt.Scanln(&hours)

			err := company.AddEmployee(id, PartTimeEmployee{
				ID:          id,
				Name:        name,
				HourlyRate:  rate,
				HoursWorked: hours,
			})

			if err != nil {
				fmt.Println("Error:", err)
			} else {
				fmt.Println("Employee added!")
			}

		case 3:
			company.ListEmployees()

		case 0:
			return

		default:
			fmt.Println("Invalid choice!")
		}
	}
}
