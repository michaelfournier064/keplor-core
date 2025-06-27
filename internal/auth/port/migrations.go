package port

import (
	authdomain "github.com/KeplorStudios/keplor-core/internal/auth/domain"
	common "github.com/KeplorStudios/keplor-core/internal/common"
)

func init() {
	common.RegisterModels(&authdomain.User{})
}
