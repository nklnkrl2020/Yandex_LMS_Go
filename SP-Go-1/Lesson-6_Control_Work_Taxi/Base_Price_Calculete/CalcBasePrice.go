package Base_Price_Calculete

//=============================================================================================================================
	// Напишите программу, которая рассчитывает базовую тарифную сетку для нашего проекта.

	// Для этого реализуйте структуру TripParameters с полями Distance (float64) и Duration (float64).
	// Также реализуйте функцию CalculateBasePrice, которая рассчитывает базовую цену по формуле:
	// Distance * pricePerKm + Duration * pricePerMinute. 
	// Значения pricePerKm и pricePerMinute вынесите в константы с соответствующими значениями 10.0 и 2.0.

	// Примечания
	// Программа должна находиться в пакете main для тестирования.
//=============================================================================================================================

type TripParameters struct{
    Distance float64
    Duration float64
}
const(
    pricePerKm = 10.0
    pricePerMinute = 2.0
)
func CalculateBasePrice(tp TripParameters)float64{
    ans :=  tp.Distance * pricePerKm + tp.Duration * pricePerMinute
    return ans
}

