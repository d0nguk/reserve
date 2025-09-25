package schemas

type ALL_SCHEMA interface {
	AccountSchema |
		ReserveSchema |
		RoomSchema |
		ReleaseSchema
}
