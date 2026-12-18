package company

import "fmt"

func RunDemo() {
	c := NewCompany()

	fmt.Println("=== Company ===")
	add(c, 1, FullTimeEmployee{ID: 1, Name: "Aida", MonthlySalary: 450000})
	add(c, 2, PartTimeEmployee{ID: 2, Name: "Bekzat", HourlyRate: 3000, HoursWorked: 40})
	add(c, 3, FullTimeEmployee{ID: 3, Name: "Dana", MonthlySalary: 520000})
	add(c, 1, PartTimeEmployee{ID: 1, Name: "Duplicate", HourlyRate: 1000, HoursWorked: 1})

	fmt.Println("--- All employees ---")
	c.ListEmployees()
}

func add(c *Company, id uint64, e Employee) {
	if err := c.AddEmployee(id, e); err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Printf("Employee %d added.\n", id)
}
