package outbound

import (
	"context"
	"marketflow/internal/domain/models"
)

type ExchangeListener interface {
	Start(ctx context.Context, handler func(models.PriceData)) error
}
