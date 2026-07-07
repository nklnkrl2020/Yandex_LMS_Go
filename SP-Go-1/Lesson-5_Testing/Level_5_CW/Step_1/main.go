package main

//=============================================================================================================================
	// Программист Арсений заинтересовался футболом, но просто играть ему мало.
	// Он решил проанализировать результаты своей любимой команды и помочь улучшить их.

	// Программа для анализа должна:

	// Хранить данные о каждом футболисте: Имя, Голы, Промахи и Помощь.
	// Рассчитывать рейтинг для каждого игрока по формуле: (Голы + Помощь / 2) / Промахи (если количество промахов равно нулю, то Голы + Помощь / 2).
	// Сортировка по:
	// Убыванию количества голов (функция goalsSort(players []Player) []Player)
	// Убыванию рейтинга (функция ratingSort(players []Player) []Player)
	// Убыванию отношения голов к промахам (функция gmSort(players []Player) []Player)
	// Если рейтинг одинаковый, то во всех функциях необходимо сортировать по имени (Name) в алфавитном порядке.

	// Также нужно реализовать такую структуру:
	// type Player struct {
	//     Name      string
	//     Goals     int
	//     Misses    int
	//     Assists   int
	//     Rating    float64
	// }

	// и вспомогательный метод calculateRating() для расчёта поля Rating на основе входных данных.
	// Конструктор NewPlayer(name string, goals, misses, assists int) 
	// Player создаёт нового игрока и вычисляет его рейтинг с помощью calculateRating().
//=============================================================================================================================

import "sort"

type Player struct {
    Name      string
    Goals     int
    Misses    int
    Assists   int
    Rating    float64
}
func (p * Player) calculateRating(){
    if (p.Misses == 0){
        p.Rating = float64(p.Goals) + float64(p.Assists) / 2
    }else{
        p.Rating = (float64(p.Goals) + float64(p.Assists) / 2) / float64(p.Misses)
    }
}

func NewPlayer(name string, goals, misses, assists int) Player{
    var p Player
    p.Name = name
    p.Goals = goals
    p.Misses = misses
    p.Assists = assists
    p.calculateRating()
    return p
}

func goalsSort(players []Player) []Player{
    sort.Slice(players,func(a,b int)bool{
        pa := players[a]
        pb := players[b]
        if pa.Goals == pb.Goals{
            return pa.Name < pb.Name
        }
        return pa.Goals > pb.Goals
    })
    return players
}

func ratingSort(players []Player) []Player{
    sort.Slice(players,func(a,b int)bool{
        pa := players[a]
        pb := players[b]
        if pa.Rating == pb.Rating{
            return pa.Name < pb.Name
        }
        return pa.Rating > pb.Rating
    })
    return players
}

func gmSort(players []Player) []Player{
    sort.Slice(players,func(a,b int)bool{
        ratio_a := 0.0
        ratio_b := 0.0
        pa := players[a]
        pb := players[b]
        if pa.Misses != 0{
            ratio_a = float64(pa.Goals) / float64(pa.Misses)
        }else{
            ratio_a = float64(pa.Goals)
        }
        if pb.Misses != 0{
            ratio_b = float64(pb.Goals) / float64(pb.Misses)
        }else{
            ratio_b = float64(pb.Goals)
        }
        if ratio_a == ratio_b{
            return pa.Name < pb.Name
        }
        return ratio_a > ratio_b

    })
    return players
}