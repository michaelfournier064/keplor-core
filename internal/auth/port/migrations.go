package port

import (
	authdomain "github.com/KeplorStudios/keplor-core/internal/auth/domain"
	"github.com/KeplorStudios/keplor-core/internal/common/database"
)

func init() {
	database.RegisterModels(&authdomain.User{})
}
