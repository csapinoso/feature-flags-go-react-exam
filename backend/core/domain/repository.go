package domain

type FlagRepository interface {
	FindAll() ([]Flag, error)
	FindByKey(key string) (Flag, error)
	Save(flag Flag) error
	Update(flag Flag) error
}
