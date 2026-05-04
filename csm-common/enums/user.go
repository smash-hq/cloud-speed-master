package enums

type RoleType string

const (
	RoleTypeSystem RoleType = "system"
	RoleTypeCustom RoleType = "custom"
)

func (r RoleType) String() string {
	return string(r)
}

const AdminUser = "admin"
