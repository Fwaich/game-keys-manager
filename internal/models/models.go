package models

type GameInfo struct {
	Title    string
	Platform string
	Region   string
}

type GameKeys struct {
	GameInfo
	CDKeys []string
}
