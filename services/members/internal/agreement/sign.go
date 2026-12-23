package agreement

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"slices"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/arn"
	"github.com/Atelier-Epita/intranet/pkg/docstore"
	"github.com/Atelier-Epita/intranet/pkg/ids"
	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/pkg/problem"
	"github.com/Atelier-Epita/intranet/pkg/signing"
)

// Request prepares the current version for the signature of a member. A request in progress on
// this version is kept; one on an older version is withdrawn.
func (s *Service) Request(ctx context.Context, memberID, id string) (MemberDocument, error) {
	d, err := s.Get(ctx, id)
	if err != nil {
		return MemberDocument{}, err
	}
	if !d.Open() {
		return MemberDocument{}, errNotPublished
	}
	sgs, err := s.ofMember(ctx, memberID, d.ID)
	if err != nil {
		return MemberDocument{}, err
	}
	if view(d, sgs).State == StateSigned {
		return MemberDocument{}, errSigned
	}
	for _, sg := range sgs {
		switch {
		case sg.Status != statusPending:
		case sg.Version == d.Current.Number:
			return view(d, sgs), nil
		default:
			if err := s.withdraw(ctx, sg); err != nil {
				return MemberDocument{}, err
			}
		}
	}
	sg, err := s.send(ctx, memberID, d)
	if err != nil {
		return MemberDocument{}, err
	}
	return view(d, append(sgs, sg)), nil
}

func (s *Service) send(ctx context.Context, memberID string, d Document) (Signature, error) {
	m, err := s.Members.Load(ctx, memberID)
	if err != nil {
		return Signature{}, err
	}
	name := cmp.Or(strings.TrimSpace(m.FirstName+" "+m.LastName), m.DisplayName, "Membre")
	src, err := s.Files.Download(ctx, d.Current.FileID)
	if err != nil {
		return Signature{}, err
	}
	if h := sha256.Sum256(src); hex.EncodeToString(h[:]) != d.Current.SHA256 {
		return Signature{}, problem.BadGateway("the stored document differs from the published version")
	}
	now := s.Now.Now()
	b, fields, err := withSignaturePage(ctx, src, page{Title: d.Title, Version: d.Current.Number, SHA256: d.Current.SHA256, Name: name, Date: now})
	if err != nil {
		return Signature{}, problem.Internal(err)
	}
	sg := Signature{ID: ids.New(), DocumentID: d.ID, MemberID: memberID, Version: d.Current.Number, Status: statusPending, RequestedAt: now}
	owner := SignatureARN(memberID, sg.ID).String()
	env, err := s.Signing.Create(ctx, signing.NewEnvelope{Owner: owner, Parents: []string{}, Kind: EnvelopeKind, Title: d.Title,
		Language: cmp.Or(m.Locale, "fr"), RedirectURL: s.Redirect, Document: b, Signers: []signing.Signer{{Name: name, Fields: fields}}})
	if err != nil {
		return Signature{}, err
	}
	sg.EnvelopeID = env.ID
	err = s.commit(ctx, docstore.Effects{}, "members.document.request_signature", owner, func(ctx context.Context) error {
		_, err := s.Store.DocumentSignatures.InsertOne(ctx, sg)
		if mongox.IsDuplicate(err) { // requested twice at once: the first one wins
			return errConflict
		}
		return err
	})
	if err != nil {
		if derr := s.Signing.Drop(ctx, env.ID); derr != nil {
			s.Log.WarnContext(ctx, "envelope not withdrawn", "envelope", env.ID, "err", derr)
		}
	}
	return sg, err
}

// Session returns what the member needs to sign the request in progress.
func (s *Service) Session(ctx context.Context, memberID, id string) (signing.Session, error) {
	sg, err := s.pending(ctx, memberID, id)
	if err != nil {
		return signing.Session{}, err
	}
	env, err := s.Signing.Get(ctx, sg.EnvelopeID)
	if err != nil {
		return signing.Session{}, err
	}
	return env.Session(0)
}

// Refresh reads the request in progress again (after the member signed) and returns the document.
func (s *Service) Refresh(ctx context.Context, memberID, id string) (MemberDocument, error) {
	d, err := s.Get(ctx, id)
	if err != nil {
		return MemberDocument{}, err
	}
	if d.Current == nil {
		return MemberDocument{}, errNotPublished
	}
	if sg, err := s.pending(ctx, memberID, id); err == nil {
		env, err := s.Signing.Refresh(ctx, sg.EnvelopeID, SignatureARN(memberID, sg.ID).String())
		if err == nil {
			err = s.apply(ctx, sg, env)
		}
		if err != nil {
			return MemberDocument{}, err
		}
	} else if problem.From(err).Code != errNotRequested.Code {
		return MemberDocument{}, err
	}
	sgs, err := s.ofMember(ctx, memberID, id)
	return view(d, sgs), err
}

// Apply records the outcome of an envelope; unknown and stale ones are ignored.
func (s *Service) Apply(ctx context.Context, env signing.Envelope) error {
	o, err := arn.Parse(env.Owner)
	if err != nil {
		return nil
	}
	if _, ok := SignatureOwner(o); !ok {
		return nil
	}
	sg, found, err := mongox.Get[Signature](ctx, s.Store.DocumentSignatures, mongox.ByID(o.Leaf().ID))
	if err != nil {
		return unavailable(err)
	}
	if !found || sg.EnvelopeID != env.ID {
		return nil
	}
	return s.apply(ctx, sg, env)
}

func (s *Service) apply(ctx context.Context, sg Signature, env signing.Envelope) error {
	if sg.Status != statusPending {
		return nil
	}
	switch env.Status {
	case signing.StatusRejected, signing.StatusCancelled:
		return s.remove(ctx, sg)
	case signing.StatusCompleted:
	default:
		return nil
	}
	if env.SignedFileID == "" {
		return problem.BadGateway("completed envelope without signed document")
	}
	at := s.Now.Now()
	if env.CompletedAt != nil {
		at = env.CompletedAt.UTC().Truncate(time.Millisecond)
	}
	ev := docstore.Event{Type: EventSigned, Subject: sg.DocumentID, Data: EventData{DocumentID: sg.DocumentID, Version: sg.Version, MemberID: sg.MemberID}}
	return s.commit(ctx, docstore.Effects{Events: []docstore.Event{ev}}, "members.document.sign", SignatureARN(sg.MemberID, sg.ID).String(),
		func(ctx context.Context) error {
			res, err := s.Store.DocumentSignatures.UpdateOne(ctx, append(mongox.ByID(sg.ID), bson.E{Key: "status", Value: statusPending}),
				bson.D{{Key: "$set", Value: bson.D{{Key: "status", Value: statusSigned}, {Key: "signed_at", Value: at},
					{Key: "file_id", Value: env.SignedFileID}, {Key: "certificate_file_id", Value: env.CertificateFileID}}}})
			if err == nil && res.MatchedCount == 0 {
				return errConflict
			}
			return err
		})
}

// Forget withdraws the requests in progress of an erased member. Their signatures stay, under
// their pseudonymous ID; the signed copies are files of the member and go with them.
func (s *Service) Forget(ctx context.Context, memberID string) error {
	sgs, err := s.ofMember(ctx, memberID, "")
	if err != nil {
		return err
	}
	for _, sg := range sgs {
		if sg.Status != statusPending {
			continue
		}
		if err := s.withdraw(ctx, sg); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) withdraw(ctx context.Context, sg Signature) error {
	if err := s.Signing.Drop(ctx, sg.EnvelopeID); err != nil {
		return err
	}
	return s.remove(ctx, sg)
}

func (s *Service) remove(ctx context.Context, sg Signature) error {
	return s.commit(ctx, docstore.Effects{}, "members.document.withdraw_signature", SignatureARN(sg.MemberID, sg.ID).String(),
		func(ctx context.Context) error {
			_, err := s.Store.DocumentSignatures.DeleteOne(ctx, append(mongox.ByID(sg.ID), bson.E{Key: "status", Value: statusPending}))
			return err
		})
}

func (s *Service) pending(ctx context.Context, memberID, id string) (Signature, error) {
	sg, found, err := mongox.Get[Signature](ctx, s.Store.DocumentSignatures,
		bson.D{{Key: "member_id", Value: memberID}, {Key: "document_id", Value: id}, {Key: "status", Value: statusPending}})
	if err == nil && !found {
		return sg, errNotRequested
	}
	return sg, unavailable(err)
}

// ofMember returns the signatures of a member, on every document when documents is empty.
func (s *Service) ofMember(ctx context.Context, memberID string, documents ...string) ([]Signature, error) {
	f := bson.D{{Key: "member_id", Value: memberID}}
	if ds := slices.DeleteFunc(slices.Clone(documents), func(d string) bool { return d == "" }); len(ds) > 0 {
		f = append(f, bson.E{Key: "document_id", Value: bson.D{{Key: "$in", Value: ds}}})
	}
	out, err := mongox.Find[Signature](ctx, mongox.Primary(s.Store.DocumentSignatures), f, options.Find().SetSort(bson.D{{Key: "version", Value: 1}}))
	return out, unavailable(err)
}
