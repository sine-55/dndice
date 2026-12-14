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

	if DiceType == 10 { // a d10 has numbers 0 through 9 (for some reason)
		for range NumRolls {
			sum += rand.Intn(DiceType)
		}
	} else { // all other dice are normal
		for range NumRolls {
			sum += rand.Intn(DiceType) + 1
		}
	}

	return
}

// parse arguments

func ParseArgs(args []string) (NumRolls int, DiceType int, err error) {
	// note that for the moment, only the first argument supplied is read. subsequent arguments are ignored.

	//validate the first argument
	if len(args) == 1 { // nothing entered as argument
		err = fmt.Errorf("No arguments supplied. Please add your desired dice as an argument, e.g. 2d20")
	} else { // there is an argument, let's check if it's valid :)

		// find where in the string the 'd' char is
		var dIndex int
		var arg1Valid bool = false
		for i, char := range args[1] { // iterate over the string and break when found
			if char == 'd' {
				dIndex = i
				arg1Valid = true
				break
			}
		}
		if !arg1Valid {
			err = fmt.Errorf("Invalid argument: no \"d\" character found")
			return
		}

		//extract number of rolls
		var NumRollsStr string
		if dIndex == 0 { // e.g. d20 so only one roll required
			NumRolls = 1
		} else { // e.g. 2d20 -- the first characters must be extracted and converted into int
			NumRollsStr = args[1][0:dIndex]
			NumRolls, err = strconv.Atoi(NumRollsStr)
		}
		if err != nil { // error during string conversion
			err = fmt.Errorf("%s is not a number", NumRollsStr)
			return
		}

		//extract dice type
		DiceTypeStr := args[1][dIndex+1:]
		if DiceTypeStr == "%" {
			DiceType = 100
		} else {
			DiceType, err = strconv.Atoi(DiceTypeStr)
		}
		if err != nil {
			err = fmt.Errorf("%s is not a number", DiceTypeStr)
		}
	}
	return // no need to check if err != nil after this
}

func main() {
	NumRolls, DiceType, ParseErr := ParseArgs(os.Args)

	sum, RollDiceErr := RollDice(NumRolls, DiceType)

	if ParseErr != nil {
		fmt.Printf("Error: %s\nInvalid argument: %s\n", ParseErr, os.Args[1])
	} else if RollDiceErr != nil {
		fmt.Printf("Error: %s\n", RollDiceErr.Error())
	} else {
		fmt.Printf("Sum of %s: %d", os.Args[1], sum)
	}
}
