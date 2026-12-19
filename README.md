# About
dndice is a very simple free and open source program for rolling Dungeons and Dragons dice from the terminal. I made this mostly for practice; though you may find use in it. I personally prefer the feel of physically rolling dice, but if you don't have any this works too.

Currently there is only support for rolling dice. Support for logging the result to a file is planned.

# Installation

Dowload the latest release (Windows only) or build it from source as follows:

~~i definitely am not just too lazy/dumb to provide pre-compiled Linux/MacOS binaries, nooo, never...~~

Building from source requires the Go programming language (and, optionally, Git) to be installed. See https://go.dev/learn/ (and https://git-scm.com/) for more info.

To download and install this repository run:

```
go install github.com/sine-55/dndice@latest
```

If you run go install your file should, by default, be in %USERPROFILE%\go\bin\ on Windows or $GOPATH/bin on Mac/Linux. If you changed the directory you'll know where to look.

Alternatively, you can clone this repository and build it:

```
git clone https://github.com/sine-55/dndice
cd dndice
go build -o INSTALL_DIRECTORY
```

INSTALL_DIRECTORY should be the path to wherever you want to put the executable file. It doesn't matter that much where you put it, but choose a suitable place. You can also use a different compiler, if you want.

You should probably add the directory where your executable is stored to PATH (if you haven't already) unless you want to type the whole directory each time you use it. If you don't know how to do that, there are plenty of guides online.

If you want to update, run:

```
go install github.com/sine-55/dndice@latest
```

Alternatively, in the folder produced by git clone, run:

```
git pull origin main
go build -o INSTALL_DIRECTORY
```

If you deleted the folder, clone it again.

# Usage
```
dndice ndx
```
where *n* is the number of rolls (between 1 and 9999) and *x* is the type of dice to roll (e.g. d20). The root command would be different if you renamed your binary.

If you are rolling only one die, you do not need to specify the number of rolls (e.g. d20 will output a single random number between 1 and 20).

Note that only dice found in D&D (d4, d6, d8, d10, d12, d20, d100) will be accepted and you will receive an output, otherwise you will get an error message. "d%" can be used as an alias for "d100".
