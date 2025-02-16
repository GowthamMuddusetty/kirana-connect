package repo

type RepositoryInterface interface {
	Insert(payload map[string]interface{}) error
	GetAll() ([]map[string]interface{}, error)
}
