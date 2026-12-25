package agreement

import (
	"context"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/Atelier-Epita/intranet/pkg/mongox"
	"github.com/Atelier-Epita/intranet/services/members/internal/member"
)

// view combines a published document with the signatures of one member, sorted by version.
func view(d Document, sgs []Signature) MemberDocument {
	out := MemberDocument{ID: d.ID, Title: d.Title, Blocking: d.Blocking, Current: *d.Current, State: StateRequired}
	for _, sg := range sgs {
		switch {
		case sg.DocumentID != d.ID:
		case sg.Status == statusSigned:
			out.Signature = &sg
		case sg.Version == d.Current.Number:
			out.Pending = true
		}
	}
	if out.Signature != nil {
		out.State = StateOutdated
		if out.Signature.Version >= d.Required {
			out.State, out.Pending = StateSigned, false
		}
	}
	return out
}

// ForMember returns the open documents by ID with what the member signed.
func (s *Service) ForMember(ctx context.Context, memberID, after string, limit int) ([]MemberDocument, error) {
	ds, err := mongox.Page[Document](ctx, s.Store.Documents,
		bson.D{{Key: "archived_at", Value: nil}, {Key: "current", Value: bson.D{{Key: "$ne", Value: nil}}}}, after, limit)
	if err != nil || len(ds) == 0 {
		return nil, unavailable(err)
	}
	docIDs := make([]string, len(ds))
	for i, d := range ds {
		docIDs[i] = d.ID
	}
	sgs, err := s.ofMember(ctx, memberID, docIDs...)
	if err != nil {
		return nil, err
	}
	out := make([]MemberDocument, len(ds))
	for i, d := range ds {
		out[i] = view(d, sgs)
	}
	return out, nil
}

// Export returns up to limit signatures of a member after the given ID, for their GDPR export.
func (s *Service) Export(ctx context.Context, memberID, after string, limit int) ([]Signature, error) {
	out, err := mongox.Page[Signature](ctx, s.Store.DocumentSignatures,
		bson.D{{Key: "member_id", Value: memberID}, {Key: "status", Value: statusSigned}}, after, limit)
	return out, unavailable(err)
}

func active() bson.D {
	return bson.D{{Key: "deleted_at", Value: nil}, {Key: "erased_at", Value: nil}}
}

// upToDate returns the members whose signature is still valid.
func (s *Service) upToDate(ctx context.Context, d Document) ([]string, error) {
	members := []string{}
	err := s.Store.DocumentSignatures.Distinct(ctx, "member_id", bson.D{{Key: "document_id", Value: d.ID},
		{Key: "status", Value: statusSigned}, {Key: "version", Value: bson.D{{Key: "$gte", Value: d.Required}}}}).Decode(&members)
	return members, unavailable(err)
}

func signedFilter(members []string, signed bool) bson.D {
	op := "$in"
	if !signed {
		op = "$nin"
	}
	// Wrapped in $and so the cursor condition on _id does not override it.
	return append(active(), bson.E{Key: "$and", Value: bson.A{bson.D{{Key: "_id", Value: bson.D{{Key: op, Value: members}}}}}})
}

// Progress counts the active members who signed a document and those who still have to.
type Progress struct {
	Signed  int64 `json:"signed"`
	Missing int64 `json:"missing"`
}

// Progress returns how many active members signed d.
func (s *Service) Progress(ctx context.Context, d Document) (Progress, error) {
	var p Progress
	members, err := s.upToDate(ctx, d)
	if err != nil {
		return p, err
	}
	if p.Signed, err = s.Store.Members.CountDocuments(ctx, signedFilter(members, true)); err != nil {
		return p, unavailable(err)
	}
	p.Missing, err = s.Store.Members.CountDocuments(ctx, signedFilter(members, false))
	return p, unavailable(err)
}

// Signatories returns the active members by ID who signed d, or who still have to.
func (s *Service) Signatories(ctx context.Context, d Document, signed bool, after string, limit int) ([]Signatory, error) {
	members, err := s.upToDate(ctx, d)
	if err != nil {
		return nil, err
	}
	ms, err := mongox.Page[member.Member](ctx, s.Store.Members, signedFilter(members, signed), after, limit)
	if err != nil {
		return nil, unavailable(err)
	}
	page := make([]string, len(ms))
	for i, m := range ms {
		page[i] = m.ID
	}
	sgs, err := mongox.Find[Signature](ctx, s.Store.DocumentSignatures, bson.D{{Key: "document_id", Value: d.ID},
		{Key: "status", Value: statusSigned}, {Key: "member_id", Value: bson.D{{Key: "$in", Value: page}}}},
		options.Find().SetSort(bson.D{{Key: "version", Value: 1}}))
	if err != nil {
		return nil, unavailable(err)
	}
	last := map[string]*Signature{}
	for i := range sgs {
		last[sgs[i].MemberID] = &sgs[i]
	}
	out := make([]Signatory, len(ms))
	for i, m := range ms {
		out[i] = Signatory{MemberID: m.ID, DisplayName: m.DisplayName, Signature: last[m.ID]}
	}
	return out, nil
}
