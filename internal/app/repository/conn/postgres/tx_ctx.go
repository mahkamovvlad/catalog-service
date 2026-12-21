package rcpostgres

import (
	"context"

	"github.com/uptrace/bun"
)

type contextKeyTx struct{}

func getTxFromContext(ctx context.Context) bun.Tx {
	value := ctx.Value(contextKeyTx{})
	if value == nil {
		return bun.Tx{}
	}

	tx, ok := value.(bun.Tx)
	if !ok {
		return bun.Tx{}
	}

	return tx
}

func setTxToContext(ctx context.Context, tx bun.Tx) context.Context {
	return context.WithValue(ctx, contextKeyTx{}, tx)
}
