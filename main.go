package main

import "fmt"

// Структура для хранения данных о сотруднике
type Employee struct {
	FirstName string
	LastName  string
	Age       uint8
	Position  string
	Salary    uint
}

// Интерфейс для вывода информации
type Displayable interface {
	ShowInfo()
}

type Employees struct {
	Storage []Employee
}

// Добавление сотрудника
func (e *Employees) AddEmployee(fName string, lName string, age uint8, position string, salary uint) {
	e.Storage = append(e.Storage, Employee{fName, lName, age, position, salary})
}

func (e Employee) ShowInfo() {
	fmt.Println("_________________________________________________")
	fmt.Println(e.FirstName, " ", e.LastName, " ", e.Age, " лет.")
	fmt.Println("Должность ", e.Position, " Оклад ", e.Salary, " руб.")
}

// Функция фильтрации сотрудников по возрасту и зарплате
func FilterEmployees(employees []Employee, minAge uint8, minSalary uint) []Employee {
	var filtered []Employee
	for _, e := range employees {
		if minAge == 0 || e.Age >= minAge {
			if minSalary == 0 || e.Salary >= minSalary {
				filtered = append(filtered, e)
				// e.ShowInfo()
			}
		}
	}
	return filtered
}

func main() {
	// Инициализация списка сотрудников
	empl := Employees{}
	empl.AddEmployee("Иван", "Нестеров", 36, "токарь", 140000)
	empl.AddEmployee("Ольга", "Белова", 23, "бухгалтер", 70000)
	empl.AddEmployee("Ирина", "Ильченко", 22, "менеджер", 80000)
	empl.AddEmployee("Сергей", "Лукин", 57, "водитель-экспедитор", 90000)
	empl.AddEmployee("Алексей", "Гришин", 32, "инженер ОТК", 100000)
	empl.AddEmployee("Олег", "Стеклов", 62, "охранник", 60000)

	var MinAge uint8
	var MinSalary uint
	fmt.Println("Введите минимальный возвраст (0 если не нужен фильтр по возрасту)")
	fmt.Scanln(&MinAge)
	fmt.Println("Введите минимальный оклад (0 если не нужен фильтр по окладу)")
	fmt.Scanln(&MinSalary)

	fmt.Println("Сотрудники:")
	for _, e := range FilterEmployees(empl.Storage, MinAge, MinSalary) {
		e.ShowInfo()
	}
}
