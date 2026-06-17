package commands

import (
	"bufio"
	"fmt"

	"proyecto1/analyzer"
)

func Execute(input string, reader *bufio.Reader) {
	cmd, err := analyzer.Parse(input)
	if err != nil {
		fmt.Println("ERROR:", err)
		return
	}

	if cmd.Name == "" {
		return
	}

	switch cmd.Name {
	case "mkdisk":
		err = MKDisk(cmd)

	case "rmdisk":
		err = RMDisk(cmd, reader)

	case "fdisk":
		err = FDISK(cmd)

	case "mount":
		err = MOUNT(cmd)

	case "mkfs":
		err = MKFS(cmd)

	case "login":
		err = LOGIN(cmd)

	case "logout":
		err = LOGOUT(cmd)

	case "mkgrp":
		err = MKGRP(cmd)

	case "rmgrp":
		err = RMGRP(cmd)

	case "mkusr":
		err = MKUSR(cmd)

	case "rmusr":
		err = RMUSR(cmd)

	case "chgrp":
		err = CHGRP(cmd)

	case "cat":
		err = CAT(cmd)

	case "mkdir":
		err = MKDIR(cmd)

	case "mkfile":
		err = MKFILE(cmd, reader)

	case "rep":
		err = REP(cmd)

	case "execute", "exec":
		err = EXECUTE_SCRIPT(cmd, reader)

	case "pause":
		err = PAUSE(cmd, reader)

	default:
		err = fmt.Errorf("comando no reconocido: %s", cmd.Name)
	}

	if err != nil {
		fmt.Println("ERROR:", err)
	}
}