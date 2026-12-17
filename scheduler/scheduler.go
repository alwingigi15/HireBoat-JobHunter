// Package scheduler runs the automatic morning/evening job searches.
package scheduler

import (
	"context"
	"log"
	"time"

	"github.com/robfig/cron/v3"

	"hireboat/config"
	mrepo "hireboat/repo/masters"
	mservice "hireboat/service"
)

func Start(cfg *config.Config) *cron.Cron {
	c := cron.New(cron.WithLocation(config.Location()))
	search := func(trigger string) func() {
		return func() {
			// Search for every account that has "automatic searches" turned on (one after the other).
			SettingsRepo := mrepo.SettingsRepositoryInterface(&mrepo.SettingsRepository{})
			userIds, err := SettingsRepo.FetchAutoSearchUserIds()
			if err != nil {
				log.Printf("[scheduler] %s search: %v", trigger, err)
				return
			}
			SearchService := mservice.SearchServiceInterface(&mservice.SearchService{})
			for _, userId := range userIds {
				ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
				res, err := SearchService.RunSearch(ctx, userId, trigger, nil)
				cancel()
				if err != nil {
					log.Printf("[scheduler] %s search (user %d): %v", trigger, userId, err)
					continue
				}
				log.Printf("[scheduler] %s search (user %d): found=%d matched=%d new=%d", trigger, userId, res.Found, res.Matched, res.New)
			}
		}
	}
	for _, j := range []struct{ spec, name, trigger string }{
		{cfg.MorningCron, "morning search", "morning"},
		{cfg.EveningCron, "evening search", "evening"},
	} {
		if _, err := c.AddFunc(j.spec, search(j.trigger)); err != nil {
			log.Printf("[scheduler] invalid cron %q for %s: %v", j.spec, j.name, err)
			continue
		}
		log.Printf("[scheduler] %s scheduled: %q (%s)", j.name, j.spec, config.Location())
	}
	c.Start()
	return c
}
