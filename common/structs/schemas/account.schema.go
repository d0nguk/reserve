package schemas

type AccountSchema struct {
	Id                  string `json:"id"                  bson:"id"`
	Name                string `json:"name"                bson:"name"`
	Password            string `json:"password"            bson:"password"`
	WarningCount        int64  `json:"warningCount"        bson:"warningCount"`
	DeniedDuration      string `json:"deniedDuration"      bson:"deniedDuration"`
	Permission          string `json:"permission"          bson:"permission"`
	RemainedReservation int64  `json:"remainedReservation" bson:"remainedReservation"`
	TotalReservation    int64  `json:"totalReservation"    bson:"totalReservation"`
}
