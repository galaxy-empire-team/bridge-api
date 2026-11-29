package config

type Cypher struct {
	PublicKey string `split_words:"true" required:"true"`
}
