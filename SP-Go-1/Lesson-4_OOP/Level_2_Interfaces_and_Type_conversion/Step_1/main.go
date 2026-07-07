package main

//=============================================================================================================================
	// Создайте интерфейс Shape с методом Area() float64, который будет возвращать площадь фигуры.
	// Создайте структуры Circle с полем radius (float64) и Rectangle с полями width (float64) и height (float64),
	// которые будут реализовывать этот интерфейс.
//=============================================================================================================================

import "math"

type Sphape interface{
    Area() float64
}

type Circle struct{
    radius float64
}

type Rectangle struct{
    width float64
    height float64
}

func (c Circle) Area() float64{
    a := math.Pi * c.radius * c.radius
    return a
}

func (r Rectangle) Area() float64{
    a := r.width * r.height
    return a
}