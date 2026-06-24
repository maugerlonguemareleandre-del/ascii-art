
```

                         _   _                              _               _____           _                 
    /\                  (_) (_)              /\            | |             / ____|         | |                
   /  \     ___    ___   _   _   ______     /  \     _ __  | |_   ______  | |        ___   | |   ___    _ __  
  / /\ \   / __|  / __| | | | | |______|   / /\ \   | '__| | __| |______| | |       / _ \  | |  / _ \  | '__| 
 / ____ \  \__ \ | (__  | | | |           / ____ \  | |    \ |_           | |____  | (_) | | | | (_) | | |    
/_/    \_\ |___/  \___| |_| |_|          /_/    \_\ |_|     \__|           \_____|  \___/  |_|  \___/  |_|    
                                                                                                              
                                                                                                             
```

## General information
In this project, you can display the text you want in ascii art and put it in color partially or in entirety.


## Installation
This program has been written in Go. On Linux, you can install the environment with apt install golang-go.

## Usage
You need to specify the color, the substring to put in color and the whole string to display. The only required argument is the string to display. Of course, if you specify a color, you also need to pass at least one other argument for the string.
The command must be like the following :
go run . --color=<color> <substring to be colored> "something"

## Warning
If you're using Bash on Linux, be careful with special characters.
Parentheses are interpreted by bash, then put the expression between quotes, e.g. : "--color=rgb(255, 0, 0)".
Do not use double quotes when your input string contains "!!" or some characters after a "!". Otherwise the input will not be interpreted as you want. Use simple quotes instead, e.g. : 'Hello !!' or 'Hello !everyone'.


## Unit tests
You can test the functions of the color package by running the go test command from the test directory.


