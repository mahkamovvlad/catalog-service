package pprocessor

import (
	"context"
	"sync"

	"github.com/rs/zerolog/log"

	"github.com/mahkamovvlad/catalog-service/internal/app/processor"
	"github.com/mahkamovvlad/catalog-service/internal/app/repository"
)

type procMigrate struct {
	migrator repository.Migrate
}

func NewMigrator(migrator repository.Migrate) processor.Processor {
	return &procMigrate{
		migrator: migrator,
	}
}

func (p *procMigrate) StartAsync(ctx context.Context, wg *sync.WaitGroup) {
	processor.Wrap(ctx, wg, p.job)
}

func (p *procMigrate) job(ctx context.Context) {
	oldVer, newVer, err := p.migrator.Migrate(ctx)
	if err != nil {
		log.Error().Err(err).Msg("failed to apply database migrations")
		return
	}
	if oldVer != newVer {
		log.Info().Int64("oldVer", oldVer).Int64("newVer", newVer).Msg("Repository schema has been updated")
		return
	}
	log.Info().Int64("oldVer", oldVer).Int64("newVer", newVer).Msg("schema is up to date")
}
