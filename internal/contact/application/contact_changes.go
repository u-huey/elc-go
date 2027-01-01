package application

import (
	"cmp"
	"context"
	"encoding/json"
	"reflect"
	"time"

	changes "github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/contact/domain"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/db"
)

const ContactEntity = "contact"

type ContactStore interface {
	domain.ContactRepository
	Lock(ctx context.Context, id string) (*domain.Contact, error)
}

type contactSnapshot struct {
	ContactView
	UpdatedAt time.Time `json:"updated_at"`
}

type ContactChanges struct {
	Repo func(db.Querier) ContactStore
}

var (
	contactCreateFields = changes.JSONFields(reflect.TypeOf(CreateContactRequest{}))
	contactUpdateFields = changes.JSONFields(reflect.TypeOf(UpdateContactRequest{}))
)

var contactClearable = []string{"label"}

func (c ContactChanges) Snapshot(ctx context.Context, q db.Querier, id string) (*changes.Snapshot, error) {
	contact, err := c.Repo(q).Lock(ctx, id)
	if err != nil || contact == nil {
		return nil, err
	}
	var label string
	if contact.Label() != nil {
		label = *contact.Label()
	}
	return changes.Encode(cmp.Or(label, contact.Value()), contactSnapshot{ContactView: NewContactView(contact), UpdatedAt: contact.UpdatedAt()})
}

func (c ContactChanges) Normalize(action changes.Action, payload json.RawMessage) (json.RawMessage, error) {
	return changes.CanonicalRequest(action, payload, contactCreateFields, contactUpdateFields, contactClearable...)
}

func (c ContactChanges) Merge(action changes.Action, base, patch json.RawMessage) (json.RawMessage, error) {
	return changes.MergePayload(c, action, base, patch)
}

func (c ContactChanges) Apply(ctx context.Context, q db.Querier, action changes.Action, id string, payload json.RawMessage) error {
	repo := c.Repo(q)
	if action == changes.ActionCreate {
		var req CreateContactRequest
		if err := changes.Decode(payload, &req); err != nil {
			return err
		}
		input := toCreateContactInput(req)
		input.ID = id
		_, err := CreateContact(ctx, repo, input)
		return err
	}

	contact, err := repo.Lock(ctx, id)
	if err != nil {
		return err
	}
	if contact == nil {
		return apperr.NewNotFoundError("contact")
	}
	switch action {
	case changes.ActionUpdate:
		payload, err := changes.BlankNulls(payload, contactClearable...)
		if err != nil {
			return err
		}
		var req UpdateContactRequest
		if err := changes.Decode(payload, &req); err != nil {
			return err
		}
		_, err = UpdateContact(ctx, repo, toUpdateContactInput(id, req))
		return err
	case changes.ActionDelete:
		return DeleteContact(ctx, repo, id)
	default:
		return apperr.NewValidationError("thao tác không hỗ trợ: "+string(action), nil)
	}
}
