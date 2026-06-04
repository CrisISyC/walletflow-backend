package auth

import (
	"errors"

	"walletflow-backend/internal/user"

	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepository *user.UserRepository
	jwtService     *JWTService
}

func NewAuthService(
	userRepository *user.UserRepository,
	jwtService *JWTService,
) *AuthService {

	return &AuthService{
		userRepository: userRepository,
		jwtService:     jwtService,
	}
}

func (s *AuthService) Login(req LoginRequest) (*LoginResponse, error) {

	//Buscar usuario por email
	foundUser, err := s.userRepository.FindByEmail(req.Email)

	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	//Comparar password
	err = bcrypt.CompareHashAndPassword(
		[]byte(foundUser.Password),
		[]byte(req.Password),
	)

	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	//Crear JWT
	token, err := s.jwtService.GenerateToken(
		foundUser.ID,
		foundUser.Email,
	)

	//Respuesta
	return &LoginResponse{
		Token: token,
	}, nil
}
