package main 

import ( 
	"fmt"
)

func main() {

	//variables of type int and float
	view := 1000
	views2 := 2000

	totalViews := view + views2
	fmt.Println("Total Views:", totalViews)

	likes := 500
	likes ++
	likes ++

	avgViews := totalViews / 2

	
	fmt.Println("Average Views:", avgViews)
	fmt.Println("Likes:", likes)

	//FLOAT
	rating := 4.5
	fmt.Println("Rating:", rating)

	//Calculating average rating
	rating1 := 4.0
	rating2 := 5.0
	avgRating := (rating1 + rating2) / 2
	fmt.Println("Average Rating:", avgRating)
}