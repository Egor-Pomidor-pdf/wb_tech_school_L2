package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
)

func runCmd(args []string) {
	switch args[0] {
	case "pwd":
		wd, err := os.Getwd()
		if err != nil {
			fmt.Fprintln(os.Stderr, "pwd error", err)
			return
		} else {
			fmt.Println(wd)
		}
	case "cd":
		var path string
		if len(args) < 2 {
			home, err := os.UserHomeDir()
			if err != nil {
				fmt.Fprintln(os.Stderr, "cd error", err)
				return
			} else {
				path = home
			}
		} else {
			path = args[1]
		}
		err := os.Chdir(path)
		if err != nil {
			fmt.Fprintln(os.Stderr, "Chdir error", err)
			return
		}
	case "echo":
		if len(args) > 0 {
			fmt.Println(strings.Join(args[1:], " "))
		} else {
			fmt.Println()
		}
	case "ps":
		cmd := exec.Command("/bin/ps")
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		err := cmd.Run()
		if err != nil {
			fmt.Fprintln(os.Stderr, "ps: ошибка")
			return
		}

	case "kill":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "Требуется PID")
			return
		}
		pid, err := strconv.Atoi(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, "kill: неверный PID:", args[1])
			return
		}
		process, err := os.FindProcess(pid)
		if err != nil {
			fmt.Fprintln(os.Stderr, "kill: ошибка поиска процесса:", err)
			return
		}
		err = process.Signal(os.Interrupt)
		if err != nil {
			fmt.Fprintln(os.Stderr, "kill: ошибка отправки сигнала:", err)
			return
		}
	default:
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Stdin = os.Stdin
		err := cmd.Run()
		if err != nil {
			fmt.Fprintln(os.Stderr, "ошибка:", args[0])
			return
		}

	}
}

func runPipesCommand(input string) {
	commands := strings.Split(input, "|")
	for i := range commands {
		commands[i] = strings.TrimSpace(commands[i])
	}
	if len(commands) < 2 {
		fmt.Fprintln(os.Stderr, "Ошибка: нужно минимум 2 команды для конвейера")
		return
	}

	var cmds []*exec.Cmd
	for _, cmd := range commands {
		args := strings.Fields(cmd)
		if len(args) == 0 {
			fmt.Fprintln(os.Stderr, "Ошибка: пустая команда")
			return
		}
		cmds = append(cmds, exec.Command(args[0], args[1:]...))
	}

	var pipes []*os.File
	for i := 0; i < len(cmds)-1; i++ {
		readPipe, writePipe, err := os.Pipe()
		if err != nil {
			fmt.Fprintln(os.Stderr, "Ошибка создания pipe:", err)
			return
		}
		pipes = append(pipes, readPipe, writePipe)
		cmds[i].Stderr = os.Stderr
		cmds[i].Stdout = writePipe
		cmds[i+1].Stdin = readPipe
	}
	cmds[0].Stdin = os.Stdin
	cmds[len(cmds)-1].Stdout = os.Stdout
	cmds[len(cmds)-1].Stderr = os.Stderr

	for _, cmd := range cmds {
		err := cmd.Start()
		if err != nil {
			fmt.Fprintln(os.Stderr, "Ошибка запуска:", err)
			for _, cmd := range cmds {
				if cmd.Process != nil {
					cmd.Process.Kill()
				}
			}
			return
		}
	}

	for _, p := range pipes {
		p.Close()
	}

	for _, c := range cmds {
		c.Wait()
	}
}
func main() {
	scanner := bufio.NewScanner(os.Stdin)
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT)
	defer signal.Stop(sig)
	for {
		fmt.Print("minishell$ ")
		if !scanner.Scan() {
			break
		}
		input := scanner.Text()
		args := strings.Fields(input)
		if len(args) == 0 {
			continue
		}
		select {
		case <-sig:
			fmt.Println()
			continue
		default:
			if !strings.Contains(input, "|") {
				runCmd(args)
			} else {
				runPipesCommand(input)
			}
		}

		// запуск команд

	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, "Erro input", err)
	}

	fmt.Println("\nДо свидания!")
}
