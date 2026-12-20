package ports

type PasswordHasher interface {
	Hash(plainPassword string) (string, error)
	Verify(plainPassword, hashedPassword string) (bool, error)
}