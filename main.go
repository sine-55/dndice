package main

import (
	"fmt"
	"math/rand"
	"os"
	"strconv"
)

// input string should be in form dndice ndx, where n=NumRolls & x = DiceType

func RollDice(NumRolls int, DiceType int) (sum int) {
	sum = 0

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

func ParseArgs(args []string) (NumRolls int, DiceType int, errs []error) {
	// note that for the moment, only the first argument supplied is read. subsequent arguments are ignored.

	//validate the first argument
	if len(args) == 1 { // nothing entered as argument
		errs = append(errs, fmt.Errorf("No arguments supplied! Please add your desired dice as an argument, e.g. 2d20."))
		return
	}
	// if we're still here, there is an argument, let's check if it's valid :)

	// find where in the string the 'd' char is
	var dIndex int
	var dFound bool = false

	for i, char := range args[1] { // iterate over the string and break when found.
		if char == 'd' {
			dIndex = i
			dFound = true
			break
		}
	}

	if !dFound {
		errs = append(errs, fmt.Errorf("No \"d\" character found!"))
		return // we return here as nothing further will work if there no "d" character
	}

	//extract number of rolls
	var NumRollsStr string
	var tempErr error

	if dIndex == 0 { // e.g. d20 so only one roll required
		NumRolls = 1
	} else { // e.g. 2d20 -- the first characters must be extracted and converted into int
		NumRollsStr = args[1][0:dIndex]
		NumRolls, tempErr = strconv.Atoi(NumRollsStr)
	}

	if tempErr != nil { // error during string conversion
		errs = append(errs, fmt.Errorf("\"%s\" is not a number!", NumRollsStr))
	} else if NumRolls < 1 { // check if the number of rolls is sensible
		errs = append(errs, fmt.Errorf("The number %d is too small!", NumRolls))
	} else if NumRolls > 9999 {
		errs = append(errs, fmt.Errorf("The number %d is too large!", NumRolls))
	}

	//extract dice type
	DiceTypeStr := args[1][dIndex+1:]
	if DiceTypeStr == "%" {
		DiceType = 100
	} else {
		DiceType, tempErr = strconv.Atoi(DiceTypeStr)
	}
	if tempErr != nil {
		errs = append(errs, fmt.Errorf("\"%s\" is not a number!", DiceTypeStr))
	} else if DiceType != 4 && DiceType != 6 && DiceType != 8 && DiceType != 10 && DiceType != 12 && DiceType != 20 && DiceType != 100 { // check if the input corresponds to an actual die found in D&D
		errs = append(errs, fmt.Errorf("\"d%v\" is not a valid die!", DiceType))
	}

	return
}

func main() {
	NumRolls, DiceType, errs := ParseArgs(os.Args)

	if errs != nil {
		if len(errs) == 1 && len(os.Args) > 1 { // make the output consistent with the number of errors and output the argument if supplied
			fmt.Printf("Invalid argument \"%s\". Error:\n", os.Args[1])
		} else if len(errs) > 1 && len(os.Args) > 1 {
			fmt.Printf("Invalid argument \"%s\". Errors:\n", os.Args[1])
		} else { // no argument supplied
			fmt.Println("Error:")
		}

		for _, err := range errs { // print every error found in red colour
			fmt.Printf("\033[91m%s\n", err.Error())
		}

	} else {
		fmt.Printf("Sum of %s: %d", os.Args[1], RollDice(NumRolls, DiceType))
	}
}
