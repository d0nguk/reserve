package schemas

type ReleaseSchema struct {
	Version      string `json:"version" bson:"version"`
	BundleNumber string `json:"bundleNumber" bson:"bundleNumber"`
	Date         string `json:"date" bson:"date"`
	Title        string `json:"title" bson:"title"`
	Body         string `json:"body" bson:"body"`
}
