package AGG_All_Factors

//=============================================================================================================================

//=============================================================================================================================

import (
	. "Taxi-project/Base_Price_Calculete"
	. "Taxi-project/Time_Coef"
	. "Taxi-project/Traffic_Congestion"
	. "Taxi-project/Weather_Conditions"
	"time"
	"math"
)

type MyPriceCalculator struct {
    PriceCalculator
}

func (c *MyPriceCalculator) CalculatePrice(trip TripParameters, now time.Time, weather WeatherData, lat, lng float64) float64 {
    base := CalculateBasePrice(trip)
    timeMult := GetTimeMultiplier(now)
    weatherMult := GetWeatherMultiplier(weather)
    trafficMult := GetTrafficMultiplier(c.TrafficClient.GetTrafficLevel(lat, lng))

    finalPrice := base * timeMult * weatherMult * trafficMult

    return ApplyPriceLimits(math.Round(finalPrice))
}