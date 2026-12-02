package repository_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"clientesFrecuentes/internal/model"
	"clientesFrecuentes/internal/repository"
)

func TestPostgresGiftCardConcurrentRedemptionCreditsOnce(t *testing.T) {
	pool, _, svc := codeFixture(t)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	f := fixtureReviews(t, pool)
	batch, err := svc.CreateGiftCardBatch(ctx, f.owner, f.brand, model.GiftCardCreateRequest{
		Title: "Gift Card", BranchID: f.branch, Amount: 5, Quantity: 1,
	})
	if err != nil || len(batch.Codes) != 1 {
		t.Fatalf("create batch: %d codes, %v", len(batch.Codes), err)
	}
	code := batch.Codes[0]

	// Force both redemption transactions to take a snapshot before either writes.
	gate, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer gate.Rollback(t.Context())
	if _, err := gate.Exec(ctx, `SELECT id FROM gift_card_codes WHERE id=$1 FOR UPDATE`, code.ID); err != nil {
		t.Fatal(err)
	}
	results := make(chan error, 2)
	for _, customer := range []int64{f.customer, f.other} {
		go func() {
			_, err := svc.RedeemGiftCard(ctx, customer, code.Token)
			results <- err
		}()
	}
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		var waiting int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM pg_stat_activity
			WHERE datname=current_database() AND wait_event_type='Lock'
			AND query LIKE 'SELECT gc.id,gc.batch_id,%'`).Scan(&waiting); err != nil {
			t.Fatal(err)
		}
		if waiting == 2 {
			break
		}
		select {
		case <-ctx.Done():
			t.Fatal("both redemptions did not reach the row lock")
		case <-ticker.C:
		}
	}
	if err := gate.Rollback(ctx); err != nil {
		t.Fatal(err)
	}

	var successes, unavailable int
	for range 2 {
		switch err := <-results; {
		case err == nil:
			successes++
		case errors.Is(err, repository.ErrGiftCardUnavailable):
			unavailable++
		default:
			t.Fatalf("redemption failed with unexpected error: %v", err)
		}
	}
	if successes != 1 || unavailable != 1 {
		t.Fatalf("expected one redemption and one unavailable code, got %d and %d", successes, unavailable)
	}
	var movements, points int
	if err := pool.QueryRow(ctx, `SELECT
		(SELECT count(*) FROM historial_movimientos WHERE marca_id=$1),
		(SELECT COALESCE(sum(saldo_puntos), 0) FROM tarjetas WHERE marca_id=$1)`,
		f.brand,
	).Scan(&movements, &points); err != nil {
		t.Fatal(err)
	}
	if movements != 1 || points != 5 {
		t.Fatalf("expected one credit of five points, got %d movements and %d points", movements, points)
	}
}
