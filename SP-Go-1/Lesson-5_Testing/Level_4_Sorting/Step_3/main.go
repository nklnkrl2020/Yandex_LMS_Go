package main

//=============================================================================================================================
	// Напишите программу, в которой тип Company реализует такой интерфейс:

	// type CompanyInterface interface{
	//     AddWorkerInfo(name, position string, salary, experience uint) error
	//     SortWorkers() ([]string, error) 
	// }

	// AddWorkerInfo — метод добавления информации о новых сотрудниках,
	// где name — имя сотрудника, position — должность, salary — зарплата, experience — стаж работы (месяцев).

	// SortWorkers — метод, который сортирует список сотрудников по доходу за время работы на предприятии (по убыванию),
	// должности (от высокой до низкой) и возвращает слайс формата: *имя* — *доход* — *должность*.
	// Допустимые должности в порядке убывания: «директор», «зам. директора», «начальник цеха», «мастер», «рабочий».
//=============================================================================================================================

import (
    "fmt"
    "errors"
    "sort"
)

type Worker struct{
    Name string
    Position string
    Salary uint
    ExperienceYears uint
}
type Company struct {
    Workers []Worker
}
func CorrectPosition(Position string) (bool,int){
    switch {
    case Position == "директор": return true,5
    case Position == "зам. директора" : return true,4
    case Position == "начальник цеха": return true,3
    case Position == "мастер": return true,2
    case Position == "рабочий": return true,1
        default : return false,0
    }
}
func (c *Company) AddWorkerInfo(Name, Position string, Salary, experience uint) error{
   if a,_ := CorrectPosition(Position); a == false{
        return errors.New("Некорректный ввод профессии!")
   }
    var w Worker
    w.Name = Name
    w.Position = Position
    w.Salary = Salary
    w.ExperienceYears = experience
    c.Workers = append(c.Workers, w)
    return nil
}
func (c *Company) SortWorkers() ([]string, error){
    if len(c.Workers) == 0 {
        return nil, errors.New("Слайс пустой нечего сортировать")
    }
    sort.Slice(c.Workers,func (i,j int)bool{
        wi := c.Workers[i]
        wj := c.Workers[j]
        Total_i := wi.Salary * wi.ExperienceYears
        Total_j := wj.Salary * wj.ExperienceYears
        if Total_i != Total_j{
            return Total_i > Total_j
        }
        _,ai := CorrectPosition(wi.Position)
        _,aj := CorrectPosition(wj.Position)
        return ai > aj
    })
    result := make([]string,len(c.Workers))
    for i,w := range c.Workers{
        w.Salary = w.Salary * w.ExperienceYears
        result[i] = fmt.Sprintf("%s — %d — %s", w.Name, w.Salary, w.Position)
    }
    return result,nil
}