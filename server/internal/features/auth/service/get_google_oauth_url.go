package service

func (s *AuthService) GetGoogleOAuthURL() string {
	return s.googleProvider.AuthCodeURL()
}
