package reports

import (
	"fmt"
	"os"
	pathpkg "path"
	"strings"

	"proyecto1/filesystem"
	"proyecto1/structs"
	"proyecto1/utils"
)

type lsEntry struct {
	Path      string
	Name      string
	InodeIdx  int32
	Inode     structs.Inode
	TypeText  string
	OwnerName string
	GroupName string
}

func GenerateLSReport(
	diskPath string,
	outputPath string,
	partitionStart int32,
	internalPath string,
) (string, string, error) {
	internalPath = strings.TrimSpace(internalPath)

	if internalPath == "" {
		return "", "", fmt.Errorf("falta el parámetro -path_file_ls para el reporte ls")
	}

	if !strings.HasPrefix(internalPath, "/") {
		return "", "", fmt.Errorf("-path_file_ls debe iniciar con /")
	}

	file, err := os.OpenFile(diskPath, os.O_RDONLY, 0666)
	if err != nil {
		return "", "", fmt.Errorf("no se pudo abrir el disco: %w", err)
	}
	defer file.Close()

	sb, err := filesystem.ReadSuperBlock(file, int64(partitionStart))
	if err != nil {
		return "", "", err
	}

	uidNames, gidNames := readUserAndGroupNames(file, sb)

	cleanPath := pathpkg.Clean(internalPath)

	entries, err := collectLSEntries(file, sb, cleanPath, uidNames, gidNames)
	if err != nil {
		return "", "", err
	}

	dotContent := buildLSDot(diskPath, cleanPath, entries)

	generatedPath, dotPath, err := writeAndRenderDOT(outputPath, dotContent)
	if err != nil {
		return generatedPath, dotPath, err
	}

	return generatedPath, dotPath, nil
}

func readUserAndGroupNames(file *os.File, sb structs.SuperBlock) (map[int32]string, map[int32]string) {
	uidNames := make(map[int32]string)
	gidNames := make(map[int32]string)

	uidNames[1] = "root"
	gidNames[1] = "root"

	content, err := filesystem.ReadFileContentByInode(file, sb, 1)
	if err != nil {
		return uidNames, gidNames
	}

	groups, err := filesystem.ParseGroups(content)
	if err == nil {
		for _, group := range groups {
			if group.Active {
				gidNames[group.ID] = group.Name
			}
		}
	}

	users, err := filesystem.ParseUsers(content)
	if err == nil {
		for _, user := range users {
			uidNames[user.ID] = user.Username
		}
	}

	return uidNames, gidNames
}

func collectLSEntries(
	file *os.File,
	sb structs.SuperBlock,
	internalPath string,
	uidNames map[int32]string,
	gidNames map[int32]string,
) ([]lsEntry, error) {
	inodeIndex, inode, err := filesystem.FindInodeByPath(file, sb, internalPath)
	if err != nil {
		return nil, fmt.Errorf("no existe la ruta indicada en -path_file_ls: %w", err)
	}

	var entries []lsEntry

	err = collectLSEntriesRecursive(
		file,
		sb,
		internalPath,
		inodeIndex,
		inode,
		uidNames,
		gidNames,
		&entries,
	)

	if err != nil {
		return nil, err
	}

	return entries, nil
}

func collectLSEntriesRecursive(
	file *os.File,
	sb structs.SuperBlock,
	currentPath string,
	inodeIndex int32,
	inode structs.Inode,
	uidNames map[int32]string,
	gidNames map[int32]string,
	entries *[]lsEntry,
) error {
	entry := lsEntry{
		Path:      currentPath,
		Name:      pathpkg.Base(currentPath),
		InodeIdx:  inodeIndex,
		Inode:     inode,
		TypeText:  inodeTypeToTextLS(inode.IType),
		OwnerName: ownerNameLS(inode.IUid, uidNames),
		GroupName: groupNameLS(inode.IGid, gidNames),
	}

	if currentPath == "/" {
		entry.Name = "/"
	}

	*entries = append(*entries, entry)

	if inode.IType != '0' {
		return nil
	}

	children, err := readDirectoryChildren(file, sb, inode)
	if err != nil {
		return err
	}

	for _, child := range children {
		if child.Name == "." || child.Name == ".." {
			continue
		}

		childInode, err := filesystem.ReadInode(file, sb, child.InodeIndex)
		if err != nil {
			return err
		}

		childPath := pathpkg.Join(currentPath, child.Name)

		if currentPath == "/" {
			childPath = "/" + child.Name
		}

		err = collectLSEntriesRecursive(
			file,
			sb,
			childPath,
			child.InodeIndex,
			childInode,
			uidNames,
			gidNames,
			entries,
		)

		if err != nil {
			return err
		}
	}

	return nil
}

type directoryChildLS struct {
	Name       string
	InodeIndex int32
}

func readDirectoryChildren(file *os.File, sb structs.SuperBlock, inode structs.Inode) ([]directoryChildLS, error) {
	var children []directoryChildLS

	for i := 0; i < 12; i++ {
		blockIndex := inode.IBlock[i]

		if blockIndex == -1 {
			continue
		}

		if blockIndex < 0 || blockIndex >= sb.SBlocksCount {
			return nil, fmt.Errorf("bloque de carpeta fuera de rango: %d", blockIndex)
		}

		var folderBlock structs.FolderBlock

		blockOffset := int64(sb.SBlockStart) + int64(blockIndex)*int64(sb.SBlockSize)

		if err := utils.ReadStruct(file, blockOffset, &folderBlock); err != nil {
			return nil, fmt.Errorf("no se pudo leer el bloque de carpeta %d: %w", blockIndex, err)
		}

		for _, content := range folderBlock.BContent {
			name := fixed12ToStringLS(content.BName)

			if name == "" {
				continue
			}

			if content.BInodo == -1 {
				continue
			}

			children = append(children, directoryChildLS{
				Name:       name,
				InodeIndex: content.BInodo,
			})
		}
	}

	return children, nil
}

func buildLSDot(diskPath string, internalPath string, entries []lsEntry) string {
	var builder strings.Builder

	builder.WriteString("digraph LSReport {\n")
	builder.WriteString("  graph [rankdir=TB, bgcolor=\"white\"];\n")
	builder.WriteString("  node [shape=plaintext];\n\n")

	builder.WriteString("  ls [label=<\n")
	builder.WriteString("    <TABLE BORDER=\"1\" CELLBORDER=\"1\" CELLSPACING=\"0\" CELLPADDING=\"6\">\n")

	builder.WriteString(fmt.Sprintf(
		"      <TR><TD COLSPAN=\"10\" BGCOLOR=\"#1F4E79\"><FONT COLOR=\"white\"><B>REPORTE LS</B></FONT></TD></TR>\n",
	))

	builder.WriteString(fmt.Sprintf(
		"      <TR><TD COLSPAN=\"10\"><B>Disco:</B> %s</TD></TR>\n",
		escapeDOTHTML(diskPath),
	))

	builder.WriteString(fmt.Sprintf(
		"      <TR><TD COLSPAN=\"10\"><B>Ruta:</B> %s</TD></TR>\n",
		escapeDOTHTML(internalPath),
	))

	builder.WriteString("      <TR>\n")
	builder.WriteString(headerCellLS("Permisos"))
	builder.WriteString(headerCellLS("Owner"))
	builder.WriteString(headerCellLS("Grupo"))
	builder.WriteString(headerCellLS("Size"))
	builder.WriteString(headerCellLS("Fecha creación"))
	builder.WriteString(headerCellLS("Fecha mod."))
	builder.WriteString(headerCellLS("Hora mod."))
	builder.WriteString(headerCellLS("Tipo"))
	builder.WriteString(headerCellLS("Inodo"))
	builder.WriteString(headerCellLS("Ruta"))
	builder.WriteString("      </TR>\n")

	if len(entries) == 0 {
		builder.WriteString("      <TR><TD COLSPAN=\"10\">No hay elementos para mostrar</TD></TR>\n")
	} else {
		for _, entry := range entries {
			creation := bytes20ToString(entry.Inode.ICtime)
			modification := bytes20ToString(entry.Inode.IMtime)
			modDate, modHour := splitDateTimeLS(modification)

			builder.WriteString("      <TR>\n")
			builder.WriteString(normalCellLS(inodePermToString(entry.Inode.IPerm)))
			builder.WriteString(normalCellLS(entry.OwnerName))
			builder.WriteString(normalCellLS(entry.GroupName))
			builder.WriteString(normalCellLS(fmt.Sprintf("%d", entry.Inode.ISize)))
			builder.WriteString(normalCellLS(creation))
			builder.WriteString(normalCellLS(modDate))
			builder.WriteString(normalCellLS(modHour))
			builder.WriteString(normalCellLS(entry.TypeText))
			builder.WriteString(normalCellLS(fmt.Sprintf("%d", entry.InodeIdx)))
			builder.WriteString(normalCellLS(entry.Path))
			builder.WriteString("      </TR>\n")
		}
	}

	builder.WriteString("    </TABLE>\n")
	builder.WriteString("  >];\n")

	builder.WriteString("}\n")

	return builder.String()
}

func headerCellLS(text string) string {
	return fmt.Sprintf(
		"        <TD BGCOLOR=\"#D9EAF7\"><B>%s</B></TD>\n",
		escapeDOTHTML(text),
	)
}

func normalCellLS(text string) string {
	return fmt.Sprintf(
		"        <TD>%s</TD>\n",
		escapeDOTHTML(text),
	)
}

func fixed12ToStringLS(data [12]byte) string {
	n := 0

	for n < len(data) && data[n] != 0 {
		n++
	}

	return string(data[:n])
}

func inodeTypeToTextLS(value byte) string {
	switch value {
	case '0':
		return "Carpeta"
	case '1':
		return "Archivo"
	default:
		return "Desconocido"
	}
}

func ownerNameLS(uid int32, uidNames map[int32]string) string {
	if name, ok := uidNames[uid]; ok {
		return name
	}

	return fmt.Sprintf("UID:%d", uid)
}

func groupNameLS(gid int32, gidNames map[int32]string) string {
	if name, ok := gidNames[gid]; ok {
		return name
	}

	return fmt.Sprintf("GID:%d", gid)
}

func splitDateTimeLS(value string) (string, string) {
	value = strings.TrimSpace(value)

	if value == "" {
		return "", ""
	}

	parts := strings.SplitN(value, " ", 2)

	if len(parts) == 1 {
		return parts[0], ""
	}

	return parts[0], parts[1]
}
