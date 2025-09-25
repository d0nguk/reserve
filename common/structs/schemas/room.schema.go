package schemas

type RoomSchema struct {
	Id          string `json:"id"       bson:"id"`
	Name        string `json:"name"     bson:"name"`
	Description string `json:"description" bson:"description"`
	IsActive    bool   `json:"isActive" bson:"isActive"`
	Open        int64  `json:"open"     bson:"open"`
	Close       int64  `json:"close"    bson:"close"`
	Image       string `json:"image"    bson:"image"`
}
