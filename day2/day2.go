package day2

import (
	"fmt"
	"iter"
)

func InfiniteRunes() iter.Seq[rune] {
	pattern := "roygbv"
	return func(yield func(rune) bool) {
		for {
			for _, r := range pattern {
				if !yield(r) {
					return
				}
			}
		}
	}
}

var input = "ogogbrrrbgovgrorgbvvgrrgvbbgggrrgvorrvorvvgoggrbbovgrgvobgboooovbvrgoogvbbvgrrrrbovoorgbovrbvvrbvrorbboovbgrggogrbovbgvrrrrobvovvrvgrvvgbgbggggvbgvbrggoorbvrbvrvgrvoggvbggorbbgroborvrovrvvorvrgogvorgobgggoogggvggrorvbgrvrorgggbvvgbrvbbgoorbvrovvorrorboboooggooovvorborggbboobrroobvbbvvorgggrogrorgovbvbvvroborbrboororbvrgoborvgovorrgvvvgororrbrovbbrvvrbrgoggvvrvvbrbrggrrgvvobggrggvgrororoggbvrbororvgvvovvvvvrrrgvovbvrgbgrggvovogbvgvgrbrorbgogrorrgvbggbgrvgbrgggobggrggrrrgvbobvvrgobgvgobbgrgrrbvbovrorbbvbobvvoboogovvgrobbborovogbggobvrvvgrvogooorrbvrgrorrbvgbgvvbrbrrrrvgvbbovvrbborrrbgrgovrggrvovrvrggvoovboovbvvrbvgrgggovvogrborrvogogbooggvrbbrrovgvgrgogrgbbrvrrrovgvobbvrorrgrvrrovvrvvogbgbgvbroovogobgvrgoggggrbrgrbovobvvgvgborvovbvbbbvoroboobgogorrrbvrvgrvgrvvgvogvogvrgvvgrrorvogvgvgrggrrggvrvvvrvggrrborgrogoroorgrborbooggbrvoorobbvboogrvrvbvobogobbvvgorrvgvvogboroovrbogrvovroggbrbbooroovggvvgroorvgrgboogogorobrggvbgvbvoorbbrvrbvrvgvgrbgvbbovbgvggbrogvgbgbrbovorgvggggrgvvvvrrvroovgvvoogorrgoovoroorrrboogvrobvggorvogrggogoovorvvbbvgrvgrbbrovoororrvvbobvgbvgoogogorbbobgvbbb"

//var input = "roygbvroygbvroygbv"

func RunPart1() {

	sum := 0
	counter := -1
	pos := 0
	for r := range InfiniteRunes() {
		//fmt.Printf("%c\n", r)
		counter++
		i := input[pos]
		if r == rune(i) {
			sum += counter
			counter = 0
			pos++
		}
		if pos >= len(input) {
			break
		}
	}

	fmt.Printf("%s = %d ", input, sum)
}

func RunPart2() {
	runeCounter := map[rune]int{
		'r': 0,
		'o': 0,
		'y': 0,
		'g': 0,
		'b': 0,
		'v': 0,
	}
	for _, r := range input {
		runeCounter[r]++
	}

	var prev = 'r'
	totalDistance := 0

	//sequence for max distance is r -> v -> b -> g -> y -> o
	for _, r := range []rune{'r', 'v', 'b', 'g', 'y', 'o'} {
		if runeCounter[r] == 0 {
			continue
		}

		distance1 := getDistance(prev, r)
		prev = r
		distance2 := (runeCounter[r] - 1) * 6
		totalDistance += distance1 + distance2
		fmt.Printf("prev = %c, current = %c, distance1 = %d, distance2 = %d\n", prev, r, distance1, distance2)

	}

	fmt.Printf("TotalDistance = %d\n", totalDistance)
}

func getDistance(from, to rune) int {
	distance := -1
	for i := range InfiniteRunes() {
		if i == to && distance > 0 {
			break
		}
		if i == from {
			distance = 0
		}
		if distance >= 0 {
			distance++
		}
	}
	return distance
}
