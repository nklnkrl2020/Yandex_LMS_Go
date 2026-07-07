package main

//=============================================================================================================================
	// Создайте структуру Employee с полями name (string), position (string), salary (float64) и bonus (float64).
	// Создайте метод CalculateTotalSalary для этой структуры, который будет рассчитывать общую зарплату работника (salary + bonus) по следующему формату:

	// Employee: Arseniy
	// Position: backend developer
	// Total Salary: 1000.02
//=============================================================================================================================

import "fmt"

type Employee struct{
    name string
    position string
    salary float64
    bonus float64
}

func (emp Employee) CalculateTotalSalary(){
    fmt.Printf("Employee: %s\n",emp.name)
    fmt.Printf("Position: %s\n",emp.position)
    total := emp.salary + emp.bonus
    fmt.Printf("Total Salary: %.2f\n",total)
}