package repository

import (
	"context"
	"encoding/json"
	"time"

	"drbear/internal/domain"
	"github.com/redis/go-redis/v9"
)

const doctorCacheKey = "drbear:doctors:v1"

type Redis struct{ client *redis.Client }

func NewRedis(client *redis.Client) *Redis { return &Redis{client: client} }

func (r *Redis) ReadDoctors(ctx context.Context) ([]domain.Doctor, bool) {
	data, err := r.client.Get(ctx, doctorCacheKey).Bytes()
	if err != nil {
		return nil, false
	}
	var doctors []domain.Doctor
	if json.Unmarshal(data, &doctors) != nil || doctors == nil {
		return nil, false
	}
	return doctors, true
}

func (r *Redis) StoreDoctors(ctx context.Context, doctors []domain.Doctor) {
	data, err := json.Marshal(doctors)
	if err == nil {
		_ = r.client.Set(ctx, doctorCacheKey, data, 5*time.Minute).Err()
	}
}

func (r *Redis) PublishVisitChange(ctx context.Context, owner string) error {
	return r.client.Publish(ctx, visitChannel(owner), "visits.changed").Err()
}

func (r *Redis) SubscribeVisits(ctx context.Context, owner string) (<-chan string, error) {
	sub := r.client.Subscribe(ctx, visitChannel(owner))
	ready, cancel := context.WithTimeout(ctx, 2*time.Second)
	_, err := sub.Receive(ready)
	cancel()
	if err != nil {
		_ = sub.Close()
		return nil, err
	}
	messages := sub.Channel()
	updates := make(chan string)
	go func() {
		defer close(updates)
		defer sub.Close()
		for {
			select {
			case <-ctx.Done():
				return
			case value, ok := <-messages:
				if !ok {
					return
				}
				select {
				case updates <- value.Payload:
				case <-ctx.Done():
					return
				}
			}
		}
	}()
	return updates, nil
}

func visitChannel(owner string) string { return "drbear:visits:" + owner }
