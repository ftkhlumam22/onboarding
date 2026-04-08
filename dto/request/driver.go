package request

type RegisterDriverRequest struct {
	Name string `json:"name"`
}

type InjectPointsRequest struct {
	Points int64 `json:"points"`
}
