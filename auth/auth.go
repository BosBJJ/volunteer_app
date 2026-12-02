package auth

import (
	"github.com/BosBJJ/volunteer_app/models"
)

func HasPermission(role models.Role, user models.UserData) bool {
	return role.Valid() && user.UserRole.Valid() && user.UserRole >= role
}
