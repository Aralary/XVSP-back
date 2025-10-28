package postgres

type Config struct {
	DSN string
}

type Client struct {
}

func New(conf Config) (*Client, error) {
	return &Client{}, nil
}
