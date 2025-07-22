package domains

type RedisStore interface {
	Get(key string) (string, error)
	Set(key string, value string) error
	SetWithExpiry(key string, value string, expiry int64) error
}
