# dndice
A very simple program for rolling Dungeons and Dragons dice from the terminal.

Currently there is only support for rolling dice. Support for logging the result to a file is planned.

# installation
As it is a single source code file, please clone the repository and build it yourself. This requires the Go programming language and Git to be installed. See https://go.dev/learn/ and https://git-scm.com/ for more info.

To clone this repository run git clone https://github.com/sine-55/dndice

To build it run go build -o ./ (or wherever you want the binary to go -- put it somewhere idk). 

You should probably add the directory where your executable is stored to PATH unless you want to type the whole directory each time you use it. If you don't know how to do that, there'll be a guide on the internet somewhere.

~~ i definitely am not just too lazy/dumb to provide pre-compiled binaries, nooo, never... ~~

If you want to update, clone the repository again and rebuild it.

# usage
dndice ndx, where n is the number of rolls (between 1 and 9999) and x is the type of dice to roll (e.g. d20). The root command would be different if you renamed your binary.

If you are rolling only one die, you do not need to specify the number of rolls (e.g. d20 will output a single random number between 1 and 20)

Note that only dice found in D&D (d4, d6, d8, d10, d12, d20, d100) will be accepted and you will receive an output, otherwise you will get an error message

d% can be used as an alias for d100.
