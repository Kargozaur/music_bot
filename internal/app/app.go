package app

type Runner struct {
	token string
	addr  string
}

func New() *Runner {
	return &Runner{}
}
