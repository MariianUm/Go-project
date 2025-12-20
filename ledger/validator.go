package ledger

// Validatable интерфейс для объектов, которые можно валидировать
type Validatable interface {
    Validate() error
}

// Validate проверяет любой объект, реализующий интерфейс Validatable
func Validate(v Validatable) error {
    return v.Validate()
}
