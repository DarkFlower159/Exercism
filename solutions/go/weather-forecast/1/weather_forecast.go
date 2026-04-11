// Package weather does some code.
package weather

//CurrentCondition is a string used to indicate the weather condition.
var CurrentCondition string 
//CurrentLocation is a string used to indicate the city where weather is occuring.
var CurrentLocation string  

//Forecast returns the current weather condition for the given location.
func Forecast(city, condition string) string {
	CurrentLocation, CurrentCondition = city, condition
	return CurrentLocation + " - current weather condition: " + CurrentCondition
}
