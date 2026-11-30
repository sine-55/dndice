package main

import (
	"fmt"
	"math/rand"
	"os"
	"strconv"
)

// input string should be in form dndice ndx, where n=NumRolls & x = DiceType

func RollDice(NumRolls int, DiceType int) (sum int, err error) {
	sum = 0
	if NumRolls < 1 {
		err = fmt.Errorf("The number %v is too small!", NumRolls)
		return
	} else if NumRolls > 9999 {
		err = fmt.Errorf("The number %v is too large!", NumRolls)
		return
	}
	if DiceType != 4 && DiceType != 6 && DiceType != 8 && DiceType != 10 && DiceType != 12 && DiceType != 20 && DiceType != 100 {
		err = fmt.Errorf("d%v is not a valid die", DiceType)
		return
	}

	for range NumRolls {
		sum += rand.Intn(DiceType-1) + 1
	}
	return
}

func main() {
	//declaration and init
	var err error
	var sum, NumRolls, DiceType int
	args := os.Args

	// note that for the moment, only the first argument supplied is read. subsequent arguments are ignored.

	//validate the argument
	if len(args) == 1 { // nothing entered as argument
		err = fmt.Errorf("No arguments supplied. Please add your desired dice as an argument, e.g. 2d20")
	} else { // there is an argument, let's check if it's valid :)

		// find where in the string the 'd' char is
		var dIndex int
		var arg1Valid bool = false
		for i, char := range args[1] {
			if char == 'd' {
				dIndex = i
				arg1Valid = true
				break
			}
		}

		//extract number of rolls
		var strExtractionErr error
		if dIndex == 0 { // e.g. d20 so only one roll required
			NumRolls = 1
		} else { // e.g. 2d20 -- the first characters must be extracted and converted into int
			NumRollsStr := args[1][0:dIndex]
			NumRolls, strExtractionErr = strconv.Atoi(NumRollsStr)
		}

		//extract dice type
		DiceTypeStr := args[1][dIndex+1:]
		if DiceTypeStr == "%" {
			DiceType = 100
		} else {
			DiceType, strExtractionErr = strconv.Atoi(DiceTypeStr)
		}

		var rollDiceErr error
		sum, rollDiceErr = RollDice(NumRolls, DiceType)

		if rollDiceErr != nil || strExtractionErr != nil {
			arg1Valid = false
		}

		if !arg1Valid {
			err = fmt.Errorf("Invalid argument: %s", args[1])
		}
	}

	if err != nil {
		fmt.Printf("Error: %s", err.Error())
	} else {
		fmt.Printf("Sum of %dd%d: %d", NumRolls, DiceType, sum)
	}
}
