package stores

const (
	SuperAdmin Role = iota
	Admin
	Play
	Member
)

type Role int

func (r Role) String() string {
	var conversionMap = map[Role]string{
		SuperAdmin: "SUPER_ADMIN",
		Admin:      "ADMIN",
		Play:       "PLAY",
		Member:     "MEMBER",
	}

	return conversionMap[r]
}
