package presentation

import (
	"cmp"
	"context"
	"encoding/json"
	"reflect"

	changes "github.com/u-huey/elc-go/internal/changes/domain"
	"github.com/u-huey/elc-go/internal/contact/application"
	"github.com/u-huey/elc-go/internal/contact/domain"
	"github.com/u-huey/elc-go/internal/contact/infrastructure"
	"github.com/u-huey/elc-go/internal/platform/apperr"
	"github.com/u-huey/elc-go/internal/platform/db"
)

const ContactEntity = "contact"

type ContactStore interface {
	domain.ContactRepository
	Lock(ctx context.Context, id string) (*domain.Contact, error)
}

func NewContactStore(q db.Querier) ContactStore {
	return infrastructure.NewPostgresContactRepository(q)
}

type ContactChanges struct {
	Repo func(db.Querier) ContactStore
}

var (
	contactCreateFields = changes.JSONFields(reflect.TypeOf(createContactRequest{}))
	contactUpdateFields = changes.JSONFields(reflect.TypeOf(updateContactRequest{}))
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
	return changes.Encode(cmp.Or(label, contact.Value()), toContactResponse(contact))
}

func (c ContactChanges) Normalize(action changes.Action, payload json.RawMessage) (json.RawMessage, error) {
	return changes.CanonicalRequest(action, payload, contactCreateFields, contactUpdateFields, contactClearable...)
}

func (c ContactChanges) Apply(ctx context.Context, q db.Querier, action changes.Action, id string, payload json.RawMessage) error {
	repo := c.Repo(q)
	if action == changes.ActionCreate {
		var req createContactRequest
		if err := changes.Decode(payload, &req); err != nil {
			return err
		}
		input := toCreateContactInput(req)
		input.ID = id
		_, err := application.CreateContact(ctx, repo, input)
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
		var req updateContactRequest
		if err := changes.Decode(payload, &req); err != nil {
			return err
		}
		_, err = application.UpdateContact(ctx, repo, toUpdateContactInput(id, req))
		return err
	case changes.ActionDelete:
		return application.DeleteContact(ctx, repo, id)
	default:
		return apperr.NewValidationError("thao tác không hỗ trợ: "+string(action), nil)
	}
}
