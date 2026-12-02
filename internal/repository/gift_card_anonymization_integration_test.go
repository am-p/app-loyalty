package repository_test

import (
	"errors"
	"testing"
	"time"

	"clientesFrecuentes/internal/model"
	"clientesFrecuentes/internal/repository"
)

func TestPostgresGiftCardRedemptionSurvivesAccountAnonymization(t *testing.T) {
	pool, _, svc := codeFixture(t)
	ctx := t.Context()
	f := fixtureReviews(t, pool)
	batch, err := svc.CreateGiftCardBatch(ctx, f.owner, f.brand, model.GiftCardCreateRequest{
		Title: "Gift Card", BranchID: f.branch, Amount: 5, Quantity: 2,
	})
	if err != nil || len(batch.Codes) != 2 {
		t.Fatalf("create batch: %d codes, %v", len(batch.Codes), err)
	}
	code := batch.Codes[0]
	redemption, err := svc.RedeemGiftCard(ctx, f.customer, code.Token)
	if err != nil || redemption.Movement.BalanceAfter != 5 {
		t.Fatalf("redeem card: balance %d, %v", redemption.Movement.BalanceAfter, err)
	}
	var redeemedAt time.Time
	if err := pool.QueryRow(ctx, `SELECT redeemed_at FROM gift_card_codes WHERE id=$1`, code.ID).Scan(&redeemedAt); err != nil {
		t.Fatal(err)
	}

	result, err := svc.AnonymizeCurrentUser(ctx, f.customer, 1, model.AnonymizeAccountRequest{Confirmation: "BAJA"})
	if err != nil || !result.AccessRevoked {
		t.Fatalf("anonymize account: access revoked=%t, %v", result.AccessRevoked, err)
	}
	var detached, movementRemoved bool
	if err := pool.QueryRow(ctx, `SELECT
		redeemed_by IS NULL AND movement_id IS NULL AND redeemed_at=$2,
		NOT EXISTS(SELECT 1 FROM historial_movimientos WHERE id=$3)
		FROM gift_card_codes WHERE id=$1`, code.ID, redeemedAt, redemption.Movement.ID).Scan(&detached, &movementRemoved); err != nil {
		t.Fatal(err)
	}
	if !detached || !movementRemoved {
		t.Fatalf("anonymized code retained redemption only=%t, movement removed=%t", detached, movementRemoved)
	}
	if _, err := svc.RedeemGiftCard(ctx, f.other, code.Token); !errors.Is(err, repository.ErrGiftCardUnavailable) {
		t.Fatalf("redeem anonymized code: %v", err)
	}
	detail, err := svc.GiftCardBatch(ctx, f.owner, f.brand, batch.ID)
	if err != nil || detail.RedeemedCount != 1 || len(detail.Codes) != 2 {
		t.Fatalf("batch after anonymization: %d redemptions, %d codes, %v", detail.RedeemedCount, len(detail.Codes), err)
	}
	for _, item := range detail.Codes {
		if item.ID == code.ID {
			if !item.Redeemed || item.Redeemer != nil || item.ClaimURL != "" {
				t.Fatal("anonymized redemption exposes identity or a printable code")
			}
		} else if item.Redeemed || item.ClaimURL == "" {
			t.Fatal("unused code became unavailable")
		}
	}
}
