package filesystem

import "proyecto1/structs"

func HasReadPermission(inode structs.Inode, username string, uid int32, gid int32) bool {
	if username == "root" {
		return true
	}

	permissionIndex := getPermissionIndex(inode, uid, gid)
	permissionByte := inode.IPerm[permissionIndex]

	if permissionByte < '0' || permissionByte > '7' {
		return false
	}

	permissionValue := int(permissionByte - '0')

	return permissionValue&4 != 0
}

func HasWritePermission(inode structs.Inode, username string, uid int32, gid int32) bool {
	if username == "root" {
		return true
	}

	permissionIndex := getPermissionIndex(inode, uid, gid)
	permissionByte := inode.IPerm[permissionIndex]

	if permissionByte < '0' || permissionByte > '7' {
		return false
	}

	permissionValue := int(permissionByte - '0')

	return permissionValue&2 != 0
}

func getPermissionIndex(inode structs.Inode, uid int32, gid int32) int {
	if inode.IUid == uid {
		return 0
	}

	if inode.IGid == gid {
		return 1
	}

	return 2
}
