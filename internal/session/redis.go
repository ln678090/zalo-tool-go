package session

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	KeySession = "zalo:session"
	KeyIMEI    = "zalo:imei"
	TTlSession = 90 * 24 * time.Hour // 90 day

)

type Stone struct {
	rdb *redis.Client
}

func NewStone(redisURL string) (*Stone, error) {
	opt, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, err
	}
	rdb := redis.NewClient(opt)
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		return nil, err
	}
	return &Stone{rdb: rdb}, nil
}

/*
	func (s *Stone) SaveSession(ctx context.Context, cookie string) error {
		return s.rdb.Set(ctx, KeySession, cookie, TTlSession).Err()
	}
*/
func (s *Stone) SaveSession(ctx context.Context, cookie string, imei string) error {
	pipe := s.rdb.Pipeline()
	pipe.Set(ctx, KeySession, cookie, TTlSession)
	pipe.Set(ctx, KeyIMEI, imei, TTlSession)
	_, err := pipe.Exec(ctx)
	return err
}

/*
	func (s *Stone) GetSession(ctx context.Context) (string, error) {
		val, err := s.rdb.GetEx(ctx, KeySession, TTlSession).Result()
		if err == redis.Nil {
			return "", nil
		}
		return val, err
	}
*/
func (s *Stone) GetSession(ctx context.Context) (cookie string, imei string, err error) {
	pipe := s.rdb.Pipeline()
	cookieCmd := pipe.GetEx(ctx, KeySession, TTlSession)
	imeiCmd := pipe.GetEx(ctx, KeyIMEI, TTlSession)
	_, err = pipe.Exec(ctx)
	if err != nil && err != redis.Nil {
		return "", "", err
	}
	cookie, _ = cookieCmd.Result()
	imei, _ = imeiCmd.Result()
	return cookie, imei, nil
}

func (s *Stone) ClearSession(ctx context.Context) error {
	return s.rdb.Del(ctx, KeySession).Err()
}
