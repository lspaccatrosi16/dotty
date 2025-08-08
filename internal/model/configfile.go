package model

type ConfigFile []*Profile

type Profile struct {
	Name string `json:"name"`
	Configs map[string]string `json:"configs"`
}
