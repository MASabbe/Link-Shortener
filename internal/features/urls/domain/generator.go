package domain

// ShortCodeGenerator defines the interface for generating random compact short codes.
type ShortCodeGenerator interface {
	Generate(length int) (string, error)
}
