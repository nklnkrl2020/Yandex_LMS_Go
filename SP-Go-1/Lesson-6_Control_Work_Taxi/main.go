package main 

import (
	. "Taxi-project/Base_Price_Calculete"
	. "Taxi-project/Traffic_Congestion"
	. "Taxi-project/Weather_Conditions"
	. "Taxi-project/AGG_All_Factors"
	
	"time"
	"fmt"
)

func main() {

	// calculator := MyPriceCalculator{
	// 	PriceCalculator: PriceCalculator{
	// 		TrafficClient: &RealTrafficClient{},
	// 	},
	// }

	calculator := MyPriceCalculator{}
	calculator.TrafficClient = &RealTrafficClient{} // В продакшене используется настоящий клиент, а мы подключим структуру-заглушку для имитации его работы
    
    price := calculator.CalculatePrice(
        TripParameters{Distance: 8.5, Duration: 20},
        time.Now(),
        WeatherData{HeavyRain, 10},
        55.751244, 37.618423,
    )
    
    fmt.Printf("Ваша цена: %.0f руб.\n", price)
}