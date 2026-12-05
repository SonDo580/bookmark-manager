package infrastructure

import (
	"github.com/SonDo580/bookmark-manager/internal/config"
	"github.com/SonDo580/bookmark-manager/pkg/jwtutils"
)

func CreateJWTUtils(cfg *config.Config) (jwtutils.JWTGenerator, jwtutils.JWTValidator, error) {
	jwtGenerator, err := jwtutils.NewJWTGenerator(cfg.PrivateKeyPath)
	if err != nil {
		return nil, nil, err
	}

	jwtValidator, err := jwtutils.NewJWTValidator(cfg.PublicKeyPath)
	if err != nil {
		return nil, nil, err
	}

	return jwtGenerator, jwtValidator, nil
}
