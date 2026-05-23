package graphdb

import "context"

type UserNode struct {
	UserID     string
	Profession string
	Roles      []string
	Attributes map[string]string
}

type Store interface {
	EnsureSchema(ctx context.Context) error
	UpsertUser(ctx context.Context, u UserNode) error
	GetUser(ctx context.Context, userID string) (*UserNode, error)
	DeleteUser(ctx context.Context, userID string) error

	AddFriend(ctx context.Context, fromID, toID string) error
	RemoveFriend(ctx context.Context, fromID, toID string) error
	Friends(ctx context.Context, userID string) ([]string, error)

	SetConsents(ctx context.Context, userID string, consentsJSON string) error
	GetConsents(ctx context.Context, userID string) (string, error)

	Close(ctx context.Context) error
}
