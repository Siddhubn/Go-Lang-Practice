package main

import (
	"fmt"
	"math"
)

type shape interface {
	area() float64
	circumf() float64
}

type square struct {
	length float64
}

type circle struct {
	radius float64
}

// square methods
func (s square) area() float64 {
	return s.length * s.length
}

func (s square) circumf() float64 {
	return 4 * s.length
}

// circle methods
func (c circle) area() float64 {
	return math.Pi * c.radius * c.radius
}

func (c circle) circumf() float64 {
	return 2 * math.Pi * c.radius
}

func printShapeInfo(s shape) {
	fmt.Printf("area: %0.2f\n", s.area())
	fmt.Printf("circumference: %0.2f\n", s.circumf())
}

func ruin() {
	shapes := []shape{
		square{length: 5.6},
		circle{radius: 3.4},
		circle{radius: 4.5},
		square{length: 2.8},
	}
	for _, s := range shapes {
		printShapeInfo(s)
		fmt.Println("-------------")
	}
}
