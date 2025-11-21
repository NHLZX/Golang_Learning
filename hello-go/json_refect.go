package main

import (
	"encoding/json"
	"fmt"
)

type Movie struct {
	Title string   `json:"title"`
	Year  int      `json:"year"`
	Month int      `json:"month"`
	Day   int      `json:"day"`
	Actor []string `json:"actor"`
}

func main() {
	movie := Movie{Title: "The Shawshank Redemption", Year: 1994, Month: 9, Day: 23, Actor: []string{"Tim Robbins", "Morgan Freeman", "Bob Gunton"}}
	jsonStr, err := json.Marshal(movie)
	if err != nil {
		fmt.Println("json marshal failed:", err)
		return
	}
	fmt.Println(string(jsonStr))

	//解码
	myMovie := Movie{}
	err = json.Unmarshal(jsonStr, &myMovie)
	if err != nil {
		fmt.Println("json unmarshal failed:", err)
		return
	}
	fmt.Printf("%v\n", myMovie)
	fmt.Printf("%+v\n", myMovie)
}
