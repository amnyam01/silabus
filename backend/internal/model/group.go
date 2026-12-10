package model

type Group struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	Qualification *string `json:"qualification"`
	Specialty     *string `json:"specialty"`
}

type KeycloakGroup struct {
	Group
	Path string
}
