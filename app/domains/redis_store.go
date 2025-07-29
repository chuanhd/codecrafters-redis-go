package domains

type RedisStore interface {
	Get(key string) (string, error)
	Set(key string, value string) error
	SetWithExpiry(key string, value string, expiry int64) error
	Type(key string) (string, error)

	// List methods
	LPush(key string, elements ...string) (int, error)
	RPush(key string, elements ...string) (int, error)
	LRange(key string, start, stop int) ([]string, error)
	LLen(key string) (int, error)
	LPop(key string, removeCount int) ([]string, error)
	BLPop(key string, timeOut int64) (string, error)

	// Stream methods
	XAdd(stream string, fields map[string]string) (string, error)
	XRange(stream string, start, end string) ([]map[string]string, error)
	XRead(streams []string, starts []string) (map[string][]map[string]string, error)
}
