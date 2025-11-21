package main

import "fmt"

func PrintMap(CityMap map[string]string) {
	for key, value := range CityMap {
		fmt.Printf("Key: %s, Value: %s\n", key, value)
	}
}
func ChangeValue(CityMap map[string]string) {
	CityMap["NewYork"] = "纽约市"
}

func main() {
	CityMap := make(map[string]string)
	CityMap["NewYork"] = "New York"
	CityMap["LosAngeles"] = "Los Angeles"
	CityMap["Chicago"] = "Chicago"

	PrintMap(CityMap)
	ChangeValue(CityMap)
	delete(CityMap, "Chicago")
	delete(CityMap, "Shanghai")
	PrintMap(CityMap)
}
