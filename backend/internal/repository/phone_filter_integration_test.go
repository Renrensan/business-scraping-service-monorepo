package repository

import (
	"context"
	"testing"

	"business-scraping-service/backend/internal/model"
)

// The phone filter finds a lead from a WhatsApp number whatever format the number was saved in.
func TestLeads_PhoneFilter(t *testing.T) {
	pool := testDB(t)
	ctx := context.Background()
	leads := NewBusinessRepository(pool)
	contacts := NewContactRepository(pool)

	main := &model.BusinessLead{PlaceID: "p-main", Name: "Main Phone Villa", PrimaryPhone: "0812-3456-7890"}
	extra := &model.BusinessLead{PlaceID: "p-extra", Name: "Extra Phone Villa", PrimaryPhone: "(0361) 123456", Phones: []string{"(0361) 123456", "+62 813 1111 2222"}}
	person := &model.BusinessLead{PlaceID: "p-person", Name: "Contact Person Villa"}
	for _, l := range []*model.BusinessLead{main, extra, person} {
		if _, err := leads.Upsert(ctx, l); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := contacts.Create(ctx, person.ID, model.LeadContactInput{Name: "Made", Phone: "0857 9999 0000"}); err != nil {
		t.Fatal(err)
	}
	// A scalar in the phones column must not break the query.
	if _, err := pool.Exec(ctx, `UPDATE business_leads SET phones = '"0812"'::jsonb WHERE id = $1`, person.ID); err != nil {
		t.Fatal(err)
	}

	for phone, want := range map[string]string{
		"6281234567890": main.ID.String(),
		"6281311112222": extra.ID.String(),
		"62361123456":   extra.ID.String(),
		"6285799990000": person.ID.String(),
		"6280000000000": "",
	} {
		res, err := leads.List(ctx, model.BusinessFilter{Phone: phone, Page: 1, PageSize: 10})
		if err != nil {
			t.Fatalf("%s: %v", phone, err)
		}
		switch {
		case want == "" && res.TotalCount != 0:
			t.Errorf("%s matched %d leads", phone, res.TotalCount)
		case want != "" && (res.TotalCount != 1 || res.Items[0].ID.String() != want):
			t.Errorf("%s: got %d leads %+v", phone, res.TotalCount, res.Items)
		}
	}
}
