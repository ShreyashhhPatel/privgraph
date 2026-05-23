package graphdb

import (
	"context"
	"errors"
	"fmt"

	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
)

type Neo4j struct {
	driver neo4j.DriverWithContext
}

func NewNeo4j(ctx context.Context, uri, user, password string) (*Neo4j, error) {
	d, err := neo4j.NewDriverWithContext(uri, neo4j.BasicAuth(user, password, ""))
	if err != nil {
		return nil, fmt.Errorf("create driver: %w", err)
	}
	if err := d.VerifyConnectivity(ctx); err != nil {
		return nil, fmt.Errorf("verify connectivity: %w", err)
	}
	return &Neo4j{driver: d}, nil
}

func (n *Neo4j) Close(ctx context.Context) error {
	return n.driver.Close(ctx)
}

func (n *Neo4j) EnsureSchema(ctx context.Context) error {
	stmts := []string{
		"CREATE CONSTRAINT user_id_unique IF NOT EXISTS FOR (u:User) REQUIRE u.user_id IS UNIQUE",
		"CREATE INDEX user_profession IF NOT EXISTS FOR (u:User) ON (u.profession)",
	}
	session := n.driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)
	for _, s := range stmts {
		if _, err := session.Run(ctx, s, nil); err != nil {
			return fmt.Errorf("run %q: %w", s, err)
		}
	}
	return nil
}

func (n *Neo4j) UpsertUser(ctx context.Context, u UserNode) error {
	session := n.driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)
	_, err := session.ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		_, err := tx.Run(ctx, `
			MERGE (u:User {user_id: $user_id})
			SET u.profession = $profession,
			    u.roles = $roles,
			    u.attributes = $attributes
		`, map[string]any{
			"user_id":    u.UserID,
			"profession": u.Profession,
			"roles":      u.Roles,
			"attributes": stringMapToList(u.Attributes),
		})
		return nil, err
	})
	return err
}

func (n *Neo4j) GetUser(ctx context.Context, userID string) (*UserNode, error) {
	session := n.driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeRead})
	defer session.Close(ctx)
	out, err := session.ExecuteRead(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		res, err := tx.Run(ctx, `
			MATCH (u:User {user_id: $user_id})
			RETURN u.user_id AS user_id, u.profession AS profession, u.roles AS roles, u.attributes AS attributes
		`, map[string]any{"user_id": userID})
		if err != nil {
			return nil, err
		}
		if !res.Next(ctx) {
			return nil, nil
		}
		rec := res.Record()
		u := &UserNode{
			UserID:     stringFrom(rec.AsMap()["user_id"]),
			Profession: stringFrom(rec.AsMap()["profession"]),
		}
		if roles, ok := rec.AsMap()["roles"].([]any); ok {
			for _, r := range roles {
				u.Roles = append(u.Roles, stringFrom(r))
			}
		}
		if attrs, ok := rec.AsMap()["attributes"].([]any); ok {
			u.Attributes = listToStringMap(attrs)
		}
		return u, nil
	})
	if err != nil {
		return nil, err
	}
	if out == nil {
		return nil, nil
	}
	return out.(*UserNode), nil
}

func (n *Neo4j) DeleteUser(ctx context.Context, userID string) error {
	session := n.driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)
	_, err := session.ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		_, err := tx.Run(ctx, `MATCH (u:User {user_id: $user_id}) DETACH DELETE u`, map[string]any{"user_id": userID})
		return nil, err
	})
	return err
}

func (n *Neo4j) AddFriend(ctx context.Context, fromID, toID string) error {
	if fromID == toID {
		return errors.New("cannot friend self")
	}
	session := n.driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)
	_, err := session.ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		_, err := tx.Run(ctx, `
			MATCH (a:User {user_id: $from}), (b:User {user_id: $to})
			MERGE (a)-[:FRIEND_OF]->(b)
			MERGE (b)-[:FRIEND_OF]->(a)
		`, map[string]any{"from": fromID, "to": toID})
		return nil, err
	})
	return err
}

func (n *Neo4j) RemoveFriend(ctx context.Context, fromID, toID string) error {
	session := n.driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)
	_, err := session.ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		_, err := tx.Run(ctx, `
			MATCH (a:User {user_id: $from})-[r:FRIEND_OF]-(b:User {user_id: $to})
			DELETE r
		`, map[string]any{"from": fromID, "to": toID})
		return nil, err
	})
	return err
}

func (n *Neo4j) Friends(ctx context.Context, userID string) ([]string, error) {
	session := n.driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeRead})
	defer session.Close(ctx)
	out, err := session.ExecuteRead(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		res, err := tx.Run(ctx, `
			MATCH (u:User {user_id: $user_id})-[:FRIEND_OF]->(f:User)
			RETURN DISTINCT f.user_id AS id
		`, map[string]any{"user_id": userID})
		if err != nil {
			return nil, err
		}
		var ids []string
		for res.Next(ctx) {
			ids = append(ids, stringFrom(res.Record().AsMap()["id"]))
		}
		return ids, nil
	})
	if err != nil {
		return nil, err
	}
	return out.([]string), nil
}

func (n *Neo4j) SetConsents(ctx context.Context, userID, consentsJSON string) error {
	session := n.driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)
	_, err := session.ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		_, err := tx.Run(ctx, `
			MERGE (u:User {user_id: $user_id})
			SET u.consents = $consents
		`, map[string]any{"user_id": userID, "consents": consentsJSON})
		return nil, err
	})
	return err
}

func (n *Neo4j) GetConsents(ctx context.Context, userID string) (string, error) {
	session := n.driver.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeRead})
	defer session.Close(ctx)
	out, err := session.ExecuteRead(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		res, err := tx.Run(ctx, `
			MATCH (u:User {user_id: $user_id})
			RETURN u.consents AS consents
		`, map[string]any{"user_id": userID})
		if err != nil {
			return "", err
		}
		if !res.Next(ctx) {
			return "", nil
		}
		v := res.Record().AsMap()["consents"]
		if v == nil {
			return "", nil
		}
		return stringFrom(v), nil
	})
	if err != nil {
		return "", err
	}
	return out.(string), nil
}

func stringFrom(v any) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprint(v)
}

func stringMapToList(m map[string]string) []string {
	out := make([]string, 0, len(m)*2)
	for k, v := range m {
		out = append(out, k, v)
	}
	return out
}

func listToStringMap(l []any) map[string]string {
	out := make(map[string]string, len(l)/2)
	for i := 0; i+1 < len(l); i += 2 {
		out[stringFrom(l[i])] = stringFrom(l[i+1])
	}
	return out
}
