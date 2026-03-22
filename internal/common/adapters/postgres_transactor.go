package adapters

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"runtime/debug"

	"example-project/internal/common/domain"
	"example-project/pkg/postgres"
	"example-project/pkg/sqlc/orm"

	"github.com/jackc/pgx/v5"
)

type PostgresTransactor struct {
	conn *postgres.Postgres
	orm  *orm.Queries
}

type PostgresTransactorInterface interface {
	domain.Transactor
}

func NewPostgresTransactor(conn *postgres.Postgres, orm *orm.Queries) *PostgresTransactor {
	return &PostgresTransactor{conn, orm}
}

// WithinTx runs queries within a transaction
//
// The transaction commits when functions are finished without error
// and is rolledback otherwise.
// ref: https://www.kaznacheev.me/posts/en/clean-transactions-in-hexagon/
func (p *PostgresTransactor) WithinTransaction(ctx context.Context, txFunc func(ctx context.Context) error) (err error) {
	var tx pgx.Tx

	// If we're in a nested Txn, re-use existing txn
	tx = postgres.ExtractTx(ctx)
	reuseTxn := true
	if tx == nil {
		newTx, err := p.conn.Pool.Begin(ctx)
		if err != nil {
			return fmt.Errorf("error begin tx: %w", err)
		}

		tx = newTx
		reuseTxn = false
	}

	defer func() {
		p := recover()
		if p != nil {
			slog.Error("recovered from panic", slog.String("StackTrace", string(debug.Stack())))
			if reuseTxn {
				err = fmt.Errorf("panic in child transaction, %s, %s", p, string(debug.Stack()))
			}

			// if err, rollback
			if errRollback := tx.Rollback(ctx); errRollback != nil {
				log.Printf("rollback tx: %v", errRollback)
				err = errRollback
				return
			}
		}
	}()

	// run callback
	err = txFunc(postgres.InjectTx(ctx, tx))
	if err != nil {
		if reuseTxn {
			return err
		}

		// if err, rollback
		if errRollback := tx.Rollback(ctx); errRollback != nil {
			log.Printf("rollback tx: %v", errRollback)
		}
		return err
	}

	if reuseTxn {
		return nil
	}

	// if no err, commit
	if errCommit := tx.Commit(ctx); errCommit != nil {
		err = errCommit
	}

	return
}

func (p *PostgresTransactor) WithQtx(ctx context.Context) orm.Querier {
	tx := postgres.ExtractTx(ctx)
	if tx != nil {
		return orm.New(tx)
	}

	return orm.New(p.conn.Pool)
}
