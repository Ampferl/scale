package main

import (
	"fmt"
	"log"
	"os"
	"scale/internal/scale"
	"scale/internal/utils"
	"strconv"
	"strings"
)

func main() {
	cfg, err := utils.LoadConfig("config.json")
	if err != nil {
		log.Fatal(err)
	}
	client := utils.NewRedisClient(cfg)

	args := os.Args[1:]
	if len(args) == 0 {
		utils.PrintHelp()
		os.Exit(0)
	}
	switch args[0] {
	case "push":
		switch len(args) {
		case 2:
			cmd := args[1]
			result := scale.Push(client, cmd)
			fmt.Println(result)
		case 3:
			tasks := strings.Split(args[1], ":")
			if len(tasks) != 2 {
				fmt.Println("error: scale push [\"<__specifier__>:<file>\"]\"<cmd>\"")
				os.Exit(1)
			}
			specifier := tasks[0]
			filePath := tasks[1]
			cmd := args[2]
			scale.MultiPush(client, specifier, filePath, cmd)
		default:
			log.Fatalln("error: scale push [\"<__specifier__>:<file>\"]\"<cmd>\"")
		}
	case "pop":

		switch len(args) {
		case 1:
			scale.Pop(client)
		case 2:
			threads, err := strconv.Atoi(args[1])
			if err != nil {
				log.Fatalln(err)
			}
			if threads <= 0 || threads > 1000 {
				log.Fatalln("error: threads must be between 0 and 1000.")
			}
			scale.MultiPop(client, threads)
		default:
			log.Fatalln("error: scale pop [<amount of threads>]")
		}
		scale.Pop(client)
	default:
		fmt.Printf("error: unknown command '%s'\n", args[0])
		os.Exit(1)
	}
}
