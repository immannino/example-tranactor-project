package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"time"

	"example-project/pkg/sqlc/orm"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
)

const (
	_defaultMaxPoolSize  = 3
	_defaultConnAttempts = 5
	_defaultConnTimeout  = time.Second
)

type PostgresSecret struct {
	Name         string `json:"name" env:"DATABASE_NAME"`
	Username     string `json:"username" env:"DATABASE_USER"`
	Password     string `json:"password" env:"DATABASE_PASSWORD"`
	Host         string `json:"host" env:"DATABASE_HOST"`
	Port         uint16 `json:"port" env:"DATABASE_PORT"`
	DBConnString string `json:"dbConnString" env:"DATABASE_CONN_URI"`
}

type Postgres struct {
	maxPoolSize  int
	connAttempts int
	connTimeout  time.Duration
	verifyCA     bool

	Pool *pgxpool.Pool
	// sqlc integration
	Orm *orm.Queries
}

type PostgresInterface interface {
	Ping() error
	Close()
	WithQtx(ctx context.Context) orm.Querier
	SqlDB() *sql.DB
}

func NewPostgresDB(cfg *PostgresSecret) (*Postgres, error) {
	pg := &Postgres{
		maxPoolSize:  _defaultMaxPoolSize,
		connAttempts: _defaultConnAttempts,
		connTimeout:  _defaultConnTimeout,
	}

	connString := cfg.DBConnString
	if pg.verifyCA {
		connString = fmt.Sprintf("%s?sslmode=verify-ca", connString)
	}

	poolConfig, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, fmt.Errorf("postgres - NewPostgres - pgxpool.ParseConfig: %w", err)
	}

	poolConfig.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		conn.TypeMap().RegisterType(&pgtype.Type{
			Name:  "uuid",
			OID:   pgtype.UUIDOID,
			Codec: pgtype.UUIDCodec{},
		})

		// Register UUID array
		conn.TypeMap().RegisterType(&pgtype.Type{
			Name: "_uuid",
			OID:  2951, // UUID array OID
			Codec: &pgtype.ArrayCodec{ElementType: &pgtype.Type{
				Name:  "uuid",
				OID:   pgtype.UUIDOID,
				Codec: pgtype.UUIDCodec{},
			}},
		})
		return nil
	}
	poolConfig.MaxConns = int32(pg.maxPoolSize)

	for pg.connAttempts > 0 {
		pg.Pool, err = pgxpool.NewWithConfig(context.Background(), poolConfig)
		if err == nil {
			break
		}

		log.Printf("Postgres is trying to connect, attempts left: %d - %v", pg.connAttempts, err)

		time.Sleep(pg.connTimeout)

		pg.connAttempts--
	}
	if err != nil {
		return nil, fmt.Errorf("postgres - NewPostgres - connAttempts == 0: %w", err)
	}

	pg.Orm = orm.New(pg.Pool)

	return pg, nil
}

func (p *Postgres) Close() {
	if p.Pool != nil {
		p.Pool.Close()
	}
}

// Ping is a method that pings the database
func (p *Postgres) Ping() error {
	conn, err := p.Pool.Acquire(context.Background())
	if err != nil {
		return err
	}
	defer conn.Release()
	return conn.Conn().Ping(context.Background())
}

func (p *Postgres) WithQtx(ctx context.Context) orm.Querier {
	tx := ExtractTx(ctx)
	if tx != nil {
		return orm.New(tx)
	}

	return orm.New(p.Pool)
}

func (p *Postgres) SqlDB() *sql.DB {
	return stdlib.OpenDBFromPool(p.Pool)
}
