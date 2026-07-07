package Weather_Conditions

//=============================================================================================================================
	// Напишите программу, которая возвращает коэффициент в зависимости от загруженности дорог. 
	// Для этого напишите функцию func GetWeatherMultiplier(weather WeatherData) float64 

	// Изначальный коэффициент равен 1.0. 
	// Если идёт сильный дождь, нужно увеличить его на 0.2;
	// если снег — на 0.15; в обычный дождь — на 0.125; 
	// если скорость ветра больше 15 — на 0.1.
//=============================================================================================================================

type WeatherCondition int

const (
    Clear WeatherCondition = iota // Ключевое слово iota присваивает каждой константе числовое значение по порядку (0, 1, 2, 3 и т.д.)
    Rain
    HeavyRain
    Snow
)

type WeatherData struct {
    Condition WeatherCondition
    WindSpeed int
}

func GetWeatherMultiplier(weather WeatherData) float64{
    var coef float64 = 1.0
    var ans float64 = coef
    if weather.Condition == HeavyRain{
        ans += coef * 0.2
    }
    if weather.Condition == Snow{
        ans += coef * 0.15
    }
    if weather.Condition == Rain{
        ans += coef * 0.125
    }
    if weather.WindSpeed > 15 {
        ans += coef * 0.1
    }
    return ans
}