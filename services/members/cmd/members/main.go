// Command members serves member profiles, provisioning, membership terms, trainings and history.
package main

import (
	"context"
	"log/slog"
	"time"

	"github.com/Atelier-Epita/intranet/pkg/authzclient"
	"github.com/Atelier-Epita/intranet/pkg/cryptox"
	"github.com/Atelier-Epita/intranet/pkg/cryptox/barbican"
	"github.com/Atelier-Epita/intranet/pkg/principal"
	"github.com/Atelier-Epita/intranet/pkg/service"
	"github.com/Atelier-Epita/intranet/pkg/signing"
	"github.com/Atelier-Epita/intranet/pkg/svcclient"
	"github.com/Atelier-Epita/intranet/services/members/internal/agreement"
	"github.com/Atelier-Epita/intranet/services/members/internal/api"
	"github.com/Atelier-Epita/intranet/services/members/internal/config"
	"github.com/Atelier-Epita/intranet/services/members/internal/history"
	"github.com/Atelier-Epita/intranet/services/members/internal/login"
	"github.com/Atelier-Epita/intranet/services/members/internal/member"
	"github.com/Atelier-Epita/intranet/services/members/internal/membership"
	"github.com/Atelier-Epita/intranet/services/members/internal/owndata"
	"github.com/Atelier-Epita/intranet/services/members/internal/provision"
	"github.com/Atelier-Epita/intranet/services/members/internal/store"
	"github.com/Atelier-Epita/intranet/services/members/internal/training"
)

func main() { service.Main("members", run) }

func providers(ctx context.Context, cfg config.Config, log *slog.Logger) (provision.Workspace, provision.Directory, error) {
	var ws provision.Workspace = provision.FakeWorkspace{Log: log}
	var dir provision.Directory = provision.FakeDirectory{Log: log, Domain: cfg.Google.Domain}
	if cfg.Google.Enabled() {
		g, err := provision.NewGoogle(ctx, cfg.Google.SAJSONFile, cfg.Google.AdminSubject)
		if err != nil {
			return nil, nil, err
		}
		ws = g
	} else {
		log.Warn("google workspace not configured: using fake provisioning")
	}
	if cfg.Keycloak.Enabled() {
		k := cfg.Keycloak
		dir = provision.NewKeycloak(k.URL, k.Realm, k.ClientID, k.ClientSecret, k.GoogleIDP)
	} else {
		log.Warn("keycloak not configured: using fake provisioning")
	}
	return ws, dir, nil
}

func run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	kek, err := barbican.Load(ctx, cfg.KEK)
	if err != nil {
		return err
	}
	app, err := service.Start(ctx, cfg.Backend)
	if err != nil {
		return err
	}
	defer app.Close()
	log := app.Log
	st := store.New(app.Mongo, app.DB)
	if err := st.EnsureIndexes(ctx); err != nil {
		return err
	}
	var signer *principal.Signer
	if cfg.SigningKey != "" {
		if signer, err = principal.NewSigner(cfg.SigningKey); err != nil {
			return err
		}
	} else {
		log.Warn("PRINCIPAL_SIGNING_KEY not set: documents cannot be signed")
	}
	ws, dir, err := providers(ctx, cfg, log)
	if err != nil {
		return err
	}
	ms := &membership.Service{Store: st, StartMonth: time.Month(cfg.TermStartMonth), Log: log}
	if err := ms.Seed(ctx); err != nil {
		return err
	}
	keys := cryptox.NewKeyring(app.DB, kek)
	mem := &member.Service{
		Store: st, Keys: keys, Workspace: ws, Directory: dir, Membership: ms,
		Domain: cfg.Google.Domain, PurgeDelay: cfg.PurgeDelay, ProvisioningTTL: cfg.ProvisioningTTL,
		DefaultStatus: cfg.DefaultStatus, Log: log,
	}
	docs := &agreement.Service{Store: st, Members: mem, Files: svcclient.NewFiles(cfg.FilesURL, agreement.MaxPDFBytes),
		Signing: signing.New(cfg.SignaturesURL, store.Service, signer), Redirect: cfg.SignedRedirect, Log: log}
	(&api.Handler{
		Members: mem, Membership: ms, Trainings: &training.Service{Store: st}, Documents: docs,
		History: &history.Service{Sources: history.Sources(st)}, Authz: authzclient.New(cfg.AuthzURL),
		OwnData: owndata.New(cfg.OwnData, log),
	}).Register(app.Server.Engine)

	app.Consume("members", []string{history.AssignmentTopic}, history.Handler(st.RoleHistory, log))
	app.Consume(login.Group, []string{login.SessionTopic}, login.Handler(mem, log))
	app.Consume("members-signing", []string{signing.Topic},
		signing.Handler(map[string]func(context.Context, signing.Envelope) error{agreement.EnvelopeKind: docs.Apply}, log))
	app.Consume("members-documents", []string{agreement.MemberTopic}, agreement.ErasureHandler(docs, log))
	app.Every("members-purge", cfg.PurgeInterval, "members purged", mem.PurgeDue)
	app.Every("members-provisioning-expiry", cfg.PurgeInterval, "abandoned provisionings removed", mem.ExpireProvisionings)
	app.Every("members-event-scrub", cfg.PurgeInterval, "account IDs removed from events", mem.ScrubEvents)
	app.Every("members-rewrap", cryptox.RewrapInterval, "data keys rewrapped", keys.Rewrap)
	app.Every("members-renewal", cfg.RenewalInterval, "membership terms renewed", ms.Renew)
	return app.Run(ctx)
}
