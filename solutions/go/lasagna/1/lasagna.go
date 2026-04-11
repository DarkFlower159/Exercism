package lasagna

// TODO: define the 'OvenTime' constant
const OvenTime = 40
var layers int
var actual int
// RemainingOvenTime returns the remaining minutes based on the `actual` minutes already in the oven.
func RemainingOvenTime(actualMinutesInOven int) int {
    actual = OvenTime - actualMinutesInOven
    return actual
	panic("RemainingOvenTime not implemented")
}

// PreparationTime calculates the time needed to prepare the lasagna based on the amount of layers.
func PreparationTime(numberOfLayers int) int {
    layers = numberOfLayers * 2
    return layers
	panic("PreparationTime not implemented")
}

// ElapsedTime calculates the time elapsed cooking the lasagna. This time includes the preparation time and the time the lasagna is baking in the oven.
func ElapsedTime(numberOfLayers, actualMinutesInOven int) int {
    return actualMinutesInOven + PreparationTime(numberOfLayers)
	panic("ElapsedTime not implemented")
}
