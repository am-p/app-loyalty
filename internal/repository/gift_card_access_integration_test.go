package repository_test

import (
	"errors"
	"testing"

	"clientesFrecuentes/internal/model"
	"clientesFrecuentes/internal/repository"
)

func TestPostgresGiftCardBatchReadsRequireBranchAccess(t *testing.T) {
	pool, _, svc := codeFixture(t)
	ctx := t.Context()
	merchant := fixtureReviews(t, pool)
	batch, err := svc.CreateGiftCardBatch(ctx, merchant.owner, merchant.brand, model.GiftCardCreateRequest{
		Title: "Regalo de sucursal", BranchID: merchant.branch, Amount: 5, Quantity: 2,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = svc.RedeemGiftCard(ctx, merchant.customer, batch.Codes[0].Token); err != nil {
		t.Fatal(err)
	}

	if batches, err := svc.ListGiftCardBatches(ctx, merchant.operator, merchant.brand); err != nil || len(batches) != 0 {
		t.Fatalf("batches without branch access: count=%d err=%v", len(batches), err)
	}
	if _, err := svc.GiftCardBatch(ctx, merchant.operator, merchant.brand, batch.ID); !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("batch detail without branch access: %v", err)
	}
	if _, err = pool.Exec(ctx, `INSERT INTO membresias_sucursales(membresia_id,sucursal_id,marca_id)
		SELECT id,$2,$3 FROM membresias_marca WHERE usuario_id=$1 AND marca_id=$3`, merchant.operator, merchant.branch, merchant.brand); err != nil {
		t.Fatal(err)
	}
	if batches, err := svc.ListGiftCardBatches(ctx, merchant.operator, merchant.brand); err != nil || len(batches) != 1 || batches[0].ID != batch.ID {
		t.Fatalf("batches with branch access: count=%d err=%v", len(batches), err)
	}
	detail, err := svc.GiftCardBatch(ctx, merchant.operator, merchant.brand, batch.ID)
	if err != nil || len(detail.Codes) != 2 || detail.RedeemedCount != 1 {
		t.Fatalf("batch with branch access: count=%d redeemed=%d err=%v", len(detail.Codes), detail.RedeemedCount, err)
	}
}
